# G7: Stakeholders and Requirements Sources

## Production-Side Stakeholders

### G7.1: Owner-developer

**Role in project:** Designs, builds, and maintains cadastre. Sole developer;
makes all technical and requirements decisions.
**Key concerns:** Clean domain-driven design, a render-agnostic core,
testability of all flows through the core, and the project's value as a portfolio
and learning artifact.

## Target-Side Stakeholders

### G7.2: Owner-operator

**Role in project:** The single user. Designs the domain model (estates and
their specs and rules), runs surveys, reviews findings, and adjudicates drift.
**Key concerns:** A legible, opinionated view of the estate; low-noise findings
that don't nag once decided; honest scoring; trustworthy history; and a fast,
keyboard-driven terminal experience.

(In this project the owner-developer and owner-operator are the same individual,
but the roles are distinguished because they have different concerns and the
system boundary sits between them: the operator interacts through the CLI/TUI,
the developer through the code.)

## Other Requirements Sources

- **GCP API documentation** — Cloud Asset Inventory, Cloud Monitoring, Cloud
  Billing, and IAM, which determine what can be surveyed and how (see the
  Environment book).
- **Prior art studied for design patterns:**
  - Kubernetes controllers and GitOps — the reconciliation-loop pattern.
  - `terraform plan` — desired-vs-observed diffing semantics.
  - **k9s** — the closest prior art for TUI navigation over a resource estate.
- **Cadastral / land-registry domain** — the source of the project's ubiquitous
  language (survey, register, record, adjudicate, parcel, estate, title) and of
  the "first registration of an unregistered estate" model for the maturity arc.
- **Event sourcing / CQRS literature** — the persistence model (ground-truth
  input streams plus rebuildable projections; snapshot-and-compaction).
- **The requirements elicitation conversation** that produced this set, which
  recorded the load-bearing decisions on the domain model and reconciliation
  semantics.
