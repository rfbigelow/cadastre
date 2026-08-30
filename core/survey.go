package core

import "time"

// CoverageStatus records the outcome of surveying one scope of one source.
type CoverageStatus string

const (
	Covered CoverageStatus = "covered"
	Failed  CoverageStatus = "failed"
)

// Scope names one unit of coverage within a source (e.g. a CAI parent such
// as projects/foo). Coverage is recorded per (source, scope) so a partial
// survey states exactly what it missed (S2.17, E6.5).
type Scope struct {
	Source Source
	Name   string
}

// Survey is one act of observing the estate at a point in time. It
// accumulates observations, raw payloads, and its own coverage, then is
// finished and ingested as a whole (S2.17 ADT).
type Survey struct {
	startedAt    time.Time
	observations []Observation
	payloads     []RawPayload
	coverage     map[Scope]CoverageStatus
	finished     bool
}

// BeginSurvey starts a survey at the given time.
func BeginSurvey(startedAt time.Time) *Survey {
	return &Survey{
		startedAt: startedAt.UTC(),
		coverage:  make(map[Scope]CoverageStatus),
	}
}

func (s *Survey) RecordObservation(o Observation) { s.observations = append(s.observations, o) }
func (s *Survey) RecordPayload(p RawPayload)      { s.payloads = append(s.payloads, p) }

// MarkCovered records that a scope was fully surveyed.
func (s *Survey) MarkCovered(scope Scope) { s.coverage[scope] = Covered }

// MarkFailed records that a scope could not be surveyed. A failed scope makes
// the survey partial; it never aborts the rest (survey spec).
func (s *Survey) MarkFailed(scope Scope) { s.coverage[scope] = Failed }

// Finish marks the survey complete; no further recording is meaningful.
func (s *Survey) Finish() { s.finished = true }

func (s *Survey) StartedAt() time.Time         { return s.startedAt }
func (s *Survey) Observations() []Observation  { return s.observations }
func (s *Survey) Payloads() []RawPayload       { return s.payloads }
func (s *Survey) Finished() bool               { return s.finished }
func (s *Survey) Coverage() map[Scope]CoverageStatus {
	out := make(map[Scope]CoverageStatus, len(s.coverage))
	for k, v := range s.coverage {
		out[k] = v
	}
	return out
}

// FailedScopes lists the scopes this survey attempted but could not cover.
func (s *Survey) FailedScopes() []Scope {
	var out []Scope
	for sc, st := range s.coverage {
		if st == Failed {
			out = append(out, sc)
		}
	}
	return out
}

// Complete reports whether every attempted scope succeeded. A survey with no
// coverage at all is not complete: it observed nothing and says so.
func (s *Survey) Complete() bool {
	if len(s.coverage) == 0 {
		return false
	}
	return len(s.FailedScopes()) == 0
}

// CoveredScopes lists the scopes this survey fully covered. Absence closure
// applies only within these: a scope that was not covered can prove nothing
// absent (E6.5).
func (s *Survey) CoveredScopes() []Scope {
	var out []Scope
	for sc, st := range s.coverage {
		if st == Covered {
			out = append(out, sc)
		}
	}
	return out
}
