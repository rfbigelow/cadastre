# estates Specification

## Purpose

Estates as the owner's notion of a service: declared entities that bundle
parcels under a strict partition, carry environment and title, and present a
spec (declared intent) and status (observed rollup).

## Requirements

### Requirement: Estates are declared by the owner

An estate SHALL come into existence only by an owner declaration naming it;
declaration SHALL be recorded as a decision so that the set of estates is
replayable. A declared estate SHALL begin with no members, environment unset,
and title unset. Declaring a name already declared SHALL be rejected. The
commons SHALL always exist without declaration and SHALL NOT be declarable.
(S2.1, E6.3, E6.4.)

#### Scenario: Declaring a new estate

- **WHEN** the owner declares an estate named `payments`
- **THEN** the estates query lists `payments` with no members, environment
  unset, and title unset

#### Scenario: Duplicate declaration rejected

- **WHEN** the owner declares an estate whose name is already declared
- **THEN** the command is rejected, the set of estates is unchanged, and the
  decision log is unchanged

#### Scenario: Declaring the commons is rejected

- **WHEN** the owner declares an estate named `commons`
- **THEN** the command is rejected and the decision log is unchanged

#### Scenario: The commons is implicit

- **WHEN** the estates query runs after a survey with no decisions recorded
- **THEN** the commons is the only estate listed, and its members are exactly
  the currently existing parcels

### Requirement: Membership is a strict partition with the commons as default

Every parcel SHALL belong to exactly one estate at all times. A parcel with no
membership record SHALL belong to the commons. Assigning a parcel to an estate
SHALL move it out of its previous estate; assigning it to the commons SHALL be
the way to remove it from an estate. Assigning to an undeclared estate SHALL be
rejected. (S2.1, E6.2, S4.3, S6.3.)

#### Scenario: Assignment moves a parcel

- **WHEN** a parcel in the commons is assigned to `payments`
- **THEN** the parcel is a member of `payments` and of no other estate, and the
  commons no longer lists it

#### Scenario: Reassignment leaves no overlap

- **WHEN** a parcel that is a member of `payments` is assigned to `billing`
- **THEN** the parcel is a member of `billing` only, and `payments` no longer
  lists it

#### Scenario: Assignment to an undeclared estate is rejected

- **WHEN** the owner assigns a parcel to an estate name that has not been
  declared
- **THEN** the command is rejected, the parcel's membership is unchanged, and
  the decision log is unchanged

#### Scenario: Assigning an unknown parcel is rejected

- **WHEN** the owner assigns to a declared estate a parcel identity that is not
  among the currently existing parcels
- **THEN** the command is rejected and the decision log is unchanged

#### Scenario: Partition holds under any command sequence

- **WHEN** a random sequence of declare, assign (including to the commons and
  to undeclared names), set-environment, and set-title commands is applied
- **THEN** after every step each currently existing parcel is listed as a
  member of exactly one estate in the estates query, and the members of all
  estates together are exactly the currently existing parcels

#### Scenario: Assigning to the commons removes a parcel from its estate

- **WHEN** a member of `payments` is assigned to the commons
- **THEN** the parcel is a member of the commons only, and `payments` no
  longer lists it

### Requirement: Environment is inherited from the estate with per-parcel override

An estate's environment SHALL be settable by the owner. A parcel's effective
environment SHALL be its own environment record if one exists, otherwise its
estate's environment, otherwise unset. Setting a parcel's environment SHALL
record an override without changing the estate. (S2.1; *environment (zone)* in
E1.)

#### Scenario: Member inherits the estate environment

- **WHEN** `payments` has environment `prod` and a member parcel has no
  environment of its own
- **THEN** the parcel's effective environment is `prod`

#### Scenario: Override wins over inheritance

- **WHEN** a member of `payments` (environment `prod`) has its own environment
  set to `experiment`
- **THEN** the parcel's effective environment is `experiment` and the estate's
  environment remains `prod`

#### Scenario: Nothing set means unset

- **WHEN** a parcel is in the commons and has no environment of its own
- **THEN** its effective environment is unset

### Requirement: Title is recorded on estates and parcels

Title SHALL be one of deliberately-mine, auto-created, or orphan, settable by
the owner on an estate or a parcel. A parcel with no title record SHALL have
title orphan. (S2.1; *title* in E1.)

#### Scenario: Setting a parcel's title

- **WHEN** the owner sets a parcel's title to deliberately-mine
- **THEN** the parcel listing and the record query for (parcel, title) both
  report deliberately-mine, with provenance adjudicated

#### Scenario: Setting an estate's title

- **WHEN** the owner sets the title of the declared estate `payments` to
  auto-created
- **THEN** the estate query reports title auto-created for `payments`

#### Scenario: Invalid title rejected

- **WHEN** the owner sets a title that is not one of the three titles
- **THEN** the command is rejected and the decision log is unchanged

### Requirement: An estate presents spec and status

The estate query SHALL return the estate's spec — its environment and title —
and its status — its members and the count of open findings whose subject is
the estate or one of its members. Status SHALL be derived, never stored by a
command. (S2.1; *spec/status* in E1; generic spec attributes are deferred.)

#### Scenario: Status reflects members and findings

- **WHEN** `payments` has two members and exactly one open conformance finding
  whose subject is one of them, and no finding whose subject is `payments`
- **THEN** the estate query reports environment and title as spec, and as
  status exactly those two members and an open-finding count of one
