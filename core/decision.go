package core

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"
)

// DriftType classifies a finding's divergence (S2.4, S2.5). Projection
// disagreement and existence drift arrive in later changes.
type DriftType string

const (
	DriftConformance    DriftType = "conformance"
	DriftClassification DriftType = "classification"
)

// FindingID is a finding's stable identity: (subject, fact, drift type). It
// persists across reconciliations while the divergence does (S2.9).
type FindingID struct {
	Subject Subject
	Fact    FactRef
	Drift   DriftType
}

// Less orders finding identities by subject, then fact, then drift type.
func (id FindingID) Less(o FindingID) bool {
	if id.Subject != o.Subject {
		return id.Subject.Less(o.Subject)
	}
	if id.Fact != o.Fact {
		return id.Fact.Less(o.Fact)
	}
	return id.Drift < o.Drift
}

func (id FindingID) String() string {
	return id.Subject.String() + " " + id.Fact.String() + " " + string(id.Drift)
}

// Handle is the finding's stable name: the lowercase hex SHA-256 of the
// identity's canonical parts (subject, fact, drift type) joined by the unit
// separator, which cannot occur in names. It depends on identity alone, so it
// survives changes of evidence, fingerprint, and state (S2.9).
func (id FindingID) Handle() string {
	sum := sha256.Sum256([]byte(strings.Join(
		[]string{id.Subject.String(), id.Fact.String(), string(id.Drift)}, "\x1f")))
	return hex.EncodeToString(sum[:])
}

// Fingerprint is the digest of the normalized evidence a finding was raised
// on (S2.11). Decisions are bound to the fingerprint the owner saw.
type Fingerprint string

// Outcome is how the owner adjudicated a finding (S2.10).
type Outcome string

const (
	OutcomeAcceptReality Outcome = "accept-reality"
	OutcomeAcceptModel   Outcome = "accept-model"
	OutcomeWaive         Outcome = "waive"
)

// Valid reports whether o is one of the three outcomes.
func (o Outcome) Valid() bool {
	switch o {
	case OutcomeAcceptReality, OutcomeAcceptModel, OutcomeWaive:
		return true
	}
	return false
}

// DecisionKind distinguishes the decisions in the single decision stream
// (design D3).
type DecisionKind string

const (
	// DecideDeclareEstate brings an estate into existence.
	DecideDeclareEstate DecisionKind = "declare-estate"
	// DecideClassify records a registered fact (membership, environment,
	// title) for a subject: assign, set environment, set title, and
	// accept-reality all take this form.
	DecideClassify DecisionKind = "classify"
	// DecideAdjudicate records the owner's outcome for a finding.
	DecideAdjudicate DecisionKind = "adjudicate"
)

// Decision is one entry in the append-only decision log: the third source of
// truth beside observations and rules (S2.10, E6.3). Which fields are set
// depends on the kind:
//
//   - declare-estate: Subject (the estate).
//   - classify: Subject, Fact (a registered fact), Value (canonical);
//     Outcome and Fingerprint too when it records an accept-reality.
//   - adjudicate: Subject, Fact, Drift (the finding identity), Fingerprint,
//     Outcome, Reason, and for a waiver an optional Expiry.
//
// Seq is assigned by the log on append. A zero Expiry means none.
type Decision struct {
	Seq         int64
	DecidedAt   time.Time
	Kind        DecisionKind
	Subject     Subject
	Fact        FactRef
	Value       string
	Drift       DriftType
	Fingerprint Fingerprint
	Outcome     Outcome
	Reason      string
	Expiry      time.Time
}

// HasExpiry reports whether the decision (a waiver) carries an expiry.
func (d Decision) HasExpiry() bool { return !d.Expiry.IsZero() }

// Finding returns the finding identity an adjudication addresses.
func (d Decision) Finding() FindingID {
	return FindingID{Subject: d.Subject, Fact: d.Fact, Drift: d.Drift}
}

// DecisionKey groups decisions that supersede one another: the finding
// identity for adjudications, (subject, fact) for classifications, and the
// estate for declarations (design D3).
type DecisionKey struct {
	Kind    DecisionKind
	Subject Subject
	Fact    FactRef
	Drift   DriftType
}

// Key returns the decision's supersession key.
func (d Decision) Key() DecisionKey {
	switch d.Kind {
	case DecideAdjudicate:
		return DecisionKey{Kind: d.Kind, Subject: d.Subject, Fact: d.Fact, Drift: d.Drift}
	case DecideClassify:
		return DecisionKey{Kind: d.Kind, Subject: d.Subject, Fact: d.Fact}
	default:
		return DecisionKey{Kind: d.Kind, Subject: d.Subject}
	}
}

// InSequence returns a copy of the log sorted by Seq, so that consumers that
// let later decisions win do not depend on the order a DecisionLog returns
// them in (E6.4).
func InSequence(log []Decision) []Decision {
	out := append([]Decision(nil), log...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// Superseded reports, for a log in sequence order, which decisions a later
// decision on the same key supersedes. Supersession is derived from order;
// nothing in the log is ever changed (E6.3).
func Superseded(log []Decision) map[int64]bool {
	latest := make(map[DecisionKey]int64, len(log))
	for _, d := range log {
		latest[d.Key()] = d.Seq
	}
	out := make(map[int64]bool)
	for _, d := range log {
		if latest[d.Key()] != d.Seq {
			out[d.Seq] = true
		}
	}
	return out
}

// Effective returns the latest decision per key for a log in sequence order.
func Effective(log []Decision) map[DecisionKey]Decision {
	out := make(map[DecisionKey]Decision, len(log))
	for _, d := range log {
		out[d.Key()] = d
	}
	return out
}
