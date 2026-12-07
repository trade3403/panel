package authgate

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"sync"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
)

// FixtureAuthority is an in-memory, single-process trust-source candidate.
// Construction and changes require a trusted operator. It is not a network
// service and must not be exposed to untrusted callers.
type FixtureAuthority struct {
	mu        sync.RWMutex
	subject   string
	resources map[string]fixtureApproval
	keys      map[string]authprotocol.TrustedKey
	now       func() time.Time
}

type fixtureApproval struct {
	generation, policy uint64
	keyID              string
}

func validID(id string) bool {
	b, err := hex.DecodeString(id)
	return err == nil && len(b) == 16 && hex.EncodeToString(b) == id
}

func NewFixtureAuthority(subject string, now func() time.Time) (*FixtureAuthority, error) {
	if !validID(subject) || now == nil {
		return nil, authprotocol.ErrDenied
	}
	return &FixtureAuthority{subject: subject, now: now, resources: make(map[string]fixtureApproval), keys: make(map[string]authprotocol.TrustedKey)}, nil
}

// RegisterKey copies the public key. Key identifiers cannot be reused,
// including after revocation.
func (a *FixtureAuthority) RegisterKey(id string, pub ed25519.PublicKey) error {
	if !validID(id) || len(pub) != ed25519.PublicKeySize {
		return authprotocol.ErrDenied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.keys[id]; exists {
		return authprotocol.ErrDenied
	}
	a.keys[id] = authprotocol.TrustedKey{ID: id, PublicKey: append(ed25519.PublicKey(nil), pub...)}
	return nil
}

func (a *FixtureAuthority) RevokeKey(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	key, ok := a.keys[id]
	if !ok {
		return authprotocol.ErrDenied
	}
	key.Revoked = true
	a.keys[id] = key
	return nil
}

// ApproveResource requires strictly increasing policy or generation when
// replacing an approval. Generation and policy cannot decrease.
func (a *FixtureAuthority) ApproveResource(resource string, generation, policy uint64, keyID string) error {
	if len(resource) != 40 || resource[:8] != "fixture-" || !validID(resource[8:]) || generation == 0 || policy == 0 {
		return authprotocol.ErrDenied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	key, ok := a.keys[keyID]
	if !ok || key.Revoked {
		return authprotocol.ErrDenied
	}
	if old, ok := a.resources[resource]; ok && (generation < old.generation || policy < old.policy || (generation == old.generation && policy == old.policy)) {
		return authprotocol.ErrDenied
	}
	a.resources[resource] = fixtureApproval{generation: generation, policy: policy, keyID: keyID}
	return nil
}

// ResolveApproved returns a snapshot, not a lease. Revocation after this
// snapshot is not serialized with a database commit in this batch.
func (a *FixtureAuthority) ResolveApproved(ctx context.Context, r authprotocol.Request) (authprotocol.TrustedContext, authprotocol.TrustedKey, error) {
	denied := authprotocol.ErrDenied
	if ctx.Err() != nil || r.Version != 1 || r.Action != authprotocol.Action || r.Marker != "ready" {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, denied
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.resolveLocked(ctx, r)
}

func (a *FixtureAuthority) resolveLocked(ctx context.Context, r authprotocol.Request) (authprotocol.TrustedContext, authprotocol.TrustedKey, error) {
	denied := authprotocol.ErrDenied
	if ctx.Err() != nil {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, denied
	}
	approval, ok := a.resources[r.ResourceID]
	if !ok {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, denied
	}
	key, ok := a.keys[approval.keyID]
	if !ok || key.Revoked {
		return authprotocol.TrustedContext{}, authprotocol.TrustedKey{}, denied
	}
	key.PublicKey = append(ed25519.PublicKey(nil), key.PublicKey...)
	return authprotocol.TrustedContext{Subject: a.subject, ResourceID: r.ResourceID, Generation: approval.generation, Policy: approval.policy, Now: a.now().Unix()}, key, nil
}
