# Project Overview

## Team and Roles

A **single owner** fills every role: sponsor, requirements lead, architect,
developer, and tester (see [p1](p1-roles.md)). Decisions are made and recorded by
that one person; this requirements set is the durable record of the load-bearing
ones.

## Approach

Iterative, requirements-first. The domain model and reconciliation semantics were
elicited and agreed (this PEGS set) **before** implementation. Development then
proceeds core-outward: build the pure core and engine, then the CAI surveyor and
persistence, then the CLI, then the TUI — validating at each step that
presentations are thin over the core. Key technical choices (Go, Postgres, CAI-
primary, event-sourced core, ports-and-adapters, Bubble Tea TUI, OpenSpec change
workflow) are recorded in [p5](p5-technology.md); externally-driven ones in
[p2](p2-technical-choices.md).

## Timeline

No hard deadlines (personal project). A rough phased plan keyed to the S5
priorities is in [p3](p3-schedule.md): core + CLI first (the "Must" set), then
scoring/drift breadth and the TUI (the "Should" set).

## Key Risks

The most significant risks (see [p6](p6-risks.md)) are scope creep toward
provisioning, over-engineering the model ahead of a real estate to test against,
CAI coverage falling short of "primary source," and the metaphor becoming
ornamental rather than load-bearing.

## Chapter Index

| Chapter | Contents |
|---------|----------|
| [p1](p1-roles.md) | Roles and personnel |
| [p2](p2-technical-choices.md) | Imposed technical decisions |
| [p3](p3-schedule.md) | Schedule and milestones |
| [p4](p4-deliverables.md) | Tasks and deliverables |
| [p5](p5-technology.md) | Required technology elements |
| [p6](p6-risks.md) | Risk and mitigation analysis |
| [p7](p7-process.md) | Requirements process and reporting |
