package core

import (
	"fmt"
	"strings"
)

// EstateName names an estate: the owner's notion of a service. Estates other
// than the commons come into existence only by an owner declaration (S2.1).
type EstateName string

// Commons is the implicit estate holding every parcel with no membership
// record. It always exists, is never declared, and preserves the partition:
// no parcel is estate-less (E6.2).
const Commons EstateName = "commons"

// NewEstateName normalizes a raw estate name (trimmed).
func NewEstateName(raw string) EstateName { return EstateName(strings.TrimSpace(raw)) }

func (e EstateName) Canonical() string { return string(e) }

// Environment is the registered environment (zone) of a parcel or estate,
// normalized lowercase and trimmed. The zero value is unset.
type Environment string

// EnvironmentUnset is the effective environment when nothing is set.
const EnvironmentUnset Environment = ""

// NewEnvironment normalizes a raw environment string.
func NewEnvironment(raw string) Environment {
	return Environment(strings.ToLower(strings.TrimSpace(raw)))
}

func (e Environment) Canonical() string { return string(e) }

// IsUnset reports whether no environment is set.
func (e Environment) IsUnset() bool { return e == EnvironmentUnset }

// Title captures the provenance/intentionality of a parcel or estate (S2.1).
// A parcel with no title record is an orphan; a declared estate begins with
// title unset (the zero value).
type Title string

const (
	TitleDeliberatelyMine Title = "deliberately-mine"
	TitleAutoCreated      Title = "auto-created"
	TitleOrphan           Title = "orphan"
	// TitleUnset is the title of an estate no one has titled yet.
	TitleUnset Title = ""
)

// ErrInvalidTitle rejects a title that is not one of the three titles.
var ErrInvalidTitle = fmt.Errorf("title must be one of %s, %s, %s",
	TitleDeliberatelyMine, TitleAutoCreated, TitleOrphan)

// ParseTitle validates a raw title.
func ParseTitle(raw string) (Title, error) {
	t := Title(strings.ToLower(strings.TrimSpace(raw)))
	if !t.Valid() {
		return TitleUnset, fmt.Errorf("%q: %w", raw, ErrInvalidTitle)
	}
	return t, nil
}

// Valid reports whether the title is one of the three titles.
func (t Title) Valid() bool {
	switch t {
	case TitleDeliberatelyMine, TitleAutoCreated, TitleOrphan:
		return true
	}
	return false
}

func (t Title) Canonical() string { return string(t) }

// SubjectKind distinguishes the two kinds of register subject.
type SubjectKind uint8

const (
	SubjectParcel SubjectKind = iota + 1
	SubjectEstate
)

// Subject is what a register record or finding is about: a parcel or an
// estate. It is a comparable value, usable as a map key, with a total order
// so iteration is deterministic (design D2).
type Subject struct {
	kind SubjectKind
	name string
}

// ParcelSubject names a parcel as a subject.
func ParcelSubject(id ParcelIdentity) Subject { return Subject{kind: SubjectParcel, name: id.String()} }

// EstateSubject names an estate as a subject.
func EstateSubject(name EstateName) Subject { return Subject{kind: SubjectEstate, name: string(name)} }

func (s Subject) Kind() SubjectKind { return s.kind }
func (s Subject) IsParcel() bool    { return s.kind == SubjectParcel }
func (s Subject) IsEstate() bool    { return s.kind == SubjectEstate }

// Parcel returns the parcel identity; zero unless the subject is a parcel.
func (s Subject) Parcel() ParcelIdentity {
	if s.kind != SubjectParcel {
		return ParcelIdentity{}
	}
	return ParcelIdentity{name: s.name}
}

// Estate returns the estate name; empty unless the subject is an estate.
func (s Subject) Estate() EstateName {
	if s.kind != SubjectEstate {
		return ""
	}
	return EstateName(s.name)
}

// String is the subject's canonical form, e.g. "estate:payments" or
// "parcel://compute.googleapis.com/...".
func (s Subject) String() string {
	switch s.kind {
	case SubjectParcel:
		return "parcel:" + s.name
	case SubjectEstate:
		return "estate:" + s.name
	}
	return ""
}

// Less orders subjects: estates before parcels, then by name.
func (s Subject) Less(o Subject) bool {
	if s.kind != o.kind {
		return s.kind > o.kind // estates (2) sort before parcels (1)
	}
	return s.name < o.name
}

// RegisteredFact is a fact the register determines, as opposed to a surveyed
// FactKey; the two never share a namespace (design D2).
type RegisteredFact string

const (
	FactMembership  RegisteredFact = "membership"
	FactEnvironment RegisteredFact = "environment"
	FactTitle       RegisteredFact = "title"
)

// Valid reports whether f is one of the registered facts.
func (f RegisteredFact) Valid() bool {
	switch f {
	case FactMembership, FactEnvironment, FactTitle:
		return true
	}
	return false
}

// FactRef is the fact a finding is about: a registered fact for
// classification drift, or a rule name for conformance drift.
type FactRef struct {
	registered RegisteredFact
	rule       string
}

// RegisteredRef refers to a registered fact.
func RegisteredRef(f RegisteredFact) FactRef { return FactRef{registered: f} }

// RuleRef refers to a conformance rule by name.
func RuleRef(name string) FactRef { return FactRef{rule: name} }

// Registered returns the registered fact, if the reference is one.
func (r FactRef) Registered() (RegisteredFact, bool) { return r.registered, r.registered != "" }

// Rule returns the rule name, if the reference is one.
func (r FactRef) Rule() (string, bool) { return r.rule, r.rule != "" }

// IsZero reports whether the reference names nothing.
func (r FactRef) IsZero() bool { return r.registered == "" && r.rule == "" }

// String is the reference's canonical form: the registered fact or rule name.
func (r FactRef) String() string {
	if r.registered != "" {
		return string(r.registered)
	}
	return r.rule
}

// Less orders references: registered facts before rules, then by name.
func (r FactRef) Less(o FactRef) bool {
	_, ra := r.Registered()
	_, oa := o.Registered()
	if ra != oa {
		return ra
	}
	return r.String() < o.String()
}
