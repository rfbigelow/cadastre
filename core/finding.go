package core

import "time"

// FindingState is a finding's lifecycle state. It is derived from decisions
// and evidence on every reconciliation and never set directly (S2.9, D7).
type FindingState string

const (
	StateOpen     FindingState = "open"
	StateResolved FindingState = "resolved"
	StateReopened FindingState = "reopened"
)

// Finding is one atomic divergence, compiler-diagnostic style (S2.9): its
// stable identity, both claims, the evidence it rests on and that
// evidence's fingerprint, and its derived state. Decision is the effective
// adjudication addressing the identity, if any.
type Finding struct {
	ID            FindingID
	RegisterClaim string
	ObservedClaim string
	Evidence      Evidence
	Fingerprint   Fingerprint
	State         FindingState
	Decision      *Decision
}

// Outcome is the effective adjudication's outcome, or "" if there is none.
func (f Finding) Outcome() Outcome {
	if f.Decision == nil {
		return ""
	}
	return f.Decision.Outcome
}

// NeedsAttention reports whether the finding is open or reopened.
func (f Finding) NeedsAttention() bool { return f.State != StateResolved }

// resolves reports whether an effective adjudication resolves a finding with
// the given current fingerprint at time now: the fingerprints match and, for
// a waiver with an expiry, now is before it (design D7). An expiry equal to
// now has passed.
func resolves(d Decision, fp Fingerprint, now time.Time) bool {
	if d.Fingerprint != fp {
		return false
	}
	if d.Outcome == OutcomeWaive && d.HasExpiry() && !now.Before(d.Expiry) {
		return false
	}
	return true
}

// deriveState computes a finding's state from its effective adjudication.
func deriveState(fp Fingerprint, d *Decision, now time.Time) FindingState {
	switch {
	case d == nil:
		return StateOpen
	case resolves(*d, fp, now):
		return StateResolved
	default:
		return StateReopened
	}
}
