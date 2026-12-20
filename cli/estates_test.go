package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/rfbigelow/cadastre/core"
)

type listedEstate struct {
	Name         string   `json:"name"`
	Environment  string   `json:"environment"`
	Title        string   `json:"title"`
	Members      []string `json:"members"`
	OpenFindings int      `json:"openFindings"`
}

func listEstatesJSON(t *testing.T, f *fixture) []listedEstate {
	t.Helper()
	if err := f.run(t, "estates", "list", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var es []listedEstate
	if err := json.Unmarshal(f.out.Bytes(), &es); err != nil {
		t.Fatalf("not well-formed JSON: %v\n%s", err, f.out.String())
	}
	return es
}

// cli spec "Only the commons before any declaration".
func TestEstatesListOnlyCommons(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	es := listEstatesJSON(t, f)
	if len(es) != 1 || es[0].Name != "commons" || len(es[0].Members) != 2 {
		t.Errorf("want only the commons with two members, got %+v", es)
	}
}

// cli spec "Declared estates carry spec and status" (golden estates_list.golden).
func TestEstatesListDeclared(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	ok := seed(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.SetEnvironment(ctx, core.EstateSubject("payments"), "prod"))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))

	if err := f.run(t, "estates", "list"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "estates_list.golden", f.out.Bytes())

	es := listEstatesJSON(t, f)
	if len(es) != 2 || es[0].Name != "commons" || len(es[0].Members) != 1 {
		t.Fatalf("want commons first with one member, got %+v", es)
	}
	p := es[1]
	if p.Name != "payments" || p.Environment != "prod" || len(p.Members) != 1 || p.Members[0] != vmID || p.OpenFindings != 0 {
		// payments has one member whose environment is inherited, so only
		// parcel-assigned is cleared; environment-set is satisfied too.
		t.Errorf("payments: %+v", p)
	}
}

// cli spec "Showing an estate" (golden estates_show.golden).
func TestEstatesShow(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	ok := seed(t)
	ctx := context.Background()
	ok(f.svc.DeclareEstate(ctx, "payments"))
	ok(f.svc.SetEnvironment(ctx, core.EstateSubject("payments"), "prod"))
	ok(f.svc.SetTitle(ctx, core.EstateSubject("payments"), core.TitleDeliberatelyMine))
	ok(f.svc.AssignParcel(ctx, mustID(t, vmID), "payments"))
	if err := f.run(t, "estates", "show", "payments"); err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "estates_show.golden", f.out.Bytes())

	if err := f.run(t, "estates", "show", "payments", "-o", "json"); err != nil {
		t.Fatal(err)
	}
	var e listedEstate
	if err := json.Unmarshal(f.out.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	if e.Environment != "prod" || e.Title != "deliberately-mine" || len(e.Members) != 1 || e.Members[0] != vmID {
		t.Errorf("unexpected estate: %+v", e)
	}
}

// cli spec "Showing an undeclared estate is rejected".
func TestEstatesShowUndeclaredRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	if err := f.run(t, "estates", "show", "nope"); !errors.Is(err, core.ErrEstateUndeclared) {
		t.Fatalf("want ErrEstateUndeclared, got %v", err)
	}
}

// cli spec "Declaring and classifying an estate": the log grows by exactly
// three decisions and core reports the result.
func TestEstatesDeclareAndClassify(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	before := len(f.decisions(t))
	for _, args := range [][]string{
		{"estates", "declare", "payments"},
		{"estates", "set-environment", "payments", "prod"},
		{"estates", "set-title", "payments", "deliberately-mine"},
	} {
		if err := f.run(t, args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if got := len(f.decisions(t)) - before; got != 3 {
		t.Errorf("log grew by %d, want 3", got)
	}
	v, err := f.svc.Estate(context.Background(), "payments")
	if err != nil || v.Spec.Environment != "prod" || v.Spec.Title != core.TitleDeliberatelyMine {
		t.Errorf("estate = %+v, %v", v, err)
	}
}

// cli spec "Duplicate declaration rejected from the command line".
func TestEstatesDuplicateDeclarationRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	if err := f.run(t, "estates", "declare", "payments"); err != nil {
		t.Fatal(err)
	}
	before := f.decisions(t)
	if err := f.run(t, "estates", "declare", "payments"); !errors.Is(err, core.ErrEstateDeclared) {
		t.Fatalf("want ErrEstateDeclared, got %v", err)
	}
	f.logUnchanged(t, before)
}

// estates spec "Declaring the commons is rejected", from the command line.
func TestEstatesDeclareCommonsRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	before := f.decisions(t)
	if err := f.run(t, "estates", "declare", "commons"); !errors.Is(err, core.ErrCommonsReserved) {
		t.Fatalf("want ErrCommonsReserved, got %v", err)
	}
	f.logUnchanged(t, before)
}

// Classifying an undeclared estate is rejected with core's message and the
// log is unchanged (cli spec "Rejected commands exit non-zero and record
// nothing").
func TestEstatesClassifyUndeclaredRejected(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	before := f.decisions(t)
	if err := f.run(t, "estates", "set-environment", "nope", "prod"); !errors.Is(err, core.ErrEstateUndeclared) {
		t.Fatalf("want ErrEstateUndeclared, got %v", err)
	}
	if err := f.run(t, "estates", "set-title", "nope", "orphan"); !errors.Is(err, core.ErrEstateUndeclared) {
		t.Fatalf("want ErrEstateUndeclared, got %v", err)
	}
	f.logUnchanged(t, before)
}

// cli spec "Declared estates carry spec and status": declared estates follow
// the commons in name order.
func TestEstatesListNameOrder(t *testing.T) {
	f := newFixture(t, twoParcelSurveyor(t))
	f.sync(t)
	ok := seed(t)
	for _, n := range []core.EstateName{"zulu", "alpha", "mike"} {
		ok(f.svc.DeclareEstate(context.Background(), n))
	}
	var names []string
	for _, e := range listEstatesJSON(t, f) {
		names = append(names, e.Name)
	}
	if got := strings.Join(names, ","); got != "commons,alpha,mike,zulu" {
		t.Errorf("order = %s", got)
	}
}
