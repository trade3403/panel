// Package authstate defines a disconnected, non-privileged checkpoint model.
package authstate

type State string

const (
	Authorized        State = "AUTHORIZED"
	Precheck          State = "PRECHECK"
	Prepared          State = "PREPARED"
	Applying          State = "APPLYING"
	Verifying         State = "VERIFYING"
	Committed         State = "COMMITTED"
	RollingBack       State = "ROLLING_BACK"
	RolledBack        State = "ROLLED_BACK"
	NeedsIntervention State = "NEEDS_INTERVENTION"
)

// CanTransition checks legal edges, not evidence of an actual checkpoint.
func CanTransition(from, to State) bool {
	switch from {
	case Authorized:
		return to == Precheck || to == RollingBack
	case Precheck:
		return to == Prepared || to == RollingBack
	case Prepared:
		return to == Applying || to == RollingBack
	case Applying:
		return to == Verifying || to == RollingBack || to == NeedsIntervention
	case Verifying:
		return to == Committed || to == RollingBack || to == NeedsIntervention
	case RollingBack:
		return to == RolledBack || to == NeedsIntervention
	default:
		return false
	}
}

// MayReleaseLock is necessary but not sufficient: verified durable completion
// and atomic audit persistence are also required. This function releases nothing.
func MayReleaseLock(state State) bool {
	return state == Committed || state == RolledBack
}
