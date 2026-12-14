package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/memory"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

// TestCycle is the S6.2 full cycle, driven only through the Service API
// over the fake surveyor, the memory store, and the memory decision log:
// ingest -> reconcile -> findings -> declare/assign/adjudicate -> re-survey
// (identical, cosmetic, material) -> re-reconcile.
func TestCycle(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	svc := core.NewService(memory.New(), memory.NewDecisionLog(), rules.Starter(), core.StarterSuppliers(core.SourceFake),
		core.WithClock(func() time.Time { return now }))
	id := mustID(t, pName)
	p := core.ParcelSubject(id)
	parcel := func(loc string, labels core.Labels) *fake.Surveyor {
		return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{{
			Identity: id, AssetType: "compute.googleapis.com/Instance", Location: core.NewLocation(loc), Name: "vm", Labels: labels,
		}}}}}
	}
	survey := func(s *fake.Surveyor) {
		t.Helper()
		now = now.Add(time.Hour)
		if _, err := svc.RunSurvey(ctx, now, s); err != nil {
			t.Fatal(err)
		}
	}
	must := func(_ core.Decision, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	findings := func(f core.FindingFilter) map[core.FindingID]core.Finding {
		t.Helper()
		fs, err := svc.Findings(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		out := map[core.FindingID]core.Finding{}
		for _, x := range fs {
			out[x.ID] = x
		}
		return out
	}
	assigned := conformanceID(p, "parcel-assigned")
	envSet := conformanceID(p, "environment-set")
	drift := classificationID(p, core.FactMembership)

	// Ingest and first reconciliation: the unaligned parcel fails both
	// per-parcel starter rules.
	survey(parcel("us-central1", nil))
	open := findings(core.FindingFilter{})
	if len(open) != 2 || open[assigned].State != core.StateOpen || open[envSet].State != core.StateOpen {
		t.Fatalf("first reconciliation: want open parcel-assigned and environment-set; got %v", open)
	}

	// reconciliation spec "Assignment resolves one finding and exposes
	// another": the assignment finding goes, the environment finding stays
	// with the same identity.
	must(svc.DeclareEstate(ctx, "payments"))
	must(svc.AssignParcel(ctx, id, "payments"))
	open = findings(core.FindingFilter{IncludeResolved: true})
	if _, ok := open[assigned]; ok {
		t.Error("after assignment the parcel-assigned finding must be gone")
	}
	if f, ok := open[envSet]; !ok || f.ID != envSet || f.State != core.StateOpen {
		t.Errorf("after assignment the environment-set finding must remain, same identity; got %v", open)
	}

	// reconciliation spec "Setting the estate environment clears the
	// remaining finding".
	must(svc.SetEnvironment(ctx, core.EstateSubject("payments"), "prod"))
	if all := findings(core.FindingFilter{Subject: &p, IncludeResolved: true}); len(all) != 0 {
		t.Fatalf("with the estate environment set the parcel has no finding; got %v", all)
	}

	// A label disagreeing with the pinned membership raises classification
	// drift rather than moving the parcel (E6.6).
	must(svc.DeclareEstate(ctx, "billing"))
	must(svc.DeclareEstate(ctx, "ledger"))
	survey(parcel("us-central1", core.Labels{"estate": "billing"}))
	first, ok := findings(core.FindingFilter{})[drift]
	if !ok || first.State != core.StateOpen || first.RegisterClaim != "payments" || first.ObservedClaim != "billing" {
		t.Fatalf("want open drift payments vs billing; got %+v %v", first, ok)
	}
	must(svc.Adjudicate(ctx, core.Adjudication{Finding: drift, Fingerprint: first.Fingerprint, Outcome: core.OutcomeAcceptModel, Reason: "billing label is stale"}))

	// findings spec "Identical evidence does not re-raise".
	survey(parcel("us-central1", core.Labels{"estate": "billing"}))
	if _, ok := findings(core.FindingFilter{})[drift]; ok {
		t.Error("identical evidence must not re-raise the finding in the default query")
	}
	if f := findings(core.FindingFilter{IncludeResolved: true})[drift]; f.State != core.StateResolved || f.Outcome() != core.OutcomeAcceptModel || f.Fingerprint != first.Fingerprint {
		t.Errorf("identical evidence: state %s outcome %s, want resolved accept-model with the same fingerprint", f.State, f.Outcome())
	}

	// Cosmetic churn (location casing, an unrelated label) is silent too.
	survey(parcel("US-CENTRAL1", core.Labels{"team": "core", "estate": "billing"}))
	if f := findings(core.FindingFilter{IncludeResolved: true})[drift]; f.State != core.StateResolved || f.Fingerprint != first.Fingerprint {
		t.Errorf("cosmetic churn: state %s, want resolved with an unchanged fingerprint", f.State)
	}

	// findings specs "Identity is stable across surveys" and "Changed
	// evidence reopens".
	survey(parcel("us-central1", core.Labels{"estate": "ledger"}))
	reopened, ok := findings(core.FindingFilter{})[drift]
	if !ok || reopened.ID != first.ID || reopened.Fingerprint == first.Fingerprint {
		t.Fatalf("material change: want the same identity with a new fingerprint; got %+v", reopened)
	}
	if reopened.State != core.StateReopened || reopened.ObservedClaim != "ledger" || reopened.RegisterClaim != "payments" {
		t.Errorf("material change: state %s claims %s vs %s; want reopened payments vs ledger", reopened.State, reopened.RegisterClaim, reopened.ObservedClaim)
	}
	if n := len(findings(core.FindingFilter{Drift: core.DriftClassification, IncludeResolved: true})); n != 1 {
		t.Errorf("exactly one classification-drift finding; got %d", n)
	}

	// Accepting reality re-records the register from the label and ends
	// the divergence; nothing else is left to attend to.
	must(svc.Adjudicate(ctx, core.Adjudication{Finding: drift, Fingerprint: reopened.Fingerprint, Outcome: core.OutcomeAcceptReality, Reason: "it moved"}))
	rec, ok, err := svc.Record(ctx, p, core.FactMembership)
	if err != nil || !ok || rec.Value != "ledger" || !rec.Pinned() {
		t.Errorf("register must hold ledger, adjudicated; got %+v %v %v", rec, ok, err)
	}
	if left := findings(core.FindingFilter{Subject: &p, IncludeResolved: true}); len(left) != 1 {
		// ledger has no environment, so environment-set fails again: the
		// reconciliation converges one finding at a time (S4.2).
		t.Errorf("want only the new environment-set finding; got %v", left)
	} else if _, ok := left[envSet]; !ok {
		t.Errorf("want the environment-set finding; got %v", left)
	}
}
