package authstate

import "testing"

func TestTransitionMatrix(t *testing.T) {
	states := []State{Authorized, Precheck, Prepared, Applying, Verifying, Committed, RollingBack, RolledBack, NeedsIntervention, "", "UNKNOWN", "REQUESTED"}
	allowed := map[State][]State{
		Authorized:  {Precheck, RollingBack},
		Precheck:    {Prepared, RollingBack},
		Prepared:    {Applying, RollingBack},
		Applying:    {Verifying, RollingBack, NeedsIntervention},
		Verifying:   {Committed, RollingBack, NeedsIntervention},
		RollingBack: {RolledBack, NeedsIntervention},
	}
	for _, from := range states {
		for _, to := range states {
			want := false
			for _, next := range allowed[from] {
				if to == next {
					want = true
				}
			}
			if got := CanTransition(from, to); got != want {
				t.Errorf("%q -> %q: got %t, want %t", from, to, got, want)
			}
		}
	}
}

func TestLockReleaseBoundary(t *testing.T) {
	for _, state := range []State{Authorized, Precheck, Prepared, Applying, Verifying, RollingBack, NeedsIntervention, "", "UNKNOWN", "REQUESTED"} {
		if MayReleaseLock(state) {
			t.Errorf("unsafe lock release eligibility: %q", state)
		}
	}
	for _, state := range []State{Committed, RolledBack} {
		if !MayReleaseLock(state) {
			t.Errorf("verified terminal state not eligible: %q", state)
		}
	}
}
