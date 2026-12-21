# findings Specification

## Purpose

Atomic findings: one compiler-diagnostic-style report per divergence, with
stable identity, both claims, a normalized evidence fingerprint, and a
lifecycle state derived from the owner's decisions.

## Requirements

### Requirement: Findings are atomic with stable identity

Each finding SHALL report exactly one divergence and SHALL carry subject, fact,
drift type, register claim, observed claim, and evidence fingerprint. Its
identity SHALL be (subject, fact, drift type), stable across reconciliations
while the divergence persists. Two divergences on the same subject SHALL be two
findings. (S2.9, S6.9; *finding* in E1.)

#### Scenario: One finding per divergence

- **WHEN** a parcel in the commons with no environment fails both
  `parcel-assigned` and `environment-set`
- **THEN** two conformance findings exist for that parcel, one with fact
  `parcel-assigned` and one with fact `environment-set`, with distinct
  identities

#### Scenario: Identity is stable across surveys

- **WHEN** `payments`, `billing`, and `ledger` are declared, a parcel's
  membership is adjudicated to `payments`, a survey observes label
  `estate=billing`, and a later survey observes label `estate=ledger`
- **THEN** after each survey exactly one classification-drift finding exists
  for (parcel, membership), with the same identity both times and different
  fingerprints

### Requirement: The fingerprint digests normalized evidence

A finding's fingerprint SHALL be a digest over the normalized values of the
evidence consulted, with a summary standing in for the reads it summarizes, so
that cosmetic changes in a source (label ordering, casing of a location) leave
the fingerprint unchanged and material changes alter it. (S2.11; *evidence
fingerprint*, *normalization* in E1.)

#### Scenario: Cosmetic churn leaves the fingerprint unchanged

- **WHEN** a later survey observes the same labels in a different order, or a
  location consulted by the finding's evidence in different letter case
- **THEN** the finding's fingerprint is unchanged

#### Scenario: Unrelated label change leaves the fingerprint unchanged

- **WHEN** a finding's evidence consulted only a parcel's `estate` label and a
  later survey adds, removes, or changes a different label on that parcel
- **THEN** the finding's fingerprint is unchanged

#### Scenario: Material change alters the fingerprint

- **WHEN** a later survey observes a different normalized value for a fact
  the finding's evidence consulted, and that changes an entry the fingerprint
  digests (for example, an estate's only member in `us-west1` moves to
  `us-east1`, which changes the estate's region set)
- **THEN** the finding's fingerprint differs

### Requirement: Finding state is derived from decisions and evidence

A finding's state SHALL be `open` when no effective decision addresses its
identity; `resolved` (with the decision's outcome) when the effective decision's
fingerprint equals the finding's current fingerprint and, for a waiver, its
expiry has not passed; and `reopened` when an effective decision exists but its
fingerprint differs from the current one or its waiver has expired. State SHALL
never be set directly. (S2.9, S2.11, S6.5, G5.3.)

#### Scenario: Identical evidence does not re-raise

- **WHEN** a finding is adjudicated accept-model and a later survey yields the
  same fingerprint
- **THEN** the finding's state is resolved with outcome accept-model and the
  default findings query does not return it

#### Scenario: Changed evidence reopens

- **WHEN** a finding is adjudicated and a later survey yields a different
  fingerprint
- **THEN** the finding's state is reopened and its register and observed claims
  reflect the new evidence

#### Scenario: Expired waiver reopens

- **WHEN** a finding was waived with an expiry and reconciliation runs with a
  current time at or after that expiry, with the fingerprint unchanged
- **THEN** the finding's state is reopened and its rule no longer evaluates as
  waived for that subject

### Requirement: Findings are queryable with filters

The findings query SHALL return the current findings and SHALL support
filtering by subject, by estate (findings whose subject is the estate or one of
its members), by fact (a rule name or a registered fact), by drift type, and by
state. Resolved findings SHALL be included only when asked for. (S2.14, S2.23.)

#### Scenario: Default query shows what needs attention

- **WHEN** findings are queried with no filter while open, reopened, and
  resolved findings all exist
- **THEN** exactly the open and reopened findings are returned

#### Scenario: Resolved findings on request

- **WHEN** findings are queried asking to include resolved findings
- **THEN** resolved findings are returned alongside open and reopened ones

#### Scenario: Filter by estate

- **WHEN** findings are queried for `payments`
- **THEN** only findings whose subject is `payments` or one of its members are
  returned

#### Scenario: Filter by subject, drift type, and state

- **WHEN** findings are queried filtered by a parcel, by drift type
  classification, or by state reopened
- **THEN** only findings matching that filter are returned, respectively those
  whose subject is the parcel, whose drift type is classification, and whose
  state is reopened

#### Scenario: Filter by fact

- **WHEN** findings are queried filtered by the rule `environment-set` while
  every parcel in the commons has both a `parcel-assigned` and an
  `environment-set` finding
- **THEN** only the `environment-set` findings are returned, one per parcel

### Requirement: A finding has a stable handle derived from its identity

Each finding SHALL have a handle: a lowercase hexadecimal digest of its
identity (subject, fact, drift type) and of nothing else, so that the handle is
the same in every reconciliation in which the finding exists, whatever its
evidence, fingerprint, or state, and differs between findings with different
identities. (S2.9, S2.24, S3.1.)

#### Scenario: Handle survives changed evidence

- **WHEN** a finding is adjudicated and a later survey changes its evidence so
  that its fingerprint differs and it is reopened
- **THEN** its handle is the same before and after the survey

#### Scenario: Distinct identities have distinct handles

- **WHEN** a parcel has both a `parcel-assigned` and an `environment-set`
  finding
- **THEN** the two findings have different handles
