package core

import (
	"encoding/json"
	"sort"
)

// The label convention projection (design D6 risks): an `estate` label
// naming a declared estate induces membership; an `environment` label
// induces the parcel's environment override.
const (
	LabelEstate      = "estate"
	LabelEnvironment = "environment"
)

type recordKey struct {
	subject Subject
	fact    RegisteredFact
}

// Induction is what a projection asserts for a (subject, registered fact),
// independent of whether a pin overrides it. LabelKey names the label the
// value was read from, the evidence a classification-drift finding rests on.
type Induction struct {
	Subject    Subject
	Fact       RegisteredFact
	Value      string
	Provenance Provenance
	LabelKey   string
}

// Register is the register of title: at most one record per (subject,
// registered fact), resolved from ground truth alone (design D4). It holds
// only asserted records; inherited values and defaults are resolved on read.
type Register struct {
	parcels    []ParcelIdentity
	exists     map[ParcelIdentity]bool
	labels     map[ParcelIdentity]Labels
	partOf     map[ParcelIdentity]ParcelIdentity
	estates    []EstateName
	declared   map[EstateName]bool
	records    map[recordKey]Record
	inductions map[recordKey]Induction
}

// ResolveRegister builds the register from the currently valid fact rows and
// the decision log in sequence order. Per (subject, fact): the effective
// classification decision yields an adjudicated record; else label
// induction yields an induced record; else there is no record. It is a pure
// function of its inputs and insensitive to row order.
func ResolveRegister(rows []FactRow, decisions []Decision) *Register {
	r := &Register{
		exists:     make(map[ParcelIdentity]bool),
		labels:     make(map[ParcelIdentity]Labels),
		partOf:     make(map[ParcelIdentity]ParcelIdentity),
		declared:   make(map[EstateName]bool),
		records:    make(map[recordKey]Record),
		inductions: make(map[recordKey]Induction),
	}
	for _, row := range rows {
		switch row.Key {
		case FactExistence:
			if row.Canonical == Existence(true).Canonical() {
				r.exists[row.Subject] = true
			}
		case FactLabels:
			var m map[string]string
			if err := json.Unmarshal([]byte(row.Canonical), &m); err == nil {
				r.labels[row.Subject] = Labels(m)
			}
		case FactPartOf:
			if whole, err := NewParcelIdentity(row.Canonical); err == nil {
				r.partOf[row.Subject] = whole
			}
		}
	}
	for id := range r.exists {
		r.parcels = append(r.parcels, id)
	}
	sort.Slice(r.parcels, func(i, j int) bool { return r.parcels[i].String() < r.parcels[j].String() })

	decisions = InSequence(decisions)
	for _, d := range decisions {
		if d.Kind == DecideDeclareEstate && d.Subject.IsEstate() && !r.declared[d.Subject.Estate()] {
			r.declared[d.Subject.Estate()] = true
			r.estates = append(r.estates, d.Subject.Estate())
		}
	}
	sort.Slice(r.estates, func(i, j int) bool { return r.estates[i] < r.estates[j] })

	// Induction from the label convention, for existing parcels only:
	// induced records follow current observations.
	for _, id := range r.parcels {
		subj := ParcelSubject(id)
		labels := r.labels[id]
		if v, ok := labels[LabelEstate]; ok {
			if e := NewEstateName(v); r.declared[e] {
				r.inductions[recordKey{subj, FactMembership}] = Induction{
					Subject: subj, Fact: FactMembership, Value: e.Canonical(),
					Provenance: ProvenanceInducedFromLabels, LabelKey: LabelEstate,
				}
			}
		}
		if v, ok := labels[LabelEnvironment]; ok {
			if env := NewEnvironment(v); !env.IsUnset() {
				r.inductions[recordKey{subj, FactEnvironment}] = Induction{
					Subject: subj, Fact: FactEnvironment, Value: env.Canonical(),
					Provenance: ProvenanceInducedFromLabels, LabelKey: LabelEnvironment,
				}
			}
		}
	}
	for k, ind := range r.inductions {
		r.records[k] = Record{Subject: ind.Subject, Fact: ind.Fact, Value: ind.Value, Provenance: ind.Provenance}
	}

	// Adjudicated records: the effective classification per (subject, fact)
	// pins the value, overriding any induction (E6.6).
	for _, d := range decisions {
		if d.Kind != DecideClassify {
			continue
		}
		f, ok := d.Fact.Registered()
		if !ok || !r.applies(d.Subject, f, d.Value) {
			continue
		}
		r.records[recordKey{d.Subject, f}] = Record{
			Subject: d.Subject, Fact: f, Value: d.Value, Provenance: ProvenanceAdjudicated,
		}
	}
	return r
}

// applies guards the register against decisions it cannot honor, so the
// partition stays total (E6.2) whatever the log holds: membership only for
// parcels and only to the commons or a declared estate; estate facts only
// for declared estates.
func (r *Register) applies(s Subject, f RegisteredFact, value string) bool {
	switch {
	case s.IsParcel() && f == FactMembership:
		e := EstateName(value)
		return e == Commons || r.declared[e]
	case s.IsEstate() && f == FactMembership:
		return false
	case s.IsEstate():
		return r.declared[s.Estate()]
	}
	return s.IsParcel()
}

// Admits reports whether a classify decision recording value for (subject,
// fact) would take effect: the register ignores one that would break the
// partition or classify an undeclared estate.
func (r *Register) Admits(s Subject, f RegisteredFact, value string) bool {
	return r.applies(s, f, value)
}

// Record returns the record for (subject, fact), if one exists.
func (r *Register) Record(s Subject, f RegisteredFact) (Record, bool) {
	rec, ok := r.records[recordKey{s, f}]
	return rec, ok
}

// Records lists every record in (subject, fact) order.
func (r *Register) Records() []Record {
	out := make([]Record, 0, len(r.records))
	for _, rec := range r.records {
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Subject != out[j].Subject {
			return out[i].Subject.Less(out[j].Subject)
		}
		return out[i].Fact < out[j].Fact
	})
	return out
}

// Induction returns what the label projection asserts for (subject, fact),
// whether or not a pin overrides it.
func (r *Register) Induction(s Subject, f RegisteredFact) (Induction, bool) {
	ind, ok := r.inductions[recordKey{s, f}]
	return ind, ok
}

// Labels returns the parcel's currently observed labels (nil if none).
func (r *Register) Labels(p ParcelIdentity) Labels { return r.labels[p] }

// whole returns the parcel p follows: the one it is observed as part of, if
// that exists and p has no membership record of its own
// (inherited-classification D2).
func (r *Register) whole(p ParcelIdentity) (ParcelIdentity, bool) {
	if _, ok := r.Record(ParcelSubject(p), FactMembership); ok {
		return ParcelIdentity{}, false
	}
	w, ok := r.partOf[p]
	return w, ok && r.exists[w]
}

// effective resolves a fact to the subject's own record, else to what a
// parcel inherits: from the parcel it follows, then from the estate. Only
// records are consulted, so following goes one level and cannot loop (D4).
func (r *Register) effective(s Subject, f RegisteredFact) (string, bool) {
	if rec, ok := r.Record(s, f); ok || !s.IsParcel() {
		return rec.Value, ok
	}
	if w, ok := r.whole(s.Parcel()); ok {
		s = ParcelSubject(w)
		if rec, ok := r.Record(s, f); ok {
			return rec.Value, true
		}
	}
	if f == FactMembership {
		return "", false
	}
	estate := Commons
	if rec, ok := r.Record(s, FactMembership); ok {
		estate = EstateName(rec.Value)
	}
	rec, ok := r.Record(EstateSubject(estate), f)
	return rec.Value, ok
}

// Membership is the parcel's effective estate: its record, else the estate of
// the parcel it follows, else the commons.
func (r *Register) Membership(p ParcelIdentity) EstateName {
	if v, ok := r.effective(ParcelSubject(p), FactMembership); ok {
		return EstateName(v)
	}
	return Commons
}

// Environment is the subject's effective environment: its record, else what a
// parcel inherits, else unset.
func (r *Register) Environment(s Subject) Environment {
	if v, ok := r.effective(s, FactEnvironment); ok {
		return Environment(v)
	}
	return EnvironmentUnset
}

// Title is the subject's effective title: its record, else what a parcel
// inherits, else orphan for a parcel and unset for an estate.
func (r *Register) Title(s Subject) Title {
	if v, ok := r.effective(s, FactTitle); ok {
		return Title(v)
	}
	if s.IsParcel() {
		return TitleOrphan
	}
	return TitleUnset
}

// Estates lists the declared estates in name order.
func (r *Register) Estates() []EstateName {
	return append([]EstateName(nil), r.estates...)
}

// Declared reports whether an estate has been declared.
func (r *Register) Declared(e EstateName) bool { return r.declared[e] }

// Exists reports whether the parcel currently exists.
func (r *Register) Exists(p ParcelIdentity) bool { return r.exists[p] }

// Members lists the existing parcels whose effective membership is e.
func (r *Register) Members(e EstateName) []ParcelIdentity {
	var out []ParcelIdentity
	for _, p := range r.parcels {
		if r.Membership(p) == e {
			out = append(out, p)
		}
	}
	return out
}

// Parcels lists every currently existing parcel in identity order.
func (r *Register) Parcels() []ParcelIdentity {
	return append([]ParcelIdentity(nil), r.parcels...)
}

var _ RegisterView = (*Register)(nil)
