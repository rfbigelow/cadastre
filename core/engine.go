package core

import (
	"sort"
	"time"
)

// Input is everything reconciliation reads (design D5): the currently valid
// fact rows, the latest survey's coverage, the decision log in sequence
// order, the rule set, the fact-supplier table, and the moment of asking
// (for waiver expiry). Nothing else is consulted.
type Input struct {
	Facts     []FactRow
	Coverage  map[Scope]CoverageStatus
	Decisions []Decision
	Rules     []Rule
	Suppliers Suppliers
	Now       time.Time
}

// Output is what reconciliation derives: the register, the findings in
// identity order, and every (subject, rule) evaluation (kept for scoring).
type Output struct {
	Register    *Register
	Findings    []Finding
	Evaluations []Evaluation
}

// Finding returns the finding with the given identity, if reconciliation
// produced it.
func (o Output) Finding(id FindingID) (Finding, bool) {
	i := sort.Search(len(o.Findings), func(i int) bool { return !o.Findings[i].ID.Less(id) })
	if i < len(o.Findings) && o.Findings[i].ID == id {
		return o.Findings[i], true
	}
	return Finding{}, false
}

// Reconcile is the pure reconciliation engine (S2.3): a deterministic,
// side-effect-free function from ground truth and rules to the register and
// findings. Subjects, rules, and findings are sorted, so output does not
// depend on input order; decisions apply in sequence order (E6.4, S6.1).
func Reconcile(in Input) Output {
	decisions := InSequence(in.Decisions)
	reg := ResolveRegister(in.Facts, decisions)

	adjudications := make(map[FindingID]Decision)
	for _, d := range decisions {
		if d.Kind == DecideAdjudicate {
			adjudications[d.Finding()] = d
		}
	}
	effective := func(id FindingID) *Decision {
		if d, ok := adjudications[id]; ok {
			return &d
		}
		return nil
	}

	subjects := []Subject{EstateSubject(Commons)}
	for _, e := range reg.Estates() {
		subjects = append(subjects, EstateSubject(e))
	}
	for _, p := range reg.Parcels() {
		subjects = append(subjects, ParcelSubject(p))
	}
	sort.Slice(subjects, func(i, j int) bool { return subjects[i].Less(subjects[j]) })

	rules := append([]Rule(nil), in.Rules...)
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Name() < rules[j].Name() })

	var out Output
	out.Register = reg
	ev := NewEvaluator(reg, in.Facts, in.Suppliers, in.Coverage)

	// Conformance drift (S2.4): one finding per failing (rule, subject). A
	// waived failure is still a finding, resolved by its waiver, so the
	// owner can see what was waived; it never needs attention.
	for _, s := range subjects {
		for _, r := range rules {
			id := FindingID{Subject: s, Fact: RuleRef(r.Name()), Drift: DriftConformance}
			d := effective(id)
			waived := func(fp Fingerprint) bool {
				return d != nil && d.Outcome == OutcomeWaive && resolves(*d, fp, in.Now)
			}
			e := ev.Evaluate(r, s, waived)
			out.Evaluations = append(out.Evaluations, e)
			if e.Result != ResultFail && e.Result != ResultWaived {
				continue
			}
			out.Findings = append(out.Findings, Finding{
				ID:            id,
				RegisterClaim: e.Expected,
				ObservedClaim: e.Observed,
				Evidence:      e.Evidence,
				Fingerprint:   e.Fingerprint,
				State:         deriveState(e.Fingerprint, d, in.Now),
				Decision:      d,
			})
		}
	}

	// Classification drift on pinned records (S2.5 pinned case, E6.6): the
	// pin stands and a disagreeing induction raises a finding instead.
	for _, rec := range reg.Records() {
		if !rec.Pinned() {
			continue
		}
		ind, ok := reg.Induction(rec.Subject, rec.Fact)
		if !ok || ind.Value == rec.Value {
			continue
		}
		id := FindingID{Subject: rec.Subject, Fact: RegisteredRef(rec.Fact), Drift: DriftClassification}
		evidence := NewEvidence(
			EvidenceTuple{Subject: rec.Subject, Fact: registeredEvidenceFact(rec.Fact), State: ReadPresent, Value: rec.Value},
			EvidenceTuple{Subject: rec.Subject, Fact: labelEvidenceFact(ind.LabelKey), State: ReadPresent, Value: ind.Value},
		)
		fp := evidence.Fingerprint()
		d := effective(id)
		out.Findings = append(out.Findings, Finding{
			ID:            id,
			RegisterClaim: rec.Value,
			ObservedClaim: ind.Value,
			Evidence:      evidence,
			Fingerprint:   fp,
			State:         deriveState(fp, d, in.Now),
			Decision:      d,
		})
	}

	sort.Slice(out.Findings, func(i, j int) bool { return out.Findings[i].ID.Less(out.Findings[j].ID) })
	return out
}
