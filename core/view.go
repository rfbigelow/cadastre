package core

// Provenance records where a register value came from (S2.2): induced from
// a projection, or adjudicated by the owner (pinned). The stale case is
// deferred.
type Provenance string

const (
	ProvenanceAdjudicated       Provenance = "adjudicated"
	ProvenanceInducedFromLabels Provenance = "induced-from-labels"
)

// Record is the register's one resolved value for a (subject, registered
// fact), with its provenance. Value is the canonical form of the fact's
// typed value (an EstateName, Environment, or Title).
type Record struct {
	Subject    Subject
	Fact       RegisteredFact
	Value      string
	Provenance Provenance
}

// Pinned reports whether the record was adjudicated, and so is defended
// against re-induction (E6.6).
func (r Record) Pinned() bool { return r.Provenance == ProvenanceAdjudicated }

// RegisterView is the read-only face of the register that rule selectors and
// the recording Facts view consume (design D6). Effective accessors resolve
// on read: a parcel without its own record takes the value of the parcel it
// follows, then its estate's; the defaults are membership commons, environment
// unset, parcel title orphan, estate title unset.
type RegisterView interface {
	// Record returns the record for (subject, fact), if one exists.
	Record(s Subject, f RegisteredFact) (Record, bool)

	// Membership is the parcel's effective estate.
	Membership(p ParcelIdentity) EstateName

	// Environment is the subject's effective environment: for a parcel its
	// own record, else what it inherits, else unset; for an estate its record.
	Environment(s Subject) Environment

	// Title is the subject's effective title.
	Title(s Subject) Title

	// Estates lists the declared estates in name order; the commons is
	// implicit and not listed.
	Estates() []EstateName

	// Declared reports whether an estate has been declared.
	Declared(e EstateName) bool

	// Members lists the currently existing parcels whose effective
	// membership is the estate (the commons included), in identity order.
	Members(e EstateName) []ParcelIdentity

	// Parcels lists every currently existing parcel in identity order.
	Parcels() []ParcelIdentity
}
