package core_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
)

var t0 = time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)

func reconcile(rows []core.FactRow, decisions []core.Decision, rs ...core.Rule) core.Output {
	if rs == nil {
		rs = rules.Starter()
	}
	return core.Reconcile(core.Input{
		Facts:     rows,
		Coverage:  map[core.Scope]core.CoverageStatus{testScope: core.Covered},
		Decisions: decisions,
		Rules:     rs,
		Suppliers: fakeSuppliers,
		Now:       t0,
	})
}

func conformanceID(s core.Subject, rule string) core.FindingID {
	return core.FindingID{Subject: s, Fact: core.RuleRef(rule), Drift: core.DriftConformance}
}

func classificationID(s core.Subject, f core.RegisteredFact) core.FindingID {
	return core.FindingID{Subject: s, Fact: core.RegisteredRef(f), Drift: core.DriftClassification}
}

func findingsOf(out core.Output, s core.Subject) []core.Finding {
	var fs []core.Finding
	for _, f := range out.Findings {
		if f.ID.Subject == s {
			fs = append(fs, f)
		}
	}
	return fs
}

func resultOf(t *testing.T, out core.Output, s core.Subject, rule string) core.Result {
	t.Helper()
	for _, e := range out.Evaluations {
		if e.Subject == s && e.Rule == rule {
			return e.Result
		}
	}
	t.Fatalf("no evaluation of %s on %s", rule, s)
	return ""
}

func adjudicate(id core.FindingID, fp core.Fingerprint, o core.Outcome) core.Decision {
	return core.Decision{Kind: core.DecideAdjudicate, Subject: id.Subject, Fact: id.Fact, Drift: id.Drift, Fingerprint: fp, Outcome: o, Reason: "test"}
}

// reconciliation spec "Failing rule raises a finding".
func TestFailingRuleRaisesFinding(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	out := reconcile(parcelRows(t, pName, "", nil), nil, rules.ParcelAssigned{})
	if f, ok := out.Finding(conformanceID(p, "parcel-assigned")); !ok || f.State != core.StateOpen {
		t.Fatalf("want one open parcel-assigned finding; got %+v %v", f, ok)
	}
	if len(out.Findings) != 1 {
		t.Errorf("exactly one finding; got %d", len(out.Findings))
	}
}

// reconciliation spec "Passing rule raises nothing".
func TestPassingRuleRaisesNothing(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	out := reconcile(parcelRows(t, pName, "", nil),
		seq(declare("payments"), classify(p, core.FactMembership, "payments")), rules.ParcelAssigned{})
	if _, ok := out.Finding(conformanceID(p, "parcel-assigned")); ok {
		t.Error("a parcel assigned to a declared estate must raise no parcel-assigned finding")
	}
}

// reconciliation spec "First reconciliation of an unlabeled estate", and
// findings spec "One finding per divergence".
func TestFirstReconciliationOfUnlabeledEstate(t *testing.T) {
	rows := concat(parcelRows(t, pName, "us-central1", nil), parcelRows(t, qName, "global", nil))
	out := reconcile(rows, nil)
	if len(out.Findings) != 4 {
		t.Errorf("want 2 findings per parcel (4); got %d", len(out.Findings))
	}
	for _, name := range []string{pName, qName} {
		s := core.ParcelSubject(mustID(t, name))
		fs := findingsOf(out, s)
		if len(fs) != 2 {
			t.Fatalf("%s: %d findings, want 2", name, len(fs))
		}
		a, okA := out.Finding(conformanceID(s, "parcel-assigned"))
		e, okE := out.Finding(conformanceID(s, "environment-set"))
		if !okA || !okE || a.ID == e.ID {
			t.Errorf("%s: want distinct parcel-assigned and environment-set findings", name)
		}
		for _, f := range fs {
			if f.State != core.StateOpen || f.ID.Drift != core.DriftConformance {
				t.Errorf("%s: finding %s must be open conformance", name, f.ID)
			}
		}
	}
}

// reconciliation spec "Pin versus label" and register spec "Disagreeing
// label does not overwrite the pin".
func TestPinVersusLabel(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	out := reconcile(parcelRows(t, pName, "", core.Labels{"estate": "billing"}), seq(
		declare("payments"), declare("billing"), classify(p, core.FactMembership, "payments")))
	rec, _ := out.Register.Record(p, core.FactMembership)
	if rec.Value != "payments" || !rec.Pinned() {
		t.Errorf("the pin must stand; register reads %+v", rec)
	}
	f, ok := out.Finding(classificationID(p, core.FactMembership))
	if !ok || f.RegisterClaim != "payments" || f.ObservedClaim != "billing" {
		t.Fatalf("want classification drift payments vs billing; got %+v %v", f, ok)
	}
	n := 0
	for _, f := range out.Findings {
		if f.ID.Drift == core.DriftClassification {
			n++
		}
	}
	if n != 1 {
		t.Errorf("exactly one classification-drift finding; got %d", n)
	}
}

// reconciliation spec "Environment pin versus label".
func TestEnvironmentPinVersusLabel(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	out := reconcile(parcelRows(t, pName, "", core.Labels{"environment": "dev"}),
		seq(classify(p, core.FactEnvironment, "prod")))
	f, ok := out.Finding(classificationID(p, core.FactEnvironment))
	if !ok || f.RegisterClaim != "prod" || f.ObservedClaim != "dev" {
		t.Fatalf("want classification drift prod vs dev; got %+v %v", f, ok)
	}
}

// reconciliation spec "Pin with no induction".
func TestPinWithNoInduction(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	log := seq(declare("payments"), classify(p, core.FactMembership, "payments"))
	for name, labels := range map[string]core.Labels{
		"no estate label":   {"team": "core"},
		"undeclared estate": {"estate": "unknown-thing"},
	} {
		out := reconcile(parcelRows(t, pName, "", labels), log)
		if _, ok := out.Finding(classificationID(p, core.FactMembership)); ok {
			t.Errorf("%s: no classification-drift finding expected", name)
		}
	}
}

// register spec "Agreeing label is silent".
func TestAgreeingLabelIsSilent(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	out := reconcile(parcelRows(t, pName, "", core.Labels{"estate": "payments"}),
		seq(declare("payments"), classify(p, core.FactMembership, "payments")))
	if _, ok := out.Finding(classificationID(p, core.FactMembership)); ok {
		t.Error("an agreeing label must raise no classification drift")
	}
}

// register spec "Induction follows the observation" (finding part): an
// unpinned induced record never raises classification drift.
func TestInductionWithoutPinRaisesNoDrift(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	out := reconcile(parcelRows(t, pName, "", core.Labels{"estate": "billing"}), seq(declare("payments"), declare("billing")))
	if _, ok := out.Finding(classificationID(p, core.FactMembership)); ok {
		t.Error("an induced record with no pin must raise no classification drift")
	}
}

// conformance-rules spec "Each result is reachable" (waived case) and
// "Waiver takes precedence over failure" (result part).
func TestWaivedResultIsReachable(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	rows := parcelRows(t, pName, "", nil)
	first := reconcile(rows, nil, rules.ParcelAssigned{})
	f, _ := first.Finding(conformanceID(p, "parcel-assigned"))
	w := adjudicate(f.ID, f.Fingerprint, core.OutcomeWaive)
	w.Expiry = t0.Add(time.Hour)
	out := reconcile(rows, seq(w), rules.ParcelAssigned{})
	if got := resultOf(t, out, p, "parcel-assigned"); got != core.ResultWaived {
		t.Errorf("result %s, want waived", got)
	}
}

// conformance-rules specs "No surveyor supplies the fact" and "Supplying
// source never covered the scope" (no-finding part).
func TestUnknownRaisesNoFinding(t *testing.T) {
	p := core.ParcelSubject(mustID(t, pName))
	rows := parcelRows(t, pName, "", nil)
	out := reconcile(rows, nil, readsKeyRule{key: "cost"})
	if resultOf(t, out, p, "test-reads-cost") != core.ResultUnknown || len(out.Findings) != 0 {
		t.Errorf("no supplier: want unknown and no finding; got %d findings", len(out.Findings))
	}

	suppliers := core.StarterSuppliers(core.SourceFake)
	suppliers["uptime"] = []core.Source{"monitoring"}
	out = core.Reconcile(core.Input{
		Facts:     rows,
		Coverage:  map[core.Scope]core.CoverageStatus{testScope: core.Covered},
		Rules:     []core.Rule{readsKeyRule{key: "uptime"}},
		Suppliers: suppliers,
		Now:       t0,
	})
	if resultOf(t, out, p, "test-reads-uptime") != core.ResultUnknown || len(out.Findings) != 0 {
		t.Errorf("uncovered supplier: want unknown and no finding; got %d findings", len(out.Findings))
	}
}
