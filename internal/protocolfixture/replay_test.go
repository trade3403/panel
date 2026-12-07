package protocolfixture

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
)

// An in-memory acceptance model, not a production replay store. The lock
// makes nonce consumption and request reservation a single operation.
type fixtureReservation struct {
	subject    string
	resource   string
	digest     string
	generation uint64
	policy     uint64
}

type fixtureLedger struct {
	mu       sync.Mutex
	nonces   map[string]string
	requests map[string]fixtureReservation
}

func newFixtureLedger() *fixtureLedger {
	return &fixtureLedger{
		nonces:   make(map[string]string),
		requests: make(map[string]fixtureReservation),
	}
}

// reserve reports "new", "existing", or "denied". An existing reservation
// grants no permission to repeat an action. No system operation is performed.
func (l *fixtureLedger) reserve(raw []byte, g fixtureGrant, sig []byte, pub ed25519.PublicKey, now int64, subject string, generation, policy uint64) string {
	if !verifyFixtureGrant(raw, g, sig, pub, now, subject, generation, policy) {
		return "denied"
	}
	reservation := fixtureReservation{
		subject:    g.Subject,
		resource:   g.ResourceID,
		digest:     g.Digest,
		generation: g.Generation,
		policy:     g.Policy,
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	if requestID, used := l.nonces[g.Nonce]; used && requestID != g.RequestID {
		return "denied"
	}
	if existing, ok := l.requests[g.RequestID]; ok {
		if existing != reservation {
			return "denied"
		}
		// Consume a fresh nonce even for an idempotent retry.
		l.nonces[g.Nonce] = g.RequestID
		return "existing"
	}
	l.nonces[g.Nonce] = g.RequestID
	l.requests[g.RequestID] = reservation
	return "new"
}

func ledgerGrant(t *testing.T, raw []byte, nonce string) fixtureGrant {
	t.Helper()
	req, err := decodeFixture(raw)
	if err != nil {
		t.Fatal(err)
	}
	return fixtureGrant{
		Version:    1,
		KeyID:      "fixture-key-1",
		Issuer:     "fixture-authz",
		Audience:   "fixture-exec",
		Subject:    "22222222222222222222222222222222",
		Action:     req.Action,
		ResourceID: req.ResourceID,
		Generation: 1,
		Policy:     1,
		RequestID:  req.RequestID,
		Digest:     fixtureDigest(raw),
		Nonce:      nonce,
		Issued:     1800000000,
		Expires:    1800000060,
	}
}

func ledgerRequest(t *testing.T, raw []byte, change func(*fixtureRequest)) []byte {
	t.Helper()
	req, err := decodeFixture(raw)
	if err != nil {
		t.Fatal(err)
	}
	change(&req)
	out, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestFixtureReplayLedger(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := validFixture(t)
	g := ledgerGrant(t, raw, "33333333333333333333333333333333")
	l := newFixtureLedger()
	reserve := func(raw []byte, g fixtureGrant) string {
		return l.reserve(raw, g, ed25519.Sign(priv, grantBytes(g)), pub, 1800000000, g.Subject, 1, 1)
	}

	t.Run("invalid signature leaves ledger empty", func(t *testing.T) {
		sig := ed25519.Sign(priv, grantBytes(g))
		sig[0] ^= 1
		if got := l.reserve(raw, g, sig, pub, 1800000000, g.Subject, 1, 1); got != "denied" {
			t.Fatal(got)
		}
		if len(l.nonces) != 0 || len(l.requests) != 0 {
			t.Fatal("invalid grant mutated ledger")
		}
	})
	t.Run("first and exact retry", func(t *testing.T) {
		if reserve(raw, g) != "new" || reserve(raw, g) != "existing" {
			t.Fatal("incorrect idempotent reservation")
		}
	})
	t.Run("different request same nonce", func(t *testing.T) {
		other := ledgerRequest(t, raw, func(r *fixtureRequest) {
			r.RequestID = "44444444444444444444444444444444"
		})
		if reserve(other, ledgerGrant(t, other, g.Nonce)) != "denied" {
			t.Fatal("reused nonce accepted")
		}
	})
	t.Run("same request different resource", func(t *testing.T) {
		other := ledgerRequest(t, raw, func(r *fixtureRequest) {
			r.ResourceID = "fixture-44444444444444444444444444444444"
		})
		if reserve(other, ledgerGrant(t, other, "55555555555555555555555555555555")) != "denied" {
			t.Fatal("request identity changed")
		}
	})
	t.Run("same request different trusted subject", func(t *testing.T) {
		other := g
		other.Subject = "44444444444444444444444444444444"
		other.Nonce = "55555555555555555555555555555555"
		if reserve(raw, other) != "denied" {
			t.Fatal("cross subject retry accepted")
		}
	})
	t.Run("fresh nonce same request is consumed", func(t *testing.T) {
		other := g
		other.Nonce = "66666666666666666666666666666666"
		if reserve(raw, other) != "existing" {
			t.Fatal("retry not recognized")
		}
		changed := ledgerRequest(t, raw, func(r *fixtureRequest) {
			r.RequestID = "44444444444444444444444444444444"
		})
		if reserve(changed, ledgerGrant(t, changed, other.Nonce)) != "denied" {
			t.Fatal("retry nonce was not consumed")
		}
	})
	if len(l.requests) != 1 || len(l.nonces) != 2 {
		t.Fatal("unexpected ledger mutation")
	}
}

func TestFixtureConcurrentReservation(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := validFixture(t)
	for _, mode := range []string{"same nonce", "different nonces", "conflicting requests"} {
		t.Run(mode, func(t *testing.T) {
			const count = 64
			l := newFixtureLedger()
			start := make(chan struct{})
			results := make(chan string, count)
			var wg sync.WaitGroup
			for i := 0; i < count; i++ {
				input := raw
				nonce := "33333333333333333333333333333333"
				if mode == "different nonces" {
					nonce = fmt.Sprintf("%032x", i+1)
				}
				if mode == "conflicting requests" {
					input = ledgerRequest(t, raw, func(r *fixtureRequest) {
						r.RequestID = fmt.Sprintf("%032x", i+1)
					})
				}
				g := ledgerGrant(t, input, nonce)
				sig := ed25519.Sign(priv, grantBytes(g))
				wg.Add(1)
				go func(input []byte, g fixtureGrant, sig []byte) {
					defer wg.Done()
					<-start
					results <- l.reserve(input, g, sig, pub, 1800000000, g.Subject, 1, 1)
				}(input, g, sig)
			}
			close(start)
			wg.Wait()
			close(results)
			totals := make(map[string]int)
			for result := range results {
				totals[result]++
			}
			expected := "existing"
			if mode == "conflicting requests" {
				expected = "denied"
			}
			if totals["new"] != 1 || totals[expected] != count-1 || len(l.requests) != 1 {
				t.Fatalf("unexpected concurrent outcomes: %v", totals)
			}
			expectedNonces := 1
			if mode == "different nonces" {
				expectedNonces = count
			}
			if len(l.nonces) != expectedNonces {
				t.Fatalf("unexpected nonce count: %d", len(l.nonces))
			}
		})
	}
}
