# adjudication Specification

## Purpose

Decisions as the third source of truth: the owner's adjudications of findings
and classifications of parcels and estates, recorded append-only, bound to the
evidence they were made against, and superseded only by later decisions.

## Requirements

### Requirement: A finding is adjudicated with one of three outcomes

The adjudicate command SHALL take a finding identity, the fingerprint the owner
saw, an outcome of accept-reality, accept-model, or waive, a reason, and for
waive an optional expiry. Accept-model SHALL record a standing divergence and
change nothing in the register. Under no outcome SHALL any action be taken
against the estate. (S2.10, E3.1, E6.1; *adjudication*, *standing divergence*
in E1.)

#### Scenario: Accept model raises a standing divergence

- **WHEN** an open finding is adjudicated accept-model with its current
  fingerprint
- **THEN** the finding's state is resolved with outcome accept-model, every
  register record is unchanged, and the finding is listed among standing
  divergences

### Requirement: Accept-reality re-records the register from the observed claim

Accept-reality SHALL re-record the finding's register fact from the observed
claim as an adjudicated record and SHALL be rejected for findings that carry no
registered fact (conformance findings). (S2.10; *adjudication* in E1.)

#### Scenario: Accept reality on classification drift

- **WHEN** `payments` and `billing` are declared, a parcel's membership is
  adjudicated to `payments`, the parcel carries label `estate=billing`, and the
  resulting classification-drift finding on (parcel, membership) with observed
  claim `billing` is adjudicated accept-reality with its current fingerprint
- **THEN** the register holds (parcel, membership) = `billing` with provenance
  adjudicated, and the next findings query returns no finding with identity
  (parcel, membership, classification drift) in any state

#### Scenario: Accept reality rejected for conformance

- **WHEN** a conformance finding (fact = a rule name) is adjudicated
  accept-reality with its current fingerprint
- **THEN** the command is rejected, the decision log is unchanged, and the
  finding's state is unchanged

### Requirement: Waive suspends a rule for a subject until expiry

Waive SHALL cause the rule to evaluate as waived for that subject until expiry.
(S2.10; *waiver* in E1.)

#### Scenario: Waive with expiry

- **WHEN** a conformance finding is waived with a reason and an expiry, and
  reconciliation runs with a current time before that expiry
- **THEN** the rule evaluates as waived for that subject and the finding's
  state is resolved with outcome waive

#### Scenario: Waive without expiry

- **WHEN** a conformance finding is waived with a reason and no expiry, and
  reconciliation later runs with the same evidence at any current time
- **THEN** the rule evaluates as waived for that subject and the finding's
  state is resolved with outcome waive

### Requirement: Decisions are bound to the evidence fingerprint

The adjudicate command SHALL reject a decision whose fingerprint does not equal
the finding's current fingerprint, so a decision is never recorded against
evidence the owner did not see. The recorded decision SHALL carry that
fingerprint. (S2.10, S2.11.)

#### Scenario: Stale fingerprint rejected

- **WHEN** a finding was adjudicated, a later survey changed its evidence so
  it is reopened with a new fingerprint, and the owner adjudicates it again
  with the fingerprint from before the change
- **THEN** the command is rejected, the decision log is unchanged, and the
  finding's state is still reopened

#### Scenario: Recorded decision carries the fingerprint

- **WHEN** a finding is adjudicated accept-model with its current fingerprint
- **THEN** the decision appended to the log carries the finding's identity,
  the outcome accept-model, the reason, and that fingerprint

#### Scenario: Adjudicating an absent finding is rejected

- **WHEN** the owner adjudicates a finding identity that the current
  reconciliation does not produce
- **THEN** the command is rejected and the decision log is unchanged

### Requirement: Owner classifications are decisions

Declaring an estate, assigning a parcel, and setting an environment or title
SHALL each be recorded as a decision in the same log as adjudications, carrying
subject, fact, value, and decision time, so that the register is fully
replayable from observations and decisions alone. (S2.1, S2.10, E6.4.)

#### Scenario: Classification appears in the log

- **WHEN** the owner assigns a parcel to the declared estate `payments`
- **THEN** the decision log contains a decision with that parcel as subject,
  fact membership, value `payments`, and a decision time

#### Scenario: Every owner declaration is logged

- **WHEN** the owner declares `payments`, sets its environment to `prod`, and
  sets its title to deliberately-mine
- **THEN** the decision log grows by exactly three decisions, in that order,
  each carrying `payments` as subject, the matching fact and value, and a
  decision time

### Requirement: The decision log is append-only and supersession is derived

Decisions SHALL only ever be appended. A later decision on the same key — the
finding identity for adjudications, the (subject, fact) for classifications —
SHALL supersede earlier ones; superseded decisions SHALL remain readable and
marked superseded. No operation SHALL delete or modify a decision. (S2.10,
E6.3, S6.5.)

#### Scenario: Superseded decision is retained

- **WHEN** a finding is waived and later adjudicated accept-model, both with
  its current fingerprint
- **THEN** the log holds both decisions, the waiver marked superseded and the
  accept-model decision not superseded, and the finding is resolved with
  outcome accept-model

#### Scenario: No deletion path

- **WHEN** a random sequence of declare, assign, set-environment, set-title,
  and adjudicate commands, including commands that are rejected, is applied
- **THEN** after every command the log holds at least as many decisions as
  before, and every previously logged decision is still present with the same
  sequence and content

### Requirement: Every decision enters through a core command

Decisions SHALL be recorded only through the core command API; each command
SHALL validate its inputs against the current register and findings, and SHALL
append atomically so a rejected command leaves no decision behind. (S2.14,
S3.3.)

#### Scenario: Rejected command leaves no trace

- **WHEN** a command is rejected for any of the reasons these specs define
  (duplicate or commons declaration, undeclared estate, unknown parcel,
  invalid title, absent finding, stale fingerprint, accept-reality on a
  conformance finding, waiver without a reason)
- **THEN** the command returns an error and the decision log is identical to
  its state before the command

### Requirement: A waiver carries a reason

The adjudicate command SHALL reject a waive outcome whose reason is empty or
only whitespace; accept-reality and accept-model SHALL NOT require a reason.
(S2.10; *waiver* in E1: an acknowledged exception with a reason and optional
expiry.)

#### Scenario: Waiver without a reason rejected

- **WHEN** an open conformance finding is adjudicated waive with its current
  fingerprint and an empty reason
- **THEN** the command is rejected, the decision log is unchanged, and the
  finding is still open

#### Scenario: Accept-model without a reason accepted

- **WHEN** an open finding is adjudicated accept-model with its current
  fingerprint and an empty reason
- **THEN** one decision is recorded and the finding is resolved with outcome
  accept-model
