package authstore

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/trade3403/panel/internal/authstate"
)

func TestCheckpointAdapterInput(t *testing.T) {
	s := NewCheckpointStore(nil)
	id := strings.Repeat("a", 32)
	for _, tc := range []struct {
		id       string
		revision int64
		from, to authstate.State
	}{
		{"", 1, authstate.Authorized, authstate.Precheck},
		{id, 0, authstate.Authorized, authstate.Precheck},
		{id, math.MaxInt64, authstate.Authorized, authstate.Precheck},
		{id, 1, authstate.Authorized, authstate.Committed},
	} {
		if ok, err := s.AdvanceFixture(context.Background(), tc.id, tc.revision, tc.from, tc.to); ok || err != nil {
			t.Fatalf("invalid input accepted: %t %v", ok, err)
		}
	}
	if ok, err := s.AdvanceFixture(context.Background(), id, 1, authstate.Authorized, authstate.Precheck); ok || err != ErrUnavailable {
		t.Fatalf("missing database: %t %v", ok, err)
	}
}
