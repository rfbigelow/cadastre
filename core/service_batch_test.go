package core_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

const (
	routeType  = core.AssetType("compute.googleapis.com/Route")
	subnetType = core.AssetType("compute.googleapis.com/Subnetwork")
	routeBase  = "//compute.googleapis.com/projects/p/global/routes/"
	subnetName = "//compute.googleapis.com/projects/p/regions/us-central1/subnetworks/s"
)

func typed(t *testing.T, name string, at core.AssetType, loc string, labels core.Labels) fake.Resource {
	return fake.Resource{Identity: mustID(t, name), AssetType: at, Location: core.NewLocation(loc), Name: "n", Labels: labels}
}

// routes returns routes a..e in location global, plus one subnetwork.
func routeWorld(t *testing.T, letters ...string) *world {
	var rs []fake.Resource
	for _, l := range letters {
		rs = append(rs, typed(t, routeBase+l, routeType, "global", nil))
	}
	rs = append(rs, typed(t, subnetName, subnetType, "global", nil))
	return newWorld(t, rs...)
}

func pids(t *testing.T, names ...string) []core.ParcelIdentity {
	var out []core.ParcelIdentity
	for _, n := range names {
		out = append(out, mustID(t, n))
	}
	return out
}

func routeFilter() core.ParcelFilter { return core.ParcelFilter{AssetType: routeType} }

func (w *world) classify(b core.ParcelBatch) core.BatchResult {
	w.t.Helper()
	r, err := w.svc.ClassifyParcels(w.ctx, b)
	if err != nil {
		w.t.Fatal(err)
	}
	return r
}

func assignBatch(sel core.ParcelSelection, estate string) core.ParcelBatch {
	return core.ParcelBatch{Selection: sel, Fact: core.FactMembership, Value: estate}
}

func (w *world) batchRejects(want error, b core.ParcelBatch) {
	w.t.Helper()
	before := w.decisions()
	_, err := w.svc.ClassifyParcels(w.ctx, b)
	if !errors.Is(err, want) {
		w.t.Errorf("want rejection %v; got %v", want, err)
	}
	if after := w.decisions(); !reflect.DeepEqual(before, after) {
		w.t.Errorf("rejected batch changed the log:\nbefore %v\nafter  %v", before, after)
	}
	if _, err := w.svc.PlanParcelBatch(w.ctx, b); !errors.Is(err, want) {
		w.t.Errorf("plan: want rejection %v; got %v", want, err)
	}
}

func identities(ps []core.Parcel) []core.ParcelIdentity {
	var out []core.ParcelIdentity
	for _, p := range ps {
		out = append(out, p.Identity)
	}
	return out
}

// --- parcels spec: Parcels can be selected by a filter ---

// Scenario: Filter by asset type.
func TestParcelsFilterByAssetType(t *testing.T) {
	w := routeWorld(t, "a", "b")
	got, err := w.svc.Parcels(w.ctx, routeFilter())
	if err != nil {
		t.Fatal(err)
	}
	if want := pids(t, routeBase+"a", routeBase+"b"); !reflect.DeepEqual(identities(got), want) {
		t.Errorf("got %v; want %v", identities(got), want)
	}
}

// Scenario: Filter criteria combine conjunctively.
func TestParcelsFilterConjunctive(t *testing.T) {
	w := newWorld(t,
		typed(t, routeBase+"a", routeType, "us-central1", nil),
		typed(t, routeBase+"b", routeType, "global", nil))
	got, err := w.svc.Parcels(w.ctx, core.ParcelFilter{AssetType: routeType, Location: "global"})
	if err != nil {
		t.Fatal(err)
	}
	if want := pids(t, routeBase+"b"); !reflect.DeepEqual(identities(got), want) {
		t.Errorf("got %v; want %v", identities(got), want)
	}
}

// Scenario: Filter by estate uses the register.
func TestParcelsFilterByEstateUsesRegister(t *testing.T) {
	w := routeWorld(t, "a", "b")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, routeBase+"a"), "payments"))
	commons := core.Commons
	got, err := w.svc.Parcels(w.ctx, core.ParcelFilter{Estate: &commons})
	if err != nil {
		t.Fatal(err)
	}
	if want := pids(t, routeBase+"b", subnetName); !reflect.DeepEqual(identities(got), want) {
		t.Errorf("got %v; want %v", identities(got), want)
	}
}

// Scenario: Filter by membership induced from a label.
func TestParcelsFilterByInducedMembership(t *testing.T) {
	w := newWorld(t,
		typed(t, routeBase+"a", routeType, "global", core.Labels{"estate": "payments"}),
		typed(t, routeBase+"b", routeType, "global", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	e := core.EstateName("payments")
	got, err := w.svc.Parcels(w.ctx, core.ParcelFilter{Estate: &e})
	if err != nil {
		t.Fatal(err)
	}
	if want := pids(t, routeBase+"a"); !reflect.DeepEqual(identities(got), want) {
		t.Errorf("got %v; want %v", identities(got), want)
	}
}

// Scenario: Asset type matches exactly.
func TestParcelsAssetTypeMatchesExactly(t *testing.T) {
	w := routeWorld(t, "a")
	for _, at := range []core.AssetType{"compute.googleapis.com/Rout", "Route"} {
		got, err := w.svc.Parcels(w.ctx, core.ParcelFilter{AssetType: at})
		if err != nil || len(got) != 0 {
			t.Errorf("asset type %q = %v, %v; want none", at, got, err)
		}
	}
}

// Scenario: Empty filter selects every parcel.
func TestParcelsEmptyFilterSelectsAll(t *testing.T) {
	w := routeWorld(t, "a", "b")
	got, err := w.svc.Parcels(w.ctx, core.ParcelFilter{})
	if err != nil {
		t.Fatal(err)
	}
	want, err := w.svc.ListParcels(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) || len(got) != 3 {
		t.Errorf("got %v; want %v", got, want)
	}
}

// Scenario: Filter by an undeclared estate is rejected.
func TestParcelsUndeclaredEstateRejected(t *testing.T) {
	w := routeWorld(t, "a")
	e := core.EstateName("nosuch")
	if _, err := w.svc.Parcels(w.ctx, core.ParcelFilter{Estate: &e}); !errors.Is(err, core.ErrEstateUndeclared) {
		t.Errorf("got %v; want ErrEstateUndeclared", err)
	}
}

// --- adjudication spec: batches ---

// Scenario: Assigning every route at once.
func TestBatchAssignsEveryRoute(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	before := len(w.decisions())
	res := w.classify(assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments"))
	ds := w.decisions()[before:]
	if len(ds) != 3 || len(res.Decisions) != 3 {
		t.Fatalf("log grew by %d; want 3", len(ds))
	}
	for i, l := range []string{"a", "b", "c"} {
		d := ds[i]
		f, _ := d.Fact.Registered()
		if d.Kind != core.DecideClassify || d.Subject != core.ParcelSubject(mustID(t, routeBase+l)) ||
			f != core.FactMembership || d.Value != "payments" {
			t.Errorf("decision %d = %+v", i, d)
		}
		rec, ok, err := w.svc.Record(w.ctx, d.Subject, core.FactMembership)
		if err != nil || !ok || rec.Value != "payments" || rec.Provenance != core.ProvenanceAdjudicated {
			t.Errorf("record = %+v, %v, %v", rec, ok, err)
		}
	}
	if !reflect.DeepEqual(res.Decisions, ds) {
		t.Errorf("result decisions %v != logged %v", res.Decisions, ds)
	}
}

// Scenario: Setting title and environment in a batch.
func TestBatchTitleAndEnvironment(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	sel := core.ParcelSelection{Parcels: pids(t, routeBase+"a", routeBase+"b")}
	before := len(w.decisions())
	w.classify(core.ParcelBatch{Selection: sel, Fact: core.FactTitle, Value: string(core.TitleDeliberatelyMine)})
	w.classify(core.ParcelBatch{Selection: sel, Fact: core.FactEnvironment, Value: "experiment"})
	if n := len(w.decisions()) - before; n != 4 {
		t.Errorf("log grew by %d; want 4", n)
	}
	ps, err := w.svc.ListParcels(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		isSel := p.Identity == sel.Parcels[0] || p.Identity == sel.Parcels[1]
		if isSel && (p.Title != core.TitleDeliberatelyMine || p.Environment != "experiment") {
			t.Errorf("%s = title %q env %q", p.Identity, p.Title, p.Environment)
		}
		if !isSel && (p.Title != core.TitleOrphan || p.Environment != core.EnvironmentUnset) {
			t.Errorf("%s changed: title %q env %q", p.Identity, p.Title, p.Environment)
		}
	}
}

// Scenario: Batch decisions replay like single decisions.
func TestBatchReplaysLikeSingleDecisions(t *testing.T) {
	setup := func() *world {
		w := routeWorld(t, "a", "b", "c")
		w.must(w.svc.DeclareEstate(w.ctx, "payments"))
		return w
	}
	bw := setup()
	bw.classify(assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments"))
	sw := setup()
	for _, l := range []string{"a", "b", "c"} {
		sw.must(sw.svc.AssignParcel(sw.ctx, mustID(t, routeBase+l), "payments"))
	}
	br, err := bw.svc.ListParcels(bw.ctx)
	if err != nil {
		t.Fatal(err)
	}
	sr, err := sw.svc.ListParcels(sw.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(br, sr) {
		t.Errorf("batch register differs:\n%v\n%v", br, sr)
	}
	bo, _ := bw.svc.Reconcile(bw.ctx)
	so, _ := sw.svc.Reconcile(sw.ctx)
	if !reflect.DeepEqual(bo.Register.Records(), so.Register.Records()) {
		t.Errorf("records differ:\n%v\n%v", bo.Register.Records(), so.Register.Records())
	}
}

// Scenario: A later parcel is not classified.
func TestBatchLaterParcelNotClassified(t *testing.T) {
	w := routeWorld(t, "a", "b")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.classify(assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments"))
	w.setResources(
		typed(t, routeBase+"a", routeType, "global", nil),
		typed(t, routeBase+"b", routeType, "global", nil),
		typed(t, routeBase+"new", routeType, "global", nil))
	w.survey()
	ps, err := w.svc.ListParcels(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range ps {
		if p.Identity == mustID(t, routeBase+"new") {
			found = true
			if p.Estate != core.Commons || p.Title != core.TitleOrphan {
				t.Errorf("new route = estate %q title %q", p.Estate, p.Title)
			}
		}
	}
	if !found {
		t.Fatal("new route not observed")
	}
	for _, d := range w.decisions() {
		if d.Subject == core.ParcelSubject(mustID(t, routeBase+"new")) {
			t.Errorf("decision names the new route: %+v", d)
		}
	}
}

// Scenario: Named parcels and filter matches are combined.
func TestBatchCombinesNamedAndFiltered(t *testing.T) {
	w := routeWorld(t, "a", "b")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	res := w.classify(assignBatch(core.ParcelSelection{Parcels: pids(t, subnetName), Filter: routeFilter()}, "payments"))
	if want := pids(t, routeBase+"a", routeBase+"b", subnetName); !reflect.DeepEqual(res.Record, want) || len(res.Decisions) != 3 {
		t.Errorf("recorded %v; want %v", res.Record, want)
	}
}

// Scenario: A parcel selected twice is classified once.
func TestBatchParcelSelectedTwiceOnce(t *testing.T) {
	w := routeWorld(t, "a", "b")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	res := w.classify(assignBatch(core.ParcelSelection{Parcels: pids(t, routeBase+"a", routeBase+"a"), Filter: routeFilter()}, "payments"))
	if len(res.Decisions) != 2 {
		t.Errorf("recorded %d decisions; want 2", len(res.Decisions))
	}
}

// Scenario: Assignment to an undeclared estate rejects the whole batch.
func TestBatchUndeclaredEstateRejected(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	w.batchRejects(core.ErrEstateUndeclared, assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments"))
}

// Scenario: A filter estate that is undeclared rejects the batch (checks
// "a filter's estate is the commons or declared").
func TestBatchUndeclaredFilterEstateRejected(t *testing.T) {
	w := routeWorld(t, "a")
	e := core.EstateName("nosuch")
	w.batchRejects(core.ErrEstateUndeclared, core.ParcelBatch{
		Selection: core.ParcelSelection{Filter: core.ParcelFilter{Estate: &e}},
		Fact:      core.FactTitle, Value: string(core.TitleOrphan)})
}

// Scenario: One unknown parcel rejects the whole batch.
func TestBatchUnknownParcelRejected(t *testing.T) {
	w := routeWorld(t, "a", "b")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.batchRejects(core.ErrUnknownParcel, assignBatch(core.ParcelSelection{
		Parcels: pids(t, routeBase+"a", routeBase+"b", routeBase+"ghost")}, "payments"))
}

// Scenario: Invalid values reject the whole batch.
func TestBatchInvalidValuesRejected(t *testing.T) {
	w := routeWorld(t, "a", "b")
	sel := core.ParcelSelection{Filter: routeFilter()}
	w.batchRejects(core.ErrInvalidTitle, core.ParcelBatch{Selection: sel, Fact: core.FactTitle, Value: "mine"})
	w.batchRejects(core.ErrInvalidEnvironment, core.ParcelBatch{Selection: sel, Fact: core.FactEnvironment, Value: "  "})
}

// Scenario: Only the classification facts are accepted.
func TestBatchOnlyClassificationFacts(t *testing.T) {
	w := routeWorld(t, "a")
	w.batchRejects(core.ErrUnclassifiableFact, core.ParcelBatch{
		Selection: core.ParcelSelection{Filter: routeFilter()}, Fact: "labels", Value: "x"})
}

// failingLog wraps the memory log and fails every batch append.
type failingLog struct {
	core.DecisionLog
	err error
}

func (f failingLog) AppendAll(context.Context, []core.Decision) ([]core.Decision, error) {
	return nil, f.err
}

// Scenario: A failed append leaves no partial batch.
func TestBatchFailedAppendLeavesNoPartialBatch(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	before := w.decisions()
	boom := errors.New("disk full")
	svc := core.NewService(w.store, failingLog{DecisionLog: w.log, err: boom}, rules.Starter(), fakeSuppliers,
		core.WithClock(func() time.Time { return w.now }))
	_, err := svc.ClassifyParcels(w.ctx, assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments"))
	if !errors.Is(err, boom) {
		t.Errorf("got %v; want the append error", err)
	}
	if after := w.decisions(); !reflect.DeepEqual(before, after) {
		t.Errorf("log changed: %v", after)
	}
}

// Scenario: Filter that matches nothing.
func TestBatchFilterMatchesNothing(t *testing.T) {
	w := routeWorld(t, "a")
	w.batchRejects(core.ErrEmptySelection, core.ParcelBatch{
		Selection: core.ParcelSelection{Filter: core.ParcelFilter{AssetType: "sqladmin.googleapis.com/Instance"}},
		Fact:      core.FactTitle, Value: string(core.TitleOrphan)})
}

// Scenario: Selection with no criteria.
func TestBatchNoCriteriaIsEmpty(t *testing.T) {
	w := routeWorld(t, "a")
	w.batchRejects(core.ErrEmptySelection, core.ParcelBatch{Fact: core.FactTitle, Value: string(core.TitleOrphan)})
}

// Scenario: Adjudicated match is skipped.
func TestBatchAdjudicatedMatchSkipped(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, routeBase+"b"), "payments"))
	sel := core.ParcelSelection{Filter: routeFilter()}
	plan, err := w.svc.PlanParcelBatch(w.ctx, assignBatch(sel, "payments"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plan.Skipped, pids(t, routeBase+"b")) || len(plan.Record) != 2 {
		t.Errorf("plan = %+v", plan)
	}
	res := w.classify(assignBatch(sel, "payments"))
	if len(res.Decisions) != 2 || !reflect.DeepEqual(res.Skipped, pids(t, routeBase+"b")) {
		t.Errorf("result = %+v", res)
	}
}

// Scenario: Induced membership is pinned, not skipped.
func TestBatchInducedMembershipPinned(t *testing.T) {
	w := newWorld(t, typed(t, routeBase+"a", routeType, "global", core.Labels{"estate": "payments"}))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	id := mustID(t, routeBase+"a")
	plan, err := w.svc.PlanParcelBatch(w.ctx, assignBatch(core.ParcelSelection{Parcels: []core.ParcelIdentity{id}}, "payments"))
	if err != nil || len(plan.Record) != 1 || len(plan.Skipped) != 0 {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	w.classify(assignBatch(core.ParcelSelection{Parcels: []core.ParcelIdentity{id}}, "payments"))
	rec, _, _ := w.svc.Record(w.ctx, core.ParcelSubject(id), core.FactMembership)
	if rec.Provenance != core.ProvenanceAdjudicated {
		t.Errorf("provenance = %v; want adjudicated", rec.Provenance)
	}
}

// Scenario: Inherited environment is recorded as an override.
func TestBatchInheritedEnvironmentRecorded(t *testing.T) {
	w := routeWorld(t, "a")
	id := mustID(t, routeBase+"a")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetEnvironment(w.ctx, core.EstateSubject("payments"), "prod"))
	w.must(w.svc.AssignParcel(w.ctx, id, "payments"))
	if _, ok, _ := w.svc.Record(w.ctx, core.ParcelSubject(id), core.FactEnvironment); ok {
		t.Fatal("parcel should have no environment record yet")
	}
	sel := core.ParcelSelection{Parcels: []core.ParcelIdentity{id}}
	res := w.classify(core.ParcelBatch{Selection: sel, Fact: core.FactEnvironment, Value: "prod"})
	if len(res.Decisions) != 1 {
		t.Fatalf("recorded %d; want 1", len(res.Decisions))
	}
	rec, ok, _ := w.svc.Record(w.ctx, core.ParcelSubject(id), core.FactEnvironment)
	if !ok || rec.Value != "prod" {
		t.Errorf("record = %+v, %v", rec, ok)
	}
}

// Scenario: Default title is recorded.
func TestBatchDefaultTitleRecorded(t *testing.T) {
	w := routeWorld(t, "a")
	sel := core.ParcelSelection{Parcels: pids(t, routeBase+"a")}
	b := core.ParcelBatch{Selection: sel, Fact: core.FactTitle, Value: string(core.TitleOrphan)}
	plan, err := w.svc.PlanParcelBatch(w.ctx, b)
	if err != nil || len(plan.Record) != 1 || len(plan.Skipped) != 0 {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	if res := w.classify(b); len(res.Decisions) != 1 {
		t.Errorf("recorded %d; want 1", len(res.Decisions))
	}
}

// Scenario: Re-running a batch records nothing.
func TestBatchRerunRecordsNothing(t *testing.T) {
	for name, sel := range map[string]core.ParcelSelection{
		"named":    {Parcels: pids(t, routeBase+"a", routeBase+"b", routeBase+"c")},
		"filtered": {Filter: routeFilter()},
	} {
		w := routeWorld(t, "a", "b", "c")
		w.must(w.svc.DeclareEstate(w.ctx, "payments"))
		b := assignBatch(sel, "payments")
		w.classify(b)
		before := w.decisions()
		res := w.classify(b)
		if len(res.Decisions) != 0 || len(res.Skipped) != 3 {
			t.Errorf("%s: rerun = %+v", name, res)
		}
		if !reflect.DeepEqual(before, w.decisions()) {
			t.Errorf("%s: rerun changed the log", name)
		}
	}
}

// Scenario: Sequence follows parcel identity.
func TestBatchSequenceFollowsIdentity(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	res := w.classify(assignBatch(core.ParcelSelection{Parcels: pids(t, routeBase+"c", routeBase+"a", routeBase+"b")}, "payments"))
	if len(res.Decisions) != 3 {
		t.Fatalf("recorded %d", len(res.Decisions))
	}
	for i, l := range []string{"a", "b", "c"} {
		d := res.Decisions[i]
		if d.Subject != core.ParcelSubject(mustID(t, routeBase+l)) {
			t.Errorf("decision %d subject %s", i, d.Subject)
		}
		if i > 0 && d.Seq <= res.Decisions[i-1].Seq {
			t.Errorf("seq %d not after %d", d.Seq, res.Decisions[i-1].Seq)
		}
		if !d.DecidedAt.Equal(w.now) || !d.DecidedAt.Equal(res.Decisions[0].DecidedAt) {
			t.Errorf("decision %d time %v; want %v", i, d.DecidedAt, w.now)
		}
	}
}

// Scenario: Plan matches the command; Planning records nothing.
func TestBatchPlanMatchesCommand(t *testing.T) {
	w := routeWorld(t, "a", "b", "c")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, routeBase+"a"), "payments"))
	b := assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments")
	before := w.decisions()
	plan, err := w.svc.PlanParcelBatch(w.ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, w.decisions()) {
		t.Fatal("planning changed the log")
	}
	res := w.classify(b)
	var subjects []core.ParcelIdentity
	for _, d := range res.Decisions {
		subjects = append(subjects, d.Subject.Parcel())
	}
	if !reflect.DeepEqual(plan.Record, subjects) || !reflect.DeepEqual(plan.Skipped, res.Skipped) ||
		!reflect.DeepEqual(plan.Matched, res.Matched) {
		t.Errorf("plan %+v differs from result %+v", plan, res)
	}
}

// Scenario: Planning an invalid batch is rejected (covered with the command
// by batchRejects; asserted here on the plan alone).
func TestBatchPlanInvalidRejected(t *testing.T) {
	w := routeWorld(t, "a")
	_, err := w.svc.PlanParcelBatch(w.ctx, assignBatch(core.ParcelSelection{Filter: routeFilter()}, "payments"))
	if !errors.Is(err, core.ErrEstateUndeclared) {
		t.Errorf("got %v; want ErrEstateUndeclared", err)
	}
}
