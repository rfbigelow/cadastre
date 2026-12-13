package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/cli"
	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/memory"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

var update = flag.Bool("update", false, "rewrite golden files")

func day(d int) time.Time {
	return time.Date(2026, 8, d, 12, 0, 0, 0, time.UTC)
}

func mustID(t *testing.T, name string) core.ParcelIdentity {
	t.Helper()
	id, err := core.NewParcelIdentity(name)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type fixture struct {
	app            *cli.App
	out            *bytes.Buffer
	surveyorsBuilt bool
}

func newFixture(t *testing.T, surveyors ...core.Surveyor) *fixture {
	t.Helper()
	svc := core.NewService(memory.New(), core.NoDecisions{}, rules.Starter(), core.StarterSuppliers(core.SourceFake))
	out := &bytes.Buffer{}
	f := &fixture{out: out}
	f.app = &cli.App{
		Connect: func(context.Context) (*core.Service, error) { return svc, nil },
		Surveyors: func(context.Context) ([]core.Surveyor, error) {
			f.surveyorsBuilt = true
			if len(surveyors) == 0 {
				return nil, errors.New("no GCP credentials available")
			}
			return surveyors, nil
		},
		Out: out,
		Now: func() time.Time { return day(1) },
	}
	return f
}

func (f *fixture) run(t *testing.T, args ...string) error {
	t.Helper()
	f.out.Reset()
	root := f.app.Root()
	root.SetArgs(args)
	root.SetErr(&bytes.Buffer{})
	return root.ExecuteContext(context.Background())
}

func estateSurveyor(t *testing.T) *fake.Surveyor {
	t.Helper()
	return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
		"projects/p": {Resources: []fake.Resource{{
			Identity:  mustID(t, "//compute.googleapis.com/projects/p/instances/vm"),
			AssetType: "compute.googleapis.com/Instance",
			Location:  core.NewLocation("us-central1"),
			Name:      "vm",
			Labels:    core.Labels{"env": "prod"},
			Payload:   []byte(`{"name":"vm"}`),
		}}},
	}}
}

func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden file %s (run go test ./cli -update): %v", path, err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("output differs from %s:\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
	}
}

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

func TestFreshnessNeverSurveyed(t *testing.T) {
	f := newFixture(t)
	if err := f.run(t, "freshness"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "freshness_never.golden", f.out.Bytes())
}

func TestFreshnessPartialWarns(t *testing.T) {
	partial := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
		"projects/p": {Resources: nil},
		"projects/q": {Fail: true},
	}}
	f := newFixture(t, partial)
	if err := f.run(t, "sync"); err != nil {
		t.Fatal(err)
	}
	if err := f.run(t, "freshness"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "freshness_partial.golden", f.out.Bytes())
}

// Query commands never build surveyors, so they need no GCP credentials
// (cli spec: "Query without GCP access"; task 6.2).
func TestQueriesRequireNoGCP(t *testing.T) {
	f := newFixture(t) // Surveyors factory errors if ever invoked
	if err := f.run(t, "parcels", "list"); err != nil {
		t.Fatalf("query must succeed without GCP: %v", err)
	}
	if err := f.run(t, "freshness"); err != nil {
		t.Fatalf("query must succeed without GCP: %v", err)
	}
	if f.surveyorsBuilt {
		t.Error("a query command built surveyors")
	}
}

// Mode dispatch (runtime spec, task 7.1): sync surveys, queries only query.
func TestSyncDispatchBuildsSurveyors(t *testing.T) {
	f := newFixture(t, estateSurveyor(t))
	if err := f.run(t, "sync"); err != nil {
		t.Fatal(err)
	}
	if !f.surveyorsBuilt {
		t.Error("sync must build and run surveyors")
	}
}

// Sync outcomes (runtime spec, task 7.2): complete and partial exit zero,
// total failure exits nonzero.
func TestSyncOutcomes(t *testing.T) {
	t.Run("complete", func(t *testing.T) {
		f := newFixture(t, estateSurveyor(t))
		if err := f.run(t, "sync"); err != nil {
			t.Fatalf("complete sync must succeed: %v", err)
		}
		checkGolden(t, "sync_complete.golden", f.out.Bytes())
	})
	t.Run("partial", func(t *testing.T) {
		partial := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
			"projects/p": {}, "projects/q": {Fail: true},
		}}
		f := newFixture(t, partial)
		if err := f.run(t, "sync"); err != nil {
			t.Fatalf("partial sync must exit zero with a warning: %v", err)
		}
		checkGolden(t, "sync_partial.golden", f.out.Bytes())
	})
	t.Run("total failure", func(t *testing.T) {
		broken := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
			"projects/p": {Fail: true},
		}}
		f := newFixture(t, broken)
		err := f.run(t, "sync")
		if !errors.Is(err, cli.ErrTotalFailure) {
			t.Fatalf("total failure must return ErrTotalFailure (nonzero exit); got %v", err)
		}
	})
}
