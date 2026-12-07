package authgate

import (
	"context"
	"crypto/ed25519"
	"math"

	"github.com/trade3403/panel/internal/authprotocol"
)

// The following mutations are fixture-only trusted operator methods.
// A returned error does not prove that a write was not committed.
func (s *PersistentFixtureSource) mutate(ctx context.Context, query string, args ...any) error {
	if s == nil || ctx.Err() != nil {
		return authprotocol.ErrDenied
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return authprotocol.ErrDenied
	}
	defer conn.Close()
	for _, pragma := range []string{"PRAGMA foreign_keys", "PRAGMA recursive_triggers"} {
		var enabled int
		if conn.QueryRowContext(ctx, pragma).Scan(&enabled) != nil || enabled != 1 {
			return authprotocol.ErrDenied
		}
	}
	result, err := conn.ExecContext(ctx, query, args...)
	if err != nil {
		return authprotocol.ErrDenied
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return authprotocol.ErrDenied
	}
	return nil
}

func (s *PersistentFixtureSource) RegisterKey(ctx context.Context, id string, pub ed25519.PublicKey) error {
	if !validID(id) || len(pub) != ed25519.PublicKeySize {
		return authprotocol.ErrDenied
	}
	return s.mutate(ctx, "INSERT INTO authority_keys(key_id,public_key) VALUES(?,?)", id, append([]byte(nil), pub...))
}

// RevokeKey is irreversible and idempotent for an existing identifier.
func (s *PersistentFixtureSource) RevokeKey(ctx context.Context, id string) error {
	if !validID(id) {
		return authprotocol.ErrDenied
	}
	return s.mutate(ctx, "UPDATE authority_keys SET revoked=1 WHERE key_id=?", id)
}

func (s *PersistentFixtureSource) ApproveResource(ctx context.Context, resource string, generation, policy uint64, keyID string) error {
	if s == nil || len(resource) != 40 || resource[:8] != "fixture-" || !validID(resource[8:]) || !validID(keyID) || generation == 0 || policy == 0 || generation > math.MaxInt64 || policy > math.MaxInt64 {
		return authprotocol.ErrDenied
	}
	return s.mutate(ctx, "INSERT INTO authority_approvals(resource_id,subject,generation,policy,key_id) VALUES(?,?,?,?,?) ON CONFLICT(resource_id) DO UPDATE SET generation=excluded.generation,policy=excluded.policy,key_id=excluded.key_id WHERE authority_approvals.subject=excluded.subject", resource, s.subject, int64(generation), int64(policy), keyID)
}
