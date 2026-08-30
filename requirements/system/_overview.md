# System Overview

## System Architecture

Cadastre is built as **ports and adapters**, symmetric on input and output, with
dependencies pointing inward to a pure core.

```
        surveyor adapters (CAI, Monitoring, Billing)   ← input edge
                          │  (implement the surveyor port)
                          ▼
  CLI ─┐                ┌──────────┐
  TUI ─┼──(query/cmd)──▶│   CORE   │──(persistence port)──▶ Postgres adapter
  MCP ─┘   API          │ domain + │
  sync ───(ingest cmd)─▶│ engine + │
   ▲                    │  rules   │
   │                    └──────────┘
  output edge        dependencies point inward only
```

- **Core (S1.1)** holds the domain model, the pure reconciliation engine, the
  conformance rules, and the ports. It knows nothing of GCP or of rendering.
- **Surveyors (S1.2)** are input adapters behind the surveyor port; core sees
  only `Observation`.
- **The persistence adapter (S1.3)** sits behind the persistence port (Postgres).
- **CLI (S1.4)** and **TUI (S1.5)** are thin presentations over core's query and
  command APIs; a future MCP server is the same shape.
- **The binary / composition root (S1.6)** wires concrete adapters into core and
  dispatches to one of three modes: sync, CLI, TUI.

Two invariants hold the design together: **core is the only writer of truth**
(all mutation enters through a core command; presentations never touch Postgres),
and **the engine is a pure function** of its inputs (so projections are
rebuildable — see E6.4).

## Key Functionality

Survey the estate and record sourced observations with coverage (S2.15–S2.18);
maintain the register of authoritative records with provenance (S2.2); detect the
four kinds of drift and evaluate multi-valued conformance rules (S2.4–S2.8);
generate atomic findings (S2.9); let the owner adjudicate them with durable,
evidence-bound decisions (S2.10–S2.11); score coverage and conformance with
waivers tracked separately (S2.12); and persist everything as ground-truth
streams plus rebuildable projections with snapshot/compaction retention
(S2.19–S2.22).

## External Interfaces

A single binary exposing a scriptable CLI and an interactive TUI (S3), reading
GCP via read-only APIs and persisting to Postgres. Terminal-only by design.

## Chapter Index

| Chapter | Contents |
|---------|----------|
| [s1](s1-components.md) | Major system components and their relationships |
| [s2](s2-functionality.md) | What the system does — operations and behaviors |
| [s3](s3-interfaces.md) | External interfaces: APIs, UI, integrations |
| [s4](s4-scenarios.md) | Detailed usage scenarios including edge cases |
| [s5](s5-priorities.md) | Relative importance and ordering of requirements |
| [s6](s6-verification.md) | How to verify the system meets its requirements |
