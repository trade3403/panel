package protocolfixture

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotUncertainCommit(t *testing.T) {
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
	sig := ed25519.Sign(priv, grantBytes(g))
	reserve := func(l *snapshotFixture) string {
		return l.reserve(raw, g, sig, pub, 1800000000, g.Subject, 1, 1)
	}
	l.afterRename = func() error { return errors.New("injected post-rename uncertainty") }
	if reserve(l) != "unavailable" || len(l.state.Requests) != 0 {
		t.Fatal("uncertain write acknowledged")
	}
	l.afterRename = nil
	if reserve(l) != "unavailable" {
		t.Fatal("uncertain writer resumed")
	}
	l, err = openSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if reserve(l) != "existing" || len(l.state.Requests) != 1 {
		t.Fatal("reopen did not reconcile visible committed reservation")
	}
}

// This model has exactly one disposable marker and one live writer. It never
// invokes a command or manages a real resource. A fresh read models recovery
// after an interruption; it is not a power-loss or process-kill experiment.
type recoveryRecord struct {
	Version int
	Phase   string
}

func validRecoveryPhase(phase string) bool {
	switch phase {
	case "PREPARED", "APPLYING", "VERIFYING", "COMMITTED", "ROLLING_BACK", "ROLLED_BACK", "NEEDS_INTERVENTION":
		return true
	default:
		return false
	}
}

func writeRecovery(dir, phase string) error {
	if !validRecoveryPhase(phase) {
		return errors.New("unknown recovery phase")
	}
	raw, err := json.Marshal(recoveryRecord{Version: 1, Phase: phase})
	if err != nil {
		return err
	}
	return atomicFixtureWrite(filepath.Join(dir, "journal.json"), raw, nil, nil)
}

func readFixtureBounded(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const maxRead = 512
	raw, err := io.ReadAll(io.LimitReader(f, maxRead+1))
	if err != nil || len(raw) > maxRead {
		return nil, errors.New("fixture read failure")
	}
	return raw, nil
}

func readRecovery(dir string) (string, error) {
	raw, err := readFixtureBounded(filepath.Join(dir, "journal.json"))
	if err != nil {
		return "", err
	}
	var record recoveryRecord
	if err := json.Unmarshal(raw, &record); err != nil {
		return "", err
	}
	if record.Version != 1 || !validRecoveryPhase(record.Phase) {
		return "", errors.New("invalid recovery record")
	}
	canonical, err := json.Marshal(record)
	if err != nil || !bytes.Equal(raw, canonical) {
		return "", errors.New("invalid journal encoding")
	}
	return record.Phase, nil
}

func markerState(dir string) string {
	raw, err := readFixtureBounded(filepath.Join(dir, "marker"))
	if err != nil {
		return "unknown"
	}
	switch string(raw) {
	case "old":
		return "old"
	case "new":
		return "new"
	default:
		return "unknown"
	}
}

func writeMarker(dir, state string) error {
	if state != "old" && state != "new" {
		return errors.New("invalid marker state")
	}
	return atomicFixtureWrite(filepath.Join(dir, "marker"), []byte(state), nil, nil)
}

func recoverMarker(dir string, rollback func() error) (string, error) {
	phase, err := readRecovery(dir)
	if err != nil {
		// A damaged/missing journal must not be silently recreated.
		return "NEEDS_INTERVENTION", err
	}
	if phase == "NEEDS_INTERVENTION" {
		return phase, nil
	}
	actual := markerState(dir)
	next := "NEEDS_INTERVENTION"
	switch phase {
	case "PREPARED":
		if actual == "old" {
			next = "ROLLED_BACK"
		}
	case "APPLYING":
		switch actual {
		case "old":
			next = "ROLLED_BACK"
		case "new":
			next = "COMMITTED"
		}
	case "VERIFYING", "COMMITTED":
		if actual == "new" {
			next = "COMMITTED"
		}
	case "ROLLING_BACK":
		if actual == "new" && rollback != nil {
			if err := rollback(); err != nil {
				break
			}
			actual = markerState(dir)
		}
		if actual == "old" {
			next = "ROLLED_BACK"
		}
	case "ROLLED_BACK":
		if actual == "old" {
			next = "ROLLED_BACK"
		}
	}
	if next != phase {
		if err := writeRecovery(dir, next); err != nil {
			return "NEEDS_INTERVENTION", err
		}
	}
	return next, nil
}

func applyMarkerUntil(dir, stop string) error {
	if err := writeRecovery(dir, "PREPARED"); err != nil || stop == "prepared" {
		return err
	}
	if err := writeRecovery(dir, "APPLYING"); err != nil || stop == "applying" {
		return err
	}
	if err := writeMarker(dir, "new"); err != nil || stop == "side effect" {
		return err
	}
	if err := writeRecovery(dir, "VERIFYING"); err != nil || stop == "verifying" {
		return err
	}
	if markerState(dir) != "new" {
		return errors.New("verification failed")
	}
	return writeRecovery(dir, "COMMITTED")
}

func TestMarkerInterruptionRecovery(t *testing.T) {
	for _, tc := range []struct {
		stop string
		want string
	}{
		{"prepared", "ROLLED_BACK"},
		{"applying", "ROLLED_BACK"},
		{"side effect", "COMMITTED"},
		{"verifying", "COMMITTED"},
		{"finished", "COMMITTED"},
	} {
		t.Run(tc.stop, func(t *testing.T) {
			dir := t.TempDir()
			if err := writeMarker(dir, "old"); err != nil {
				t.Fatal(err)
			}
			if err := applyMarkerUntil(dir, tc.stop); err != nil {
				t.Fatal(err)
			}
			before := markerState(dir)
			for i := 0; i < 2; i++ {
				got, err := recoverMarker(dir, nil)
				if err != nil || got != tc.want || markerState(dir) != before {
					t.Fatalf("recovery result %s, error %v", got, err)
				}
				saved, err := readRecovery(dir)
				if err != nil || saved != tc.want {
					t.Fatal("terminal state not persisted")
				}
			}
		})
	}
}

func TestMarkerRollbackAndUnknown(t *testing.T) {
	for _, tc := range []struct {
		name  string
		phase string
		state string
		fail  bool
		want  string
		calls int
	}{
		{"rollback pending", "ROLLING_BACK", "new", false, "ROLLED_BACK", 1},
		{"rollback already applied", "ROLLING_BACK", "old", false, "ROLLED_BACK", 0},
		{"rollback error", "ROLLING_BACK", "new", true, "NEEDS_INTERVENTION", 1},
		{"unexpected marker", "APPLYING", "unknown", false, "NEEDS_INTERVENTION", 0},
		{"missing marker", "APPLYING", "missing", false, "NEEDS_INTERVENTION", 0},
		{"committed drift", "COMMITTED", "old", false, "NEEDS_INTERVENTION", 0},
		{"intervention sticky", "NEEDS_INTERVENTION", "new", false, "NEEDS_INTERVENTION", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.state != "missing" {
				if err := atomicFixtureWrite(filepath.Join(dir, "marker"), []byte(tc.state), nil, nil); err != nil {
					t.Fatal(err)
				}
			}
			if err := writeRecovery(dir, tc.phase); err != nil {
				t.Fatal(err)
			}
			calls := 0
			rollback := func() error {
				calls++
				if tc.fail {
					return errors.New("injected rollback failure")
				}
				return writeMarker(dir, "old")
			}
			for i := 0; i < 2; i++ {
				got, err := recoverMarker(dir, rollback)
				if err != nil || got != tc.want {
					t.Fatalf("recovery result %s, error %v", got, err)
				}
				saved, err := readRecovery(dir)
				if err != nil || saved != tc.want {
					t.Fatal("recovery state not persisted")
				}
			}
			if calls != tc.calls {
				t.Fatalf("rollback calls %d, want %d", calls, tc.calls)
			}
			if tc.want == "ROLLED_BACK" && markerState(dir) != "old" {
				t.Fatal("rollback did not restore old state")
			}
			if tc.want == "NEEDS_INTERVENTION" && tc.state == "new" && markerState(dir) != "new" {
				t.Fatal("unexpected side effect during intervention")
			}
		})
	}
}

func TestMarkerDamagedJournal(t *testing.T) {
	dir := t.TempDir()
	if err := writeMarker(dir, "new"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "journal.json")
	damaged := []byte("{")
	if err := atomicFixtureWrite(path, damaged, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err := recoverMarker(dir, nil)
	if err == nil || got != "NEEDS_INTERVENTION" || markerState(dir) != "new" {
		t.Fatal("damaged journal was trusted")
	}
	raw, err := readFixtureBounded(path)
	if err != nil || !bytes.Equal(raw, damaged) {
		t.Fatal("damaged evidence overwritten")
	}
}
