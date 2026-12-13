package core_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// stubView is a hand-built RegisterView, so rule evaluation is tested
// independently of register resolution.
type stubView struct {
	membership map[core.ParcelIdentity]core.EstateName
	env        map[core.Subject]core.Environment
	declared   []core.EstateName
	parcels    []core.ParcelIdentity
}

func (v stubView) Record(core.Subject, core.RegisteredFact) (core.Record, bool) {
	return core.Record{}, false
}
func (v stubView) Membership(p core.ParcelIdentity) core.EstateName {
	if e, ok := v.membership[p]; ok {
		return e
	}
	return core.Commons
}
func (v stubView) Environment(s core.Subject) core.Environment { return v.env[s] }
func (v stubView) Title(s core.Subject) core.Title {
	if s.IsParcel() {
		return core.TitleOrphan
	}
	return core.TitleUnset
}
func (v stubView) Estates() []core.EstateName { return v.declared }
func (v stubView) Declared(e core.EstateName) bool {
	for _, d := range v.declared {
		if d == e {
			return true
		}
	}
	return false
}
func (v stubView) Members(e core.EstateName) []core.ParcelIdentity {
	var out []core.ParcelIdentity
	for _, p := range v.parcels {
		if v.Membership(p) == e {
			out = append(out, p)
		}
	}
	return out
}
func (v stubView) Parcels() []core.ParcelIdentity { return v.parcels }

// assignedRule is a test rule shaped like parcel-assigned.
type assignedRule struct{}

func (assignedRule) Name() string                                       { return "test-assigned" }
func (assignedRule) AppliesTo(s core.Subject, _ core.RegisterView) bool { return s.IsParcel() }
func (assignedRule) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	if e := f.Membership(s.Parcel()); e == core.Commons {
		return core.Fail("a declared estate", e.Canonical())
	}
	return core.Pass()
}

// readsKeyRule reads one surveyed fact key and fails when it is absent.
type readsKeyRule struct{ key core.FactKey }

func (r readsKeyRule) Name() string                                     { return "test-reads-" + string(r.key) }
func (readsKeyRule) AppliesTo(s core.Subject, _ core.RegisterView) bool { return s.IsParcel() }
func (r readsKeyRule) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	if _, st := f.Surveyed(s.Parcel(), r.key); st != core.ReadPresent {
		return core.Fail(string(r.key)+" present", string(st))
	}
	return core.Pass()
}

// ownerLabelRule requires an `owner` label.
type ownerLabelRule struct{}

func (ownerLabelRule) Name() string                                       { return "test-owner-label" }
func (ownerLabelRule) AppliesTo(s core.Subject, _ core.RegisterView) bool { return s.IsParcel() }
func (ownerLabelRule) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	if _, st := f.Label(s.Parcel(), "owner"); st != core.ReadPresent {
		return core.Fail("owner label", "none")
	}
	return core.Pass()
}

// sameLocationRule is a test aggregate: an estate's members share a location.
type sameLocationRule struct{}

func (sameLocationRule) Name() string { return "test-same-location" }
func (sameLocationRule) AppliesTo(s core.Subject, v core.RegisterView) bool {
	return s.IsEstate() && v.Declared(s.Estate())
}
func (sameLocationRule) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	seen := map[string]bool{}
	for _, m := range f.Members(s.Estate()) {
		if l, st := f.Location(m); st == core.ReadPresent {
			seen[string(l)] = true
		}
	}
	if len(seen) > 1 {
		var ls []string
		for l := range seen {
			ls = append(ls, l)
		}
		sort.Strings(ls)
		return core.Fail("one location", strings.Join(ls, ", "))
	}
	return core.Pass()
}

var fakeSuppliers = core.StarterSuppliers(core.SourceFake)

// conformance-rules spec "Each result is reachable" (not-applicable, pass,
// fail, unknown; the waived case is engine-level).
func TestEachResultIsReachable(t *testing.T) {
	inCommons := mustID(t, pName)
	assigned := mustID(t, qName)
	view := stubView{
		membership: map[core.ParcelIdentity]core.EstateName{assigned: "payments"},
		declared:   []core.EstateName{"payments"},
		parcels:    []core.ParcelIdentity{inCommons, assigned},
	}
	rows := concat(parcelRows(t, pName, "", nil), parcelRows(t, qName, "", nil))
	ev := core.NewEvaluator(view, rows, fakeSuppliers, nil)

	cases := []struct {
		name string
		rule core.Rule
		subj core.Subject
		want core.Result
	}{
		{"outside the selector", assignedRule{}, core.EstateSubject("payments"), core.ResultNotApplicable},
		{"satisfies the predicate", assignedRule{}, core.ParcelSubject(assigned), core.ResultPass},
		{"violates the predicate", assignedRule{}, core.ParcelSubject(inCommons), core.ResultFail},
		{"reads a fact key no surveyor supplies", readsKeyRule{key: "cost"}, core.ParcelSubject(inCommons), core.ResultUnknown},
	}
	for _, c := range cases {
		if got := ev.Evaluate(c.rule, c.subj, nil).Result; got != c.want {
			t.Errorf("%s: result %s, want %s", c.name, got, c.want)
		}
	}
}

// conformance-rules spec "No surveyor supplies the fact" (result part).
func TestNoSurveyorSuppliesTheFact(t *testing.T) {
	p := mustID(t, pName)
	ev := core.NewEvaluator(stubView{parcels: []core.ParcelIdentity{p}}, parcelRows(t, pName, "", nil), fakeSuppliers, nil)
	e := ev.Evaluate(readsKeyRule{key: "cost"}, core.ParcelSubject(p), nil)
	if e.Result != core.ResultUnknown {
		t.Errorf("result %s, want unknown", e.Result)
	}
}

// conformance-rules spec "Supplying source never covered the scope" (result
// part): the only supplier is a source that never covered projects/p.
func TestSupplyingSourceNeverCoveredScope(t *testing.T) {
	p := mustID(t, pName)
	suppliers := core.StarterSuppliers(core.SourceFake)
	suppliers["uptime"] = []core.Source{"monitoring"}
	view := stubView{parcels: []core.ParcelIdentity{p}}
	rows := parcelRows(t, pName, "", nil)

	never := core.NewEvaluator(view, rows, suppliers, map[core.Scope]core.CoverageStatus{
		testScope: core.Covered,
		{Source: "monitoring", Name: "projects/p"}: core.Failed,
	})
	if got := never.Evaluate(readsKeyRule{key: "uptime"}, core.ParcelSubject(p), nil).Result; got != core.ResultUnknown {
		t.Errorf("uncovered supplier: result %s, want unknown", got)
	}

	// Once the supplier covers the scope, the missing value is observed
	// absent, and the predicate decides.
	covered := core.NewEvaluator(view, rows, suppliers, map[core.Scope]core.CoverageStatus{
		testScope: core.Covered,
		{Source: "monitoring", Name: "projects/p"}: core.Covered,
	})
	if got := covered.Evaluate(readsKeyRule{key: "uptime"}, core.ParcelSubject(p), nil).Result; got != core.ResultFail {
		t.Errorf("covering supplier, value absent: result %s, want fail", got)
	}
}

// conformance-rules spec "Covered but absent is not unknown".
func TestCoveredButAbsentIsNotUnknown(t *testing.T) {
	p := mustID(t, pName)
	ev := core.NewEvaluator(stubView{parcels: []core.ParcelIdentity{p}}, parcelRows(t, pName, "", nil), fakeSuppliers, nil)
	e := ev.Evaluate(ownerLabelRule{}, core.ParcelSubject(p), nil)
	if e.Result != core.ResultFail {
		t.Errorf("observed with no labels: result %s, want fail (not unknown)", e.Result)
	}
	for _, tu := range e.Evidence {
		if tu.Fact == "observed/labels/owner" && tu.State != core.ReadAbsent {
			t.Errorf("owner label read state = %s, want absent", tu.State)
		}
	}
}

// conformance-rules spec "Evidence covers aggregate reads".
func TestEvidenceCoversAggregateReads(t *testing.T) {
	a, b := mustID(t, pName), mustID(t, qName)
	view := stubView{
		membership: map[core.ParcelIdentity]core.EstateName{a: "payments", b: "payments"},
		declared:   []core.EstateName{"payments"},
		parcels:    []core.ParcelIdentity{a, b},
	}
	rows := concat(parcelRows(t, pName, "us-central1", nil), parcelRows(t, qName, "us-west1", nil))
	e := core.NewEvaluator(view, rows, fakeSuppliers, nil).Evaluate(sameLocationRule{}, core.EstateSubject("payments"), nil)
	if e.Result != core.ResultFail {
		t.Fatalf("result %s, want fail", e.Result)
	}
	want := core.NewEvidence(
		core.EvidenceTuple{Subject: core.EstateSubject("payments"), Fact: "register/members", State: core.ReadPresent, Value: pName + "," + qName},
		core.EvidenceTuple{Subject: core.ParcelSubject(a), Fact: "observed/location", State: core.ReadPresent, Value: "us-central1"},
		core.EvidenceTuple{Subject: core.ParcelSubject(b), Fact: "observed/location", State: core.ReadPresent, Value: "us-west1"},
	)
	if len(e.Evidence) != len(want) {
		t.Fatalf("evidence = %v, want %v", e.Evidence, want)
	}
	for i := range want {
		if e.Evidence[i] != want[i] {
			t.Errorf("evidence[%d] = %v, want %v", i, e.Evidence[i], want[i])
		}
	}
}
