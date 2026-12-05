package authstore

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/trade3403/panel/internal/authprotocol"
)

func sampleClaims() authprotocol.Claims {
	return authprotocol.Claims{
		Version:    1,
		KeyID:      strings.Repeat("a", 32),
		Issuer:     authprotocol.Issuer,
		Audience:   authprotocol.Audience,
		Subject:    strings.Repeat("b", 32),
		Action:     authprotocol.Action,
		ResourceID: "fixture-" + strings.Repeat("c", 32),
		Generation: 1,
		Policy:     1,
		RequestID:  strings.Repeat("d", 32),
		Digest:     strings.Repeat("e", 64),
		Nonce:      strings.Repeat("f", 32),
	}
}

func TestReservationInputBounds(t *testing.T) {
	good := sampleClaims()
	if !validReservation(good) {
		t.Fatal("valid reservation fields rejected")
	}
	for _, tc := range []struct {
		name   string
		change func(*authprotocol.Claims)
	}{
		{"version", func(c *authprotocol.Claims) { c.Version = 0 }},
		{"action", func(c *authprotocol.Claims) { c.Action = "other" }},
		{"issuer", func(c *authprotocol.Claims) { c.Issuer = "other" }},
		{"audience", func(c *authprotocol.Claims) { c.Audience = "other" }},
		{"key", func(c *authprotocol.Claims) { c.KeyID = "" }},
		{"subject", func(c *authprotocol.Claims) { c.Subject = "" }},
		{"resource", func(c *authprotocol.Claims) { c.ResourceID = "real" }},
		{"request", func(c *authprotocol.Claims) { c.RequestID = "" }},
		{"digest", func(c *authprotocol.Claims) { c.Digest = "" }},
		{"nonce", func(c *authprotocol.Claims) { c.Nonce = "" }},
		{"zero generation", func(c *authprotocol.Claims) { c.Generation = 0 }},
		{"generation overflow", func(c *authprotocol.Claims) { c.Generation = math.MaxInt64 + 1 }},
		{"zero policy", func(c *authprotocol.Claims) { c.Policy = 0 }},
		{"policy overflow", func(c *authprotocol.Claims) { c.Policy = math.MaxInt64 + 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := good
			tc.change(&bad)
			if validReservation(bad) {
				t.Fatal("invalid reservation fields accepted")
			}
			result, err := NewStore(nil).ReserveVerified(context.Background(), bad)
			if err != nil || result.Outcome != Denied || result.State != "" {
				t.Fatal("invalid input reached database")
			}
		})
	}
}

func TestMissingDatabaseFailsClosed(t *testing.T) {
	for _, s := range []*Store{nil, NewStore(nil)} {
		result, err := s.ReserveVerified(context.Background(), sampleClaims())
		if err != ErrUnavailable || result.Outcome != Unavailable || result.State != "" {
			t.Fatal("missing database reported success")
		}
	}
}

func TestSQLiteRevisionComparison(t *testing.T) {
	for _, tc := range []struct {
		name    string
		stored  int64
		claimed uint64
		want    bool
	}{
		{"match", 1, 1, true},
		{"different", 2, 1, false},
		{"zero", 0, 0, false},
		{"negative", -1, math.MaxUint64, false},
		{"signed minimum", math.MinInt64, uint64(1) << 63, false},
		{"signed maximum", math.MaxInt64, math.MaxInt64, true},
		{"unsigned overflow", math.MaxInt64, uint64(1) << 63, false},
		{"unsigned maximum", math.MaxInt64, math.MaxUint64, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchesSQLiteRevision(tc.stored, tc.claimed); got != tc.want {
				t.Fatalf("comparison = %t, want %t", got, tc.want)
			}
		})
	}
}
