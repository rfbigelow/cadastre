package memory_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/store/decisionlogtest"
	"github.com/rfbigelow/cadastre/store/memory"
)

// The in-memory log assigns sequences, only appends, and returns decisions
// in order (design D9; adjudication spec "The decision log is append-only").
func TestDecisionLogOrdering(t *testing.T) {
	ctx := context.Background()
	log := memory.NewDecisionLog()
	names := []core.EstateName{"payments", "billing", "ledger"}
	for i, n := range names {
		d, err := log.Append(ctx, core.Decision{
			Kind:      core.DecideDeclareEstate,
			Subject:   core.EstateSubject(n),
			DecidedAt: time.Date(2026, 8, 1+i, 0, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatal(err)
		}
		if d.Seq != int64(i+1) {
			t.Errorf("append %d assigned seq %d", i, d.Seq)
		}
	}
	all, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("got %d decisions", len(all))
	}
	for i, d := range all {
		if d.Seq != int64(i+1) || d.Subject.Estate() != names[i] {
			t.Errorf("decision %d = seq %d %s; want seq %d %s", i, d.Seq, d.Subject, i+1, names[i])
		}
	}
	// The returned slice is a copy: changing it changes nothing logged.
	all[0].Reason = "tampered"
	again, _ := log.All(ctx)
	if again[0].Reason != "" {
		t.Error("All must return a copy; the log was modified through it")
	}
}

// NoDecisions is empty and rejects every append (design D9).
func TestNoDecisionsRejectsAppends(t *testing.T) {
	ctx := context.Background()
	var log core.DecisionLog = core.NoDecisions{}
	if _, err := log.Append(ctx, core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments")}); !errors.Is(err, core.ErrNoDecisionLog) {
		t.Errorf("append must fail with ErrNoDecisionLog; got %v", err)
	}
	all, err := log.All(ctx)
	if err != nil || len(all) != 0 {
		t.Errorf("NoDecisions must be empty; got %v, %v", all, err)
	}
}

// The in-memory log satisfies the shared decision-log contract (design D7;
// decision-log spec scenarios).
func TestDecisionLogConformance(t *testing.T) {
	decisionlogtest.Run(t, func(*testing.T) core.DecisionLog { return memory.NewDecisionLog() })
}
