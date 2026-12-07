# cadastre

A **cadastre** is a land registry: the survey, the register of parcels and
titles, and the process for adjudicating disputes between what the record
claims and what the surveyor finds. This project applies that machinery to a
personal Google Cloud estate.

Cadastre surveys the estate (via Cloud Asset Inventory), records sourced
**observations**, and maintains an opinionated **register** of what the owner
believes is running — which resources form which service (**estate**), in
which **environment**, with what **title** (deliberately mine / auto-created /
orphaned). It reconciles the register against observed reality, surfaces the
**drift** as atomic findings, and lets the owner **adjudicate** each one:
sometimes reality is right, sometimes the model is. Alignment is a gradient
that improves over time, not a one-time migration.

The tool is strictly **read-only** toward the cloud: it observes and records;
it never provisions or mutates.

## Status

v1 in progress. The `first-survey` slice is implemented and verified against
a real estate: CAI survey → change-log persistence → CLI (`sync`,
`parcels list`, `freshness`). Every observed parcel currently lands in the
**commons** with title *orphan* — an honest picture of an unadjudicated
estate. Next up: the register and the pure reconciliation engine.

## How it works

```
   surveyor adapters (CAI; later Monitoring, Billing)
                     |  (surveyor port)
                     v
  CLI --+          +----------+
  TUI --+--query-->|   CORE   |--(persistence port)--> Postgres
        |  command | domain + |
  sync -+--------->| engine + |
                   |  rules   |
                   +----------+
        dependencies point inward only
```

- **Core is pure and agnostic**: it knows neither GCP types nor rendering,
  and it is the only writer of truth — every mutation enters through a core
  command.
- **Observations are ground truth**: sourced, timestamped, per-fact claims,
  stored as a temporal **change-log** (unchanged facts are never re-stored;
  diffs are queries). Raw survey payloads are retained as evidence.
- **Coverage guards absence**: every survey records exactly what it covered,
  so "not observed" is never conflated with "observed absent" — a partial
  survey can never silently delete a parcel.

Deeper documentation, in reading order:

- [requirements/README.md](requirements/README.md) — the full PEGS
  requirements (Goals / Environment / System / Project), including the
  [glossary](requirements/environment/e1-glossary.md) of the cadastral
  ubiquitous language.
- [openspec/specs/](openspec/specs/) — behavior specs for what is actually
  built, accreted change-by-change via [OpenSpec](https://openspec.dev).

## Quickstart

Prerequisites: Go, Docker, and `gcloud` authenticated with Application
Default Credentials that have **read-only** access to your estate.

```sh
# 1. Local Postgres (data persists in the cadastre-pgdata volume)
docker volume create cadastre-pgdata
docker compose up -d
export CADASTRE_DATABASE_URL='postgres://postgres:cadastre@127.0.0.1:5433/cadastre'

# 2. One-time GCP setup
gcloud auth application-default login
gcloud services enable cloudasset.googleapis.com --project YOUR_PROJECT

# 3. First registration
go build -o cadastre ./cmd/cadastre
./cadastre sync --scope projects/YOUR_PROJECT
./cadastre parcels list
./cadastre freshness
```

`--scope` is repeatable and accepts any CAI parent (`projects/x`,
`folders/y`, `organizations/z`); `CADASTRE_SCOPES` (comma-separated) works
too. Every query supports `-o json` for scripting. For scheduled surveys,
run `cadastre sync` from cron or launchd — partial coverage exits zero with
a warning; total failure exits nonzero.

## Development

```sh
go build ./...
go test ./...
```

The Postgres integration tests spin up a disposable container via Docker
(or use `CADASTRE_TEST_DATABASE_URL` if set) and skip when neither is
available. CLI golden files are refreshed with `go test ./cli -update`.

The workflow: requirements live in the PEGS books under `requirements/`;
changes are planned and implemented via OpenSpec (`openspec/changes/`,
archived on completion); commits reference the requirement ids they
implement (e.g. S2.15, E6.5). An architecture test keeps `core` free of
GCP and database imports — dependencies point inward, enforced.

Each pull request gets a review packet from
[sdlc-review](https://github.com/rfbigelow/sdlc-platform): one comment,
replaced on every push, with the reviewers' findings, the results of
`make build`, `make test` and `make lint`, and a proposed review tier. The
packet informs the review; it does not gate the merge. `REVIEW.md` holds the
review rules specific to this project.

## Design lineage

- **PEGS** (Meyer, *Handbook of Requirements and Business Analysis*) for the
  requirements structure.
- **The cadastral metaphor** — survey, register, title, adjudication,
  commons — as load-bearing ubiquitous language, not decoration.
- **Reconciliation loops** from Kubernetes controllers, GitOps, and
  `terraform plan`: desired vs observed, converge gradually.
- **Event sourcing / CQRS** for persistence: ground-truth streams plus
  rebuildable projections.
- **k9s** as prior art for the planned TUI.

## License

[MIT](LICENSE)
