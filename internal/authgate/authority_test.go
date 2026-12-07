package authgate

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
)

func TestFixtureAuthorityLifecycle(t *testing.T) {
	id := strings.Repeat("a", 32)
	k2 := strings.Repeat("b", 32)
	resource := "fixture-" + id
	a, err := NewFixtureAuthority(id, func() time.Time { return time.Unix(110, 0) })
	if err != nil {
		t.Fatal(err)
	}
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	r := authprotocol.Request{Version: 1, Action: authprotocol.Action, ResourceID: resource, RequestID: id, Marker: "ready"}
	ctx := context.Background()
	if _, _, err := a.ResolveApproved(ctx, r); err == nil {
		t.Fatal("unapproved resource")
	}
	if err := a.RegisterKey(id, pub); err != nil {
		t.Fatal(err)
	}
	if err := a.RegisterKey(id, pub); err == nil {
		t.Fatal("duplicate key")
	}
	if err := a.ApproveResource(resource, 1, 1, id); err != nil {
		t.Fatal(err)
	}
	original := pub[0]
	pub[0] ^= 1
	trusted, key, err := a.ResolveApproved(ctx, r)
	if err != nil || trusted.Subject != id || trusted.Now != 110 || key.PublicKey[0] != original {
		t.Fatal("invalid trusted snapshot")
	}
	key.PublicKey[0] ^= 1
	_, key, err = a.ResolveApproved(ctx, r)
	if err != nil || key.PublicKey[0] != original {
		t.Fatal("mutable key snapshot")
	}
	if err := a.RevokeKey(id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.ResolveApproved(ctx, r); err == nil {
		t.Fatal("revoked key accepted")
	}
	if err := a.RegisterKey(id, pub); err == nil {
		t.Fatal("revoked key reused")
	}
	if err := a.RegisterKey(k2, pub); err != nil {
		t.Fatal(err)
	}
	if err := a.ApproveResource(resource, 1, 1, k2); err == nil {
		t.Fatal("approval revision reused")
	}
	if err := a.ApproveResource(resource, 1, 2, k2); err != nil {
		t.Fatal(err)
	}
	trusted, key, err = a.ResolveApproved(ctx, r)
	if err != nil || trusted.Policy != 2 || key.ID != k2 {
		t.Fatal("rotation not applied")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := a.ResolveApproved(cancelled, r); err == nil {
		t.Fatal("cancelled request accepted")
	}
}
