## MODIFIED Requirements

### Requirement: Parcels can be listed from the command line

A `parcels list` command SHALL render each parcel's identity, display name,
asset type, location, estate, effective environment, and title, as the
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

## ADDED Requirements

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
