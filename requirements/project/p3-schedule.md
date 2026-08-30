# P3: Schedule and Milestones

No hard deadlines — this is a personal project paced around the owner's
availability. The plan is phased and keyed to the S5 priorities, not calendar-
bound. Target windows below are indicative (starting from mid-2026) and may slip
without consequence.

## Key Milestones

| Milestone | Target (indicative) | Description | Depends On |
|-----------|---------------------|-------------|------------|
| M0: Requirements baselined | 2026-06 | This PEGS set agreed | — |
| M1: Core + engine skeleton | 2026 Q3 | Domain model, register, pure engine, fake surveyor, in-memory persistence; conformance drift end-to-end in tests | M0; S2.1–S2.4, S2.8–S2.11, S2.14 |
| M2: Real survey + persistence | 2026 Q3–Q4 | CAI surveyor, Postgres adapter, change-log + decision log, coverage recording | M1; S2.15, S2.17–S2.21 |
| M3: CLI usable end-to-end | 2026 Q4 | Query + adjudication + output formats; scheduled sync mode | M2; S2.23–S2.25, S2.30–S2.31 |
| M4: Drift breadth + scoring | 2027 Q1 | Classification & projection-disagreement drift, coverage/conformance/waiver scoring, enrichment surveyors, rebuild | M3; S2.5–S2.6, S2.12–S2.13, S2.16 |
| M5: TUI | 2027 Q1–Q2 | k9s-style navigation, freshness, interactive adjudication, on-demand survey; concurrency | M4; S2.26–S2.29, S2.32 |

## Iteration Plan

- **Early iterations (M0–M1):** emphasize requirements and design; implement the
  core against a fake surveyor so the model is exercised before any GCP code.
- **Middle iterations (M2–M4):** emphasize implementation — real surveyors,
  persistence, CLI, then breadth of drift detection and scoring.
- **Later iteration (M5):** the TUI, which doubles as the proof that presentations
  are interchangeable over the core (G3.4); plus verification hardening.

## Constraints on Schedule

None hard. The main external dependency with timing implications is the existence
of a real GCP estate to test against (currently none — E4 / G2); some validation
of CAI-dependent behavior waits on standing up representative workloads.
