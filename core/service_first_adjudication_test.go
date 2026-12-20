package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// findings spec "Filter by fact", and a nil Fact filters nothing.
func TestFindingsFilterByFact(t *testing.T) {
	w := newWorld(t,
		res(t, pName, "us-central1", nil),
		res(t, qName, "us-central1", nil))
	all := w.findings(core.FindingFilter{})
	if len(all) != 4 {
		t.Fatalf("want 4 conformance findings (2 parcels x 2 rules), got %d", len(all))
	}
	if got := w.findings(core.FindingFilter{Fact: nil}); len(got) != len(all) {
		t.Errorf("nil Fact filtered: %d of %d", len(got), len(all))
	}
	ref := core.RuleRef("environment-set")
	got := w.findings(core.FindingFilter{Fact: &ref})
	if len(got) != 2 {
		t.Fatalf("want one environment-set finding per parcel, got %d", len(got))
	}
	for _, f := range got {
		if f.ID.Fact != ref {
			t.Errorf("finding %s does not match the fact filter", f.ID)
		}
	}
}

// adjudication spec "Waiver without a reason rejected".
func TestWaiverWithoutReasonRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	id := conformanceID(core.ParcelSubject(mustID(t, pName)), "parcel-assigned")
	fp := w.mustCurrent(id).Fingerprint
	for _, reason := range []string{"", "   \t\n"} {
		w.rejects(core.ErrWaiverWithoutReason, func() (core.Decision, error) {
			return w.svc.Adjudicate(w.ctx, core.Adjudication{
				Finding: id, Fingerprint: fp, Outcome: core.OutcomeWaive, Reason: reason,
			})
		})
	}
	if f := w.mustCurrent(id); f.State != core.StateOpen {
		t.Errorf("state %s, want still open", f.State)
	}
}

// adjudication spec "Accept-model without a reason accepted".
func TestAcceptModelWithoutReasonAccepted(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	id := conformanceID(core.ParcelSubject(mustID(t, pName)), "parcel-assigned")
	before := len(w.decisions())
	w.must(w.svc.Adjudicate(w.ctx, core.Adjudication{
		Finding: id, Fingerprint: w.mustCurrent(id).Fingerprint, Outcome: core.OutcomeAcceptModel,
	}))
	if got := len(w.decisions()) - before; got != 1 {
		t.Errorf("recorded %d decisions, want 1", got)
	}
	if f := w.mustCurrent(id); f.State != core.StateResolved || f.Outcome() != core.OutcomeAcceptModel {
		t.Errorf("state %s outcome %s; want resolved accept-model", f.State, f.Outcome())
	}
}
