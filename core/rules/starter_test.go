package rules_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
)

var scope = core.Scope{Source: core.SourceFake, Name: "projects/p"}

func id(t *testing.T, name string) core.ParcelIdentity {
	t.Helper()
	p, err := core.NewParcelIdentity("//compute.googleapis.com/projects/p/instances/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// rows builds the fact rows a covering fake survey leaves: existence and,
// when given, location.
func rows(locs map[core.ParcelIdentity]string) []core.FactRow {
	at := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	var out []core.FactRow
	for p, l := range locs {
		out = append(out, core.FactRow{Subject: p, Key: core.FactExistence, Canonical: "true", Scope: scope, ValidFrom: at})
		if l != "" {
			out = append(out, core.FactRow{Subject: p, Key: core.FactLocation, Canonical: core.NewLocation(l).Canonical(), Scope: scope, ValidFrom: at})
		}
	}
	return out
}

// stubView is a hand-built RegisterView (task 3.3: rules are tested against
// a stub, not the resolved register).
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
func (v stubView) Environment(s core.Subject) core.Environment {
	if e, ok := v.env[s]; ok {
		return e
	}
	if s.IsParcel() {
		return v.env[core.EstateSubject(v.Membership(s.Parcel()))]
	}
	return core.EnvironmentUnset
}
func (v stubView) Title(core.Subject) core.Title { return core.TitleOrphan }
func (v stubView) Estates() []core.EstateName    { return v.declared }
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

func evaluate(view stubView, locs map[core.ParcelIdentity]string, r core.Rule, s core.Subject) core.Evaluation {
	return core.NewEvaluator(view, rows(locs), core.StarterSuppliers(core.SourceFake), nil).Evaluate(r, s, nil)
}

func ruleNamed(t *testing.T, name string) core.Rule {
	t.Helper()
	for _, r := range rules.Starter() {
		if r.Name() == name {
			return r
		}
	}
	t.Fatalf("no starter rule %q", name)
	return nil
}

// conformance-rules spec "Starter rules on an unaligned estate".
func TestStarterRulesOnUnalignedEstate(t *testing.T) {
	a, b := id(t, "a"), id(t, "b")
	view := stubView{parcels: []core.ParcelIdentity{a, b}}
	locs := map[core.ParcelIdentity]string{a: "us-central1", b: "us-west1"}
	if len(rules.Starter()) != 3 {
		t.Fatalf("want three starter rules, got %d", len(rules.Starter()))
	}
	subjects := []core.Subject{core.ParcelSubject(a), core.ParcelSubject(b), core.EstateSubject(core.Commons)}
	for _, s := range subjects {
		for _, r := range rules.Starter() {
			got := evaluate(view, locs, r, s).Result
			want := core.ResultNotApplicable
			if s.IsParcel() && (r.Name() == "parcel-assigned" || r.Name() == "environment-set") {
				want = core.ResultFail
			}
			if got != want {
				t.Errorf("%s on %s: %s, want %s", r.Name(), s, got, want)
			}
		}
	}
}

// conformance-rules spec "Inherited environment satisfies environment-set".
func TestInheritedEnvironmentSatisfiesEnvironmentSet(t *testing.T) {
	a := id(t, "a")
	view := stubView{
		membership: map[core.ParcelIdentity]core.EstateName{a: "payments"},
		env:        map[core.Subject]core.Environment{core.EstateSubject("payments"): "prod"},
		declared:   []core.EstateName{"payments"},
		parcels:    []core.ParcelIdentity{a},
	}
	if got := evaluate(view, map[core.ParcelIdentity]string{a: ""}, ruleNamed(t, "environment-set"), core.ParcelSubject(a)).Result; got != core.ResultPass {
		t.Errorf("result %s, want pass", got)
	}
}

func estateOf(ps ...core.ParcelIdentity) stubView {
	m := map[core.ParcelIdentity]core.EstateName{}
	for _, p := range ps {
		m[p] = "payments"
	}
	return stubView{membership: m, declared: []core.EstateName{"payments"}, parcels: ps}
}

// conformance-rules spec "Fewer than two regional members is not applicable".
func TestFewerThanTwoRegionalMembersNotApplicable(t *testing.T) {
	a, b := id(t, "a"), id(t, "b")
	got := evaluate(estateOf(a, b), map[core.ParcelIdentity]string{a: "us-central1", b: "global"},
		ruleNamed(t, "estate-single-location"), core.EstateSubject("payments")).Result
	if got != core.ResultNotApplicable {
		t.Errorf("result %s, want not-applicable", got)
	}
}

// conformance-rules spec "Aggregate predicate over members" (global ignored).
func TestAggregatePredicateOverMembers(t *testing.T) {
	a, b, c := id(t, "a"), id(t, "b"), id(t, "c")
	got := evaluate(estateOf(a, b, c), map[core.ParcelIdentity]string{a: "us-central1", b: "us-central1", c: "global"},
		ruleNamed(t, "estate-single-location"), core.EstateSubject("payments")).Result
	if got != core.ResultPass {
		t.Errorf("result %s, want pass", got)
	}
}

// conformance-rules spec "Aggregate predicate detects disagreement", with
// the evidence of "Evidence covers aggregate reads".
func TestAggregatePredicateDetectsDisagreement(t *testing.T) {
	a, b := id(t, "a"), id(t, "b")
	e := evaluate(estateOf(a, b), map[core.ParcelIdentity]string{a: "us-central1", b: "us-west1"},
		ruleNamed(t, "estate-single-location"), core.EstateSubject("payments"))
	if e.Result != core.ResultFail || e.Subject != core.EstateSubject("payments") {
		t.Fatalf("result %s on %s, want fail on the estate", e.Result, e.Subject)
	}
	if e.Observed != "us-central1, us-west1" {
		t.Errorf("observed claim %q must list both locations", e.Observed)
	}
	reads := map[core.Subject]string{}
	for _, tu := range e.Evidence {
		if tu.Fact == "observed/location" {
			reads[tu.Subject] = tu.Value
		}
	}
	if reads[core.ParcelSubject(a)] != "us-central1" || reads[core.ParcelSubject(b)] != "us-west1" {
		t.Errorf("evidence must record each member's location; got %v", reads)
	}
}

// Zones compare by region; global and multi-regions are not regional (the
// design's open question, settled against the surveyed estate's values).
func TestRegion(t *testing.T) {
	for loc, want := range map[core.Location]string{
		"us-central1": "us-central1", "us-central1-a": "us-central1", "us-central1-ai1a": "us-central1",
		"europe-west10": "europe-west10", "global": "", "us": "", "eu": "", "": "",
	} {
		if got := rules.Region(loc); got != want {
			t.Errorf("Region(%q) = %q, want %q", loc, got, want)
		}
	}
	a, b := id(t, "a"), id(t, "b")
	if got := evaluate(estateOf(a, b), map[core.ParcelIdentity]string{a: "us-central1-a", b: "us-central1-b"},
		ruleNamed(t, "estate-single-location"), core.EstateSubject("payments")).Result; got != core.ResultPass {
		t.Errorf("two zones of one region: %s, want pass", got)
	}
}
