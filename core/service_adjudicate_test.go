package core_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

// current reads a finding's current state by reconciling the memory store
// and decision log directly (task 5.2).
func (w *world) current(id core.FindingID) (core.Finding, bool) {
	w.t.Helper()
	return core.Reconcile(groundTruthInput(w.t, w.store, w.log, w.now)).Finding(id)
}

func (w *world) mustCurrent(id core.FindingID) core.Finding {
	w.t.Helper()
	f, ok := w.current(id)
	if !ok {
		w.t.Fatalf("no current finding %s", id)
	}
	return f
}

func (w *world) adjudicate(id core.FindingID, o core.Outcome, expiry time.Time) (core.Decision, error) {
	return w.svc.Adjudicate(w.ctx, core.Adjudication{
		Finding: id, Fingerprint: w.mustCurrent(id).Fingerprint, Outcome: o, Reason: "owner says so", Expiry: expiry,
	})
}

// driftWorld: payments and billing declared, the parcel pinned to payments,
// and labelled estate=billing.
func driftWorld(t *testing.T) (*world, core.Subject, core.FindingID) {
	w := newWorld(t, res(t, pName, "us-central1", core.Labels{"estate": "billing"}))
	p := mustID(t, pName)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.DeclareEstate(w.ctx, "billing"))
	w.must(w.svc.DeclareEstate(w.ctx, "ledger"))
	w.must(w.svc.AssignParcel(w.ctx, p, "payments"))
	return w, core.ParcelSubject(p), classificationID(core.ParcelSubject(p), core.FactMembership)
}

func (w *world) records() []core.Record {
	w.t.Helper()
	out, err := w.svc.Reconcile(w.ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	return out.Register.Records()
}

// adjudication spec "Accept reality on classification drift".
func TestAcceptRealityOnClassificationDrift(t *testing.T) {
	w, p, id := driftWorld(t)
	if f := w.mustCurrent(id); f.ObservedClaim != "billing" {
		t.Fatalf("observed claim %q, want billing", f.ObservedClaim)
	}
	w.must(w.adjudicate(id, core.OutcomeAcceptReality, time.Time{}))
	rec, ok, err := w.svc.Record(w.ctx, p, core.FactMembership)
	if err != nil || !ok || rec.Value != "billing" || rec.Provenance != core.ProvenanceAdjudicated {
		t.Errorf("register must hold billing adjudicated; got %+v %v %v", rec, ok, err)
	}
	fs, err := w.svc.Findings(w.ctx, core.FindingFilter{IncludeResolved: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		if f.ID == id {
			t.Errorf("finding %s must be gone in every state; got %s", id, f.State)
		}
	}
}

// adjudication spec "Accept reality rejected for conformance".
func TestAcceptRealityRejectedForConformance(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	id := conformanceID(core.ParcelSubject(mustID(t, pName)), "parcel-assigned")
	before := w.mustCurrent(id).State
	w.rejects(core.ErrAcceptRealityConformance, func() (core.Decision, error) {
		return w.adjudicate(id, core.OutcomeAcceptReality, time.Time{})
	})
	if after := w.mustCurrent(id).State; after != before {
		t.Errorf("state changed %s -> %s", before, after)
	}
}

// adjudication spec "Accept model raises a standing divergence" (state and
// register parts; the listing part is in the queries tests).
func TestAcceptModelRaisesStandingDivergence(t *testing.T) {
	w, _, id := driftWorld(t)
	before := w.records()
	w.must(w.adjudicate(id, core.OutcomeAcceptModel, time.Time{}))
	f := w.mustCurrent(id)
	if f.State != core.StateResolved || f.Outcome() != core.OutcomeAcceptModel {
		t.Errorf("state %s outcome %s; want resolved accept-model", f.State, f.Outcome())
	}
	if after := w.records(); !reflect.DeepEqual(before, after) {
		t.Errorf("accept-model must change no register record:\n%v\n%v", before, after)
	}
}

// adjudication spec "Waive with expiry".
func TestWaiveWithExpiry(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := core.ParcelSubject(mustID(t, pName))
	id := conformanceID(p, "parcel-assigned")
	w.must(w.adjudicate(id, core.OutcomeWaive, w.now.Add(30*24*time.Hour)))
	w.now = w.now.Add(24 * time.Hour)
	out, err := w.svc.Reconcile(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := resultOf(t, out, p, "parcel-assigned"); got != core.ResultWaived {
		t.Errorf("result %s, want waived", got)
	}
	if f, _ := out.Finding(id); f.State != core.StateResolved || f.Outcome() != core.OutcomeWaive {
		t.Errorf("state %s outcome %s; want resolved waive", f.State, f.Outcome())
	}
}

// adjudication spec "Waive without expiry".
func TestWaiveWithoutExpiry(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := core.ParcelSubject(mustID(t, pName))
	id := conformanceID(p, "environment-set")
	w.must(w.adjudicate(id, core.OutcomeWaive, time.Time{}))
	w.now = w.now.AddDate(5, 0, 0)
	w.survey() // same evidence, much later
	out, err := w.svc.Reconcile(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := resultOf(t, out, p, "environment-set"); got != core.ResultWaived {
		t.Errorf("result %s, want waived", got)
	}
	if f, _ := out.Finding(id); f.State != core.StateResolved || f.Outcome() != core.OutcomeWaive {
		t.Errorf("state %s outcome %s; want resolved waive", f.State, f.Outcome())
	}
}

// adjudication spec "Stale fingerprint rejected".
func TestStaleFingerprintRejected(t *testing.T) {
	w, _, id := driftWorld(t)
	old := w.mustCurrent(id).Fingerprint
	w.must(w.adjudicate(id, core.OutcomeAcceptModel, time.Time{}))
	w.setResources(res(t, pName, "us-central1", core.Labels{"estate": "ledger"}))
	w.survey()
	if f := w.mustCurrent(id); f.State != core.StateReopened || f.Fingerprint == old {
		t.Fatalf("after the label change: state %s, want reopened with a new fingerprint", f.State)
	}
	w.rejects(core.ErrStaleFingerprint, func() (core.Decision, error) {
		return w.svc.Adjudicate(w.ctx, core.Adjudication{Finding: id, Fingerprint: old, Outcome: core.OutcomeAcceptModel, Reason: "again"})
	})
	if f := w.mustCurrent(id); f.State != core.StateReopened {
		t.Errorf("state %s, want still reopened", f.State)
	}
}

// adjudication spec "Recorded decision carries the fingerprint".
func TestRecordedDecisionCarriesFingerprint(t *testing.T) {
	w, _, id := driftWorld(t)
	fp := w.mustCurrent(id).Fingerprint
	w.must(w.adjudicate(id, core.OutcomeAcceptModel, time.Time{}))
	ds := w.decisions()
	d := ds[len(ds)-1]
	if d.Kind != core.DecideAdjudicate || d.Finding() != id || d.Outcome != core.OutcomeAcceptModel ||
		d.Reason != "owner says so" || d.Fingerprint != fp {
		t.Errorf("logged decision = %+v; want identity %s, accept-model, reason, fingerprint %s", d, id, fp)
	}
}

// adjudication spec "Adjudicating an absent finding is rejected".
func TestAdjudicatingAbsentFindingRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	id := classificationID(core.ParcelSubject(mustID(t, pName)), core.FactMembership)
	w.rejects(core.ErrFindingAbsent, func() (core.Decision, error) {
		return w.svc.Adjudicate(w.ctx, core.Adjudication{Finding: id, Fingerprint: "x", Outcome: core.OutcomeAcceptModel})
	})
}

// adjudication spec "Superseded decision is retained".
func TestSupersededDecisionIsRetained(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	id := conformanceID(core.ParcelSubject(mustID(t, pName)), "parcel-assigned")
	waive := w.must(w.adjudicate(id, core.OutcomeWaive, time.Time{}))
	model := w.must(w.adjudicate(id, core.OutcomeAcceptModel, time.Time{}))
	logged, err := w.svc.Decisions(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	marks := map[int64]bool{}
	for _, d := range logged {
		marks[d.Seq] = d.Superseded
	}
	if s, ok := marks[waive.Seq]; !ok || !s {
		t.Error("the waiver must be retained and marked superseded")
	}
	if s, ok := marks[model.Seq]; !ok || s {
		t.Error("the accept-model decision must be retained and not superseded")
	}
	if f := w.mustCurrent(id); f.State != core.StateResolved || f.Outcome() != core.OutcomeAcceptModel {
		t.Errorf("state %s outcome %s; want resolved accept-model", f.State, f.Outcome())
	}
}

// adjudication spec "Rejected command leaves no trace" (adjudication causes
// beyond those above): an invalid outcome, and an expiry on a non-waiver.
func TestRejectedAdjudicationLeavesNoTrace(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	id := conformanceID(core.ParcelSubject(mustID(t, pName)), "parcel-assigned")
	w.rejects(core.ErrInvalidOutcome, func() (core.Decision, error) { return w.adjudicate(id, "remediate", time.Time{}) })
	w.rejects(core.ErrExpiryWithoutWaiver, func() (core.Decision, error) {
		return w.adjudicate(id, core.OutcomeAcceptModel, w.now.Add(time.Hour))
	})
}
