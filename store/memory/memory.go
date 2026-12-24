// Package memory is an in-memory persistence adapter: the same change-log
// semantics as the Postgres store, for tests and for exercising the core API
// without a database.
package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

type surveyRec struct {
	startedAt time.Time
	coverage  map[core.Scope]core.CoverageStatus
}

type payloadKey struct {
	surveyAt time.Time
	subject  core.ParcelIdentity
}

// Store implements core.Store in memory.
type Store struct {
	rows     []core.FactRow
	surveys  []surveyRec
	payloads map[payloadKey][]byte
}

func New() *Store {
	return &Store{payloads: make(map[payloadKey][]byte)}
}

func (st *Store) openRow(subject core.ParcelIdentity, key core.FactKey) *core.FactRow {
	for i := range st.rows {
		r := &st.rows[i]
		if r.Subject == subject && r.Key == key && r.ValidTo == nil {
			return r
		}
	}
	return nil
}

func (st *Store) closeRow(r *core.FactRow, at time.Time) {
	t := at
	r.ValidTo = &t
}

// SaveSurvey applies the change-log write discipline (design D4): unchanged
// facts write nothing; changed facts close and open rows; absence closes all
// of a subject's rows and asserts existence false; an unreported fact's row
// closes and nothing opens.
func (st *Store) SaveSurvey(_ context.Context, s *core.Survey, absent []core.ParcelIdentity, unreported []core.SurveyedFact) error {
	at := s.StartedAt()
	st.surveys = append(st.surveys, surveyRec{startedAt: at, coverage: s.Coverage()})

	for _, o := range s.Observations() {
		canonical := o.Value.Canonical()
		open := st.openRow(o.Subject, o.Key)
		if open != nil && open.Canonical == canonical {
			continue // unchanged: not re-stored
		}
		if open != nil {
			st.closeRow(open, at)
		}
		st.rows = append(st.rows, core.FactRow{
			Subject:   o.Subject,
			Key:       o.Key,
			Canonical: canonical,
			Scope:     o.Scope,
			ValidFrom: at,
		})
	}

	for _, subj := range absent {
		var scope core.Scope
		for i := range st.rows {
			r := &st.rows[i]
			if r.Subject == subj && r.ValidTo == nil {
				if r.Key == core.FactExistence {
					scope = r.Scope
				}
				st.closeRow(r, at)
			}
		}
		st.rows = append(st.rows, core.FactRow{
			Subject:   subj,
			Key:       core.FactExistence,
			Canonical: core.Existence(false).Canonical(),
			Scope:     scope,
			ValidFrom: at,
		})
	}

	for _, f := range unreported {
		if open := st.openRow(f.Subject, f.Key); open != nil {
			st.closeRow(open, at)
		}
	}

	for _, p := range s.Payloads() {
		st.payloads[payloadKey{surveyAt: at, subject: p.Subject}] = p.Payload
	}
	return nil
}

func (st *Store) OpenExistence(_ context.Context) (map[core.Scope][]core.ParcelIdentity, error) {
	out := make(map[core.Scope][]core.ParcelIdentity)
	for _, r := range st.rows {
		if r.Key == core.FactExistence && r.ValidTo == nil && r.Canonical == core.Existence(true).Canonical() {
			out[r.Scope] = append(out[r.Scope], r.Subject)
		}
	}
	return out, nil
}

func (st *Store) CurrentFacts(_ context.Context) ([]core.FactRow, error) {
	var out []core.FactRow
	for _, r := range st.rows {
		if r.ValidTo == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func (st *Store) LatestSurvey(_ context.Context) (*core.SurveyMeta, error) {
	if len(st.surveys) == 0 {
		return nil, nil
	}
	last := st.surveys[len(st.surveys)-1]
	return &core.SurveyMeta{StartedAt: last.startedAt, Coverage: last.coverage}, nil
}

func (st *Store) valueAt(subject core.ParcelIdentity, key core.FactKey, t time.Time) string {
	for _, r := range st.rows {
		if r.Subject == subject && r.Key == key &&
			!r.ValidFrom.After(t) && (r.ValidTo == nil || r.ValidTo.After(t)) {
			return r.Canonical
		}
	}
	return ""
}

// Diff compares the valid facts at from with the valid facts at to.
func (st *Store) Diff(_ context.Context, from, to time.Time) ([]core.FactChange, error) {
	type sk struct {
		subject core.ParcelIdentity
		key     core.FactKey
	}
	seen := make(map[sk]bool)
	var out []core.FactChange
	for _, r := range st.rows {
		k := sk{r.Subject, r.Key}
		if seen[k] {
			continue
		}
		seen[k] = true
		oldV := st.valueAt(r.Subject, r.Key, from)
		newV := st.valueAt(r.Subject, r.Key, to)
		if oldV != newV {
			out = append(out, core.FactChange{Subject: r.Subject, Key: r.Key, Old: oldV, New: newV})
		}
	}
	return out, nil
}

func (st *Store) RawPayload(_ context.Context, subject core.ParcelIdentity, surveyAt time.Time) ([]byte, error) {
	p, ok := st.payloads[payloadKey{surveyAt: surveyAt, subject: subject}]
	if !ok {
		return nil, fmt.Errorf("no payload for %s at %s", subject, surveyAt)
	}
	return p, nil
}
