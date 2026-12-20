package cli_test

import (
	"context"
	"testing"
)

// End to end over the memory store and the fake surveyor: the
// hand-assignment workflow. Covers cli scenarios "Assignment clears the
// assignment finding", "Declaring and classifying an estate", and "Listing
// reflects classification".
func TestHandAssignmentWorkflow(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)

	// 2. two open conformance findings per parcel.
	fs := listFindingsJSON(t, f)
	if len(fs) != 4 {
		t.Fatalf("want 4 findings (2 per parcel), got %d", len(fs))
	}
	for _, fd := range fs {
		if fd.State != "open" || fd.Drift != "conformance" {
			t.Errorf("want open conformance, got %+v", fd)
		}
	}

	// 3-4. declare payments and assign vm to it.
	for _, args := range [][]string{
		{"estates", "declare", "payments"},
		{"parcels", "assign", "vm", "payments"},
	} {
		if err := f.run(t, args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}

	// 5. vm's parcel-assigned finding is gone; its environment-set remains.
	have := map[string]bool{}
	for _, fd := range listFindingsJSON(t, f) {
		have[fd.Subject.Name+" "+fd.Fact] = true
	}
	if have[vmID+" parcel-assigned"] || !have[vmID+" environment-set"] || !have[dbID+" parcel-assigned"] {
		t.Errorf("unexpected findings after assignment: %v", have)
	}

	// 6-7. give payments an environment; nothing is left on payments.
	if err := f.run(t, "estates", "set-environment", "payments", "prod"); err != nil {
		t.Fatal(err)
	}
	if fs := listFindingsJSON(t, f, "--estate", "payments"); len(fs) != 0 {
		t.Errorf("want no findings on payments, got %+v", fs)
	}

	// 8. payments has one member and no open findings.
	var payments *listedEstate
	es := listEstatesJSON(t, f)
	for i := range es {
		if es[i].Name == "payments" {
			payments = &es[i]
		}
	}
	if payments == nil || len(payments.Members) != 1 || payments.OpenFindings != 0 || payments.Environment != "prod" {
		t.Errorf("payments = %+v", payments)
	}
	for _, p := range listParcelsJSON(t, f) {
		if p.Identity == vmID && (p.Estate != "payments" || p.Environment != "prod") {
			t.Errorf("vm = %+v, want payments/prod", p)
		}
	}
}

// cli spec "Command without GCP access": every classification and
// adjudication command runs with a Surveyors factory that must never be
// called.
func TestCommandsNeverSurvey(t *testing.T) {
	f := newFixture(t) // the Surveyors factory errors and records if invoked
	ctx := context.Background()
	if _, err := f.svc.RunSurvey(ctx, day(1), twoParcelSurveyor(t)); err != nil {
		t.Fatal(err)
	}
	id := ruleFinding(t, vmID, "environment-set")
	fp := string(f.findingFor(t, id).Fingerprint)[:8]
	other := ruleFinding(t, dbID, "environment-set")
	otherFP := string(f.findingFor(t, other).Fingerprint)[:8]

	// Adjudications first: later classifications would resolve the findings.
	for _, args := range [][]string{
		{"findings", "adjudicate", other.Handle()[:8], "accept-model", "--fingerprint", otherFP},
		{"findings", "adjudicate", id.Handle()[:8], "waive", "--fingerprint", fp, "--reason", "r", "--expires", "2027-01-31"},
		{"estates", "declare", "payments"},
		{"estates", "set-environment", "payments", "prod"},
		{"estates", "set-title", "payments", "deliberately-mine"},
		{"parcels", "assign", "vm", "payments"},
		{"parcels", "set-environment", "vm", "dev"},
		{"parcels", "set-title", "vm", "deliberately-mine"},
	} {
		before := len(f.decisions(t))
		if err := f.run(t, args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if len(f.decisions(t)) != before+1 {
			t.Errorf("%v must record exactly one decision", args)
		}
	}
	if f.surveyorsBuilt {
		t.Error("a classification or adjudication command built surveyors")
	}
}
