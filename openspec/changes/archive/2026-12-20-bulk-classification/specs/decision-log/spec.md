## ADDED Requirements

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
