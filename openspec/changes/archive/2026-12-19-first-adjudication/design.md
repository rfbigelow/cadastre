# Design: first-adjudication

## Context

Core already has every command and query this change needs (`core/service.go`):
`DeclareEstate`, `AssignParcel`, `SetEnvironment`, `SetTitle`, `Adjudicate`,
`Estates`, `Estate`, `Findings(FindingFilter)`, `ListParcels`, and `Record`.
Each reconciles on read. The CLI (`cli/cli.go`) is a cobra tree with `sync`,
`parcels list`, and `freshness`. It takes a `-o text|json` persistent flag and
reaches core through `App.Connect`. `App.Surveyors` is built lazily, so a query
never needs GCP. The binary wires `core.NoDecisions{}`. The
`postgres-decision-log` change replaces that wiring and is a prerequisite (see
proposal.md). This change leaves `cmd/cadastre/main.go` alone.

Two constraints shape the design:

- **S3.1, the CLI is stateless.** Nothing can depend on an earlier
  invocation, such as "row 3 of the last listing".
- **S2.10/S2.11, decisions are bound to the evidence the owner saw.** Core
  enforces this by matching fingerprints. The CLI must not undo it by filling
  in a fingerprint the owner never looked at.

## Goals / Non-Goals

**Goals:**

- Give each core command a CLI form and each relevant core query a CLI view,
  with no new behavior beyond identifier resolution and rendering.
- Make the 216-parcels-in-the-commons workflow workable: list what is in the
  commons, name a parcel briefly, assign it, and see its findings change.
- Fix the JSON shapes, because a future MCP projection will build on them.
- Split `cli/` by noun so the work parallelizes across disjoint files.

**Non-Goals:**

- No Postgres work and no change to `cmd/cadastre`. Both belong to the
  prerequisite, which also owns the new `decision-log` capability spec. No
  persistence requirement is added to `adjudication` or `cli` here.
- README "Status" and REVIEW.md are also edited by the prerequisite. This
  change's edits to them land after it and extend its text.
- No materialized projections. Every command still reconciles on read.
- No scores, no rebuild, no on-demand survey, no TUI.
- No bulk or batch commands, no decision-log view, no standing-divergence view
  (see Open Questions).

## Decisions

### D1: A noun-verb command tree

The commands are `estates list|show|declare|set-environment|set-title`,
`parcels list|assign|set-environment|set-title`, and
`findings list|show|adjudicate`. Every command sits under the cadastral noun it
acts on, so `--help` at each noun shows everything the owner can do to it. This
also extends the existing `parcels list` naturally.

*Alternative rejected:* the literal S3.1 grouping, with top-level `adjudicate`
and a `classify assign|title|environment` group. `classify title` would have to
take either a parcel or an estate. That needs a subject syntax such as
`estate:payments` or `--estate`, which adds an ambiguity the noun tree avoids.
S3.1 names command families, not a syntax. This tree covers the same families.

### D2: Name a parcel by full identity or by a whole-segment suffix

A parcel reference matches an existing parcel when it equals the full identity,
or when the identity ends with `"/" + ref`. Matching runs over the currently
existing parcels from `ListParcels`. Exactly one match is required. If several
parcels match, the CLI rejects the reference and lists every candidate's full
identity. If none match, it rejects the reference. The owner types `vm` or
`instances/vm` and only lengthens the reference when it collides.

*Alternatives rejected:*

- **Display name (the `name` fact).** Names are not unique across asset types
  (a disk and an instance are often both `vm`). They can also be absent.
  Segment suffixes already reach the last segment, which usually is the name.
- **A short hash handle for parcels.** It is opaque, and the owner would have
  to list the parcels to find it. CAI paths are already meaningful.
- **Substring or glob matching.** `m` would match `vm`, `mysql`, and more. For
  write commands a surprising match is worse than a rejection.
- **Row numbers from the last listing.** These break S3.1's statelessness.

### D3: A finding handle is an identity digest that core derives

`FindingID.Handle()` returns the lowercase hex SHA-256 of the identity's
canonical parts: subject canonical form, fact canonical form, and drift type,
joined by the unit separator `\x1f`. This follows the same convention as the
evidence fingerprint. The handle depends only on identity. It survives changes
in evidence and state, so a waiver's handle is the same after the finding is
reopened. Text output shows the first 8 characters. JSON carries all 64. Any
unique prefix of at least 4 characters resolves (D5). Resolution includes
resolved findings, because the owner may re-adjudicate a waived one.

Core derives the handle so that the CLI, the TUI, and a future MCP projection
all agree on one value. It is a pure function of a value type, which fits
core's rules.

*Alternatives rejected:*

- **Naming a finding by `<parcel-ref> <fact>`.** It is readable, but it takes
  two arguments. It also relies on rule names never colliding with registered
  facts, and it cannot name estate subjects without a subject syntax.
- **A handle digested over identity and fingerprint.** That handle would carry
  the evidence binding as well. But it changes whenever evidence changes, so
  it is not stable, and it makes "absent" indistinguishable from "stale".
- **Deriving the handle in `cli/`.** Other presentations would have to copy
  the algorithm, and the JSON field would not be a domain fact.
- **Splitting `FindingID.String()` on spaces.** This is fragile. The digest
  input uses a separator that cannot occur in names.

### D4: The owner supplies the fingerprint, as a prefix of at least 8 characters

`findings adjudicate` requires `--fingerprint`. The CLI resolves the handle,
reads the finding's current fingerprint, and checks the supplied value:

- If the supplied value is a prefix of the current fingerprint, the CLI passes
  the **full current** fingerprint to `core.Adjudicate`.
- Otherwise the CLI passes the supplied value **unchanged**, and core rejects
  it with `ErrStaleFingerprint`.

Either way the rejection comes from core. Core reconciles again before it
appends, so if a sync changes the evidence between the CLI's read and the
append, the command is still rejected. Text output prints the first 8
characters of each fingerprint in `findings list` and the full value in
`findings show`.

*Alternatives rejected:*

- **Defaulting to the current fingerprint when the flag is omitted.** The
  decision would be bound to evidence the owner may not have seen, which is
  what S2.11 forbids.
- **Requiring all 64 characters.** Unusable by hand. Eight hex characters
  (32 bits) is plenty when there are only a few hundred findings, and each
  value is checked against one specific finding, not searched for.
- **Having the CLI reject a stale fingerprint itself.** That duplicates core's
  check and its message. Passing the value through keeps one source of truth.

### D5: Reference resolution lives in `cli/refs.go`, over core queries

`resolveParcel(ctx, svc, ref)` uses `ListParcels`. `resolveFinding(ctx, svc,
ref)` uses `Findings(FindingFilter{IncludeResolved: true})` and
`Handle()`. Both return typed errors, `ErrNoMatch` and `ErrAmbiguous`, and the
ambiguity error carries the candidates. The minimum lengths are constants:
4 for a handle prefix and 8 for a fingerprint prefix.

*Alternative rejected:* resolver queries in core. Core's API takes identities.
Abbreviations are a typing convenience for the command line. The TUI selects
from lists, and MCP clients pass the full identities carried in JSON.

**Cost.** A command now reconciles twice: once to resolve, once inside the
core command. At personal scale (E4.2) this does not matter.

### D6: The rule filter is a core `FindingFilter.Fact`

`FindingFilter` gains a `Fact *FactRef` field that matches `f.ID.Fact`. The
`--rule NAME` flag maps to `RuleRef(NAME)`. There is no CLI flag for
registered facts yet. `--drift classification` already covers them in
practice.

*Alternative rejected:* filtering in the CLI after the query returns. The TUI
would have to repeat it, and S2.14 puts filtering in the query API.

### D7: Core requires a reason for a waiver

`Adjudicate` gains `ErrWaiverWithoutReason`, which rejects `OutcomeWaive` when
`strings.TrimSpace(Reason) == ""`. The check runs before reconciliation, next
to the expiry check. Accept-reality and accept-model keep an optional reason.

*Alternative rejected:* a CLI-only required flag. The TUI's inline
adjudication (S2.28) would be free to record reasonless waivers. The glossary
defines a waiver as having a reason, so it is a domain rule.

### D8: Expiry parsing

`--expires` accepts either of two forms:

- An RFC 3339 timestamp, converted to UTC.
- A `YYYY-MM-DD` date, meaning the end of that day in UTC: the expiry is
  stored as `00:00:00Z` on the following day. So "expires 2027-01-31" means
  the waiver holds through the whole of the 31st and lapses at
  2027-02-01T00:00:00Z. Core holds a waiver while `now` is before its expiry
  (core/finding.go), so storing the next midnight covers every instant of the
  named day without a `23:59:59.999999` boundary.

Anything else is rejected with a message that names both forms. The CLI sends
`--expires` on any outcome to core unchanged, and core rejects it with
`ErrExpiryWithoutWaiver`. An expiry in the past is passed through and accepted
(see Open Questions).

*Alternative rejected:* a date meaning `00:00:00Z` that day (the start of
the day). It reads as "expires after the 31st" to a person but would lapse as
the 31st begins; the owner chose end-of-day.

*Alternative rejected:* `23:59:59Z` that day. It leaves the final second
uncovered and stores a less obvious instant than the next midnight.

*Alternative rejected:* local-timezone dates. They depend on the host, and the
golden tests would vary with the machine running them.

### D9: JSON shapes (S2.25, G6.2)

Every listing is a top-level JSON array, `[]` when empty and never `null`.
Unset strings render as `""` and are never omitted, following the existing
`parcels list` convention. Exceptions are marked optional below. Field names
are camelCase, and timestamps are RFC 3339 UTC.

| Object | Fields |
|---|---|
| subject | `kind` (`"parcel"` or `"estate"`), `name` (full identity or estate name) |
| parcel | Unchanged: `identity`, `name`?, `assetType`?, `location`?, `estate`, `title`, `environment`, `labels`? |
| estate | `name`, `environment`, `title`, `members` (array of identities), `openFindings` (int) |
| finding | `handle` (64 hex), `subject`, `fact`, `drift`, `state`, `registerClaim`, `observedClaim`, `fingerprint` (64 hex), `decision` (decision object or `null`) |
| finding, `findings show` only | All finding fields plus `evidence`: an array of `{subject, fact, state, value}` |
| decision | `seq`, `decidedAt`, `kind`, `subject`, plus `fact`?, `value`?, `drift`?, `fingerprint`?, `outcome`?, `reason`?, `expiry`? |

Fields marked `?` are omitted when empty, because which fields apply depends
on the decision kind (see `core.Decision`).

- `estates list` and `estates show` share the estate object.
- Write commands print the recorded decision object.

REVIEW.md gains a "worth mentioning" convention: renaming or removing a JSON
field, or changing its type, is a breaking change for the future MCP
projection. Adding a field is not.

*Alternative rejected:* a subject as the canonical string
(`parcel://...`). Scripts would have to parse the prefix. A structured object
costs nothing.

### D10: Text rendering

The text tables use `tabwriter` with the existing settings.

- **`parcels list`:** `NAME TYPE LOCATION ESTATE ENVIRONMENT TITLE IDENTITY`.
  An unset environment renders as `-`. The identity stays last because it is
  long.
- **`estates list`:** `NAME ENVIRONMENT TITLE MEMBERS FINDINGS`.
- **`findings list`:** `HANDLE FINGERPRINT STATE DRIFT FACT REGISTER OBSERVED
  SUBJECT`. Handle and fingerprint show 8 characters. The subject is the full
  identity or estate name, last.
- **`estates show` and `findings show`:** `key: value` lines, followed by an
  indented list of members or evidence tuples.
- **Write commands:** one line, `decision <seq> recorded: <kind> <subject>
  <fact>=<value>` for classifications and `decision <seq> recorded: adjudicate
  <handle8> <outcome> (fingerprint <fp8>)` for adjudications. `<subject>` is
  the canonical form (`estate:payments` or `parcel://...`).

The golden files fix these layouts, and the specs do not.

### D11: File layout in `cli/`

| File | Contents |
|---|---|
| `cli.go` | `App`, `Root()`, `sync`, `freshness`, `writeJSON`. `Root()` adds `a.parcelsCmd`, `a.estatesCmd`, and `a.findingsCmd`. |
| `render.go` | Shared DTOs (subject, decision) and the decision echo |
| `refs.go` | Reference resolution (D5) |
| `parcels.go` | `parcels list`, `assign`, `set-environment`, `set-title` |
| `estates.go` | `estates list`, `show`, `declare`, `set-environment`, `set-title` |
| `findings.go` | `findings list`, `show`, `adjudicate`, expiry parsing |

Tests mirror the source files: `refs_test.go`, `parcels_test.go`,
`estates_test.go`, `findings_test.go`. Shared fixture helpers live in
`cli_test.go`. Golden files are prefixed by noun (`estates_*.golden`,
`findings_*.golden`), so parallel work never touches the same golden file.

### D12: Test fixture

`newFixture` changes from `core.NoDecisions{}` to `memory.NewDecisionLog()` and
`core.WithClock(func() time.Time { return day(1) })`, which keeps state and
expiry deterministic. `postgres-decision-log` makes both decision logs
normalize `DecidedAt` and `Expiry` to UTC truncated to microseconds on
append. Test clocks and expiries must therefore be microsecond-or-coarser
(`day(n)` and date expiries are whole seconds), so the echoed decision times
in the golden files match what either log returns. The fixture keeps the log so tests can assert that it is
unchanged after a rejection, comparing `All()` before and after. A
multi-parcel fake surveyor fixture, plus a helper that syncs it, seeds the
estate. Tests never use Postgres or GCP. One test needs two findings whose
handles share a 4-character prefix. It finds such a pair by generating fixture
parcels until two handles collide. That is deterministic because handles are
deterministic, and it is cheap because of the birthday bound over 16^4.

## Risks / Trade-offs

- **The binary cannot record decisions until `postgres-decision-log`
  merges.** → The proposal states the dependency. Write commands fail with
  `core.ErrNoDecisionLog`'s message rather than silently. The tests use the
  in-memory log.
- **A sync can run between resolution and the core command.** → Core
  re-reconciles and re-validates the finding's presence and fingerprint, and
  the parcel's existence, before it appends (D4, D5).
- **Text-layout churn in `parcels_list.golden`.** → Expected and tied to the
  modified `parcels list` requirement. The reviewer sees a matching behavior
  change.
- **A 4-character handle prefix collides more often as findings grow.** →
  Ambiguity is rejected and the candidates are listed. Text output shows 8
  characters, and with 8 a collision is very unlikely.
- **Hand-assigning 216 parcels one command at a time is slow.** → A shell loop
  over `parcels list -o json` works today. A batch command is an open question
  because it needs a new core command to stay atomic.

## Migration Plan

There is no data migration. The code and spec work (task groups 1 to 5 and 7)
can merge before or after `postgres-decision-log`, because it touches neither
`cmd/cadastre` nor `store/postgres`. The binary's write commands stay inert
until the prerequisite lands. The docs edits (group 6) land after the
prerequisite and extend its README and REVIEW.md text. Rollback means reverting the CLI. Decisions
already recorded stay valid, because the core port and schema are unchanged.

## Owner Decisions

Confirmed by the owner on 2026-12-19:

- A waiver requires a reason, enforced in core (D7).
- The noun-verb command tree (D1) replaces S3.1's literal top-level
  `adjudicate` and `classify`; S3.1 is reworded in the planning PR to name the
  command families rather than a syntax.
- A `YYYY-MM-DD` expiry means the end of that day in UTC (D8).
- Minimum prefixes: 4 characters for a finding handle, 8 for a fingerprint.
- `parcels list` gains an ENVIRONMENT column, shown as `-` when unset.
- Waivers whose expiry is already past stay accepted and reopen at once.
- The accept-reality echo shows what core recorded, a `classify` decision,
  with the finding as context: `decision 5 recorded: classify vm
  membership=billing (accept-reality on 17ea8049)`. This refines D10's
  adjudication echo layout for this one outcome, so the echo names the kind,
  subject, fact and value as the echo requirement asks (decided 2026-12-19,
  after verification).

## Open Questions

These can be answered later without changing the specs or tasks of this change.
Each would be its own follow-up.

- **Bulk assignment.** Should `parcels assign` take several parcels, or a
  filter such as `--asset-type`? Core appends one decision per call, so a CLI
  loop could partly succeed. Rejected commands are supposed to leave no trace,
  and the way to keep that is a new core batch command that appends all or
  nothing.
- **Decision log and standing divergences in the CLI.** Core already has
  `Decisions()` and `StandingDivergences()`. Should the CLI add `decisions
  list` and `findings list --standing`?
- **Free-text validation.** The Postgres decision log rejects NUL bytes and
  invalid UTF-8 in text fields (reason, estate name, value), and the memory
  log accepts them. Nothing is lost, because the append fails atomically.
  But a reason that passes in-memory CLI tests could fail in production.
  Should core reject such text with a domain error before appending?
  (Found while verifying `postgres-decision-log`.)
- **Freshness in query output.** Should `findings list` and `estates list`
  print a header with the last survey time, plus a warning when coverage was
  partial (E3.3)? `freshness` covers this today.
