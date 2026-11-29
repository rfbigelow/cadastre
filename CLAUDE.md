# CLAUDE.md

Cadastre: a read-only Go tool that surveys a personal GCP estate, records
observations, and reconciles them against an owner-defined register.
It never mutates the cloud. See README.md for the full picture.

## Commands

```sh
make verify                         # build + unit tests + lint (gofmt, go vet)
go build -o cadastre ./cmd/cadastre # binary
go test ./cli -update               # refresh CLI golden files
docker compose up -d                # dev Postgres on 127.0.0.1:5433
openspec validate --all --strict    # check specs and changes
```

## Architecture

- `core/`: the pure domain model, reconciliation engine, and ports. It must not
  import GCP or database packages; `core/arch_test.go` enforces this.
- Adapters: `surveyor/cai` (Cloud Asset Inventory), `surveyor/fake`,
  `store/postgres`, `store/memory`.
- Presentation: `cli/` today, a Bubble Tea TUI later. Both are thin layers over
  core commands and queries and never touch Postgres directly.
- `cmd/cadastre` wires everything together. Dependencies point inward only.

## Conventions

- Use the cadastral vocabulary (estate, parcel, title, survey, commons) in code
  and in interfaces. See `requirements/environment/e1-glossary.md`.
- Requirements are the PEGS books in `requirements/`. Behavior specs are in
  `openspec/specs/`, and changes go through `openspec/changes/`.
- Commits cite the PEGS ids they implement (e.g. S2.15, E6.5).
- Tests trace to spec scenarios. Tests never call live GCP; use stubs or fakes.

## Verifying your work

Run `make verify` before reporting any task complete, and paste the output.
It must exit 0. Healthy output looks like:

```
go build ./...
go test ./...
ok  	github.com/rfbigelow/cadastre/cli	0.137s
ok  	github.com/rfbigelow/cadastre/core	0.143s
ok  	github.com/rfbigelow/cadastre/store/postgres	0.332s
ok  	github.com/rfbigelow/cadastre/surveyor/cai	0.263s
go vet ./...
```

The Postgres tests skip silently when Docker isn't running. Start Docker if
your change touches `store/postgres`.

If a test fails, fix the code, not the test. While `.claude/state/tests-locked`
exists, a hook blocks edits to `*_test.go`.

## Things Claude gets wrong

<!-- sdlc-review:done-rule:start -->
## Before reporting a change complete

Run `/sdlc-review:packet` and include its outcome line and the packet path in your report. A change without a packet is not done. Do not edit files under `openspec/` to make a finding or a decision go away; report it instead.
<!-- sdlc-review:done-rule:end -->
