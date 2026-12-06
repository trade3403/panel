package authgate

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/trade3403/panel/internal/authprotocol"
	"github.com/trade3403/panel/internal/authstore"
)

type sourceStub struct {
	trusted authprotocol.TrustedContext
	key     authprotocol.TrustedKey
	err     error
}

func (s sourceStub) ResolveApproved(context.Context, authprotocol.Request) (authprotocol.TrustedContext, authprotocol.TrustedKey, error) {
	return s.trusted, s.key, s.err
}

type storeStub struct {
	calls int
	got   authprotocol.Claims
}

func (s *storeStub) ReserveFixtureV2(_ context.Context, c authprotocol.Claims) (authstore.Result, error) {
	s.calls++
	s.got = c
	return authstore.Result{Outcome: authstore.New, State: "AUTHORIZED"}, nil
}

func TestVerifiedReservationBoundary(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 32)
	resource := "fixture-" + id
	request, err := json.Marshal(authprotocol.Request{Version: 1, Action: authprotocol.Action, ResourceID: resource, RequestID: id, Marker: "ready"})
	if err != nil {
		t.Fatal(err)
	}
	c := authprotocol.Claims{Version: 1, KeyID: id, Issuer: authprotocol.Issuer, Audience: authprotocol.Audience, Subject: id, Action: authprotocol.Action, ResourceID: resource, Generation: 1, Policy: 1, RequestID: id, Digest: authprotocol.RequestDigest(request), Nonce: id, Issued: 100, Expires: 130}
	payload, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	sig := ed25519.Sign(priv, append([]byte(authprotocol.Domain), payload...))
	grant, err := json.Marshal(authprotocol.Envelope{Claims: c, Signature: hex.EncodeToString(sig)})
	if err != nil {
		t.Fatal(err)
	}
	source := sourceStub{trusted: authprotocol.TrustedContext{Subject: id, ResourceID: resource, Generation: 1, Policy: 1, Now: 110}, key: authprotocol.TrustedKey{ID: id, PublicKey: pub}}
	for _, name := range []string{"valid", "revoked", "expired", "policy", "approval", "signature", "malformed"} {
		t.Run(name, func(t *testing.T) {
			s := source
			g := grant
			switch name {
			case "revoked":
				s.key.Revoked = true
			case "expired":
				s.trusted.Now = 130
			case "policy":
				s.trusted.Policy = 2
			case "approval":
				s.err = errors.New("not approved")
			case "signature":
				bad := append([]byte(nil), sig...)
				bad[0] ^= 1
				g, err = json.Marshal(authprotocol.Envelope{Claims: c, Signature: hex.EncodeToString(bad)})
				if err != nil {
					t.Fatal(err)
				}
			case "malformed":
				g = []byte("{}")
			}
			store := &storeStub{}
			r, err := Reserve(context.Background(), s, store, request, g)
			if err != nil {
				t.Fatal(err)
			}
			if name == "valid" {
				if store.calls != 1 || store.got != c || r.Outcome != authstore.New {
					t.Fatalf("valid grant not forwarded: %+v %d", r, store.calls)
				}
			} else if store.calls != 0 || r.Outcome != authstore.Denied {
				t.Fatalf("invalid grant forwarded: %+v %d", r, store.calls)
			}
		})
	}
}
