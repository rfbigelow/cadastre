# conformance-rules Specification

## Purpose

Conformance rules as code — a selector over registered facts and a predicate
over registered and surveyed facts — evaluated multi-valued per subject, with
honest `unknown` where the needed fact cannot be observed.

## Requirements

### Requirement: A rule is a named selector and predicate evaluated multi-valued

Each rule SHALL have a stable name, a selector deciding which subjects it
applies to, and a predicate. Evaluation of a rule against a subject SHALL yield
exactly one of `not-applicable` (selector does not match), `pass`, `fail`,
`waived` (an effective waiver covers this subject and rule), or `unknown` (the
predicate needed a fact that cannot be observed). Rules SHALL be defined in
code and SHALL NOT be changeable at run time. (S2.8, E4.5; *conformance rule*
in E1.)

#### Scenario: Each result is reachable

- **WHEN** rules are evaluated against five subjects constructed so that one
  is outside the rule's selector, one satisfies the predicate, one violates
  it, one violates it under an unexpired waiver, and one is evaluated by a
  rule whose predicate reads a fact key no surveyor supplies
- **THEN** the results are, respectively, not-applicable, pass, fail, waived,
  and unknown

#### Scenario: Waiver takes precedence over failure

- **WHEN** a subject would fail a rule and an unexpired waiver covers that
  (subject, rule)
- **THEN** the result is waived, not fail

### Requirement: Selectors read the register; predicates read register and observations

A selector SHALL be decided from registered facts (membership, environment,
title) and parcel identity only. A predicate SHALL read registered facts and
currently valid surveyed facts, and MAY aggregate over an estate's members.
(S2.8.)

#### Scenario: Aggregate predicate over members

- **WHEN** the single-location rule is evaluated for an estate whose members
  have observed locations `us-central1`, `us-central1`, and `global`
- **THEN** the rule passes, because only regional locations are compared

#### Scenario: Aggregate predicate detects disagreement

- **WHEN** the single-location rule is evaluated for an estate whose members
  have observed locations `us-central1` and `us-west1`
- **THEN** the rule fails for the estate as subject, and the conformance
  finding's observed claim lists both `us-central1` and `us-west1`

### Requirement: Unobservable facts yield unknown, never failure

When a predicate reads a fact that no surveyor supplies, or whose supplying
source has never covered the subject's scope, the result SHALL be `unknown`.
A fact that a covering survey simply did not observe for the subject SHALL be
treated as observed absent, not unknown. (S2.8, E3.4, E6.5, S6.6.)

#### Scenario: No surveyor supplies the fact

- **WHEN** a rule's predicate reads a fact key for which no surveyor is
  registered
- **THEN** the result is unknown and no finding is raised

#### Scenario: Supplying source never covered the scope

- **WHEN** a rule's predicate reads a fact key whose only registered supplier
  has not covered the scope in which the parcel was observed
- **THEN** the result is unknown and no finding is raised

#### Scenario: Covered but absent is not unknown

- **WHEN** a rule's predicate reads the labels fact for a parcel that a covering
  survey observed with no labels
- **THEN** the predicate sees no labels and evaluates to pass or fail, not
  unknown

### Requirement: Every evaluation records the evidence it consulted

Each evaluation SHALL record the set of (subject, fact, normalized value) it
read. That set SHALL be the sole basis of the finding's evidence fingerprint. A
rule MAY summarize a group of its reads as one derived value; the summary SHALL
then be recorded as evidence too, and SHALL stand in the fingerprint for the
reads it summarizes. (S2.8, S2.11.)

#### Scenario: Evidence covers aggregate reads

- **WHEN** the single-location rule fails for an estate with two members
- **THEN** the recorded evidence includes the estate's member set it read
  and, for each of the two members, a (member, location, normalized location)
  entry

#### Scenario: A summary is recorded with the reads it summarizes

- **WHEN** the single-location rule fails for an estate whose members are in
  `us-central1` and `us-west1`
- **THEN** the recorded evidence also includes one entry, with the estate as
  subject, whose value is the region set `us-central1` and `us-west1`

#### Scenario: A summary ignores order and repetition

- **WHEN** two evaluations of a rule summarize the same values, but in a
  different order or with some values repeated
- **THEN** the two evaluations have the same fingerprint

#### Scenario: Reads outside a summary still count

- **WHEN** a rule summarizes some of its reads and also reads another fact
  outside the summary, and only that other fact's value changes
- **THEN** the evaluation's fingerprint changes

#### Scenario: Rules without a summary are unaffected

- **WHEN** a rule that summarizes nothing is evaluated
- **THEN** its fingerprint is the digest of every entry in its recorded
  evidence

### Requirement: Three starter rules ship

The rule set SHALL include: `parcel-assigned` (every parcel; fails while the
parcel is in the commons), `environment-set` (every parcel; fails while the
effective environment is unset), and `estate-single-location` (every declared
estate with at least two members having regional locations; fails when those
locations differ; `global` and unset locations are ignored). (S2.8, S4.1.)

#### Scenario: Starter rules on an unaligned estate

- **WHEN** an estate with no decisions and no labels is evaluated
- **THEN** `parcel-assigned` and `environment-set` fail for every parcel and
  `estate-single-location` is not-applicable everywhere

#### Scenario: Inherited environment satisfies environment-set

- **WHEN** a parcel with no environment of its own is a member of an estate
  whose environment is `prod`
- **THEN** `environment-set` passes for that parcel

#### Scenario: Fewer than two regional members is not applicable

- **WHEN** a declared estate has one member located in `us-central1` and one
  member located in `global`
- **THEN** `estate-single-location` is not-applicable for that estate

### Requirement: Summarizing never hides an unobservable fact

An evaluation that reads an unobservable fact while summarizing SHALL yield
`unknown`, as it would for the same read outside a summary. (S2.8, E3.4, E6.5.)

#### Scenario: Unobservable read inside a summary

- **WHEN** a rule summarizes reads of its estate's members and one of those
  reads is of a fact that cannot be observed
- **THEN** the result is unknown and no finding is raised

### Requirement: Single-location decisions hold while the region set is unchanged

The fingerprint of an `estate-single-location` finding SHALL depend only on the
estate and the set of regions its members are in. It SHALL NOT depend on which
members, or how many, are in each region. (S2.8, S2.11.)

#### Scenario: A member with no region joins

- **WHEN** the owner has waived the finding for an estate spanning
  `us-central1` and `us-west1`, and a parcel with no location, or one located
  in `global`, is assigned to that estate
- **THEN** the finding stays resolved with outcome waive, and the rule
  evaluates as waived

#### Scenario: A member joins in a region already in the set

- **WHEN** the owner has waived the finding for an estate spanning
  `us-central1` and `us-west1`, and a parcel in `us-west1` is assigned to that
  estate
- **THEN** the finding stays resolved with outcome waive

#### Scenario: A member leaves without emptying its region

- **WHEN** the owner has waived the finding for an estate with one member in
  `us-central1` and two in `us-west1`, and one of the two is observed absent
- **THEN** the finding stays resolved with outcome waive

#### Scenario: A new region reopens

- **WHEN** the owner has waived the finding for an estate spanning
  `us-central1` and `us-west1`, and a parcel in `us-east1` is assigned to that
  estate
- **THEN** the finding is reopened with a different fingerprint, and its
  observed claim lists all three regions

#### Scenario: A removed region reopens

- **WHEN** the owner has waived the finding for an estate spanning
  `us-central1`, `us-east1` and `us-west1`, and its only member in `us-east1`
  is assigned to another estate
- **THEN** the finding is reopened with a different fingerprint

#### Scenario: A waived estate drops to one region

- **WHEN** the owner has waived the finding for an estate with two members in
  `us-central1` and one in `us-west1`, and the member in `us-west1` is observed
  absent
- **THEN** the rule evaluates as pass, not waived, and no finding exists for
  that estate and rule
