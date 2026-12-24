# register Specification

## Purpose

The register of title: one authoritative record per (subject, registered fact)
with provenance, induced from projections or adjudicated by the owner, where
adjudicated records are pinned and defended.

## Requirements

### Requirement: The register holds one record per subject and registered fact

For each subject (a parcel or an estate) and each registered fact —
membership, environment, title — the register SHALL hold at most one record:
a value and a provenance of either `induced-from-<source>` or `adjudicated`.
A (subject, fact) with no record SHALL resolve to its default: membership
commons, environment unset, title orphan. (S2.2; *record*, *provenance* in E1.)

#### Scenario: Record lookup

- **WHEN** a parcel has been assigned to the declared estate `payments`
- **THEN** the record query for (parcel, membership) returns value `payments`
  and provenance adjudicated

#### Scenario: Absent record resolves to the default

- **WHEN** no decision and no label concerns a parcel's membership
- **THEN** the record query for (parcel, membership) reports no record, and
  the parcel's effective membership is the commons

### Requirement: Owner decisions produce adjudicated records

A classification decision (assign, set environment, set title) or an
accept-reality adjudication SHALL produce an adjudicated record for its
(subject, fact) with the decided value. A later decision on the same (subject,
fact) SHALL replace the record's value; the earlier decision remains in the
decision log. (S2.2, S2.10, E6.3.)

#### Scenario: Assignment pins membership

- **WHEN** the owner assigns a parcel to `payments`
- **THEN** the register holds (parcel, membership) = `payments` with
  provenance adjudicated

#### Scenario: Later decision wins

- **WHEN** the owner assigns a parcel to `payments` and later to `billing`
- **THEN** the register holds membership `billing`, adjudicated

### Requirement: Membership and environment are induced from the label convention

Where no adjudicated record exists, the register SHALL induce membership from
a parcel's `estate` label when it names a declared estate, and the parcel's
environment override from its `environment` label, each with provenance
`induced-from-labels`. A label naming an undeclared estate SHALL induce nothing.
Induced records SHALL be recomputed on every reconciliation from current
observations. (S2.2, E4.1; *induced* in E1.)

#### Scenario: Label induces membership

- **WHEN** `payments` is declared and a parcel carries label `estate=payments`
  with no adjudicated membership
- **THEN** the register holds (parcel, membership) = `payments` with
  provenance induced-from-labels

#### Scenario: Label naming an undeclared estate induces nothing

- **WHEN** a parcel carries label `estate=unknown-thing` and no such estate is
  declared
- **THEN** the parcel has no membership record and belongs to the commons

#### Scenario: Induction follows the observation

- **WHEN** `payments` and `billing` are declared, a parcel's `estate` label
  changes from `payments` to `billing` between surveys, and membership was
  never adjudicated
- **THEN** after the next reconciliation the record for (parcel, membership)
  is `billing` with provenance induced-from-labels, and no classification-drift
  finding exists for it

#### Scenario: Label induces environment override

- **WHEN** a parcel carries label `environment=dev` and its environment was
  never adjudicated
- **THEN** the register holds (parcel, environment) = `dev` with provenance
  induced-from-labels, and the parcel's effective environment is `dev`
  regardless of its estate's environment

#### Scenario: No labels induce nothing

- **WHEN** the estate carries no labels and no decisions have been recorded
- **THEN** every parcel resolves to the commons, title orphan, environment
  unset, and the register holds no records at all

### Requirement: Pinned records are defended against re-induction

When an adjudicated record exists for a (subject, fact) and induction would
produce a different value, the register SHALL keep the adjudicated value and
reconciliation SHALL raise a classification-drift finding for that (subject,
fact) carrying both claims. It SHALL never overwrite the pin. (S2.2, E6.6,
S6.4.)

#### Scenario: Disagreeing label does not overwrite the pin

- **WHEN** `payments` and `billing` are declared, (parcel, membership) is
  adjudicated to `payments`, and a later survey observes label
  `estate=billing`
- **THEN** the register still reads `payments`, adjudicated, and a
  classification-drift finding exists with register claim `payments` and
  observed claim `billing`

#### Scenario: Agreeing label is silent

- **WHEN** (parcel, membership) is adjudicated to `payments` and the survey
  observes label `estate=payments`
- **THEN** no classification-drift finding exists for that parcel's membership

### Requirement: Removing a label ends what it induced

When a covering survey observes a parcel without a label it carried before, the
register SHALL no longer hold the record induced from that label, whether other
labels remain or not. An adjudicated record SHALL be unaffected. (S2.2, S2.19,
E6.5, E6.6.)

#### Scenario: Removing the estate label returns the parcel to the commons

- **WHEN** `payments` is declared, a parcel's membership was induced from
  `estate=payments` and never adjudicated, and a covering survey then observes
  the parcel with no labels
- **THEN** the parcel has no membership record, belongs to the commons, and has
  an open `parcel-assigned` finding

#### Scenario: Removing the environment label falls back to the estate

- **WHEN** a parcel is assigned to `payments`, whose environment is `prod`, its
  own environment was induced from `environment=dev`, and a covering survey
  then observes it with no labels
- **THEN** the parcel's effective environment is `prod`, and it has no
  `environment-set` finding

#### Scenario: A pin outlives the label

- **WHEN** a parcel's membership is adjudicated to `payments` while it carries
  `estate=billing`, both are declared, and a covering survey then observes it
  with no labels
- **THEN** its membership is still `payments`, adjudicated, and no
  classification-drift finding exists for it

#### Scenario: An uncovered survey changes nothing

- **WHEN** a parcel's membership was induced from a label, and the next survey
  fails to cover the parcel's scope
- **THEN** its membership is still induced from that label
