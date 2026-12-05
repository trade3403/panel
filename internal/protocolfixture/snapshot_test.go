package protocolfixture

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"testing"
)

// This model owns one disposable test directory and permits one live writer.
// It is not SQLite, a production journal, or a cross-process locking scheme.
const snapshotLimit = 128 * 1024

var snapshotDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

type savedReservation struct {
	Subject    string
	Resource   string
	Digest     string
	Generation uint64
	Policy     uint64
}

type savedLedger struct {
	Version  int
	Nonces   map[string]string
	Requests map[string]savedReservation
}

type snapshotEnvelope struct {
	Ledger savedLedger
	Digest string
}

type snapshotFixture struct {
	mu           sync.Mutex
	path         string
	state        savedLedger
	blocked      bool
	beforeRename func() error
	afterRename  func() error
}

func emptySavedLedger() savedLedger {
	return savedLedger{
		Version:  1,
		Nonces:   make(map[string]string),
		Requests: make(map[string]savedReservation),
	}
}

func validateSavedLedger(s savedLedger) error {
	if s.Version != 1 || s.Nonces == nil || s.Requests == nil {
		return errors.New("invalid snapshot schema")
	}
	covered := make(map[string]bool)
	for nonce, request := range s.Nonces {
		if !fixtureID.MatchString(nonce) || !fixtureID.MatchString(request) {
			return errors.New("invalid nonce reference")
		}
		if _, ok := s.Requests[request]; !ok {
			return errors.New("orphan nonce")
		}
		covered[request] = true
	}
	for request, record := range s.Requests {
		if !covered[request] || !fixtureID.MatchString(request) ||
			!fixtureID.MatchString(record.Subject) || !fixtureResource.MatchString(record.Resource) ||
			!snapshotDigest.MatchString(record.Digest) || record.Generation == 0 || record.Policy == 0 {
			return errors.New("invalid saved reservation")
		}
	}
	return nil
}

func encodeSnapshot(s savedLedger) ([]byte, error) {
	if err := validateSavedLedger(s); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(snapshotEnvelope{Ledger: s, Digest: fixtureDigest(raw)})
	if err != nil || len(encoded) > snapshotLimit {
		return nil, errors.New("snapshot encoding or capacity error")
	}
	return encoded, nil
}

func openSnapshot(path string) (*snapshotFixture, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, snapshotLimit+1))
	if err != nil || len(raw) > snapshotLimit {
		return nil, errors.New("snapshot read or size error")
	}
	var envelope snapshotEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	// Re-encoding validates both invariants and the stored checksum.
	// The checksum detects accidental corruption, not a malicious writer.
	encoded, err := encodeSnapshot(envelope.Ledger)
	if err != nil || !bytes.Equal(encoded, raw) {
		return nil, errors.New("snapshot integrity error")
	}
	return &snapshotFixture{path: path, state: envelope.Ledger}, nil
}

func persistSnapshot(path string, s savedLedger, beforeRename func() error) error {
	return persistSnapshotWithHooks(path, s, beforeRename, nil)
}

func persistSnapshotWithHooks(path string, s savedLedger, beforeRename, afterRename func() error) error {
	raw, err := encodeSnapshot(s)
	if err != nil {
		return err
	}
	return atomicFixtureWrite(path, raw, beforeRename, afterRename)
}

// The caller supplies only trusted paths under a disposable fixture directory.
func atomicFixtureWrite(path string, raw []byte, beforeRename, afterRename func() error) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".ledger-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if n, err := f.Write(raw); err != nil || n != len(raw) {
		return errors.New("snapshot write error")
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if beforeRename != nil {
		if err := beforeRename(); err != nil {
			return err
		}
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	if afterRename != nil {
		if err := afterRename(); err != nil {
			return err
		}
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func createSnapshot(path string) (*snapshotFixture, error) {
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("snapshot already exists or path unavailable")
	}
	if err := persistSnapshot(path, emptySavedLedger(), nil); err != nil {
		return nil, err
	}
	return openSnapshot(path)
}

func cloneSavedLedger(s savedLedger) savedLedger {
	next := emptySavedLedger()
	for k, v := range s.Nonces {
		next.Nonces[k] = v
	}
	for k, v := range s.Requests {
		next.Requests[k] = v
	}
	return next
}

// Return "new" only after the durable-intent write completes. On any write
// error, poison this instance; an uncertain commit is never treated as a
// successful reservation. Reopening is an explicit recovery operation.
func (l *snapshotFixture) reserve(raw []byte, g fixtureGrant, sig []byte, pub ed25519.PublicKey, now int64, subject string, generation, policy uint64) string {
	if !verifyFixtureGrant(raw, g, sig, pub, now, subject, generation, policy) {
		return "denied"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.blocked {
		return "unavailable"
	}
	if request, ok := l.state.Nonces[g.Nonce]; ok && request != g.RequestID {
		return "denied"
	}
	record := savedReservation{
		Subject:    g.Subject,
		Resource:   g.ResourceID,
		Digest:     g.Digest,
		Generation: g.Generation,
		Policy:     g.Policy,
	}
	result := "new"
	if old, ok := l.state.Requests[g.RequestID]; ok {
		if old != record {
			return "denied"
		}
		result = "existing"
	}
	next := cloneSavedLedger(l.state)
	next.Nonces[g.Nonce] = g.RequestID
	next.Requests[g.RequestID] = record
	if err := persistSnapshotWithHooks(l.path, next, l.beforeRename, l.afterRename); err != nil {
		l.blocked = true
		return "unavailable"
	}
	l.state = next
	return result
}

func TestSnapshotRecovery(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := validFixture(t)
	g := ledgerGrant(t, raw, "33333333333333333333333333333333")
	path := filepath.Join(t.TempDir(), "ledger.json")
	l, err := createSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	reserve := func(l *snapshotFixture, raw []byte, g fixtureGrant) string {
		return l.reserve(raw, g, ed25519.Sign(priv, grantBytes(g)), pub, 1800000000, g.Subject, 1, 1)
	}
	if reserve(l, raw, g) != "new" {
		t.Fatal("initial reservation failed")
	}
	l, err = openSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if reserve(l, raw, g) != "existing" {
		t.Fatal("reopened ledger repeated reservation")
	}
	changed := ledgerRequest(t, raw, func(r *fixtureRequest) {
		r.RequestID = "44444444444444444444444444444444"
	})
	if reserve(l, changed, ledgerGrant(t, changed, g.Nonce)) != "denied" {
		t.Fatal("reopened ledger lost nonce")
	}
	fresh := g
	fresh.Nonce = "55555555555555555555555555555555"
	if reserve(l, raw, fresh) != "existing" {
		t.Fatal("fresh retry rejected")
	}
	l, err = openSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if reserve(l, changed, ledgerGrant(t, changed, fresh.Nonce)) != "denied" {
		t.Fatal("fresh retry nonce not durable")
	}
	if _, err := createSnapshot(path); err == nil {
		t.Fatal("existing ledger replaced")
	}
}

func TestSnapshotWriteFailure(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := validFixture(t)
	g := ledgerGrant(t, raw, "33333333333333333333333333333333")
	path := filepath.Join(t.TempDir(), "ledger.json")
	l, err := createSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	reserve := func(l *snapshotFixture) string {
		return l.reserve(raw, g, ed25519.Sign(priv, grantBytes(g)), pub, 1800000000, g.Subject, 1, 1)
	}
	l.beforeRename = func() error { return errors.New("injected pre-rename failure") }
	if reserve(l) != "unavailable" || len(l.state.Requests) != 0 {
		t.Fatal("failed write acknowledged or mutated live state")
	}
	l.beforeRename = nil
	if reserve(l) != "unavailable" {
		t.Fatal("failed writer resumed without recovery")
	}
	l, err = openSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.state.Requests) != 0 || reserve(l) != "new" {
		t.Fatal("pre-rename failure changed durable state")
	}
}

func TestSnapshotCorruption(t *testing.T) {
	for _, mode := range []string{"missing", "truncated", "checksum", "trailing", "oversize", "orphan"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ledger.json")
			if _, err := createSnapshot(path); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "missing" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else {
				switch mode {
				case "truncated":
					raw = raw[:len(raw)/2]
				case "checksum":
					raw = bytes.Replace(raw, []byte(fixtureDigest([]byte(`{"Version":1,"Nonces":{},"Requests":{}}`))), []byte(fmt.Sprintf("%064x", 0)), 1)
				case "trailing":
					raw = append(raw, ' ')
				case "oversize":
					raw = bytes.Repeat([]byte("x"), snapshotLimit+1)
				case "orphan":
					s := emptySavedLedger()
					s.Nonces["33333333333333333333333333333333"] = "44444444444444444444444444444444"
					data, err := json.Marshal(s)
					if err != nil {
						t.Fatal(err)
					}
					raw, err = json.Marshal(snapshotEnvelope{Ledger: s, Digest: fixtureDigest(data)})
					if err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := openSnapshot(path); err == nil {
				t.Fatal("invalid ledger accepted")
			}
		})
	}
}
