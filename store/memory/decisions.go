package memory

import (
	"context"
	"sync"
	"time"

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
	d = normalize(d)
	d.Seq = int64(len(l.decisions)) + 1
	l.decisions = append(l.decisions, d)
	return d, nil
}

// AppendAll records the batch in slice order under one lock, so it cannot
// fail partway.
func (l *DecisionLog) AppendAll(_ context.Context, ds []core.Decision) ([]core.Decision, error) {
	if len(ds) == 0 {
		return nil, nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]core.Decision, len(ds))
	for i, d := range ds {
		d = normalize(d)
		d.Seq = int64(len(l.decisions)) + 1
		l.decisions = append(l.decisions, d)
		out[i] = d
	}
	return out, nil
}

// normalize matches the Postgres log: times are UTC at microsecond precision
// (design D4), and a zero expiry drops any location so the result of an
// append equals what All returns.
func normalize(d core.Decision) core.Decision {
	d.DecidedAt = d.DecidedAt.UTC().Truncate(time.Microsecond)
	if d.Expiry.IsZero() {
		d.Expiry = time.Time{}
	} else {
		d.Expiry = d.Expiry.UTC().Truncate(time.Microsecond)
	}
	return d
}

func (l *DecisionLog) All(_ context.Context) ([]core.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]core.Decision, len(l.decisions))
	copy(out, l.decisions)
	return out, nil
}
