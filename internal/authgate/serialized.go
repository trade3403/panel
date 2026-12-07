package authgate

import (
	"context"

	"github.com/trade3403/panel/internal/authprotocol"
	"github.com/trade3403/panel/internal/authstore"
)

// ReserveSerialized holds the fixture authority read lock through the
// reservation response. Revocation and approval updates on this instance
// cannot interleave with verification and reservation. The store must not
// call back into the authority and must honor context cancellation.
// This is not a distributed transaction or permission to execute.
func (a *FixtureAuthority) ReserveSerialized(ctx context.Context, store Reservation, request, grant []byte) (authstore.Result, error) {
	if a == nil || store == nil {
		return authstore.Result{Outcome: authstore.Unavailable}, authstore.ErrUnavailable
	}
	denied := authstore.Result{Outcome: authstore.Denied}
	r, err := authprotocol.DecodeRequest(request)
	if err != nil {
		return denied, nil
	}
	if _, err := authprotocol.DecodeEnvelope(grant); err != nil {
		return denied, nil
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	trusted, key, err := a.resolveLocked(ctx, r)
	if err != nil {
		return denied, nil
	}
	claims, err := authprotocol.Verify(request, grant, trusted, key)
	if err != nil || ctx.Err() != nil {
		return denied, nil
	}
	return store.ReserveFixtureV2(ctx, claims)
}
