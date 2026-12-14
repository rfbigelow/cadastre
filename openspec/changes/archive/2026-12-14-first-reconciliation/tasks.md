# Tasks: first-reconciliation

Dependency order: 1 → (2 ∥ 3) → 4 → 5 → 6. Groups 2 and 3 touch disjoint
files and depend only on group 1, so they are parallel-safe with each other.
Within group 6, tasks 6.1 and 6.2 touch disjoint files and are parallel-safe
with each other. Every task ends with `make verify` exiting 0 in addition to
the task-specific check it names.

## 1. Domain model

Touches: `core/parcel.go`, `core/subject.go` (new), `core/decision.go` (new),
`core/view.go` (new), `core/ports.go`, `store/memory/decisions.go` (new), and
their new `_test.go` files. Depends on: nothing. Not parallel-safe internally:
1.2–1.4 build on 1.1.

- [x] 1.1 Implement `Subject` (parcel | estate), `RegisteredFact`, `FactRef`,
      and the value types `EstateName` (with the commons), `Environment`
      (with unset), and `Title` (three titles, orphan default) per design D2,
      and verify unit tests cover ordering/comparability of subjects and
      canonical forms of the values
- [x] 1.2 Implement `Decision` with kinds `declare-estate`, `classify`,
      `adjudicate`, its key function, and derived supersession over an ordered
      slice per D3; verify unit tests cover key equality for each kind and that
      a later decision on the same key marks the earlier one superseded
- [x] 1.3 Define the `DecisionLog` port and `NoDecisions` per D9, implement the
      in-memory decision log in `store/memory` (sequence-assigning, append-only,
      returns in order), and verify tests cover ordering and that `NoDecisions`
      rejects appends with `ErrNoDecisionLog`
- [x] 1.4 Define the read-only `RegisterView` that rule selectors and the
      recording `Facts` view consume (D6): record lookup per (subject,
      registered fact), effective membership, effective environment, title,
      the declared estates, and the members of an estate; verify `go build
      ./...` succeeds and `TestCoreImportsOnlyStdlib` passes. Fixing this
      interface here is what lets groups 2 and 3 proceed in parallel

## 2. Register (parallel-safe with group 3)

Touches: `core/register.go` (new), `core/register_test.go` (new). Depends on:
group 1. Disjoint from every file group 3 touches.

- [x] 2.1 Implement `Record`, `Register`, and resolution per D4 — adjudicated
      from effective classification decisions, else induced from the `estate`
      and `environment` labels (membership only when the estate is declared),
      else no record with defaults on read — and verify unit tests cover every
      scenario in specs/register ("Record lookup", "Absent record resolves to
      the default", "Assignment pins membership", "Later decision wins", "Label
      induces membership", "Label naming an undeclared estate induces nothing",
      "Induction follows the observation", "Label induces environment
      override", "No labels induce nothing") at the register level, by
      resolving a register from constructed fact rows and decisions
- [x] 2.2 Implement effective environment (override, else estate, else unset)
      and effective title, make `Register` satisfy `RegisterView` (1.4), and
      verify unit tests cover the three inheritance scenarios in specs/estates
      ("Member inherits the estate environment", "Override wins over
      inheritance", "Nothing set means unset")

## 3. Rules and evaluation (parallel-safe with group 2)

Touches: `core/rule.go` (new), `core/facts.go` (new), `core/evidence.go`
(new), `core/rules/starter.go` (new), and their `_test.go` files. Depends on:
group 1 (tests use a stub `RegisterView`, never the group 2 register).
Disjoint from every file group 2 touches.

- [x] 3.1 Implement the `Rule` interface, the result type (`not-applicable |
      pass | fail | waived | unknown`), the recording `Facts` view with
      per-key label reads, the fact-supplier table as an explicit input, and
      the unobservable → `unknown` path per D6; verify unit tests cover the
      not-applicable, pass, fail, and unknown cases of "Each result is
      reachable" (unknown via a test-only rule reading an unregistered fact
      key), "No surveyor supplies the fact" and "Supplying source never
      covered the scope" (result only; the no-finding half is 4.1), "Covered
      but absent is not unknown", and "Evidence covers aggregate reads"
- [x] 3.2 Implement the evidence fingerprint (SHA-256 over sorted canonical
      tuples) per D7 and verify tests cover "Cosmetic churn leaves the
      fingerprint unchanged" (label order; location casing with locations
      built through `NewLocation`), "Unrelated label change leaves the
      fingerprint unchanged", and "Material change alters the fingerprint"
- [x] 3.3 Implement the starter rules `parcel-assigned`, `environment-set`, and
      `estate-single-location` in `core/rules` with `rules.Starter()` and
      verify unit tests (against a stub `RegisterView`) cover "Starter rules
      on an unaligned estate", "Inherited environment satisfies
      environment-set", "Fewer than two regional members is not applicable",
      "Aggregate predicate over members" (global ignored), and "Aggregate
      predicate detects disagreement"

## 4. Engine

Touches: `core/engine.go` (new), `core/finding.go` (new), and their
`_test.go` files. Depends on: groups 2 and 3. Not parallel-safe internally:
4.2 and 4.3 build on 4.1.

- [x] 4.1 Implement `Reconcile(Input) Output` per D5: build the register,
      evaluate every rule for every subject with waiver precedence, emit
      conformance findings for `fail` and classification-drift findings for
      disagreeing pins, each with identity, both claims, and fingerprint
      (state derivation is 4.3); verify unit tests cover "Failing rule raises
      a finding", "Passing rule raises nothing", "First reconciliation of an
      unlabeled estate", "Pin versus label", "Environment pin versus label",
      "Pin with no induction", "Disagreeing label does not overwrite the pin",
      "Agreeing label is silent", "One finding per divergence", the waived
      case of "Each result is reachable", and the no-finding half of "No
      surveyor supplies the fact" and "Supplying source never covered the
      scope"
- [x] 4.2 Verify determinism per D10: a test that shuffles observation and
      rule order and asserts identical output ("Same inputs, same outputs"),
      and a test that reconciles step-wise after each scripted survey/decision
      versus once over the accumulated ground truth and asserts identical
      final register and findings ("Continuous computation equals replay",
      S6.1)
- [x] 4.3 Implement derived finding state with waiver expiry against the
      `now` input and verify tests cover "Identical evidence does not
      re-raise" (state part), "Changed evidence reopens", "Expired waiver
      reopens" (including now equal to the expiry), "Waive without expiry"
      (state part), and "Waiver takes precedence over failure"

## 5. Core API

Touches: `core/service.go`, `core/parcel.go` (Parcel gains effective
environment), new `core/service_*_test.go` files, and — in 5.1 only, to keep
the tree building after the constructor changes — every existing
`NewService` caller: `core/service_test.go`, `cli/cli_test.go`,
`cmd/cadastre/main.go`. Depends on: group 4. Not parallel-safe internally:
every task edits `core/service.go`.

- [x] 5.1 Extend `Service` to take the `DecisionLog`, the rule set, and the
      supplier table, update every existing `NewService` caller so `go build
      ./...` and `go test ./...` stay green, and implement the commands
      `DeclareEstate`, `AssignParcel`, `SetEnvironment`, `SetTitle` with
      validation per D8 (duplicate/commons declaration, undeclared estate,
      unknown parcel, invalid title); verify tests cover "Duplicate
      declaration rejected", "Declaring the commons is rejected", "Assignment
      to an undeclared estate is rejected", "Assigning an unknown parcel is
      rejected", "Invalid title rejected", "Classification appears in the
      log", "Every owner declaration is logged", and "Rejected command leaves
      no trace" for each of these commands' rejection causes
- [x] 5.2 Implement `Adjudicate` per D8 (finding must exist, fingerprint must
      match, accept-reality only on registered facts; accept-reality appended
      as a `classify` decision per D4) and verify tests, which read the
      current fingerprint by calling `Reconcile` over the memory store and
      log, cover "Accept reality on classification drift", "Accept reality
      rejected for conformance", "Accept model raises a standing divergence"
      (state and register parts), "Waive with expiry", "Waive without
      expiry", "Stale fingerprint rejected", "Recorded decision carries the
      fingerprint", "Adjudicating an absent finding is rejected", "Superseded
      decision is retained", and "Rejected command leaves no trace" for the
      adjudication rejection causes
- [x] 5.3 Implement the queries `Estates`, `Estate` (spec + status per
      specs/estates), `Findings` with subject/estate/type/state filters and
      resolved-only-on-request, `StandingDivergences`, and `Record`; rewrite
      `ListParcels` to join current facts with the register (estate, title,
      effective environment); verify tests cover "Declaring a new estate",
      "The commons is implicit", "Assignment moves a parcel", "Reassignment
      leaves no overlap", "Assigning to the commons removes a parcel from its
      estate", "Setting a parcel's title", "Setting an estate's title",
      "Status reflects members and findings", "Default query shows what needs
      attention", "Resolved findings on request", "Filter by estate", "Filter
      by subject, drift type, and state", the standing-divergence listing in
      "Accept model raises a standing divergence", "A decision is visible on
      the next query", "Fresh estate lands in the commons", "Listing reflects
      the register", and "Listing carries effective environment", and that
      the existing `core/service_test.go` parcel tests ("Listing reflects
      observed identities", "Uncovered parcels are not dropped") still pass
- [x] 5.4 Verify the partition and append-only properties: a test applying
      random sequences of declare/assign/set/adjudicate commands (including
      rejected ones) through the service and asserting after each step that
      every currently existing parcel maps to exactly one estate ("Partition
      holds under any command sequence", S6.3) and that no logged decision
      has disappeared or changed ("No deletion path", E6.3)

## 6. Full cycle and wiring

Touches: 6.1 — `core/cycle_test.go` (new); 6.2 — `cmd/cadastre/main.go`,
`cli/cli.go`, and `cli/testdata/` only if a golden file must be refreshed;
6.3 — no files. Depends on: group 5. 6.1 and 6.2 are parallel-safe with each
other; 6.3 runs after 6.2.

- [x] 6.1 Write the S6.2 cycle test in `core`: fake surveyor → ingest →
      reconcile → findings → declare/assign/adjudicate → re-survey with
      identical, cosmetically changed, and materially changed evidence →
      re-reconcile, asserting each stage through the `Service` API only
      against the specs ("Assignment resolves one finding and exposes
      another", "Setting the estate environment clears the remaining
      finding", "Identity is stable across surveys", "Identical evidence does
      not re-raise", "Changed evidence reopens"); verify with `go test ./core
      -run Cycle`
- [x] 6.2 Wire `core.NoDecisions{}` and `rules.Starter()` in the composition
      root, keep the CLI text columns unchanged while JSON gains effective
      environment, and verify `go build ./...`, `go vet ./...`,
      `TestCoreImportsOnlyStdlib`, and the existing CLI golden/JSON tests in
      `cli/cli_test.go` pass with `parcels_list.golden` unchanged
- [x] 6.3 Run `cadastre parcels list` (text and `-o json`) and `cadastre
      freshness` against the existing local Postgres and verify the text
      output is unchanged from before this change (every parcel in the
      commons, title orphan), the JSON differs only by the added effective
      environment field, and `cadastre --help` lists no decision command
      (manual check; record the output in the task's completion note)

      Completion note (2026-12-13, local Postgres, last survey
      2026-08-30T02:57:14Z, 216 parcels): outputs captured from a `main`
      build before any code change and from this branch, then diffed.
      `parcels list` text: byte-identical, all 216 parcels `commons` /
      `orphan`. `parcels list -o json`: every parcel identical except the
      added `"environment": ""` field. `freshness`: identical
      (`Last survey: 2026-08-30T02:57:14Z (complete)`). `--help`:
      identical; its commands are completion, freshness, help, parcels,
      and sync, so there is no decision command.
