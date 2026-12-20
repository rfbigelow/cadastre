package postgres_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/postgres"
)

// freshDSN creates an isolated database on the shared server and returns its
// DSN. The database is migrated by whoever opens it.
func freshDSN(t *testing.T) string {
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
	return admin[:strings.LastIndex(admin, "/")] + "/" + name
}

func openAt(t *testing.T, dsn string) *postgres.Store {
	t.Helper()
	st, err := postgres.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	return st
}

func declare(t *testing.T, log core.DecisionLog, name string) core.Decision {
	t.Helper()
	d, err := log.Append(context.Background(), core.Decision{
		Kind: core.DecideDeclareEstate, Subject: core.EstateSubject(core.EstateName(name)),
		DecidedAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Scenario: Rejected append leaves the log unchanged.
func TestDecisionRejectedAppendLeavesLogUnchanged(t *testing.T) {
	ctx := context.Background()
	log := freshStore(t).DecisionLog()
	declare(t, log, "payments")
	before, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = log.Append(ctx, core.Decision{Kind: "bogus", Subject: core.EstateSubject("x"), DecidedAt: time.Now()})
	if err == nil {
		t.Fatal("append with an unknown kind must fail")
	}
	after, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) || after[0] != before[0] {
		t.Errorf("log changed after rejected append: before %v, after %v", before, after)
	}
	next := declare(t, log, "billing")
	for _, d := range before {
		if next.Seq <= d.Seq {
			t.Errorf("next seq %d not greater than earlier seq %d", next.Seq, d.Seq)
		}
	}
}

// Scenario: Log is identical after reopening the database.
func TestDecisionLogIdenticalAfterReopen(t *testing.T) {
	ctx := context.Background()
	dsn := freshDSN(t)
	st, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	log := st.DecisionLog()
	declare(t, log, "payments")
	declare(t, log, "billing")
	want, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	st.Close()

	got, err := openAt(t, dsn).DecisionLog().All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) || len(got) != 2 {
		t.Fatalf("got %d decisions after reopen; want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("decision %d changed across reopen: %+v != %+v", i, got[i], want[i])
		}
	}
}

// Scenario: Supersession is derived after a restart.
func TestDecisionSupersessionDerivedAfterRestart(t *testing.T) {
	ctx := context.Background()
	dsn := freshDSN(t)
	clock := core.WithClock(func() time.Time { return time.Date(2026, 8, 2, 0, 0, 0, 0, time.UTC) })
	service := func(st *postgres.Store) *core.Service {
		return core.NewService(st, st.DecisionLog(), rules.Starter(), core.StarterSuppliers(core.SourceCAI), clock)
	}

	st, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	svc := service(st)
	if _, err := svc.DeclareEstate(ctx, "payments"); err != nil {
		t.Fatal(err)
	}
	for _, env := range []core.Environment{"dev", "prod"} {
		if _, err := svc.SetEnvironment(ctx, core.EstateSubject("payments"), env); err != nil {
			t.Fatal(err)
		}
	}
	st.Close()

	svc = service(openAt(t, dsn))
	ds, err := svc.Decisions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 3 {
		t.Fatalf("got %d decisions; want 3", len(ds))
	}
	for _, d := range ds {
		wantSuperseded := d.Kind == core.DecideClassify && d.Value == "dev"
		if d.Superseded != wantSuperseded {
			t.Errorf("seq %d (%s %q) superseded=%v; want %v", d.Seq, d.Kind, d.Value, d.Superseded, wantSuperseded)
		}
	}
	rec, ok, err := svc.Record(ctx, core.EstateSubject("payments"), core.FactEnvironment)
	if err != nil || !ok || rec.Value != "prod" {
		t.Errorf("environment record = %+v, %v, %v; want prod", rec, ok, err)
	}
}

// Scenarios: Update is rejected; Delete is rejected; Truncate is rejected.
func TestDecisionLogRejectsRewrites(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ scenario, sql string }{
		{"Update is rejected", "update decisions set reason = 'tampered'"},
		{"Delete is rejected", "delete from decisions"},
		{"Truncate is rejected", "truncate decisions"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			dsn := freshDSN(t)
			st := openAt(t, dsn)
			declare(t, st.DecisionLog(), "payments")
			want, err := st.DecisionLog().All(ctx)
			if err != nil {
				t.Fatal(err)
			}

			pool, err := pgxpool.New(ctx, dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			_, err = pool.Exec(ctx, tc.sql)
			if err == nil {
				t.Fatalf("%q must be rejected", tc.sql)
			}
			if !strings.Contains(err.Error(), "E6.3") {
				t.Errorf("error should name E6.3: %v", err)
			}
			got, err := st.DecisionLog().All(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0] != want[0] {
				t.Errorf("log changed: %v", got)
			}
		})
	}
}
