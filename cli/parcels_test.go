package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/rfbigelow/cadastre/cli"
	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

func TestParcelsListText(t *testing.T) {
	f := newFixture(t, estateSurveyor(t))
	if err := f.run(t, "sync"); err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "parcels", "list"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "parcels_list.golden", f.out.Bytes())
}

func TestParcelsListJSONRoundTrip(t *testing.T) {
	f := newFixture(t, estateSurveyor(t))
	if err := f.run(t, "sync"); err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "parcels", "list", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var parcels []struct {
		Identity  string            `json:"identity"`
		Name      string            `json:"name"`
		AssetType string            `json:"assetType"`
		Location  string            `json:"location"`
		Estate    string            `json:"estate"`
		Title     string            `json:"title"`
		Labels    map[string]string `json:"labels"`
	}
	if err := json.Unmarshal(f.out.Bytes(), &parcels); err != nil {
		t.Fatalf("output is not well-formed JSON: %v\n%s", err, f.out.String())
	}
	if len(parcels) != 1 {
		t.Fatalf("got %d parcels", len(parcels))
	}
	p := parcels[0]
	if p.Identity != "//compute.googleapis.com/projects/p/instances/vm" ||
		p.Name != "vm" || p.AssetType != "compute.googleapis.com/Instance" ||
		p.Location != "us-central1" || p.Estate != "commons" || p.Title != "orphan" ||
		p.Labels["env"] != "prod" {
		t.Errorf("JSON fields do not round-trip the text result: %+v", p)
	}
}

// The JSON listing carries the effective environment (parcels spec "Listing
// carries effective environment"); unset is the empty string, never omitted.
func TestParcelsListJSONCarriesEnvironment(t *testing.T) {
	f := newFixture(t, estateSurveyor(t))
	if err := f.run(t, "sync"); err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "parcels", "list", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var parcels []map[string]any
	if err := json.Unmarshal(f.out.Bytes(), &parcels); err != nil {
		t.Fatal(err)
	}
	env, ok := parcels[0]["environment"]
	if !ok || env != "" {
		t.Errorf("environment field = %v (present %v); want present and unset", env, ok)
	}
}

// parcels spec "Listing after a survey" (cli spec): the ENVIRONMENT column
// shows "-" when unset. Golden file parcels_list.golden.
func TestParcelsListEnvironmentUnsetIsDash(t *testing.T) {
	f := newFixture(t, estateSurveyor(t))
	f.sync(t)
	if err := f.run(t, "parcels", "list"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.out.String(), "ENVIRONMENT") || !strings.Contains(f.out.String(), "-  ") {
		t.Errorf("unset environment must render as '-':\n%s", f.out.String())
	}
}

type listedParcel struct {
	Identity    string `json:"identity"`
	Estate      string `json:"estate"`
	Environment string `json:"environment"`
	Title       string `json:"title"`
}

func listParcelsJSON(t *testing.T, f *fixture, extra ...string) []listedParcel {
	t.Helper()
	if err := f.run(t, append([]string{"parcels", "list", "-o", "json"}, extra...)...); err != nil {
		t.Fatal(err)
	}
	var ps []listedParcel
	if err := json.Unmarshal(f.out.Bytes(), &ps); err != nil {
		t.Fatalf("not well-formed JSON: %v\n%s", err, f.out.String())
	}
	return ps
}

// cli spec "Listing reflects classification": state seeded through core.
func TestParcelsListReflectsClassification(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	ok := seed(t)
	f.sync(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.SetEnvironment(ctx, core.EstateSubject("payments"), "prod"))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))

	for _, p := range listParcelsJSON(t, f) {
		switch p.Identity {
		case vmID:
			if p.Estate != "payments" || p.Environment != "prod" {
				t.Errorf("vm: %+v, want payments/prod", p)
			}
		default:
			if p.Estate != "commons" || p.Environment != "" {
				t.Errorf("%s: %+v, want commons and unset environment", p.Identity, p)
			}
		}
	}
	if err := f.run(t, "parcels", "list"); err != nil {
		t.Fatal(err)
	}
	out := f.out.String()
	if !regexp.MustCompile(`payments\s+prod\s`).MatchString(out) || !regexp.MustCompile(`commons\s+-\s`).MatchString(out) {
		t.Errorf("text listing must show payments/prod and commons/-:\n%s", out)
	}
}

// cli spec "Listing the commons".
func TestParcelsListCommons(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	ok := seed(t)
	f.sync(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))
	ps := listParcelsJSON(t, f, "--estate", "commons")
	if len(ps) != 1 || ps[0].Identity != dbID {
		t.Errorf("want only db in the commons, got %+v", ps)
	}
	ps = listParcelsJSON(t, f, "--estate", "payments")
	if len(ps) != 1 || ps[0].Identity != vmID {
		t.Errorf("want only vm in payments, got %+v", ps)
	}
}

// cli spec "Filtering by an undeclared estate is rejected".
func TestParcelsListUndeclaredEstateRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	err := f.run(t, "parcels", "list", "--estate", "nope")
	if !errors.Is(err, core.ErrEstateUndeclared) {
		t.Fatalf("want ErrEstateUndeclared, got %v", err)
	}
}

// cli spec "Echo after assignment" (golden parcels_assign.golden), and
// "Command output as JSON".
func TestParcelsAssignEcho(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	ok := seed(t)
	f.sync(t)
	ok(f.svc.DeclareEstate(context.Background(), "payments"))
	if err := f.run(t, "parcels", "assign", "vm", "payments"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "parcels_assign.golden", f.out.Bytes())
	for _, want := range []string{"decision 2", vmID, "membership=payments"} {
		if !strings.Contains(f.out.String(), want) {
			t.Errorf("echo must name %q:\n%s", want, f.out.String())
		}
	}

	if err := f.run(t, "parcels", "assign", "vm", "commons", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var d struct {
		Seq       int64  `json:"seq"`
		DecidedAt string `json:"decidedAt"`
		Kind      string `json:"kind"`
		Subject   struct {
			Kind string `json:"kind"`
			Name string `json:"name"`
		} `json:"subject"`
		Fact  string `json:"fact"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(f.out.Bytes(), &d); err != nil {
		t.Fatalf("not well-formed JSON: %v\n%s", err, f.out.String())
	}
	if d.Seq != 3 || d.Kind != "classify" || d.Subject.Kind != "parcel" || d.Subject.Name != vmID ||
		d.Fact != "membership" || d.Value != "commons" || d.DecidedAt != "2026-08-01T12:00:00Z" {
		t.Errorf("unexpected decision JSON: %+v", d)
	}
}

// cli spec "Assigning back to the commons".
func TestParcelsAssignBackToCommons(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	ok := seed(t)
	f.sync(t)
	ok(f.svc.DeclareEstate(context.Background(), "payments"))
	if err := f.run(t, "parcels", "assign", "vm", "payments"); err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "parcels", "assign", "vm", "commons"); err != nil {
		t.Fatal(err)
	}
	for _, p := range listParcelsJSON(t, f) {
		if p.Estate != "commons" {
			t.Errorf("%s in %s, want commons", p.Identity, p.Estate)
		}
	}
	v, err := f.svc.Estate(context.Background(), "payments")
	if err != nil || len(v.Status.Members) != 0 {
		t.Errorf("payments must have no members: %v %v", v.Status.Members, err)
	}
}

// cli spec "Assignment to an undeclared estate rejected from the command
// line".
func TestParcelsAssignUndeclaredEstateRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	before := f.decisions(t)
	err := f.run(t, "parcels", "assign", "vm", "nope")
	if !errors.Is(err, core.ErrEstateUndeclared) {
		t.Fatalf("want core's ErrEstateUndeclared, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Unknown parcel leaves no trace".
func TestParcelsAssignUnknownParcelLeavesNoTrace(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	ok := seed(t)
	f.sync(t)
	ok(f.svc.DeclareEstate(context.Background(), "payments"))
	before := f.decisions(t)
	err := f.run(t, "parcels", "assign", "nonexistent", "payments")
	if !errors.Is(err, cli.ErrNoMatch) {
		t.Fatalf("want ErrNoMatch, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Assignment clears the assignment finding", asserted through core.
func TestParcelsAssignClearsAssignmentFinding(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	ok := seed(t)
	f.sync(t)
	ok(f.svc.DeclareEstate(context.Background(), "payments"))
	if err := f.run(t, "parcels", "assign", "vm", "payments"); err != nil {
		t.Fatal(err)
	}
	have := map[core.FindingID]bool{}
	for _, fd := range f.openFindings(t) {
		have[fd.ID] = true
	}
	if have[ruleFinding(t, vmID, "parcel-assigned")] {
		t.Error("vm's parcel-assigned finding must be gone")
	}
	if !have[ruleFinding(t, vmID, "environment-set")] {
		t.Error("vm's environment-set finding must remain")
	}
}

// cli spec "Setting a parcel's title and environment".
func TestParcelsSetTitleAndEnvironment(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	if err := f.run(t, "parcels", "set-title", "vm", "deliberately-mine"); err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "parcels", "set-environment", "vm", "experiment"); err != nil {
		t.Fatal(err)
	}
	for _, p := range listParcelsJSON(t, f) {
		if p.Identity == vmID && (p.Title != "deliberately-mine" || p.Environment != "experiment") {
			t.Errorf("vm: %+v, want deliberately-mine/experiment", p)
		}
	}
}

// cli spec "Rejected commands exit non-zero and record nothing": an invalid
// title is rejected with core's message.
func TestParcelsSetTitleInvalidRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	before := f.decisions(t)
	err := f.run(t, "parcels", "set-title", "vm", "mine-ish")
	if !errors.Is(err, core.ErrInvalidTitle) {
		t.Fatalf("want core's ErrInvalidTitle, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Listing by asset type and location".
func TestParcelsListByAssetTypeAndLocation(t *testing.T) {
	f := newFixture(t, &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{
		bulkResource(t, routeA, routeType, "global"),
		bulkResource(t, routeB, routeType, "us-central1"),
		bulkResource(t, subnetID, "compute.googleapis.com/Subnetwork", "global"),
	}}}})
	f.sync(t)
	ps := listParcelsJSON(t, f, "--asset-type", routeType, "--location", "global")
	if len(ps) != 1 || ps[0].Identity != routeA {
		t.Errorf("want only the global route, got %+v", ps)
	}
}

// listBoth syncs the resources and returns the text listing's lines after
// the header, and the JSON listing.
func listBoth(t *testing.T, rs ...fake.Resource) ([]string, []map[string]any) {
	t.Helper()
	f := newFixture(t, &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: rs}}})
	f.sync(t)
	if err := f.run(t, "parcels", "list"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(f.out.String(), "\n"), "\n")
	if err := f.run(t, "parcels", "list", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var ps []map[string]any
	if err := json.Unmarshal(f.out.Bytes(), &ps); err != nil {
		t.Fatalf("not well-formed JSON: %v\n%s", err, f.out.String())
	}
	return lines[1:], ps
}

// cli spec "Listing display names".
func TestParcelsListDisplayNames(t *testing.T) {
	const datasetID = "//aiplatform.googleapis.com/projects/p/datasets/1234567890"
	named := fakeResource(t, datasetID, "1234567890")
	named.DisplayName = "Training images"
	lines, ps := listBoth(t, named, fakeResource(t, vmID, "vm"))

	// Identity order: the dataset sorts first.
	if len(lines) != 2 || !regexp.MustCompile(`^1234567890\s+Training images\s`).MatchString(lines[0]) ||
		!regexp.MustCompile(`^vm\s+-\s`).MatchString(lines[1]) {
		t.Errorf("text listing:\n%s", strings.Join(lines, "\n"))
	}
	if ps[0]["name"] != "1234567890" || ps[0]["displayName"] != "Training images" {
		t.Errorf("JSON of the named parcel: %v", ps[0])
	}
	if v, ok := ps[1]["displayName"]; ok {
		t.Errorf("displayName must be omitted when not observed, got %v", v)
	}
}

// cli spec "Listing key types".
func TestParcelsListKeyTypes(t *testing.T) {
	const keyAsset = "iam.googleapis.com/ServiceAccountKey"
	key := func(name string, kt core.KeyType) fake.Resource {
		r := fakeResource(t, "//iam.googleapis.com/projects/p/serviceAccounts/sa/keys/"+name, name)
		r.AssetType, r.KeyType = keyAsset, kt
		return r
	}
	lines, ps := listBoth(t, key("k1", "system-managed"), key("k2", "user-managed"))
	for i, kt := range []string{"system-managed", "user-managed"} {
		if !strings.Contains(lines[i], keyAsset+" ("+kt+")") {
			t.Errorf("text row must show %s:\n%s", kt, lines[i])
		}
		if ps[i]["assetType"] != keyAsset || ps[i]["keyType"] != kt {
			t.Errorf("JSON: %v, want plain asset type and key type %s", ps[i], kt)
		}
	}
}

// cli spec "Control characters cannot break the text listing".
func TestParcelsListControlCharacters(t *testing.T) {
	const raw = "a\tb\nc\x1b[31md"
	r := fakeResource(t, vmID, "vm")
	r.DisplayName = raw
	lines, ps := listBoth(t, r)
	if len(lines) != 1 || !strings.Contains(lines[0], "a b c [31md") || !strings.Contains(lines[0], vmID) {
		t.Errorf("want one row with spaces for control characters, got %q", lines)
	}
	if ps[0]["displayName"] != raw {
		t.Errorf("JSON displayName = %q, want the observed value", ps[0]["displayName"])
	}
}
