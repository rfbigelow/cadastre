package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Service is the core query/command API (S2.14, S3.3): the only way
// presentations and modes read or write. It is the single writer of truth —
// every mutation flows through a command here into one of the two
// ground-truth ports: the observation store or the decision log.
type Service struct {
	store     Store
	decisions DecisionLog
	rules     []Rule
	suppliers Suppliers
	now       func() time.Time
}

// Option configures a Service.
type Option func(*Service)

// WithClock sets the clock commands stamp decisions with and queries pass to
// reconciliation as "now" (waiver expiry). The default is time.Now.
func WithClock(now func() time.Time) Option { return func(s *Service) { s.now = now } }

// NewService wires the core API to its ports and the engine's static
// inputs: the conformance rules and the fact-supplier table (design D5, D9).
func NewService(store Store, decisions DecisionLog, rules []Rule, suppliers Suppliers, opts ...Option) *Service {
	svc := &Service{
		store:     store,
		decisions: decisions,
		rules:     append([]Rule(nil), rules...),
		suppliers: suppliers,
		now:       time.Now,
	}
	for _, o := range opts {
		o(svc)
	}
	return svc
}

// ErrUnfinishedSurvey is returned when ingest is attempted on a survey that
// was never finished.
var ErrUnfinishedSurvey = errors.New("survey not finished")

// IngestSurvey is the core ingest command: it computes absence closures —
// subjects last observed in a scope this survey covered but not observed now
// (E6.5) — and the facts its sources stopped reporting, and persists the
// survey transactionally through the store.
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
	// Read outside SaveSurvey's transaction: safe while only one sync writes at
	// a time. Concurrent syncs would have to read and close in one transaction.
	current, err := svc.store.CurrentFacts(ctx)
	if err != nil {
		return fmt.Errorf("ingest: reading current facts: %w", err)
	}
	if err := svc.store.SaveSurvey(ctx, s, absent, unreportedFacts(s, current, svc.suppliers)); err != nil {
		return fmt.Errorf("ingest: saving survey: %w", err)
	}
	return nil
}

// unreportedFacts lists the current facts the survey shows are gone: their
// source observed the parcel in a scope it covered and did not report them
// (close-unreported-facts D2). A parcel seen only in a failed scope proves
// nothing (E6.5), and neither does a fact its source is not known to supply,
// which a newer version may have recorded. Existence is left to the absence
// closures.
func unreportedFacts(s *Survey, current []FactRow, suppliers Suppliers) []SurveyedFact {
	type sighting struct {
		source  Source
		subject ParcelIdentity
	}
	coverage := s.Coverage()
	seen := make(map[sighting]bool)
	reported := make(map[SurveyedFact]bool)
	for _, o := range s.Observations() {
		reported[SurveyedFact{o.Subject, o.Key}] = true
		if o.Key == FactExistence && coverage[o.Scope] == Covered {
			seen[sighting{o.Scope.Source, o.Subject}] = true
		}
	}
	var out []SurveyedFact
	for _, row := range current {
		ref := SurveyedFact{row.Subject, row.Key}
		if row.Key != FactExistence && !reported[ref] &&
			seen[sighting{row.Scope.Source, row.Subject}] &&
			suppliers.supplies(row.Scope.Source, row.Key) {
			out = append(out, ref)
		}
	}
	return out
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
// facts joined with the register (parcels spec): exactly the subjects whose
// existence is asserted, each with the estate, title, and effective
// environment the register resolves. No projection is stored.
func (svc *Service) ListParcels(ctx context.Context) ([]Parcel, error) {
	parcels, _, err := svc.parcelsAndRegister(ctx)
	return parcels, err
}

// parcelsAndRegister reconciles once and returns the parcel list with the
// register it was derived from.
func (svc *Service) parcelsAndRegister(ctx context.Context) ([]Parcel, *Register, error) {
	in, err := svc.input(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("listing parcels: %w", err)
	}
	reg := Reconcile(in).Register
	bySubject := make(map[ParcelIdentity][]FactRow)
	for _, r := range in.Facts {
		bySubject[r.Subject] = append(bySubject[r.Subject], r)
	}
	parcels := make([]Parcel, 0, len(reg.Parcels()))
	for _, id := range reg.Parcels() {
		s := ParcelSubject(id)
		p := Parcel{
			Identity:    id,
			Estate:      reg.Membership(id),
			Title:       reg.Title(s),
			Environment: reg.Environment(s),
		}
		for _, f := range bySubject[id] {
			switch f.Key {
			case FactAssetType:
				p.AssetType = AssetType(f.Canonical)
			case FactLocation:
				p.Location = Location(f.Canonical)
			case FactName:
				p.Name = Name(f.Canonical)
			case FactDisplayName:
				p.DisplayName = DisplayName(f.Canonical)
			case FactKeyType:
				p.KeyType = KeyType(f.Canonical)
			case FactLabels:
				var m map[string]string
				if err := json.Unmarshal([]byte(f.Canonical), &m); err == nil {
					p.Labels = m
				}
			}
		}
		parcels = append(parcels, p)
	}
	return parcels, reg, nil
}

// Parcels returns the existing parcels matching the filter, in identity
// order (parcels spec "Parcels can be selected by a filter"). A filter
// estate is normalized and must be the commons or declared.
func (svc *Service) Parcels(ctx context.Context, f ParcelFilter) ([]Parcel, error) {
	all, reg, err := svc.parcelsAndRegister(ctx)
	if err != nil {
		return nil, err
	}
	f, err = normalizeFilter(reg, f)
	if err != nil {
		return nil, err
	}
	var out []Parcel
	for _, p := range all {
		if f.Matches(p) {
			out = append(out, p)
		}
	}
	return out, nil
}

// normalizeFilter normalizes the filter's estate and rejects one that is
// neither the commons nor declared.
func normalizeFilter(reg *Register, f ParcelFilter) (ParcelFilter, error) {
	if f.Estate != nil {
		e := NewEstateName(string(*f.Estate))
		if e != Commons && !reg.Declared(e) {
			return f, fmt.Errorf("filter by estate %q: %w", e, ErrEstateUndeclared)
		}
		f.Estate = &e
	}
	return f, nil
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

// Command rejections. A rejected command appends nothing (S2.14, S6.9).
var (
	ErrInvalidEstateName         = errors.New("estate name must not be empty")
	ErrEstateDeclared            = errors.New("estate is already declared")
	ErrCommonsReserved           = errors.New("the commons always exists and cannot be declared or classified")
	ErrEstateUndeclared          = errors.New("estate is not declared")
	ErrUnknownParcel             = errors.New("parcel is not among the currently existing parcels")
	ErrInvalidEnvironment        = errors.New("environment must not be empty")
	ErrInvalidSubject            = errors.New("subject must be a parcel or an estate")
	ErrFindingAbsent             = errors.New("no such finding in the current reconciliation")
	ErrStaleFingerprint          = errors.New("fingerprint does not match the finding's current evidence")
	ErrAcceptRealityConformance  = errors.New("accept-reality applies only to findings on a registered fact; use waive to accept a conformance finding")
	ErrAcceptRealityInadmissible = errors.New("accept-reality would record a value the register cannot admit")
	ErrInvalidOutcome            = errors.New("outcome must be accept-reality, accept-model, or waive")
	ErrExpiryWithoutWaiver       = errors.New("only a waiver may carry an expiry")
	ErrWaiverWithoutReason       = errors.New("a waiver requires a reason")
	ErrEmptySelection            = errors.New("selection matches no parcel")
	ErrUnclassifiableFact        = errors.New("fact must be membership, environment, or title")
)

// input assembles the engine's input from the two ground-truth ports, the
// static rules and suppliers, and the clock (design D5).
func (svc *Service) input(ctx context.Context) (Input, error) {
	rows, err := svc.store.CurrentFacts(ctx)
	if err != nil {
		return Input{}, fmt.Errorf("reading current facts: %w", err)
	}
	meta, err := svc.store.LatestSurvey(ctx)
	if err != nil {
		return Input{}, fmt.Errorf("reading latest survey: %w", err)
	}
	var coverage map[Scope]CoverageStatus
	if meta != nil {
		coverage = meta.Coverage
	}
	decisions, err := svc.decisions.All(ctx)
	if err != nil {
		return Input{}, fmt.Errorf("reading decisions: %w", err)
	}
	return Input{
		Facts:     rows,
		Coverage:  coverage,
		Decisions: decisions,
		Rules:     svc.rules,
		Suppliers: svc.suppliers,
		Now:       svc.now().UTC(),
	}, nil
}

// reconcile computes the projections from current ground truth. Every
// query and command that needs the register or findings goes through it;
// nothing derived is ever stored (S2.3, E6.4).
func (svc *Service) reconcile(ctx context.Context) (Output, error) {
	in, err := svc.input(ctx)
	if err != nil {
		return Output{}, err
	}
	return Reconcile(in), nil
}

// Reconcile runs reconciliation over the current ground truth and returns
// the full output: register, findings, and evaluations.
func (svc *Service) Reconcile(ctx context.Context) (Output, error) {
	out, err := svc.reconcile(ctx)
	if err != nil {
		return Output{}, fmt.Errorf("reconciling: %w", err)
	}
	return out, nil
}

// append stamps and records one validated decision.
func (svc *Service) append(ctx context.Context, d Decision) (Decision, error) {
	d.DecidedAt = svc.now().UTC()
	out, err := svc.decisions.Append(ctx, d)
	if err != nil {
		return Decision{}, fmt.Errorf("recording decision: %w", err)
	}
	return out, nil
}

// DeclareEstate brings an estate into existence (S2.1). Duplicates and the
// commons are rejected.
func (svc *Service) DeclareEstate(ctx context.Context, name EstateName) (Decision, error) {
	name = NewEstateName(string(name))
	if name == "" {
		return Decision{}, ErrInvalidEstateName
	}
	if name == Commons {
		return Decision{}, fmt.Errorf("declare %s: %w", name, ErrCommonsReserved)
	}
	out, err := svc.reconcile(ctx)
	if err != nil {
		return Decision{}, err
	}
	if out.Register.Declared(name) {
		return Decision{}, fmt.Errorf("declare %s: %w", name, ErrEstateDeclared)
	}
	return svc.append(ctx, Decision{Kind: DecideDeclareEstate, Subject: EstateSubject(name)})
}

// AssignParcel records a parcel's membership (S2.1): to a declared estate,
// or to the commons to remove it from its estate. The parcel must currently
// exist.
func (svc *Service) AssignParcel(ctx context.Context, p ParcelIdentity, estate EstateName) (Decision, error) {
	value, err := classificationValue(FactMembership, string(estate))
	if err != nil {
		return Decision{}, err
	}
	estate = EstateName(value)
	out, err := svc.reconcile(ctx)
	if err != nil {
		return Decision{}, err
	}
	if !out.Register.Exists(p) {
		return Decision{}, fmt.Errorf("assign %s: %w", p, ErrUnknownParcel)
	}
	if estate != Commons && !out.Register.Declared(estate) {
		return Decision{}, fmt.Errorf("assign %s to %q: %w", p, estate, ErrEstateUndeclared)
	}
	return svc.append(ctx, Decision{
		Kind: DecideClassify, Subject: ParcelSubject(p),
		Fact: RegisteredRef(FactMembership), Value: estate.Canonical(),
	})
}

// SetEnvironment records the environment of a declared estate, or a
// parcel's override of its estate's environment (S2.1).
func (svc *Service) SetEnvironment(ctx context.Context, s Subject, env Environment) (Decision, error) {
	value, err := classificationValue(FactEnvironment, string(env))
	if err != nil {
		return Decision{}, err
	}
	if err := svc.checkClassifiable(ctx, s); err != nil {
		return Decision{}, fmt.Errorf("set environment of %s: %w", s, err)
	}
	return svc.append(ctx, Decision{
		Kind: DecideClassify, Subject: s, Fact: RegisteredRef(FactEnvironment), Value: value,
	})
}

// SetTitle records the title of a declared estate or a parcel (S2.1).
func (svc *Service) SetTitle(ctx context.Context, s Subject, t Title) (Decision, error) {
	value, err := classificationValue(FactTitle, string(t))
	if err != nil {
		return Decision{}, fmt.Errorf("set title %q: %w", t, err)
	}
	if err := svc.checkClassifiable(ctx, s); err != nil {
		return Decision{}, fmt.Errorf("set title of %s: %w", s, err)
	}
	return svc.append(ctx, Decision{
		Kind: DecideClassify, Subject: s, Fact: RegisteredRef(FactTitle), Value: value,
	})
}

// classificationValue normalizes and checks the value of a classification
// fact without consulting the register: the checks the single-parcel commands
// and the batch command share (design D5). A membership value is only
// normalized; whether the estate is declared is a register check.
func classificationValue(fact RegisteredFact, value string) (string, error) {
	switch fact {
	case FactMembership:
		return NewEstateName(value).Canonical(), nil
	case FactEnvironment:
		env := NewEnvironment(value)
		if env.IsUnset() {
			return "", ErrInvalidEnvironment
		}
		return env.Canonical(), nil
	case FactTitle:
		t := Title(value)
		if !t.Valid() {
			return "", ErrInvalidTitle
		}
		return t.Canonical(), nil
	}
	return "", fmt.Errorf("%q: %w", fact, ErrUnclassifiableFact)
}

// checkClassifiable admits an existing parcel or a declared estate.
func (svc *Service) checkClassifiable(ctx context.Context, s Subject) error {
	out, err := svc.reconcile(ctx)
	if err != nil {
		return err
	}
	switch {
	case s.IsParcel():
		if !out.Register.Exists(s.Parcel()) {
			return ErrUnknownParcel
		}
	case s.IsEstate():
		if s.Estate() == Commons {
			return ErrCommonsReserved
		}
		if !out.Register.Declared(s.Estate()) {
			return ErrEstateUndeclared
		}
	default:
		return ErrInvalidSubject
	}
	return nil
}

// Adjudication is the owner's resolution of one finding (S2.10): its
// identity, the fingerprint the owner saw, the outcome, a reason, and for a
// waiver an optional expiry.
type Adjudication struct {
	Finding     FindingID
	Fingerprint Fingerprint
	Outcome     Outcome
	Reason      string
	Expiry      time.Time
}

// Adjudicate records the owner's outcome for a finding (design D8). The
// finding must exist in the current reconciliation and the fingerprint must
// be its current one, so a decision is never bound to evidence the owner
// did not see. Accept-reality re-records the register from the observed
// claim, as a classification decision; it is rejected for conformance
// findings, which carry no registered fact. No outcome acts on the estate.
func (svc *Service) Adjudicate(ctx context.Context, a Adjudication) (Decision, error) {
	if !a.Outcome.Valid() {
		return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrInvalidOutcome)
	}
	if !a.Expiry.IsZero() && a.Outcome != OutcomeWaive {
		return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrExpiryWithoutWaiver)
	}
	if a.Outcome == OutcomeWaive && strings.TrimSpace(a.Reason) == "" {
		return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrWaiverWithoutReason)
	}
	out, err := svc.reconcile(ctx)
	if err != nil {
		return Decision{}, err
	}
	f, ok := out.Finding(a.Finding)
	if !ok {
		return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrFindingAbsent)
	}
	if f.Fingerprint != a.Fingerprint {
		return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrStaleFingerprint)
	}
	if a.Outcome == OutcomeAcceptReality {
		fact, ok := f.ID.Fact.Registered()
		if !ok {
			return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrAcceptRealityConformance)
		}
		if !out.Register.Admits(f.ID.Subject, fact, f.ObservedClaim) {
			return Decision{}, fmt.Errorf("adjudicate %s: %w", a.Finding, ErrAcceptRealityInadmissible)
		}
		return svc.append(ctx, Decision{
			Kind: DecideClassify, Subject: f.ID.Subject, Fact: f.ID.Fact, Value: f.ObservedClaim,
			Fingerprint: a.Fingerprint, Outcome: a.Outcome, Reason: a.Reason,
		})
	}
	return svc.append(ctx, Decision{
		Kind: DecideAdjudicate, Subject: f.ID.Subject, Fact: f.ID.Fact, Drift: f.ID.Drift,
		Fingerprint: a.Fingerprint, Outcome: a.Outcome, Reason: a.Reason, Expiry: a.Expiry.UTC(),
	})
}

// EstateSpec is an estate's declared intent (S2.1; generic spec attributes
// are deferred).
type EstateSpec struct {
	Environment Environment
	Title       Title
}

// EstateStatus is an estate's observed rollup, always derived: its members
// and the count of findings needing attention whose subject is the estate
// or one of its members.
type EstateStatus struct {
	Members      []ParcelIdentity
	OpenFindings int
}

// EstateView is an estate as the estates query presents it.
type EstateView struct {
	Name   EstateName
	Spec   EstateSpec
	Status EstateStatus
}

func estateView(out Output, name EstateName) EstateView {
	s := EstateSubject(name)
	v := EstateView{
		Name:   name,
		Spec:   EstateSpec{Environment: out.Register.Environment(s), Title: out.Register.Title(s)},
		Status: EstateStatus{Members: out.Register.Members(name)},
	}
	for _, f := range out.Findings {
		if f.NeedsAttention() && inEstate(out.Register, f.ID.Subject, name) {
			v.Status.OpenFindings++
		}
	}
	return v
}

// inEstate reports whether a subject is the estate or one of its members.
func inEstate(reg *Register, s Subject, e EstateName) bool {
	if s.IsEstate() {
		return s.Estate() == e
	}
	return reg.Membership(s.Parcel()) == e
}

// Estates lists the commons followed by the declared estates in name order.
func (svc *Service) Estates(ctx context.Context) ([]EstateView, error) {
	out, err := svc.Reconcile(ctx)
	if err != nil {
		return nil, err
	}
	views := []EstateView{estateView(out, Commons)}
	for _, e := range out.Register.Estates() {
		views = append(views, estateView(out, e))
	}
	return views, nil
}

// Estate returns one estate's spec and status.
func (svc *Service) Estate(ctx context.Context, name EstateName) (EstateView, error) {
	out, err := svc.Reconcile(ctx)
	if err != nil {
		return EstateView{}, err
	}
	name = NewEstateName(string(name))
	if name != Commons && !out.Register.Declared(name) {
		return EstateView{}, fmt.Errorf("estate %q: %w", name, ErrEstateUndeclared)
	}
	return estateView(out, name), nil
}

// FindingFilter narrows the findings query. Zero fields do not filter.
// Resolved findings are returned only when IncludeResolved is set or State
// asks for them.
type FindingFilter struct {
	Subject         *Subject
	Estate          *EstateName
	Fact            *FactRef
	Drift           DriftType
	State           FindingState
	IncludeResolved bool
}

// Findings returns the current findings matching the filter, in identity
// order (S2.14).
func (svc *Service) Findings(ctx context.Context, filter FindingFilter) ([]Finding, error) {
	out, err := svc.Reconcile(ctx)
	if err != nil {
		return nil, err
	}
	var fs []Finding
	for _, f := range out.Findings {
		switch {
		case f.State == StateResolved && !filter.IncludeResolved && filter.State != StateResolved:
		case filter.Subject != nil && f.ID.Subject != *filter.Subject:
		case filter.Estate != nil && !inEstate(out.Register, f.ID.Subject, *filter.Estate):
		case filter.Fact != nil && f.ID.Fact != *filter.Fact:
		case filter.Drift != "" && f.ID.Drift != filter.Drift:
		case filter.State != "" && f.State != filter.State:
		default:
			fs = append(fs, f)
		}
	}
	return fs, nil
}

// StandingDivergences lists the findings the owner accepted as they are:
// resolved, with an effective accept-model decision (S2.10, design D7).
func (svc *Service) StandingDivergences(ctx context.Context) ([]Finding, error) {
	out, err := svc.Reconcile(ctx)
	if err != nil {
		return nil, err
	}
	var fs []Finding
	for _, f := range out.Findings {
		if f.State == StateResolved && f.Outcome() == OutcomeAcceptModel {
			fs = append(fs, f)
		}
	}
	return fs, nil
}

// Record returns the register's record for (subject, fact); ok is false when
// there is none and the effective value is the default.
func (svc *Service) Record(ctx context.Context, s Subject, f RegisteredFact) (Record, bool, error) {
	out, err := svc.Reconcile(ctx)
	if err != nil {
		return Record{}, false, err
	}
	rec, ok := out.Register.Record(s, f)
	return rec, ok, nil
}

// LoggedDecision is a decision as the log holds it, marked superseded when a
// later decision shares its key (design D3).
type LoggedDecision struct {
	Decision
	Superseded bool
}

// Decisions returns the whole decision log in sequence order, superseded
// decisions included and marked (E6.3).
func (svc *Service) Decisions(ctx context.Context) ([]LoggedDecision, error) {
	ds, err := svc.decisions.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading decisions: %w", err)
	}
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].Seq < ds[j].Seq })
	sup := Superseded(ds)
	out := make([]LoggedDecision, len(ds))
	for i, d := range ds {
		out[i] = LoggedDecision{Decision: d, Superseded: sup[d.Seq]}
	}
	return out, nil
}

// ParcelSelection names the parcels a batch classifies: the explicitly named
// parcels together with every parcel the filter matches. A zero filter
// contributes nothing; it never means every parcel (design D3).
type ParcelSelection struct {
	Parcels []ParcelIdentity
	Filter  ParcelFilter
}

// ParcelBatch is one classification applied to a selection: a registered fact
// (membership, environment or title) and one value (design D4).
type ParcelBatch struct {
	Selection ParcelSelection
	Fact      RegisteredFact
	Value     string
}

// BatchPlan is what a batch would do: every selected parcel, those it would
// record, and those it would skip because the register already holds an
// adjudicated record with the value. All are in identity order. Value is the
// normalized value.
type BatchPlan struct {
	Matched []ParcelIdentity
	Record  []ParcelIdentity
	Skipped []ParcelIdentity
	Fact    RegisteredFact
	Value   string
}

// BatchResult is a plan carried out: the decisions as the log returned them,
// in identity order.
type BatchResult struct {
	BatchPlan
	Decisions []Decision
}

// planBatch validates the batch against one reconciliation and resolves its
// selection, in the order of design D5.
func (svc *Service) planBatch(ctx context.Context, b ParcelBatch) (BatchPlan, error) {
	value, err := classificationValue(b.Fact, b.Value)
	if err != nil {
		return BatchPlan{}, err
	}
	parcels, reg, err := svc.parcelsAndRegister(ctx)
	if err != nil {
		return BatchPlan{}, err
	}
	if b.Fact == FactMembership {
		if e := EstateName(value); e != Commons && !reg.Declared(e) {
			return BatchPlan{}, fmt.Errorf("assign to %q: %w", e, ErrEstateUndeclared)
		}
	}
	filter, err := normalizeFilter(reg, b.Selection.Filter)
	if err != nil {
		return BatchPlan{}, err
	}
	named := append([]ParcelIdentity(nil), b.Selection.Parcels...)
	sort.Slice(named, func(i, j int) bool { return named[i].String() < named[j].String() })
	for _, id := range named {
		if !reg.Exists(id) {
			return BatchPlan{}, fmt.Errorf("classify %s: %w", id, ErrUnknownParcel)
		}
	}

	selected := make(map[ParcelIdentity]bool, len(named))
	for _, id := range named {
		selected[id] = true
	}
	if !filter.IsZero() {
		for _, p := range parcels {
			if filter.Matches(p) {
				selected[p.Identity] = true
			}
		}
	}

	plan := BatchPlan{Fact: b.Fact, Value: value}
	for _, p := range parcels { // identity order
		if !selected[p.Identity] {
			continue
		}
		plan.Matched = append(plan.Matched, p.Identity)
		rec, ok := reg.Record(ParcelSubject(p.Identity), b.Fact)
		if ok && rec.Provenance == ProvenanceAdjudicated && rec.Value == value {
			plan.Skipped = append(plan.Skipped, p.Identity)
		} else {
			plan.Record = append(plan.Record, p.Identity)
		}
	}
	if len(plan.Matched) == 0 {
		return BatchPlan{}, ErrEmptySelection
	}
	return plan, nil
}

// PlanParcelBatch reports what ClassifyParcels would do with the batch,
// applying the same checks and rejections, and appends nothing (S2.14).
func (svc *Service) PlanParcelBatch(ctx context.Context, b ParcelBatch) (BatchPlan, error) {
	return svc.planBatch(ctx, b)
}

// ClassifyParcels records one classify decision per selected parcel that is
// not already recorded with the value, all or nothing: the batch is validated
// in full, then appended once, in identity order, with one decision time
// (design D4, D7, D8). A batch whose parcels are all skipped appends nothing.
func (svc *Service) ClassifyParcels(ctx context.Context, b ParcelBatch) (BatchResult, error) {
	plan, err := svc.planBatch(ctx, b)
	if err != nil {
		return BatchResult{}, err
	}
	res := BatchResult{BatchPlan: plan}
	if len(plan.Record) == 0 {
		return res, nil
	}
	at := svc.now().UTC()
	ds := make([]Decision, len(plan.Record))
	for i, id := range plan.Record {
		ds[i] = Decision{
			Kind: DecideClassify, Subject: ParcelSubject(id),
			Fact: RegisteredRef(plan.Fact), Value: plan.Value, DecidedAt: at,
		}
	}
	out, err := svc.decisions.AppendAll(ctx, ds)
	if err != nil {
		return BatchResult{}, fmt.Errorf("recording decisions: %w", err)
	}
	res.Decisions = out
	return res, nil
}
