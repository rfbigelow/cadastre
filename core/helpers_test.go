package core_test

import (
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/memory"
)

// newService wires a service as the composition root does, over the given
// store, with an in-memory decision log, the starter rules, and the fake as
// supplier of the starter vocabulary.
func newService(st core.Store, opts ...core.Option) *core.Service {
	return core.NewService(st, memory.NewDecisionLog(), rules.Starter(), fakeSuppliers, opts...)
}

// testScope is the fake scope every constructed row is observed in.
var testScope = core.Scope{Source: core.SourceFake, Name: "projects/p"}

// parcelRows builds the currently valid fact rows a covering fake survey
// would leave for one parcel: existence, location (if any), and labels (if
// non-nil).
func parcelRows(t *testing.T, name string, loc string, labels core.Labels) []core.FactRow {
	t.Helper()
	id := mustID(t, name)
	at := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)
	rows := []core.FactRow{{Subject: id, Key: core.FactExistence, Canonical: "true", Scope: testScope, ValidFrom: at}}
	if loc != "" {
		rows = append(rows, core.FactRow{Subject: id, Key: core.FactLocation, Canonical: core.NewLocation(loc).Canonical(), Scope: testScope, ValidFrom: at})
	}
	if labels != nil {
		rows = append(rows, core.FactRow{Subject: id, Key: core.FactLabels, Canonical: labels.Canonical(), Scope: testScope, ValidFrom: at})
	}
	return rows
}

func declare(name core.EstateName) core.Decision {
	return core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject(name)}
}

func classify(s core.Subject, f core.RegisteredFact, value string) core.Decision {
	return core.Decision{Kind: core.DecideClassify, Subject: s, Fact: core.RegisteredRef(f), Value: value}
}

// seq numbers a decision slice as a log would.
func seq(ds ...core.Decision) []core.Decision {
	for i := range ds {
		ds[i].Seq = int64(i + 1)
	}
	return ds
}

func concat(rows ...[]core.FactRow) []core.FactRow {
	var out []core.FactRow
	for _, r := range rows {
		out = append(out, r...)
	}
	return out
}
