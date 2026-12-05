package protocolfixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// A bounded test-only audit model. No free-form messages, raw payloads,
// signatures, credentials, paths, or secrets belong in its event schema.
type fixtureAuditEvent struct {
	RequestID string
	Resource  string
	Subject   string
	Action    string
	Decision  string
	Reason    string
}

type fixtureAuditRecord struct {
	Sequence uint64
	Previous string
	Event    fixtureAuditEvent
	Digest   string
}

type fixtureAudit struct {
	mu           sync.Mutex
	path         string
	records      []fixtureAuditRecord
	blocked      bool
	beforeRename func() error
}

const auditLimit = 64

func validAuditEvent(e fixtureAuditEvent) bool {
	if !fixtureID.MatchString(e.RequestID) || !fixtureResource.MatchString(e.Resource) ||
		!fixtureID.MatchString(e.Subject) || e.Action != "fixture.marker.create" {
		return false
	}
	switch e.Decision {
	case "AUTHORIZED":
		return e.Reason == "VALIDATED"
	case "DENIED":
		return e.Reason == "POLICY"
	case "COMMITTED":
		return e.Reason == "VERIFIED"
	case "NEEDS_INTERVENTION":
		return e.Reason == "UNKNOWN_STATE"
	default:
		return false
	}
}

func auditDigest(r fixtureAuditRecord) (string, error) {
	r.Digest = ""
	raw, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return fixtureDigest(append([]byte("wardpanel/fixture-audit/v1\x00"), raw...)), nil
}

func auditHead(records []fixtureAuditRecord) string {
	if len(records) == 0 {
		return strings.Repeat("0", 64)
	}
	return records[len(records)-1].Digest
}

func encodeAudit(records []fixtureAuditRecord) ([]byte, error) {
	if records == nil || len(records) > auditLimit {
		return nil, errors.New("invalid audit capacity")
	}
	previous := auditHead(nil)
	for i, record := range records {
		digest, err := auditDigest(record)
		if err != nil || !validAuditEvent(record.Event) || record.Sequence != uint64(i+1) ||
			record.Previous != previous || record.Digest != digest {
			return nil, errors.New("invalid audit chain")
		}
		previous = record.Digest
	}
	return json.Marshal(records)
}

// The expected head is supplied independently by the test. The hash chain
// alone cannot detect removal of a suffix or a malicious complete rewrite.
func reopenAudit(path, expectedHead string) (*fixtureAudit, error) {
	raw, err := readFixtureBoundedAudit(path)
	if err != nil {
		return nil, err
	}
	var records []fixtureAuditRecord
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, err
	}
	canonical, err := encodeAudit(records)
	if err != nil || !bytes.Equal(raw, canonical) || auditHead(records) != expectedHead {
		return nil, errors.New("audit integrity failure")
	}
	return &fixtureAudit{path: path, records: records}, nil
}

func readFixtureBoundedAudit(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// A fixed 64-record schema is substantially smaller than this limit.
	const max = 128 * 1024
	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(io.LimitReader(f, max+1)); err != nil {
		return nil, err
	}
	if buffer.Len() > max {
		return nil, errors.New("audit too large")
	}
	return buffer.Bytes(), nil
}

func createAudit(path string) (*fixtureAudit, error) {
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("audit already exists or unavailable")
	}
	if err := atomicFixtureWrite(path, []byte("[]"), nil, nil); err != nil {
		return nil, err
	}
	return reopenAudit(path, auditHead(nil))
}

func (a *fixtureAudit) append(e fixtureAuditEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.blocked {
		return errors.New("audit blocked")
	}
	if !validAuditEvent(e) {
		return errors.New("invalid audit event")
	}
	record := fixtureAuditRecord{
		Sequence: uint64(len(a.records) + 1),
		Previous: auditHead(a.records),
		Event:    e,
	}
	digest, err := auditDigest(record)
	if err != nil {
		return err
	}
	record.Digest = digest
	next := append(append([]fixtureAuditRecord{}, a.records...), record)
	raw, err := encodeAudit(next)
	if err == nil {
		err = atomicFixtureWrite(a.path, raw, a.beforeRename, nil)
	}
	if err != nil {
		a.blocked = true
		return errors.New("audit persistence failed")
	}
	a.records = next
	return nil
}

func auditEvent(t *testing.T) fixtureAuditEvent {
	t.Helper()
	req, err := decodeFixture(validFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	return fixtureAuditEvent{
		RequestID: req.RequestID,
		Resource:  req.ResourceID,
		Subject:   "22222222222222222222222222222222",
		Action:    req.Action,
		Decision:  "AUTHORIZED",
		Reason:    "VALIDATED",
	}
}

func TestAuditSchemaAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.json")
	a, err := createAudit(path)
	if err != nil {
		t.Fatal(err)
	}
	e := auditEvent(t)
	for _, change := range []func(*fixtureAuditEvent){
		func(v *fixtureAuditEvent) { v.RequestID = "invalid" },
		func(v *fixtureAuditEvent) { v.Resource = "invalid" },
		func(v *fixtureAuditEvent) { v.Subject = "invalid" },
		func(v *fixtureAuditEvent) { v.Action = "invalid" },
		func(v *fixtureAuditEvent) { v.Decision = "invalid" },
		func(v *fixtureAuditEvent) { v.Reason = "SYNTHETIC_PRIVATE_PAYLOAD" },
	} {
		bad := e
		change(&bad)
		if err := a.append(bad); err == nil || len(a.records) != 0 {
			t.Fatal("invalid audit event accepted")
		}
	}
	if err := a.append(e); err != nil {
		t.Fatal(err)
	}
	e.Decision, e.Reason = "COMMITTED", "VERIFIED"
	if err := a.append(e); err != nil {
		t.Fatal(err)
	}
	head := auditHead(a.records)
	reopened, err := reopenAudit(path, head)
	if err != nil || len(reopened.records) != 2 {
		t.Fatalf("reopen failed: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("SYNTHETIC_PRIVATE_PAYLOAD")) ||
		bytes.Contains(raw, []byte("ready")) {
		t.Fatal("audit contains disallowed payload")
	}
}

func TestAuditIntegrity(t *testing.T) {
	for _, mode := range []string{"modified", "reordered", "truncated", "unknown field", "missing"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "audit.json")
			a, err := createAudit(path)
			if err != nil {
				t.Fatal(err)
			}
			e := auditEvent(t)
			for i := 0; i < 2; i++ {
				if err := a.append(e); err != nil {
					t.Fatal(err)
				}
			}
			head := auditHead(a.records)
			if mode == "missing" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else {
				switch mode {
				case "modified":
					a.records[0].Event.Subject = "44444444444444444444444444444444"
				case "reordered":
					a.records[0], a.records[1] = a.records[1], a.records[0]
				case "truncated":
					a.records = a.records[:1]
				}
				raw, err := json.Marshal(a.records)
				if err != nil {
					t.Fatal(err)
				}
				if mode == "unknown field" {
					raw = bytes.Replace(raw, []byte(`"Sequence":1`), []byte(`"Sequence":1,"Extra":true`), 1)
				}
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := reopenAudit(path, head); err == nil {
				t.Fatal("invalid audit accepted")
			}
		})
	}
}

// A successful audit intent is a precondition for this synthetic counter.
// It does not implement atomic coupling of a real action and audit outcome.
func TestAuditFailureBlocksAction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.json")
	a, err := createAudit(path)
	if err != nil {
		t.Fatal(err)
	}
	a.beforeRename = func() error { return errors.New("injected audit write failure") }
	actions := 0
	attempt := func() {
		if a.append(auditEvent(t)) == nil {
			actions++
		}
	}
	attempt()
	a.beforeRename = nil
	attempt()
	if actions != 0 || !a.blocked {
		t.Fatal("action proceeded without audit intent")
	}
	reopened, err := reopenAudit(path, auditHead(nil))
	if err != nil || len(reopened.records) != 0 {
		t.Fatalf("failed audit changed durable chain: %v", err)
	}
}

func TestAuditConcurrentAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.json")
	a, err := createAudit(path)
	if err != nil {
		t.Fatal(err)
	}
	e := auditEvent(t)
	const count = 16
	var wg sync.WaitGroup
	results := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- a.append(e)
		}()
	}
	wg.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := reopenAudit(path, auditHead(a.records))
	if err != nil || len(reopened.records) != count {
		t.Fatalf("concurrent chain invalid: %v", err)
	}
}
