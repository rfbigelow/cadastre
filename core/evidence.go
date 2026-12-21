package core

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

// ReadState says what a read of a fact found: a value, an observed absence
// (a covering source saw the subject without it), or nothing observable (no
// supplier, or no supplier ever covered the scope). The last is never
// conflated with the second (E6.5).
type ReadState string

const (
	ReadPresent      ReadState = "present"
	ReadAbsent       ReadState = "absent"
	ReadUnobservable ReadState = "unobservable"
)

// EvidenceTuple is one fact an evaluation consulted: (subject, fact,
// normalized value), with the read's state. Fact names are namespaced so
// registered and surveyed facts never collide (design D2): "register/<fact>"
// or "observed/<key>", with labels read per key as "observed/labels/<key>".
// A value a rule derived from its reads is "summary/<name>".
type EvidenceTuple struct {
	Subject Subject
	Fact    string
	State   ReadState
	Value   string
}

func (e EvidenceTuple) less(o EvidenceTuple) bool {
	if e.Subject != o.Subject {
		return e.Subject.Less(o.Subject)
	}
	if e.Fact != o.Fact {
		return e.Fact < o.Fact
	}
	if e.State != o.State {
		return e.State < o.State
	}
	return e.Value < o.Value
}

// Evidence is the normalized set of tuples an evaluation read: sorted and
// without duplicates, so it is independent of read order. A finding's
// fingerprint is not always the digest of its evidence: where the rule
// summarized reads, only the summary is digested. Use Finding.Fingerprint.
type Evidence []EvidenceTuple

// NewEvidence normalizes tuples into an evidence set.
func NewEvidence(tuples ...EvidenceTuple) Evidence {
	out := append(Evidence(nil), tuples...)
	sort.Slice(out, func(i, j int) bool { return out[i].less(out[j]) })
	dedup := out[:0]
	for i, t := range out {
		if i > 0 && t == out[i-1] {
			continue
		}
		dedup = append(dedup, t)
	}
	return dedup
}

// Fingerprint is SHA-256 over the sorted canonical tuples (design D7). The
// fields are unit-separated so no two distinct sets digest the same input.
func (e Evidence) Fingerprint() Fingerprint {
	h := sha256.New()
	for _, t := range NewEvidence(e...) {
		h.Write([]byte(strings.Join([]string{t.Subject.String(), t.Fact, string(t.State), t.Value}, "\x1f")))
		h.Write([]byte{'\x1e'})
	}
	return Fingerprint(hex.EncodeToString(h.Sum(nil)))
}

func registeredEvidenceFact(f RegisteredFact) string { return "register/" + string(f) }
func observedEvidenceFact(k FactKey) string          { return "observed/" + string(k) }
func summaryEvidenceFact(name string) string         { return "summary/" + name }
func labelEvidenceFact(key string) string            { return "observed/labels/" + key }

const evidenceFactMembers = "register/members"
