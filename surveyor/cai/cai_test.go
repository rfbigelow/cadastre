package cai_test

import (
	"context"
	"testing"
	"time"

	"cloud.google.com/go/asset/apiv1/assetpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/rfbigelow/cadastre/core"
	"github.com/rfbigelow/cadastre/core/rules"
	"github.com/rfbigelow/cadastre/store/memory"
	"github.com/rfbigelow/cadastre/surveyor/cai"
)

// call records one lister invocation for the read-only audit (task 5.2).
type call struct {
	method string
	parent string
}

// stubLister serves scripted responses per parent scope.
type stubLister struct {
	calls     []call
	responses map[string][]stubResponse
}

type stubResponse struct {
	assets []*assetpb.Asset
	next   string
	err    error
}

func (s *stubLister) ListAssetPage(_ context.Context, parent, _ string) ([]*assetpb.Asset, string, error) {
	s.calls = append(s.calls, call{method: "ListAssetPage", parent: parent})
	rs := s.responses[parent]
	if len(rs) == 0 {
		return nil, "", nil
	}
	r := rs[0]
	s.responses[parent] = rs[1:]
	return r.assets, r.next, r.err
}

func vmAsset(name string) *assetpb.Asset {
	data, _ := structpb.NewStruct(map[string]any{
		"name":   "projects/p/zones/us-central1-a/instances/vm",
		"labels": map[string]any{"env": "prod", "team": "me"},
	})
	return &assetpb.Asset{
		Name:      name,
		AssetType: "compute.googleapis.com/Instance",
		Resource:  &assetpb.Resource{Location: "US-Central1-a", Data: data},
	}
}

func runSurvey(t *testing.T, s *cai.Surveyor) *core.Survey {
	t.Helper()
	survey := core.BeginSurvey(time.Date(2026, 8, 29, 12, 0, 0, 0, time.UTC))
	if err := s.Survey(context.Background(), survey); err != nil {
		t.Fatal(err)
	}
	survey.Finish()
	return survey
}

func TestTranslation(t *testing.T) {
	stub := &stubLister{responses: map[string][]stubResponse{
		"projects/p": {{assets: []*assetpb.Asset{vmAsset("//compute.googleapis.com/projects/p/zones/us-central1-a/instances/vm")}}},
	}}
	s := cai.NewWithLister(stub, []string{"projects/p"})
	survey := runSurvey(t, s)

	if !survey.Complete() {
		t.Fatalf("survey should be complete; failed scopes: %v", survey.FailedScopes())
	}
	facts := map[core.FactKey]string{}
	for _, o := range survey.Observations() {
		facts[o.Key] = o.Value.Canonical()
		if o.Scope != (core.Scope{Source: core.SourceCAI, Name: "projects/p"}) {
			t.Errorf("observation scope = %+v", o.Scope)
		}
	}
	if facts[core.FactExistence] != "true" {
		t.Error("existence not observed")
	}
	if facts[core.FactAssetType] != "compute.googleapis.com/Instance" {
		t.Errorf("asset type = %s", facts[core.FactAssetType])
	}
	if facts[core.FactLocation] != "us-central1-a" {
		t.Errorf("location must be normalized lowercase; got %s", facts[core.FactLocation])
	}
	if facts[core.FactName] != "vm" {
		t.Errorf("name = %s", facts[core.FactName])
	}
	if facts[core.FactLabels] != (core.Labels{"env": "prod", "team": "me"}).Canonical() {
		t.Errorf("labels = %s", facts[core.FactLabels])
	}
	if len(survey.Payloads()) != 1 {
		t.Errorf("raw payload not recorded")
	}
}

func TestThrottledThenRetried(t *testing.T) {
	stub := &stubLister{responses: map[string][]stubResponse{
		"projects/p": {
			{err: status.Error(codes.ResourceExhausted, "throttled")},
			{assets: []*assetpb.Asset{vmAsset("//compute.googleapis.com/projects/p/zones/us-central1-a/instances/vm")}},
		},
	}}
	s := cai.NewWithLister(stub, []string{"projects/p"})
	s.SetRetryDelay(time.Millisecond)
	survey := runSurvey(t, s)

	if !survey.Complete() {
		t.Fatal("throttled-then-successful scope must end covered")
	}
	if len(survey.Observations()) == 0 {
		t.Error("observations from the retried page must be recorded")
	}
	if len(stub.calls) != 2 {
		t.Errorf("got %d calls, want 2 (initial + retry)", len(stub.calls))
	}
}

func TestFailedScopeYieldsPartialSurvey(t *testing.T) {
	stub := &stubLister{responses: map[string][]stubResponse{
		"projects/ok":   {{assets: []*assetpb.Asset{vmAsset("//compute.googleapis.com/projects/ok/zones/z/instances/vm")}}},
		"projects/gone": {{err: status.Error(codes.PermissionDenied, "nope")}},
	}}
	s := cai.NewWithLister(stub, []string{"projects/ok", "projects/gone"})
	s.SetRetryDelay(time.Millisecond)
	survey := runSurvey(t, s)

	if survey.Complete() {
		t.Fatal("a permanently failed scope must yield a partial survey")
	}
	failed := survey.FailedScopes()
	if len(failed) != 1 || failed[0].Name != "projects/gone" {
		t.Errorf("failed scopes = %v", failed)
	}
	if len(survey.Observations()) == 0 {
		t.Error("the healthy scope must still be surveyed")
	}
}

// Read-only audit (E6.1, task 5.2): the surveyor's only API surface is the
// Lister seam (compile-time), and at runtime only list calls are made.
func TestOnlyReadMethodsInvoked(t *testing.T) {
	stub := &stubLister{responses: map[string][]stubResponse{
		"projects/p": {{assets: []*assetpb.Asset{vmAsset("//compute.googleapis.com/projects/p/zones/z/instances/vm")}}},
	}}
	s := cai.NewWithLister(stub, []string{"projects/p"})
	runSurvey(t, s)
	for _, c := range stub.calls {
		if c.method != "ListAssetPage" {
			t.Errorf("non-read call observed: %s", c.method)
		}
	}
}

const accountName = "//iam.googleapis.com/projects/p/serviceAccounts/1"

// surveyOne surveys a single asset of the given type and data, and returns
// its observed facts.
func surveyOne(t *testing.T, assetType string, data map[string]any) map[core.FactKey]string {
	t.Helper()
	st, err := structpb.NewStruct(data)
	if err != nil {
		t.Fatal(err)
	}
	stub := &stubLister{responses: map[string][]stubResponse{"projects/p": {{assets: []*assetpb.Asset{{
		Name: "//example.googleapis.com/projects/p/things/1234567890", AssetType: assetType,
		Resource: &assetpb.Resource{Data: st, Parent: accountName},
	}}}}}}
	survey := runSurvey(t, cai.NewWithLister(stub, []string{"projects/p"}))
	if !survey.Complete() {
		t.Fatal("survey should be complete")
	}
	facts := map[core.FactKey]string{}
	for _, o := range survey.Observations() {
		facts[o.Key] = o.Value.Canonical()
	}
	return facts
}

// observation-store spec "Display name is stored beside the name" and "Blank
// display name is not stored" (surveyor part). A non-string is ignored.
func TestDisplayNameObserved(t *testing.T) {
	for name, c := range map[string]struct {
		data map[string]any
		want string // "" means not observed
	}{
		"present":    {map[string]any{"displayName": " Training images "}, "Training images"},
		"missing":    {map[string]any{}, ""},
		"empty":      {map[string]any{"displayName": ""}, ""},
		"whitespace": {map[string]any{"displayName": " \t\n"}, ""},
		"non-string": {map[string]any{"displayName": map[string]any{"text": "x"}}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			facts := surveyOne(t, "aiplatform.googleapis.com/Dataset", c.data)
			got, observed := facts[core.FactDisplayName]
			if got != c.want || observed != (c.want != "") {
				t.Errorf("display name = %q (observed %v), want %q", got, observed, c.want)
			}
			if facts[core.FactName] != "1234567890" {
				t.Errorf("name = %q, want it unaffected", facts[core.FactName])
			}
		})
	}
}

// survey spec "Service account keys are observed whatever their type": all
// four scenarios.
func TestServiceAccountKeyType(t *testing.T) {
	const key = "iam.googleapis.com/ServiceAccountKey"
	for name, c := range map[string]struct {
		assetType string
		data      map[string]any
		want      string // "" means not observed
	}{
		"system-managed":   {key, map[string]any{"keyType": "SYSTEM_MANAGED"}, "system-managed"},
		"user-managed":     {key, map[string]any{"keyType": "USER_MANAGED"}, "user-managed"},
		"missing":          {key, map[string]any{}, ""},
		"empty":            {key, map[string]any{"keyType": ""}, ""},
		"unspecified":      {key, map[string]any{"keyType": "KEY_TYPE_UNSPECIFIED"}, ""},
		"other asset type": {"example.googleapis.com/Thing", map[string]any{"keyType": "USER_MANAGED"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			facts := surveyOne(t, c.assetType, c.data)
			if facts[core.FactExistence] != "true" {
				t.Error("the resource must be observed whatever its key type")
			}
			got, observed := facts[core.FactKeyType]
			if got != c.want || observed != (c.want != "") {
				t.Errorf("key type = %q (observed %v), want %q", got, observed, c.want)
			}
		})
	}
}

const listedVM = "//compute.googleapis.com/projects/p/zones/z/instances/listed"

// withoutData is an asset the source lists without its resource data.
func withoutData() *assetpb.Asset {
	return &assetpb.Asset{Name: listedVM, AssetType: "compute.googleapis.com/Instance"}
}

// survey spec "Other resources are still observed".
func TestMissingDataFailsScopeButObservesTheRest(t *testing.T) {
	const complete = "//compute.googleapis.com/projects/p/zones/us-central1-a/instances/vm"
	stub := &stubLister{responses: map[string][]stubResponse{"projects/p": {
		{assets: []*assetpb.Asset{withoutData()}, next: "page-2"},
		{assets: []*assetpb.Asset{vmAsset(complete)}},
	}}}
	survey := runSurvey(t, cai.NewWithLister(stub, []string{"projects/p"}))

	if failed := survey.FailedScopes(); len(failed) != 1 || failed[0].Name != "projects/p" {
		t.Errorf("failed scopes = %v, want projects/p", failed)
	}
	facts := map[string]map[core.FactKey]bool{}
	for _, o := range survey.Observations() {
		if facts[o.Subject.String()] == nil {
			facts[o.Subject.String()] = map[core.FactKey]bool{}
		}
		facts[o.Subject.String()][o.Key] = true
	}
	if !facts[listedVM][core.FactExistence] {
		t.Error("the resource without data must still be observed to exist")
	}
	for _, k := range []core.FactKey{core.FactExistence, core.FactAssetType, core.FactLocation, core.FactName, core.FactLabels} {
		if !facts[complete][k] {
			t.Errorf("%s of the complete resource not observed", k)
		}
	}
}

// survey spec "Data without optional fields is complete".
func TestDataWithoutLabelsCoversScope(t *testing.T) {
	data, _ := structpb.NewStruct(map[string]any{"name": "vm"})
	a := withoutData()
	a.Resource = &assetpb.Resource{Data: data}
	stub := &stubLister{responses: map[string][]stubResponse{"projects/p": {{assets: []*assetpb.Asset{a}}}}}
	if survey := runSurvey(t, cai.NewWithLister(stub, []string{"projects/p"})); !survey.Complete() {
		t.Error("a resource with no labels must not fail its scope")
	}
}

// survey spec "Missing data does not read as removed facts", through the
// service. The last survey shows that labels do close once data returns
// without them.
func TestMissingDataDoesNotRemoveFacts(t *testing.T) {
	ctx := context.Background()
	svc := core.NewService(memory.New(), memory.NewDecisionLog(), rules.Starter(), core.StarterSuppliers(core.SourceCAI))
	unlabeled := vmAsset(listedVM)
	delete(unlabeled.Resource.Data.Fields, "labels")
	at := time.Date(2026, 8, 29, 12, 0, 0, 0, time.UTC)

	for i, c := range []struct {
		name     string
		asset    *assetpb.Asset
		complete bool
		labels   int
	}{
		{"labeled", vmAsset(listedVM), true, 2},
		{"without data", withoutData(), false, 2},
		{"unlabeled", unlabeled, true, 0},
	} {
		stub := &stubLister{responses: map[string][]stubResponse{"projects/p": {{assets: []*assetpb.Asset{c.asset}}}}}
		survey, err := svc.RunSurvey(ctx, at.Add(time.Duration(i)*time.Hour), cai.NewWithLister(stub, []string{"projects/p"}))
		if err != nil {
			t.Fatal(err)
		}
		if survey.Complete() != c.complete {
			t.Errorf("%s: complete = %v, want %v", c.name, survey.Complete(), c.complete)
		}
		ps, err := svc.ListParcels(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(ps) != 1 || len(ps[0].Labels) != c.labels {
			t.Errorf("%s: parcels = %+v, want one with %d labels", c.name, ps, c.labels)
		}
	}
}

// keyAsset is a service account key whose reported parent is parent.
func keyAsset(parent string) *assetpb.Asset {
	data, _ := structpb.NewStruct(map[string]any{"keyType": "SYSTEM_MANAGED"})
	return &assetpb.Asset{
		Name: accountName + "/keys/k", AssetType: "iam.googleapis.com/ServiceAccountKey",
		Resource: &assetpb.Resource{Parent: parent, Data: data},
	}
}

// survey spec "Key is part of its service account" and "Other parents are not
// recorded".
func TestOnlyKeysArePartOfTheirParent(t *testing.T) {
	facts := surveyOne(t, "iam.googleapis.com/ServiceAccountKey", map[string]any{})
	if got := facts[core.FactPartOf]; got != accountName {
		t.Errorf("key is part of %q, want %s", got, accountName)
	}
	facts = surveyOne(t, "storage.googleapis.com/Bucket", map[string]any{})
	if got, ok := facts[core.FactPartOf]; ok {
		t.Errorf("bucket is part of %q, want nothing", got)
	}
}

// survey spec "Missing parent is not guessed". A parent that is not a full
// resource name is no parent.
func TestMissingParentFailsScopeButObservesTheRest(t *testing.T) {
	for _, parent := range []string{"", "projects/p/serviceAccounts/1"} {
		stub := &stubLister{responses: map[string][]stubResponse{"projects/p": {
			{assets: []*assetpb.Asset{keyAsset(parent)}, next: "page-2"},
			{assets: []*assetpb.Asset{vmAsset(listedVM)}},
		}}}
		survey := runSurvey(t, cai.NewWithLister(stub, []string{"projects/p"}))
		if failed := survey.FailedScopes(); len(failed) != 1 || failed[0].Name != "projects/p" {
			t.Errorf("parent %q: failed scopes = %v, want projects/p", parent, failed)
		}
		exists := map[string]bool{}
		for _, o := range survey.Observations() {
			if o.Key == core.FactExistence {
				exists[o.Subject.String()] = true
			}
			if o.Key == core.FactPartOf {
				t.Errorf("parent %q: %s observed as part of %s", parent, o.Subject, o.Value.Canonical())
			}
		}
		if !exists[accountName+"/keys/k"] || !exists[listedVM] {
			t.Errorf("parent %q: observed %v, want the key and the instance", parent, exists)
		}
	}
}

// survey spec "Missing parent does not detach a key", through the service.
func TestMissingParentDoesNotDetachKey(t *testing.T) {
	ctx := context.Background()
	svc := core.NewService(memory.New(), memory.NewDecisionLog(), rules.Starter(), core.StarterSuppliers(core.SourceCAI))
	at := time.Date(2026, 8, 29, 12, 0, 0, 0, time.UTC)
	data, _ := structpb.NewStruct(map[string]any{})
	account := &assetpb.Asset{Name: accountName, AssetType: "iam.googleapis.com/ServiceAccount", Resource: &assetpb.Resource{Data: data}}
	survey := func(parent string) {
		t.Helper()
		at = at.Add(time.Hour)
		stub := &stubLister{responses: map[string][]stubResponse{"projects/p": {{assets: []*assetpb.Asset{account, keyAsset(parent)}}}}}
		if _, err := svc.RunSurvey(ctx, at, cai.NewWithLister(stub, []string{"projects/p"})); err != nil {
			t.Fatal(err)
		}
	}
	survey(accountName)
	if _, err := svc.DeclareEstate(ctx, "payments"); err != nil {
		t.Fatal(err)
	}
	id, err := core.NewParcelIdentity(accountName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AssignParcel(ctx, id, "payments"); err != nil {
		t.Fatal(err)
	}
	survey("")
	e, err := svc.Estate(ctx, "payments")
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Status.Members) != 2 {
		t.Errorf("payments members = %v, want the account and its key", e.Status.Members)
	}
}
