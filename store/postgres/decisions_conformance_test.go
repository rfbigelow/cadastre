package postgres_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/store/decisionlogtest"
)

// The Postgres log satisfies the same contract as the in-memory log
// (decision-log spec; design D7).
func TestDecisionLogConformance(t *testing.T) {
	decisionlogtest.Run(t, func(t *testing.T) core.DecisionLog {
		return freshStore(t).DecisionLog()
	})
}
