// Package protocolfixture contains test-only A2 design experiments.
// It is not linked into panel-api and cannot perform any system operation.
package protocolfixture

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"testing"
)

const maxFixtureBytes = 512

var fixtureID = regexp.MustCompile(`^[0-9a-f]{32}$`)
var fixtureResource = regexp.MustCompile(`^fixture-[0-9a-f]{32}$`)

type fixtureRequest struct {
	Version    int    `json:"version"`
	Action     string `json:"action"`
	ResourceID string `json:"resource_id"`
	RequestID  string `json:"request_id"`
	Marker     string `json:"marker"`
}

// decodeFixture accepts one canonical representation only. Comparing the
// complete re-encoded typed value rejects duplicate keys, unknown fields,
// alternate field spellings, missing fields, noncanonical escapes and suffixes.
func decodeFixture(raw []byte) (fixtureRequest, error) {
	var req fixtureRequest
	if len(raw) == 0 || len(raw) > maxFixtureBytes {
		return req, errors.New("fixture size")
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		return req, errors.New("fixture syntax")
	}
	if req.Version != 1 || req.Action != "fixture.marker.create" ||
		!fixtureResource.MatchString(req.ResourceID) ||
		!fixtureID.MatchString(req.RequestID) || req.Marker != "ready" {
		return req, errors.New("fixture schema")
	}
	canonical, err := json.Marshal(req)
	if err != nil || !bytes.Equal(raw, canonical) {
		return req, errors.New("fixture canonical encoding")
	}
	return req, nil
}

func validFixture(t testing.TB) []byte {
	t.Helper()
	req := fixtureRequest{
		Version:    1,
		Action:     "fixture.marker.create",
		ResourceID: "fixture-" + hex.EncodeToString(make([]byte, 16)),
		RequestID:  "11111111111111111111111111111111",
		Marker:     "ready",
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestCanonicalFixture(t *testing.T) {
	raw := validFixture(t)
	if _, err := decodeFixture(raw); err != nil {
		t.Fatal(err)
	}
	cases := map[string][]byte{
		"duplicate":         bytes.Replace(raw, []byte(`"version":1`), []byte(`"version":1,"version":1`), 1),
		"unknown":           bytes.Replace(raw, []byte(`"version":1`), []byte(`"version":1,"extra":true`), 1),
		"alternate case":    bytes.Replace(raw, []byte(`"version"`), []byte(`"Version"`), 1),
		"unsupported":       bytes.Replace(raw, []byte(`"version":1`), []byte(`"version":2`), 1),
		"missing":           bytes.Replace(raw, []byte(`"marker":"ready"`), []byte(`"other":"ready"`), 1),
		"wrong action":      bytes.Replace(raw, []byte("fixture.marker.create"), []byte("fixture.marker.delete"), 1),
		"wrong resource":    bytes.Replace(raw, []byte("fixture-"), []byte("real-"), 1),
		"wrong request id":  bytes.Replace(raw, []byte("11111111111111111111111111111111"), []byte("other"), 1),
		"wrong marker":      bytes.Replace(raw, []byte("ready"), []byte("other"), 1),
		"alternate escape":  bytes.Replace(raw, []byte("ready"), []byte(`re\u0061dy`), 1),
		"invalid utf8":      bytes.Replace(raw, []byte("ready"), []byte{0xff}, 1),
		"nested":            bytes.Replace(raw, []byte(`"ready"`), []byte(`{"value":"ready"}`), 1),
		"whitespace":        append([]byte(" "), raw...),
		"trailing":          append(append([]byte{}, raw...), []byte("{}")...),
		"oversize":          bytes.Repeat([]byte("x"), maxFixtureBytes+1),
		"empty":             nil,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeFixture(input); err == nil {
				t.Fatal("accepted invalid fixture")
			}
		})
	}
}

func FuzzFixtureCanonical(f *testing.F) {
	f.Add(validFixture(f))
	f.Add([]byte(`{"version":1,"version":1}`))
	f.Add([]byte{0xff})
	f.Fuzz(func(t *testing.T, raw []byte) {
		req, err := decodeFixture(raw)
		if err != nil {
			return
		}
		canonical, err := json.Marshal(req)
		if err != nil || !bytes.Equal(raw, canonical) {
			t.Fatal("accepted noncanonical fixture")
		}
		if req.Version != 1 || req.Action != "fixture.marker.create" ||
			!fixtureResource.MatchString(req.ResourceID) ||
			!fixtureID.MatchString(req.RequestID) || req.Marker != "ready" {
			t.Fatal("accepted invalid schema")
		}
	})
}
