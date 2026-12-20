## MODIFIED Requirements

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

## ADDED Requirements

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
