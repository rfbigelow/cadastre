package core_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

const rName = "//compute.googleapis.com/projects/p/instances/c"

func (w *world) estate(name core.EstateName) core.EstateView {
	w.t.Helper()
	v, err := w.svc.Estate(w.ctx, name)
	if err != nil {
		w.t.Fatal(err)
	}
	return v
}

func (w *world) findings(f core.FindingFilter) []core.Finding {
	w.t.Helper()
	fs, err := w.svc.Findings(w.ctx, f)
	if err != nil {
		w.t.Fatal(err)
	}
	return fs
}

func (w *world) parcels() map[string]core.Parcel {
	w.t.Helper()
	ps, err := w.svc.ListParcels(w.ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	out := map[string]core.Parcel{}
	for _, p := range ps {
		out[p.Identity.String()] = p
	}
	return out
}

func members(v core.EstateView) []string {
	var out []string
	for _, m := range v.Status.Members {
		out = append(out, m.String())
	}
	return out
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// estates spec "Declaring a new estate".
func TestDeclaringNewEstate(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	es, err := w.svc.Estates(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	var pay *core.EstateView
	for i := range es {
		if es[i].Name == "payments" {
			pay = &es[i]
		}
	}
	if pay == nil {
		t.Fatalf("estates query must list payments; got %v", es)
	}
	if len(pay.Status.Members) != 0 || !pay.Spec.Environment.IsUnset() || pay.Spec.Title != core.TitleUnset {
		t.Errorf("a new estate has no members, environment unset, title unset; got %+v", *pay)
	}
}

// estates spec "The commons is implicit".
func TestCommonsIsImplicit(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "global", nil))
	es, err := w.svc.Estates(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 1 || es[0].Name != core.Commons {
		t.Fatalf("the commons must be the only estate; got %v", es)
	}
	if !sameStrings(members(es[0]), []string{pName, qName}) {
		t.Errorf("commons members = %v, want exactly the existing parcels", members(es[0]))
	}
}

// estates spec "Assignment moves a parcel".
func TestAssignmentMovesParcel(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "global", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, pName), "payments"))
	if !sameStrings(members(w.estate("payments")), []string{pName}) {
		t.Errorf("payments members = %v", members(w.estate("payments")))
	}
	if !sameStrings(members(w.estate(core.Commons)), []string{qName}) {
		t.Errorf("commons must no longer list the parcel; members = %v", members(w.estate(core.Commons)))
	}
}

// estates spec "Reassignment leaves no overlap".
func TestReassignmentLeavesNoOverlap(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := mustID(t, pName)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.DeclareEstate(w.ctx, "billing"))
	w.must(w.svc.AssignParcel(w.ctx, p, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, p, "billing"))
	if !sameStrings(members(w.estate("billing")), []string{pName}) || len(members(w.estate("payments"))) != 0 {
		t.Errorf("billing = %v, payments = %v", members(w.estate("billing")), members(w.estate("payments")))
	}
}

// estates spec "Assigning to the commons removes a parcel from its estate".
func TestAssigningToCommonsRemovesParcel(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := mustID(t, pName)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, p, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, p, core.Commons))
	if !sameStrings(members(w.estate(core.Commons)), []string{pName}) || len(members(w.estate("payments"))) != 0 {
		t.Errorf("commons = %v, payments = %v", members(w.estate(core.Commons)), members(w.estate("payments")))
	}
}

// estates spec "Setting a parcel's title".
func TestSettingParcelTitle(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := core.ParcelSubject(mustID(t, pName))
	w.must(w.svc.SetTitle(w.ctx, p, core.TitleDeliberatelyMine))
	if got := w.parcels()[pName].Title; got != core.TitleDeliberatelyMine {
		t.Errorf("listing title = %s", got)
	}
	rec, ok, err := w.svc.Record(w.ctx, p, core.FactTitle)
	if err != nil || !ok || rec.Value != "deliberately-mine" || rec.Provenance != core.ProvenanceAdjudicated {
		t.Errorf("record = %+v %v %v", rec, ok, err)
	}
}

// estates spec "Setting an estate's title".
func TestSettingEstateTitle(t *testing.T) {
	w := newWorld(t)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetTitle(w.ctx, core.EstateSubject("payments"), core.TitleAutoCreated))
	if got := w.estate("payments").Spec.Title; got != core.TitleAutoCreated {
		t.Errorf("estate title = %s", got)
	}
}

// estates spec "Status reflects members and findings".
func TestStatusReflectsMembersAndFindings(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "us-central1", nil), res(t, rName, "global", nil))
	pay := core.EstateSubject("payments")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetTitle(w.ctx, pay, core.TitleDeliberatelyMine))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, pName), "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, qName), "payments"))
	// One member has its own environment; the other fails environment-set.
	w.must(w.svc.SetEnvironment(w.ctx, core.ParcelSubject(mustID(t, pName)), "prod"))

	v := w.estate("payments")
	if v.Spec.Title != core.TitleDeliberatelyMine || !v.Spec.Environment.IsUnset() {
		t.Errorf("spec = %+v", v.Spec)
	}
	if !sameStrings(members(v), []string{pName, qName}) {
		t.Errorf("members = %v", members(v))
	}
	if v.Status.OpenFindings != 1 {
		t.Errorf("open findings = %d, want 1 (environment-set on the second member)", v.Status.OpenFindings)
	}
}

// statesWorld holds an open, a reopened, and a resolved finding.
func statesWorld(t *testing.T) (*world, core.FindingID, core.FindingID, core.FindingID) {
	w, _, drift := driftWorld(t) // pName pinned to payments, labelled billing
	w.setResources(res(t, pName, "us-central1", core.Labels{"estate": "billing"}), res(t, qName, "us-central1", nil))
	w.survey()
	w.must(w.adjudicate(drift, core.OutcomeAcceptModel, time.Time{}))
	w.setResources(res(t, pName, "us-central1", core.Labels{"estate": "ledger"}), res(t, qName, "us-central1", nil))
	w.survey() // drift reopened
	resolved := conformanceID(core.ParcelSubject(mustID(t, qName)), "parcel-assigned")
	w.must(w.adjudicate(resolved, core.OutcomeWaive, time.Time{}))
	open := conformanceID(core.ParcelSubject(mustID(t, qName)), "environment-set")
	return w, open, drift, resolved
}

func ids(fs []core.Finding) map[core.FindingID]core.FindingState {
	out := map[core.FindingID]core.FindingState{}
	for _, f := range fs {
		out[f.ID] = f.State
	}
	return out
}

// findings spec "Default query shows what needs attention".
func TestDefaultQueryShowsWhatNeedsAttention(t *testing.T) {
	w, open, reopened, resolved := statesWorld(t)
	got := ids(w.findings(core.FindingFilter{}))
	if got[open] != core.StateOpen || got[reopened] != core.StateReopened {
		t.Errorf("open and reopened findings must be returned; got %v", got)
	}
	if _, ok := got[resolved]; ok {
		t.Error("a resolved finding must not be returned by default")
	}
	for id, st := range got {
		if st == core.StateResolved {
			t.Errorf("default query returned resolved finding %s", id)
		}
	}
}

// findings spec "Resolved findings on request".
func TestResolvedFindingsOnRequest(t *testing.T) {
	w, open, reopened, resolved := statesWorld(t)
	got := ids(w.findings(core.FindingFilter{IncludeResolved: true}))
	if got[resolved] != core.StateResolved || got[open] != core.StateOpen || got[reopened] != core.StateReopened {
		t.Errorf("resolved, open and reopened must all be returned; got %v", got)
	}
}

// findings spec "Filter by estate".
func TestFilterByEstate(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "us-west1", nil), res(t, rName, "global", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, pName), "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, qName), "payments"))
	pay := core.EstateName("payments")
	fs := w.findings(core.FindingFilter{Estate: &pay})
	sawEstate := false
	for _, f := range fs {
		s := f.ID.Subject
		switch {
		case s == core.EstateSubject("payments"):
			sawEstate = true
		case s.IsParcel() && (s.Parcel().String() == pName || s.Parcel().String() == qName):
		default:
			t.Errorf("finding %s is not on payments or a member", f.ID)
		}
	}
	if !sawEstate || len(fs) != 3 {
		t.Errorf("want the estate's single-location finding and two members' environment-set findings; got %v", ids(fs))
	}
}

// findings spec "Filter by subject, drift type, and state".
func TestFilterBySubjectDriftAndState(t *testing.T) {
	w, open, reopened, _ := statesWorld(t)
	q := core.ParcelSubject(mustID(t, qName))
	for _, f := range w.findings(core.FindingFilter{Subject: &q}) {
		if f.ID.Subject != q {
			t.Errorf("subject filter returned %s", f.ID)
		}
	}
	if got := ids(w.findings(core.FindingFilter{Subject: &q})); got[open] != core.StateOpen {
		t.Errorf("subject filter must return the parcel's open finding; got %v", got)
	}
	cl := w.findings(core.FindingFilter{Drift: core.DriftClassification})
	if len(cl) != 1 || cl[0].ID != reopened {
		t.Errorf("drift filter = %v, want only the classification finding", ids(cl))
	}
	re := w.findings(core.FindingFilter{State: core.StateReopened})
	if len(re) != 1 || re[0].ID != reopened {
		t.Errorf("state filter = %v, want only the reopened finding", ids(re))
	}
	if res := w.findings(core.FindingFilter{State: core.StateResolved}); len(res) != 1 {
		t.Errorf("filtering by state resolved returns resolved findings; got %v", ids(res))
	}
}

// adjudication spec "Accept model raises a standing divergence" (listing).
func TestStandingDivergenceListed(t *testing.T) {
	w, _, id := driftWorld(t)
	w.must(w.adjudicate(id, core.OutcomeAcceptModel, time.Time{}))
	sd, err := w.svc.StandingDivergences(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sd) != 1 || sd[0].ID != id {
		t.Errorf("standing divergences = %v, want %s", ids(sd), id)
	}
}

// reconciliation spec "A decision is visible on the next query".
func TestDecisionVisibleOnNextQuery(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := core.ParcelSubject(mustID(t, pName))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, p.Parcel(), "payments"))
	for _, f := range w.findings(core.FindingFilter{IncludeResolved: true}) {
		if f.ID == conformanceID(p, "parcel-assigned") {
			t.Error("the parcel-assigned finding must be gone on the next query")
		}
	}
}

// parcels spec "Fresh estate lands in the commons".
func TestFreshEstateLandsInCommons(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "global", nil))
	ps := w.parcels()
	if len(ps) != 2 {
		t.Fatalf("got %d parcels", len(ps))
	}
	for id, p := range ps {
		if p.Estate != core.Commons || p.Title != core.TitleOrphan || !p.Environment.IsUnset() {
			t.Errorf("%s: estate %s title %s env %q; want commons orphan unset", id, p.Estate, p.Title, p.Environment)
		}
	}
}

// parcels spec "Listing reflects the register".
func TestListingReflectsRegister(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "global", nil), res(t, rName, "global", nil))
	p := mustID(t, pName)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, p, "payments"))
	w.must(w.svc.SetTitle(w.ctx, core.ParcelSubject(p), core.TitleDeliberatelyMine))
	for id, lp := range w.parcels() {
		if id == pName {
			if lp.Estate != "payments" || lp.Title != core.TitleDeliberatelyMine {
				t.Errorf("assigned parcel: estate %s title %s", lp.Estate, lp.Title)
			}
		} else if lp.Estate != core.Commons || lp.Title != core.TitleOrphan {
			t.Errorf("%s: estate %s title %s; want commons orphan", id, lp.Estate, lp.Title)
		}
	}
}

// parcels spec "Listing carries effective environment".
func TestListingCarriesEffectiveEnvironment(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetEnvironment(w.ctx, core.EstateSubject("payments"), "prod"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, pName), "payments"))
	if got := w.parcels()[pName].Environment; got != "prod" {
		t.Errorf("listing environment = %q, want prod", got)
	}
}
