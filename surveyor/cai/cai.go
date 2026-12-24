// Package cai is the Cloud Asset Inventory surveyor: the primary input
// adapter, translating CAI assets into observations behind the surveyor port
// (S2.15, S3.4). Strictly read-only (E6.1): the only API surface used is
// asset listing.
package cai

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	asset "cloud.google.com/go/asset/apiv1"
	"cloud.google.com/go/asset/apiv1/assetpb"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/rfbigelow/cadastre/core"
)

// Lister is the one API surface the surveyor uses: fetching one page of
// assets for a parent scope. Keeping it this narrow makes the read-only
// guarantee inspectable and the surveyor testable without GCP (task 5.2).
type Lister interface {
	ListAssetPage(ctx context.Context, parent, pageToken string) (assets []*assetpb.Asset, nextToken string, err error)
}

// Surveyor surveys configured CAI parent scopes (projects/x, folders/y,
// organizations/z) into a running survey.
type Surveyor struct {
	lister     Lister
	scopes     []string
	maxRetries int
	retryDelay time.Duration
}

// New opens a CAI-backed surveyor using Application Default Credentials.
func New(ctx context.Context, scopes []string) (*Surveyor, error) {
	c, err := asset.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("cai: opening asset client: %w", err)
	}
	return NewWithLister(&gcpLister{client: c}, scopes), nil
}

// NewWithLister wires an explicit lister; used by tests and New alike.
func NewWithLister(l Lister, scopes []string) *Surveyor {
	return &Surveyor{lister: l, scopes: scopes, maxRetries: 4, retryDelay: time.Second}
}

// SetRetryDelay adjusts the base backoff delay (tests use a tiny one).
func (s *Surveyor) SetRetryDelay(d time.Duration) { s.retryDelay = d }

// Survey observes every configured scope. A scope that fails permanently is
// marked failed and the rest continue (survey spec: one failing scope does
// not abort the survey).
func (s *Surveyor) Survey(ctx context.Context, survey *core.Survey) error {
	for _, parent := range s.scopes {
		scope := core.Scope{Source: core.SourceCAI, Name: parent}
		if err := s.surveyScope(ctx, survey, parent, scope); err != nil {
			survey.MarkFailed(scope)
			continue
		}
		survey.MarkCovered(scope)
	}
	return nil
}

// errMissingData fails a scope that lists a resource without its data: the
// resource's labels and other facts were not observed, which must not read as
// their having been removed (E6.5).
var errMissingData = errors.New("cai: a resource was listed without its data")

// errMissingParent fails a scope that lists a service account key without its
// parent. A key always has an account, so the parent was not observed; were
// the scope covered, the key would leave its account's estate (E6.5).
var errMissingParent = errors.New("cai: a service account key was listed without its parent")

// surveyScope observes every page of one scope. A resource listed incompletely
// fails the scope only once the rest of it has been observed.
func (s *Surveyor) surveyScope(ctx context.Context, survey *core.Survey, parent string, scope core.Scope) error {
	var incomplete error
	token := ""
	for {
		assets, next, err := s.listPageRetrying(ctx, parent, token)
		if err != nil {
			return err
		}
		for _, a := range assets {
			if err := observe(survey, scope, a); err != nil {
				return err
			}
			if a.GetResource().GetData() == nil {
				incomplete = errMissingData
			}
			if _, ok := accountOf(a); !ok && a.GetAssetType() == serviceAccountKeyType {
				incomplete = errMissingParent
			}
		}
		if next == "" {
			return incomplete
		}
		token = next
	}
}

// listPageRetrying retries throttled or transiently unavailable page fetches
// with exponential backoff (E3.5).
func (s *Surveyor) listPageRetrying(ctx context.Context, parent, token string) ([]*assetpb.Asset, string, error) {
	delay := s.retryDelay
	var lastErr error
	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, "", ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
		}
		assets, next, err := s.lister.ListAssetPage(ctx, parent, token)
		if err == nil {
			return assets, next, nil
		}
		if !retryable(err) {
			return nil, "", err
		}
		lastErr = err
	}
	return nil, "", fmt.Errorf("cai: %s: retries exhausted: %w", parent, lastErr)
}

func retryable(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	return st.Code() == codes.ResourceExhausted || st.Code() == codes.Unavailable
}

// observe translates one CAI asset into starter-vocabulary observations plus
// its raw payload (S2.15, S2.19).
func observe(survey *core.Survey, scope core.Scope, a *assetpb.Asset) error {
	subject, err := core.NewParcelIdentity(a.GetName())
	if err != nil {
		return fmt.Errorf("cai: asset name %q: %w", a.GetName(), err)
	}
	record := func(key core.FactKey, v core.Value) {
		survey.RecordObservation(core.Observation{Subject: subject, Key: key, Value: v, Scope: scope})
	}
	record(core.FactExistence, core.Existence(true))
	if t := a.GetAssetType(); t != "" {
		record(core.FactAssetType, core.AssetType(t))
	}
	data := a.GetResource().GetData()
	if loc := a.GetResource().GetLocation(); loc != "" {
		record(core.FactLocation, core.NewLocation(loc))
	}
	if name := nameFrom(a, data); name != "" {
		record(core.FactName, core.Name(name))
	}
	if dn := core.NewDisplayName(data.GetFields()["displayName"].GetStringValue()); dn != "" {
		record(core.FactDisplayName, dn)
	}
	if a.GetAssetType() == serviceAccountKeyType {
		if kt := keyTypeFrom(data); kt != "" {
			record(core.FactKeyType, kt)
		}
	}
	if account, ok := accountOf(a); ok {
		record(core.FactPartOf, account)
	}
	if labels := labelsFrom(data); labels != nil {
		record(core.FactLabels, labels)
	}
	payload, err := protojson.Marshal(a)
	if err != nil {
		return fmt.Errorf("cai: marshaling payload for %s: %w", subject, err)
	}
	survey.RecordPayload(core.RawPayload{Subject: subject, Source: core.SourceCAI, Payload: payload})
	return nil
}

// nameFrom prefers the resource's own name field; either way the last path
// segment is the parcel's name.
func nameFrom(a *assetpb.Asset, data *structpb.Struct) string {
	if data != nil {
		if v, ok := data.GetFields()["name"]; ok {
			if s := v.GetStringValue(); s != "" {
				return path.Base(s)
			}
		}
	}
	return path.Base(a.GetName())
}

// serviceAccountKeyType is the only asset type whose keyType field and parent
// are read. Other types may use keyType for something else, and most report the
// project as their parent, which they must not follow.
const serviceAccountKeyType = "iam.googleapis.com/ServiceAccountKey"

// keyTypeFrom translates a service account key's keyType, e.g. SYSTEM_MANAGED
// to system-managed. A missing or unspecified type yields "": it is not
// observed, and never assumed to be user-managed (E6.5).
func keyTypeFrom(data *structpb.Struct) core.KeyType {
	raw := strings.TrimSpace(data.GetFields()["keyType"].GetStringValue())
	if raw == "KEY_TYPE_UNSPECIFIED" {
		return ""
	}
	return core.KeyType(strings.ReplaceAll(strings.ToLower(raw), "_", "-"))
}

// accountOf returns the service account a key is part of, from the parent the
// source reports. It is false for any other asset type, and for a key whose
// parent is missing or not a full resource name.
func accountOf(a *assetpb.Asset) (core.ParcelIdentity, bool) {
	if a.GetAssetType() != serviceAccountKeyType {
		return core.ParcelIdentity{}, false
	}
	id, err := core.NewParcelIdentity(a.GetResource().GetParent())
	return id, err == nil
}

func labelsFrom(data *structpb.Struct) core.Labels {
	if data == nil {
		return nil
	}
	lv, ok := data.GetFields()["labels"]
	if !ok {
		return nil
	}
	sv := lv.GetStructValue()
	if sv == nil {
		return nil
	}
	out := core.Labels{}
	for k, v := range sv.GetFields() {
		out[k] = v.GetStringValue()
	}
	return out
}

// gcpLister adapts the generated asset client to the Lister seam.
type gcpLister struct {
	client *asset.Client
}

func (g *gcpLister) ListAssetPage(ctx context.Context, parent, pageToken string) ([]*assetpb.Asset, string, error) {
	it := g.client.ListAssets(ctx, &assetpb.ListAssetsRequest{
		Parent:      parent,
		ContentType: assetpb.ContentType_RESOURCE,
		PageSize:    500,
	})
	pager := iterator.NewPager(it, 500, pageToken)
	var assets []*assetpb.Asset
	next, err := pager.NextPage(&assets)
	if err != nil {
		return nil, "", err
	}
	return assets, next, nil
}
