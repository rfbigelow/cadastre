package core_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

// findings spec "Handle survives changed evidence".
func TestHandleSurvivesChangedEvidence(t *testing.T) {
	w, _, id := driftWorld(t)
	before := w.mustCurrent(id)
	w.must(w.adjudicate(id, core.OutcomeAcceptModel, time.Time{}))

	w.setResources(res(t, pName, "us-central1", core.Labels{"estate": "ledger"}))
	w.survey()

	after := w.mustCurrent(id)
	if after.State != core.StateReopened || after.Fingerprint == before.Fingerprint {
		t.Fatalf("precondition: want reopened with a new fingerprint; got %s", after.State)
	}
	if after.ID.Handle() != before.ID.Handle() {
		t.Errorf("handle changed with evidence: %s -> %s", before.ID.Handle(), after.ID.Handle())
	}
	h := before.ID.Handle()
	if len(h) != 64 {
		t.Errorf("handle %q is not 64 hex characters", h)
	}
	for _, c := range h {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			t.Fatalf("handle %q is not lowercase hex", h)
		}
	}
}

// findings spec "Distinct identities have distinct handles".
func TestDistinctIdentitiesHaveDistinctHandles(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := core.ParcelSubject(mustID(t, pName))
	a := w.mustCurrent(conformanceID(p, "parcel-assigned"))
	b := w.mustCurrent(conformanceID(p, "environment-set"))
	if a.ID.Handle() == b.ID.Handle() {
		t.Errorf("distinct findings share handle %s", a.ID.Handle())
	}
	// Drift type is part of the identity.
	c := core.FindingID{Subject: p, Fact: core.RuleRef("parcel-assigned"), Drift: core.DriftClassification}
	if c.Handle() == a.ID.Handle() {
		t.Error("handle ignores the drift type")
	}
}
