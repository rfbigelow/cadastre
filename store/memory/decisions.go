package memory

import (
	"context"
	"sync"

	"github.com/rfbigelow/cadastre/core"
)

// DecisionLog implements core.DecisionLog in memory: append-only, assigning
// sequence numbers from a counter and returning decisions in order.
type DecisionLog struct {
	mu        sync.Mutex
	decisions []core.Decision
}

func NewDecisionLog() *DecisionLog { return &DecisionLog{} }

func (l *DecisionLog) Append(_ context.Context, d core.Decision) (core.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	d.Seq = int64(len(l.decisions)) + 1
	l.decisions = append(l.decisions, d)
	return d, nil
}

func (l *DecisionLog) All(_ context.Context) ([]core.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]core.Decision, len(l.decisions))
	copy(out, l.decisions)
	return out, nil
}
