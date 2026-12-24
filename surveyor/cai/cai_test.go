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
		Resource: &assetpb.Resource{Data: st},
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
