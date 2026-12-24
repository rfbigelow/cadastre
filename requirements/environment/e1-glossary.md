# E1: Glossary

The project's ubiquitous language is **cadastral** (drawn from land registry)
and is load-bearing: these terms appear in the model, the code, and the
interfaces. For each term, the tag indicates whether it is a **System type** the
project defines (a candidate ADT; see the System book) or an **Environment type**
imposed from outside (see E2–E6).

## Terms

### Adjudication (adjudicate)
*System operation.* The act of resolving a determination — turning an
*induced* or disputed *record* into an *adjudicated* (pinned) one — by the
owner's decision. The cadastral term for determining a boundary or title,
especially a disputed one. Produces a *decision*. The mechanism by which the
model "earns authority." See *finding*, *decision*, *pinned record*.

### Application Default Credentials (ADC)
*Environment type.* GCP's standard mechanism for supplying credentials to a
client. Cadastre uses ADC scoped to **read-only** IAM. See E2, E3.

### Caveat
*System type.* See *waiver* (the cadastral name for an acknowledged exception
recorded against a subject).

### Change-log
*System persistence concept.* The storage discipline in which facts are stored
as rows valid over an interval (valid-from / valid-to) rather than as full
snapshots, so unchanged facts are not re-stored and diffs become queries. Keyed
on *survey* time. See *survey*, E6.

### Classification drift
*System concept.* A *finding* type: the *register*'s determination for a fact
disagrees with a fresh *survey* observation. Distinct from *projection
disagreement* only when the register's value has an independent basis
(adjudicated or stale); a purely induced value compared to its own source is
degenerate. See *drift*, *provenance*.

### Cloud Asset Inventory (CAI)
*Environment type.* The GCP API that provides a unified inventory of resources
across services. Cadastre's **primary** *surveyor* source. Sees GCP resources but
not their sub-resources (the *survey horizon*). See E2, E3.

### Commons
*System type.* The default *estate* that holds *parcels* not yet adjudicated to
a specific estate, unless they follow the parcel they are part of. A parcel in
the commons typically has *title* = orphan / unadjudicated until the owner
classifies it out. Preserves the membership *partition* (every parcel belongs to
exactly one estate).

### Conformance
*System metric.* The fraction of **applicable, evaluable, non-waived** rule
evaluations that pass — analogous to precision. Tracked separately from
*coverage*. See *conformance rule*, *coverage*, S2.

### Conformance drift
*System concept.* A *finding* type: a subject violates a *conformance rule*. The
day-one signal, since when the model is induced the other drift types are near
zero by construction.

### Conformance rule (rule)
*System type.* An expression of "what good looks like," composed of a
**selector** (which subjects it applies to, keyed mostly on registered facts) and
a **predicate** (the condition, read from surveyed facts and the register).
Predicates may be **scalar** (per subject) or **aggregate** (over an estate's
member set, e.g., same-region). Rules live in core as Go code. Evaluation is
multi-valued: not-applicable / pass / fail / waived / unknown. See S2.

### Coverage
*System metric.* The fraction of facts that are adjudicated / known — analogous
to recall. An `unknown` rule result is a coverage gap, not a failure. Tracked
separately from *conformance*.

### Decision
*System type (ADT).* A durable, append-only record of an *adjudication*: which
side was made authoritative for a given finding, bound to the *evidence
fingerprint* it was made against. Decisions are the **third source of truth**,
alongside the register and the projections; they are superseded, never deleted.
See *adjudication*, *finding*.

### Drift
*System concept (umbrella).* Any divergence surfaced by reconciliation. Four
types: *conformance drift*, *classification drift*, *projection disagreement*,
and *existence drift*. Drift is bidirectional in meaning — when the model and
reality disagree, the model is not automatically right.

### Environment (zone)
*System value object.* The owner's notion of a deployment environment (e.g.,
prod / dev / experiment). A registered classification fact that lives on the
*estate* spec; *parcels* inherit it with optional override. Called *zone* in the
cadastral metaphor to avoid collision with the PEGS "Environment" book. A
normalized value object, not a bare string.

### Estate
*System type (ADT).* The owner's notion of a **service**: a first-class entity
that bundles *parcels* into one functional unit and carries its own *title*,
*environment*, and *spec*. May or may not align to a GCP project. The unit that
"holds" parcels in the cadastral sense. = "service" in informal speech. See
*spec/status*, *parcel*.

### Evidence fingerprint
*System value object.* A normalized digest of the observed evidence a *decision*
was made against. If a later *survey* produces a materially different
observation (by *normalized* form, not cosmetic change), the corresponding
*finding* reopens; otherwise the decision suppresses re-raising. See *decision*,
*normalization*.

### Existence drift
*System concept.* A *finding* type: the *register* expects a *parcel* that the
*survey* cannot find, or vice versa. Meaningful mainly once the model asserts
desired existence; guarded against false positives by survey *coverage*.

### Finding
*System type (ADT).* An atomic, actionable report of a single divergence:
`(subject, fact, type, register-claim, observed-claim, evidence-fingerprint)`.
Modeled on compiler diagnostics — one per disagreement, never bundled, with
grouping/filtering left to presentation. Has a lifecycle: open → adjudicated
(accept-reality / accept-model / waived) → possibly reopened on material evidence
change. See *drift*, *decision*.

### GCP resource
*Environment type.* A resource in Google Cloud (a GKE cluster, a Cloud Run
service, a Cloud SQL instance, a bucket). Surfaced by *CAI*. Becomes a *parcel*
when brought into the model. The project does not define what a GCP resource is;
it does define the parcel built around it.

### Induced (induction)
*System concept.* A *record* whose value was computed by a rule from a
*projection* (rather than adjudicated by the owner). Induced records are cheap to
overwrite on re-survey; adjudicated ones are defended. The model begins fully
induced and accrues adjudicated facts over time (the maturity arc / "first
registration"). See *provenance*, *pinned record*.

### Label
*Environment type.* A GCP resource label — a key/value tag. One *projection* of
intent: broad coverage, low reliability.

### Naming convention
*Environment type.* Intent encoded in resource names. A *projection*: coarse and
informal.

### Normalization
*System concept.* The reduction of a fact (registered or surveyed) to a
canonical form for comparison, so that cosmetic differences do not register as
drift and decisions don't reopen spuriously. Implemented via value objects that
know how to compare themselves (anti-anemic model).

### Observation
*System type (ADT).* A single sourced, timestamped claim about a subject produced
by a *survey* from one *surveyor* (e.g., "CAI says this parcel's region is
us-central1 at time T"). Many per subject. Part of the ground-truth input stream;
not rebuildable. See *survey*, *register*.

### Parcel
*System type (ADT).* A *GCP resource* as a domain entity: the atomic registrable
unit, with stable identity, belonging to **exactly one** *estate* (the
*partition*). Carries registered facts (membership, and overrides of its
estate's environment and title). A parcel can be **part of** another, as a
service account key is part of its service account; with no membership of its
own, it follows that parcel, taking its estate, environment and title.
v1 parcel grain = whatever CAI can see. See *estate*, *register*.

### Partition
*System concept.* The rule that every *parcel* belongs to exactly one *estate* —
no overlaps, no gaps — like cadastral parcels tiling land. Sharing/hosting is not
modeled as multi-membership but is deferred to a future estate-to-estate
dependency layer (see G6.5).

### Pinned record
*System concept.* A *record* whose value has been *adjudicated* and is therefore
defended: re-induction never silently overwrites it, and a later survey diverging
from it raises *classification drift* rather than being washed away. See
*induced*, *adjudication*.

### Projection
*System concept; instances are Environment types.* A lossy view of the domain
model that already exists in the estate: *labels* (broad coverage, low
reliability), *Terraform/IaC* (high fidelity, low coverage — closest in kind to
the model), the *project/folder hierarchy* (coarse but hard to violate), and
*naming conventions*. The model is initially *induced* from projections and, over
time, projections are reconciled to it.

### Projection disagreement
*System concept.* A *finding* type: two or more *projections* disagree with each
other (e.g., a label says prod, Terraform says staging), independent of the
register, which may hold no opinion. See *classification drift* for the contrast.

### Project/folder hierarchy
*Environment type.* GCP's organizational containment (organization → folders →
projects → resources). One *projection*: coarse, but hard to violate.

### Provenance
*System concept.* The basis of a *record*'s value: `induced-from-<source>`,
`adjudicated`, or `stale`. Provenance is what lets the system distinguish
*classification drift* from *projection disagreement* and is the mechanism by
which the model earns authority. See *record*, *induced*, *pinned record*.

### Record
*System type (ADT).* One authoritative determination held in the *register*: a
value for a `(subject, fact)` plus its *provenance*. Registered facts are
membership, environment, and title. Resolved-and-stored (not recomputed on the
fly), so it can be pinned, diffed, and accrue authority. See *register*.

### Reconciliation loop
*System concept.* The operating pattern (cf. Kubernetes controllers, GitOps,
`terraform plan`): compare desired (model) vs observed (projections/survey),
surface *drift*, converge gradually. Useful day one against an unaligned estate
reporting ~100% drift; alignment is a gradient.

### Register
*System type (ADT).* The authoritative store of *records* — cadastre's "register
of title." Holds determinations about membership, environment, and title, each
with provenance. A materialized projection of the engine, rebuildable from the
ground-truth streams. See *record*, *survey*, *decision*.

### Spec / Status
*System concept (on the estate).* An *estate* carries a **spec** (declared
intent) and a **status** (observed rollup), in the style of Kubernetes objects.
The spec is the union of **registered classification facts** (environment, title
— driftable against projections) and **declared policy attributes** (budget
target, region policy, alerting requirement — checkable only against observed
reality). Rules compare spec ↔ (register + survey).

### Snapshot / compaction
*System persistence concept.* Periodically materializing the register as a
snapshot and truncating/downsampling *observations* behind it, so history can be
pruned without losing the ability to rebuild from the latest snapshot forward.
*Decisions* are never pruned. See *change-log*, P-book.

### Standing divergence
*System concept.* The persistent result of an **accept-model** adjudication in a
read-only system: a tracked "reality is wrong here" flag, alive until reality
converges (or a future control plane acts). Cadastre records it; it does not act
on it.

### Stale record
*System concept.* A *record* whose value no longer matches what its inducing rule
or projection would currently produce, because the rule or projection changed
since it was recorded. A basis for genuine *classification drift*.

### Survey
*System type (ADT) / operation.* The act of observing the estate at a point in
time, producing *observations* and recording its own **coverage** (what it
actually scanned). Periodic or on explicit demand; never triggered implicitly by
a presentation. The cadastral "survey" of the land. See *observation*,
*surveyor*, *coverage*.

### Surveyor
*System component / port; instances are Environment types.* An adapter that
produces *observations* behind the **surveyor port**. Core knows only
`Observation`, never the concrete source. Instances: the *CAI* surveyor
(primary), and *Monitoring* / *Billing* enrichment surveyors. A fact's
surveyability depends on which surveyor exists. See E2, S1.

### Terraform / IaC
*Environment type.* Infrastructure-as-code definitions. One *projection*: high
fidelity, low coverage — the closest in kind to the domain model.

### Title
*System value object.* The *provenance/intentionality* of a *parcel* or *estate*
— deliberately-mine vs auto-created vs orphaned — rather than a literal "owner =
me" (degenerate at personal scale). A registered fact; a parcel without its own
title inherits its estate's, and is orphan if there is none. The cadastral
"proprietorship." See *provenance*, *commons*.

### Waiver (caveat)
*System type.* An acknowledged exception to a *conformance* failure ("this is
fine, stop telling me"), with a reason and optional expiry. Recorded against a
subject; surfaced as a distinct third bucket in scoring, never folded into the
conformance number. The cadastral *caveat*.
