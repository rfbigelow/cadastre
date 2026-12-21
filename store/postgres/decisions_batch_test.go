package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

// Scenario (decision-log): Rejected batch leaves the log unchanged.
func TestDecisionRejectedBatchLeavesLogUnchanged(t *testing.T) {
	ctx := context.Background()
	log := freshStore(t).DecisionLog()
	declare(t, log, "payments")
	before, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}

	at := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	parcel := func(name string) core.Subject {
		id, err := core.NewParcelIdentity("//compute.googleapis.com/projects/p/global/routes/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return core.ParcelSubject(id)
	}
	classify := func(name string) core.Decision {
		return core.Decision{Kind: core.DecideClassify, Subject: parcel(name),
			Fact: core.RegisteredRef(core.FactMembership), Value: "payments", DecidedAt: at}
	}
	got, err := log.AppendAll(ctx, []core.Decision{
		classify("a"), classify("b"),
		{Kind: "bogus", Subject: core.EstateSubject("x"), DecidedAt: at},
	})
	if err == nil {
		t.Fatal("a batch with an unknown kind must fail")
	}
	if len(got) != 0 {
		t.Errorf("failed batch returned decisions: %v", got)
	}
	after, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) || after[0] != before[0] {
		t.Errorf("log changed after rejected batch: before %v, after %v", before, after)
	}
	next := declare(t, log, "billing")
	for _, d := range before {
		if next.Seq <= d.Seq {
			t.Errorf("next seq %d not greater than earlier seq %d", next.Seq, d.Seq)
		}
	}
}
