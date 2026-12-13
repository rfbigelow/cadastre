package core_test

import (
	"errors"
	"sort"
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

// Subjects are comparable map keys with a total, deterministic order (design
// D2; groundwork for "Same inputs, same outputs").
func TestSubjectOrderingAndComparability(t *testing.T) {
	a := core.ParcelSubject(mustID(t, "//x/a"))
	b := core.ParcelSubject(mustID(t, "//x/b"))
	pay := core.EstateSubject("payments")
	bill := core.EstateSubject("billing")

	if a != core.ParcelSubject(mustID(t, "//x/a")) {
		t.Error("equal parcel subjects must compare equal")
	}
	if pay == core.ParcelSubject(mustID(t, "//x/a")) {
		t.Error("an estate and a parcel subject must never compare equal")
	}
	m := map[core.Subject]int{a: 1, pay: 2}
	if m[core.EstateSubject("payments")] != 2 {
		t.Error("subjects must work as map keys")
	}

	got := []core.Subject{b, pay, a, bill}
	sort.Slice(got, func(i, j int) bool { return got[i].Less(got[j]) })
	want := []core.Subject{bill, pay, a, b}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
	for _, s := range want {
		if s.Less(s) {
			t.Errorf("%v must not be less than itself", s)
		}
	}
	if a.Parcel() != mustID(t, "//x/a") || a.Estate() != "" || pay.Estate() != "payments" || !pay.Parcel().IsZero() {
		t.Error("subject accessors must return only the matching kind")
	}
	if pay.String() != "estate:payments" || a.String() != "parcel://x/a" {
		t.Errorf("canonical subject forms: %q %q", pay.String(), a.String())
	}
}

// Value types have canonical forms so cosmetic differences never read as
// change (design D2).
func TestRegisteredValueCanonicalForms(t *testing.T) {
	if core.NewEnvironment("  PROD ") != core.NewEnvironment("prod") || core.NewEnvironment("prod").Canonical() != "prod" {
		t.Error("environment must normalize case and whitespace")
	}
	if !core.Environment("").IsUnset() || core.EnvironmentUnset.Canonical() != "" {
		t.Error("the zero environment is unset")
	}
	if core.NewEstateName(" payments ") != "payments" || core.Commons.Canonical() != "commons" {
		t.Error("estate names trim; the commons is named commons")
	}
	for _, raw := range []string{"deliberately-mine", "Auto-Created", "orphan"} {
		if _, err := core.ParseTitle(raw); err != nil {
			t.Errorf("ParseTitle(%q): %v", raw, err)
		}
	}
	if tt, _ := core.ParseTitle("Auto-Created"); tt != core.TitleAutoCreated {
		t.Errorf("title canonical form: %q", tt)
	}
	if _, err := core.ParseTitle("mine-ish"); !errors.Is(err, core.ErrInvalidTitle) {
		t.Errorf("invalid title must be rejected with ErrInvalidTitle; got %v", err)
	}
	if core.TitleUnset.Valid() {
		t.Error("unset is not one of the three titles")
	}
}

func TestFactRef(t *testing.T) {
	m := core.RegisteredRef(core.FactMembership)
	r := core.RuleRef("parcel-assigned")
	if f, ok := m.Registered(); !ok || f != core.FactMembership {
		t.Error("registered ref must report its fact")
	}
	if _, ok := r.Registered(); ok {
		t.Error("rule ref carries no registered fact")
	}
	if n, ok := r.Rule(); !ok || n != "parcel-assigned" {
		t.Error("rule ref must report its rule name")
	}
	if m == r || m != core.RegisteredRef(core.FactMembership) {
		t.Error("fact refs must be comparable by value")
	}
	if !m.Less(r) || r.Less(m) {
		t.Error("registered facts order before rules")
	}
	if m.String() != "membership" || r.String() != "parcel-assigned" {
		t.Error("fact ref canonical forms")
	}
}
