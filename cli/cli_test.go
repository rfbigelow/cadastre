package cli_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"reflect"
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
	svc            *core.Service
	log            *memory.DecisionLog
}

func newFixture(t *testing.T, surveyors ...core.Surveyor) *fixture {
	t.Helper()
	log := memory.NewDecisionLog()
	svc := core.NewService(memory.New(), log, rules.Starter(), core.StarterSuppliers(core.SourceFake),
		core.WithClock(func() time.Time { return day(1) }))
	out := &bytes.Buffer{}
	f := &fixture{out: out, svc: svc, log: log}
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

// decisions reads the whole decision log.
func (f *fixture) decisions(t *testing.T) []core.Decision {
	t.Helper()
	ds, err := f.log.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

// logUnchanged asserts the decision log is identical to before, the check
// every rejected command must pass (cli spec "Rejected commands exit
// non-zero and record nothing").
func (f *fixture) logUnchanged(t *testing.T, before []core.Decision) {
	t.Helper()
	if after := f.decisions(t); !reflect.DeepEqual(before, after) {
		t.Errorf("decision log changed:\nbefore %v\nafter  %v", before, after)
	}
}

// sync runs the sync command, failing the test on error.
func (f *fixture) sync(t *testing.T) {
	t.Helper()
	if err := f.run(t, "sync"); err != nil {
		t.Fatal(err)
	}
}

func fakeResource(t *testing.T, identity, name string) fake.Resource {
	t.Helper()
	return fake.Resource{
		Identity:  mustID(t, identity),
		AssetType: "compute.googleapis.com/Instance",
		Location:  core.NewLocation("us-central1"),
		Name:      core.Name(name),
		Payload:   []byte(`{"name":"` + name + `"}`),
	}
}

// Identities of the multi-parcel seed. Every last segment is unique, so
// "vm" and "db" each name exactly one parcel.
const (
	vmID   = "//compute.googleapis.com/projects/p/instances/vm"
	dbID   = "//compute.googleapis.com/projects/p/instances/db"
	diskID = "//compute.googleapis.com/projects/p/disks/vm"
)

// twoParcelSurveyor seeds two unlabeled parcels, vm and db.
func twoParcelSurveyor(t *testing.T) *fake.Surveyor {
	t.Helper()
	return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
		"projects/p": {Resources: []fake.Resource{fakeResource(t, vmID, "vm"), fakeResource(t, dbID, "db")}},
	}}
}

// collisionSurveyor adds /disks/vm beside /instances/vm, so that "vm" is
// ambiguous. Only the resolver tests use it.
func collisionSurveyor(t *testing.T) *fake.Surveyor {
	t.Helper()
	return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{
		"projects/p": {Resources: []fake.Resource{fakeResource(t, vmID, "vm"), fakeResource(t, diskID, "vm")}},
	}}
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

// seed returns a function that records a decision through core to set up
// state, failing the test if core rejects it. Use as ok(svc.Command(...)).
func seed(t *testing.T) func(core.Decision, error) {
	t.Helper()
	return func(_ core.Decision, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
}

// findingFor reads one current finding (resolved ones included) through core.
func (f *fixture) findingFor(t *testing.T, id core.FindingID) core.Finding {
	t.Helper()
	fs, err := f.svc.Findings(context.Background(), core.FindingFilter{IncludeResolved: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range fs {
		if fd.ID == id {
			return fd
		}
	}
	t.Fatalf("no current finding %s", id)
	return core.Finding{}
}

// ruleFinding is the conformance finding of a rule on a parcel.
func ruleFinding(t *testing.T, identity, rule string) core.FindingID {
	t.Helper()
	return core.FindingID{
		Subject: core.ParcelSubject(mustID(t, identity)),
		Fact:    core.RuleRef(rule), Drift: core.DriftConformance,
	}
}

// openFindings counts the findings that need attention, through core.
func (f *fixture) openFindings(t *testing.T) []core.Finding {
	t.Helper()
	fs, err := f.svc.Findings(context.Background(), core.FindingFilter{})
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// labelledSurveyor seeds the single parcel vm with the given labels.
func labelledSurveyor(t *testing.T, labels core.Labels) *fake.Surveyor {
	t.Helper()
	r := fakeResource(t, vmID, "vm")
	r.Labels = labels
	return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{r}}}}
}
