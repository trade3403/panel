package protocolfixture

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
)

// Test-only claims. No runtime signer, key store, authorization service or
// executor exists. Callers in this experiment supply trusted fixture values.
type fixtureGrant struct {
	Version    int    `json:"version"`
	KeyID      string `json:"key_id"`
	Issuer     string `json:"issuer"`
	Audience   string `json:"audience"`
	Subject    string `json:"subject"`
	Action     string `json:"action"`
	ResourceID string `json:"resource_id"`
	Generation uint64 `json:"generation"`
	Policy     uint64 `json:"policy"`
	RequestID  string `json:"request_id"`
	Digest     string `json:"digest"`
	Nonce      string `json:"nonce"`
	Issued     int64  `json:"issued_at"`
	Expires    int64  `json:"expires_at"`
}

func fixtureDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func grantBytes(g fixtureGrant) []byte {
	// All fields are fixed primitive Go types; Marshal cannot fail.
	payload, err := json.Marshal(g)
	if err != nil {
		panic(err)
	}
	return append([]byte("wardpanel/fixture-grant/v1\x00"), payload...)
}

func verifyFixtureGrant(raw []byte, g fixtureGrant, sig []byte, pub ed25519.PublicKey, now int64, subject string, generation, policy uint64) bool {
	req, err := decodeFixture(raw)
	if err != nil || len(pub) != ed25519.PublicKeySize || len(sig) != ed25519.SignatureSize {
		return false
	}
	if g.Version != 1 || g.KeyID != "fixture-key-1" || g.Issuer != "fixture-authz" || g.Audience != "fixture-exec" ||
		!fixtureID.MatchString(subject) || g.Subject != subject || g.Action != req.Action || g.ResourceID != req.ResourceID ||
		generation == 0 || g.Generation != generation || policy == 0 || g.Policy != policy ||
		g.RequestID != req.RequestID || g.Digest != fixtureDigest(raw) || !fixtureID.MatchString(g.Nonce) {
		return false
	}
	// Use bounded positive Unix seconds before arithmetic. No clock skew is
	// granted by this prototype. At expiry the grant is already invalid.
	const maxTime = int64(253402300799)
	if now <= 0 || now > maxTime || g.Issued <= 0 || g.Issued > now || g.Expires > maxTime ||
		g.Expires <= now || g.Expires <= g.Issued || g.Expires-g.Issued > 60 {
		return false
	}
	return ed25519.Verify(pub, grantBytes(g), sig)
}

func TestFixtureGrantBinding(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw := validFixture(t)
	req, err := decodeFixture(raw)
	if err != nil {
		t.Fatal(err)
	}
	const now = int64(1800000000)
	const subject = "22222222222222222222222222222222"
	g := fixtureGrant{
		Version:    1,
		KeyID:      "fixture-key-1",
		Issuer:     "fixture-authz",
		Audience:   "fixture-exec",
		Subject:    subject,
		Action:     req.Action,
		ResourceID: req.ResourceID,
		Generation: 1,
		Policy:     1,
		RequestID:  req.RequestID,
		Digest:     fixtureDigest(raw),
		Nonce:      "33333333333333333333333333333333",
		Issued:     now,
		Expires:    now + 60,
	}
	sig := ed25519.Sign(priv, grantBytes(g))
	verify := func(v fixtureGrant, s []byte) bool {
		return verifyFixtureGrant(raw, v, s, pub, now, subject, 1, 1)
	}
	if !verify(g, sig) {
		t.Fatal("valid fixture grant rejected")
	}
	mutations := []struct {
		name   string
		change func(*fixtureGrant)
	}{
		{"version", func(v *fixtureGrant) { v.Version = 2 }},
		{"key", func(v *fixtureGrant) { v.KeyID = "unknown" }},
		{"issuer", func(v *fixtureGrant) { v.Issuer = "other" }},
		{"audience", func(v *fixtureGrant) { v.Audience = "other" }},
		{"subject", func(v *fixtureGrant) { v.Subject = req.RequestID }},
		{"action", func(v *fixtureGrant) { v.Action = "other" }},
		{"resource", func(v *fixtureGrant) { v.ResourceID = "fixture-" + req.RequestID }},
		{"generation", func(v *fixtureGrant) { v.Generation++ }},
		{"policy", func(v *fixtureGrant) { v.Policy++ }},
		{"request", func(v *fixtureGrant) { v.RequestID = subject }},
		{"digest", func(v *fixtureGrant) { v.Digest = "wrong" }},
		{"nonce", func(v *fixtureGrant) { v.Nonce = "wrong" }},
		{"future", func(v *fixtureGrant) { v.Issued = now + 1 }},
		{"expiry", func(v *fixtureGrant) { v.Expires = now }},
		{"lifetime", func(v *fixtureGrant) { v.Expires = now + 61 }},
		{"negative", func(v *fixtureGrant) { v.Issued = -1 }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			bad := g
			tc.change(&bad)
			// Even a correctly signed grant with the wrong binding is denied.
			if verify(bad, ed25519.Sign(priv, grantBytes(bad))) || verify(bad, sig) {
				t.Fatal("invalid grant accepted")
			}
		})
	}
	t.Run("tampered signature", func(t *testing.T) {
		bad := append([]byte(nil), sig...)
		bad[0] ^= 1
		if verify(g, bad) || verify(g, sig[:len(sig)-1]) {
			t.Fatal("invalid signature accepted")
		}
	})
	t.Run("wrong public key", func(t *testing.T) {
		other, _, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if verifyFixtureGrant(raw, g, sig, other, now, subject, 1, 1) ||
			verifyFixtureGrant(raw, g, sig, nil, now, subject, 1, 1) {
			t.Fatal("untrusted key accepted")
		}
	})
	t.Run("changed request", func(t *testing.T) {
		other := req
		other.RequestID = subject
		encoded, err := json.Marshal(other)
		if err != nil {
			t.Fatal(err)
		}
		if verifyFixtureGrant(encoded, g, sig, pub, now, subject, 1, 1) {
			t.Fatal("different request accepted")
		}
	})
}
