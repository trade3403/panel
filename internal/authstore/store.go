// Package authstore is a disconnected SQLite transaction adapter candidate.
// It deliberately registers no database driver and is not wired into services.
package authstore

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"math"
	"regexp"
	"strconv"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
)

type Outcome string

const (
	New         Outcome = "new"
	Existing    Outcome = "existing"
	Denied      Outcome = "denied"
	Unavailable Outcome = "unavailable"
)

var (
	ErrUnavailable  = errors.New("reservation unavailable")
	idPattern       = regexp.MustCompile("^[0-9a-f]{32}$")
	digestPattern   = regexp.MustCompile("^[0-9a-f]{64}$")
	resourcePattern = regexp.MustCompile("^fixture-[0-9a-f]{32}$")
)

type Result struct {
	Outcome Outcome
	State   string
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func validReservation(c authprotocol.Claims) bool {
	return c.Version == 1 && c.Action == authprotocol.Action &&
		c.Issuer == authprotocol.Issuer && c.Audience == authprotocol.Audience &&
		idPattern.MatchString(c.KeyID) && idPattern.MatchString(c.Subject) &&
		resourcePattern.MatchString(c.ResourceID) && idPattern.MatchString(c.RequestID) &&
		digestPattern.MatchString(c.Digest) && idPattern.MatchString(c.Nonce) &&
		c.Generation > 0 && c.Generation <= math.MaxInt64 && c.Policy > 0 && c.Policy <= math.MaxInt64
}

// Compare canonical decimal representations rather than narrowing a uint64
// to a SQLite signed INTEGER. Invalid or out-of-range values never match.
func matchesSQLiteRevision(stored int64, claimed uint64) bool {
	return stored > 0 && claimed > 0 && claimed <= math.MaxInt64 &&
		strconv.FormatInt(stored, 10) == strconv.FormatUint(claimed, 10)
}

func checkConnection(ctx context.Context, conn *sql.Conn) error {
	return checkConnectionVersion(ctx, conn, 1)
}

func checkConnectionVersion(ctx context.Context, conn *sql.Conn, expectedVersion int) error {
	for _, query := range []string{"PRAGMA foreign_keys=ON", "PRAGMA synchronous=FULL", "PRAGMA busy_timeout=5000"} {
		if _, err := conn.ExecContext(ctx, query); err != nil {
			return ErrUnavailable
		}
	}
	var fk, syncMode, timeout, version int
	var journal string
	if conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk) != nil || fk != 1 ||
		conn.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&syncMode) != nil || syncMode != 2 ||
		conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeout) != nil || timeout != 5000 ||
		conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version) != nil || version != expectedVersion ||
		conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journal) != nil || journal != "wal" {
		return ErrUnavailable
	}
	return nil
}

func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
}

// ReserveVerified requires independently authenticated and approved claims.
// A Claims value is NOT proof of authorization. Never expose this method
// to a client or use its result as permission for an external action.
func (s *Store) ReserveVerified(ctx context.Context, c authprotocol.Claims) (Result, error) {
	unavailable := Result{Outcome: Unavailable}
	if !validReservation(c) {
		return Result{Outcome: Denied}, nil
	}
	if s == nil || s.db == nil {
		return unavailable, ErrUnavailable
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return unavailable, ErrUnavailable
	}
	defer conn.Close()
	if err := checkConnection(ctx, conn); err != nil {
		discard(conn)
		return unavailable, err
	}
	// Explicit BEGIN IMMEDIATE on a pinned physical connection.
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		discard(conn)
		return unavailable, ErrUnavailable
	}
	committed := false
	defer func() {
		if !committed {
			cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := conn.ExecContext(cleanup, "ROLLBACK"); err != nil {
				discard(conn)
			}
		}
	}()
	result, err := reserve(ctx, conn, c)
	if err != nil || result.Outcome == Denied {
		return result, err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		// An uncertain commit is never acknowledged as successful.
		return unavailable, ErrUnavailable
	}
	committed = true
	return result, nil
}

func reserve(ctx context.Context, conn *sql.Conn, c authprotocol.Claims) (Result, error) {
	unavailable := Result{Outcome: Unavailable}
	denied := Result{Outcome: Denied}
	var subject string
	var generation, policy int64
	err := conn.QueryRowContext(ctx, "SELECT subject,generation,policy FROM resources WHERE resource_id=?", c.ResourceID).
		Scan(&subject, &generation, &policy)
	if errors.Is(err, sql.ErrNoRows) {
		return denied, nil
	}
	if err != nil {
		return unavailable, ErrUnavailable
	}
	if subject != c.Subject || !matchesSQLiteRevision(generation, c.Generation) || !matchesSQLiteRevision(policy, c.Policy) {
		return denied, nil
	}
	var oldResource, oldSubject, action, digest, state string
	var oldGeneration, oldPolicy int64
	err = conn.QueryRowContext(ctx, "SELECT resource_id,subject,generation,policy,action,digest,state FROM operations WHERE request_id=?", c.RequestID).
		Scan(&oldResource, &oldSubject, &oldGeneration, &oldPolicy, &action, &digest, &state)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return unavailable, ErrUnavailable
	}
	if exists && (oldResource != c.ResourceID || oldSubject != c.Subject || oldGeneration != generation ||
		oldPolicy != policy || action != c.Action || digest != c.Digest || state != "AUTHORIZED") {
		return denied, nil
	}
	var lockedBy string
	err = conn.QueryRowContext(ctx, "SELECT request_id FROM resource_locks WHERE resource_id=?", c.ResourceID).Scan(&lockedBy)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return unavailable, ErrUnavailable
	}
	if exists {
		if err != nil || lockedBy != c.RequestID {
			return unavailable, ErrUnavailable
		}
		var event string
		if conn.QueryRowContext(ctx, "SELECT event FROM audit_outbox WHERE request_id=? AND seq=1", c.RequestID).Scan(&event) != nil || event != "AUTHORIZED" {
			return unavailable, ErrUnavailable
		}
	} else if err == nil {
		return denied, nil
	}
	var usedBy string
	err = conn.QueryRowContext(ctx, "SELECT request_id FROM nonce_ledger WHERE issuer=? AND key_id=? AND nonce=?", c.Issuer, c.KeyID, c.Nonce).Scan(&usedBy)
	used := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return unavailable, ErrUnavailable
	}
	if used && (!exists || usedBy != c.RequestID) {
		return denied, nil
	}
	if !exists {
		if _, err := conn.ExecContext(ctx,
			"INSERT INTO operations(request_id,resource_id,subject,generation,policy,action,digest) VALUES(?,?,?,?,?,?,?)",
			c.RequestID, c.ResourceID, c.Subject, generation, policy, c.Action, c.Digest); err != nil {
			return unavailable, ErrUnavailable
		}
	}
	if !used {
		if _, err := conn.ExecContext(ctx, "INSERT INTO nonce_ledger(issuer,key_id,nonce,request_id) VALUES(?,?,?,?)",
			c.Issuer, c.KeyID, c.Nonce, c.RequestID); err != nil {
			return unavailable, ErrUnavailable
		}
	}
	if exists {
		return Result{Outcome: Existing, State: state}, nil
	}
	return Result{Outcome: New, State: "AUTHORIZED"}, nil
}
