package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
)

func mustParcel(t *testing.T) core.Subject {
	t.Helper()
	id, err := core.NewParcelIdentity("//compute.googleapis.com/projects/p/instances/vm")
	if err != nil {
		t.Fatal(err)
	}
	return core.ParcelSubject(id)
}

// cli spec "Command output as JSON" and "Echo after assignment": the decision
// object carries seq, kind, subject and decision time; text is one line.
func TestDecisionEchoClassify(t *testing.T) {
	s := mustParcel(t)
	d := core.Decision{
		Seq: 7, DecidedAt: time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC),
		Kind: core.DecideClassify, Subject: s,
		Fact: core.RegisteredRef(core.FactMembership), Value: "payments",
	}
	want := "decision 7 recorded: classify parcel://compute.googleapis.com/projects/p/instances/vm membership=payments"
	if got := decisionLine(d); got != want {
		t.Errorf("text line\n got %q\nwant %q", got, want)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(mustJSON(t, newDecisionDTO(d))), &m); err != nil {
		t.Fatal(err)
	}
	if m["seq"] != float64(7) || m["kind"] != "classify" || m["decidedAt"] != "2026-08-01T12:00:00Z" ||
		m["fact"] != "membership" || m["value"] != "payments" {
		t.Errorf("unexpected decision object: %v", m)
	}
	subj, _ := m["subject"].(map[string]any)
	if subj["kind"] != "parcel" || subj["name"] != "//compute.googleapis.com/projects/p/instances/vm" {
		t.Errorf("unexpected subject: %v", m["subject"])
	}
	for _, k := range []string{"outcome", "reason", "expiry", "fingerprint", "drift"} {
		if _, ok := m[k]; ok {
			t.Errorf("empty optional field %q must be omitted", k)
		}
	}
}

func TestDecisionEchoAdjudicate(t *testing.T) {
	id := core.FindingID{Subject: mustParcel(t), Fact: core.RuleRef("parcel-assigned"), Drift: core.DriftConformance}
	fp := core.Fingerprint(strings.Repeat("ab", 32))
	d := core.Decision{
		Seq: 3, DecidedAt: time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC),
		Kind: core.DecideAdjudicate, Subject: id.Subject, Fact: id.Fact, Drift: id.Drift,
		Fingerprint: fp, Outcome: core.OutcomeWaive, Reason: "later",
		Expiry: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
	}
	want := "decision 3 recorded: adjudicate " + id.Handle()[:8] + " waive (fingerprint abababab)"
	if got := decisionLine(d); got != want {
		t.Errorf("text line\n got %q\nwant %q", got, want)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(mustJSON(t, newDecisionDTO(d))), &m); err != nil {
		t.Fatal(err)
	}
	if m["outcome"] != "waive" || m["reason"] != "later" || m["expiry"] != "2027-02-01T00:00:00Z" ||
		m["fingerprint"] != string(fp) || m["drift"] != "conformance" || m["fact"] != "parcel-assigned" {
		t.Errorf("unexpected decision object: %v", m)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
