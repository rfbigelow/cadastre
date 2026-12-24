package core_test

import (
	"testing"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

const (
	accountName = "//iam.googleapis.com/projects/p/serviceAccounts/1"
	keyName     = accountName + "/keys/a"
	rotatedName = accountName + "/keys/b"
)

func account(t *testing.T) fake.Resource {
	return fake.Resource{Identity: mustID(t, accountName), AssetType: "iam.googleapis.com/ServiceAccount"}
}

// partOf is a key named name that is part of whole.
func partOf(t *testing.T, name, whole string) fake.Resource {
	return fake.Resource{Identity: mustID(t, name), AssetType: saKeyType, PartOf: mustID(t, whole)}
}

// accountWorld surveys a service account and its key, with the account
// assigned to payments (prod, deliberately-mine) and billing (dev) declared.
func accountWorld(t *testing.T) *world {
	w := newWorld(t, account(t), partOf(t, keyName, accountName))
	pay, bill := core.EstateSubject("payments"), core.EstateSubject("billing")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetEnvironment(w.ctx, pay, "prod"))
	w.must(w.svc.SetTitle(w.ctx, pay, core.TitleDeliberatelyMine))
	w.must(w.svc.DeclareEstate(w.ctx, "billing"))
	w.must(w.svc.SetEnvironment(w.ctx, bill, "dev"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, accountName), "payments"))
	return w
}

// resolves checks a listed parcel's estate, environment and title.
func (w *world) resolves(name string, e core.EstateName, env core.Environment, title core.Title) {
	w.t.Helper()
	p, ok := w.parcels()[name]
	if !ok || p.Estate != e || p.Environment != env || p.Title != title {
		w.t.Errorf("%s (listed %v): estate %q environment %q title %q, want %q %q %q",
			name, ok, p.Estate, p.Environment, p.Title, e, env, title)
	}
}

// hasNoRecord checks that a parcel's fact is not in the register.
func (w *world) hasNoRecord(name string, f core.RegisteredFact) {
	w.t.Helper()
	if rec, ok, err := w.svc.Record(w.ctx, core.ParcelSubject(mustID(w.t, name)), f); ok || err != nil {
		w.t.Errorf("%s of %s: record %+v (present %v, err %v), want none", f, name, rec, ok, err)
	}
}

// observation-store spec "Part-of is stored for a key".
func TestPartOfIsStored(t *testing.T) {
	w := accountWorld(t)
	if got := w.currentRows(mustID(t, keyName))[core.FactPartOf].Canonical; got != accountName {
		t.Errorf("part-of = %q, want %s", got, accountName)
	}
}

// estates spec "Member inherits the estate title", "A parcel's own title wins"
// and "Nothing to inherit means orphan".
func TestTitleInheritance(t *testing.T) {
	w := newWorld(t, res(t, pName, "", nil), res(t, qName, "", nil))
	p, pay := core.ParcelSubject(mustID(t, pName)), core.EstateSubject("payments")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.AssignParcel(w.ctx, p.Parcel(), "payments"))
	w.resolves(pName, "payments", "", core.TitleOrphan)

	w.must(w.svc.SetTitle(w.ctx, pay, core.TitleAutoCreated))
	w.resolves(pName, "payments", "", core.TitleAutoCreated)
	w.resolves(qName, core.Commons, "", core.TitleOrphan)
	w.hasNoRecord(pName, core.FactTitle)

	w.must(w.svc.SetTitle(w.ctx, p, core.TitleDeliberatelyMine))
	w.resolves(pName, "payments", "", core.TitleDeliberatelyMine)
	if got := w.estate("payments").Spec.Title; got != core.TitleAutoCreated {
		t.Errorf("estate title = %s, want auto-created still", got)
	}
}

// register spec "Setting an inherited value records it".
func TestSettingInheritedTitleRecordsIt(t *testing.T) {
	w := newWorld(t, res(t, pName, "", nil), res(t, qName, "", nil), res(t, rName, "", nil))
	p, q, r := mustID(t, pName), mustID(t, qName), mustID(t, rName)
	pay := core.EstateSubject("payments")
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetTitle(w.ctx, pay, core.TitleAutoCreated))
	for _, id := range []core.ParcelIdentity{p, q, r} {
		w.must(w.svc.AssignParcel(w.ctx, id, "payments"))
	}
	w.must(w.svc.SetTitle(w.ctx, core.ParcelSubject(p), core.TitleAutoCreated))
	res := w.classify(core.ParcelBatch{
		Selection: core.ParcelSelection{Parcels: []core.ParcelIdentity{q}},
		Fact:      core.FactTitle, Value: string(core.TitleAutoCreated),
	})
	if len(res.Decisions) != 1 {
		t.Errorf("batch recorded %d decisions, want 1", len(res.Decisions))
	}
	w.must(w.svc.SetTitle(w.ctx, pay, core.TitleDeliberatelyMine))
	w.resolves(pName, "payments", "", core.TitleAutoCreated)
	w.resolves(qName, "payments", "", core.TitleAutoCreated)
	w.resolves(rName, "payments", "", core.TitleDeliberatelyMine)
	for _, id := range []core.ParcelIdentity{p, q} {
		if rec, ok, err := w.svc.Record(w.ctx, core.ParcelSubject(id), core.FactTitle); err != nil || !ok || !rec.Pinned() {
			t.Errorf("%s: record %+v (present %v, err %v), want adjudicated", id, rec, ok, err)
		}
	}
}

// estates spec "Key follows its service account"; register spec "Inherited
// membership is not a record".
func TestKeyFollowsItsAccount(t *testing.T) {
	w := accountWorld(t)
	w.resolves(keyName, "payments", "prod", core.TitleDeliberatelyMine)
	w.hasNoRecord(keyName, core.FactMembership)
	key := core.ParcelSubject(mustID(t, keyName))
	if fs := w.findings(core.FindingFilter{Subject: &key, IncludeResolved: true}); len(fs) != 0 {
		t.Errorf("findings = %+v, want none", fs)
	}
}

// parcels spec "Listing shows inherited values".
func TestEstateFilterIncludesFollowers(t *testing.T) {
	w := accountWorld(t)
	w.must(w.svc.SetTitle(w.ctx, core.EstateSubject("payments"), core.TitleAutoCreated))
	e := core.EstateName("payments")
	ps, err := w.svc.Parcels(w.ctx, core.ParcelFilter{Estate: &e})
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 {
		t.Fatalf("payments holds %d parcels, want the account and its key", len(ps))
	}
	for _, p := range ps {
		if p.Estate != "payments" || p.Title != core.TitleAutoCreated {
			t.Errorf("%s: estate %s title %s, want payments auto-created", p.Identity, p.Estate, p.Title)
		}
	}
}

// estates spec "A rotated key needs no decision".
func TestRotatedKeyNeedsNoDecision(t *testing.T) {
	w := accountWorld(t)
	before := len(w.decisions())
	w.setResources(account(t), partOf(t, rotatedName, accountName))
	w.survey()
	if _, ok := w.parcels()[keyName]; ok {
		t.Error("the old key must be gone")
	}
	w.resolves(rotatedName, "payments", "prod", core.TitleDeliberatelyMine)
	if after := len(w.decisions()); after != before {
		t.Errorf("decisions grew from %d to %d", before, after)
	}
}

// estates spec "The whole's own values are followed".
func TestKeyFollowsTheAccountsOwnValues(t *testing.T) {
	w := accountWorld(t)
	acct := core.ParcelSubject(mustID(t, accountName))
	w.must(w.svc.SetTitle(w.ctx, core.EstateSubject("payments"), core.TitleAutoCreated))
	w.must(w.svc.SetEnvironment(w.ctx, acct, "dev"))
	w.must(w.svc.SetTitle(w.ctx, acct, core.TitleDeliberatelyMine))
	w.resolves(keyName, "payments", "dev", core.TitleDeliberatelyMine)

	// The key's own values still come first (design D2).
	key := core.ParcelSubject(mustID(t, keyName))
	w.must(w.svc.SetEnvironment(w.ctx, key, "experiment"))
	w.must(w.svc.SetTitle(w.ctx, key, core.TitleOrphan))
	w.resolves(keyName, "payments", "experiment", core.TitleOrphan)
}

// estates spec "The part's own assignment wins" and "Assigning a part to the
// commons detaches it". The account's own values must not leak through.
func TestAssignedKeyDoesNotFollow(t *testing.T) {
	w := accountWorld(t)
	acct := core.ParcelSubject(mustID(t, accountName))
	w.must(w.svc.SetEnvironment(w.ctx, acct, "experiment"))
	w.must(w.svc.SetTitle(w.ctx, acct, core.TitleDeliberatelyMine))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, keyName), "billing"))
	w.resolves(keyName, "billing", "dev", core.TitleOrphan)
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, keyName), core.Commons))
	w.resolves(keyName, core.Commons, "", core.TitleOrphan)
}

// estates spec "The part's own label wins".
func TestLabeledPartDoesNotFollow(t *testing.T) {
	w := accountWorld(t)
	part := partOf(t, keyName, accountName)
	part.Labels = core.Labels{"estate": "billing"}
	w.setResources(account(t), part)
	w.survey()
	w.resolves(keyName, "billing", "dev", core.TitleOrphan)
}

// estates spec "Nothing to follow".
func TestKeyWithoutItsAccountIsInTheCommons(t *testing.T) {
	assigned := conformanceID(core.ParcelSubject(mustID(t, keyName)), "parcel-assigned")
	check := func(t *testing.T, w *world) {
		t.Helper()
		w.resolves(keyName, core.Commons, "", core.TitleOrphan)
		if f := w.mustCurrent(assigned); f.State != core.StateOpen {
			t.Errorf("parcel-assigned is %s, want open", f.State)
		}
	}
	t.Run("never observed", func(t *testing.T) {
		check(t, newWorld(t, partOf(t, keyName, accountName)))
	})
	t.Run("observed absent", func(t *testing.T) {
		w := accountWorld(t)
		w.setResources(partOf(t, keyName, accountName))
		w.survey()
		check(t, w)
	})
}

// estates spec "A failed survey moves nothing".
func TestFailedSurveyKeepsKeyWithItsAccount(t *testing.T) {
	w := accountWorld(t)
	w.fake.Scopes["projects/p"] = fake.ScopeContent{Fail: true}
	w.survey()
	w.resolves(keyName, "payments", "prod", core.TitleDeliberatelyMine)
}

// estates spec "Following goes one level".
func TestFollowingGoesOneLevel(t *testing.T) {
	w := newWorld(t, partOf(t, pName, qName), partOf(t, qName, rName), res(t, rName, "", nil))
	w.must(w.svc.DeclareEstate(w.ctx, "payments"))
	w.must(w.svc.SetEnvironment(w.ctx, core.EstateSubject("payments"), "prod"))
	w.must(w.svc.AssignParcel(w.ctx, mustID(t, rName), "payments"))
	w.resolves(qName, "payments", "prod", core.TitleOrphan)
	w.resolves(pName, core.Commons, "", core.TitleOrphan)
}

// estates spec "A loop still has one estate".
func TestLoopIsInTheCommons(t *testing.T) {
	w := newWorld(t, partOf(t, pName, qName), partOf(t, qName, pName))
	w.resolves(pName, core.Commons, "", core.TitleOrphan)
	w.resolves(qName, core.Commons, "", core.TitleOrphan)
}

// Design D1: a source that covers the key and no longer reports what it is
// part of ends the fact, so the key stops following.
func TestUnreportedPartOfIsClosed(t *testing.T) {
	w := accountWorld(t)
	key := partOf(t, keyName, accountName)
	key.PartOf = core.ParcelIdentity{}
	w.setResources(account(t), key)
	w.survey()
	if row, open := w.currentRows(key.Identity)[core.FactPartOf]; open {
		t.Errorf("part-of is still current: %+v", row)
	}
	w.resolves(keyName, core.Commons, "", core.TitleOrphan)
}
