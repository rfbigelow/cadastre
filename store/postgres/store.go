// Package postgres is the persistence adapter behind the persistence port:
// change-log fact storage, survey/coverage metadata, and raw payload
// retention (S2.19, S3.5).
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rfbigelow/cadastre/core"
)

// Store implements core.Store over Postgres.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects, migrates, and returns a ready store.
func Open(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: connecting: %w", err)
	}
	if err := Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (st *Store) Close() { st.pool.Close() }

// SaveSurvey persists one finished survey in a single transaction with the
// change-log write discipline (design D4): unchanged facts write nothing;
// changed facts close and open rows; absence closes every open row for the
// subject and asserts existence false; an unreported fact's row closes and
// nothing opens.
func (st *Store) SaveSurvey(ctx context.Context, s *core.Survey, absent []core.ParcelIdentity, unreported []core.SurveyedFact) error {
	at := s.StartedAt()
	tx, err := st.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres: begin save: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `insert into surveys (started_at) values ($1)`, at); err != nil {
		return fmt.Errorf("postgres: inserting survey: %w", err)
	}
	for scope, status := range s.Coverage() {
		if _, err := tx.Exec(ctx,
			`insert into coverage (survey_started_at, source, scope, status) values ($1, $2, $3, $4)`,
			at, string(scope.Source), scope.Name, string(status)); err != nil {
			return fmt.Errorf("postgres: inserting coverage: %w", err)
		}
	}

	for _, o := range s.Observations() {
		if err := writeFact(ctx, tx, at, o.Subject, o.Key, o.Value.Canonical(), o.Scope); err != nil {
			return err
		}
	}

	for _, subj := range absent {
		var scopeSource, scopeName string
		err := tx.QueryRow(ctx,
			`select source, scope from fact_log where subject = $1 and fact = $2 and valid_to is null`,
			subj.String(), string(core.FactExistence)).Scan(&scopeSource, &scopeName)
		if err != nil {
			return fmt.Errorf("postgres: locating existence row for absent %s: %w", subj, err)
		}
		if _, err := tx.Exec(ctx,
			`update fact_log set valid_to = $1 where subject = $2 and valid_to is null`,
			at, subj.String()); err != nil {
			return fmt.Errorf("postgres: closing rows for absent %s: %w", subj, err)
		}
		if _, err := tx.Exec(ctx,
			`insert into fact_log (subject, fact, value, source, scope, valid_from) values ($1, $2, $3, $4, $5, $6)`,
			subj.String(), string(core.FactExistence), core.Existence(false).Canonical(),
			scopeSource, scopeName, at); err != nil {
			return fmt.Errorf("postgres: asserting absence for %s: %w", subj, err)
		}
	}

	for _, f := range unreported {
		if _, err := tx.Exec(ctx,
			`update fact_log set valid_to = $1 where subject = $2 and fact = $3 and valid_to is null`,
			at, f.Subject.String(), string(f.Key)); err != nil {
			return fmt.Errorf("postgres: closing unreported %s of %s: %w", f.Key, f.Subject, err)
		}
	}

	for _, p := range s.Payloads() {
		if _, err := tx.Exec(ctx,
			`insert into raw_payloads (survey_started_at, subject, source, payload) values ($1, $2, $3, $4::jsonb)`,
			at, p.Subject.String(), string(p.Source), string(p.Payload)); err != nil {
			return fmt.Errorf("postgres: inserting payload for %s: %w", p.Subject, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: committing survey: %w", err)
	}
	return nil
}

func writeFact(ctx context.Context, tx pgx.Tx, at time.Time, subject core.ParcelIdentity, key core.FactKey, canonical string, scope core.Scope) error {
	var current string
	err := tx.QueryRow(ctx,
		`select value from fact_log where subject = $1 and fact = $2 and valid_to is null`,
		subject.String(), string(key)).Scan(&current)
	switch {
	case err == nil:
		if current == canonical {
			return nil // unchanged: not re-stored
		}
		if _, err := tx.Exec(ctx,
			`update fact_log set valid_to = $1 where subject = $2 and fact = $3 and valid_to is null`,
			at, subject.String(), string(key)); err != nil {
			return fmt.Errorf("postgres: closing fact row: %w", err)
		}
	case errors.Is(err, pgx.ErrNoRows):
		// first assertion of this fact
	default:
		return fmt.Errorf("postgres: reading open fact row: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`insert into fact_log (subject, fact, value, source, scope, valid_from) values ($1, $2, $3, $4, $5, $6)`,
		subject.String(), string(key), canonical, string(scope.Source), scope.Name, at); err != nil {
		return fmt.Errorf("postgres: opening fact row: %w", err)
	}
	return nil
}

func (st *Store) OpenExistence(ctx context.Context) (map[core.Scope][]core.ParcelIdentity, error) {
	rows, err := st.pool.Query(ctx,
		`select subject, source, scope from fact_log
		 where fact = $1 and valid_to is null and value = $2`,
		string(core.FactExistence), core.Existence(true).Canonical())
	if err != nil {
		return nil, fmt.Errorf("postgres: open existence: %w", err)
	}
	defer rows.Close()
	out := make(map[core.Scope][]core.ParcelIdentity)
	for rows.Next() {
		var subject, source, scopeName string
		if err := rows.Scan(&subject, &source, &scopeName); err != nil {
			return nil, fmt.Errorf("postgres: open existence: %w", err)
		}
		id, err := core.NewParcelIdentity(subject)
		if err != nil {
			return nil, fmt.Errorf("postgres: stored subject invalid: %w", err)
		}
		scope := core.Scope{Source: core.Source(source), Name: scopeName}
		out[scope] = append(out[scope], id)
	}
	return out, rows.Err()
}

func (st *Store) CurrentFacts(ctx context.Context) ([]core.FactRow, error) {
	rows, err := st.pool.Query(ctx,
		`select subject, fact, value, source, scope, valid_from from fact_log where valid_to is null`)
	if err != nil {
		return nil, fmt.Errorf("postgres: current facts: %w", err)
	}
	defer rows.Close()
	var out []core.FactRow
	for rows.Next() {
		var subject, fact, value, source, scopeName string
		var validFrom time.Time
		if err := rows.Scan(&subject, &fact, &value, &source, &scopeName, &validFrom); err != nil {
			return nil, fmt.Errorf("postgres: current facts: %w", err)
		}
		id, err := core.NewParcelIdentity(subject)
		if err != nil {
			return nil, fmt.Errorf("postgres: stored subject invalid: %w", err)
		}
		out = append(out, core.FactRow{
			Subject:   id,
			Key:       core.FactKey(fact),
			Canonical: value,
			Scope:     core.Scope{Source: core.Source(source), Name: scopeName},
			ValidFrom: validFrom.UTC(),
		})
	}
	return out, rows.Err()
}

func (st *Store) LatestSurvey(ctx context.Context) (*core.SurveyMeta, error) {
	var startedAt *time.Time
	if err := st.pool.QueryRow(ctx, `select max(started_at) from surveys`).Scan(&startedAt); err != nil {
		return nil, fmt.Errorf("postgres: latest survey: %w", err)
	}
	if startedAt == nil {
		return nil, nil // never surveyed
	}
	rows, err := st.pool.Query(ctx,
		`select source, scope, status from coverage where survey_started_at = $1`, *startedAt)
	if err != nil {
		return nil, fmt.Errorf("postgres: latest survey coverage: %w", err)
	}
	defer rows.Close()
	meta := &core.SurveyMeta{StartedAt: startedAt.UTC(), Coverage: make(map[core.Scope]core.CoverageStatus)}
	for rows.Next() {
		var source, scopeName, status string
		if err := rows.Scan(&source, &scopeName, &status); err != nil {
			return nil, fmt.Errorf("postgres: latest survey coverage: %w", err)
		}
		meta.Coverage[core.Scope{Source: core.Source(source), Name: scopeName}] = core.CoverageStatus(status)
	}
	return meta, rows.Err()
}

func (st *Store) factsAt(ctx context.Context, t time.Time) (map[string]string, error) {
	rows, err := st.pool.Query(ctx,
		`select subject, fact, value from fact_log
		 where valid_from <= $1 and (valid_to is null or valid_to > $1)`, t)
	if err != nil {
		return nil, fmt.Errorf("postgres: facts at %s: %w", t, err)
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var subject, fact, value string
		if err := rows.Scan(&subject, &fact, &value); err != nil {
			return nil, err
		}
		out[subject+"\x00"+fact] = value
	}
	return out, rows.Err()
}

// Diff compares the valid facts at from with the valid facts at to,
// answered entirely from the change-log (S2.19).
func (st *Store) Diff(ctx context.Context, from, to time.Time) ([]core.FactChange, error) {
	oldFacts, err := st.factsAt(ctx, from)
	if err != nil {
		return nil, err
	}
	newFacts, err := st.factsAt(ctx, to)
	if err != nil {
		return nil, err
	}
	keys := make(map[string]bool)
	for k := range oldFacts {
		keys[k] = true
	}
	for k := range newFacts {
		keys[k] = true
	}
	var out []core.FactChange
	for k := range keys {
		if oldFacts[k] == newFacts[k] {
			continue
		}
		var subject, fact string
		for i := 0; i < len(k); i++ {
			if k[i] == 0 {
				subject, fact = k[:i], k[i+1:]
				break
			}
		}
		id, err := core.NewParcelIdentity(subject)
		if err != nil {
			return nil, fmt.Errorf("postgres: stored subject invalid: %w", err)
		}
		out = append(out, core.FactChange{Subject: id, Key: core.FactKey(fact), Old: oldFacts[k], New: newFacts[k]})
	}
	return out, nil
}

func (st *Store) RawPayload(ctx context.Context, subject core.ParcelIdentity, surveyAt time.Time) ([]byte, error) {
	var payload string
	err := st.pool.QueryRow(ctx,
		`select payload::text from raw_payloads where survey_started_at = $1 and subject = $2`,
		surveyAt, subject.String()).Scan(&payload)
	if err != nil {
		return nil, fmt.Errorf("postgres: raw payload for %s at %s: %w", subject, surveyAt, err)
	}
	return []byte(payload), nil
}
