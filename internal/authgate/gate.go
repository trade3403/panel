// Package authgate is an isolated fixture composition candidate, not a service.
package authgate

import (
	"context"

	"github.com/trade3403/panel/internal/authprotocol"
	"github.com/trade3403/panel/internal/authstore"
)

// TrustedSource must independently authenticate the peer, evaluate policy,
// and select a trusted key. No client-supplied identity or time is trusted.
type TrustedSource interface {
	ResolveApproved(context.Context, authprotocol.Request) (authprotocol.TrustedContext, authprotocol.TrustedKey, error)
}

type Reservation interface {
	ReserveFixtureV2(context.Context, authprotocol.Claims) (authstore.Result, error)
}

// Reserve verifies the exact request and grant before calling the fixture
// reservation adapter. Its result is never authority to execute an action.
func Reserve(ctx context.Context, source TrustedSource, store Reservation, request, grant []byte) (authstore.Result, error) {
	denied := authstore.Result{Outcome: authstore.Denied}
	if source == nil || store == nil {
		return authstore.Result{Outcome: authstore.Unavailable}, authstore.ErrUnavailable
	}
	r, err := authprotocol.DecodeRequest(request)
	if err != nil {
		return denied, nil
	}
	if _, err := authprotocol.DecodeEnvelope(grant); err != nil {
		return denied, nil
	}
	trusted, key, err := source.ResolveApproved(ctx, r)
	if err != nil {
		return denied, nil
	}
	claims, err := authprotocol.Verify(request, grant, trusted, key)
	if err != nil {
		return denied, nil
	}
	return store.ReserveFixtureV2(ctx, claims)
}
