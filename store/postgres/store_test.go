package postgres_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/store/postgres"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

var (
	adminOnce sync.Once
	adminDSN  string
	adminErr  error

	// containerID is the disposable Postgres container this run started, or
	// "" if it started none. TestMain stops it.
	containerID string
)

// containerLabel marks the containers these tests start, so that any left
// behind by a run killed before TestMain could clean up are easy to find:
//
//	docker ps -q --filter label=cadastre.test
const containerLabel = "cadastre.test=postgres"

// TestMain stops the container adminDatabase started, whether or not it ever
// became ready; --rm then removes it.
func TestMain(m *testing.M) {
	code := m.Run()
	if containerID != "" {
		if out, err := exec.Command("docker", "stop", "-t", "0", containerID).CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "stopping postgres container %s: %v\n%s", containerID, err, out)
			if code == 0 {
				code = 1
			}
		}
	}
	os.Exit(code)
}

// adminDatabase returns a DSN for a Postgres server: CADASTRE_TEST_DATABASE_URL
// if set, else a disposable docker container (skipping if docker is absent).
func adminDatabase(t *testing.T) string {
	t.Helper()
	adminOnce.Do(func() {
		if dsn := os.Getenv("CADASTRE_TEST_DATABASE_URL"); dsn != "" {
			adminDSN = dsn
			return
		}
		if _, err := exec.LookPath("docker"); err != nil {
			adminErr = fmt.Errorf("docker not available and CADASTRE_TEST_DATABASE_URL not set")
			return
		}
		out, err := exec.Command("docker", "run", "-d", "--rm", "--label", containerLabel,
			"-e", "POSTGRES_PASSWORD=test", "-p", "127.0.0.1:0:5432", "postgres:16-alpine").Output()
		if err != nil {
			adminErr = fmt.Errorf("starting postgres container: %w", err)
			return
		}
		containerID = strings.TrimSpace(string(out))
		portOut, err := exec.Command("docker", "port", containerID, "5432/tcp").Output()
		if err != nil {
			adminErr = fmt.Errorf("resolving container port: %w", err)
			return
		}
		hostPort := strings.TrimSpace(strings.Split(string(portOut), "\n")[0])
		dsn := fmt.Sprintf("postgres://postgres:test@%s/postgres", hostPort)
		deadline := time.Now().Add(30 * time.Second)
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			pool, err := pgxpool.New(ctx, dsn)
			if err == nil {
				err = pool.Ping(ctx)
				pool.Close()
			}
			cancel()
			if err == nil {
				break
			}
			if time.Now().After(deadline) {
				adminErr = fmt.Errorf("postgres container never became ready: %w", err)
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
		adminDSN = dsn
	})
	if adminErr != nil {
		t.Skipf("postgres integration tests skipped: %v", adminErr)
	}
	return adminDSN
}

// freshStore creates an isolated database on the shared server and opens a
// migrated store on it.
func freshStore(t *testing.T) *postgres.Store {
	t.Helper()
	ctx := context.Background()
	admin := adminDatabase(t)
	pool, err := pgxpool.New(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	name := fmt.Sprintf("cadastre_test_%d", time.Now().UnixNano())
	if _, err := pool.Exec(ctx, "create database "+name); err != nil {
		t.Fatal(err)
	}
	dsn := admin[:strings.LastIndex(admin, "/")] + "/" + name
	st, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	return st
}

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

func surveyWith(t *testing.T, at time.Time, res ...fake.Resource) *core.Survey {
	t.Helper()
	s := core.BeginSurvey(at)
	f := &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: res}}}
	if err := f.Survey(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	s.Finish()
	return s
}

func vm(t *testing.T, labels core.Labels) fake.Resource {
	t.Helper()
	return fake.Resource{
		Identity:  mustID(t, "//compute.googleapis.com/projects/p/instances/vm"),
		AssetType: "compute.googleapis.com/Instance",
		Location:  core.NewLocation("us-central1"),
		Name:      "vm",
		Labels:    labels,
		Payload:   []byte(`{"name":"vm","kind":"instance"}`),
	}
}

// Migrations apply cleanly to an empty database (task 4.1) — implicitly
// exercised by every freshStore call; this test pins it explicitly.
func TestMigrationsApply(t *testing.T) {
	st := freshStore(t)
	if meta, err := st.LatestSurvey(context.Background()); err != nil || meta != nil {
		t.Fatalf("fresh database must report never surveyed; meta=%v err=%v", meta, err)
	}
}

func TestUnchangedFactNotRestored(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)

	if err := st.SaveSurvey(ctx, surveyWith(t, day(1), vm(t, core.Labels{"env": "prod"})), nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSurvey(ctx, surveyWith(t, day(2), vm(t, core.Labels{"env": "prod"})), nil, nil); err != nil {
		t.Fatal(err)
	}

	facts, err := st.CurrentFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range facts {
		if !f.ValidFrom.Equal(day(1)) {
			t.Errorf("fact %s re-stored: valid_from %v, want %v (unchanged facts must keep their row)",
				f.Key, f.ValidFrom, day(1))
		}
	}
	if len(facts) != 5 {
		t.Errorf("got %d current fact rows, want 5", len(facts))
	}
}

func TestChangedFactClosesAndOpensRows(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)

	if err := st.SaveSurvey(ctx, surveyWith(t, day(1), vm(t, core.Labels{"env": "dev"})), nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSurvey(ctx, surveyWith(t, day(2), vm(t, core.Labels{"env": "prod"})), nil, nil); err != nil {
		t.Fatal(err)
	}

	facts, err := st.CurrentFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var labelRow *core.FactRow
	for i := range facts {
		if facts[i].Key == core.FactLabels {
			labelRow = &facts[i]
		}
	}
	if labelRow == nil {
		t.Fatal("no current labels row")
	}
	if !labelRow.ValidFrom.Equal(day(2)) {
		t.Errorf("changed labels row must open at the new survey time; valid_from = %v", labelRow.ValidFrom)
	}
	if labelRow.Canonical != (core.Labels{"env": "prod"}).Canonical() {
		t.Errorf("current labels = %s", labelRow.Canonical)
	}

	diff, err := st.Diff(ctx, day(1), day(2))
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) != 1 || diff[0].Key != core.FactLabels {
		t.Fatalf("diff = %+v, want exactly the labels change", diff)
	}
	if diff[0].Old != (core.Labels{"env": "dev"}).Canonical() || diff[0].New != (core.Labels{"env": "prod"}).Canonical() {
		t.Errorf("diff old/new = %q / %q", diff[0].Old, diff[0].New)
	}
}

func TestFailedIngestLeavesNoTrace(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)

	s := surveyWith(t, day(1), vm(t, core.Labels{"env": "prod"}))
	// A duplicate payload subject violates the raw_payloads primary key
	// after facts are already written in the transaction.
	s.RecordPayload(core.RawPayload{
		Subject: mustID(t, "//compute.googleapis.com/projects/p/instances/vm"),
		Source:  core.SourceFake,
		Payload: []byte(`{}`),
	})
	if err := st.SaveSurvey(ctx, s, nil, nil); err == nil {
		t.Fatal("expected save to fail on duplicate payload")
	}

	facts, err := st.CurrentFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 0 {
		t.Errorf("failed ingest left %d fact rows visible", len(facts))
	}
	if meta, err := st.LatestSurvey(ctx); err != nil || meta != nil {
		t.Errorf("failed ingest left survey metadata visible: %v", meta)
	}
}

func TestRawPayloadRetrievable(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)

	if err := st.SaveSurvey(ctx, surveyWith(t, day(1), vm(t, nil)), nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err := st.RawPayload(ctx, mustID(t, "//compute.googleapis.com/projects/p/instances/vm"), day(1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `"kind"`) {
		t.Errorf("payload = %s", got)
	}
}

func TestAbsenceClosesSubject(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)
	subj := mustID(t, "//compute.googleapis.com/projects/p/instances/vm")

	if err := st.SaveSurvey(ctx, surveyWith(t, day(1), vm(t, core.Labels{"env": "prod"})), nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSurvey(ctx, surveyWith(t, day(2)), []core.ParcelIdentity{subj}, nil); err != nil {
		t.Fatal(err)
	}

	facts, err := st.CurrentFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range facts {
		if f.Key == core.FactExistence {
			if f.Canonical != core.Existence(false).Canonical() {
				t.Errorf("existence after absence = %s, want false", f.Canonical)
			}
			continue
		}
		t.Errorf("row %s still open after absence closure", f.Key)
	}

	open, err := st.OpenExistence(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 0 {
		t.Errorf("open existence after absence = %v, want none", open)
	}
}

// currentRow returns the current row for a fact, if one is open.
func currentRow(t *testing.T, st *postgres.Store, key core.FactKey) *core.FactRow {
	t.Helper()
	facts, err := st.CurrentFacts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for i := range facts {
		if facts[i].Key == key {
			return &facts[i]
		}
	}
	return nil
}

// observation-store spec "Removed labels are closed", "Diff reports the
// closed fact" and "A fact reported again opens a new row", in Postgres.
func TestUnreportedFactClosesAndReopens(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)
	labels := core.Labels{"env": "prod"}
	gone := []core.SurveyedFact{{Subject: vm(t, nil).Identity, Key: core.FactLabels}}

	if err := st.SaveSurvey(ctx, surveyWith(t, day(1), vm(t, labels)), nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveSurvey(ctx, surveyWith(t, day(2), vm(t, nil)), nil, gone); err != nil {
		t.Fatal(err)
	}
	if row := currentRow(t, st, core.FactLabels); row != nil {
		t.Errorf("labels still current: %+v", row)
	}
	facts, err := st.CurrentFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 4 {
		t.Errorf("got %d current facts, want the other 4", len(facts))
	}
	for _, f := range facts {
		if !f.ValidFrom.Equal(day(1)) {
			t.Errorf("%s: valid_from %v, want its row untouched since %v", f.Key, f.ValidFrom, day(1))
		}
	}
	diff, err := st.Diff(ctx, day(1), day(2))
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) != 1 || diff[0].Key != core.FactLabels || diff[0].Old != labels.Canonical() || diff[0].New != "" {
		t.Errorf("diff = %+v, want only the labels, with no new value", diff)
	}

	if err := st.SaveSurvey(ctx, surveyWith(t, day(3), vm(t, labels)), nil, nil); err != nil {
		t.Fatal(err)
	}
	if row := currentRow(t, st, core.FactLabels); row == nil || !row.ValidFrom.Equal(day(3)) {
		t.Errorf("labels row = %+v, want a new one from %v", row, day(3))
	}
	// The earlier interval is kept: valid at day 1, not at day 2.
	diff, err = st.Diff(ctx, day(1), day(2))
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) != 1 || diff[0].Old != labels.Canonical() || diff[0].New != "" {
		t.Errorf("history changed: diff = %+v", diff)
	}
}

// observation-store spec "Failed ingest closes nothing".
func TestFailedIngestClosesNoFact(t *testing.T) {
	ctx := context.Background()
	st := freshStore(t)
	r := vm(t, core.Labels{"env": "prod"})
	if err := st.SaveSurvey(ctx, surveyWith(t, day(1), r), nil, nil); err != nil {
		t.Fatal(err)
	}
	s := surveyWith(t, day(2), vm(t, nil))
	// A duplicate payload fails the save after the closure is written.
	s.RecordPayload(core.RawPayload{Subject: r.Identity, Source: core.SourceFake, Payload: []byte(`{}`)})
	if err := st.SaveSurvey(ctx, s, nil, []core.SurveyedFact{{Subject: r.Identity, Key: core.FactLabels}}); err == nil {
		t.Fatal("expected save to fail on duplicate payload")
	}
	if row := currentRow(t, st, core.FactLabels); row == nil || !row.ValidFrom.Equal(day(1)) {
		t.Errorf("labels row = %+v, want the original still current", row)
	}
}
