package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// Keys group decisions that supersede one another (design D3; adjudication
// spec "The decision log is append-only and supersession is derived").
func TestDecisionKeys(t *testing.T) {
	p := core.ParcelSubject(mustID(t, "//x/p"))
	q := core.ParcelSubject(mustID(t, "//x/q"))
	pay := core.EstateSubject("payments")
	member := core.RegisteredRef(core.FactMembership)
	env := core.RegisteredRef(core.FactEnvironment)
	rule := core.RuleRef("parcel-assigned")

	same := []struct {
		name string
		a, b core.Decision
	}{
		{"declare: same estate",
			core.Decision{Kind: core.DecideDeclareEstate, Subject: pay},
			core.Decision{Kind: core.DecideDeclareEstate, Subject: pay, Reason: "again"}},
		{"classify: same subject and fact, different value",
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: member, Value: "payments"},
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: member, Value: "billing"}},
		{"adjudicate: same finding, different outcome and fingerprint",
			core.Decision{Kind: core.DecideAdjudicate, Subject: p, Fact: rule, Drift: core.DriftConformance, Outcome: core.OutcomeWaive, Fingerprint: "a"},
			core.Decision{Kind: core.DecideAdjudicate, Subject: p, Fact: rule, Drift: core.DriftConformance, Outcome: core.OutcomeAcceptModel, Fingerprint: "b"}},
	}
	for _, c := range same {
		if c.a.Key() != c.b.Key() {
			t.Errorf("%s: keys must be equal", c.name)
		}
	}

	differ := []struct {
		name string
		a, b core.Decision
	}{
		{"declare: different estates",
			core.Decision{Kind: core.DecideDeclareEstate, Subject: pay},
			core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("billing")}},
		{"classify: different fact",
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: member},
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: env}},
		{"classify: different subject",
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: member},
			core.Decision{Kind: core.DecideClassify, Subject: q, Fact: member}},
		{"adjudicate: different drift type",
			core.Decision{Kind: core.DecideAdjudicate, Subject: p, Fact: member, Drift: core.DriftClassification},
			core.Decision{Kind: core.DecideAdjudicate, Subject: p, Fact: member, Drift: core.DriftConformance}},
		{"classify vs adjudicate on the same subject and fact",
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: member},
			core.Decision{Kind: core.DecideAdjudicate, Subject: p, Fact: member, Drift: core.DriftClassification}},
	}
	for _, c := range differ {
		if c.a.Key() == c.b.Key() {
			t.Errorf("%s: keys must differ", c.name)
		}
	}
}

// A later decision on the same key marks the earlier one superseded; the
// earlier decision is still in the slice (E6.3).
func TestSupersessionDerivedFromOrder(t *testing.T) {
	p := core.ParcelSubject(mustID(t, "//x/p"))
	member := core.RegisteredRef(core.FactMembership)
	log := []core.Decision{
		{Seq: 1, Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments")},
		{Seq: 2, Kind: core.DecideClassify, Subject: p, Fact: member, Value: "payments"},
		{Seq: 3, Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("billing")},
		{Seq: 4, Kind: core.DecideClassify, Subject: p, Fact: member, Value: "billing"},
	}
	sup := core.Superseded(log)
	if !sup[2] || sup[1] || sup[3] || sup[4] || len(sup) != 1 {
		t.Errorf("only decision 2 is superseded; got %v", sup)
	}
	eff := core.Effective(log)
	if got := eff[log[1].Key()]; got.Seq != 4 || got.Value != "billing" {
		t.Errorf("effective decision for (p, membership) = %+v, want seq 4 billing", got)
	}
	if len(log) != 4 {
		t.Error("supersession must not remove decisions")
	}
}
