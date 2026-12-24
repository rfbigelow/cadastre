package core_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

// scripted is a surveyor that records exactly what a test says.
type scripted func(*core.Survey)

func (f scripted) Survey(_ context.Context, s *core.Survey) error { f(s); return nil }

// observing observes a parcel's existence, and any other facts, in a scope.
func observing(s *core.Survey, p core.ParcelIdentity, scope core.Scope, facts map[core.FactKey]core.Value) {
	s.RecordObservation(core.Observation{Subject: p, Key: core.FactExistence, Value: core.Existence(true), Scope: scope})
	for k, v := range facts {
		s.RecordObservation(core.Observation{Subject: p, Key: k, Value: v, Scope: scope})
	}
}

// runs surveys with sv an hour after the last step.
func (w *world) runs(sv core.Surveyor) {
	w.t.Helper()
	w.now = w.now.Add(time.Hour)
	if _, err := w.svc.RunSurvey(w.ctx, w.now, sv); err != nil {
		w.t.Fatal(err)
	}
}

// currentRows returns the parcel's current rows by fact.
func (w *world) currentRows(p core.ParcelIdentity) map[core.FactKey]core.FactRow {
	w.t.Helper()
	rows, err := w.store.CurrentFacts(w.ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	out := map[core.FactKey]core.FactRow{}
	for _, r := range rows {
		if r.Subject == p {
			out[r.Key] = r
		}
	}
	return out
}

func (w *world) diff(from, to time.Time) []core.FactChange {
	w.t.Helper()
	d, err := w.svc.Diff(w.ctx, from, to)
	if err != nil {
		w.t.Fatal(err)
	}
	return d
}

var envProd = core.Labels{"env": "prod"}

// observation-store spec "Removed labels are closed", "Diff reports the
// closed fact" and "A fact reported again opens a new row".
func TestRemovedLabelsAreClosed(t *testing.T) {
	r := res(t, pName, "us-central1", envProd)
	w := newWorld(t, r)
	t1, before := w.now, w.currentRows(r.Identity)

	w.setResources(res(t, pName, "us-central1", nil))
	w.survey()
	t2 := w.now
	delete(before, core.FactLabels)
	if after := w.currentRows(r.Identity); !reflect.DeepEqual(after, before) {
		t.Errorf("want only the labels gone and other rows kept:\ngot  %v\nwant %v", after, before)
	}
	want := []core.FactChange{{Subject: r.Identity, Key: core.FactLabels, Old: envProd.Canonical()}}
	if d := w.diff(t1, t2); !reflect.DeepEqual(d, want) {
		t.Errorf("diff = %+v, want %+v", d, want)
	}

	w.setResources(r)
	w.survey()
	if row := w.currentRows(r.Identity)[core.FactLabels]; row.Canonical != envProd.Canonical() || !row.ValidFrom.Equal(w.now) {
		t.Errorf("labels row = %+v, want a new one from %v", row, w.now)
	}
	if d := w.diff(t1, t2); !reflect.DeepEqual(d, want) {
		t.Errorf("the earlier interval changed: %+v", d)
	}
}

// observation-store spec "Any optional fact is closed".
func TestAnyOptionalFactIsClosed(t *testing.T) {
	r := res(t, pName, "us-central1", nil)
	r.DisplayName, r.KeyType = "Training images", "system-managed"
	w := newWorld(t, r)
	w.setResources(fake.Resource{Identity: r.Identity, AssetType: r.AssetType, Name: r.Name})
	w.survey()
	got := w.currentRows(r.Identity)
	if len(got) != 3 {
		t.Errorf("current facts = %v, want existence, asset type, and name only", got)
	}
	for _, k := range []core.FactKey{core.FactExistence, core.FactAssetType, core.FactName} {
		if _, ok := got[k]; !ok {
			t.Errorf("%s must stay current", k)
		}
	}
}

// The scenarios that turn on where the parcel was seen: "A failed scope
// closes nothing", "Another source closes nothing" and "Closing survives a
// change of scope".
func TestClosingNeedsACoveredSightingByTheSource(t *testing.T) {
	for name, c := range map[string]struct {
		scope  core.Scope
		fails  bool
		closed bool
	}{
		"same scope, covered":     {testScope, false, true},
		"same scope, failed":      {testScope, true, false},
		"another source, covered": {core.Scope{Source: core.SourceCAI, Name: testScope.Name}, false, false},
		"another scope, covered":  {core.Scope{Source: core.SourceFake, Name: "folders/f"}, false, true},
		"another scope, failed":   {core.Scope{Source: core.SourceFake, Name: "folders/f"}, true, false},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.svc = core.NewService(w.store, w.log, rules.Starter(), core.StarterSuppliers(core.SourceFake, core.SourceCAI))
			p := mustID(t, pName)
			w.runs(scripted(func(s *core.Survey) {
				observing(s, p, testScope, map[core.FactKey]core.Value{core.FactLabels: envProd})
				s.MarkCovered(testScope)
			}))
			w.runs(scripted(func(s *core.Survey) {
				observing(s, p, c.scope, nil)
				if c.fails {
					s.MarkFailed(c.scope)
				} else {
					s.MarkCovered(c.scope)
				}
			}))
			if _, open := w.currentRows(p)[core.FactLabels]; open == c.closed {
				t.Errorf("labels current = %v, want %v", open, !c.closed)
			}
		})
	}
}

// Design D2, condition 3: a fact one scope still reports stays current, even
// if an overlapping scope observed the parcel without it.
func TestFactReportedInAnyScopeStaysCurrent(t *testing.T) {
	w := newWorld(t)
	p := mustID(t, pName)
	other := core.Scope{Source: core.SourceFake, Name: "folders/f"}
	labels := map[core.FactKey]core.Value{core.FactLabels: envProd}
	w.runs(scripted(func(s *core.Survey) { observing(s, p, testScope, labels); s.MarkCovered(testScope) }))
	w.runs(scripted(func(s *core.Survey) {
		observing(s, p, testScope, labels)
		observing(s, p, other, nil)
		s.MarkCovered(testScope)
		s.MarkCovered(other)
	}))
	if _, open := w.currentRows(p)[core.FactLabels]; !open {
		t.Error("labels must stay current")
	}
}

// observation-store spec "An unknown fact is left alone".
func TestUnknownFactIsLeftAlone(t *testing.T) {
	w := newWorld(t)
	p := mustID(t, pName)
	const future core.FactKey = "from-a-newer-version"
	w.runs(scripted(func(s *core.Survey) {
		observing(s, p, testScope, map[core.FactKey]core.Value{future: core.Name("x"), core.FactLabels: envProd})
		s.MarkCovered(testScope)
	}))
	w.runs(scripted(func(s *core.Survey) { observing(s, p, testScope, nil); s.MarkCovered(testScope) }))
	got := w.currentRows(p)
	if _, open := got[future]; !open {
		t.Error("a fact this version does not know must stay current")
	}
	if _, open := got[core.FactLabels]; open {
		t.Error("the known fact must be closed")
	}
}

// register spec "Removing the estate label returns the parcel to the
// commons".
func TestRemovedEstateLabelReturnsToCommons(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", core.Labels{"estate": "payments"}))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	p := core.ParcelSubject(mustID(t, pName))
	if e := w.parcelsByID()[p.Parcel()].Estate; e != "payments" {
		t.Fatalf("estate %s, want payments induced", e)
	}
	w.setResources(res(t, pName, "us-central1", nil))
	w.survey()
	if _, ok, err := w.svc.Record(w.ctx, p, core.FactMembership); ok || err != nil {
		t.Errorf("membership record present %v, err %v; want none", ok, err)
	}
	if e := w.parcelsByID()[p.Parcel()].Estate; e != core.Commons {
		t.Errorf("estate %s, want the commons", e)
	}
	if f := w.mustCurrent(conformanceID(p, "parcel-assigned")); f.State != core.StateOpen {
		t.Errorf("parcel-assigned is %s, want open", f.State)
	}
}

// register spec "Removing the environment label falls back to the estate".
func TestRemovedEnvironmentLabelFallsBack(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", core.Labels{"environment": "dev"}))
	id := mustID(t, pName)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetEnvironment(w.ctx, core.EstateSubject("payments"), "prod"))
	w.must(w.svc.AssignParcel(w.ctx, id, "payments"))
	if e := w.parcelsByID()[id].Environment; e != "dev" {
		t.Fatalf("environment %s, want dev induced", e)
	}
	w.setResources(res(t, pName, "us-central1", nil))
	w.survey()
	if e := w.parcelsByID()[id].Environment; e != "prod" {
		t.Errorf("environment %s, want the estate's prod", e)
	}
	fs, err := w.svc.Findings(w.ctx, core.FindingFilter{IncludeResolved: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		if f.ID == conformanceID(core.ParcelSubject(id), "environment-set") {
			t.Errorf("unexpected finding %+v", f)
		}
	}
}

// register spec "A pin outlives the label".
func TestPinOutlivesTheLabel(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", core.Labels{"estate": "billing"}))
	p := core.ParcelSubject(mustID(t, pName))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.DeclareEstate(w.ctx, "billing"))
	w.must(w.svc.AssignParcel(w.ctx, p.Parcel(), "payments"))
	drift := classificationID(p, core.FactMembership)
	w.mustCurrent(drift)

	w.setResources(res(t, pName, "us-central1", nil))
	w.survey()
	rec, ok, err := w.svc.Record(w.ctx, p, core.FactMembership)
	if err != nil || !ok || rec.Value != "payments" || !rec.Pinned() {
		t.Errorf("record %+v (present %v, err %v), want payments, adjudicated", rec, ok, err)
	}
	out, err := w.svc.Reconcile(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if f, ok := out.Finding(drift); ok {
		t.Errorf("drift finding remains: %+v", f)
	}
}

// register spec "An uncovered survey changes nothing".
func TestUncoveredSurveyKeepsInduction(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", core.Labels{"estate": "payments"}))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.fake.Scopes["projects/p"] = fake.ScopeContent{Fail: true}
	w.survey()
	rec, ok, err := w.svc.Record(w.ctx, core.ParcelSubject(mustID(t, pName)), core.FactMembership)
	if err != nil || !ok || rec.Value != "payments" || rec.Provenance != core.ProvenanceInducedFromLabels {
		t.Errorf("record %+v (present %v, err %v), want payments, induced", rec, ok, err)
	}
}
