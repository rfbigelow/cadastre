# Tasks: first-survey

## 1. Module and skeleton

- [x] 1.1 Initialize the Go module with the D1 package layout (`core`,
      `surveyor/cai`, `store/postgres`, `cli`, `cmd/cadastre`) and verify
      `go build ./...` succeeds on the empty skeleton
- [x] 1.2 Add a dependency-direction check (depguard or equivalent) forbidding
      GCP and database imports in `core`, and verify it fails when a forbidden
      import is added temporarily and passes otherwise

## 2. Core domain and ports

- [x] 2.1 Implement core value objects — parcel identity (CAI full resource
      name), the starter fact vocabulary (existence, asset type, location,
      name, labels) with normalized equality per D3 — and verify unit tests
      cover identity stability and cosmetic-churn equality (e.g., label map
      ordering)
- [x] 2.2 Implement `Observation` (per-fact claim per D2) and `Survey` with
      coverage (begin / record observation / mark covered / mark failed /
      finish, per the S2.17 ADT) and verify unit tests cover the
      command-query table, including partial vs complete coverage
- [x] 2.3 Define the surveyor port and the persistence port in core, plus the
      commons-only parcel model (every parcel in the commons, title orphan,
      E6.2), and verify the package compiles with both ports mocked in tests
- [x] 2.4 Implement the core command API (ingest survey) and query API (list
      parcels, freshness/coverage) over the persistence port, with parcel
      listing derived from observations and guarded by coverage (E6.5), and
      verify unit tests against an in-memory fake store cover: listing after
      ingest, uncovered parcels not dropped, never-surveyed freshness

## 3. Fake surveyor and ingest path

- [x] 3.1 Implement the fake surveyor satisfying the surveyor port and verify
      a test drives survey → ingest → parcels list entirely without GCP or
      Postgres (spec: survey / "Ingest driven without GCP")

## 4. Postgres store

- [x] 4.1 Create embedded SQL migrations for `surveys`, `coverage`,
      `fact_log`, `raw_payloads` and verify migrations apply cleanly to an
      empty containerized Postgres
- [x] 4.2 Implement the persistence adapter's ingest with the D4 change-log
      discipline (single transaction; unchanged fact writes nothing; changed
      fact closes and opens rows; observed absence closes existence) and
      verify integration tests cover: unchanged fact not re-stored, changed
      fact row transition, failed ingest leaves no partial survey
- [x] 4.3 Implement raw payload retention and the query side (currently-valid
      facts, parcel list, freshness/coverage, diff between two survey times)
      and verify integration tests cover raw-payload retrieval and a
      two-survey diff reporting old and new values

## 5. CAI surveyor

- [x] 5.1 Implement the CAI surveyor: paginated listing (content type
      RESOURCE, all asset types), translation to observations via the core
      fact vocabulary, retry/backoff on throttling, per-scope failure recorded
      in coverage rather than aborting (E3.5, E6.5); verify unit tests against
      recorded/stubbed CAI responses cover translation, a throttled-then-
      retried call, and a permanently failed scope yielding a partial survey
- [x] 5.2 Audit that the surveyor and the binary hold no mutating GCP call
      path (E6.1) and verify by inspection of the client surface used plus a
      test asserting only read methods are invoked on the stubbed client

## 6. CLI

- [x] 6.1 Implement `parcels list` and `freshness` subcommands over the core
      query API with `--output text|json`, partial-coverage warning, and
      never-surveyed message; verify golden-file tests for text output and a
      test that JSON output parses and round-trips the same fields
- [x] 6.2 Verify by test that query commands make no GCP calls and require no
      credentials (spec: cli / "Query without GCP access")

## 7. Runtime

- [x] 7.1 Implement the composition root and mode dispatch in `cmd/cadastre`
      (sync vs query subcommands, adapters wired only here) and verify
      `cadastre sync` and `cadastre parcels list` dispatch correctly with the
      fake surveyor wired in a test build
- [x] 7.2 Implement sync-mode outcome reporting (complete / partial / failed;
      nonzero exit on total failure) and verify tests cover exit codes for all
      three outcomes

## 8. First registration (end to end)

- [x] 8.1 Run `cadastre sync` against the real estate with read-only ADC and
      a local Postgres, then `cadastre parcels list` and `cadastre freshness`,
      and verify the observed parcels appear in the commons with sensible
      facts, coverage reads complete (or honestly partial), and a second sync
      re-stores no unchanged facts (checked via row counts or the diff query)
