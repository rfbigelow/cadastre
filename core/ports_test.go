package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// Scenario (decision-log): A log with no store rejects a batch. An empty
// batch succeeds and changes nothing.
func TestNoDecisionsRejectsBatch(t *testing.T) {
	ctx := context.Background()
	var log core.DecisionLog = core.NoDecisions{}

	got, err := log.AppendAll(ctx, nil)
	if err != nil || len(got) != 0 {
		t.Errorf("empty batch = %v, %v; want no decisions and no error", got, err)
	}

	batch := []core.Decision{{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments")}}
	if _, err := log.AppendAll(ctx, batch); !errors.Is(err, core.ErrNoDecisionLog) {
		t.Errorf("non-empty batch must fail with ErrNoDecisionLog; got %v", err)
	}
	all, err := log.All(ctx)
	if err != nil || len(all) != 0 {
		t.Errorf("log must still be empty; got %v, %v", all, err)
	}
}
