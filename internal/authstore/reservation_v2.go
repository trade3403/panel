package authstore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
	"github.com/trade3403/panel/internal/authstate"
)

// ReserveFixtureV2 accepts only independently verified fixture claims.
// Existing reports a durable checkpoint, never permission to execute again.
func (s *CheckpointStore) ReserveFixtureV2(ctx context.Context, c authprotocol.Claims) (Result, error) {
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
	if checkConnectionVersion(ctx, conn, 2) != nil {
		discard(conn)
		return unavailable, ErrUnavailable
	}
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
	result, err := reserveV2(ctx, conn, c)
	if err != nil || result.Outcome == Denied {
		return result, err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return unavailable, ErrUnavailable
	}
	committed = true
	return result, nil
}

func reserveV2(ctx context.Context, conn *sql.Conn, c authprotocol.Claims) (Result, error) {
	unavailable := Result{Outcome: Unavailable}
	denied := Result{Outcome: Denied}
	var subject string
	var generation, policy int64
	err := conn.QueryRowContext(ctx, "SELECT subject,generation,policy FROM resources WHERE resource_id=?", c.ResourceID).Scan(&subject, &generation, &policy)
	if errors.Is(err, sql.ErrNoRows) {
		return denied, nil
	}
	if err != nil {
		return unavailable, ErrUnavailable
	}
	if subject != c.Subject || !matchesSQLiteRevision(generation, c.Generation) || !matchesSQLiteRevision(policy, c.Policy) {
		return denied, nil
	}
	var resource, actor, action, digest, state string
	var gen, pol, revision int64
	err = conn.QueryRowContext(ctx, "SELECT resource_id,subject,generation,policy,action,digest,state,revision FROM operations WHERE request_id=?", c.RequestID).Scan(&resource, &actor, &gen, &pol, &action, &digest, &state, &revision)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return unavailable, ErrUnavailable
	}
	if exists && (resource != c.ResourceID || actor != c.Subject || gen != generation || pol != policy || action != c.Action || digest != c.Digest) {
		return denied, nil
	}
	var owner string
	err = conn.QueryRowContext(ctx, "SELECT request_id FROM resource_locks WHERE resource_id=?", c.ResourceID).Scan(&owner)
	locked := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return unavailable, ErrUnavailable
	}
	if exists {
		switch authstate.State(state) {
		case authstate.Committed, authstate.RolledBack:
			if locked && owner == c.RequestID {
				return unavailable, ErrUnavailable
			}
		case authstate.Authorized, authstate.Precheck, authstate.Prepared, authstate.Applying, authstate.Verifying, authstate.RollingBack, authstate.NeedsIntervention:
			if !locked || owner != c.RequestID {
				return unavailable, ErrUnavailable
			}
		default:
			return unavailable, ErrUnavailable
		}
		var event string
		if revision < 1 || conn.QueryRowContext(ctx, "SELECT event FROM audit_outbox WHERE request_id=? AND seq=?", c.RequestID, revision).Scan(&event) != nil || event != state {
			return unavailable, ErrUnavailable
		}
	} else if locked {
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
		if _, err := conn.ExecContext(ctx, "INSERT INTO operations(request_id,resource_id,subject,generation,policy,action,digest) VALUES(?,?,?,?,?,?,?)", c.RequestID, c.ResourceID, c.Subject, generation, policy, c.Action, c.Digest); err != nil {
			return unavailable, ErrUnavailable
		}
	}
	if !used {
		if _, err := conn.ExecContext(ctx, "INSERT INTO nonce_ledger(issuer,key_id,nonce,request_id) VALUES(?,?,?,?)", c.Issuer, c.KeyID, c.Nonce, c.RequestID); err != nil {
			return unavailable, ErrUnavailable
		}
	}
	if exists {
		return Result{Outcome: Existing, State: state}, nil
	}
	return Result{Outcome: New, State: "AUTHORIZED"}, nil
}
