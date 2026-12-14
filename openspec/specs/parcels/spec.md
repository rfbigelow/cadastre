# parcels Specification

## Purpose

Parcels as domain entities derived from observations: stable identity across
surveys, membership in the commons pending adjudication, and listing as a
derived query rather than a stored projection.

## Requirements

### Requirement: Parcels have stable identity derived from observations

Each distinct observed resource identity SHALL correspond to exactly one
parcel, and the same resource observed across surveys SHALL resolve to the
same parcel. (S2.1.)

#### Scenario: One parcel across surveys

- **WHEN** the same resource is observed in two different surveys
- **THEN** both observations resolve to a single parcel with one identity

### Requirement: Every parcel belongs to the commons pending adjudication

Membership SHALL be a strict partition: every parcel belongs to exactly one
estate, as determined by the register. A parcel with no membership record —
induced or adjudicated — SHALL belong to the commons with title orphan and
environment unset. Membership, title, and environment SHALL change only through
the register: by owner decision or by induction, never by the parcel listing
itself. (S2.1, S2.2, E6.2.)

#### Scenario: Fresh estate lands in the commons

- **WHEN** an estate is surveyed for the first time with no decisions and no
  labels
- **THEN** every observed parcel is listed in the commons with title orphan
  and environment unset

#### Scenario: Listing reflects the register

- **WHEN** `payments` is declared and a parcel has been assigned to it and
  titled deliberately-mine
- **THEN** the parcel listing shows it in `payments` with title
  deliberately-mine, and every other parcel still in the commons with title
  orphan

### Requirement: Parcel listing is a derived query guarded by coverage

The parcel list SHALL be derived from the observation change-log joined with
the register, not from a stored projection: identity and surveyed facts from
the currently valid observations; estate, title, and effective environment from
the register. A parcel SHALL cease to be listed as existing only when a survey
that covered its source observed it absent — never because a survey failed to
cover it. (S2.1, S2.2, E6.4 groundwork, E6.5.)

#### Scenario: Listing reflects observed identities

- **WHEN** parcels are listed after a completed survey
- **THEN** the list contains exactly the parcels whose existence is currently
  valid in the change-log

#### Scenario: Uncovered parcels are not dropped

- **WHEN** the latest survey failed to cover the source that previously
  observed a parcel
- **THEN** the parcel remains listed, with its facts valid as of the last
  survey that covered it

#### Scenario: Listing carries effective environment

- **WHEN** a listed parcel is a member of an estate whose environment is `prod`
  and has no override
- **THEN** the listing shows the parcel's environment as `prod`
