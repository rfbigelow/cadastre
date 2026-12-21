package core_test

import (
	"fmt"
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

var singleLocationID = conformanceID(core.EstateSubject("payments"), "estate-single-location")

// paymentsAt returns the rows and decisions of a declared estate `payments`
// with one member per location.
func paymentsAt(t *testing.T, locs ...string) ([]core.FactRow, []core.Decision) {
	t.Helper()
	var rows []core.FactRow
	log := []core.Decision{declare("payments"), declare("ledger")}
	for i, loc := range locs {
		name := fmt.Sprintf("//compute.googleapis.com/projects/p/instances/m%d", i)
		rows = append(rows, parcelRows(t, name, loc, nil)...)
		log = append(log, classify(core.ParcelSubject(mustID(t, name)), core.FactMembership, "payments"))
	}
	return rows, log
}

// waived adds the owner's waiver of the single-location finding to the log,
// and checks that it takes effect.
func waived(t *testing.T, rows []core.FactRow, log []core.Decision) ([]core.Decision, core.Finding) {
	t.Helper()
	f := mustFinding(t, reconcileAt(rows, seq(log...), t0), singleLocationID)
	log = append(log, adjudicate(singleLocationID, f.Fingerprint, core.OutcomeWaive))
	wantStillWaived(t, reconcileAt(rows, seq(log...), t0))
	return log, f
}

func wantStillWaived(t *testing.T, out core.Output) {
	t.Helper()
	f := mustFinding(t, out, singleLocationID)
	if f.State != core.StateResolved || f.Outcome() != core.OutcomeWaive {
		t.Errorf("state %s outcome %s, want resolved waive", f.State, f.Outcome())
	}
	if got := resultOf(t, out, singleLocationID.Subject, "estate-single-location"); got != core.ResultWaived {
		t.Errorf("result %s, want waived", got)
	}
}

func wantReopened(t *testing.T, out core.Output, before core.Finding, observed string) {
	t.Helper()
	f := mustFinding(t, out, singleLocationID)
	if f.State != core.StateReopened {
		t.Errorf("state %s, want reopened", f.State)
	}
	if f.Fingerprint == before.Fingerprint {
		t.Error("the fingerprint must change with the region set")
	}
	if f.ObservedClaim != observed {
		t.Errorf("observed claim %q, want %q", f.ObservedClaim, observed)
	}
}

// join assigns one more parcel, at loc, to payments.
func join(t *testing.T, rows []core.FactRow, log []core.Decision, loc string) core.Output {
	t.Helper()
	const name = "//compute.googleapis.com/projects/p/instances/joins"
	rows = concat(rows, parcelRows(t, name, loc, nil))
	log = append(log, classify(core.ParcelSubject(mustID(t, name)), core.FactMembership, "payments"))
	return reconcileAt(rows, seq(log...), t0)
}

// conformance-rules spec "A member with no region joins" and "A member joins
// in a region already in the set".
func TestWaiverHoldsWhenMemberJoinsWithoutNewRegion(t *testing.T) {
	for name, loc := range map[string]string{
		"no location": "", "global": "global", "existing region": "us-west1", "zone of existing region": "us-west1-a",
	} {
		t.Run(name, func(t *testing.T) {
			rows, log := paymentsAt(t, "us-central1", "us-west1")
			log, _ = waived(t, rows, log)
			wantStillWaived(t, join(t, rows, log, loc))
		})
	}
}

// conformance-rules spec "A member leaves without emptying its region".
func TestWaiverHoldsWhenMemberLeavesRegionOccupied(t *testing.T) {
	rows, log := paymentsAt(t, "us-central1", "us-west1", "us-west1")
	log, _ = waived(t, rows, log)
	remaining, _ := paymentsAt(t, "us-central1", "us-west1") // m2 is observed absent
	wantStillWaived(t, reconcileAt(remaining, seq(log...), t0))
}

// conformance-rules spec "A new region reopens".
func TestNewRegionReopensWaiver(t *testing.T) {
	rows, log := paymentsAt(t, "us-central1", "us-west1")
	log, before := waived(t, rows, log)
	wantReopened(t, join(t, rows, log, "us-east1"), before, "us-central1, us-east1, us-west1")
}

// conformance-rules spec "A removed region reopens".
func TestRemovedRegionReopensWaiver(t *testing.T) {
	rows, log := paymentsAt(t, "us-central1", "us-west1", "us-east1")
	log, before := waived(t, rows, log)
	m2 := core.ParcelSubject(mustID(t, "//compute.googleapis.com/projects/p/instances/m2"))
	log = append(log, classify(m2, core.FactMembership, "ledger"))
	wantReopened(t, reconcileAt(rows, seq(log...), t0), before, "us-central1, us-west1")
}

// conformance-rules spec "A waived estate drops to one region".
func TestWaivedEstateDroppingToOneRegionPasses(t *testing.T) {
	rows, log := paymentsAt(t, "us-central1", "us-central1", "us-west1")
	log, _ = waived(t, rows, log)
	remaining, _ := paymentsAt(t, "us-central1", "us-central1") // m2 is observed absent
	out := reconcileAt(remaining, seq(log...), t0)
	if got := resultOf(t, out, singleLocationID.Subject, "estate-single-location"); got != core.ResultPass {
		t.Errorf("result %s, want pass, not waived", got)
	}
	if f, ok := out.Finding(singleLocationID); ok {
		t.Errorf("no finding must exist for the estate and rule; got %v", f)
	}
}

// findings spec "Material change alters the fingerprint", for a summarized
// rule: the estate's only member in us-west1 moves to us-east1.
func TestMemberMovingRegionReopensWaiver(t *testing.T) {
	rows, log := paymentsAt(t, "us-central1", "us-west1")
	log, before := waived(t, rows, log)
	moved, _ := paymentsAt(t, "us-central1", "us-east1")
	wantReopened(t, reconcileAt(moved, seq(log...), t0), before, "us-central1, us-east1")
}
