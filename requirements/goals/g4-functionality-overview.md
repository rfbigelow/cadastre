# G4: Functionality Overview

## Core Functions

- **Survey the estate.** On a schedule (or on explicit demand), read the GCP
  estate — primarily through the Cloud Asset Inventory API, enriched selectively
  by Monitoring and Billing — and record timestamped, sourced **observations**,
  including a record of what each survey actually covered.

- **Maintain the model and register.** Hold the owner's domain model (estates and
  their specs) and a **register** of authoritative determinations about
  membership, environment, and title, each with provenance (induced from a
  source, adjudicated by the owner, or stale).

- **Reconcile and detect drift.** Compare the model against observations and
  surface **findings** of four kinds: conformance drift, classification drift
  (register vs a projection), projection disagreement (projections vs each
  other), and existence drift.

- **Evaluate conformance.** Apply rules expressing "what good looks like"
  (budget coverage, monitoring/alerting, sane IAM, every parcel adjudicated,
  intra-estate consistency such as same-region) and produce a multi-valued
  result per rule per subject.

- **Adjudicate.** Let the owner resolve each finding — accept reality (update the
  register), accept the model (raise a standing divergence the owner can act on),
  or waive a conformance failure — with decisions persisted durably.

- **Score and track over time.** Compute coverage and conformance (with waivers
  tracked separately) per survey, and retain history for diffing and trends.

## How Users Will Interact With the System

Cadastre is a **single command-line binary** with three modes, deliberately
terminal-only (no browser, no frontend toolchain):

- a **scheduled sync** that performs surveys;
- a **scriptable CLI** for one-shot queries and adjudication commands; and
- an interactive **TUI** (k9s-style navigation) for browsing the estate,
  reviewing findings, and adjudicating, with a visible freshness/staleness
  signal.

All three are thin layers over a shared core; presentations never mutate state
except by issuing commands through the core, and never trigger surveys
implicitly.
