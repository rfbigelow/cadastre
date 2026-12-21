package rules_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// conformance-rules spec "A summary is recorded with the reads it
// summarizes".
func TestSingleLocationRecordsRegionSummary(t *testing.T) {
	a, b := id(t, "a"), id(t, "b")
	estate := core.EstateSubject("payments")
	e := evaluate(estateOf(a, b), map[core.ParcelIdentity]string{a: "us-west1", b: "us-central1"},
		ruleNamed(t, "estate-single-location"), estate)

	var summaries []core.EvidenceTuple
	members := false
	for _, tu := range e.Evidence {
		switch tu.Fact {
		case "summary/regions":
			summaries = append(summaries, tu)
		case "register/members":
			members = true
		}
	}
	want := core.EvidenceTuple{Subject: estate, Fact: "summary/regions", State: core.ReadPresent, Value: `["us-central1","us-west1"]`}
	if len(summaries) != 1 || summaries[0] != want {
		t.Errorf("summaries %v, want exactly %v", summaries, want)
	}
	if !members {
		t.Error("the member set must still be recorded")
	}
}

// Design D4: zones reduce to their region before they are summarized.
func TestSingleLocationIgnoresZoneMovesWithinRegion(t *testing.T) {
	a, b := id(t, "a"), id(t, "b")
	fingerprint := func(zone string) core.Fingerprint {
		return evaluate(estateOf(a, b), map[core.ParcelIdentity]string{a: zone, b: "us-west1"},
			ruleNamed(t, "estate-single-location"), core.EstateSubject("payments")).Fingerprint
	}
	if fingerprint("us-central1-a") != fingerprint("us-central1-b") {
		t.Error("moving between zones of one region must not change the fingerprint")
	}
}
