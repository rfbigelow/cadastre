## MODIFIED Requirements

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

## ADDED Requirements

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
