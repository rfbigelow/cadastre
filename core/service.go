package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"
)

// Service is the core query/command API (S2.14, S3.3): the only way
// presentations and modes read or write. It is the single writer of truth —
// every mutation flows through a command here into the persistence port.
type Service struct {
	store Store
}

func NewService(store Store) *Service { return &Service{store: store} }

// ErrUnfinishedSurvey is returned when ingest is attempted on a survey that
// was never finished.
var ErrUnfinishedSurvey = errors.New("survey not finished")

// IngestSurvey is the core ingest command: it computes absence closures —
// subjects last observed in a scope this survey covered but not observed now
// (E6.5) — and persists the survey transactionally through the store.
func (svc *Service) IngestSurvey(ctx context.Context, s *Survey) error {
	if !s.Finished() {
		return ErrUnfinishedSurvey
	}
	open, err := svc.store.OpenExistence(ctx)
	if err != nil {
		return fmt.Errorf("ingest: reading open existence: %w", err)
	}
	observed := make(map[ParcelIdentity]bool)
	for _, o := range s.Observations() {
		if o.Key == FactExistence {
			observed[o.Subject] = true
		}
	}
	var absent []ParcelIdentity
	for _, scope := range s.CoveredScopes() {
		for _, subj := range open[scope] {
			if !observed[subj] {
				absent = append(absent, subj)
			}
		}
	}
	if err := svc.store.SaveSurvey(ctx, s, absent); err != nil {
		return fmt.Errorf("ingest: saving survey: %w", err)
	}
	return nil
}

// RunSurvey conducts a survey through the given surveyors and ingests it:
// the shared path behind scheduled sync and any future on-demand survey
// (S2.31). Surveyors record their own coverage; a scope failure is data, not
// an error.
func (svc *Service) RunSurvey(ctx context.Context, startedAt time.Time, surveyors ...Surveyor) (*Survey, error) {
	s := BeginSurvey(startedAt)
	for _, sv := range surveyors {
		if err := sv.Survey(ctx, s); err != nil {
			return nil, fmt.Errorf("surveying: %w", err)
		}
	}
	s.Finish()
	if err := svc.IngestSurvey(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

// ListParcels derives the parcel list from the currently valid change-log
// facts: exactly the subjects whose existence is asserted, every one in the
// commons with title orphan (parcels spec). No projection is stored.
func (svc *Service) ListParcels(ctx context.Context) ([]Parcel, error) {
	rows, err := svc.store.CurrentFacts(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing parcels: %w", err)
	}
	bySubject := make(map[ParcelIdentity][]FactRow)
	for _, r := range rows {
		bySubject[r.Subject] = append(bySubject[r.Subject], r)
	}
	var parcels []Parcel
	for subj, facts := range bySubject {
		p := Parcel{Identity: subj, Estate: Commons, Title: TitleOrphan}
		exists := false
		for _, f := range facts {
			switch f.Key {
			case FactExistence:
				exists = f.Canonical == Existence(true).Canonical()
			case FactAssetType:
				p.AssetType = AssetType(f.Canonical)
			case FactLocation:
				p.Location = Location(f.Canonical)
			case FactName:
				p.Name = Name(f.Canonical)
			case FactLabels:
				var m map[string]string
				if err := json.Unmarshal([]byte(f.Canonical), &m); err == nil {
					p.Labels = m
				}
			}
		}
		if exists {
			parcels = append(parcels, p)
		}
	}
	sort.Slice(parcels, func(i, j int) bool {
		return parcels[i].Identity.String() < parcels[j].Identity.String()
	})
	return parcels, nil
}

// Freshness reports how current the estate's picture is (S2.17, E3.3).
type Freshness struct {
	Surveyed     bool
	LastSurveyAt time.Time
	Complete     bool
	FailedScopes []Scope
}

// Freshness returns when the estate was last surveyed and what that survey
// covered; Surveyed is false if it never was.
func (svc *Service) Freshness(ctx context.Context) (Freshness, error) {
	meta, err := svc.store.LatestSurvey(ctx)
	if err != nil {
		return Freshness{}, fmt.Errorf("freshness: %w", err)
	}
	if meta == nil {
		return Freshness{}, nil
	}
	failed := meta.FailedScopes()
	sort.Slice(failed, func(i, j int) bool {
		return failed[i].Source < failed[j].Source ||
			(failed[i].Source == failed[j].Source && failed[i].Name < failed[j].Name)
	})
	return Freshness{
		Surveyed:     true,
		LastSurveyAt: meta.StartedAt,
		Complete:     meta.Complete(),
		FailedScopes: failed,
	}, nil
}

// Diff reports what changed between two survey times, straight from the
// change-log (S2.19).
func (svc *Service) Diff(ctx context.Context, from, to time.Time) ([]FactChange, error) {
	return svc.store.Diff(ctx, from, to)
}

// RawPayload returns the evidence recorded for a subject in a given survey.
func (svc *Service) RawPayload(ctx context.Context, subject ParcelIdentity, surveyAt time.Time) ([]byte, error) {
	return svc.store.RawPayload(ctx, subject, surveyAt)
}
