package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

func TestParcelIdentity(t *testing.T) {
	id, err := core.NewParcelIdentity("//compute.googleapis.com/projects/p/zones/z/instances/i")
	if err != nil {
		t.Fatalf("valid identity rejected: %v", err)
	}
	same, _ := core.NewParcelIdentity("//compute.googleapis.com/projects/p/zones/z/instances/i")
	if id != same {
		t.Error("identical resource names must yield equal identities")
	}
	for _, bad := range []string{"", "compute.googleapis.com/foo", "//"} {
		if _, err := core.NewParcelIdentity(bad); err == nil {
			t.Errorf("identity %q should be rejected", bad)
		}
	}
}

func TestLabelsCanonicalIgnoresOrdering(t *testing.T) {
	a := core.Labels{"env": "prod", "team": "me", "app": "cadastre"}
	b := core.Labels{"app": "cadastre", "team": "me", "env": "prod"}
	if a.Canonical() != b.Canonical() {
		t.Errorf("label map ordering must not change canonical form:\n%s\n%s", a.Canonical(), b.Canonical())
	}
	c := core.Labels{"env": "dev", "team": "me", "app": "cadastre"}
	if a.Canonical() == c.Canonical() {
		t.Error("different label values must differ canonically")
	}
}

func TestLocationNormalization(t *testing.T) {
	if core.NewLocation(" US-Central1 ") != core.NewLocation("us-central1") {
		t.Error("location casing and whitespace must not read as drift")
	}
}

func TestExistenceCanonical(t *testing.T) {
	if core.Existence(true).Canonical() == core.Existence(false).Canonical() {
		t.Error("existence values must differ canonically")
	}
}
