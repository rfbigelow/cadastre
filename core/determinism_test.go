package core_test

import (
	"context"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/memory"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

func sameOutput(t *testing.T, label string, a, b core.Output) {
	t.Helper()
	if !reflect.DeepEqual(a.Register.Records(), b.Register.Records()) {
		t.Errorf("%s: registers differ:\n%v\n%v", label, a.Register.Records(), b.Register.Records())
	}
	if !reflect.DeepEqual(a.Findings, b.Findings) {
		t.Errorf("%s: findings differ:\n%v\n%v", label, a.Findings, b.Findings)
	}
	if !reflect.DeepEqual(a.Evaluations, b.Evaluations) {
		t.Errorf("%s: evaluations differ", label)
	}
}

// reconciliation spec "Same inputs, same outputs": observation and rule
// order do not change the register or findings.
func TestSameInputsSameOutputs(t *testing.T) {
	a := core.ParcelSubject(mustID(t, pName))
	rows := concat(
		parcelRows(t, pName, "us-central1", core.Labels{"estate": "billing", "environment": "dev"}),
		parcelRows(t, qName, "us-west1", core.Labels{"estate": "payments"}),
		parcelRows(t, "//compute.googleapis.com/projects/p/instances/c", "global", nil),
	)
	log := seq(declare("payments"), declare("billing"),
		classify(a, core.FactMembership, "payments"),
		classify(core.EstateSubject("payments"), core.FactEnvironment, "prod"))
	in := core.Input{
		Facts:     rows,
		Coverage:  map[core.Scope]core.CoverageStatus{testScope: core.Covered},
		Decisions: log,
		Rules:     rules.Starter(),
		Suppliers: fakeSuppliers,
		Now:       t0,
	}
	want := core.Reconcile(in)
	if len(want.Findings) == 0 {
		t.Fatal("fixture must produce findings to compare")
	}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 20; i++ {
		shuffled := in
		shuffled.Facts = append([]core.FactRow(nil), rows...)
		rng.Shuffle(len(shuffled.Facts), func(i, j int) { shuffled.Facts[i], shuffled.Facts[j] = shuffled.Facts[j], shuffled.Facts[i] })
		shuffled.Rules = append([]core.Rule(nil), in.Rules...)
		rng.Shuffle(len(shuffled.Rules), func(i, j int) { shuffled.Rules[i], shuffled.Rules[j] = shuffled.Rules[j], shuffled.Rules[i] })
		sameOutput(t, "shuffled", want, core.Reconcile(shuffled))
	}
}

// step is one scripted event: a survey of the fake estate, or a decision.
type step struct {
	survey   *fake.Surveyor
	decision *core.Decision
}

func groundTruthInput(t *testing.T, st *memory.Store, log *memory.DecisionLog, now time.Time) core.Input {
	t.Helper()
	ctx := context.Background()
	rows, err := st.CurrentFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := st.LatestSurvey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var cov map[core.Scope]core.CoverageStatus
	if meta != nil {
		cov = meta.Coverage
	}
	ds, err := log.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return core.Input{Facts: rows, Coverage: cov, Decisions: ds, Rules: rules.Starter(), Suppliers: fakeSuppliers, Now: now}
}

func apply(t *testing.T, svc *core.Service, log *memory.DecisionLog, s step, at time.Time) {
	t.Helper()
	ctx := context.Background()
	if s.survey != nil {
		if _, err := svc.RunSurvey(ctx, at, s.survey); err != nil {
			t.Fatal(err)
		}
	}
	if s.decision != nil {
		d := *s.decision
		d.DecidedAt = at
		if _, err := log.Append(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
}

// reconciliation spec "Continuous computation equals replay" (S6.1):
// reconciling after every step ends where one reconciliation over the
// accumulated ground truth does.
func TestContinuousComputationEqualsReplay(t *testing.T) {
	a, b := mustID(t, pName), mustID(t, qName)
	pa := core.ParcelSubject(a)
	estate := func(labelsA core.Labels, locB string) *fake.Surveyor {
		return &fake.Surveyor{Scopes: map[string]fake.ScopeContent{"projects/p": {Resources: []fake.Resource{
			{Identity: a, Location: core.NewLocation("us-central1"), Labels: labelsA},
			{Identity: b, Location: core.NewLocation(locB)},
		}}}}
	}
	d := func(x core.Decision) *core.Decision { return &x }
	script := []step{
		{survey: estate(nil, "us-central1")},
		{decision: d(declare("payments"))},
		{decision: d(declare("billing"))},
		{decision: d(classify(pa, core.FactMembership, "payments"))},
		{decision: d(classify(core.ParcelSubject(b), core.FactMembership, "payments"))},
		{survey: estate(core.Labels{"estate": "billing"}, "us-west1")},
		{decision: d(classify(core.EstateSubject("payments"), core.FactEnvironment, "prod"))},
		{survey: estate(core.Labels{"estate": "billing", "team": "x"}, "US-WEST1")},
	}
	at := func(i int) time.Time { return t0.Add(time.Duration(i) * time.Hour) }

	// Continuous: reconcile after every step.
	st, log := memory.New(), memory.NewDecisionLog()
	svc := newService(st)
	var continuous core.Output
	for i, s := range script {
		apply(t, svc, log, s, at(i))
		continuous = core.Reconcile(groundTruthInput(t, st, log, at(len(script))))
	}

	// Replay: apply everything, then reconcile once.
	st2, log2 := memory.New(), memory.NewDecisionLog()
	svc2 := newService(st2)
	for i, s := range script {
		apply(t, svc2, log2, s, at(i))
	}
	replay := core.Reconcile(groundTruthInput(t, st2, log2, at(len(script))))

	if len(replay.Findings) == 0 {
		t.Fatal("script must leave findings to compare")
	}
	sameOutput(t, "continuous vs replay", continuous, replay)
}

// Decisions apply in sequence order whatever order the DecisionLog returns
// them in, so reconciliation stays pure for any log implementation (E6.4).
func TestDecisionLogOrderDoesNotMatter(t *testing.T) {
	a := core.ParcelSubject(mustID(t, pName))
	rows := concat(
		parcelRows(t, pName, "us-central1", core.Labels{"estate": "billing"}),
		parcelRows(t, qName, "us-west1", nil),
	)
	// Later decisions on the same key must win: a ends in billing, titled
	// deliberately-mine, with a pin that disagrees with nothing.
	log := seq(declare("payments"), declare("billing"),
		classify(a, core.FactMembership, "payments"),
		classify(a, core.FactTitle, string(core.TitleOrphan)),
		classify(a, core.FactMembership, "billing"),
		classify(a, core.FactTitle, string(core.TitleDeliberatelyMine)))
	in := core.Input{
		Facts:     rows,
		Coverage:  map[core.Scope]core.CoverageStatus{testScope: core.Covered},
		Decisions: log,
		Rules:     rules.Starter(),
		Suppliers: fakeSuppliers,
		Now:       t0,
	}
	want := core.Reconcile(in)
	if got := want.Register.Membership(a.Parcel()); got != "billing" {
		t.Fatalf("membership = %q, want the later decision's billing", got)
	}
	if got := want.Register.Title(a); got != core.TitleDeliberatelyMine {
		t.Fatalf("title = %q, want the later decision's deliberately-mine", got)
	}
	rng := rand.New(rand.NewSource(2))
	for i := 0; i < 20; i++ {
		shuffled := in
		shuffled.Decisions = append([]core.Decision(nil), log...)
		rng.Shuffle(len(shuffled.Decisions), func(i, j int) {
			shuffled.Decisions[i], shuffled.Decisions[j] = shuffled.Decisions[j], shuffled.Decisions[i]
		})
		sameOutput(t, "shuffled decisions", want, core.Reconcile(shuffled))
	}
}
