// Package decisionlogtest is the shared contract suite for core.DecisionLog
// implementations (design D7). It is imported only by tests, so it never
// reaches the binary.
package decisionlogtest

import (
	"context"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

// Run executes the contract suite. fresh must return a new, empty log for
// every call. Each subtest is named after the decision-log spec scenario it
// checks.
func Run(t *testing.T, fresh func(t *testing.T) core.DecisionLog) {
	t.Helper()
	ctx := context.Background()
	at := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)

	parcel := func(t *testing.T) core.Subject {
		t.Helper()
		id, err := core.NewParcelIdentity("//compute.googleapis.com/projects/p/zones/z/instances/vm")
		if err != nil {
			t.Fatal(err)
		}
		return core.ParcelSubject(id)
	}
	appendOK := func(t *testing.T, log core.DecisionLog, d core.Decision) core.Decision {
		t.Helper()
		got, err := log.Append(ctx, d)
		if err != nil {
			t.Fatalf("append: %v", err)
		}
		return got
	}
	all := func(t *testing.T, log core.DecisionLog) []core.Decision {
		t.Helper()
		out, err := log.All(ctx)
		if err != nil {
			t.Fatalf("all: %v", err)
		}
		return out
	}
	// roundTrip appends each decision and checks the log returns exactly the
	// decisions the appends returned, in order.
	roundTrip := func(t *testing.T, log core.DecisionLog, ds ...core.Decision) []core.Decision {
		t.Helper()
		var want []core.Decision
		for _, d := range ds {
			want = append(want, appendOK(t, log, d))
		}
		got := all(t, log)
		if len(got) != len(want) {
			t.Fatalf("read %d decisions, want %d", len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("decision %d read back as %+v; append returned %+v", i, got[i], want[i])
			}
		}
		return got
	}
	increasing := func(t *testing.T, ds []core.Decision) {
		t.Helper()
		for i := 1; i < len(ds); i++ {
			if ds[i].Seq <= ds[i-1].Seq {
				t.Errorf("seq %d follows seq %d: not strictly increasing", ds[i].Seq, ds[i-1].Seq)
			}
		}
	}

	t.Run("Sequences increase in append order", func(t *testing.T) {
		log := fresh(t)
		names := []core.EstateName{"payments", "billing", "ledger"}
		var ds []core.Decision
		for _, n := range names {
			ds = append(ds, core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject(n), DecidedAt: at})
		}
		got := roundTrip(t, log, ds...)
		increasing(t, got)
		for i, d := range got {
			if d.Subject.Estate() != names[i] {
				t.Errorf("decision %d is %s; want %s", i, d.Subject, names[i])
			}
		}
	})

	t.Run("Read order is sequence order", func(t *testing.T) {
		log := fresh(t)
		p := parcel(t)
		got := roundTrip(t, log,
			core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments"), DecidedAt: at},
			core.Decision{Kind: core.DecideClassify, Subject: p, Fact: core.RegisteredRef(core.FactMembership), Value: "payments", DecidedAt: at},
			core.Decision{Kind: core.DecideAdjudicate, Subject: p, Fact: core.RuleRef("labels"), Drift: core.DriftConformance,
				Fingerprint: "fp", Outcome: core.OutcomeAcceptModel, Reason: "ok", DecidedAt: at},
		)
		increasing(t, got)
	})

	t.Run("Estate declaration round-trips", func(t *testing.T) {
		log := fresh(t)
		got := roundTrip(t, log, core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments"), DecidedAt: at})
		d := got[0]
		if d.Kind != core.DecideDeclareEstate || !d.Subject.IsEstate() || d.Subject.Estate() != "payments" ||
			!d.Fact.IsZero() || d.Value != "" || d.Outcome != "" || d.Fingerprint != "" || d.Reason != "" || d.HasExpiry() {
			t.Errorf("unexpected declaration: %+v", d)
		}
	})

	t.Run("Classifications round-trip", func(t *testing.T) {
		log := fresh(t)
		got := roundTrip(t, log,
			core.Decision{Kind: core.DecideClassify, Subject: parcel(t), Fact: core.RegisteredRef(core.FactMembership), Value: "payments", DecidedAt: at},
			core.Decision{Kind: core.DecideClassify, Subject: core.EstateSubject("payments"), Fact: core.RegisteredRef(core.FactEnvironment), Value: "prod", DecidedAt: at},
			core.Decision{Kind: core.DecideClassify, Subject: parcel(t), Fact: core.RegisteredRef(core.FactTitle), Value: string(core.TitleDeliberatelyMine), DecidedAt: at},
		)
		if !got[0].Subject.IsParcel() || !got[1].Subject.IsEstate() || !got[2].Subject.IsParcel() {
			t.Errorf("subject kinds not preserved: %+v", got)
		}
		for i, f := range []core.RegisteredFact{core.FactMembership, core.FactEnvironment, core.FactTitle} {
			if rf, ok := got[i].Fact.Registered(); !ok || rf != f {
				t.Errorf("decision %d fact = %v; want %s", i, got[i].Fact, f)
			}
		}
	})

	t.Run("Accept-reality round-trips", func(t *testing.T) {
		log := fresh(t)
		got := roundTrip(t, log, core.Decision{Kind: core.DecideClassify, Subject: parcel(t),
			Fact: core.RegisteredRef(core.FactEnvironment), Value: "prod", Outcome: core.OutcomeAcceptReality,
			Fingerprint: "fp-1", Reason: "it is prod", DecidedAt: at})
		d := got[0]
		if d.Outcome != core.OutcomeAcceptReality || d.Fingerprint != "fp-1" || d.Reason != "it is prod" || d.Value != "prod" {
			t.Errorf("unexpected accept-reality: %+v", d)
		}
	})

	t.Run("Waiver with expiry round-trips", func(t *testing.T) {
		log := fresh(t)
		exp := at.AddDate(0, 1, 0)
		want := core.Decision{Kind: core.DecideAdjudicate, Subject: parcel(t), Fact: core.RuleRef("labels"),
			Drift: core.DriftConformance, Fingerprint: "fp-2", Outcome: core.OutcomeWaive, Reason: "temporary",
			Expiry: exp, DecidedAt: at}
		got := roundTrip(t, log, want)
		d := got[0]
		if d.Finding() != want.Finding() || d.Fingerprint != "fp-2" || d.Outcome != core.OutcomeWaive ||
			d.Reason != "temporary" || !d.HasExpiry() || !d.Expiry.Equal(exp) {
			t.Errorf("unexpected waiver: %+v", d)
		}
	})

	t.Run("Adjudication without expiry reads back with no expiry", func(t *testing.T) {
		log := fresh(t)
		got := roundTrip(t, log, core.Decision{Kind: core.DecideAdjudicate, Subject: parcel(t),
			Fact: core.RegisteredRef(core.FactEnvironment), Drift: core.DriftClassification,
			Fingerprint: "fp-3", Outcome: core.OutcomeAcceptModel, Reason: "intended", DecidedAt: at})
		if got[0].HasExpiry() {
			t.Errorf("expiry read back as %v; want none", got[0].Expiry)
		}
	})

	t.Run("Rule reference stays distinct from a registered fact", func(t *testing.T) {
		log := fresh(t)
		want := core.Decision{Kind: core.DecideAdjudicate, Subject: parcel(t), Fact: core.RuleRef("title"),
			Drift: core.DriftConformance, Fingerprint: "fp-4", Outcome: core.OutcomeAcceptModel, DecidedAt: at}
		got := roundTrip(t, log, want)
		d := got[0]
		if name, ok := d.Fact.Rule(); !ok || name != "title" {
			t.Errorf("fact = %+v; want rule title", d.Fact)
		}
		if _, ok := d.Fact.Registered(); ok {
			t.Error("rule title read back as the registered fact title")
		}
		if d.Finding() != want.Finding() {
			t.Errorf("finding identity %v != appended %v", d.Finding(), want.Finding())
		}
	})

	t.Run("Times are kept to microsecond precision in UTC", func(t *testing.T) {
		log := fresh(t)
		zone := time.FixedZone("UTC+5", 5*3600)
		decided := time.Date(2026, 8, 1, 17, 0, 0, 123456789, zone)
		exp := time.Date(2026, 9, 1, 17, 0, 0, 987654321, zone)
		got := roundTrip(t, log, core.Decision{Kind: core.DecideAdjudicate, Subject: parcel(t),
			Fact: core.RuleRef("labels"), Drift: core.DriftConformance, Fingerprint: "fp-5",
			Outcome: core.OutcomeWaive, Reason: "r", Expiry: exp, DecidedAt: decided})
		d := got[0]
		wantDecided := time.Date(2026, 8, 1, 12, 0, 0, 123456000, time.UTC)
		wantExp := time.Date(2026, 9, 1, 12, 0, 0, 987654000, time.UTC)
		if d.DecidedAt != wantDecided || d.DecidedAt.Location() != time.UTC {
			t.Errorf("DecidedAt = %v; want %v", d.DecidedAt, wantDecided)
		}
		if d.Expiry != wantExp || d.Expiry.Location() != time.UTC {
			t.Errorf("Expiry = %v; want %v", d.Expiry, wantExp)
		}
	})

	classify := func(t *testing.T, name, value string) core.Decision {
		t.Helper()
		id, err := core.NewParcelIdentity("//compute.googleapis.com/projects/p/global/routes/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return core.Decision{Kind: core.DecideClassify, Subject: core.ParcelSubject(id),
			Fact: core.RegisteredRef(core.FactMembership), Value: value, DecidedAt: at}
	}
	appendAllOK := func(t *testing.T, log core.DecisionLog, ds ...core.Decision) []core.Decision {
		t.Helper()
		got, err := log.AppendAll(ctx, ds)
		if err != nil {
			t.Fatalf("append all: %v", err)
		}
		return got
	}

	t.Run("Batch sequences follow batch order", func(t *testing.T) {
		log := fresh(t)
		decl := appendOK(t, log, core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments"), DecidedAt: at})
		batch := appendAllOK(t, log, classify(t, "a", "payments"), classify(t, "b", "payments"), classify(t, "c", "payments"))
		if len(batch) != 3 {
			t.Fatalf("returned %d decisions; want 3", len(batch))
		}
		if batch[0].Seq <= decl.Seq {
			t.Errorf("batch seq %d not greater than declaration seq %d", batch[0].Seq, decl.Seq)
		}
		increasing(t, batch)
		got := all(t, log)
		want := append([]core.Decision{decl}, batch...)
		if len(got) != len(want) {
			t.Fatalf("read %d decisions; want %d", len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("decision %d read back as %+v; want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("Batch times are normalized", func(t *testing.T) {
		log := fresh(t)
		zone := time.FixedZone("UTC+5", 5*3600)
		decided := time.Date(2026, 8, 1, 17, 0, 0, 123456789, zone)
		a, b := classify(t, "a", "commons"), classify(t, "b", "commons")
		a.DecidedAt, b.DecidedAt = decided, decided
		batch := appendAllOK(t, log, a, b)
		read := all(t, log)
		want := time.Date(2026, 8, 1, 12, 0, 0, 123456000, time.UTC)
		for i, d := range append(append([]core.Decision{}, batch...), read...) {
			if d.DecidedAt != want || d.DecidedAt.Location() != time.UTC {
				t.Errorf("decision %d DecidedAt = %v; want %v", i, d.DecidedAt, want)
			}
		}
		for i := range batch {
			if batch[i] != read[i] {
				t.Errorf("decision %d read back as %+v; append returned %+v", i, read[i], batch[i])
			}
		}
	})

	t.Run("Batch and single appends interleave", func(t *testing.T) {
		log := fresh(t)
		first := appendOK(t, log, classify(t, "a", "commons"))
		batch := appendAllOK(t, log, classify(t, "b", "commons"), classify(t, "c", "commons"))
		last := appendOK(t, log, classify(t, "d", "commons"))
		want := append(append([]core.Decision{first}, batch...), last)
		got := all(t, log)
		if len(got) != 4 {
			t.Fatalf("read %d decisions; want 4", len(got))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("decision %d read back as %+v; want %+v", i, got[i], want[i])
			}
		}
		increasing(t, got)
	})

	t.Run("Empty batch changes nothing", func(t *testing.T) {
		log := fresh(t)
		appendOK(t, log, classify(t, "a", "commons"))
		before := all(t, log)
		got, err := log.AppendAll(ctx, nil)
		if err != nil || len(got) != 0 {
			t.Fatalf("empty batch = %v, %v; want no decisions and no error", got, err)
		}
		after := all(t, log)
		if len(after) != len(before) || after[0] != before[0] {
			t.Errorf("log changed: before %v, after %v", before, after)
		}
	})

	// Not a spec scenario: the port returns a copy.
	t.Run("Mutating the slice All returns does not change the log", func(t *testing.T) {
		log := fresh(t)
		appendOK(t, log, core.Decision{Kind: core.DecideDeclareEstate, Subject: core.EstateSubject("payments"), DecidedAt: at})
		first := all(t, log)
		first[0].Reason = "tampered"
		first[0].Subject = core.EstateSubject("other")
		again := all(t, log)
		if again[0].Reason != "" || again[0].Subject.Estate() != "payments" {
			t.Errorf("log changed through returned slice: %+v", again[0])
		}
	})
}
