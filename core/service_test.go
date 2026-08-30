package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/store/memory"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

func day(d int) time.Time {
	return time.Date(2026, 8, d, 12, 0, 0, 0, time.UTC)
}

func resource(t *testing.T, name string) fake.Resource {
	t.Helper()
	return fake.Resource{
		Identity:  mustID(t, name),
		AssetType: "compute.googleapis.com/Instance",
		Location:  core.NewLocation("us-central1"),
		Name:      "vm",
		Labels:    core.Labels{"env": "prod"},
		Payload:   []byte(`{"name":"vm"}`),
	}
}

// The fake surveyor drives survey -> ingest -> parcels list entirely without
// GCP or Postgres (survey spec: "Ingest driven without GCP"; task 3.1).
func TestListingAfterIngest(t *testing.T) {
	ctx := context.Background()
	svc := core.NewService(memory.New())
	f := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
		"projects/p": {Resources: []fake.Resource{resource(t, "//compute.googleapis.com/projects/p/instances/vm")}},
	}}

	s, err := svc.RunSurvey(ctx, day(1), f)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Complete() {
		t.Error("coverage must be recorded as the fake reports it (all covered)")
	}

	parcels, err := svc.ListParcels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(parcels) != 1 {
		t.Fatalf("got %d parcels, want 1", len(parcels))
	}
	p := parcels[0]
	if p.Estate != core.Commons || p.Title != core.TitleOrphan {
		t.Errorf("fresh estate must land in the commons with title orphan; got estate=%s title=%s", p.Estate, p.Title)
	}
	if p.AssetType != "compute.googleapis.com/Instance" || p.Location != "us-central1" || p.Labels["env"] != "prod" {
		t.Errorf("parcel facts not assembled: %+v", p)
	}
}

// A parcel whose scope the latest survey failed to cover stays listed
// (parcels spec: "Uncovered parcels are not dropped", E6.5).
func TestUncoveredParcelsNotDropped(t *testing.T) {
	ctx := context.Background()
	svc := core.NewService(memory.New())
	res := resource(t, "//compute.googleapis.com/projects/p/instances/vm")

	ok := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{res}}}}
	if _, err := svc.RunSurvey(ctx, day(1), ok); err != nil {
		t.Fatal(err)
	}

	failing := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Fail: true}}}
	if _, err := svc.RunSurvey(ctx, day(2), failing); err != nil {
		t.Fatal(err)
	}

	parcels, err := svc.ListParcels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(parcels) != 1 {
		t.Fatalf("parcel from the uncovered scope was dropped; got %d parcels", len(parcels))
	}
}

// A covering survey that no longer observes a parcel closes it out
// (observed absent, not merely unobserved).
func TestObservedAbsenceRemovesParcel(t *testing.T) {
	ctx := context.Background()
	svc := core.NewService(memory.New())
	res := resource(t, "//compute.googleapis.com/projects/p/instances/vm")

	ok := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{res}}}}
	if _, err := svc.RunSurvey(ctx, day(1), ok); err != nil {
		t.Fatal(err)
	}

	empty := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {}}}
	if _, err := svc.RunSurvey(ctx, day(2), empty); err != nil {
		t.Fatal(err)
	}

	parcels, err := svc.ListParcels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(parcels) != 0 {
		t.Fatalf("parcel observed absent by a covering survey must not be listed; got %d", len(parcels))
	}
}

func TestFreshness(t *testing.T) {
	ctx := context.Background()
	svc := core.NewService(memory.New())

	fr, err := svc.Freshness(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if fr.Surveyed {
		t.Error("never-surveyed estate must report Surveyed=false")
	}

	partial := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
		"projects/p": {Resources: []fake.Resource{resource(t, "//x/p")}},
		"projects/q": {Fail: true},
	}}
	if _, err := svc.RunSurvey(ctx, day(1), partial); err != nil {
		t.Fatal(err)
	}

	fr, err = svc.Freshness(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !fr.Surveyed || fr.Complete {
		t.Errorf("partial survey must report Surveyed=true, Complete=false; got %+v", fr)
	}
	if len(fr.FailedScopes) != 1 || fr.FailedScopes[0].Name != "projects/q" {
		t.Errorf("failed scopes must name projects/q; got %v", fr.FailedScopes)
	}
	if !fr.LastSurveyAt.Equal(day(1)) {
		t.Errorf("last survey at %v, want %v", fr.LastSurveyAt, day(1))
	}
}

func TestIngestRejectsUnfinishedSurvey(t *testing.T) {
	svc := core.NewService(memory.New())
	s := core.BeginSurvey(day(1))
	if err := svc.IngestSurvey(context.Background(), s); err == nil {
		t.Error("ingest must reject an unfinished survey")
	}
}
