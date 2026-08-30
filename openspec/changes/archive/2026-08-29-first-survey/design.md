# Design: first-survey

## Context

Greenfield — this change creates the Go module, the Postgres schema, and every
architectural seam later changes build on (see proposal.md — Why). The
constraints that shape it: core must stay GCP- and render-agnostic with
dependencies pointing inward; core is the only writer of truth; storage is
change-log temporal from day one (S2.19); read-only credentials end to end
(E6.1); personal scale (E4.2) means simplicity beats throughput everywhere.

## Goals / Non-Goals

**Goals:**

- Establish the four seams — surveyor port, persistence port, core
  query/command API, composition root — in their permanent shapes.
- Prove the change-log storage discipline on real surveyed data.
- Keep every piece the reconciliation engine will later consume (observations,
  coverage, survey timestamps) in the form the engine expects, so adding S2.3
  is additive.

**Non-Goals:**

- No register, engine, findings, decisions, or rules — nothing here computes
  or stores a projection (E6.4 is trivially satisfied because only
  ground-truth streams exist).
- No estate declaration or parcel assignment; the commons is the only estate.
- No normalization machinery beyond what fact comparison in the change-log
  needs; full value-object normalization arrives with fingerprints (S2.11).

## Decisions

### D1: Package layout — one core package, adapters at the edges

`core` holds the domain types (Observation, Survey, Coverage, Parcel
identity, the commons), both ports, and the query/command API. Adapters live
outside: `surveyor/cai`, `store/postgres`, `cli`, with the composition root in
`cmd/cadastre`. Core imports neither GCP clients nor database drivers —
enforceable with a lint/depguard check from day one.
*Alternative rejected:* a flat package to start — the seams are the deliverable
of this change; flattening them defeats its purpose.

### D2: Observation is a per-fact claim, not a resource blob

`Observation = (subject identity, fact, value, source, survey time)`. The CAI
surveyor extracts the starter fact vocabulary (existence, asset type,
location, name, labels) at the edge, using fact and value types defined in
core; the raw CAI payload travels alongside as evidence, not as an
Observation. This makes ingest → change-log rows a 1:1 mapping and matches how
rules will later read facts (S2.8).
*Alternative rejected:* blob-shaped observations with fact extraction in the
store — extraction is domain vocabulary, and the store must stay dumb.

### D3: Parcel identity is the CAI full resource name

The canonical `//service.googleapis.com/...` asset name, wrapped in a core
value object. It is stable, unique estate-wide, and survives across surveys.
Labels are one fact whose value is the normalized label map; per-key label
facts are deferred until a rule needs them.
*Alternative rejected:* synthetic internal ids — an indirection with no
consumer yet.

### D4: Change-log write discipline

Ingest is one transaction per survey: for each incoming fact, compare against
the currently-valid row (open `valid_to`); write nothing when equal, else
close the old row at the survey time and open a new one. Absence observed by a
covering survey closes the existence row. Uni-temporal on survey time
(decision timestamps arrive with S2.20). Tables: `surveys`, `coverage`,
`fact_log`, `raw_payloads`. Schema managed by embedded SQL migrations from the
first commit.
*Alternative rejected:* snapshot-per-survey storage now, change-log later —
retrofitting temporality is the expensive path the requirements chose to
avoid.

### D5: CAI access via listing, not export

Survey through the CAI list/search API surface (content type RESOURCE),
paginated, at personal scale. The export-to-GCS/BigQuery path is rejected: it
drags in storage infrastructure and a write-shaped dependency that sits badly
with E6.1's spirit.

### D6: Testing seams

The fake surveyor (spec-mandated) drives ingest without GCP. Postgres is
exercised for real in integration tests against a disposable containerized
instance; the change-log discipline (D4) is the main thing worth testing
against a real database. Core logic tests need neither GCP nor Postgres.

### D7: CLI via a subcommand framework

Cobra (or equivalent) for `sync`, `parcels list`, `freshness`, with a global
`--output text|json` flag. JSON rendering lives beside text rendering in the
`cli` adapter; core returns domain values, never rendered strings.

## Risks / Trade-offs

- [Starter fact vocabulary proves too small] → raw payloads are retained per
  survey, so later changes can re-extract new facts and backfill the
  change-log by replaying stored payloads, not re-surveying.
- [CAI listing quirks (pagination, ingestion latency, per-type oddities)
  surface late] → coverage recording treats every source/scope honestly;
  a quirk becomes a recorded partial survey, not silent data loss.
- [Change-log equality is sensitive to cosmetic churn (map ordering, casing)]
  → fact values compare through their core value objects from day one; the
  starter facts get minimal normalization now, full normalization arrives
  with S2.11.
- [Schema decisions ossify before the register exists] → migrations from the
  first commit keep schema evolution cheap; the ground-truth tables are the
  stable ones by design (E6.4), projections will be separate tables.

## Migration Plan

Greenfield: `cadastre sync` against an empty database performs first
registration of the estate. No rollback concerns; dropping the database and
re-surveying is always safe at this stage (only ground truth exists, and it is
re-observable).

## Open Questions

- Exact CAI method (ListAssets vs SearchAllResources) and scoping
  (organization vs per-project) — decided at implementation against the real
  estate; does not change specs or tasks.
- Migration tool and Postgres driver choice — implementation detail.
