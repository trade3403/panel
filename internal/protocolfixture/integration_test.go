package protocolfixture

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Compose the existing test models for exactly one synthetic resource and
// request. This intentionally has no service, real executor or external API.
// In particular, an existing reservation never authorizes a new action.
type integratedFixture struct {
	dir     string
	ledger  *snapshotFixture
	audit   *fixtureAudit
	raw     []byte
	grant   fixtureGrant
	pub     ed25519.PublicKey
	sig     []byte
	effects int
}

func newIntegratedFixture(t *testing.T) *integratedFixture {
	t.Helper()
	dir := t.TempDir()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := validFixture(t)
	g := ledgerGrant(t, raw, "33333333333333333333333333333333")
	l, err := createSnapshot(filepath.Join(dir, "ledger.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := createAudit(filepath.Join(dir, "audit.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := writeMarker(dir, "old"); err != nil {
		t.Fatal(err)
	}
	return &integratedFixture{
		dir:    dir,
		ledger: l,
		audit:  a,
		raw:    raw,
		grant:  g,
		pub:    pub,
		sig:    ed25519.Sign(priv, grantBytes(g)),
	}
}

func (f *integratedFixture) event(decision, reason string) fixtureAuditEvent {
	return fixtureAuditEvent{
		RequestID: f.grant.RequestID,
		Resource:  f.grant.ResourceID,
		Subject:   f.grant.Subject,
		Action:    f.grant.Action,
		Decision:  decision,
		Reason:    reason,
	}
}

func (f *integratedFixture) attempt(stopAfterEffect bool) string {
	result := f.ledger.reserve(f.raw, f.grant, f.sig, f.pub, 1800000000,
		"22222222222222222222222222222222", 1, 1)
	if result != "new" {
		return result
	}
	if err := f.audit.append(f.event("AUTHORIZED", "VALIDATED")); err != nil {
		return "unavailable"
	}
	if err := writeRecovery(f.dir, "PREPARED"); err != nil {
		return "unavailable"
	}
	if err := writeRecovery(f.dir, "APPLYING"); err != nil {
		return "unavailable"
	}
	if err := writeMarker(f.dir, "new"); err != nil {
		return "unavailable"
	}
	f.effects++
	if stopAfterEffect {
		return "interrupted"
	}
	if err := writeRecovery(f.dir, "VERIFYING"); err != nil {
		return "unavailable"
	}
	if markerState(f.dir) != "new" {
		return "NEEDS_INTERVENTION"
	}
	if err := writeRecovery(f.dir, "COMMITTED"); err != nil {
		return "unavailable"
	}
	if err := f.audit.append(f.event("COMMITTED", "VERIFIED")); err != nil {
		return "unavailable"
	}
	return "COMMITTED"
}

// Explicit recovery uses the already-recorded intent and the marker state.
// In this experiment the independently retained audit head is test memory,
// not a production anchor. No action is replayed by this helper.
func (f *integratedFixture) reopen(t *testing.T) {
	t.Helper()
	head := auditHead(f.audit.records)
	l, err := openSnapshot(filepath.Join(f.dir, "ledger.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := reopenAudit(filepath.Join(f.dir, "audit.json"), head)
	if err != nil {
		t.Fatal(err)
	}
	f.ledger, f.audit = l, a
}

func TestIntegratedFixtureAcceptance(t *testing.T) {
	t.Run("valid commit and durable retry", func(t *testing.T) {
		f := newIntegratedFixture(t)
		if f.attempt(false) != "COMMITTED" {
			t.Fatal("valid action did not commit")
		}
		f.reopen(t)
		if f.attempt(false) != "existing" || f.effects != 1 || markerState(f.dir) != "new" {
			t.Fatal("retry repeated the effect")
		}
		phase, err := readRecovery(f.dir)
		if err != nil || phase != "COMMITTED" || len(f.ledger.state.Requests) != 1 ||
			len(f.audit.records) != 2 || f.audit.records[0].Event.Decision != "AUTHORIZED" ||
			f.audit.records[1].Event.Decision != "COMMITTED" {
			t.Fatal("commit evidence inconsistent")
		}
	})
	t.Run("tampered signature no effect", func(t *testing.T) {
		f := newIntegratedFixture(t)
		f.sig[0] ^= 1
		if f.attempt(false) != "denied" || f.effects != 0 ||
			len(f.ledger.state.Requests) != 0 || len(f.audit.records) != 0 ||
			markerState(f.dir) != "old" {
			t.Fatal("invalid authorization mutated state")
		}
		if _, err := os.Stat(filepath.Join(f.dir, "journal.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("invalid authorization created journal")
		}
	})
	t.Run("ledger unavailable no effect", func(t *testing.T) {
		f := newIntegratedFixture(t)
		f.ledger.beforeRename = func() error { return errors.New("injected ledger failure") }
		if f.attempt(false) != "unavailable" || f.effects != 0 ||
			len(f.audit.records) != 0 || markerState(f.dir) != "old" {
			t.Fatal("action proceeded without reservation")
		}
		f.reopen(t)
		if len(f.ledger.state.Requests) != 0 {
			t.Fatal("failed reservation became durable")
		}
	})
	t.Run("audit unavailable consumes reservation without effect", func(t *testing.T) {
		f := newIntegratedFixture(t)
		f.audit.beforeRename = func() error { return errors.New("injected audit failure") }
		if f.attempt(false) != "unavailable" || f.effects != 0 ||
			markerState(f.dir) != "old" || len(f.audit.records) != 0 {
			t.Fatal("action proceeded without audit")
		}
		f.reopen(t)
		if f.attempt(false) != "existing" || f.effects != 0 || markerState(f.dir) != "old" {
			t.Fatal("retry bypassed failed audit intent")
		}
		// This deliberately leaves a reservation with no journal. Production
		// must reconcile that gap, not report a successful action.
		if _, err := os.Stat(filepath.Join(f.dir, "journal.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("unexpected action journal")
		}
	})
	t.Run("effect interruption reconciles without replay", func(t *testing.T) {
		f := newIntegratedFixture(t)
		if f.attempt(true) != "interrupted" || f.effects != 1 {
			t.Fatal("interruption not reached")
		}
		f.reopen(t)
		if f.attempt(false) != "existing" {
			t.Fatal("interrupted request reserved again")
		}
		phase, err := recoverMarker(f.dir, nil)
		if err != nil || phase != "COMMITTED" || f.effects != 1 || markerState(f.dir) != "new" {
			t.Fatal("recovery did not reconcile effect")
		}
		if err := f.audit.append(f.event("COMMITTED", "VERIFIED")); err != nil {
			t.Fatal(err)
		}
		f.reopen(t)
		if len(f.audit.records) != 2 || f.attempt(false) != "existing" || f.effects != 1 {
			t.Fatal("recovered evidence inconsistent")
		}
	})
	t.Run("unknown marker blocks replay", func(t *testing.T) {
		f := newIntegratedFixture(t)
		if f.attempt(true) != "interrupted" {
			t.Fatal("interruption not reached")
		}
		if err := atomicFixtureWrite(filepath.Join(f.dir, "marker"), []byte("unknown"), nil, nil); err != nil {
			t.Fatal(err)
		}
		f.reopen(t)
		phase, err := recoverMarker(f.dir, nil)
		if err != nil || phase != "NEEDS_INTERVENTION" {
			t.Fatal("unknown state not blocked")
		}
		if err := f.audit.append(f.event("NEEDS_INTERVENTION", "UNKNOWN_STATE")); err != nil {
			t.Fatal(err)
		}
		f.reopen(t)
		if f.attempt(false) != "existing" || f.effects != 1 || markerState(f.dir) != "unknown" {
			t.Fatal("unknown state replayed")
		}
	})
}
