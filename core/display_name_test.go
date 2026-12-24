package core_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

const saKeyType = "iam.googleapis.com/ServiceAccountKey"

// parcelsByID indexes the parcel query's result.
func (w *world) parcelsByID() map[core.ParcelIdentity]core.Parcel {
	w.t.Helper()
	ps, err := w.svc.ListParcels(w.ctx)
	if err != nil {
		w.t.Fatal(err)
	}
	out := map[core.ParcelIdentity]core.Parcel{}
	for _, p := range ps {
		out[p.Identity] = p
	}
	return out
}

// Design D2: trimmed, but case and inner spacing are the owner's.
func TestDisplayNameNormalization(t *testing.T) {
	for raw, want := range map[string]core.DisplayName{
		"  Training  Images\n": "Training  Images",
		"":                     "",
		" \t\n":                "",
	} {
		if got := core.NewDisplayName(raw); got != want {
			t.Errorf("NewDisplayName(%q) = %q, want %q", raw, got, want)
		}
	}
}

// Both facts are in the supplier table, so a covered parcel without them
// reads as absent, not unobservable (E6.5).
func TestUnobservedNewFactsReadAsAbsent(t *testing.T) {
	p := mustID(t, pName)
	ev := core.NewEvaluator(stubView{parcels: []core.ParcelIdentity{p}}, parcelRows(t, pName, "", nil), fakeSuppliers, nil)
	for _, key := range []core.FactKey{core.FactDisplayName, core.FactKeyType} {
		e := ev.Evaluate(readsKeyRule{key: key}, core.ParcelSubject(p), nil)
		if e.Result == core.ResultUnknown {
			t.Errorf("%s: result unknown, want a verdict", key)
		}
		found := false
		for _, tu := range e.Evidence {
			if tu.Fact == "observed/"+string(key) {
				found = true
				if tu.State != core.ReadAbsent {
					t.Errorf("%s: read state %s, want absent", key, tu.State)
				}
			}
		}
		if !found {
			t.Errorf("%s: the read was not recorded", key)
		}
	}
}

// parcels spec "Observed values are returned".
func TestParcelsCarryDisplayNameAndKeyType(t *testing.T) {
	named := res(t, pName, "us-central1", nil)
	named.DisplayName = "Training images"
	key := res(t, qName, "", nil)
	key.AssetType, key.KeyType = saKeyType, "system-managed"
	w := newWorld(t, named, key)

	ps := w.parcelsByID()
	if p := ps[named.Identity]; p.DisplayName != "Training images" || p.KeyType != "" {
		t.Errorf("named parcel: display name %q, key type %q", p.DisplayName, p.KeyType)
	}
	if p := ps[key.Identity]; p.DisplayName != "" || p.KeyType != "system-managed" {
		t.Errorf("key: display name %q, key type %q", p.DisplayName, p.KeyType)
	}
}

// parcels spec "Parcels surveyed before the facts existed".
func TestParcelsWithoutNewFactsAreIntact(t *testing.T) {
	r := res(t, pName, "us-central1", core.Labels{"env": "prod"})
	w := newWorld(t, r)
	want := core.Parcel{
		Identity: r.Identity, Estate: core.Commons, Title: core.TitleOrphan,
		AssetType: r.AssetType, Location: r.Location, Name: r.Name, Labels: r.Labels,
	}
	if got := w.parcelsByID()[r.Identity]; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// parcels spec "Decisions hold when the facts first appear".
func TestDecisionsHoldWhenNewFactsAppear(t *testing.T) {
	r := res(t, pName, "us-central1", nil)
	w := newWorld(t, r)
	id := conformanceID(core.ParcelSubject(r.Identity), "parcel-assigned")
	w.must(w.adjudicate(id, core.OutcomeWaive, time.Time{}))
	fingerprint, before := w.mustCurrent(id).Fingerprint, w.parcelsByID()[r.Identity]

	r.DisplayName, r.KeyType = "Training images", "system-managed"
	w.setResources(r)
	w.survey()

	if f := w.mustCurrent(id); f.State != core.StateResolved || f.Fingerprint != fingerprint {
		t.Errorf("state %s, fingerprint %s; want resolved, %s", f.State, f.Fingerprint, fingerprint)
	}
	after := w.parcelsByID()[r.Identity]
	if after.DisplayName != "Training images" || after.KeyType != "system-managed" {
		t.Fatalf("the second survey must observe the new facts: %+v", after)
	}
	if after.Estate != before.Estate || after.Title != before.Title || after.Environment != before.Environment {
		t.Errorf("classification changed:\nbefore %+v\nafter  %+v", before, after)
	}
}

// parcels spec "System-managed key is an ordinary parcel".
func TestSystemManagedKeyIsAnOrdinaryParcel(t *testing.T) {
	key := fake.Resource{Identity: mustID(t, pName), AssetType: saKeyType, KeyType: "system-managed"}
	w := newWorld(t, key)
	if p := w.parcelsByID()[key.Identity]; p.Estate != core.Commons || p.Title != core.TitleOrphan {
		t.Errorf("got %+v, want an orphan in the commons", p)
	}
	fs, err := w.svc.Findings(w.ctx, core.FindingFilter{IncludeResolved: true})
	if err != nil {
		t.Fatal(err)
	}
	open := map[core.FindingID]bool{}
	for _, f := range fs {
		open[f.ID] = f.State == core.StateOpen
	}
	s := core.ParcelSubject(key.Identity)
	if len(fs) != 2 || !open[conformanceID(s, "parcel-assigned")] || !open[conformanceID(s, "environment-set")] {
		t.Errorf("want exactly parcel-assigned and environment-set, open; got %+v", fs)
	}
}

// observation-store spec "Display name is stored beside the name" and
// "Renaming a display name is a change".
func TestDisplayNameInTheChangeLog(t *testing.T) {
	r := res(t, pName, "us-central1", nil)
	r.Name, r.DisplayName = "1234567890", "Training images"
	w := newWorld(t, r)
	first := w.now

	rows, err := w.store.CurrentFacts(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[core.FactKey]string{}
	for _, row := range rows {
		got[row.Key] = row.Canonical
	}
	if got[core.FactName] != "1234567890" || got[core.FactDisplayName] != "Training images" {
		t.Errorf("stored name %q, display name %q", got[core.FactName], got[core.FactDisplayName])
	}

	r.DisplayName = "Validation images"
	w.setResources(r)
	w.survey()
	diff, err := w.svc.Diff(w.ctx, first, w.now)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.FactChange{{Subject: r.Identity, Key: core.FactDisplayName, Old: "Training images", New: "Validation images"}}
	if !reflect.DeepEqual(diff, want) {
		t.Errorf("diff = %+v, want %+v", diff, want)
	}
}
