# Cadastre

## Purpose

Cadastre is a personal platform layer that sits in front of Google Cloud
Platform (GCP) and provides an opinionated, understandable view of what the
owner has running. A plain inventory would only reproduce the GCP console; the
value of cadastre is its **opinion** — a domain model that encodes how raw GCP
resources roll up into the owner's notions of *service*, *environment*, and
*ownership/provenance*, and what "good" looks like (monitoring, a budget, sane
IAM).

The tool reconciles that desired model against observed reality, surfaces the
**drift** between them, and lets the owner decide — case by case — which side is
authoritative. Alignment is treated as a gradient that improves over time, not a
one-time migration.

## Key Stakeholders

- **Owner-operator** (single individual) — designs the domain model, runs the
  tool against their personal GCP estate, and adjudicates drift. Also the sole
  developer.
- **Portfolio / learning audience** — the project doubles as a portfolio and
  learning artifact; design clarity and demonstrable engineering practice are
  first-class concerns alongside utility.

## System Overview

Cadastre periodically **surveys** the GCP estate (primarily via the Cloud Asset
Inventory API), records sourced **observations** into Postgres, and runs a pure
reconciliation engine that compares the owner's **domain model** against those
observations. It maintains a **register** of authoritative determinations
(membership, environment, provenance) with per-fact provenance, evaluates
**conformance rules**, and emits atomic **findings** describing each
divergence. The owner reviews findings and **adjudicates** them; decisions are
durable and become a third source of truth alongside the model and the observed
projections.

The system is delivered as a **single Go binary** with three modes: a scheduled
**sync**, a scriptable **CLI**, and an interactive **TUI** (Bubble Tea). All
three are thin presentation/driver layers over a render-agnostic, GCP-agnostic
**core** package.

## Environment Summary

- **Primary data source:** GCP Cloud Asset Inventory API (unified inventory),
  enriched selectively by Monitoring and Billing APIs.
- **Auth:** Application Default Credentials with read-only IAM.
- **Persistence:** Postgres.
- **Hard boundary for v1:** read-side only — inventory, presentation, and drift
  detection. No provisioning or mutation of cloud state.

## Project Status

Requirements elicitation complete for v1 scope. No code written yet. This
requirements set captures the agreed domain model and reconciliation semantics
prior to implementation.

## How to Read These Requirements

This repository follows the PEGS requirements structure (Project, Environment,
Goals, System). Requirements are organized into four books:

| Book | Purpose | Start Here |
|------|---------|------------|
| **Goals** | Why the project exists and what success looks like | [goals/_overview.md](goals/_overview.md) |
| **Environment** | External context, constraints, and assumptions | [environment/_overview.md](environment/_overview.md) |
| **System** | What the system does and how it behaves | [system/_overview.md](system/_overview.md) |
| **Project** | How development is organized and executed | [project/_overview.md](project/_overview.md) |

Each book contains numbered chapter files (e.g., `g1-context-and-objective.md`)
that follow the PEGS Standard Plan.

For a quick orientation, read this file and the four `_overview.md` files.
For detail on any dimension, read the relevant chapter files.

## Intellectual Lineage

These requirements follow the **PEGS framework** (Project, Environment, Goals,
System) from Bertrand Meyer, *Handbook of Requirements and Business Analysis*
(Springer, 2022).

Project-specific lineage that shaped the requirements:

- **The cadastral metaphor.** A cadastre is a land registry: a survey-plus-
  register of parcels, boundaries, ownership, and value. The project's
  ubiquitous language (survey, observation, register, record, adjudicate,
  parcel, estate, title) is drawn deliberately from this domain and is
  load-bearing in the model. The "first registration / adjudication of an
  unregistered estate" pattern is the direct analogue of the project's maturity
  arc (induced model → authoritative model).
- **Reconciliation loops** from Kubernetes controllers, GitOps, and
  `terraform plan`: compare desired vs observed, surface drift, converge
  gradually.
- **k9s** as the closest prior art for TUI navigation over a resource estate.
- **Event sourcing / CQRS** for the persistence model: ground-truth input
  streams plus rebuildable materialized projections.
