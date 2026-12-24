package core_test

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/surveyor/fake"
)

// checkPartition asserts every currently existing parcel is a member of
// exactly one estate in the estates query, and the members of all estates
// together are exactly the existing parcels (E6.2).
func checkPartition(t *testing.T, w *world, step int) {
	t.Helper()
	es, err := w.svc.Estates(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, e := range es {
		for _, m := range e.Status.Members {
			count[m.String()]++
		}
	}
	listed, err := w.svc.ListParcels(w.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range listed {
		if count[p.Identity.String()] != 1 {
			t.Fatalf("step %d: parcel %s is in %d estates", step, p.Identity, count[p.Identity.String()])
		}
		delete(count, p.Identity.String())
	}
	if len(count) != 0 {
		t.Fatalf("step %d: estates list non-existing parcels %v", step, count)
	}
}

// checkAppendOnly asserts the log only grew and every earlier decision is
// unchanged (E6.3).
func checkAppendOnly(t *testing.T, before, after []core.Decision, step int) {
	t.Helper()
	if len(after) < len(before) {
		t.Fatalf("step %d: log shrank from %d to %d", step, len(before), len(after))
	}
	if !reflect.DeepEqual(before, after[:len(before)]) {
		t.Fatalf("step %d: a logged decision disappeared or changed", step)
	}
}

// estates spec "Partition holds under any command sequence" (S6.3) and
// adjudication spec "No deletion path" (E6.3).
func TestPartitionAndAppendOnlyUnderRandomCommands(t *testing.T) {
	names := []string{pName, qName, rName, "//compute.googleapis.com/projects/p/instances/d",
		"//compute.googleapis.com/projects/p/instances/e", "//compute.googleapis.com/projects/p/instances/f"}
	all := make([]fake.Resource, len(names))
	for i, n := range names {
		all[i] = res(t, n, []string{"us-central1", "us-west1", "global", "europe-west1", "", ""}[i], core.Labels{"estate": []string{"payments", "billing", "nope", "", "", ""}[i]})
	}
	// r and d are part of each other, e of p, and f of itself.
	for part, whole := range map[int]int{2: 3, 3: 2, 4: 0, 5: 5} {
		all[part].PartOf = all[whole].Identity
	}
	estates := []core.EstateName{"payments", "billing", "ledger", "commons", "undeclared", ""}
	titles := []core.Title{core.TitleDeliberatelyMine, core.TitleAutoCreated, core.TitleOrphan, "bogus"}
	envs := []core.Environment{"prod", "dev", "", "experiment"}
	outcomes := []core.Outcome{core.OutcomeAcceptReality, core.OutcomeAcceptModel, core.OutcomeWaive, "nonsense"}

	appended, adjudicated, followed := 0, 0, 0
	for seed := int64(1); seed <= 25; seed++ {
		rng := rand.New(rand.NewSource(seed))
		w := newWorld(t, all...)
		pick := func(n int) int { return rng.Intn(n) }
		subject := func() core.Subject {
			if pick(3) == 0 {
				return core.EstateSubject(estates[pick(len(estates))])
			}
			return core.ParcelSubject(mustID(t, names[pick(len(names))]))
		}
		for step := 0; step < 60; step++ {
			before := w.decisions()
			w.now = w.now.Add(time.Minute)
			switch pick(7) {
			case 0:
				_, _ = w.svc.DeclareEstate(w.ctx, estates[pick(len(estates))])
			case 1, 2:
				_, _ = w.svc.AssignParcel(w.ctx, mustID(t, names[pick(len(names))]), estates[pick(len(estates))])
			case 3:
				_, _ = w.svc.SetEnvironment(w.ctx, subject(), envs[pick(len(envs))])
			case 4:
				_, _ = w.svc.SetTitle(w.ctx, subject(), titles[pick(len(titles))])
			case 5:
				fs, err := w.svc.Findings(w.ctx, core.FindingFilter{IncludeResolved: true})
				if err != nil {
					t.Fatal(err)
				}
				a := core.Adjudication{Outcome: outcomes[pick(len(outcomes))], Reason: "random", Fingerprint: "stale"}
				if len(fs) > 0 {
					f := fs[pick(len(fs))]
					a.Finding = f.ID
					if pick(4) > 0 {
						a.Fingerprint = f.Fingerprint
					}
				}
				_, _ = w.svc.Adjudicate(w.ctx, a)
			case 6:
				// Re-survey a random subset, so the set of existing parcels
				// changes under the commands too.
				var rs []fake.Resource
				for _, r := range all {
					if pick(4) > 0 {
						rs = append(rs, r)
					}
				}
				w.setResources(rs...)
				w.survey()
			}
			after := w.decisions()
			appended += len(after) - len(before)
			for _, d := range after[len(before):] {
				if d.Kind == core.DecideAdjudicate || d.Outcome != "" {
					adjudicated++
				}
			}
			checkAppendOnly(t, before, after, step)
			checkPartition(t, w, step)
			out, err := w.svc.Reconcile(w.ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range out.Register.Parcels() {
				if _, own := out.Register.Record(core.ParcelSubject(p), core.FactMembership); !own && out.Register.Membership(p) != core.Commons {
					followed++
				}
			}
			if !sort.SliceIsSorted(after, func(i, j int) bool { return after[i].Seq < after[j].Seq }) {
				t.Fatalf("seed %d step %d: log out of sequence order", seed, step)
			}
		}
	}
	if followed == 0 {
		t.Error("the random sequences must include parcels that follow another")
	}
	if appended == 0 || adjudicated == 0 {
		t.Errorf("the random sequences must exercise accepted commands, adjudications included; appended %d, adjudicated %d", appended, adjudicated)
	}
}
