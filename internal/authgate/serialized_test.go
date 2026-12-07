package authgate

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/trade3403/panel/internal/authprotocol"
	"github.com/trade3403/panel/internal/authstore"
)

type blockingReservation struct {
	entered chan struct{}
	release chan struct{}
}

func (s *blockingReservation) ReserveFixtureV2(ctx context.Context, _ authprotocol.Claims) (authstore.Result, error) {
	close(s.entered)
	select {
	case <-s.release:
		return authstore.Result{Outcome: authstore.New, State: "AUTHORIZED"}, nil
	case <-ctx.Done():
		return authstore.Result{Outcome: authstore.Unavailable}, authstore.ErrUnavailable
	}
}

func TestSerializedRevocation(t *testing.T) {
	id := strings.Repeat("a", 32)
	resource := "fixture-" + id
	a, err := NewFixtureAuthority(id, func() time.Time { return time.Unix(110, 0) })
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RegisterKey(id, pub); err != nil {
		t.Fatal(err)
	}
	if err := a.ApproveResource(resource, 1, 1, id); err != nil {
		t.Fatal(err)
	}
	marshal := func(v any) []byte {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	request := marshal(authprotocol.Request{Version: 1, Action: authprotocol.Action, ResourceID: resource, RequestID: id, Marker: "ready"})
	c := authprotocol.Claims{Version: 1, KeyID: id, Issuer: authprotocol.Issuer, Audience: authprotocol.Audience, Subject: id, Action: authprotocol.Action, ResourceID: resource, Generation: 1, Policy: 1, RequestID: id, Digest: authprotocol.RequestDigest(request), Nonce: id, Issued: 100, Expires: 130}
	grant := marshal(authprotocol.Envelope{Claims: c, Signature: hex.EncodeToString(ed25519.Sign(priv, append([]byte(authprotocol.Domain), marshal(c)...)))})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store := &blockingReservation{entered: make(chan struct{}), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		r, err := a.ReserveSerialized(ctx, store, request, grant)
		if err == nil && r.Outcome != authstore.New {
			err = authprotocol.ErrDenied
		}
		done <- err
	}()
	select {
	case <-store.entered:
	case <-ctx.Done():
		t.Fatal("reservation never entered")
	}
	// TryLock is deterministic evidence that the reservation holds a read lock.
	if a.mu.TryLock() {
		a.mu.Unlock()
		t.Fatal("authority unlocked during reservation")
	}
	revoked := make(chan error, 1)
	go func() { revoked <- a.RevokeKey(id) }()
	close(store.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := <-revoked; err != nil {
		t.Fatal(err)
	}
	next := &storeStub{}
	r, err := a.ReserveSerialized(ctx, next, request, grant)
	if err != nil || r.Outcome != authstore.Denied || next.calls != 0 {
		t.Fatalf("revoked grant forwarded: %+v %v", r, err)
	}
}
