package cli_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/rfbigelow/cadastre/cli"
	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

// parcelRefFixture syncs the given seed into a fresh fixture.
func parcelRefFixture(t *testing.T, s *fake.Surveyor) *fixture {
	t.Helper()
	f := newFixture(t, s)
	f.sync(t)
	return f
}

// cli spec "Full identity resolves" and "Segment suffix resolves": the
// resolved parcel is the one the command acts on.
func TestParcelReferenceResolves(t *testing.T) {
	for name, ref := range map[string]string{
		"full identity":  vmID,
		"last segment":   "vm",
		"two segments":   "instances/vm",
		"deeper segment": "p/instances/vm",
	} {
		t.Run(name, func(t *testing.T) {
			f := parcelRefFixture(t, twoParcelSurveyor(t))
			if err := f.run(t, "parcels", "assign", ref, "commons"); err != nil {
				t.Fatalf("%q should resolve: %v", ref, err)
			}
			ds := f.decisions(t)
			if len(ds) != 1 || ds[0].Subject != core.ParcelSubject(mustID(t, vmID)) {
				t.Errorf("acted on the wrong parcel: %+v", ds)
			}
		})
	}
}

// cli spec "Partial segment does not match".
func TestParcelPartialSegmentDoesNotMatch(t *testing.T) {
	f := parcelRefFixture(t, estateSurveyor(t))
	before := f.decisions(t)
	err := f.run(t, "parcels", "assign", "m", "commons")
	if !errors.Is(err, cli.ErrNoMatch) {
		t.Fatalf("want ErrNoMatch, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Ambiguous suffix rejected".
func TestParcelAmbiguousSuffixRejected(t *testing.T) {
	f := parcelRefFixture(t, collisionSurveyor(t))
	before := f.decisions(t)
	err := f.run(t, "parcels", "assign", "vm", "commons")
	var amb *cli.AmbiguousError
	if !errors.Is(err, cli.ErrAmbiguous) || !errors.As(err, &amb) {
		t.Fatalf("want ErrAmbiguous, got %v", err)
	}
	for _, id := range []string{vmID, diskID} {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("message must list %s: %v", id, err)
		}
	}
	f.logUnchanged(t, before)
	// A longer reference disambiguates.
	if err := f.run(t, "parcels", "assign", "disks/vm", "commons"); err != nil {
		t.Errorf("disks/vm must resolve: %v", err)
	}
}

// findingsFixture syncs a parcel with no register entries, so it has two open
// findings, and returns the findings.
func findingsFixture(t *testing.T) (*fixture, []core.Finding) {
	t.Helper()
	f := parcelRefFixture(t, twoParcelSurveyor(t))
	fs, err := f.svc.Findings(context.Background(), core.FindingFilter{})
	if err != nil {
		t.Fatal(err)
	}
	return f, fs
}

// cli spec "Unique prefix resolves": the abbreviated handle shown in
// `findings list` names exactly one finding.
func TestFindingUniquePrefixResolves(t *testing.T) {
	f, fs := findingsFixture(t)
	target := fs[0]
	before := f.decisions(t)
	if err := f.run(t, "findings", "show", target.ID.Handle()[:8]); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.out.String(), target.ID.Handle()) {
		t.Errorf("show must act on %s:\n%s", target.ID.Handle(), f.out.String())
	}
	f.logUnchanged(t, before)
}

// cli spec "Ambiguous prefix rejected": fixture parcels are generated until
// two finding handles share four characters (design D12).
func TestFindingAmbiguousPrefixRejected(t *testing.T) {
	var resources []fake.Resource
	for i := 0; i < 400; i++ {
		resources = append(resources, fakeResource(t,
			fmt.Sprintf("//compute.googleapis.com/projects/p/instances/vm%d", i), fmt.Sprintf("vm%d", i)))
	}
	f := parcelRefFixture(t, &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: resources}}})
	fs, err := f.svc.Findings(context.Background(), core.FindingFilter{})
	if err != nil {
		t.Fatal(err)
	}
	byPrefix := map[string][]core.Finding{}
	var prefix string
	for _, fd := range fs {
		p := fd.ID.Handle()[:4]
		byPrefix[p] = append(byPrefix[p], fd)
		if len(byPrefix[p]) == 2 {
			prefix = p
			break
		}
	}
	if prefix == "" {
		t.Fatal("no two handles share four characters; raise the parcel count")
	}
	before := f.decisions(t)
	err = f.run(t, "findings", "adjudicate", prefix, "accept-model", "--fingerprint", strings.Repeat("0", 8))
	if !errors.Is(err, cli.ErrAmbiguous) {
		t.Fatalf("want ErrAmbiguous, got %v", err)
	}
	for _, fd := range byPrefix[prefix] {
		if !strings.Contains(err.Error(), fd.ID.Handle()[:8]) ||
			!strings.Contains(err.Error(), fd.ID.Subject.String()) ||
			!strings.Contains(err.Error(), fd.ID.Fact.String()) {
			t.Errorf("message must list handle, subject and fact of %s: %v", fd.ID, err)
		}
	}
	f.logUnchanged(t, before)
}

// cli spec "Unknown prefix rejected".
func TestFindingUnknownPrefixRejected(t *testing.T) {
	f, fs := findingsFixture(t)
	taken := map[string]bool{}
	for _, fd := range fs {
		taken[fd.ID.Handle()[:4]] = true
	}
	unknown := ""
	for i := 0; i < 65536 && unknown == ""; i++ {
		if p := fmt.Sprintf("%04x", i); !taken[p] {
			unknown = p
		}
	}
	before := f.decisions(t)
	err := f.run(t, "findings", "adjudicate", unknown, "accept-model", "--fingerprint", strings.Repeat("0", 8))
	if !errors.Is(err, cli.ErrNoMatch) || !strings.Contains(err.Error(), "no current finding matches") {
		t.Fatalf("want ErrNoMatch naming no current finding, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Prefix too short rejected".
func TestFindingPrefixTooShortRejected(t *testing.T) {
	f, fs := findingsFixture(t)
	before := f.decisions(t)
	err := f.run(t, "findings", "adjudicate", fs[0].ID.Handle()[:3], "accept-model", "--fingerprint", string(fs[0].Fingerprint)[:8])
	if !errors.Is(err, cli.ErrRefTooShort) {
		t.Fatalf("want ErrRefTooShort, got %v", err)
	}
	if !strings.Contains(err.Error(), "at least 4 characters") {
		t.Errorf("message must state the minimum length: %v", err)
	}
	f.logUnchanged(t, before)
}

// resolveParcels, exercised through `parcels bulk` (cli spec "Every bulk
// reference must resolve before anything is recorded"): references resolve
// together, a duplicate counts once, and the first bad one is reported.
func TestBulkReferencesResolveTogether(t *testing.T) {
	f := parcelRefFixture(t, collisionSurveyor(t))
	if err := f.run(t, "parcels", "bulk", "set-title", "instances/vm", vmID, "vm/", "disks/vm", "orphan"); err == nil {
		// "vm/" matches nothing, so nothing was recorded.
		t.Fatal("a bad reference must reject the command")
	}
	if n := len(f.decisions(t)); n != 0 {
		t.Fatalf("log has %d decisions after a rejected command", n)
	}
	if err := f.run(t, "parcels", "bulk", "set-title", "instances/vm", vmID, "disks/vm", "orphan"); err != nil {
		t.Fatal(err)
	}
	ds := f.decisions(t)
	if len(ds) != 2 {
		t.Fatalf("got %d decisions; want 2 (vm named twice counts once)", len(ds))
	}
}

func TestBulkAmbiguousReferenceReportsCandidates(t *testing.T) {
	f := parcelRefFixture(t, collisionSurveyor(t))
	err := f.run(t, "parcels", "bulk", "set-title", "vm", "nosuch", "orphan")
	if !errors.Is(err, cli.ErrAmbiguous) {
		t.Fatalf("first bad reference in argument order is vm: got %v", err)
	}
	err = f.run(t, "parcels", "bulk", "set-title", "nosuch", "vm", "orphan")
	if !errors.Is(err, cli.ErrNoMatch) {
		t.Fatalf("first bad reference in argument order is nosuch: got %v", err)
	}
	if n := len(f.decisions(t)); n != 0 {
		t.Errorf("log has %d decisions", n)
	}
}

// cli spec "Display name as a reference is rejected".
func TestParcelDisplayNameIsNotAReference(t *testing.T) {
	r := fakeResource(t, vmID, "vm")
	r.DisplayName = "Training images"
	f := parcelRefFixture(t, &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{r}}}})
	if _, err := f.svc.DeclareEstate(context.Background(), "payments"); err != nil {
		t.Fatal(err)
	}
	before := f.decisions(t)
	err := f.run(t, "parcels", "assign", "Training images", "payments")
	if !errors.Is(err, cli.ErrNoMatch) {
		t.Fatalf("want ErrNoMatch, got %v", err)
	}
	f.logUnchanged(t, before)
}
