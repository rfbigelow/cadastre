# survey Specification

## Purpose

Performing a survey of the owner's GCP estate: translating Cloud Asset
Inventory results into sourced, timestamped observations behind the surveyor
port, and recording what each survey actually covered.

## Requirements

### Requirement: CAI sweep produces sourced observations

A survey SHALL attempt all CAI-visible asset types and SHALL translate each
observed resource into observations tagged with source = CAI and the survey
timestamp. Core SHALL handle observations only through the surveyor port and
SHALL NOT reference GCP types. (S2.15, S2.18, S3.4; grain bounded by the CAI
survey horizon, E3.2.)

#### Scenario: Resources become observations

- **WHEN** a survey runs against an estate containing CAI-visible resources
- **THEN** each resource yields observations carrying its identity, source =
  CAI, and the survey timestamp

#### Scenario: Sub-resources are out of grain

- **WHEN** a surveyed resource contains sub-resources CAI cannot see (e.g.,
  in-cluster Kubernetes objects)
- **THEN** no observations are produced for the sub-resources and the survey
  is not marked as having failed on their account

### Requirement: Service account keys are observed whatever their type

A survey SHALL observe every service account key the source reports, whether
Google or the owner manages it, and SHALL record its key type when the source
reports one. It SHALL NOT skip a key because of its type, and SHALL NOT infer a
type the source did not report. (S2.15, S2.18, E6.5.)

#### Scenario: System-managed key is observed and labeled

- **WHEN** a survey finds a service account key whose reported type is
  `SYSTEM_MANAGED`
- **THEN** the key's existence is observed and its key type is observed as
  `system-managed`

#### Scenario: User-managed key is observed and labeled

- **WHEN** a survey finds a service account key whose reported type is
  `USER_MANAGED`
- **THEN** the key's existence is observed and its key type is observed as
  `user-managed`

#### Scenario: Missing key type is not guessed

- **WHEN** a survey finds a service account key with a missing, empty, or
  `KEY_TYPE_UNSPECIFIED` type
- **THEN** the key's existence is observed and no key type is observed for it

#### Scenario: Key type is read only from service account keys

- **WHEN** a survey finds a resource of another asset type whose data has a
  `keyType` field
- **THEN** no key type is observed for it

### Requirement: Surveys are read-only

A survey SHALL invoke only read APIs; no create, update, or delete operation
is ever issued against cloud state, under any outcome. (E6.1, E3.1.)

#### Scenario: Only read calls issued

- **WHEN** any survey runs, including one that encounters errors
- **THEN** every GCP API call made is a read operation

### Requirement: Every survey records its coverage

A survey SHALL record which sources and scopes it attempted and, for each,
whether it succeeded or failed, so that "not observed" is always
distinguishable from "observed absent". A survey with any failed source SHALL
be queryable as partial. (S2.17, E6.5, E3.3.)

#### Scenario: Partial coverage recorded

- **WHEN** one source or scope fails during a survey while others succeed
- **THEN** the survey's coverage marks that source as failed and the survey
  reports as partial

#### Scenario: Complete coverage recorded

- **WHEN** every attempted source and scope succeeds
- **THEN** the survey's coverage marks all sources covered and the survey
  reports as complete

### Requirement: Surveys are resilient to throttling and partial failure

Throttled requests SHALL be retried with backoff within GCP quotas; failure of
one source or scope SHALL NOT abort the rest of the survey. (S2.15, E3.5.)

#### Scenario: Throttling is retried

- **WHEN** the CAI API throttles a request during a survey
- **THEN** the request is retried and, on eventual success, its observations
  are recorded normally

#### Scenario: One failing scope does not abort the survey

- **WHEN** a scope fails permanently during a survey
- **THEN** remaining scopes are still surveyed and the failure is recorded in
  coverage

### Requirement: A fake surveyor satisfies the surveyor port

Any surveyor SHALL produce the same observation type behind the surveyor port,
and a fake surveyor SHALL be able to drive the full ingest path without GCP.
(S2.18, S6 groundwork.)

#### Scenario: Ingest driven without GCP

- **WHEN** a fake surveyor supplies observations through the surveyor port
- **THEN** the survey and ingest behave identically to a CAI-backed survey,
  with coverage recorded as the fake reports it

### Requirement: Observations enter storage only through the ingest command

Survey results SHALL be persisted only via the core ingest-survey command,
transactionally: a failed ingest leaves no partial survey behind. (S2.14,
S3.3.)

#### Scenario: Failed ingest leaves no trace

- **WHEN** an ingest fails partway through persisting a survey
- **THEN** no observations or coverage from that survey are visible to any
  query

### Requirement: A resource listed without its data makes the scope partial

When the source lists a resource but omits its data, the survey SHALL mark that
scope as failed, because the resource's facts were not observed. It SHALL still
record what the source did report, and SHALL continue with the scope's other
resources. (S2.15, S2.17, E6.5.)

#### Scenario: Missing data does not read as removed facts

- **WHEN** a parcel was observed with labels, and a later survey finds it listed
  without its data
- **THEN** the later survey reports as partial and the labels stay current

#### Scenario: Other resources are still observed

- **WHEN** a scope lists a resource without its data, followed by a complete
  resource on a later page
- **THEN** the existence of both is observed, along with every fact of the
  complete one, and the scope is marked failed

#### Scenario: Data without optional fields is complete

- **WHEN** a scope lists a resource whose data has no labels
- **THEN** the scope is covered
