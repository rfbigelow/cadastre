package core_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

func mustID(t *testing.T, name string) core.ParcelIdentity {
	t.Helper()
	id, err := core.NewParcelIdentity(name)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Exercises the S2.17 command-query table: begin / record / mark covered /
// mark failed / finish.
func TestSurveyCommandQueryTable(t *testing.T) {
	now := time.Date(2026, 8, 29, 12, 0, 0, 0, time.UTC)
	s := core.BeginSurvey(now)

	if len(s.Observations()) != 0 || len(s.Coverage()) != 0 || s.Finished() {
		t.Fatal("begin_survey must yield empty observations, no coverage, not finished")
	}
	if s.Complete() {
		t.Error("a survey with no coverage at all must not report complete")
	}

	scopeA := core.Scope{Source: core.SourceFake, Name: "a"}
	scopeB := core.Scope{Source: core.SourceFake, Name: "b"}

	s.RecordObservation(core.Observation{
		Subject: mustID(t, "//x/y"), Key: core.FactExistence, Value: core.Existence(true), Scope: scopeA,
	})
	if len(s.Observations()) != 1 {
		t.Error("record_observation must add the observation")
	}

	s.MarkCovered(scopeA)
	s.MarkFailed(scopeB)
	if s.Complete() {
		t.Error("a survey with a failed scope must report partial, not complete")
	}
	if got := s.FailedScopes(); len(got) != 1 || got[0] != scopeB {
		t.Errorf("failed scopes = %v, want [%v]", got, scopeB)
	}
	if got := s.CoveredScopes(); len(got) != 1 || got[0] != scopeA {
		t.Errorf("covered scopes = %v, want [%v]", got, scopeA)
	}

	s.MarkCovered(scopeB)
	if !s.Complete() {
		t.Error("all scopes covered must report complete")
	}

	s.Finish()
	if !s.Finished() {
		t.Error("finish must mark the survey finished")
	}
}
