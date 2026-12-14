package core_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/memory"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

// world is a service over the memory store and decision log, with a fake
// estate and a controllable clock.
type world struct {
	t     *testing.T
	ctx   context.Context
	store *memory.Store
	log   *memory.DecisionLog
	svc   *core.Service
	now   time.Time
	fake  *fake.Surveyor
}

func newWorld(t *testing.T, resources ...fake.Resource) *world {
	t.Helper()
	w := &world{t: t, ctx: context.Background(), store: memory.New(), log: memory.NewDecisionLog(), now: t0}
	w.svc = core.NewService(w.store, w.log, rules.Starter(), fakeSuppliers, core.WithClock(func() time.Time { return w.now }))
	w.fake = &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: resources}}}
	w.survey()
	return w
}

// survey runs the fake surveyor an hour after the last step.
func (w *world) survey() {
	w.t.Helper()
	w.now = w.now.Add(time.Hour)
	if _, err := w.svc.RunSurvey(w.ctx, w.now, w.fake); err != nil {
		w.t.Fatal(err)
	}
}

// setResources replaces what the fake estate holds.
func (w *world) setResources(rs ...fake.Resource) {
	w.fake.Scopes["projects/p"] = fake.ScopeContent{Resources: rs}
}

func (w *world) decisions() []core.Decision {
	w.t.Helper()
	ds, err := w.log.All(w.ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	return ds
}

func (w *world) must(d core.Decision, err error) core.Decision {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
	return d
}

// rejects asserts the command failed with want and left the log identical
// (adjudication spec "Rejected command leaves no trace").
func (w *world) rejects(want error, cmd func() (core.Decision, error)) {
	w.t.Helper()
	before := w.decisions()
	_, err := cmd()
	if !errors.Is(err, want) {
		w.t.Errorf("want rejection %v; got %v", want, err)
	}
	if after := w.decisions(); !reflect.DeepEqual(before, after) {
		w.t.Errorf("rejected command changed the log:\nbefore %v\nafter  %v", before, after)
	}
}

func res(t *testing.T, name, loc string, labels core.Labels) fake.Resource {
	return fake.Resource{Identity: mustID(t, name), AssetType: "compute.googleapis.com/Instance", Location: core.NewLocation(loc), Name: "vm", Labels: labels}
}

// estates spec "Duplicate declaration rejected".
func TestDuplicateDeclarationRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.rejects(core.ErrEstateDeclared, func() (core.Decision, error) { return w.svc.DeclareEstate(w.ctx, "payments") })
	es, err := w.svc.Estates(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 2 || es[1].Name != "payments" {
		t.Errorf("set of estates must be unchanged (commons, payments); got %v", es)
	}
}

// estates spec "Declaring the commons is rejected".
func TestDeclaringCommonsRejected(t *testing.T) {
	w := newWorld(t)
	w.rejects(core.ErrCommonsReserved, func() (core.Decision, error) { return w.svc.DeclareEstate(w.ctx, "commons") })
	w.rejects(core.ErrInvalidEstateName, func() (core.Decision, error) { return w.svc.DeclareEstate(w.ctx, "  ") })
}

// estates spec "Assignment to an undeclared estate is rejected".
func TestAssignmentToUndeclaredEstateRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := mustID(t, pName)
	w.rejects(core.ErrEstateUndeclared, func() (core.Decision, error) { return w.svc.AssignParcel(w.ctx, p, "payments") })
	if _, ok, _ := w.svc.Record(w.ctx, core.ParcelSubject(p), core.FactMembership); ok {
		t.Error("the parcel's membership must be unchanged")
	}
}

// estates spec "Assigning an unknown parcel is rejected", including a
// parcel a covering survey has since observed absent.
func TestAssigningUnknownParcelRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil), res(t, qName, "us-central1", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.rejects(core.ErrUnknownParcel, func() (core.Decision, error) {
		return w.svc.AssignParcel(w.ctx, mustID(t, "//compute.googleapis.com/projects/p/instances/nope"), "payments")
	})
	w.setResources(res(t, pName, "us-central1", nil))
	w.survey() // qName observed absent
	w.rejects(core.ErrUnknownParcel, func() (core.Decision, error) { return w.svc.AssignParcel(w.ctx, mustID(t, qName), "payments") })
	w.rejects(core.ErrUnknownParcel, func() (core.Decision, error) {
		return w.svc.SetTitle(w.ctx, core.ParcelSubject(mustID(t, qName)), core.TitleAutoCreated)
	})
}

// estates spec "Invalid title rejected".
func TestInvalidTitleRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := core.ParcelSubject(mustID(t, pName))
	w.rejects(core.ErrInvalidTitle, func() (core.Decision, error) { return w.svc.SetTitle(w.ctx, p, "mine-ish") })
	w.rejects(core.ErrInvalidTitle, func() (core.Decision, error) { return w.svc.SetTitle(w.ctx, p, core.TitleUnset) })
}

// Setting environment or title on an undeclared estate or the commons is
// rejected; so is an empty environment.
func TestClassifyingUndeclaredEstateRejected(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	w.rejects(core.ErrEstateUndeclared, func() (core.Decision, error) {
		return w.svc.SetEnvironment(w.ctx, core.EstateSubject("payments"), "prod")
	})
	w.rejects(core.ErrCommonsReserved, func() (core.Decision, error) {
		return w.svc.SetTitle(w.ctx, core.EstateSubject(core.Commons), core.TitleAutoCreated)
	})
	w.rejects(core.ErrInvalidEnvironment, func() (core.Decision, error) {
		return w.svc.SetEnvironment(w.ctx, core.ParcelSubject(mustID(t, pName)), " ")
	})
}

// adjudication spec "Classification appears in the log".
func TestClassificationAppearsInLog(t *testing.T) {
	w := newWorld(t, res(t, pName, "us-central1", nil))
	p := mustID(t, pName)
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.now = w.now.Add(time.Minute)
	got := w.must(w.svc.AssignParcel(w.ctx, p, "payments"))
	ds := w.decisions()
	last := ds[len(ds)-1]
	if last != got {
		t.Errorf("returned decision %+v differs from the logged one %+v", got, last)
	}
	if last.Kind != core.DecideClassify || last.Subject != core.ParcelSubject(p) ||
		last.Fact != core.RegisteredRef(core.FactMembership) || last.Value != "payments" || !last.DecidedAt.Equal(w.now) {
		t.Errorf("logged decision = %+v", last)
	}
}

// adjudication spec "Every owner declaration is logged".
func TestEveryOwnerDeclarationIsLogged(t *testing.T) {
	w := newWorld(t)
	before := len(w.decisions())
	pay := core.EstateSubject("payments")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetEnvironment(w.ctx, pay, "prod"))
	w.must(w.svc.SetTitle(w.ctx, pay, core.TitleDeliberatelyMine))
	ds := w.decisions()[before:]
	if len(ds) != 3 {
		t.Fatalf("log grew by %d, want 3", len(ds))
	}
	want := []struct {
		kind  core.DecisionKind
		fact  core.FactRef
		value string
	}{
		{core.DecideDeclareEstate, core.FactRef{}, ""},
		{core.DecideClassify, core.RegisteredRef(core.FactEnvironment), "prod"},
		{core.DecideClassify, core.RegisteredRef(core.FactTitle), "deliberately-mine"},
	}
	for i, d := range ds {
		if d.Subject != pay || d.Kind != want[i].kind || d.Fact != want[i].fact || d.Value != want[i].value || d.DecidedAt.IsZero() {
			t.Errorf("decision %d = %+v, want %+v on payments with a decision time", i, d, want[i])
		}
		if i > 0 && d.Seq <= ds[i-1].Seq {
			t.Error("decisions must be in command order")
		}
	}
}
