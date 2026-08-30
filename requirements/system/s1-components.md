# S1: System Components

## S1.1: Core

**Purpose:** Hold the domain model (estate, parcel, register/record, finding,
decision, survey/observation, and their value objects), the conformance rules,
and the **pure reconciliation engine** that maps `(observations, decisions,
rules, specs) → (register, findings, scores)`. Expose a **query API** (read
projections) and a **command API** (append a decision, ingest a survey, rebuild).
**Interacts with:** Serves CLI (S1.4), TUI (S1.5), and the sync mode (S1.6) via
its API; depends on the surveyor port (implemented by S1.2) and the persistence
port (implemented by S1.3). Depends on nothing concrete.
**Key properties:** GCP-agnostic and render-agnostic; the engine is a pure
function (deterministic, side-effect-free given its inputs); the only writer of
truth; all flows testable through core alone with a fake surveyor and an
in-memory or test persistence adapter.

## S1.2: Surveyors

**Purpose:** Produce `Observation` values from the environment behind the
**surveyor port**. The CAI surveyor is primary; Monitoring and Billing surveyors
enrich specific conformance facts. Each survey records its own coverage.
**Interacts with:** Calls GCP APIs (E2.1–E2.4) using ADC (E2.7); feeds
observations into core via the ingest command.
**Key properties:** Swappable (a fake surveyor exists for tests); resilient to
partial failure (a failed source yields recorded non-coverage, not false
absence); translate GCP specifics so core never sees them.

## S1.3: Persistence adapter

**Purpose:** Implement the **persistence port** over Postgres: store the
ground-truth streams (observations, decisions) and the materialized projections
(register, findings, scores), plus survey/coverage metadata; support change-log
fact storage and snapshot/compaction retention.
**Interacts with:** Used exclusively by core; Postgres (E2.6).
**Key properties:** Transactional; the concurrency boundary between separate
binary invocations; never accessed by presentations directly.

## S1.4: CLI

**Purpose:** A thin, scriptable presentation: parse arguments, call core
query/command APIs, render to stdout (text or JSON). The **reference projection**
and the shape a future MCP server will take.
**Interacts with:** Core API (S1.1).
**Key properties:** Stateless, one-shot, pipeable; holds no domain state; issues
adjudications as commands through core.

## S1.5: TUI

**Purpose:** An interactive, k9s-style presentation for navigating the estate,
reviewing findings, adjudicating, and viewing freshness — built on Bubble Tea.
**Interacts with:** Core API (S1.1).
**Key properties:** Holds **view state** only (selection, filters, focus), never
domain state; issues the same commands as the CLI; may trigger an on-demand
survey only by explicit user action, never implicitly on render.

## S1.6: Binary / composition root

**Purpose:** The single `cadastre` executable. The composition root that wires
concrete adapters (S1.2, S1.3) into core, then dispatches to one of three modes:
**sync** (scheduled survey), **CLI**, or **TUI**.
**Interacts with:** Instantiates and connects all other components.
**Key properties:** One binary, three modes, one core, one composition root; no
separate daemon. "Single writer" is logical (all writes go through core),
realized across separate processes via Postgres.

## Component Relationships

Dependencies point inward toward Core (S1.1). The surveyors (S1.2) are input
adapters and the persistence adapter (S1.3) is an output adapter, both behind
ports defined by Core. The CLI (S1.4), TUI (S1.5), and sync mode all consume
Core's API and are interchangeable projections — a new presentation can be added
without modifying Core. The binary (S1.6) is the only place that knows about all
of them at once. Core never depends outward on GCP specifics or on any
presentation.
