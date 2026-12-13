# P7: Requirements Process and Reporting

## Requirements Process

### Elicitation

Requirements were elicited through a structured conversation between the owner and
an AI requirements partner, focused first on the load-bearing parts — the domain
model and reconciliation semantics — before any implementation detail. The
conversation proceeded in focused question clusters (entities and mapping →
finding/adjudication lifecycle → conformance rules → temporal/persistence model →
core/edge boundary), each converging on recorded decisions. Stakeholder input
comes from the single owner (G7), informed by prior art (Kubernetes/GitOps,
`terraform plan`, k9s) and the cadastral domain.

Further elicitation is expected as a real estate is stood up and implementation
reveals new information (see Change Management).

### Documentation

Requirements are maintained in this repository following the PEGS Standard Plan.
The four books (Goals, Environment, System, Project) are kept current as living
documents. The cadastral ubiquitous language is defined once in E1 and referenced
elsewhere (No-Repetition Principle). System types are specified as ADT stubs with
command-query tables in S2; axioms are added when formalization-readiness
conditions hold (the types are at the stub stage for now).

### Review and Approval

The single owner approves changes. Before merging a change that touches
requirements, run the PEGS review checklist. The Minimum Requirements Outcome
(G1/G3/G7, S1/S2, E3, P3/P4) is satisfied by this baseline.

### Change Management

Changes to requirements follow a branch-based workflow:

1. Modify PEGS files on a feature branch.
2. Use descriptive commit messages that explain the rationale. Citing
   PEGS IDs (e.g., "Refine S2.11 normalization semantics") is optional.
3. Submit a pull request for review.
4. Use the review checklist before merging.

Requirement IDs are permanent: new requirements append to the end of their
section; removed ones leave retired IDs, never renumbered. When implementation
contradicts an assumption (E4) or reveals a new constraint, update the affected
PEGS sections rather than letting the requirements drift from reality.

Implementation changes go through OpenSpec changes (P5.8), whose requirements
cite the PEGS IDs they derive from.

## Reporting

Status is self-reported via the milestone set in P3 and the priority buckets in
S5. Git history is the change record; OpenSpec changes, whose requirements cite
the PEGS IDs they derive from, provide traceability between requirements and
implementation. No external reporting is required.
