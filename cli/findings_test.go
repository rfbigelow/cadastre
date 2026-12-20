package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

type listedFinding struct {
	Handle  string `json:"handle"`
	Subject struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	} `json:"subject"`
	Fact          string `json:"fact"`
	Drift         string `json:"drift"`
	State         string `json:"state"`
	RegisterClaim string `json:"registerClaim"`
	ObservedClaim string `json:"observedClaim"`
	Fingerprint   string `json:"fingerprint"`
	Decision      *struct {
		Seq     int64  `json:"seq"`
		Outcome string `json:"outcome"`
		Reason  string `json:"reason"`
		Expiry  string `json:"expiry"`
	} `json:"decision"`
	Evidence []struct {
		Subject struct {
			Kind string `json:"kind"`
			Name string `json:"name"`
		} `json:"subject"`
		Fact  string `json:"fact"`
		State string `json:"state"`
		Value string `json:"value"`
	} `json:"evidence"`
}

func listFindingsJSON(t *testing.T, f *fixture, args ...string) []listedFinding {
	t.Helper()
	if err := f.run(t, append([]string{"findings", "list", "-o", "json"}, args...)...); err != nil {
		t.Fatal(err)
	}
	var fs []listedFinding
	if err := json.Unmarshal(f.out.Bytes(), &fs); err != nil {
		t.Fatalf("not well-formed JSON: %v\n%s", err, f.out.String())
	}
	return fs
}

// oneParcel is a fixture with the single unlabeled parcel vm.
func oneParcel(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, labelledSurveyor(t, nil))
	f.sync(t)
	return f
}

// cli spec "First reconciliation from the command line" (golden
// findings_list.golden).
func TestFindingsListFirstReconciliation(t *testing.T) {
	f := oneParcel(t)
	if err := f.run(t, "findings", "list"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "findings_list.golden", f.out.Bytes())

	fs := listFindingsJSON(t, f)
	if len(fs) != 2 {
		t.Fatalf("want two findings, got %d", len(fs))
	}
	facts := map[string]bool{}
	for _, fd := range fs {
		facts[fd.Fact] = true
		if fd.State != "open" || fd.Drift != "conformance" || fd.Subject.Name != vmID {
			t.Errorf("unexpected finding %+v", fd)
		}
	}
	if !facts["parcel-assigned"] || !facts["environment-set"] {
		t.Errorf("want parcel-assigned and environment-set, got %v", facts)
	}
}

// cli spec "Resolved findings are hidden by default": adjudication seeded
// through core.
func TestFindingsListHidesResolved(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	seed(t)(f.svc.Adjudicate(context.Background(), core.Adjudication{
		Finding: id, Fingerprint: f.findingFor(t, id).Fingerprint, Outcome: core.OutcomeAcceptModel,
	}))
	fs := listFindingsJSON(t, f)
	if len(fs) != 1 || fs[0].Fact != "environment-set" {
		t.Errorf("want only environment-set, got %+v", fs)
	}
}

// cli spec "JSON carries full identifiers".
func TestFindingsListJSONCarriesFullIdentifiers(t *testing.T) {
	f := oneParcel(t)
	for _, fd := range listFindingsJSON(t, f) {
		if len(fd.Handle) != 64 || len(fd.Fingerprint) != 64 {
			t.Errorf("handle %q / fingerprint %q must be 64 characters", fd.Handle, fd.Fingerprint)
		}
		if fd.Subject.Kind != "parcel" || fd.Subject.Name != vmID || fd.Fact == "" || fd.Drift == "" {
			t.Errorf("incomplete finding %+v", fd)
		}
		if fd.Decision != nil {
			t.Errorf("an undecided finding has decision null, got %+v", fd.Decision)
		}
	}
	// decision is present as null, not omitted.
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal(f.out.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw[0]["decision"]) != "null" {
		t.Errorf("decision must be null, got %s", raw[0]["decision"])
	}
}

// findings list with nothing to show is [] and never null (design D9).
func TestFindingsListEmptyIsArray(t *testing.T) {
	f := newFixture(t)
	if err := f.run(t, "findings", "list", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(f.out.String()) != "[]" {
		t.Errorf("want [], got %q", f.out.String())
	}
}

// cli spec "Filter by rule".
func TestFindingsFilterByRule(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	fs := listFindingsJSON(t, f, "--rule", "environment-set")
	if len(fs) != 2 {
		t.Fatalf("want one per parcel, got %d", len(fs))
	}
	for _, fd := range fs {
		if fd.Fact != "environment-set" {
			t.Errorf("unexpected fact %s", fd.Fact)
		}
	}
}

// cli spec "Filter by estate".
func TestFindingsFilterByEstate(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	ok := seed(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))
	fs := listFindingsJSON(t, f, "--estate", "payments")
	if len(fs) == 0 {
		t.Fatal("want vm's findings")
	}
	for _, fd := range fs {
		if fd.Subject.Name != vmID && fd.Subject.Name != "payments" {
			t.Errorf("finding on %s is outside payments", fd.Subject.Name)
		}
	}
	if err := f.run(t, "findings", "list", "--estate", "nope"); !errors.Is(err, core.ErrEstateUndeclared) {
		t.Errorf("undeclared estate must be rejected, got %v", err)
	}
}

// cli spec "Filter by parcel, drift type, and state".
func TestFindingsFilterByParcelDriftState(t *testing.T) {
	surv := labelledSurveyor(t, nil)
	f := newFixture(t, surv)
	f.sync(t)
	ok := seed(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.DeclareEstate(ctx, "billing"))
	ok(f.svc.DeclareEstate(ctx, "ledger"))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))
	surv.Scopes["projects/p"] = labelledSurveyor(t, core.Labels{"estate": "billing"}).Scopes["projects/p"]
	f.sync(t)

	drift := core.FindingID{Subject: core.ParcelSubject(mustID(t, vmID)), Fact: core.RegisteredRef(core.FactMembership), Drift: core.DriftClassification}
	fp := f.findingFor(t, drift).Fingerprint
	ok(f.svc.Adjudicate(ctx, core.Adjudication{Finding: drift, Fingerprint: fp, Outcome: core.OutcomeAcceptModel}))
	surv.Scopes["projects/p"] = labelledSurveyor(t, core.Labels{"estate": "ledger"}).Scopes["projects/p"]
	f.sync(t)

	if fs := listFindingsJSON(t, f, "--drift", "classification"); len(fs) != 1 || fs[0].Drift != "classification" {
		t.Errorf("--drift classification: %+v", fs)
	}
	if fs := listFindingsJSON(t, f, "--state", "reopened"); len(fs) != 1 || fs[0].State != "reopened" {
		t.Errorf("--state reopened: %+v", fs)
	}
	if fs := listFindingsJSON(t, f, "--state", "open"); len(fs) == 0 {
		t.Error("--state open must find open findings")
	} else {
		for _, fd := range fs {
			if fd.State != "open" {
				t.Errorf("state %s under --state open", fd.State)
			}
		}
	}
}

// cli spec "Filter by parcel, drift type, and state": --parcel excludes the
// other parcel's findings.
func TestFindingsFilterByParcel(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	if all := listFindingsJSON(t, f); len(all) != 4 {
		t.Fatalf("precondition: want 4 findings, got %d", len(all))
	}
	fs := listFindingsJSON(t, f, "--parcel", "vm")
	if len(fs) != 2 {
		t.Fatalf("want vm's two findings, got %d", len(fs))
	}
	for _, fd := range fs {
		if fd.Subject.Name != vmID {
			t.Errorf("finding on %s under --parcel vm", fd.Subject.Name)
		}
	}
}

// Handle and fingerprint input are case-insensitive (cli spec "Findings are
// named by a handle prefix", "Adjudicating with the abbreviated fingerprint").
func TestAdjudicateNormalizesCase(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := string(f.findingFor(t, id).Fingerprint)
	if err := f.run(t, "findings", "adjudicate", strings.ToUpper(id.Handle()[:8]), "accept-model",
		"--fingerprint", strings.ToUpper(fp[:8])); err != nil {
		t.Fatal(err)
	}
	ds := f.decisions(t)
	if d := ds[len(ds)-1]; d.Finding() != id || string(d.Fingerprint) != fp {
		t.Errorf("decision %+v must carry the finding and full fingerprint", d)
	}
}

// cli spec "Include resolved findings".
func TestFindingsListAll(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	seed(t)(f.svc.Adjudicate(context.Background(), core.Adjudication{
		Finding: id, Fingerprint: f.findingFor(t, id).Fingerprint, Outcome: core.OutcomeAcceptModel,
	}))
	fs := listFindingsJSON(t, f, "--all")
	if len(fs) != 2 {
		t.Fatalf("want both findings, got %d", len(fs))
	}
	for _, fd := range fs {
		if fd.Fact == "parcel-assigned" && (fd.State != "resolved" || fd.Decision == nil || fd.Decision.Outcome != "accept-model") {
			t.Errorf("want resolved with accept-model, got %+v", fd)
		}
	}
	if err := f.run(t, "findings", "list", "--all"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.out.String(), "resolved/accept-model") {
		t.Errorf("text must show the outcome:\n%s", f.out.String())
	}
}

// cli spec "Invalid filter value rejected".
func TestFindingsInvalidFilterRejected(t *testing.T) {
	f := oneParcel(t)
	err := f.run(t, "findings", "list", "--state", "closed")
	if err == nil || !strings.Contains(err.Error(), "open") || !strings.Contains(err.Error(), "resolved") {
		t.Errorf("want a message naming the accepted states, got %v", err)
	}
	err = f.run(t, "findings", "list", "--drift", "sideways")
	if err == nil || !strings.Contains(err.Error(), "classification") || !strings.Contains(err.Error(), "conformance") {
		t.Errorf("want a message naming the accepted drift types, got %v", err)
	}
}

// cli spec "Showing a conformance finding" (golden findings_show.golden).
func TestFindingsShowConformance(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	h := id.Handle()[:8]
	if err := f.run(t, "findings", "show", h); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "findings_show.golden", f.out.Bytes())

	fp := f.findingFor(t, id).Fingerprint
	if !strings.Contains(f.out.String(), string(fp)) {
		t.Error("show must print the full fingerprint")
	}
	if err := f.run(t, "findings", "show", h, "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var fd listedFinding
	if err := json.Unmarshal(f.out.Bytes(), &fd); err != nil {
		t.Fatal(err)
	}
	if fd.Handle != id.Handle() || fd.Fingerprint != string(fp) || len(fd.Evidence) == 0 {
		t.Errorf("unexpected finding: %+v", fd)
	}
	membership := false
	for _, e := range fd.Evidence {
		if e.Fact == "register/membership" && e.Subject.Name == vmID {
			membership = true
		}
	}
	if !membership {
		t.Errorf("want an evidence tuple for the parcel's membership, got %+v", fd.Evidence)
	}
}

// cli spec "Showing an adjudicated finding": a waiver seeded through core
// with a reason and an expiry.
func TestFindingsShowAdjudicated(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	expiry := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	d, err := f.svc.Adjudicate(context.Background(), core.Adjudication{
		Finding: id, Fingerprint: f.findingFor(t, id).Fingerprint,
		Outcome: core.OutcomeWaive, Reason: "legacy box", Expiry: expiry,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "findings", "show", id.Handle()[:8]); err != nil {
		t.Fatal(err)
	}
	out := f.out.String()
	for _, want := range []string{"state: resolved", "outcome: waive", "reason: legacy box",
		"expires: 2027-02-01T00:00:00Z", "decision: " + strconv.FormatInt(d.Seq, 10)} {
		if !strings.Contains(out, want) {
			t.Errorf("show must include %q:\n%s", want, out)
		}
	}
}

// adjudicateArgs builds `findings adjudicate` arguments using the finding's
// abbreviated handle and an 8-character fingerprint prefix.
func adjudicateArgs(id core.FindingID, fp core.Fingerprint, outcome string, extra ...string) []string {
	return append([]string{"findings", "adjudicate", id.Handle()[:8], outcome, "--fingerprint", string(fp)[:8]}, extra...)
}

// cli spec "Adjudicating with the abbreviated fingerprint".
func TestAdjudicateWithAbbreviatedFingerprint(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := len(f.decisions(t))
	if err := f.run(t, adjudicateArgs(id, fp, "accept-model")...); err != nil {
		t.Fatal(err)
	}
	ds := f.decisions(t)
	if len(ds) != before+1 {
		t.Fatalf("want one decision, got %d", len(ds)-before)
	}
	d := ds[len(ds)-1]
	if d.Kind != core.DecideAdjudicate || d.Finding() != id || d.Outcome != core.OutcomeAcceptModel || d.Fingerprint != fp {
		t.Errorf("decision %+v must carry the identity, outcome and the FULL fingerprint %s", d, fp)
	}
	if !strings.Contains(f.out.String(), "adjudicate "+id.Handle()[:8]+" accept-model") {
		t.Errorf("echo: %s", f.out.String())
	}
	for _, fd := range listFindingsJSON(t, f) {
		if fd.Handle == id.Handle() {
			t.Error("the adjudicated finding must no longer be listed")
		}
	}
}

// The full 64-character fingerprint is accepted too.
func TestAdjudicateWithFullFingerprint(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	if err := f.run(t, "findings", "adjudicate", id.Handle()[:4], "accept-model", "--fingerprint", string(fp)); err != nil {
		t.Fatal(err)
	}
}

// classificationDrift builds a parcel pinned to payments whose label says
// billing, and returns the fixture, the surveyor and the finding identity.
func classificationDrift(t *testing.T) (*fixture, *fake.Surveyor, core.FindingID) {
	t.Helper()
	surv := labelledSurveyor(t, core.Labels{"estate": "billing"})
	f := newFixture(t, surv)
	f.sync(t)
	ok := seed(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.DeclareEstate(ctx, "billing"))
	ok(f.svc.DeclareEstate(ctx, "ledger"))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))
	id := core.FindingID{
		Subject: core.ParcelSubject(mustID(t, vmID)),
		Fact:    core.RegisteredRef(core.FactMembership), Drift: core.DriftClassification,
	}
	f.findingFor(t, id) // present
	return f, surv, id
}

// cli spec "Stale fingerprint rejected from the command line": a second
// survey changes the evidence after the owner listed the finding.
func TestAdjudicateStaleFingerprintRejected(t *testing.T) {
	f, surv, id := classificationDrift(t)
	listed := f.findingFor(t, id).Fingerprint
	surv.Scopes["projects/p"] = labelledSurveyor(t, core.Labels{"estate": "ledger"}).Scopes["projects/p"]
	f.sync(t)
	if f.findingFor(t, id).Fingerprint == listed {
		t.Fatal("precondition: the evidence must have changed")
	}
	before := f.decisions(t)
	err := f.run(t, adjudicateArgs(id, listed, "accept-model")...)
	if !errors.Is(err, core.ErrStaleFingerprint) {
		t.Fatalf("want core's ErrStaleFingerprint, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Missing or short fingerprint rejected".
func TestAdjudicateMissingOrShortFingerprintRejected(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := f.decisions(t)
	if err := f.run(t, "findings", "adjudicate", id.Handle()[:8], "accept-model"); err == nil {
		t.Error("a missing --fingerprint must be rejected")
	}
	if err := f.run(t, "findings", "adjudicate", id.Handle()[:8], "accept-model", "--fingerprint", string(fp)[:7]); err == nil {
		t.Error("a 7-character fingerprint must be rejected")
	}
	f.logUnchanged(t, before)
}

// cli spec "Unknown outcome rejected".
func TestAdjudicateUnknownOutcomeRejected(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := f.decisions(t)
	err := f.run(t, adjudicateArgs(id, fp, "remediate")...)
	if err == nil {
		t.Fatal("want a rejection")
	}
	for _, o := range []string{"accept-reality", "accept-model", "waive"} {
		if !strings.Contains(err.Error(), o) {
			t.Errorf("message must name %s: %v", o, err)
		}
	}
	f.logUnchanged(t, before)
}

// cli spec "Accept-reality refused for conformance".
func TestAdjudicateAcceptRealityConformanceRefused(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := f.decisions(t)
	err := f.run(t, adjudicateArgs(id, fp, "accept-reality")...)
	if !errors.Is(err, core.ErrAcceptRealityConformance) || !strings.Contains(err.Error(), "waive") {
		t.Fatalf("want core's rejection mentioning waive, got %v", err)
	}
	f.logUnchanged(t, before)
	if st := f.findingFor(t, id).State; st != core.StateOpen {
		t.Errorf("state %s, want still open", st)
	}
}

// cli spec "Accept-reality on classification drift".
func TestAdjudicateAcceptRealityClassification(t *testing.T) {
	f, _, id := classificationDrift(t)
	fp := f.findingFor(t, id).Fingerprint
	before := len(f.decisions(t))
	if err := f.run(t, adjudicateArgs(id, fp, "accept-reality")...); err != nil {
		t.Fatal(err)
	}
	if got := len(f.decisions(t)) - before; got != 1 {
		t.Errorf("recorded %d decisions, want 1", got)
	}
	// The echo reports the classification core recorded, with the finding as
	// context (text form).
	wantLine := "decision " + strconv.Itoa(before+1) + " recorded: classify " + vmID +
		" membership=billing (accept-reality on " + id.Handle()[:8] + ")\n"
	if f.out.String() != wantLine {
		t.Errorf("text echo\n got %q\nwant %q", f.out.String(), wantLine)
	}
	// JSON form: the recorded decision plus the finding handle.
	f2, _, id2 := classificationDrift(t)
	fp2 := f2.findingFor(t, id2).Fingerprint
	if err := f2.run(t, append(adjudicateArgs(id2, fp2, "accept-reality"), "-o", "json")...); err != nil {
		t.Fatal(err)
	}
	var d struct {
		Kind    string `json:"kind"`
		Fact    string `json:"fact"`
		Value   string `json:"value"`
		Outcome string `json:"outcome"`
		Finding string `json:"finding"`
		Subject struct {
			Kind string `json:"kind"`
			Name string `json:"name"`
		} `json:"subject"`
	}
	if err := json.Unmarshal(f2.out.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Kind != "classify" || d.Fact != "membership" || d.Value != "billing" || d.Outcome != "accept-reality" ||
		d.Finding != id2.Handle() || d.Subject.Kind != "parcel" || d.Subject.Name != vmID {
		t.Errorf("unexpected JSON echo: %+v", d)
	}
	for _, p := range listParcelsJSON(t, f) {
		if p.Identity == vmID && p.Estate != "billing" {
			t.Errorf("vm in %s, want billing", p.Estate)
		}
	}
}

// cli spec "Waive with a date expiry": the expiry is the end of the named
// day, 00:00:00Z the next day (design D8).
func TestAdjudicateWaiveWithDateExpiry(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	if err := f.run(t, adjudicateArgs(id, fp, "waive", "--reason", "legacy", "--expires", "2027-01-31")...); err != nil {
		t.Fatal(err)
	}
	ds := f.decisions(t)
	d := ds[len(ds)-1]
	want := time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	if d.Outcome != core.OutcomeWaive || d.Reason != "legacy" || !d.Expiry.Equal(want) {
		t.Errorf("decision %+v, want waive/legacy/expiry %s", d, want)
	}
	if st := f.findingFor(t, id); st.State != core.StateResolved {
		t.Errorf("state %s, want resolved", st.State)
	}
}

// An RFC 3339 expiry is converted to UTC (cli spec "Waivers are recorded
// with a reason and an optional expiry").
func TestAdjudicateWaiveWithRFC3339Expiry(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	if err := f.run(t, adjudicateArgs(id, fp, "waive", "--reason", "x", "--expires", "2027-01-31T10:00:00+02:00")...); err != nil {
		t.Fatal(err)
	}
	ds := f.decisions(t)
	if want := time.Date(2027, 1, 31, 8, 0, 0, 0, time.UTC); !ds[len(ds)-1].Expiry.Equal(want) {
		t.Errorf("expiry %s, want %s", ds[len(ds)-1].Expiry, want)
	}
}

// cli spec "Waive without a reason rejected".
func TestAdjudicateWaiveWithoutReasonRejected(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := f.decisions(t)
	if err := f.run(t, adjudicateArgs(id, fp, "waive")...); !errors.Is(err, core.ErrWaiverWithoutReason) {
		t.Fatalf("want ErrWaiverWithoutReason, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Expiry on a non-waiver rejected".
func TestAdjudicateExpiryOnNonWaiverRejected(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := f.decisions(t)
	if err := f.run(t, adjudicateArgs(id, fp, "accept-model", "--expires", "2027-01-31")...); !errors.Is(err, core.ErrExpiryWithoutWaiver) {
		t.Fatalf("want ErrExpiryWithoutWaiver, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Malformed expiry rejected".
func TestAdjudicateMalformedExpiryRejected(t *testing.T) {
	f := oneParcel(t)
	id := ruleFinding(t, vmID, "parcel-assigned")
	fp := f.findingFor(t, id).Fingerprint
	before := f.decisions(t)
	err := f.run(t, adjudicateArgs(id, fp, "waive", "--reason", "x", "--expires", "next tuesday")...)
	if err == nil || !strings.Contains(err.Error(), "RFC 3339") || !strings.Contains(err.Error(), "YYYY-MM-DD") {
		t.Fatalf("want a message naming both forms, got %v", err)
	}
	f.logUnchanged(t, before)
}
