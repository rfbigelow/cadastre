package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rfbigelow/cadastre/core"
)

// DecisionLog implements core.DecisionLog over the decisions table. It is
// append-only: it has no update, delete, or prune (E6.3), and the database
// rejects them too.
type DecisionLog struct{ pool *pgxpool.Pool }

var _ core.DecisionLog = (*DecisionLog)(nil)

// DecisionLog returns the decision log stored in the same database.
func (st *Store) DecisionLog() *DecisionLog { return &DecisionLog{pool: st.pool} }

const (
	subjectParcel  = "parcel"
	subjectEstate  = "estate"
	factRegistered = "registered"
	factRule       = "rule"
)

// Append inserts the decision in one statement, so a failure leaves nothing
// behind and the sequence is assigned atomically with the insert.
func (l *DecisionLog) Append(ctx context.Context, d core.Decision) (core.Decision, error) {
	d.DecidedAt = d.DecidedAt.UTC().Truncate(time.Microsecond)
	var expiry *time.Time
	if d.Expiry.IsZero() {
		d.Expiry = time.Time{} // stored as NULL, read back as the plain zero time
	} else {
		d.Expiry = d.Expiry.UTC().Truncate(time.Microsecond)
		expiry = &d.Expiry
	}

	var subjectKind, subject string
	switch {
	case d.Subject.IsParcel():
		subjectKind, subject = subjectParcel, d.Subject.Parcel().String()
	case d.Subject.IsEstate():
		subjectKind, subject = subjectEstate, string(d.Subject.Estate())
	default:
		return core.Decision{}, fmt.Errorf("postgres: appending decision: subject is neither parcel nor estate")
	}

	var factKind *string
	var fact string
	if rf, ok := d.Fact.Registered(); ok {
		k := factRegistered
		factKind, fact = &k, string(rf)
	} else if name, ok := d.Fact.Rule(); ok {
		k := factRule
		factKind, fact = &k, name
	}

	err := l.pool.QueryRow(ctx, `
		insert into decisions (decided_at, kind, subject_kind, subject, fact_kind, fact,
		                       value, drift, fingerprint, outcome, reason, expiry)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		returning seq`,
		d.DecidedAt, string(d.Kind), subjectKind, subject, factKind, fact,
		d.Value, string(d.Drift), string(d.Fingerprint), string(d.Outcome), d.Reason, expiry,
	).Scan(&d.Seq)
	if err != nil {
		return core.Decision{}, fmt.Errorf("postgres: appending decision: %w", err)
	}
	return d, nil
}

// All returns every decision in sequence order.
func (l *DecisionLog) All(ctx context.Context) ([]core.Decision, error) {
	rows, err := l.pool.Query(ctx, `
		select seq, decided_at, kind, subject_kind, subject, fact_kind, fact,
		       value, drift, fingerprint, outcome, reason, expiry
		from decisions order by seq`)
	if err != nil {
		return nil, fmt.Errorf("postgres: reading decisions: %w", err)
	}
	defer rows.Close()

	var out []core.Decision
	for rows.Next() {
		var (
			d                       core.Decision
			kind, subjectKind, subj string
			factKind                *string
			fact, drift, fp, oc     string
			decidedAt               time.Time
			expiry                  *time.Time
		)
		if err := rows.Scan(&d.Seq, &decidedAt, &kind, &subjectKind, &subj, &factKind, &fact,
			&d.Value, &drift, &fp, &oc, &d.Reason, &expiry); err != nil {
			return nil, fmt.Errorf("postgres: reading decisions: %w", err)
		}
		d.DecidedAt = decidedAt.UTC()
		d.Kind = core.DecisionKind(kind)
		d.Drift, d.Fingerprint, d.Outcome = core.DriftType(drift), core.Fingerprint(fp), core.Outcome(oc)
		if expiry != nil {
			d.Expiry = expiry.UTC()
		}

		switch subjectKind {
		case subjectParcel:
			id, err := core.NewParcelIdentity(subj)
			if err != nil {
				return nil, fmt.Errorf("postgres: decision %d: stored subject invalid: %w", d.Seq, err)
			}
			d.Subject = core.ParcelSubject(id)
		case subjectEstate:
			d.Subject = core.EstateSubject(core.EstateName(subj))
		default:
			return nil, fmt.Errorf("postgres: decision %d: unknown subject kind %q", d.Seq, subjectKind)
		}

		if factKind != nil {
			switch *factKind {
			case factRegistered:
				d.Fact = core.RegisteredRef(core.RegisteredFact(fact))
			case factRule:
				d.Fact = core.RuleRef(fact)
			default:
				return nil, fmt.Errorf("postgres: decision %d: unknown fact kind %q", d.Seq, *factKind)
			}
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: reading decisions: %w", err)
	}
	return out, nil
}
