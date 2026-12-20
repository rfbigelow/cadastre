package cli

import (
	"fmt"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

// The JSON shapes below are the basis of a future MCP projection (S2.25,
// G6.2). Renaming or removing a field, or changing its type, is a breaking
// change; adding a field is not. Optional fields are omitted when empty.

// subjectDTO names a parcel or an estate.
type subjectDTO struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

func newSubjectDTO(s core.Subject) subjectDTO {
	if s.IsEstate() {
		return subjectDTO{Kind: "estate", Name: string(s.Estate())}
	}
	return subjectDTO{Kind: "parcel", Name: s.Parcel().String()}
}

// decisionDTO is a recorded decision. Which optional fields apply depends on
// the decision kind (see core.Decision).
type decisionDTO struct {
	Seq         int64      `json:"seq"`
	DecidedAt   string     `json:"decidedAt"`
	Kind        string     `json:"kind"`
	Subject     subjectDTO `json:"subject"`
	Fact        string     `json:"fact,omitempty"`
	Value       string     `json:"value,omitempty"`
	Drift       string     `json:"drift,omitempty"`
	Fingerprint string     `json:"fingerprint,omitempty"`
	Outcome     string     `json:"outcome,omitempty"`
	Reason      string     `json:"reason,omitempty"`
	Expiry      string     `json:"expiry,omitempty"`
	// Finding is the handle of the finding an adjudication resolved. It is
	// set on every decision that records an outcome, accept-reality included.
	Finding string `json:"finding,omitempty"`
}

func newDecisionDTO(d core.Decision) decisionDTO {
	dto := decisionDTO{
		Seq:         d.Seq,
		DecidedAt:   d.DecidedAt.UTC().Format(time.RFC3339Nano),
		Kind:        string(d.Kind),
		Subject:     newSubjectDTO(d.Subject),
		Fact:        d.Fact.String(),
		Value:       d.Value,
		Drift:       string(d.Drift),
		Fingerprint: string(d.Fingerprint),
		Outcome:     string(d.Outcome),
		Reason:      d.Reason,
	}
	if d.Outcome != "" {
		dto.Finding = findingOf(d).Handle()
	}
	if d.HasExpiry() {
		dto.Expiry = d.Expiry.UTC().Format(time.RFC3339Nano)
	}
	return dto
}

// short abbreviates a hex digest for text output.
func short(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

// findingOf is the finding identity a decision with an outcome addresses.
// Accept-reality is recorded as a classification, which carries no drift
// type; it acts on registered facts only, so the finding's drift is
// classification.
func findingOf(d core.Decision) core.FindingID {
	id := d.Finding()
	if id.Drift == "" {
		id.Drift = core.DriftClassification
	}
	return id
}

// decisionLine is the one-line text echo of a recorded decision. An
// adjudication names the finding by its handle. Accept-reality echoes what
// core recorded, the classification, with the finding as context.
func decisionLine(d core.Decision) string {
	switch {
	case d.Kind == core.DecideClassify && d.Outcome == core.OutcomeAcceptReality:
		return fmt.Sprintf("decision %d recorded: %s %s %s=%s (%s on %s)",
			d.Seq, d.Kind, subjectText(d.Subject), d.Fact, d.Value, d.Outcome, short(findingOf(d).Handle()))
	case d.Outcome != "":
		return fmt.Sprintf("decision %d recorded: adjudicate %s %s (fingerprint %s)",
			d.Seq, short(findingOf(d).Handle()), d.Outcome, short(string(d.Fingerprint)))
	}
	line := fmt.Sprintf("decision %d recorded: %s %s", d.Seq, d.Kind, d.Subject)
	if !d.Fact.IsZero() {
		line += fmt.Sprintf(" %s=%s", d.Fact, d.Value)
	}
	return line
}

// echoDecision renders the decision core recorded, as text or JSON.
func (a *App) echoDecision(output string, d core.Decision) error {
	if output == "json" {
		return writeJSON(a.Out, newDecisionDTO(d))
	}
	_, err := fmt.Fprintln(a.Out, decisionLine(d))
	return err
}
