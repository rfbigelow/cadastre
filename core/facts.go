package core

import (
	"encoding/json"
	"slices"
	"strings"
)

// Suppliers is the fact-supplier table (design D6): which sources supply
// each surveyed fact key. A fact key with no supplier can never be observed,
// so a rule reading it evaluates to unknown (E3.4).
type Suppliers map[FactKey][]Source

// StarterSuppliers maps the starter vocabulary (S2.19) to the given sources.
// The composition root passes CAI; tests pass the fake.
func StarterSuppliers(sources ...Source) Suppliers {
	s := make(Suppliers)
	for _, k := range []FactKey{FactExistence, FactAssetType, FactLocation, FactName, FactDisplayName, FactKeyType, FactLabels, FactPartOf} {
		s[k] = append([]Source(nil), sources...)
	}
	return s
}

// supplies reports whether src supplies key.
func (s Suppliers) supplies(src Source, key FactKey) bool {
	return slices.Contains(s[key], src)
}

// observes reports whether some supplier of key has surveyed the scope a
// parcel was observed in. The source that observed the parcel surveyed
// that scope by definition; any other supplier must have covered the same
// scope name in the latest survey. This is the one place "covered" is
// decided for surveyed-fact reads.
func (s Suppliers) observes(key FactKey, scope Scope, coverage map[Scope]CoverageStatus) bool {
	for _, src := range s[key] {
		if src == scope.Source || coverage[Scope{Source: src, Name: scope.Name}] == Covered {
			return true
		}
	}
	return false
}

// observedFacts indexes the currently valid fact rows by subject and key.
type observedFacts struct {
	rows  map[ParcelIdentity]map[FactKey]FactRow
	scope map[ParcelIdentity]Scope
}

func indexFacts(rows []FactRow) observedFacts {
	o := observedFacts{
		rows:  make(map[ParcelIdentity]map[FactKey]FactRow),
		scope: make(map[ParcelIdentity]Scope),
	}
	for _, r := range rows {
		if o.rows[r.Subject] == nil {
			o.rows[r.Subject] = make(map[FactKey]FactRow)
		}
		o.rows[r.Subject][r.Key] = r
		if r.Key == FactExistence {
			o.scope[r.Subject] = r.Scope
		}
	}
	return o
}

// Facts is the recording view a rule's predicate reads through (design D6).
// Every read is recorded as an evidence tuple, so rules never declare their
// inputs; a read of an unobservable fact marks the evaluation unknown.
type Facts struct {
	view         RegisterView
	observed     observedFacts
	suppliers    Suppliers
	coverage     map[Scope]CoverageStatus
	tuples       []EvidenceTuple // everything read, and every summary
	basis        []EvidenceTuple // what the fingerprint digests: tuples not covered by a summary
	summarizing  int             // depth of Summarize calls in progress
	unobservable bool
}

func (f *Facts) record(s Subject, fact string, state ReadState, value string) {
	t := EvidenceTuple{Subject: s, Fact: fact, State: state, Value: value}
	f.tuples = append(f.tuples, t)
	if f.summarizing == 0 {
		f.basis = append(f.basis, t)
	}
	if state == ReadUnobservable {
		f.unobservable = true
	}
}

// Membership reads a parcel's effective estate.
func (f *Facts) Membership(p ParcelIdentity) EstateName {
	e := f.view.Membership(p)
	f.record(ParcelSubject(p), registeredEvidenceFact(FactMembership), ReadPresent, e.Canonical())
	return e
}

// Environment reads a subject's effective environment.
func (f *Facts) Environment(s Subject) Environment {
	env := f.view.Environment(s)
	f.record(s, registeredEvidenceFact(FactEnvironment), ReadPresent, env.Canonical())
	return env
}

// Title reads a subject's effective title.
func (f *Facts) Title(s Subject) Title {
	t := f.view.Title(s)
	f.record(s, registeredEvidenceFact(FactTitle), ReadPresent, t.Canonical())
	return t
}

// Members reads the existing parcels of an estate; the member set itself is
// evidence, so a membership change alters the fingerprint.
func (f *Facts) Members(e EstateName) []ParcelIdentity {
	ms := f.view.Members(e)
	names := make([]string, len(ms))
	for i, m := range ms {
		names[i] = m.String()
	}
	f.record(EstateSubject(e), evidenceFactMembers, ReadPresent, strings.Join(names, ","))
	return ms
}

// Surveyed reads a currently valid surveyed fact of a parcel in canonical
// form, distinguishing observed absence from unobservability.
func (f *Facts) Surveyed(p ParcelIdentity, key FactKey) (string, ReadState) {
	value, state := f.read(p, key)
	f.record(ParcelSubject(p), observedEvidenceFact(key), state, value)
	return value, state
}

func (f *Facts) read(p ParcelIdentity, key FactKey) (string, ReadState) {
	if row, ok := f.observed.rows[p][key]; ok {
		return row.Canonical, ReadPresent
	}
	scope, seen := f.observed.scope[p]
	if seen && f.suppliers.observes(key, scope, f.coverage) {
		return "", ReadAbsent
	}
	return "", ReadUnobservable
}

// Location reads a parcel's observed location.
func (f *Facts) Location(p ParcelIdentity) (Location, ReadState) {
	v, st := f.Surveyed(p, FactLocation)
	return Location(v), st
}

// Label reads one label of a parcel. It is recorded per key, so a change to
// an unrelated label leaves the evidence unchanged (design D6).
func (f *Facts) Label(p ParcelIdentity, key string) (string, ReadState) {
	raw, state := f.read(p, FactLabels)
	value := ""
	if state == ReadPresent {
		var m map[string]string
		_ = json.Unmarshal([]byte(raw), &m)
		if v, ok := m[key]; ok {
			value = v
		} else {
			state = ReadAbsent
		}
	}
	f.record(ParcelSubject(p), labelEvidenceFact(key), state, value)
	return value, state
}

// Summarize runs read and records the values it returns, as a set, as one
// evidence tuple about s. In the fingerprint that tuple stands in for every
// read made while read ran, so a decision holds while the set is unchanged.
// The reads themselves are still recorded as evidence, and an unobservable
// one still makes the evaluation unknown (E6.5). The set must determine the
// rule's verdict as far as those reads affect it: a change it does not show
// never reopens a decision (stable-aggregate-waivers D1, D3).
//
// The set is returned sorted and without duplicates.
func (f *Facts) Summarize(s Subject, name string, read func() []string) []string {
	f.summarizing++
	values := read()
	f.summarizing--

	set := append([]string{}, values...) // never nil, so it encodes as []
	slices.Sort(set)
	set = slices.Compact(set)
	encoded, _ := json.Marshal(set) // a []string always encodes
	f.record(s, summaryEvidenceFact(name), ReadPresent, string(encoded))
	return set
}

// Evidence returns the normalized set of everything read so far.
func (f *Facts) Evidence() Evidence { return NewEvidence(f.tuples...) }

// Fingerprint digests what was read so far, with each summary standing in
// for the reads it covers.
func (f *Facts) Fingerprint() Fingerprint { return NewEvidence(f.basis...).Fingerprint() }
