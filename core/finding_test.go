package core_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
)

func reconcileAt(rows []core.FactRow, decisions []core.Decision, now time.Time) core.Output {
	return core.Reconcile(core.Input{
		Facts:     rows,
		Coverage:  map[core.Scope]core.CoverageStatus{testScope: core.Covered},
		Decisions: decisions,
		Rules:     rules.Starter(),
		Suppliers: fakeSuppliers,
		Now:       now,
	})
}

func mustFinding(t *testing.T, out core.Output, id core.FindingID) core.Finding {
	t.Helper()
	f, ok := out.Finding(id)
	if !ok {
		t.Fatalf("no finding %s", id)
	}
	return f
}

// pinnedDrift sets up (parcel, membership) pinned to payments with the
// parcel's estate label as given.
func pinnedDrift(t *testing.T, label string) ([]core.FactRow, []core.Decision, core.FindingID) {
	p := core.ParcelSubject(mustID(t, pName))
	return parcelRows(t, pName, "", core.Labels{"estate": label}),
		[]core.Decision{declare("payments"), declare("billing"), declare("ledger"), classify(p, core.FactMembership, "payments")},
		classificationID(p, core.FactMembership)
}

// findings spec "Identical evidence does not re-raise" (state part).
func TestIdenticalEvidenceDoesNotReRaise(t *testing.T) {
	rows, log, id := pinnedDrift(t, "billing")
	f := mustFinding(t, reconcileAt(rows, seq(log...), t0), id)
	log = append(log, adjudicate(id, f.Fingerprint, core.OutcomeAcceptModel))
	// A later survey with the same labels (re-encoded) yields the same rows.
	again := mustFinding(t, reconcileAt(parcelRows(t, pName, "", core.Labels{"estate": "billing"}), seq(log...), t0.Add(24*time.Hour)), id)
	if again.State != core.StateResolved || again.Outcome() != core.OutcomeAcceptModel {
		t.Errorf("state %s outcome %s; want resolved accept-model", again.State, again.Outcome())
	}
}

// findings spec "Changed evidence reopens".
func TestChangedEvidenceReopens(t *testing.T) {
	rows, log, id := pinnedDrift(t, "billing")
	f := mustFinding(t, reconcileAt(rows, seq(log...), t0), id)
	log = append(log, adjudicate(id, f.Fingerprint, core.OutcomeAcceptModel))
	changed := mustFinding(t, reconcileAt(parcelRows(t, pName, "", core.Labels{"estate": "ledger"}), seq(log...), t0), id)
	if changed.State != core.StateReopened {
		t.Errorf("state %s, want reopened", changed.State)
	}
	if changed.RegisterClaim != "payments" || changed.ObservedClaim != "ledger" {
		t.Errorf("claims must reflect the new evidence; got %s vs %s", changed.RegisterClaim, changed.ObservedClaim)
	}
	if changed.Fingerprint == f.Fingerprint {
		t.Error("the fingerprint must change with the evidence")
	}
}

func waivedAssignment(t *testing.T, expiry time.Time) ([]core.FactRow, []core.Decision, core.FindingID) {
	p := core.ParcelSubject(mustID(t, pName))
	rows := parcelRows(t, pName, "", nil)
	id := conformanceID(p, "parcel-assigned")
	f := mustFinding(t, reconcileAt(rows, nil, t0), id)
	w := adjudicate(id, f.Fingerprint, core.OutcomeWaive)
	w.Expiry = expiry
	return rows, seq(w), id
}

// findings spec "Expired waiver reopens", including now equal to the expiry.
func TestExpiredWaiverReopens(t *testing.T) {
	expiry := t0.Add(48 * time.Hour)
	rows, log, id := waivedAssignment(t, expiry)
	p := id.Subject

	before := reconcileAt(rows, log, expiry.Add(-time.Second))
	if f := mustFinding(t, before, id); f.State != core.StateResolved || resultOf(t, before, p, "parcel-assigned") != core.ResultWaived {
		t.Errorf("before expiry: state %s, want resolved and waived", f.State)
	}
	for name, now := range map[string]time.Time{"at expiry": expiry, "after expiry": expiry.Add(time.Hour)} {
		out := reconcileAt(rows, log, now)
		if f := mustFinding(t, out, id); f.State != core.StateReopened {
			t.Errorf("%s: state %s, want reopened", name, f.State)
		}
		if got := resultOf(t, out, p, "parcel-assigned"); got != core.ResultFail {
			t.Errorf("%s: result %s, want fail (no longer waived)", name, got)
		}
	}
}

// adjudication spec "Waive without expiry" (state part).
func TestWaiveWithoutExpiryResolves(t *testing.T) {
	rows, log, id := waivedAssignment(t, time.Time{})
	for _, now := range []time.Time{t0, t0.AddDate(10, 0, 0)} {
		out := reconcileAt(rows, log, now)
		f := mustFinding(t, out, id)
		if f.State != core.StateResolved || f.Outcome() != core.OutcomeWaive {
			t.Errorf("at %v: state %s outcome %s, want resolved waive", now, f.State, f.Outcome())
		}
		if resultOf(t, out, id.Subject, "parcel-assigned") != core.ResultWaived {
			t.Errorf("at %v: rule must evaluate as waived", now)
		}
	}
}

// conformance-rules spec "Waiver takes precedence over failure".
func TestWaiverTakesPrecedenceOverFailure(t *testing.T) {
	rows, log, id := waivedAssignment(t, t0.Add(time.Hour))
	out := reconcileAt(rows, log, t0)
	if got := resultOf(t, out, id.Subject, "parcel-assigned"); got != core.ResultWaived {
		t.Errorf("result %s, want waived, not fail", got)
	}
	if f := mustFinding(t, out, id); f.NeedsAttention() {
		t.Error("a waived failure must not need attention")
	}
}

// A finding no decision addresses is open.
func TestUnadjudicatedFindingIsOpen(t *testing.T) {
	rows, log, id := pinnedDrift(t, "billing")
	if f := mustFinding(t, reconcileAt(rows, seq(log...), t0), id); f.State != core.StateOpen || f.Decision != nil {
		t.Errorf("state %s, want open with no decision", f.State)
	}
}
