# cli Specification

## Purpose

One-shot, stateless command-line queries over the core query API, rendering
human-readable text and stable JSON, and never touching the estate or the
database directly.

## Requirements

### Requirement: Parcels can be listed from the command line

A `parcels list` command SHALL render each parcel's identity, name, asset
type, location, estate, effective environment, and title, as the
register resolves them, read via the core query API only. An `--estate`
filter SHALL restrict the listing to that estate's members, the commons
included. `--asset-type` and `--location` filters SHALL restrict the listing
to parcels with exactly that asset type or location, and filters SHALL combine
conjunctively. (S2.23, S2.1, S2.14, S3.1, S3.3.)

#### Scenario: Listing after a survey

- **WHEN** the owner runs `parcels list` after at least one survey has been
  ingested
- **THEN** every currently existing parcel is rendered with identity, asset
  type, location, estate, effective environment, and title

#### Scenario: Listing reflects classification

- **WHEN** `payments` is declared with environment `prod`, a parcel is
  assigned to it, and the owner runs `parcels list`
- **THEN** that parcel is rendered with estate `payments` and environment
  `prod` in both the text and the JSON output, and every other parcel with
  estate `commons` and an unset environment

#### Scenario: Listing the commons

- **WHEN** one of two parcels has been assigned to `payments` and the owner
  runs `parcels list --estate commons`
- **THEN** only the parcel still in the commons is rendered

#### Scenario: Filtering by an undeclared estate is rejected

- **WHEN** the owner runs `parcels list --estate` naming an estate that has not
  been declared
- **THEN** the command exits non-zero with a message that the estate is not
  declared

#### Scenario: Listing by asset type and location

- **WHEN** the estate holds two `compute.googleapis.com/Route` parcels, one in
  `global` and one in `us-central1`, and a `compute.googleapis.com/Subnetwork`
  in `global`, and the owner runs
  `parcels list --asset-type compute.googleapis.com/Route --location global`
- **THEN** only the route in `global` is rendered

### Requirement: The parcel listing shows display names and key types

`parcels list` SHALL render each parcel's display name in addition to its name,
and a service account key's type in addition to its asset type, wherever one
was observed. The text form SHALL keep each parcel on one row, whatever
characters its display name contains. (S2.23, S2.25, S3.1.)

#### Scenario: Listing display names

- **WHEN** one parcel was observed with name `1234567890` and display name
  `Training images`, another with name `vm` and no display name, and the owner
  runs `parcels list`
- **THEN** the text output shows the first with both values and the second with
  `-` as its display name, and in the JSON output the first has `name` and
  `displayName` while the second has no `displayName`

#### Scenario: Listing key types

- **WHEN** a system-managed and a user-managed service account key were
  observed, and the owner runs `parcels list`
- **THEN** the text output shows their types as
  `iam.googleapis.com/ServiceAccountKey (system-managed)` and
  `iam.googleapis.com/ServiceAccountKey (user-managed)`, and in the JSON output
  `assetType` is the plain asset type and `keyType` holds the key type

#### Scenario: Control characters cannot break the text listing

- **WHEN** a parcel's display name contains a tab, a newline, or a terminal
  escape character, and the owner runs `parcels list`
- **THEN** the text output keeps the parcel on one row with each such character
  shown as a space, and the JSON output carries the observed value

### Requirement: Freshness and coverage are queryable

A freshness command SHALL report when the estate was last surveyed and what
that survey covered, and SHALL warn visibly when the latest survey was
partial. (S2.23, S2.17, E3.3.)

#### Scenario: Partial survey warns

- **WHEN** the latest survey has any failed source in its coverage
- **THEN** the freshness output includes a visible partial-coverage warning
  naming the failed sources

#### Scenario: Never surveyed

- **WHEN** freshness is queried before any survey has been ingested
- **THEN** the output states that the estate has never been surveyed

### Requirement: Output renders as text or JSON

Every query and command SHALL support human-readable text (default) and JSON
output selected by flag; the JSON form SHALL be well-formed and stable enough
to script against, carrying full identities and full fingerprints rather
than the abbreviations the text form may use. (S2.25, S3.1; the JSON shape is
the basis for a future MCP projection, G6.2.)

#### Scenario: JSON output

- **WHEN** a query command runs with the JSON output flag
- **THEN** stdout contains only well-formed JSON representing the same result
  as the text form

#### Scenario: JSON carries full identifiers

- **WHEN** `findings list` runs with the JSON output flag
- **THEN** each finding carries its full handle, its subject's kind and full
  name, its fact, its drift type, and its full fingerprint

#### Scenario: Command output as JSON

- **WHEN** a single-subject classification or adjudication command succeeds
  with the JSON output flag
- **THEN** stdout contains only well-formed JSON describing the recorded
  decision, including its sequence, kind, subject, and decision time

#### Scenario: Bulk command output as JSON

- **WHEN** a `parcels bulk` command succeeds with the JSON output flag
- **THEN** stdout contains only one well-formed JSON object describing the
  batch, as the bulk echo requirement defines it

### Requirement: Queries never survey

No CLI query SHALL trigger a survey or any GCP API call; surveying happens
only through sync mode (or a future explicit on-demand action). (E3.3, S3.1.)

#### Scenario: Query without GCP access

- **WHEN** any query command runs on a machine with no GCP credentials
- **THEN** the command succeeds against the local store without attempting any
  GCP call

### Requirement: Estates can be listed from the command line

An `estates list` command SHALL render the commons followed by every declared
estate in name order, each with its spec (environment, title) and status
(member count and open-finding count), read via the core query API only.
(S2.23, S2.1, G5.2.)

#### Scenario: Only the commons before any declaration

- **WHEN** the owner runs `estates list` after a survey of two parcels with no
  decisions recorded
- **THEN** exactly one estate is rendered, the commons, with two members

#### Scenario: Declared estates carry spec and status

- **WHEN** `payments` is declared with environment `prod`, one of two parcels
  is assigned to it, and the owner runs `estates list`
- **THEN** the commons is rendered first with one member and `payments` after
  it with environment `prod`, one member, and an open-finding count of zero

### Requirement: An estate can be shown with its members

An `estates show <estate>` command SHALL render one estate's spec, its status,
and the identity of each member parcel. Naming an estate that is neither the
commons nor declared SHALL be rejected. (S2.23, S2.1, G5.2.)

#### Scenario: Showing an estate

- **WHEN** a parcel has been assigned to `payments` and the owner runs
  `estates show payments`
- **THEN** the output lists that parcel's identity among the members of
  `payments` with the estate's environment, title, and open-finding count

#### Scenario: Showing an undeclared estate is rejected

- **WHEN** the owner runs `estates show` naming an estate that has not been
  declared
- **THEN** the command exits non-zero with a message that the estate is not
  declared

### Requirement: Findings can be listed from the command line

A `findings list` command SHALL render the current findings that need
attention (open and reopened), each with its abbreviated handle, abbreviated
fingerprint, state, drift type, fact, register claim, observed claim, and
subject, read via the core findings query only. (S2.23, S2.9, G5.3.)

#### Scenario: First reconciliation from the command line

- **WHEN** the owner runs `findings list` after a complete survey of one
  unlabeled parcel with no decisions recorded
- **THEN** exactly two findings are rendered for that parcel, both open
  conformance findings, one with fact `parcel-assigned` and one with fact
  `environment-set`

#### Scenario: Resolved findings are hidden by default

- **WHEN** one of a parcel's findings has been adjudicated accept-model with
  its current fingerprint and the owner runs `findings list`
- **THEN** the adjudicated finding is not rendered and the parcel's other
  finding is

### Requirement: Findings can be filtered from the command line

`findings list` SHALL accept filters by estate, parcel, rule, drift type, and
state, and a flag to include resolved findings; filters SHALL combine
conjunctively. An unknown drift type or state, or an undeclared estate, SHALL
be rejected. (S2.23, S2.14.)

#### Scenario: Filter by rule

- **WHEN** the owner runs `findings list --rule environment-set` while parcels
  have both `parcel-assigned` and `environment-set` findings
- **THEN** only findings whose fact is `environment-set` are rendered

#### Scenario: Filter by estate

- **WHEN** the owner runs `findings list --estate payments`
- **THEN** only findings whose subject is `payments` or one of its members
  are rendered

#### Scenario: Filter by parcel, drift type, and state

- **WHEN** the owner runs `findings list` with `--parcel` naming one parcel,
  with `--drift classification`, or with `--state reopened`
- **THEN** only findings matching that filter are rendered, respectively
  those whose subject is that parcel, whose drift type is classification, and
  whose state is reopened

#### Scenario: Include resolved findings

- **WHEN** a finding has been adjudicated accept-model and the owner runs
  `findings list --all`
- **THEN** the resolved finding is rendered with state resolved and outcome
  accept-model alongside the open findings

#### Scenario: Invalid filter value rejected

- **WHEN** the owner runs `findings list --state closed` or
  `findings list --drift sideways`
- **THEN** the command exits non-zero with a message naming the accepted
  values

### Requirement: A finding can be shown with its evidence

A `findings show <finding>` command SHALL render one finding, in any state,
with its subject, fact, drift type, state, register claim, observed claim,
full fingerprint, each evidence tuple it rests on, and its effective decision
if any, so the owner can see why the claims differ. (S2.23, S2.9, S2.11,
G5.3.)

#### Scenario: Showing a conformance finding

- **WHEN** the owner runs `findings show` naming the `parcel-assigned` finding
  of a parcel in the commons
- **THEN** the output includes the full fingerprint, the register and observed
  claims, and an evidence tuple for that parcel's membership

#### Scenario: Showing an adjudicated finding

- **WHEN** the owner runs `findings show` naming a finding that was waived
  with a reason and an expiry
- **THEN** the output includes state resolved, outcome waive, the reason, the
  expiry, and the decision's sequence

### Requirement: Findings are named by a handle prefix

On the command line a finding SHALL be named by its handle, or any prefix of
it at least four characters long, matched against all current findings
including resolved ones. A prefix matching no finding, or matching more than
one, SHALL be rejected without calling any core command. (S2.24, S2.9, S3.1.)

#### Scenario: Unique prefix resolves

- **WHEN** the owner names a finding by the abbreviated handle shown in
  `findings list`
- **THEN** the command acts on exactly that finding

#### Scenario: Ambiguous prefix rejected

- **WHEN** the owner names a finding by a prefix that two current findings'
  handles share
- **THEN** the command exits non-zero, the message lists the matching handles
  with their subjects and facts, and the decision log is unchanged

#### Scenario: Unknown prefix rejected

- **WHEN** the owner names a finding by a prefix that no current finding's
  handle has
- **THEN** the command exits non-zero with a message that no current finding
  matches, and the decision log is unchanged

#### Scenario: Prefix too short rejected

- **WHEN** the owner names a finding by a prefix shorter than four characters
- **THEN** the command exits non-zero with a message stating the minimum
  length, and the decision log is unchanged

### Requirement: Parcels are named by identity or unique suffix

On the command line a parcel SHALL be named by its full identity or by a
suffix of it made of whole path segments, matched against the currently
existing parcels. A reference matching no parcel, or more than one, SHALL be
rejected without calling any core command. (S2.24, S2.1, S3.1.)

#### Scenario: Full identity resolves

- **WHEN** the owner names a parcel by its full identity
- **THEN** the command acts on that parcel

#### Scenario: Segment suffix resolves

- **WHEN** the only existing parcel whose identity ends in `/instances/vm` is
  named as `vm` or as `instances/vm`
- **THEN** the command acts on that parcel

#### Scenario: Partial segment does not match

- **WHEN** the only parcel has identity ending in `/instances/vm` and the
  owner names `m`
- **THEN** the command exits non-zero with a message that no parcel matches,
  and the decision log is unchanged

#### Scenario: Ambiguous suffix rejected

- **WHEN** parcels ending in `/instances/vm` and `/disks/vm` both exist and the
  owner names `vm`
- **THEN** the command exits non-zero, the message lists both full identities,
  and the decision log is unchanged

### Requirement: Display names are not parcel references

A command SHALL NOT resolve a parcel reference by display name, because display
names are not unique and can change. (S2.24, S3.1.)

#### Scenario: Display name as a reference is rejected

- **WHEN** exactly one parcel has display name `Training images`, and the owner
  runs `parcels assign "Training images" payments`
- **THEN** the command exits non-zero with a message that no parcel matches,
  and no decision is recorded

### Requirement: Estates are declared and classified from the command line

`estates declare <estate>`, `estates set-environment <estate> <environment>`,
and `estates set-title <estate> <title>` SHALL each invoke exactly one core
command (declare estate, set environment, set title) for that estate and
record one decision. (S2.24, S2.1, S2.14.)

#### Scenario: Declaring and classifying an estate

- **WHEN** the owner runs `estates declare payments`, then
  `estates set-environment payments prod`, then
  `estates set-title payments deliberately-mine`
- **THEN** the decision log grows by exactly three decisions, and
  `estates show payments` reports environment `prod` and title
  deliberately-mine

#### Scenario: Duplicate declaration rejected from the command line

- **WHEN** the owner runs `estates declare payments` when `payments` is
  already declared
- **THEN** the command exits non-zero with core's message that the estate is
  already declared, and the decision log is unchanged

### Requirement: Parcels are classified from the command line

`parcels assign <parcel> <estate>`, `parcels set-environment <parcel>
<environment>`, and `parcels set-title <parcel> <title>` SHALL each resolve the
parcel reference and invoke exactly one core command (assign, set environment,
set title). Assigning to `commons` SHALL remove the parcel from its estate.
(S2.24, S2.1, S2.14, G5.4.)

#### Scenario: Assignment clears the assignment finding

- **WHEN** `payments` is declared, the owner runs `parcels assign vm payments`
  for a parcel in the commons that `vm` names uniquely, and then runs
  `findings list`
- **THEN** the parcel's `parcel-assigned` finding is not rendered and its
  `environment-set` finding still is

#### Scenario: Assigning back to the commons

- **WHEN** a member of `payments` is assigned with `parcels assign <parcel>
  commons`
- **THEN** `parcels list` shows the parcel in the commons and
  `estates show payments` no longer lists it

#### Scenario: Setting a parcel's title and environment

- **WHEN** the owner runs `parcels set-title vm deliberately-mine` and
  `parcels set-environment vm experiment`
- **THEN** `parcels list` shows the parcel with title deliberately-mine and
  environment `experiment`

#### Scenario: Assignment to an undeclared estate rejected from the command line

- **WHEN** the owner runs `parcels assign vm` naming an estate that has not
  been declared
- **THEN** the command exits non-zero with core's message that the estate is
  not declared, and the decision log is unchanged

### Requirement: Findings are adjudicated against the fingerprint the owner saw

`findings adjudicate <finding> <outcome>` SHALL require a `--fingerprint`
naming the fingerprint the owner saw, in full or as a prefix at least eight
characters long, and SHALL invoke the core adjudicate command with the full
current fingerprint only when the given value is a prefix of it; otherwise
the command SHALL be rejected as stale. (S2.24, S2.10, S2.11.)

#### Scenario: Adjudicating with the abbreviated fingerprint

- **WHEN** the owner adjudicates a finding accept-model, naming the
  abbreviated handle and abbreviated fingerprint shown by `findings list`
- **THEN** one decision is recorded carrying the finding's identity, outcome
  accept-model, and the finding's full fingerprint, and the finding is no
  longer rendered by `findings list`

#### Scenario: Stale fingerprint rejected from the command line

- **WHEN** a finding's evidence changed after the owner listed it and the
  owner adjudicates it with the fingerprint from that listing
- **THEN** the command exits non-zero with a message that the fingerprint does
  not match the finding's current evidence, and the decision log is unchanged

#### Scenario: Missing or short fingerprint rejected

- **WHEN** the owner runs `findings adjudicate` without `--fingerprint`, or
  with a fingerprint prefix shorter than eight characters
- **THEN** the command exits non-zero and the decision log is unchanged

#### Scenario: Unknown outcome rejected

- **WHEN** the owner runs `findings adjudicate` with an outcome other than
  accept-reality, accept-model, or waive
- **THEN** the command exits non-zero with a message naming the three
  outcomes, and the decision log is unchanged

### Requirement: Accept-reality on a conformance finding is refused with guidance

When the owner adjudicates a conformance finding accept-reality, the CLI
SHALL report core's rejection, which names waive as the way to accept a
conformance finding, and SHALL exit non-zero. (S2.24, S2.10.)

#### Scenario: Accept-reality refused for conformance

- **WHEN** the owner runs `findings adjudicate` with outcome accept-reality on
  a `parcel-assigned` finding with its current fingerprint
- **THEN** the command exits non-zero, the message mentions `waive`, the
  decision log is unchanged, and the finding is still open

#### Scenario: Accept-reality on classification drift

- **WHEN** `payments` and `billing` are declared, a parcel's membership is
  pinned to `payments`, its label says `estate=billing`, and the owner
  adjudicates the classification-drift finding accept-reality
- **THEN** one decision is recorded and `parcels list` shows the parcel in
  `billing`

### Requirement: Waivers are recorded with a reason and an optional expiry

`findings adjudicate <finding> waive` SHALL require `--reason` and SHALL
accept `--expires` as an RFC 3339 timestamp or a `YYYY-MM-DD` date, a date
meaning the end of that day in UTC (the expiry is 00:00 UTC the following
day, so the waiver holds through the whole named day). `--expires` on any other outcome SHALL be
rejected. (S2.24, S2.10; *waiver* in E1.)

#### Scenario: Waive with a date expiry

- **WHEN** the owner waives a conformance finding with a reason and
  `--expires 2027-01-31`
- **THEN** the recorded decision carries outcome waive, that reason, and
  expiry 2027-02-01T00:00:00Z, and the finding is resolved

#### Scenario: Waive without a reason rejected

- **WHEN** the owner waives a finding without `--reason`
- **THEN** the command exits non-zero and the decision log is unchanged

#### Scenario: Expiry on a non-waiver rejected

- **WHEN** the owner adjudicates a finding accept-model with `--expires`
- **THEN** the command exits non-zero and the decision log is unchanged

#### Scenario: Malformed expiry rejected

- **WHEN** the owner waives a finding with `--expires` that is neither an RFC
  3339 timestamp nor a `YYYY-MM-DD` date
- **THEN** the command exits non-zero with a message naming both accepted
  forms, and the decision log is unchanged

### Requirement: A successful command echoes the recorded decision

Each single-subject classification or adjudication command that succeeds
SHALL render the decision core recorded, including its sequence, kind,
subject, and the fact and value or outcome it records, and SHALL exit zero.
Bulk commands echo the batch instead, as "A bulk command echoes the batch it
recorded" defines. (S2.24, S2.25, S2.10.)

#### Scenario: Echo after assignment

- **WHEN** the owner runs `parcels assign vm payments` and it succeeds
- **THEN** the output names the decision's sequence, the parcel's full
  identity, fact membership, and value `payments`

### Requirement: Rejected commands exit non-zero and record nothing

When core rejects a command, or a reference cannot be resolved, the CLI SHALL
print the reason and exit non-zero, and the decision log SHALL be identical to
its state before the command. The CLI SHALL never append a decision itself.
(S2.24, S2.14, E6.3.)

#### Scenario: Unknown parcel leaves no trace

- **WHEN** the owner runs `parcels assign` with a reference matching no
  existing parcel
- **THEN** the command exits non-zero and the decision log is unchanged

### Requirement: Commands never survey

No classification or adjudication command SHALL trigger a survey or any GCP
API call; each acts only on the local ground truth through core. (E3.3, E6.1,
S3.1.)

#### Scenario: Command without GCP access

- **WHEN** any classification or adjudication command runs on a machine with
  no GCP credentials
- **THEN** the command completes against the local store without attempting
  any GCP call

### Requirement: Parcels are classified in bulk from the command line

`parcels bulk assign`, `parcels bulk set-environment`, and
`parcels bulk set-title` SHALL each take zero or more parcel references
followed by the value, and the selection flags `--asset-type`, `--location`,
and `--estate`. Each SHALL select the named parcels together with every parcel
the flags match, and SHALL invoke exactly one core batch command. The
single-parcel commands and their output SHALL be unchanged. (S2.24, S2.14,
S2.1, S3.1.)

#### Scenario: Assigning every route in the commons

- **WHEN** `payments` is declared, three routes and one subnetwork are in the
  commons, and the owner runs `parcels bulk assign payments --asset-type
  compute.googleapis.com/Route --estate commons`
- **THEN** the command exits zero, the decision log grows by exactly three
  decisions, and `parcels list --estate payments` renders exactly the three
  routes

#### Scenario: Naming several parcels

- **WHEN** the owner runs `parcels bulk set-title vm-a vm-b deliberately-mine`
  where `vm-a` and `vm-b` each name one parcel uniquely
- **THEN** the decision log grows by exactly two decisions and `parcels list`
  shows both parcels with title deliberately-mine

#### Scenario: Named parcels and flags are combined

- **WHEN** the owner runs `parcels bulk set-environment vm experiment
  --asset-type compute.googleapis.com/Route` with two routes and a parcel
  named by `vm` that is not a route
- **THEN** exactly three decisions are recorded, one for `vm` and one for each
  route

#### Scenario: Single-parcel command output is unchanged

- **WHEN** the owner runs `parcels assign vm payments` with and without
  `-o json`
- **THEN** the output is the single recorded decision, rendered exactly as
  before this change

### Requirement: Every bulk reference must resolve before anything is recorded

Each parcel reference given to a bulk command SHALL be resolved as the
single-parcel commands resolve one. If any reference matches no parcel, or more
than one, the command SHALL exit non-zero, report that reference, invoke no
core command, and leave the decision log unchanged. (S2.24, S2.14, S3.1.)

#### Scenario: One ambiguous reference rejects the command

- **WHEN** parcels ending in `/instances/vm` and `/disks/vm` both exist and the
  owner runs `parcels bulk set-title db vm deliberately-mine`, where `db`
  names one parcel uniquely
- **THEN** the command exits non-zero, the message lists both identities `vm`
  matches, and the decision log is unchanged

#### Scenario: One unknown reference rejects the command

- **WHEN** the owner runs `parcels bulk assign vm nosuch payments` where
  `nosuch` names no parcel
- **THEN** the command exits non-zero with a message that no parcel matches
  `nosuch`, and the decision log is unchanged

### Requirement: Bulk rejections exit non-zero and record nothing

When the core batch command rejects a bulk command, the CLI SHALL print core's
reason and exit non-zero, and the decision log SHALL be identical to its
state before the command. That includes an empty selection, an undeclared
target or filter estate, and an invalid value. (S2.24, S2.14, E6.3.)

#### Scenario: Empty selection rejected from the command line

- **WHEN** the owner runs `parcels bulk assign payments --asset-type
  sqladmin.googleapis.com/Instance` and no such parcel exists
- **THEN** the command exits non-zero with a message that the selection
  matches no parcel, and the decision log is unchanged

#### Scenario: No selection at all is rejected

- **WHEN** the owner runs `parcels bulk assign payments` with no parcel
  reference and no selection flag
- **THEN** the command exits non-zero with a message that the selection
  matches no parcel, and the decision log is unchanged

#### Scenario: Bulk assignment to an undeclared estate rejected

- **WHEN** the owner runs `parcels bulk assign nosuch --estate commons`
  naming an estate that has not been declared
- **THEN** the command exits non-zero with core's message that the estate is
  not declared, and the decision log is unchanged

#### Scenario: Undeclared filter estate rejected

- **WHEN** the owner runs `parcels bulk set-title deliberately-mine --estate
  nosuch`
- **THEN** the command exits non-zero with a message that the estate is not
  declared, and the decision log is unchanged

### Requirement: A bulk command can be previewed with a dry run

With `--dry-run`, a bulk command SHALL invoke only the core plan query and
SHALL render the parcels the batch would record and those it would skip. It
SHALL record nothing, and SHALL exit non-zero on the same rejections as the
real command. (S2.24, S2.14, S3.1.)

#### Scenario: Dry run records nothing

- **WHEN** the owner runs `parcels bulk assign payments --asset-type
  compute.googleapis.com/Route --dry-run` with three routes in the commons
- **THEN** the command exits zero, the output names all three routes' full
  identities as parcels that would be recorded, and the decision log is
  unchanged

#### Scenario: Dry run reports rejections

- **WHEN** the owner runs a bulk command with `--dry-run` whose selection
  matches no parcel
- **THEN** the command exits non-zero with the empty-selection message and the
  decision log is unchanged

### Requirement: A bulk command echoes the batch it recorded

A successful bulk command SHALL render each recorded decision with its
sequence, kind, the parcel's full identity, fact, and value, then each skipped
parcel's full identity, then the number recorded and skipped. With `-o json`
it SHALL print one object with the dry-run flag, the fact, the value, and
arrays of matched identities, skipped identities, and recorded decisions;
arrays SHALL be `[]`, never `null`, when empty. (S2.24, S2.25, G6.2.)

#### Scenario: Text echo of a batch

- **WHEN** two of three selected parcels are recorded and one is skipped
- **THEN** the output has one line per recorded decision naming its sequence,
  the parcel's full identity, fact, and value, one line naming the skipped
  parcel's full identity, and a final line stating two recorded and one
  skipped

#### Scenario: JSON echo of a batch

- **WHEN** the same batch runs with `-o json`
- **THEN** stdout is one well-formed JSON object with `dryRun` false, `fact`
  and `value` as given, `matched` holding all three full identities in
  identity order, `skipped` holding the one skipped identity, and `decisions`
  holding two decision objects in the shape the single-parcel commands print

#### Scenario: JSON echo of a dry run

- **WHEN** a bulk command runs with `--dry-run -o json`
- **THEN** stdout is one well-formed JSON object with `dryRun` true, `matched`
  and `skipped` as the real run would report them, and `decisions` an empty
  array

#### Scenario: Re-run reports everything skipped

- **WHEN** `parcels bulk assign payments --asset-type
  compute.googleapis.com/Route` succeeded and is run again unchanged
- **THEN** the command exits zero, records nothing, and reports every route as
  skipped with zero recorded

#### Scenario: Re-running a commons-filtered assignment matches nothing

- **WHEN** `parcels bulk assign payments --asset-type
  compute.googleapis.com/Route --estate commons` succeeded for every route and
  is run again unchanged
- **THEN** the command exits non-zero with a message that the selection
  matches no parcel, because no route is still in the commons, and the
  decision log is unchanged
