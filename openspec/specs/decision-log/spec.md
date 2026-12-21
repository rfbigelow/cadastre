# decision-log Specification

## Purpose

Durable, append-only persistence of the decision stream, the owner's ground
truth beside the observation change-log. Every decision survives process
restarts, keeps its sequence and content, and can never be modified or
removed.

## Requirements

### Requirement: The decision log assigns increasing sequences

Appending a decision SHALL assign it a sequence greater than that of every
decision already in the log and return the decision with that sequence.
Reading the log SHALL return every decision in ascending sequence order.
Sequences SHALL be strictly increasing. They need not be contiguous.
(S2.20, E6.4.)

#### Scenario: Sequences increase in append order

- **WHEN** three estate declarations `payments`, `billing`, `ledger` are
  appended in that order
- **THEN** each append returns a sequence greater than the one before, and
  reading the log returns exactly those three decisions in that order with
  the sequences the appends returned

#### Scenario: Read order is sequence order

- **WHEN** decisions of every kind are appended and the log is read
- **THEN** the decisions are returned in strictly ascending sequence order

### Requirement: Every decision kind round-trips losslessly

A decision read back from the log SHALL equal the decision its append
returned, in every field. That covers kind, subject (parcel or estate), fact
(registered fact or rule name, kept distinct), value, drift type,
fingerprint, outcome, reason, and expiry, with "no expiry" read back as no
expiry. Times SHALL read back as the same instant in UTC at microsecond
precision. (S2.20, S2.10, E6.4.)

#### Scenario: Estate declaration round-trips

- **WHEN** a declare-estate decision for `payments` is appended and the log
  is read
- **THEN** the decision read has kind declare-estate, subject estate
  `payments`, no fact, empty value, outcome, fingerprint, and reason, no
  expiry, and the decision time and sequence the append returned

#### Scenario: Classifications round-trip

- **WHEN** classify decisions are appended for a parcel's membership
  `payments`, an estate's environment `prod`, and a parcel's title
  deliberately-mine, and the log is read
- **THEN** each decision read equals the one its append returned, with the
  subject kind, registered fact, and value it was appended with

#### Scenario: Accept-reality round-trips

- **WHEN** a classify decision recording an accept-reality (subject, a
  registered fact, value, outcome accept-reality, a fingerprint, and a
  reason) is appended and the log is read
- **THEN** the decision read carries that outcome, fingerprint, and reason
  alongside its subject, fact, and value

#### Scenario: Waiver with expiry round-trips

- **WHEN** an adjudicate decision waiving a conformance finding (subject,
  rule name, drift conformance, a fingerprint, a reason, and an expiry) is
  appended and the log is read
- **THEN** the decision read carries the same finding identity, fingerprint,
  outcome waive, reason, and an expiry at the same instant

#### Scenario: Adjudication without expiry reads back with no expiry

- **WHEN** an adjudicate decision with outcome accept-model and no expiry is
  appended and the log is read
- **THEN** the decision read reports that it has no expiry

#### Scenario: Rule reference stays distinct from a registered fact

- **WHEN** an adjudicate decision whose fact is a rule named `title` is
  appended and the log is read
- **THEN** the decision read refers to the rule `title`, not to the
  registered fact title, and its finding identity equals the appended one

#### Scenario: Times are kept to microsecond precision in UTC

- **WHEN** a decision is appended with a decision time and an expiry that
  carry nanoseconds and a non-UTC location
- **THEN** the decision the append returns and the decision read back both
  carry those instants in UTC, truncated to the microsecond, and are equal

### Requirement: Append is atomic

An append that fails SHALL leave no decision behind and SHALL NOT change any
decision already logged. A later successful append SHALL still receive a
sequence greater than every logged decision. (S2.20, S2.14, E6.3.)

#### Scenario: Rejected append leaves the log unchanged

- **WHEN** an append is rejected by the store (for example, a decision whose
  kind is not one of declare-estate, classify, or adjudicate)
- **THEN** the append returns an error, reading the log returns exactly the
  decisions logged before it, and the next valid append receives a sequence
  greater than all of them

### Requirement: Decisions survive process restarts

Decisions SHALL be stored in the Postgres database the binary is configured
with, so that a process opening the same database later reads the same log
with the same sequences and content. (S2.20, E6.4.)

#### Scenario: Log is identical after reopening the database

- **WHEN** decisions are appended through one connection to a database, that
  connection is closed, and the database is opened again
- **THEN** reading the log returns the same decisions with the same
  sequences and content, in the same order

#### Scenario: Supersession is derived after a restart

- **WHEN** the owner, through the core command API over a Postgres-backed
  service, declares `payments` and sets its environment to `dev` and then to
  `prod`, and a new service is then built over a fresh connection to the
  same database
- **THEN** the new service's decision log query lists all three decisions,
  with the `dev` environment decision marked superseded, and the register
  resolves `payments`' environment to `prod`

### Requirement: The database rejects modification of decisions

The database SHALL reject every statement that would update, delete, or
truncate logged decisions, regardless of which client issues it, so the
append-only invariant holds below the application. Decisions SHALL only be
inserted. (S2.20, E6.3.)

#### Scenario: Update is rejected

- **WHEN** a client issues an SQL update against a logged decision
- **THEN** the statement fails and reading the log returns the decision
  unchanged

#### Scenario: Delete is rejected

- **WHEN** a client issues an SQL delete against logged decisions
- **THEN** the statement fails and reading the log returns every decision
  still present

#### Scenario: Truncate is rejected

- **WHEN** a client truncates the decisions table
- **THEN** the statement fails and reading the log returns every decision
  still present

### Requirement: A batch of decisions is appended in order

Appending a batch SHALL assign each decision a sequence greater than every
decision already in the log, increasing in the batch's order, and SHALL return
the decisions with their sequences. Every decision SHALL be normalized as a
single append normalizes it, and SHALL read back equal to the decision the
batch append returned. Appending an empty batch SHALL succeed and change
nothing. (S2.20, S2.14, E6.4.)

#### Scenario: Batch sequences follow batch order

- **WHEN** a batch of classify decisions for three parcels is appended after one
  estate declaration
- **THEN** the returned decisions carry sequences greater than the
  declaration's and strictly increasing in batch order, and reading the log
  returns the declaration followed by exactly those three decisions as
  returned

#### Scenario: Batch times are normalized

- **WHEN** a batch is appended whose decisions carry a decision time with
  nanoseconds and a non-UTC location
- **THEN** each returned and each read-back decision carries that instant in
  UTC, truncated to the microsecond

#### Scenario: Batch and single appends interleave

- **WHEN** one decision is appended, then a batch of two, then one more
  decision
- **THEN** reading the log returns all four in that order with strictly
  increasing sequences

#### Scenario: Empty batch changes nothing

- **WHEN** an empty batch is appended
- **THEN** the append succeeds, returns no decisions, and reading the log
  returns exactly the decisions logged before it

### Requirement: Batch append is atomic

A batch append that fails SHALL leave none of the batch's decisions in the log
and SHALL NOT change any decision already logged. A later successful append
SHALL still receive a sequence greater than every logged decision. (S2.20,
S2.14, E6.3.)

#### Scenario: Rejected batch leaves the log unchanged

- **WHEN** a batch of two valid classify decisions followed by a decision whose
  kind is not one of declare-estate, classify, or adjudicate is appended to the
  Postgres log
- **THEN** the append returns an error, reading the log returns exactly the
  decisions logged before it, and the next valid append receives a sequence
  greater than all of them

#### Scenario: A log with no store rejects a batch

- **WHEN** a non-empty batch is appended to the explicitly empty decision log
  that has no store configured
- **THEN** the append fails with the no-decision-log error and the log is still
  empty
