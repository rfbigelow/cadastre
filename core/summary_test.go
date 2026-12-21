package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// summaryRule is a test aggregate that always fails. It summarizes a set of
// values while reading its estate's members and the fact key of each, and
// reads the estate's environment outside the summary.
type summaryRule struct {
	values []string
	key    core.FactKey
	nested bool
}

func (summaryRule) Name() string { return "test-summary" }
func (summaryRule) AppliesTo(s core.Subject, v core.RegisterView) bool {
	return s.IsEstate() && v.Declared(s.Estate())
}
func (r summaryRule) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	f.Environment(s)
	f.Summarize(s, "outer", func() []string {
		for _, m := range f.Members(s.Estate()) {
			f.Surveyed(m, r.key)
		}
		if r.nested {
			f.Summarize(s, "inner", func() []string { return []string{"x"} })
		}
		return r.values
	})
	return core.Fail("nothing", "something")
}

var paymentsEstate = core.EstateSubject("payments")

func evaluateSummary(t *testing.T, r summaryRule, view stubView, rows []core.FactRow) core.Evaluation {
	t.Helper()
	if r.key == "" {
		r.key = core.FactLocation
	}
	return core.NewEvaluator(view, rows, fakeSuppliers, nil).Evaluate(r, paymentsEstate, nil)
}

func summaryRows(t *testing.T, p, q string) []core.FactRow {
	return concat(parcelRows(t, pName, p, nil), parcelRows(t, qName, q, nil))
}

func tupleValues(e core.Evaluation, fact string) []string {
	var out []string
	for _, tu := range e.Evidence {
		if tu.Fact == fact {
			out = append(out, tu.Value)
		}
	}
	return out
}

// conformance-rules spec "A summary ignores order and repetition".
func TestSummaryIgnoresOrderAndRepetition(t *testing.T) {
	rows := summaryRows(t, "us-central1", "us-west1")
	first := evaluateSummary(t, summaryRule{values: []string{"b", "a"}}, twoMemberView(t), rows)
	second := evaluateSummary(t, summaryRule{values: []string{"a", "b", "a"}}, twoMemberView(t), rows)
	if first.Fingerprint != second.Fingerprint {
		t.Error("order and repetition must not change the fingerprint")
	}
	if got := tupleValues(second, "summary/outer"); len(got) != 1 || got[0] != `["a","b"]` {
		t.Errorf("recorded summary %q, want the sorted set", got)
	}
	// Values are kept distinct even when they contain a separator.
	joined := evaluateSummary(t, summaryRule{values: []string{"a,b"}}, twoMemberView(t), rows)
	if joined.Fingerprint == first.Fingerprint {
		t.Error(`the sets {"a,b"} and {"a","b"} must differ`)
	}
}

// conformance-rules spec "Reads outside a summary still count": the summary
// hides a changed member location, but not a changed environment.
func TestReadsOutsideSummaryStillCount(t *testing.T) {
	r := summaryRule{values: []string{"a"}}
	view := twoMemberView(t)
	before := evaluateSummary(t, r, view, summaryRows(t, "us-central1", "us-west1"))

	moved := evaluateSummary(t, r, view, summaryRows(t, "us-central1", "us-east1"))
	if moved.Fingerprint != before.Fingerprint {
		t.Error("a summarized read must not change the fingerprint by itself")
	}
	if moved.Evidence.Fingerprint() == before.Evidence.Fingerprint() {
		t.Error("the evidence must still record the summarized read")
	}

	view.env = map[core.Subject]core.Environment{paymentsEstate: "prod"}
	reclassified := evaluateSummary(t, r, view, summaryRows(t, "us-central1", "us-west1"))
	if reclassified.Fingerprint == before.Fingerprint {
		t.Error("a read outside the summary must change the fingerprint")
	}
}

// conformance-rules spec "Rules without a summary are unaffected".
func TestRulesWithoutSummaryDigestAllEvidence(t *testing.T) {
	rows := summaryRows(t, "us-central1", "us-west1")
	ev := core.NewEvaluator(twoMemberView(t), rows, fakeSuppliers, nil)
	for _, c := range []struct {
		rule core.Rule
		subj core.Subject
	}{
		{sameLocationRule{}, paymentsEstate},
		{assignedRule{}, core.ParcelSubject(mustID(t, pName))},
		{ownerLabelRule{}, core.ParcelSubject(mustID(t, pName))},
	} {
		if e := ev.Evaluate(c.rule, c.subj, nil); len(e.Evidence) == 0 || e.Fingerprint != e.Evidence.Fingerprint() {
			t.Errorf("%s: the fingerprint must digest every evidence entry", c.rule.Name())
		}
	}
}

// conformance-rules spec "Unobservable read inside a summary" (result part;
// the engine raises findings only for failures).
func TestUnobservableReadInsideSummaryIsUnknown(t *testing.T) {
	r := summaryRule{values: []string{"a"}, key: "cost"}
	if got := evaluateSummary(t, r, twoMemberView(t), summaryRows(t, "", "")).Result; got != core.ResultUnknown {
		t.Errorf("result %s, want unknown", got)
	}
	out := core.Reconcile(core.Input{
		Facts:     summaryRows(t, "", ""),
		Coverage:  map[core.Scope]core.CoverageStatus{testScope: core.Covered},
		Decisions: seq(declare("payments"), classify(core.ParcelSubject(mustID(t, pName)), core.FactMembership, "payments")),
		Rules:     []core.Rule{r},
		Suppliers: fakeSuppliers,
		Now:       t0,
	})
	if len(out.Findings) != 0 {
		t.Errorf("an unknown result must raise no finding; got %v", out.Findings)
	}
	if got := resultOf(t, out, paymentsEstate, r.Name()); got != core.ResultUnknown {
		t.Errorf("engine result %s, want unknown", got)
	}
}

// Design D1: a nested summary is evidence, but only the outermost summary
// enters the fingerprint.
func TestNestedSummaryIsEvidenceOnly(t *testing.T) {
	rows := summaryRows(t, "us-central1", "us-west1")
	plain := evaluateSummary(t, summaryRule{values: []string{"a"}}, twoMemberView(t), rows)
	nested := evaluateSummary(t, summaryRule{values: []string{"a"}, nested: true}, twoMemberView(t), rows)
	if got := tupleValues(nested, "summary/inner"); len(got) != 1 {
		t.Errorf("the nested summary must be evidence; got %q", got)
	}
	if nested.Fingerprint != plain.Fingerprint {
		t.Error("a nested summary must not enter the fingerprint")
	}
}
