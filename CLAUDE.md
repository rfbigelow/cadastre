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
  Conformance rules live in `core/rules`, which imports `core`; the engine
  takes rules as input, so `core` never imports `core/rules`.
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
- Tests trace to spec scenarios. Tests never call live GCP; use stubs or fakes.
- REVIEW.md is the standard the AI pull request reviewer applies. When you
  add or change a convention or an invariant, update REVIEW.md to match.

## Git workflow

- Never commit directly to `main`. Every change, whether code, specs or
  requirements, goes on a branch and lands through a pull request.
- Name branches `type/short-slug`, e.g. `docs/review-guide`,
  `ci/openspec-validate`.
- Write commit subjects as Conventional Commits (`feat:`, `fix:`, `docs:`,
  `ci:`, `chore:`, `refactor:`, `test:`) in the imperative, with a body that
  explains why. Citing PEGS ids is optional; traceability lives in the
  OpenSpec changes, whose requirements cite the ids they derive from.
- CI (`make verify`, `openspec validate --all --strict`) and the AI review
  run on every pull request. The owner approves, and changes that touch
  `requirements/` get the PEGS review checklist first.
- Give the PR a Conventional Commit title; CI checks it. Squash-merge, then
  delete the branch. The title becomes the commit subject on `main` and, for
  `feat:` and `fix:`, the changelog entry, so write it for users. Put
  unrelated features and fixes in separate PRs.
- Mark a breaking change with `!` (`feat!:`) and say in the PR description what
  the owner must do. Breaking means removing or renaming a CLI command, flag or
  JSON field, changing a field's type, or an upgrade that needs the owner to act
  (such as re-adjudicating findings).
- GitHub enforces this: the "Protect main" ruleset requires a squash-merged PR
  with passing checks. It matches checks by name, so renaming a CI job means
  updating the ruleset too.
- To release, merge the release PR that release-please keeps open. Never edit
  `CHANGELOG.md` or `.release-please-manifest.json` on another branch, or push
  version tags by hand.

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
