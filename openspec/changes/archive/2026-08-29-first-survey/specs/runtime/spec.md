# Delta Spec: runtime

## Purpose

The single `cadastre` binary: one composition root wiring concrete adapters
into core, dispatching between scheduled-sync mode and CLI queries.

## ADDED Requirements

### Requirement: One binary dispatches modes

A single binary SHALL dispatch to sync mode or to CLI query commands based on
its invocation, with all concrete adapters (CAI surveyor, Postgres store)
wired in one composition root. (S2.30.)

#### Scenario: Sync invocation surveys

- **WHEN** the binary is invoked as `cadastre sync`
- **THEN** a survey is performed and ingested through the core command API

#### Scenario: Query invocation only queries

- **WHEN** the binary is invoked with a query command such as
  `cadastre parcels list`
- **THEN** only the core query API is exercised and no survey occurs

### Requirement: Sync mode is schedulable and reports its outcome

Sync mode SHALL run unattended (cron/launchd), performing one survey and
ingest per invocation over the same ingest path as any future on-demand
survey, and SHALL report its outcome — complete, partial, or failed — in its
output and exit status. (S2.31, S2.15–S2.17.)

#### Scenario: Successful scheduled sync

- **WHEN** sync mode runs and all sources succeed
- **THEN** the process exits zero and reports a complete survey

#### Scenario: Total failure is visible to the scheduler

- **WHEN** sync mode cannot ingest any observations (e.g., no source
  reachable)
- **THEN** the process exits nonzero so the scheduler can surface the failure
