package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// estateLabelRule reads only the `estate` label, as a classification-drift
// finding's evidence does.
type estateLabelRule struct{}

func (estateLabelRule) Name() string                                       { return "test-estate-label" }
func (estateLabelRule) AppliesTo(s core.Subject, _ core.RegisterView) bool { return s.IsParcel() }
func (estateLabelRule) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	f.Label(s.Parcel(), "estate")
	return core.Fail("x", "y")
}

func fingerprintOf(t *testing.T, r core.Rule, s core.Subject, view core.RegisterView, rows []core.FactRow) core.Fingerprint {
	t.Helper()
	e := core.NewEvaluator(view, rows, fakeSuppliers, nil).Evaluate(r, s, nil)
	if e.Fingerprint == "" {
		t.Fatal("evaluation produced no fingerprint")
	}
	return e.Fingerprint
}

func twoMemberView(t *testing.T) stubView {
	a, b := mustID(t, pName), mustID(t, qName)
	return stubView{
		membership: map[core.ParcelIdentity]core.EstateName{a: "payments", b: "payments"},
		declared:   []core.EstateName{"payments"},
		parcels:    []core.ParcelIdentity{a, b},
	}
}

// findings spec "Cosmetic churn leaves the fingerprint unchanged": labels in
// a different order, and a location in different letter case.
func TestCosmeticChurnLeavesFingerprintUnchanged(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	view := stubView{parcels: []core.ParcelIdentity{p.Parcel()}}
	first := core.Labels{}
	first["estate"], first["team"], first["tier"] = "billing", "core", "1"
	second := core.Labels{}
	second["tier"], second["team"], second["estate"] = "1", "core", "billing"
	if fingerprintOf(t, estateLabelRule{}, p, view, parcelRows(t, pName, "", first)) !=
		fingerprintOf(t, estateLabelRule{}, p, view, parcelRows(t, pName, "", second)) {
		t.Error("label order must not change the fingerprint")
	}

	est := core.EstateSubject("payments")
	lower := concat(parcelRows(t, pName, "us-central1", nil), parcelRows(t, qName, "us-west1", nil))
	upper := concat(parcelRows(t, pName, " US-Central1", nil), parcelRows(t, qName, "US-WEST1 ", nil))
	if fingerprintOf(t, sameLocationRule{}, est, twoMemberView(t), lower) !=
		fingerprintOf(t, sameLocationRule{}, est, twoMemberView(t), upper) {
		t.Error("location casing must not change the fingerprint")
	}
}

// findings spec "Unrelated label change leaves the fingerprint unchanged".
func TestUnrelatedLabelChangeLeavesFingerprintUnchanged(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	view := stubView{parcels: []core.ParcelIdentity{p.Parcel()}}
	base := fingerprintOf(t, estateLabelRule{}, p, view, parcelRows(t, pName, "", core.Labels{"estate": "billing", "team": "core"}))
	for name, labels := range map[string]core.Labels{
		"added":   {"estate": "billing", "team": "core", "cost-center": "42"},
		"removed": {"estate": "billing"},
		"changed": {"estate": "billing", "team": "platform"},
	} {
		if got := fingerprintOf(t, estateLabelRule{}, p, view, parcelRows(t, pName, "", labels)); got != base {
			t.Errorf("%s unrelated label changed the fingerprint", name)
		}
	}
}

// findings spec "Material change alters the fingerprint".
func TestMaterialChangeAltersFingerprint(t *testing.T) {
	est := core.EstateSubject("payments")
	before := concat(parcelRows(t, pName, "us-central1", nil), parcelRows(t, qName, "us-west1", nil))
	after := concat(parcelRows(t, pName, "us-central1", nil), parcelRows(t, qName, "us-east1", nil))
	if fingerprintOf(t, sameLocationRule{}, est, twoMemberView(t), before) ==
		fingerprintOf(t, sameLocationRule{}, est, twoMemberView(t), after) {
		t.Error("a member moving from us-west1 to us-east1 must change the fingerprint")
	}

	p := core.ParcelSubject(mustID(t, pName))
	view := stubView{parcels: []core.ParcelIdentity{p.Parcel()}}
	if fingerprintOf(t, estateLabelRule{}, p, view, parcelRows(t, pName, "", core.Labels{"estate": "billing"})) ==
		fingerprintOf(t, estateLabelRule{}, p, view, parcelRows(t, pName, "", core.Labels{"estate": "ledger"})) {
		t.Error("a changed estate label must change the fingerprint")
	}
}

// The fingerprint is a SHA-256 over the normalized set: read order and
// duplicate reads do not matter.
func TestFingerprintIsOrderInsensitive(t *testing.T) {
	a := core.EvidenceTuple{Subject: core.EstateSubject("x"), Fact: "register/members", State: core.ReadPresent, Value: "1"}
	b := core.EvidenceTuple{Subject: core.EstateSubject("y"), Fact: "register/members", State: core.ReadPresent, Value: "2"}
	if core.NewEvidence(a, b).Fingerprint() != core.NewEvidence(b, a, b).Fingerprint() {
		t.Error("fingerprint must not depend on read order or repetition")
	}
	if len(core.NewEvidence(a, b).Fingerprint()) != 64 {
		t.Error("fingerprint must be a hex SHA-256")
	}
}
