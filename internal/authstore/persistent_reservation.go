package authstore

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
)

// ReservePersistentFixture is a disconnected fixture-only candidate.
// The subject and clock must originate from trusted operator configuration.
// Authority and reservation tables must reside in the same database.
// A reservation is never permission to execute an external action.
func (s *CheckpointStore) ReservePersistentFixture(ctx context.Context, subject string, now func() time.Time, request, grant []byte) (Result, error) {
	denied := Result{Outcome: Denied}
	unavailable := Result{Outcome: Unavailable}
	if s == nil || s.db == nil || now == nil {
		return unavailable, ErrUnavailable
	}
	if !idPattern.MatchString(subject) {
		return denied, nil
	}
	r, err := authprotocol.DecodeRequest(request)
	if err != nil {
		return denied, nil
	}
	if _, err := authprotocol.DecodeEnvelope(grant); err != nil {
		return denied, nil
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
	var recursive int
	if conn.QueryRowContext(ctx, "PRAGMA recursive_triggers").Scan(&recursive) != nil || recursive != 1 {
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
	var keyID string
	var pub []byte
	var generation, policy int64
	err = conn.QueryRowContext(ctx, "SELECT a.key_id,k.public_key,a.generation,a.policy FROM authority_approvals a JOIN authority_keys k ON k.key_id=a.key_id WHERE a.resource_id=? AND a.subject=? AND k.revoked=0", r.ResourceID, subject).Scan(&keyID, &pub, &generation, &policy)
	if err == sql.ErrNoRows {
		return denied, nil
	}
	if err != nil || !idPattern.MatchString(keyID) || len(pub) != ed25519.PublicKeySize || generation <= 0 || policy <= 0 {
		return unavailable, ErrUnavailable
	}
	trusted := authprotocol.TrustedContext{Subject: subject, ResourceID: r.ResourceID, Generation: uint64(generation), Policy: uint64(policy), Now: now().Unix()}
	key := authprotocol.TrustedKey{ID: keyID, PublicKey: ed25519.PublicKey(pub)}
	claims, err := authprotocol.Verify(request, grant, trusted, key)
	if err != nil || !validReservation(claims) {
		return denied, nil
	}
	result, err := reserveV2(ctx, conn, claims)
	if err != nil || result.Outcome == Denied {
		return result, err
	}
	// Recheck expiry before attempting commit; this is not an execution lease.
	trusted.Now = now().Unix()
	if _, err := authprotocol.Verify(request, grant, trusted, key); err != nil || ctx.Err() != nil {
		return denied, nil
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return unavailable, ErrUnavailable
	}
	committed = true
	return result, nil
}
