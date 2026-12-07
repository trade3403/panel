package authgate

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
)

// PersistentFixtureSource reads a single SQL snapshot. It is not a lease,
// a production identity provider, or a transactionally serialized gate.
// The database and fixed subject must be supplied by a trusted operator.
type PersistentFixtureSource struct {
	db      *sql.DB
	subject string
	now     func() time.Time
}

func NewPersistentFixtureSource(db *sql.DB, subject string, now func() time.Time) (*PersistentFixtureSource, error) {
	if db == nil || !validID(subject) || now == nil {
		return nil, authprotocol.ErrDenied
	}
	return &PersistentFixtureSource{db: db, subject: subject, now: now}, nil
}

func (s *PersistentFixtureSource) ResolveApproved(ctx context.Context, r authprotocol.Request) (authprotocol.TrustedContext, authprotocol.TrustedKey, error) {
	deny := authprotocol.ErrDenied
	if s == nil || ctx.Err() != nil || r.Version != 1 || r.Action != authprotocol.Action || r.Marker != "ready" || len(r.ResourceID) != 40 || r.ResourceID[:8] != "fixture-" || !validID(r.ResourceID[8:]) {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, deny
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, deny
	}
	defer conn.Close()
	for _, pragma := range []string{"PRAGMA foreign_keys", "PRAGMA recursive_triggers"} {
		var enabled int
		if conn.QueryRowContext(ctx, pragma).Scan(&enabled) != nil || enabled != 1 {
			return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, deny
		}
	}
	var id string
	var pub []byte
	var generation, policy int64
	err = conn.QueryRowContext(ctx, "SELECT a.key_id,k.public_key,a.generation,a.policy FROM authority_approvals a JOIN authority_keys k ON k.key_id=a.key_id WHERE a.resource_id=? AND a.subject=? AND k.revoked=0", r.ResourceID, s.subject).Scan(&id, &pub, &generation, &policy)
	if err != nil || !validID(id) || len(pub) != ed25519.PublicKeySize || generation <= 0 || policy <= 0 || ctx.Err() != nil {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, deny
	}
	return authprotocol.TrustedContext{Subject: s.subject, ResourceID: r.ResourceID, Generation: uint64(generation), Policy: uint64(policy), Now: s.now().Unix()}, authprotocol.TrustedKey{ID: id, PublicKey: append(ed25519.PublicKey(nil), pub...)}, nil
}
