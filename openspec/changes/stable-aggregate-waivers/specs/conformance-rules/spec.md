# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
