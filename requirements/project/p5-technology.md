# P5: Required Technology Elements

Technology chosen by the owner. Externally-imposed constraints are in
[p2](p2-technical-choices.md).

## Languages and Frameworks

### P5.1: Go

**Purpose:** Implementation language for the entire system.
**Rationale:** Single static binary (matches the terminal-only, no-toolchain
goal); strong concurrency and standard library; good GCP client support; suits a
rich domain-driven model with value objects; strong portfolio signal.

### P5.2: Bubble Tea / Lip Gloss / Bubbles

**Purpose:** The interactive TUI (S3.2).
**Rationale:** The leading Go TUI stack; enables a k9s-style experience; keeps the
tool terminal-only with no frontend toolchain. k9s is the studied prior art for
navigation.

## Infrastructure

### P5.3: Postgres

**Purpose:** Persistence behind the persistence port (E2.6): ground-truth streams,
materialized projections, change-log temporal storage, survey/coverage metadata.
**Rationale:** Mature relational store; transactions provide the concurrency
boundary between separate binary invocations (S2.32); good fit for change-log and
event-sourced-flavored storage; SQL eases history/diff queries (G3.3).

### P5.4: GCP client libraries (CAI, Monitoring, Billing)

**Purpose:** Implement the surveyor adapters (S1.2).
**Rationale:** Official, read-only access to the primary and enrichment data
sources; kept at the edge so the core stays GCP-agnostic.

## Development Tools

### P5.5: GitHub + Git-based workflow

**Purpose:** Source hosting and the requirements change workflow (P7).
**Rationale:** A branch/PR flow gives every change a reviewed, recorded entry
point, which supports traceability and the portfolio goal.

### P5.8: OpenSpec

**Purpose:** Behavior specs for what is built (`openspec/specs/`) and the
change workflow that plans and implements each increment (`openspec/changes/`).
**Rationale:** Each change's requirements cite the PEGS IDs they derive from,
which traces requirements to implementation without loading commit messages
with IDs (P7). `openspec validate --all --strict` keeps the specs well formed.

## Architectural Choices (chosen, not imposed)

### P5.6: Ports-and-adapters core with an event-sourced-flavored engine

**Purpose:** Structure the system around a pure core.
**Rationale:** Symmetric input/output adapters (surveyors / presentations) keep
the core GCP- and render-agnostic (G3.4); a pure engine over ground-truth streams
makes projections rebuildable (E6.4) and all flows testable (S6.2). This is also
a deliberate learning/portfolio objective.

### P5.7: Conformance rules as Go code in core

**Purpose:** Express "what good looks like."
**Rationale:** Leverages the rich domain model; keeps a single binary; recompile-
to-change is acceptable for a personal tool (E4.5). A data/CEL rule engine was
explicitly considered and deferred.
