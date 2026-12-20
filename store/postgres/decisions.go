package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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

const insertDecision = `
	insert into decisions (decided_at, kind, subject_kind, subject, fact_kind, fact,
	                       value, drift, fingerprint, outcome, reason, expiry)
	values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	returning seq`

// encoded is a decision normalized and flattened to its columns.
type encoded struct {
	d                    core.Decision
	subjectKind, subject string
	factKind             *string
	fact                 string
	expiry               *time.Time
}

func encode(d core.Decision) (encoded, error) {
	d.DecidedAt = d.DecidedAt.UTC().Truncate(time.Microsecond)
	e := encoded{}
	if d.Expiry.IsZero() {
		d.Expiry = time.Time{} // stored as NULL, read back as the plain zero time
	} else {
		d.Expiry = d.Expiry.UTC().Truncate(time.Microsecond)
		x := d.Expiry
		e.expiry = &x
	}

	switch {
	case d.Subject.IsParcel():
		e.subjectKind, e.subject = subjectParcel, d.Subject.Parcel().String()
	case d.Subject.IsEstate():
		e.subjectKind, e.subject = subjectEstate, string(d.Subject.Estate())
	default:
		return encoded{}, fmt.Errorf("postgres: appending decision: subject is neither parcel nor estate")
	}

	if rf, ok := d.Fact.Registered(); ok {
		k := factRegistered
		e.factKind, e.fact = &k, string(rf)
	} else if name, ok := d.Fact.Rule(); ok {
		k := factRule
		e.factKind, e.fact = &k, name
	}
	e.d = d
	return e, nil
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (e *encoded) insert(ctx context.Context, q queryRower) (core.Decision, error) {
	d := e.d
	err := q.QueryRow(ctx, insertDecision,
		d.DecidedAt, string(d.Kind), e.subjectKind, e.subject, e.factKind, e.fact,
		d.Value, string(d.Drift), string(d.Fingerprint), string(d.Outcome), d.Reason, e.expiry,
	).Scan(&d.Seq)
	if err != nil {
		return core.Decision{}, fmt.Errorf("postgres: appending decision: %w", err)
	}
	return d, nil
}

// Append inserts the decision in one statement, so a failure leaves nothing
// behind and the sequence is assigned atomically with the insert.
func (l *DecisionLog) Append(ctx context.Context, d core.Decision) (core.Decision, error) {
	e, err := encode(d)
	if err != nil {
		return core.Decision{}, err
	}
	return e.insert(ctx, l.pool)
}

// AppendAll inserts the batch row by row, in slice order, inside one
// transaction: any failure rolls back and leaves none of it (design D8).
// Sequences a rolled-back batch consumed leave gaps, which the port allows.
func (l *DecisionLog) AppendAll(ctx context.Context, ds []core.Decision) ([]core.Decision, error) {
	if len(ds) == 0 {
		return nil, nil
	}
	rows := make([]encoded, len(ds))
	for i, d := range ds {
		e, err := encode(d)
		if err != nil {
			return nil, err
		}
		rows[i] = e
	}
	tx, err := l.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("postgres: appending decisions: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // a no-op once committed
	out := make([]core.Decision, len(rows))
	for i := range rows {
		if out[i], err = rows[i].insert(ctx, tx); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: appending decisions: %w", err)
	}
	return out, nil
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
