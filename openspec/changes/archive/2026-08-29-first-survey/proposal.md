# Proposal: first-survey

## Why

No code exists yet; the requirements (v1, PEGS) are complete. The thinnest
end-to-end slice that proves the architecture is the cadastral **first survey**:
observe the real estate via Cloud Asset Inventory, persist sourced observations
with coverage, and render the first genuinely cadastral output — the parcels of
the commons — through the CLI. This forces every load-bearing seam (surveyor
port, persistence port, core query/command API, composition root) into
existence before the reconciliation engine is built, so the engine can later be
developed against real observed data rather than invented fixtures.

## What Changes

- New Go binary `cadastre` with two modes: `sync` (perform a survey) and CLI
  queries (`parcels list`, `freshness`).
- A pure core defining `Observation`, `Survey` (with coverage), parcel identity,
  the surveyor port, the persistence port, and a minimal query/command API
  (ingest survey; list parcels; freshness/coverage).
- A real CAI surveyor adapter (read-only, ADC) sweeping **all** CAI-visible
  asset types, resilient to throttling and partial failure; plus a fake
  surveyor satisfying the same port for tests.
- A Postgres persistence adapter storing observations as **change-log** rows
  (valid-from / valid-to, keyed on survey time) over a starter fact vocabulary
  (existence, asset type, location, name, labels), with the raw CAI payload
  retained alongside for debugging and future fact extraction.
- CLI output in human text and JSON.

**Deliberate scope inversion:** S5's ordering note says build the engine (S2.3)
and register (S2.2) first. This change consciously inverts that — survey first —
accepted by the owner on 2026-08-29. The detectors still follow the engine, as
S5 requires; nothing here depends on the engine.

### PEGS coverage

- **Implements:** S2.15 (CAI survey), S2.17 (coverage recording), S2.18
  (observation behind the surveyor port), S2.19 (change-log fact storage);
  partial S2.1 (parcel identity + the commons only), partial S2.14 (ingest
  command; parcel and freshness queries), partial S2.23 (`parcels list`,
  freshness), S2.25 (text/JSON output), S2.30 (composition root), S2.31 (sync
  mode). Interfaces: S3.1 (partial), S3.3 (partial), S3.4, S3.5 (partial).
- **Deliberately defers:** S2.2 (register), S2.3 (engine), S2.4–S2.8 (drift
  detection, rule evaluation), S2.9/S2.11 (findings, fingerprints), S2.10/S2.20/
  S2.24 (adjudication, decision log), S2.12 (scoring), S2.13/S2.21/S2.22
  (rebuild, projection storage, retention), S2.16 (enrichment surveys),
  S2.26–S2.29 (TUI), S2.32 (concurrency hardening). Also deferred within S2.1:
  `declare_estate`, `assign_parcel`, environment/title commands.

## Capabilities

### New Capabilities

- `survey`: performing a survey — CAI sweep translated into sourced, timestamped
  observations behind the surveyor port, with per-source coverage recorded so
  "not observed" is never conflated with "observed absent" (S2.15, S2.17,
  S2.18, E6.5, E6.1).
- `observation-store`: change-log persistence of observations — per-fact
  temporal rows keyed on survey time, unchanged facts not re-stored, raw
  payload retained, accessed only through core (S2.19, S3.5, E6.4
  groundwork).
- `parcels`: parcel identity derived from observations; every observed parcel
  belongs to the commons with title orphan until later adjudication; listing
  is a query over observations, not a stored projection (S2.1 partial, E6.2).
- `cli`: one-shot query commands (`parcels list`, `freshness`) rendering text
  and JSON, reading only via the core query API (S2.23 partial, S2.25, S3.1).
- `runtime`: the single binary's composition root and scheduled-sync mode —
  adapters wired in one place, same ingest path for scheduled and future
  on-demand surveys (S2.30, S2.31).

### Modified Capabilities

(None — first change; no existing specs.)

## Impact

- New Go module; new Postgres schema (observations change-log, surveys,
  coverage); new dependency set: GCP CAI client, Postgres driver.
- Requires ADC with read-only IAM against the owner's estate (E6.1: no write
  paths exist anywhere in the binary).
- Establishes the seams every later change builds on: surveyor port,
  persistence port, core API, composition root. Getting these shapes right
  matters more than feature breadth here.
