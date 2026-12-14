package core

// Rule is a conformance rule (S2.8): a stable name, a selector decided from
// the register and parcel identity, and a predicate over registered and
// surveyed facts read through the recording Facts view (design D6). Rules
// are Go code, supplied to the engine as input and immutable at run time
// (E4.5).
type Rule interface {
	Name() string
	AppliesTo(s Subject, v RegisterView) bool
	Evaluate(s Subject, f *Facts) Verdict
}

// VerdictStatus is a predicate's own judgement, before the engine applies
// unobservability and waivers.
type VerdictStatus string

const (
	VerdictPass VerdictStatus = "pass"
	VerdictFail VerdictStatus = "fail"
	// VerdictNotApplicable lets an aggregate predicate report that the
	// population it compares is empty (e.g. fewer than two regional
	// members), which the register alone cannot decide.
	VerdictNotApplicable VerdictStatus = "not-applicable"
)

// Verdict is a predicate's result; a failure carries the rule's expectation
// (the register claim) and what was found (the observed claim).
type Verdict struct {
	Status   VerdictStatus
	Expected string
	Observed string
}

func Pass() Verdict          { return Verdict{Status: VerdictPass} }
func NotApplicable() Verdict { return Verdict{Status: VerdictNotApplicable} }
func Fail(expected, observed string) Verdict {
	return Verdict{Status: VerdictFail, Expected: expected, Observed: observed}
}

// Result is the multi-valued outcome of evaluating a rule against a subject
// (S2.8).
type Result string

const (
	ResultNotApplicable Result = "not-applicable"
	ResultPass          Result = "pass"
	ResultFail          Result = "fail"
	ResultWaived        Result = "waived"
	ResultUnknown       Result = "unknown"
)

// Evaluation is one (rule, subject) result with the evidence it consulted.
type Evaluation struct {
	Rule        string
	Subject     Subject
	Result      Result
	Expected    string
	Observed    string
	Evidence    Evidence
	Fingerprint Fingerprint
}

// Evaluator evaluates rules against subjects over one picture of ground
// truth: the register, the currently valid fact rows, the supplier table,
// and the latest survey's coverage.
type Evaluator struct {
	view      RegisterView
	observed  observedFacts
	suppliers Suppliers
	coverage  map[Scope]CoverageStatus
}

// NewEvaluator prepares an evaluator over the given ground truth.
func NewEvaluator(view RegisterView, rows []FactRow, suppliers Suppliers, coverage map[Scope]CoverageStatus) *Evaluator {
	return &Evaluator{view: view, observed: indexFacts(rows), suppliers: suppliers, coverage: coverage}
}

// Evaluate runs one rule for one subject. Not-applicable comes from the
// selector (or an aggregate predicate's empty population); a predicate that
// read an unobservable fact is unknown whatever it concluded, never fail
// (E6.5); a failure is waived when waived reports that an effective waiver
// covers the evaluation's fingerprint. waived may be nil.
func (ev *Evaluator) Evaluate(r Rule, s Subject, waived func(Fingerprint) bool) Evaluation {
	out := Evaluation{Rule: r.Name(), Subject: s}
	if !r.AppliesTo(s, ev.view) {
		out.Result = ResultNotApplicable
		return out
	}
	f := &Facts{view: ev.view, observed: ev.observed, suppliers: ev.suppliers, coverage: ev.coverage}
	v := r.Evaluate(s, f)
	out.Evidence = f.Evidence()
	out.Fingerprint = out.Evidence.Fingerprint()
	switch {
	case f.unobservable:
		out.Result = ResultUnknown
	case v.Status == VerdictNotApplicable:
		out.Result = ResultNotApplicable
	case v.Status == VerdictPass:
		out.Result = ResultPass
	default:
		out.Expected, out.Observed = v.Expected, v.Observed
		out.Result = ResultFail
		if waived != nil && waived(out.Fingerprint) {
			out.Result = ResultWaived
		}
	}
	return out
}
