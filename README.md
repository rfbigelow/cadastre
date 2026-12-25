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
`parcels list`, `freshness`). The `first-reconciliation` slice adds, in core
only, the domain model (estates, the register with provenance, decisions),
the pure reconciliation engine, the three starter conformance rules, atomic
findings with evidence fingerprints, and adjudication, proven end to end
with the fake surveyor and in-memory stores. Decisions now persist in
Postgres, append-only and guarded in the database. The `first-adjudication`
slice adds the CLI queries (`estates list|show`,
`findings list|show`, and `parcels list` with an environment column and an
`--estate` filter) and the classification and adjudication commands
(`estates declare|set-environment|set-title`,
`parcels assign|set-environment|set-title`, `findings adjudicate`). It builds
on `postgres-decision-log` for persistence: those commands record decisions in
the Postgres decision log, and they never survey. The `bulk-classification`
slice adds `parcels bulk assign|set-environment|set-title`, which classify a
selection of parcels (named, or matched by `--asset-type`, `--location` and
`--estate`) in one all-or-nothing batch of ordinary decisions, with `--dry-run`
to preview; `parcels list` gains the same `--asset-type` and `--location`
filters. The `stable-aggregate-waivers` slice makes a decision on an
`estate-single-location` finding hold while the estate's set of regions is
unchanged, whichever parcels join or leave. **When upgrading to it**, every
decision already made on that rule reopens once: run `findings list` and
adjudicate those findings again. The `observed-names-and-key-types` slice
records two more observed facts and shows them in `parcels list`: a resource's
display name, and whether a service account key is system-managed or
user-managed. They appear after the next `sync`. The key type is only a label
and changes no classification. The `close-unreported-facts` slice stops keeping facts a resource no longer has:
when a survey covers a parcel and its source no longer reports a fact, such as
its labels, that fact ends. Removing an `estate` or `environment` label therefore
takes effect at the next `sync`, unless the owner has adjudicated the value. With
the `inherited-classification` slice, a parcel without its own title takes its
estate's, as it already does the environment; listings show this as soon as the
new version runs. After the next `sync`, a service account key also follows its
service account: it takes the account's estate, environment and title, so a
rotated key needs no new decision. A key that was ever assigned, or that carries
an `estate` label, does not follow.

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

## Install

Each [release](https://github.com/rfbigelow/cadastre/releases) has archives for
Linux and macOS (amd64 and arm64). With the GitHub CLI, on an Apple silicon Mac:

```sh
gh release download --repo rfbigelow/cadastre --pattern '*_darwin_arm64.tar.gz'
tar -xzf cadastre_*_darwin_arm64.tar.gz cadastre
```

Or build from source, as in the quickstart. [CHANGELOG.md](CHANGELOG.md) lists
what changed in each version.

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

# 4. Classify and adjudicate (these record decisions; they never survey)
./cadastre estates declare payments
./cadastre parcels assign vm payments
./cadastre findings list
./cadastre findings adjudicate <handle> accept-model --fingerprint <fingerprint>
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
archived on completion), and each change's requirements cite the PEGS
ids they derive from (e.g. S2.15, E6.5). An architecture test keeps `core` free of
GCP and database imports — dependencies point inward, enforced.

Releases are made with
[release-please](https://github.com/googleapis/release-please): it keeps a
release PR open with the next version and changelog, and merging that PR
publishes the release.

The OpenSpec skills for Claude Code are installed per machine, not kept in
this repo. With the OpenSpec 2.x CLI installed, run this once on each machine:

```sh
openspec init --scope global --tools claude
```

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
