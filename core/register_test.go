package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

const (
	pName = "//compute.googleapis.com/projects/p/instances/a"
	qName = "//compute.googleapis.com/projects/p/instances/b"
)

func wantRecord(t *testing.T, reg *core.Register, s core.Subject, f core.RegisteredFact, value string, prov core.Provenance) {
	t.Helper()
	rec, ok := reg.Record(s, f)
	if !ok {
		t.Fatalf("no record for (%s, %s); want %s %s", s, f, value, prov)
	}
	if rec.Value != value || rec.Provenance != prov {
		t.Errorf("record (%s, %s) = %s %s; want %s %s", s, f, rec.Value, rec.Provenance, value, prov)
	}
}

// register spec "Record lookup" and "Assignment pins membership".
func TestRegisterAssignmentPinsMembership(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "us-central1", nil),
		seq(declare("payments"), classify(p, core.FactMembership, "payments")))
	wantRecord(t, reg, p, core.FactMembership, "payments", core.ProvenanceAdjudicated)
	if reg.Membership(p.Parcel()) != "payments" {
		t.Errorf("effective membership = %s", reg.Membership(p.Parcel()))
	}
}

// register spec "Absent record resolves to the default".
func TestRegisterAbsentRecordResolvesToDefault(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "us-central1", nil), seq(declare("payments")))
	if _, ok := reg.Record(p, core.FactMembership); ok {
		t.Error("no decision and no label: there must be no membership record")
	}
	if reg.Membership(p.Parcel()) != core.Commons {
		t.Errorf("effective membership = %s, want commons", reg.Membership(p.Parcel()))
	}
}

// register spec "Later decision wins".
func TestRegisterLaterDecisionWins(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", nil), seq(
		declare("payments"), declare("billing"),
		classify(p, core.FactMembership, "payments"),
		classify(p, core.FactMembership, "billing"),
	))
	wantRecord(t, reg, p, core.FactMembership, "billing", core.ProvenanceAdjudicated)
}

// register spec "Label induces membership".
func TestRegisterLabelInducesMembership(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", core.Labels{"estate": "payments"}), seq(declare("payments")))
	wantRecord(t, reg, p, core.FactMembership, "payments", core.ProvenanceInducedFromLabels)
}

// register spec "Label naming an undeclared estate induces nothing".
func TestRegisterUndeclaredEstateLabelInducesNothing(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", core.Labels{"estate": "unknown-thing"}), nil)
	if _, ok := reg.Record(p, core.FactMembership); ok {
		t.Error("a label naming an undeclared estate must induce no record")
	}
	if reg.Membership(p.Parcel()) != core.Commons {
		t.Error("the parcel must belong to the commons")
	}
}

// register spec "Induction follows the observation": the record is
// recomputed from the current labels on every resolution.
func TestRegisterInductionFollowsObservation(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	log := seq(declare("payments"), declare("billing"))
	before := core.ResolveRegister(parcelRows(t, pName, "", core.Labels{"estate": "payments"}), log)
	wantRecord(t, before, p, core.FactMembership, "payments", core.ProvenanceInducedFromLabels)
	after := core.ResolveRegister(parcelRows(t, pName, "", core.Labels{"estate": "billing"}), log)
	wantRecord(t, after, p, core.FactMembership, "billing", core.ProvenanceInducedFromLabels)
}

// register spec "Label induces environment override".
func TestRegisterLabelInducesEnvironmentOverride(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", core.Labels{"environment": "dev"}), seq(
		declare("payments"),
		classify(core.EstateSubject("payments"), core.FactEnvironment, "prod"),
		classify(p, core.FactMembership, "payments"),
	))
	wantRecord(t, reg, p, core.FactEnvironment, "dev", core.ProvenanceInducedFromLabels)
	if got := reg.Environment(p); got != "dev" {
		t.Errorf("effective environment = %q, want dev regardless of the estate's prod", got)
	}
}

// register spec "No labels induce nothing": the register holds no records,
// and every parcel resolves to the defaults.
func TestRegisterNoLabelsInduceNothing(t *testing.T) {
	reg := core.ResolveRegister(concat(
		parcelRows(t, pName, "us-central1", nil),
		parcelRows(t, qName, "global", core.Labels{}),
	), nil)
	if recs := reg.Records(); len(recs) != 0 {
		t.Errorf("register must hold no records; got %v", recs)
	}
	for _, id := range reg.Parcels() {
		s := core.ParcelSubject(id)
		if reg.Membership(id) != core.Commons || reg.Title(s) != core.TitleOrphan || !reg.Environment(s).IsUnset() {
			t.Errorf("%s must resolve to commons / orphan / unset", id)
		}
	}
	if len(reg.Parcels()) != 2 {
		t.Errorf("both parcels must exist; got %v", reg.Parcels())
	}
}

// A pin is never overwritten by a disagreeing induction (E6.6); the induction
// is still visible for drift detection.
func TestRegisterPinSurvivesDisagreeingInduction(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", core.Labels{"estate": "billing"}), seq(
		declare("payments"), declare("billing"), classify(p, core.FactMembership, "payments"),
	))
	wantRecord(t, reg, p, core.FactMembership, "payments", core.ProvenanceAdjudicated)
	if ind, ok := reg.Induction(p, core.FactMembership); !ok || ind.Value != "billing" {
		t.Errorf("induction must still report billing; got %+v %v", ind, ok)
	}
}

// estates spec "Member inherits the estate environment".
func TestEffectiveEnvironmentInherits(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", nil), seq(
		declare("payments"),
		classify(core.EstateSubject("payments"), core.FactEnvironment, "prod"),
		classify(p, core.FactMembership, "payments"),
	))
	if got := reg.Environment(p); got != "prod" {
		t.Errorf("effective environment = %q, want prod", got)
	}
}

// estates spec "Override wins over inheritance".
func TestEffectiveEnvironmentOverrideWins(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	pay := core.EstateSubject("payments")
	reg := core.ResolveRegister(parcelRows(t, pName, "", nil), seq(
		declare("payments"),
		classify(pay, core.FactEnvironment, "prod"),
		classify(p, core.FactMembership, "payments"),
		classify(p, core.FactEnvironment, "experiment"),
	))
	if got := reg.Environment(p); got != "experiment" {
		t.Errorf("effective environment = %q, want experiment", got)
	}
	if got := reg.Environment(pay); got != "prod" {
		t.Errorf("estate environment = %q, want prod (unchanged by the override)", got)
	}
}

// estates spec "Nothing set means unset".
func TestEffectiveEnvironmentUnset(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", nil), seq(declare("payments"),
		classify(core.EstateSubject("payments"), core.FactEnvironment, "prod")))
	if got := reg.Environment(p); !got.IsUnset() {
		t.Errorf("a commons parcel with no environment of its own must be unset; got %q", got)
	}
}

// Effective title: parcels default to orphan, estates to unset; a record wins.
func TestEffectiveTitle(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	pay := core.EstateSubject("payments")
	reg := core.ResolveRegister(parcelRows(t, pName, "", nil), seq(declare("payments")))
	if reg.Title(p) != core.TitleOrphan || reg.Title(pay) != core.TitleUnset {
		t.Errorf("defaults: parcel %q estate %q", reg.Title(p), reg.Title(pay))
	}
	reg = core.ResolveRegister(parcelRows(t, pName, "", nil), seq(declare("payments"),
		classify(p, core.FactTitle, "deliberately-mine"), classify(pay, core.FactTitle, "auto-created")))
	if reg.Title(p) != core.TitleDeliberatelyMine || reg.Title(pay) != core.TitleAutoCreated {
		t.Errorf("recorded: parcel %q estate %q", reg.Title(p), reg.Title(pay))
	}
}

// Members partition the existing parcels; Register satisfies RegisterView.
func TestRegisterMembersPartition(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	var view core.RegisterView = core.ResolveRegister(concat(
		parcelRows(t, pName, "", nil), parcelRows(t, qName, "", nil),
	), seq(declare("payments"), classify(p, core.FactMembership, "payments")))
	if m := view.Members("payments"); len(m) != 1 || m[0] != p.Parcel() {
		t.Errorf("payments members = %v", m)
	}
	if m := view.Members(core.Commons); len(m) != 1 || m[0].String() != qName {
		t.Errorf("commons members = %v", m)
	}
	if e := view.Estates(); len(e) != 1 || e[0] != "payments" || !view.Declared("payments") || view.Declared(core.Commons) {
		t.Errorf("declared estates = %v", e)
	}
}

// Admits mirrors what the register accepts from a classify decision: the
// commons or a declared estate as membership, and estate facts only for
// declared estates. Accept-reality is checked against it before appending.
func TestRegisterAdmits(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	reg := core.ResolveRegister(parcelRows(t, pName, "", nil), seq(declare("payments")))
	cases := []struct {
		name  string
		s     core.Subject
		f     core.RegisteredFact
		value string
		want  bool
	}{
		{"parcel to declared estate", p, core.FactMembership, "payments", true},
		{"parcel to commons", p, core.FactMembership, string(core.Commons), true},
		{"parcel to undeclared estate", p, core.FactMembership, "ghost", false},
		{"parcel environment", p, core.FactEnvironment, "prod", true},
		{"estate membership", core.EstateSubject("payments"), core.FactMembership, "payments", false},
		{"declared estate environment", core.EstateSubject("payments"), core.FactEnvironment, "prod", true},
		{"undeclared estate environment", core.EstateSubject("ghost"), core.FactEnvironment, "prod", false},
	}
	for _, c := range cases {
		if got := reg.Admits(c.s, c.f, c.value); got != c.want {
			t.Errorf("%s: Admits = %v, want %v", c.name, got, c.want)
		}
	}
}
