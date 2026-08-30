# P4: Tasks and Deliverables

## Deliverables

### P4.1: The cadastre binary

**Description:** A single Go executable with three modes (sync, CLI, TUI) over a
shared core.
**Audience:** Owner-operator (G7.2).
**Acceptance:** Meets the S6 acceptance criteria; CLI and TUI demonstrably thin
over the core (S6.10).

### P4.2: The core library

**Description:** The render-agnostic, GCP-agnostic core package: domain model,
engine, rules, ports.
**Audience:** Owner-developer; future projections (MCP).
**Acceptance:** All flows testable through core with a fake surveyor (S6.2);
engine purity/rebuildability (S6.1).

### P4.3: Requirements (this PEGS set)

**Description:** The four PEGS books capturing intent and the load-bearing
decisions.
**Audience:** Owner; AI agents assisting development; portfolio readers.
**Acceptance:** Passes the PEGS review checklist; Minimum Requirements Outcome
sections substantive (G1/G3/G7, S1/S2, E3, P3/P4).

### P4.4: Test suite

**Description:** Automated tests realizing the S6 criteria, including ADT-derived
test oracles where ADTs are formalized.
**Audience:** Owner-developer.
**Acceptance:** Covers each S2 requirement per the S6 coverage map.

### P4.5: Project documentation / portfolio writeup

**Description:** README and design notes explaining the cadastral model, the
reconciliation semantics, and the architecture — usable as a portfolio artifact
(G3.5).
**Audience:** Portfolio/learning audience.
**Acceptance:** A reader can understand the model and why it is shaped this way
without reading the code.

## Major Tasks

- Establish the Go module, repository, and CI.
- Implement core (domain, engine, rules, ports) against a fake surveyor.
- Implement the CAI surveyor and Postgres persistence adapter.
- Implement the CLI, then the TUI.
- Add enrichment surveyors and broaden drift detection and scoring.
- Write and maintain tests and the portfolio writeup.
- Keep this requirements set current as implementation reveals new information
  (P7).
