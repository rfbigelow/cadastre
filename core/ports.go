package core

import (
	"context"
	"errors"
	"time"
)

// Surveyor is the input port: anything that can observe the estate into a
// running survey. Implementations record observations and payloads, and mark
// their own scopes covered or failed; a scope failure is recorded, never
// fatal (S2.18). Core never sees the concrete source.
type Surveyor interface {
	Survey(ctx context.Context, s *Survey) error
}

// FactRow is one change-log row: a fact value valid over an interval of
// survey time. A nil ValidTo means the row is currently valid (S2.19).
type FactRow struct {
	Subject   ParcelIdentity
	Key       FactKey
	Canonical string
	Scope     Scope
	ValidFrom time.Time
	ValidTo   *time.Time
}

// SurveyedFact names one surveyed fact of one parcel.
type SurveyedFact struct {
	Subject ParcelIdentity
	Key     FactKey
}

// FactChange is one entry in a diff between two survey times. An empty Old
// means the fact was first asserted in the window; an empty New means it
// ceased to be asserted.
type FactChange struct {
	Subject ParcelIdentity
	Key     FactKey
	Old     string
	New     string
}

// SurveyMeta describes a persisted survey: when it ran and what it covered.
type SurveyMeta struct {
	StartedAt time.Time
	Coverage  map[Scope]CoverageStatus
}

// FailedScopes lists the scopes the survey attempted but could not cover.
func (m SurveyMeta) FailedScopes() []Scope {
	var out []Scope
	for sc, st := range m.Coverage {
		if st == Failed {
			out = append(out, sc)
		}
	}
	return out
}

// Complete reports whether every attempted scope succeeded.
func (m SurveyMeta) Complete() bool {
	return len(m.Coverage) > 0 && len(m.FailedScopes()) == 0
}

// Store is the persistence port. Implementations own the change-log write
// discipline (unchanged facts are not re-stored; changed facts close and
// open rows) and must make SaveSurvey transactional: a failed save leaves no
// partial survey (S2.19, survey spec).
type Store interface {
	// SaveSurvey persists a finished survey: its coverage, observations,
	// raw payloads, and the closures core computed for it. Every open row of
	// an absent parcel is closed and its existence asserted false. The open
	// row of each unreported fact is closed and nothing opens in its place
	// (close-unreported-facts D3).
	SaveSurvey(ctx context.Context, s *Survey, absent []ParcelIdentity, unreported []SurveyedFact) error

	// OpenExistence returns, per scope, the subjects whose existence row is
	// currently valid with value true. Core uses it to compute absence.
	OpenExistence(ctx context.Context) (map[Scope][]ParcelIdentity, error)

	// CurrentFacts returns every currently valid fact row.
	CurrentFacts(ctx context.Context) ([]FactRow, error)

	// LatestSurvey returns the most recent survey, or nil if the estate has
	// never been surveyed.
	LatestSurvey(ctx context.Context) (*SurveyMeta, error)

	// Diff reports fact changes between two survey times (from exclusive,
	// to inclusive), answered from the change-log alone (S2.19).
	Diff(ctx context.Context, from, to time.Time) ([]FactChange, error)

	// RawPayload returns the payload recorded for a subject in the survey
	// started at surveyAt.
	RawPayload(ctx context.Context, subject ParcelIdentity, surveyAt time.Time) ([]byte, error)
}

// DecisionLog is the persistence port for the decision stream (design D9):
// the second ground-truth stream beside the observation change-log. It is
// append-only by contract (E6.3): there is no update or delete. Append must
// be atomic, so a failed append leaves no decision behind.
//
// Times are normalized to UTC at microsecond precision on Append, and the
// returned decision carries the normalized values, so the decision Append
// returns equals the one All later returns. Sequences are strictly
// increasing but not necessarily contiguous: a failed append may consume one.
type DecisionLog interface {
	// Append records a decision, assigning its sequence, and returns it.
	Append(ctx context.Context, d Decision) (Decision, error)

	// AppendAll records decisions atomically, in slice order: every decision is
	// logged with strictly increasing sequences, or none is. It normalizes and
	// returns the decisions exactly as Append does. An empty slice succeeds and
	// changes nothing.
	AppendAll(ctx context.Context, ds []Decision) ([]Decision, error)

	// All returns every decision in sequence order.
	All(ctx context.Context) ([]Decision, error)
}

// ErrNoDecisionLog is returned by NoDecisions on any append.
var ErrNoDecisionLog = errors.New("no decision log is configured; decisions cannot be recorded")

// NoDecisions is an explicitly empty decision log: All is empty and Append
// fails with ErrNoDecisionLog. It is for tests and for compositions that want
// no decision log.
type NoDecisions struct{}

func (NoDecisions) Append(context.Context, Decision) (Decision, error) {
	return Decision{}, ErrNoDecisionLog
}

// AppendAll accepts an empty batch and rejects any other.
func (NoDecisions) AppendAll(_ context.Context, ds []Decision) ([]Decision, error) {
	if len(ds) == 0 {
		return nil, nil
	}
	return nil, ErrNoDecisionLog
}

func (NoDecisions) All(context.Context) ([]Decision, error) { return nil, nil }
