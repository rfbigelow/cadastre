// Package rules holds the conformance rules that ship in code (S2.8, E4.5).
// The engine receives them as input, so core never imports this package.
package rules

import (
	"regexp"
	"sort"
	"strings"

	"github.com/rfbigelow/cadastre/core"
)

// Starter returns the three starter rules (S2.8, S4.1).
func Starter() []core.Rule {
	return []core.Rule{ParcelAssigned{}, EnvironmentSet{}, EstateSingleLocation{}}
}

// ParcelAssigned: every parcel is assigned out of the commons.
type ParcelAssigned struct{}

func (ParcelAssigned) Name() string { return "parcel-assigned" }

func (ParcelAssigned) AppliesTo(s core.Subject, _ core.RegisterView) bool { return s.IsParcel() }

func (ParcelAssigned) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	if e := f.Membership(s.Parcel()); e == core.Commons {
		return core.Fail("assigned to a declared estate", e.Canonical())
	}
	return core.Pass()
}

// EnvironmentSet: every parcel has an effective environment, its own or its
// estate's.
type EnvironmentSet struct{}

func (EnvironmentSet) Name() string { return "environment-set" }

func (EnvironmentSet) AppliesTo(s core.Subject, _ core.RegisterView) bool { return s.IsParcel() }

func (EnvironmentSet) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	if f.Environment(s).IsUnset() {
		return core.Fail("an effective environment", "unset")
	}
	return core.Pass()
}

// EstateSingleLocation: the regional members of a declared estate share one
// region. It is an aggregate over members; with fewer than two regional
// members there is nothing to compare and the rule is not applicable.
type EstateSingleLocation struct{}

func (EstateSingleLocation) Name() string { return "estate-single-location" }

func (EstateSingleLocation) AppliesTo(s core.Subject, v core.RegisterView) bool {
	return s.IsEstate() && v.Declared(s.Estate())
}

func (EstateSingleLocation) Evaluate(s core.Subject, f *core.Facts) core.Verdict {
	regions := map[string]bool{}
	regional := 0
	for _, m := range f.Members(s.Estate()) {
		loc, st := f.Location(m)
		if st != core.ReadPresent {
			continue // unset location is ignored; unobservable makes it unknown
		}
		if r := Region(loc); r != "" {
			regional++
			regions[r] = true
		}
	}
	if regional < 2 {
		return core.NotApplicable()
	}
	if len(regions) == 1 {
		return core.Pass()
	}
	list := make([]string, 0, len(regions))
	for r := range regions {
		list = append(list, r)
	}
	sort.Strings(list)
	return core.Fail("one regional location", strings.Join(list, ", "))
}

// regionRE matches a GCP region (us-central1) optionally followed by a zone
// or sub-zone suffix (us-central1-a, us-central1-ai1a).
var regionRE = regexp.MustCompile(`^([a-z]+-[a-z]+[0-9]+)(-[a-z0-9]+)?$`)

// Region reduces a location to the region it lies in, or "" when the
// location is not regional: global, multi-regions such as `us` or `eu`
// (which span regions rather than sit in one), and anything unrecognized.
// Zones compare by their region, so us-central1-a and us-central1-b agree.
func Region(l core.Location) string {
	m := regionRE.FindStringSubmatch(string(l))
	if m == nil {
		return ""
	}
	return m[1]
}
