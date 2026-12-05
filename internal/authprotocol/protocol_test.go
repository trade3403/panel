package authprotocol

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func marshal(t testing.TB, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func vector(t testing.TB) ([]byte, Envelope, TrustedContext, TrustedKey, ed25519.PrivateKey) {
	t.Helper()
	r := Request{
		Version:    1,
		Action:     Action,
		ResourceID: "fixture-" + strings.Repeat("a", 32),
		RequestID:  strings.Repeat("b", 32),
		Marker:     "ready",
	}
	raw := marshal(t, r)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ctx := TrustedContext{
		Subject:    strings.Repeat("c", 32),
		ResourceID: r.ResourceID,
		Generation: 1,
		Policy:     1,
		Now:        1800000000,
	}
	key := TrustedKey{ID: strings.Repeat("d", 32), PublicKey: pub}
	c := Claims{
		Version:    1,
		KeyID:      key.ID,
		Issuer:     Issuer,
		Audience:   Audience,
		Subject:    ctx.Subject,
		Action:     Action,
		ResourceID: r.ResourceID,
		Generation: ctx.Generation,
		Policy:     ctx.Policy,
		RequestID:  r.RequestID,
		Digest:     RequestDigest(raw),
		Nonce:      strings.Repeat("e", 32),
		Issued:     ctx.Now,
		Expires:    ctx.Now + MaxLifetime,
	}
	return raw, signed(t, c, priv), ctx, key, priv
}

func signed(t testing.TB, c Claims, priv ed25519.PrivateKey) Envelope {
	t.Helper()
	// Tests can sign invalid claims too, to prove verification fails closed.
	payload := append([]byte(Domain), marshal(t, c)...)
	return Envelope{Claims: c, Signature: hex.EncodeToString(ed25519.Sign(priv, payload))}
}

func TestVerifyRawProtocol(t *testing.T) {
	raw, e, ctx, key, priv := vector(t)
	wire := marshal(t, e)
	if got, err := Verify(raw, wire, ctx, key); err != nil || got != e.Claims {
		t.Fatal("valid vector denied")
	}
	for _, tc := range []struct {
		name string
		wire []byte
	}{
		{"duplicate", bytes.Replace(wire, []byte(`"version":1`), []byte(`"version":1,"version":1`), 1)},
		{"unknown", bytes.Replace(wire, []byte(`"version":1`), []byte(`"version":1,"extra":0`), 1)},
		{"case", bytes.Replace(wire, []byte(`"claims"`), []byte(`"Claims"`), 1)},
		{"trailing", append(append([]byte{}, wire...), ' ')},
		{"missing", bytes.Replace(wire, []byte(`"nonce"`), []byte(`"other"`), 1)},
		{"oversize", bytes.Repeat([]byte("x"), MaxGrant+1)},
		{"bad utf8", bytes.Replace(wire, []byte(Issuer), []byte{0xff}, 1)},
		{"signature altered", marshal(t, Envelope{Claims: e.Claims, Signature: strings.Repeat("0", 128)})},
		{"signature short", marshal(t, Envelope{Claims: e.Claims, Signature: "00"})},
		{"signature uppercase", marshal(t, Envelope{Claims: e.Claims, Signature: strings.Repeat("A", 128)})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := Verify(raw, tc.wire, ctx, key); err != ErrDenied || got != (Claims{}) {
				t.Fatal("invalid wire accepted")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*Claims)
	}{
		{"subject", func(c *Claims) { c.Subject = strings.Repeat("f", 32) }},
		{"resource", func(c *Claims) { c.ResourceID = "fixture-" + strings.Repeat("f", 32) }},
		{"generation", func(c *Claims) { c.Generation++ }},
		{"policy", func(c *Claims) { c.Policy++ }},
		{"request", func(c *Claims) { c.RequestID = strings.Repeat("f", 32) }},
		{"digest", func(c *Claims) { c.Digest = strings.Repeat("f", 64) }},
		{"audience", func(c *Claims) { c.Audience = "other" }},
		{"issuer", func(c *Claims) { c.Issuer = "other" }},
		{"expired", func(c *Claims) { c.Issued--; c.Expires = ctx.Now }},
		{"future", func(c *Claims) { c.Issued++; c.Expires++ }},
		{"long lifetime", func(c *Claims) { c.Expires++ }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := e.Claims
			tc.change(&c)
			if _, err := Verify(raw, marshal(t, signed(t, c, priv)), ctx, key); err != ErrDenied {
				t.Fatal("wrong signed binding accepted")
			}
		})
	}
	t.Run("revoked key", func(t *testing.T) {
		revoked := key
		revoked.Revoked = true
		if _, err := Verify(raw, wire, ctx, revoked); err != ErrDenied {
			t.Fatal("revoked key accepted")
		}
	})
	t.Run("unknown key", func(t *testing.T) {
		unknown := key
		unknown.ID = strings.Repeat("f", 32)
		if _, err := Verify(raw, wire, ctx, unknown); err != ErrDenied {
			t.Fatal("unknown key accepted")
		}
	})
	t.Run("missing trust context", func(t *testing.T) {
		if _, err := Verify(raw, wire, TrustedContext{}, key); err != ErrDenied {
			t.Fatal("missing trusted context accepted")
		}
	})
	t.Run("noncanonical request", func(t *testing.T) {
		if _, err := Verify(append([]byte(" "), raw...), wire, ctx, key); err != ErrDenied {
			t.Fatal("noncanonical request accepted")
		}
	})
	t.Run("foreign signing domain", func(t *testing.T) {
		bad := e
		bad.Signature = hex.EncodeToString(ed25519.Sign(priv, marshal(t, e.Claims)))
		if _, err := Verify(raw, marshal(t, bad), ctx, key); err != ErrDenied {
			t.Fatal("unsigned domain accepted")
		}
	})
}

func FuzzRawEnvelope(f *testing.F) {
	raw, e, ctx, key, _ := vector(f)
	f.Add(marshal(f, e))
	f.Add([]byte(`{"claims":{},"claims":{}}`))
	f.Add([]byte{0xff})
	f.Fuzz(func(t *testing.T, wire []byte) {
		decoded, err := DecodeEnvelope(wire)
		if err == nil && !bytes.Equal(marshal(t, decoded), wire) {
			t.Fatal("accepted noncanonical envelope")
		}
		got, err := Verify(raw, wire, ctx, key)
		if err == nil && got != e.Claims {
			t.Fatal("unexpected verified claims")
		}
	})
}

func FuzzRawRequest(f *testing.F) {
	raw, _, _, _, _ := vector(f)
	f.Add(raw)
	f.Add([]byte(`{"version":1,"version":1}`))
	f.Add([]byte{0xff})
	f.Fuzz(func(t *testing.T, input []byte) {
		r, err := DecodeRequest(input)
		if err == nil && (!bytes.Equal(marshal(t, r), input) || r.Action != Action || r.Version != 1) {
			t.Fatal("accepted invalid request")
		}
	})
}
