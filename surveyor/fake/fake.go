// Package fake is a surveyor that satisfies the surveyor port without GCP,
// for tests and offline runs (survey spec: "Ingest driven without GCP").
package fake

import (
	"context"
	"sort"

	"github.com/rfbigelow/cadastre/core"
)

// Resource is one fake estate resource to be observed.
type Resource struct {
	Identity    core.ParcelIdentity
	AssetType   core.AssetType
	Location    core.Location
	Name        core.Name
	DisplayName core.DisplayName
	KeyType     core.KeyType
	Labels      core.Labels
	PartOf      core.ParcelIdentity
	Payload     []byte
}

// ScopeContent is what the fake finds in one scope; Fail simulates a scope
// that cannot be surveyed.
type ScopeContent struct {
	Fail      bool
	Resources []Resource
}

// Surveyor observes configured scopes into a survey through the surveyor
// port, exactly as a real surveyor would.
type Surveyor struct {
	Scopes map[string]ScopeContent
}

func (f *Surveyor) Survey(_ context.Context, s *core.Survey) error {
	names := make([]string, 0, len(f.Scopes))
	for n := range f.Scopes {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		scope := core.Scope{Source: core.SourceFake, Name: name}
		content := f.Scopes[name]
		if content.Fail {
			s.MarkFailed(scope)
			continue
		}
		for _, r := range content.Resources {
			s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactExistence, Value: core.Existence(true), Scope: scope})
			if r.AssetType != "" {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactAssetType, Value: r.AssetType, Scope: scope})
			}
			if r.Location != "" {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactLocation, Value: r.Location, Scope: scope})
			}
			if r.Name != "" {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactName, Value: r.Name, Scope: scope})
			}
			if r.DisplayName != "" {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactDisplayName, Value: r.DisplayName, Scope: scope})
			}
			if r.KeyType != "" {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactKeyType, Value: r.KeyType, Scope: scope})
			}
			if r.Labels != nil {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactLabels, Value: r.Labels, Scope: scope})
			}
			if !r.PartOf.IsZero() {
				s.RecordObservation(core.Observation{Subject: r.Identity, Key: core.FactPartOf, Value: r.PartOf, Scope: scope})
			}
			if r.Payload != nil {
				s.RecordPayload(core.RawPayload{Subject: r.Identity, Source: core.SourceFake, Payload: r.Payload})
			}
		}
		s.MarkCovered(scope)
	}
	return nil
}
