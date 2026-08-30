# Goals Overview

## What This Project Aims to Achieve

Cadastre gives its owner-operator an **opinionated, legible view** of a personal
GCP estate, and a disciplined way to **close the gap between intent and
reality** over time. Rather than re-presenting the raw inventory (which the GCP
console already does), it encodes the owner's domain model — services,
environments, ownership/provenance, and conformance standards — and continuously
reconciles that model against what is actually running. Divergence is made
legible and adjudicable so the estate converges toward the model (or the model
is corrected toward reality), one case at a time.

The project also serves as a **portfolio and learning artifact**: a showcase of
domain-driven design in Go, event-sourced persistence, ports-and-adapters
architecture, and TUI engineering.

## Core Benefits

- **Opinionated inventory** — resources rolled up into the owner's notions of
  service/environment/ownership, not a flat resource list (G3.1).
- **Drift made legible and adjudicable** — divergence between model and reality
  surfaced as atomic findings the owner resolves case by case (G3.2).
- **Conformance signal over time** — coverage and conformance tracked as a
  gradient, with history and diffing (G3.3).
- **A reusable core** — a render-agnostic domain/engine that CLI, TUI, and a
  future MCP server all project from (G3.4).
- **Portfolio and learning value** (G3.5).

## Scope Boundaries

v1 is **read-side only**: inventory, presentation, and drift detection. The
following are explicitly out of scope (see [g6](g6-limitations.md)):

- Provisioning or any mutation of cloud state (no control plane).
- Exposure as an MCP server for agent consumption (likely future direction).
- A web UI (deferred unless rich visualization later becomes central).
- Surveying below the Cloud Asset Inventory horizon (in-cluster Kubernetes
  workloads, individual databases within a Cloud SQL instance).

## Chapter Index

| Chapter | Contents |
|---------|----------|
| [g1](g1-context-and-objective.md) | Organizational context and reason for the project |
| [g2](g2-current-situation.md) | Current state of processes the project addresses |
| [g3](g3-expected-benefits.md) | New or improved processes made possible by the project |
| [g4](g4-functionality-overview.md) | High-level overview of system functions |
| [g5](g5-usage-scenarios.md) | Fundamental usage paths through the system |
| [g6](g6-limitations.md) | What the system will not do |
| [g7](g7-stakeholders.md) | Who can affect or be affected by the project |
