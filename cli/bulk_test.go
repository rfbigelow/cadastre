package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

const (
	routeA    = "//compute.googleapis.com/projects/p/global/routes/a"
	routeB    = "//compute.googleapis.com/projects/p/global/routes/b"
	routeC    = "//compute.googleapis.com/projects/p/global/routes/c"
	subnetID  = "//compute.googleapis.com/projects/p/regions/us-central1/subnetworks/net"
	routeType = "compute.googleapis.com/Route"
)

func bulkResource(t *testing.T, identity, assetType, location string) fake.Resource {
	t.Helper()
	r := fakeResource(t, identity, "n")
	r.AssetType = core.AssetType(assetType)
	r.Location = core.NewLocation(location)
	return r
}

// bulkSurveyor seeds three routes (global), a subnetwork, and the colliding
// /instances/vm and /disks/vm beside /instances/db.
func bulkSurveyor(t *testing.T) *fake.Surveyor {
	t.Helper()
	return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{
		bulkResource(t, routeA, routeType, "global"),
		bulkResource(t, routeB, routeType, "global"),
		bulkResource(t, routeC, routeType, "global"),
		bulkResource(t, subnetID, "compute.googleapis.com/Subnetwork", "us-central1"),
		fakeResource(t, vmID, "vm"),
		fakeResource(t, diskID, "vm"),
		fakeResource(t, dbID, "db"),
	}}}}
}

func bulkFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, bulkSurveyor(t))
	f.sync(t)
	return f
}

func (f *fixture) declare(t *testing.T, name string) {
	t.Helper()
	if _, err := f.svc.DeclareEstate(context.Background(), core.EstateName(name)); err != nil {
		t.Fatal(err)
	}
}

// rejected asserts the command failed and left the log identical.
func (f *fixture) rejected(t *testing.T, want error, wantMsg string, args ...string) {
	t.Helper()
	before := f.decisions(t)
	err := f.run(t, args...)
	if err == nil {
		t.Fatalf("%v: want an error", args)
	}
	if want != nil && !errors.Is(err, want) {
		t.Errorf("%v: want %v, got %v", args, want, err)
	}
	if !strings.Contains(err.Error(), wantMsg) {
		t.Errorf("%v: message %q must contain %q", args, err, wantMsg)
	}
	f.logUnchanged(t, before)
}

func (f *fixture) listedIdentities(t *testing.T, extra ...string) []string {
	t.Helper()
	var out []string
	for _, p := range listParcelsJSON(t, f, extra...) {
		out = append(out, p.Identity)
	}
	return out
}

type batchJSON struct {
	DryRun    *bool             `json:"dryRun"`
	Fact      string            `json:"fact"`
	Value     string            `json:"value"`
	Matched   []string          `json:"matched"`
	Skipped   []string          `json:"skipped"`
	Decisions []json.RawMessage `json:"decisions"`
}

func (f *fixture) batchJSON(t *testing.T) (batchJSON, map[string]any) {
	t.Helper()
	var b batchJSON
	if err := json.Unmarshal(f.out.Bytes(), &b); err != nil {
		t.Fatalf("not well-formed JSON: %v\n%s", err, f.out.String())
	}
	var raw map[string]any
	if err := json.Unmarshal(f.out.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	return b, raw
}

// Scenario (cli): Assigning every route in the commons.
func TestBulkAssignEveryRouteInCommons(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	before := len(f.decisions(t))
	if err := f.run(t, "parcels", "bulk", "assign", "payments", "--asset-type", routeType, "--estate", "commons"); err != nil {
		t.Fatal(err)
	}
	if n := len(f.decisions(t)) - before; n != 3 {
		t.Errorf("log grew by %d; want 3", n)
	}
	got := f.listedIdentities(t, "--estate", "payments")
	if want := []string{routeA, routeB, routeC}; !reflect.DeepEqual(got, want) {
		t.Errorf("payments holds %v; want %v", got, want)
	}
}

// Scenario (cli): Naming several parcels.
func TestBulkNamingSeveralParcels(t *testing.T) {
	f := bulkFixture(t)
	before := len(f.decisions(t))
	if err := f.run(t, "parcels", "bulk", "set-title", "db", "routes/a", "deliberately-mine"); err != nil {
		t.Fatal(err)
	}
	if n := len(f.decisions(t)) - before; n != 2 {
		t.Errorf("log grew by %d; want 2", n)
	}
	for _, p := range listParcelsJSON(t, f) {
		want := "orphan"
		if p.Identity == dbID || p.Identity == routeA {
			want = "deliberately-mine"
		}
		if p.Title != want {
			t.Errorf("%s title = %q; want %q", p.Identity, p.Title, want)
		}
	}
}

// Scenario (cli): Named parcels and flags are combined.
func TestBulkNamedAndFlagsCombined(t *testing.T) {
	f := bulkFixture(t)
	before := len(f.decisions(t))
	if err := f.run(t, "parcels", "bulk", "set-environment", "db", "experiment", "--asset-type", routeType); err != nil {
		t.Fatal(err)
	}
	if n := len(f.decisions(t)) - before; n != 4 {
		t.Errorf("log grew by %d; want 4 (db and three routes)", n)
	}
	// The location flag narrows the filter, never the named parcels: db is
	// in us-central1, outside the global filter, yet still selected.
	before = len(f.decisions(t))
	if err := f.run(t, "parcels", "bulk", "set-environment", "db", "dev", "--location", "global"); err != nil {
		t.Fatal(err)
	}
	if n := len(f.decisions(t)) - before; n != 4 {
		t.Errorf("log grew by %d; want 4 (db and three global routes)", n)
	}
	for _, p := range listParcelsJSON(t, f) {
		switch p.Identity {
		case dbID, routeA, routeB, routeC:
			if p.Environment != "dev" {
				t.Errorf("%s environment = %q; want dev", p.Identity, p.Environment)
			}
		case subnetID, vmID, diskID:
			if p.Environment == "dev" {
				t.Errorf("%s outside the selection was set to dev", p.Identity)
			}
		}
	}
}

// Scenario (cli): One ambiguous reference rejects the command.
func TestBulkAmbiguousReferenceRejected(t *testing.T) {
	f := bulkFixture(t)
	before := f.decisions(t)
	err := f.run(t, "parcels", "bulk", "set-title", "db", "vm", "deliberately-mine")
	if err == nil {
		t.Fatal("want an error")
	}
	for _, id := range []string{vmID, diskID} {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("message must list %s: %v", id, err)
		}
	}
	f.logUnchanged(t, before)
}

// Scenario (cli): One unknown reference rejects the command.
func TestBulkUnknownReferenceRejected(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	f.rejected(t, nil, `no parcel matches "nosuch"`, "parcels", "bulk", "assign", "db", "nosuch", "payments")
}

// Scenario (cli): Empty selection rejected from the command line.
func TestBulkEmptySelectionRejected(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	f.rejected(t, core.ErrEmptySelection, "selection matches no parcel",
		"parcels", "bulk", "assign", "payments", "--asset-type", "sqladmin.googleapis.com/Instance")
}

// Scenario (cli): No selection at all is rejected.
func TestBulkNoSelectionRejected(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	f.rejected(t, core.ErrEmptySelection, "selection matches no parcel", "parcels", "bulk", "assign", "payments")
}

// Scenario (cli): Bulk assignment to an undeclared estate rejected.
func TestBulkUndeclaredTargetRejected(t *testing.T) {
	f := bulkFixture(t)
	f.rejected(t, core.ErrEstateUndeclared, "estate is not declared",
		"parcels", "bulk", "assign", "nosuch", "--estate", "commons")
}

// Scenario (cli): Undeclared filter estate rejected.
func TestBulkUndeclaredFilterEstateRejected(t *testing.T) {
	f := bulkFixture(t)
	f.rejected(t, core.ErrEstateUndeclared, "estate is not declared",
		"parcels", "bulk", "set-title", "deliberately-mine", "--estate", "nosuch")
}

// Invalid values are rejected like the single commands reject them (cli spec
// "Bulk rejections exit non-zero and record nothing", invalid value).
func TestBulkInvalidValuesRejected(t *testing.T) {
	f := bulkFixture(t)
	f.rejected(t, core.ErrInvalidTitle, "title must be", "parcels", "bulk", "set-title", "db", "mine")
	f.rejected(t, core.ErrInvalidEnvironment, "environment must not be empty",
		"parcels", "bulk", "set-environment", "db", " ")
}

// Scenario (cli): Dry run records nothing.
func TestBulkDryRunRecordsNothing(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	before := f.decisions(t)
	if err := f.run(t, "parcels", "bulk", "assign", "payments", "--asset-type", routeType, "--dry-run"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{routeA, routeB, routeC} {
		if !strings.Contains(f.out.String(), "would record: parcel:"+id) {
			t.Errorf("dry run must name %s:\n%s", id, f.out.String())
		}
	}
	f.logUnchanged(t, before)
}

// Scenario (cli): Dry run reports rejections.
func TestBulkDryRunReportsRejections(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	f.rejected(t, core.ErrEmptySelection, "selection matches no parcel",
		"parcels", "bulk", "assign", "payments", "--asset-type", "sqladmin.googleapis.com/Instance", "--dry-run")
}

// seedPartial declares payments, assigns routes/b singly, and returns after
// which a bulk assignment of the routes records two and skips one.
func seedPartial(t *testing.T, f *fixture) {
	t.Helper()
	f.declare(t, "payments")
	if err := f.run(t, "parcels", "assign", "routes/b", "payments"); err != nil {
		t.Fatal(err)
	}
}

// Scenario (cli): Text echo of a batch (golden parcels_bulk_assign.golden).
func TestBulkTextEcho(t *testing.T) {
	f := bulkFixture(t)
	seedPartial(t, f)
	if err := f.run(t, "parcels", "bulk", "assign", "payments", "--asset-type", routeType); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "parcels_bulk_assign.golden", f.out.Bytes())
}

// Dry-run text layout (golden parcels_bulk_dry_run.golden).
func TestBulkDryRunTextEcho(t *testing.T) {
	f := bulkFixture(t)
	seedPartial(t, f)
	if err := f.run(t, "parcels", "bulk", "assign", "payments", "--asset-type", routeType, "--dry-run"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "parcels_bulk_dry_run.golden", f.out.Bytes())
}

// Scenario (cli): Re-run reports everything skipped (golden
// parcels_bulk_skipped.golden).
func TestBulkRerunReportsAllSkipped(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	args := []string{"parcels", "bulk", "assign", "payments", "--asset-type", routeType}
	if err := f.run(t, args...); err != nil {
		t.Fatal(err)
	}
	before := f.decisions(t)
	if err := f.run(t, args...); err != nil {
		t.Fatal(err)
	}
	f.logUnchanged(t, before)
	if !strings.HasSuffix(f.out.String(), "0 recorded, 3 skipped\n") {
		t.Errorf("want 0 recorded, 3 skipped:\n%s", f.out.String())
	}
	checkGolden(t, "parcels_bulk_skipped.golden", f.out.Bytes())
}

// Scenario (cli): JSON echo of a batch; and "Bulk command output as JSON".
func TestBulkJSONEcho(t *testing.T) {
	f := bulkFixture(t)
	seedPartial(t, f)
	if err := f.run(t, "parcels", "bulk", "assign", "payments", "--asset-type", routeType, "-o", "json"); err != nil {
		t.Fatal(err)
	}
	b, _ := f.batchJSON(t)
	if b.DryRun == nil || *b.DryRun || b.Fact != "membership" || b.Value != "payments" {
		t.Errorf("header = %+v", b)
	}
	if want := []string{routeA, routeB, routeC}; !reflect.DeepEqual(b.Matched, want) {
		t.Errorf("matched = %v; want %v", b.Matched, want)
	}
	if want := []string{routeB}; !reflect.DeepEqual(b.Skipped, want) {
		t.Errorf("skipped = %v; want %v", b.Skipped, want)
	}
	if len(b.Decisions) != 2 {
		t.Fatalf("got %d decisions; want 2", len(b.Decisions))
	}
	var d struct {
		Seq     int64  `json:"seq"`
		Kind    string `json:"kind"`
		Subject struct{ Kind, Name string }
		Fact    string `json:"fact"`
		Value   string `json:"value"`
	}
	if err := json.Unmarshal(b.Decisions[0], &d); err != nil {
		t.Fatal(err)
	}
	if d.Kind != "classify" || d.Subject.Name != routeA || d.Fact != "membership" || d.Value != "payments" || d.Seq == 0 {
		t.Errorf("decision = %+v", d)
	}
}

// Scenario (cli): JSON echo of a dry run; arrays are [] never null.
func TestBulkJSONDryRun(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	if err := f.run(t, "parcels", "bulk", "assign", "payments", "--asset-type", routeType, "--dry-run", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	b, raw := f.batchJSON(t)
	if b.DryRun == nil || !*b.DryRun || len(b.Matched) != 3 || len(b.Decisions) != 0 {
		t.Errorf("dry run = %+v", b)
	}
	for _, k := range []string{"matched", "skipped", "decisions"} {
		if arr, ok := raw[k].([]any); !ok || (k != "matched" && len(arr) != 0) {
			t.Errorf("%s = %#v; want an array (empty unless matched)", k, raw[k])
		}
	}
}

// Scenario (cli): Re-running a commons-filtered assignment matches nothing.
func TestBulkRerunCommonsFilteredRejected(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	args := []string{"parcels", "bulk", "assign", "payments", "--asset-type", routeType, "--estate", "commons"}
	if err := f.run(t, args...); err != nil {
		t.Fatal(err)
	}
	f.rejected(t, core.ErrEmptySelection, "selection matches no parcel", args...)
}

// Scenario (cli): Single-parcel command output is unchanged, checked beside
// the bulk commands: the single echo is still one decision object.
func TestSingleCommandStillEchoesOneDecision(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	if err := f.run(t, "parcels", "assign", "db", "payments", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(f.out.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["seq"]; !ok {
		t.Errorf("single echo must stay a decision object: %v", raw)
	}
	if _, ok := raw["matched"]; ok {
		t.Errorf("single echo must not become a batch: %v", raw)
	}
}

// Scenario (cli, "Commands never survey"): bulk commands, real and dry run,
// never build surveyors.
func TestBulkCommandsNeverSurvey(t *testing.T) {
	f := bulkFixture(t)
	f.declare(t, "payments")
	f.surveyorsBuilt = false
	for _, args := range [][]string{
		{"assign", "payments", "--asset-type", routeType, "--dry-run"},
		{"assign", "payments", "--asset-type", routeType},
		{"set-environment", "db", "prod", "--dry-run"},
		{"set-environment", "db", "prod"},
		{"set-title", "db", "deliberately-mine", "--dry-run"},
		{"set-title", "db", "deliberately-mine"},
	} {
		if err := f.run(t, append([]string{"parcels", "bulk"}, args...)...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if f.surveyorsBuilt {
			t.Fatalf("%v built surveyors", args)
		}
	}
}
