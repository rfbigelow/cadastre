package core

// Source identifies which surveyor produced an observation.
type Source string

const (
	SourceCAI  Source = "cai"
	SourceFake Source = "fake"
)

// Observation is one sourced claim about a subject: a single fact value,
// attributed to the scope (source + unit of coverage) in which it was
// observed. The survey it belongs to carries the timestamp (S2.18).
// Observations are ground truth: recorded, never recomputed.
//
// Scope attribution is what keeps absence honest: a parcel is only ever
// declared absent by a survey that covered the scope it was last observed in
// (E6.5).
type Observation struct {
	Subject ParcelIdentity
	Key     FactKey
	Value   Value
	Scope   Scope
}

// RawPayload is the evidence behind a subject's observations in one survey:
// the payload as received from the source, retained for debugging and future
// fact extraction (observation-store spec).
type RawPayload struct {
	Subject ParcelIdentity
	Source  Source
	Payload []byte
}
