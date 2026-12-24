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

### Requirement: Parcels can be selected by a filter

The parcel query SHALL accept a filter of asset type, location, and estate
(the commons included). Asset type and location SHALL match the parcel's
currently observed value exactly. Estate SHALL match the parcel's membership
as the register resolves it. Criteria SHALL combine conjunctively, and an empty
filter SHALL select every existing parcel. Naming an estate that is neither the
commons nor declared SHALL be rejected. (S2.14, S2.1, E6.2.)

#### Scenario: Filter by asset type

- **WHEN** the estate holds two `compute.googleapis.com/Route` parcels and one
  `compute.googleapis.com/Subnetwork` parcel, and parcels are queried with asset
  type `compute.googleapis.com/Route`
- **THEN** exactly the two route parcels are returned, in identity order

#### Scenario: Filter criteria combine conjunctively

- **WHEN** one route is in `us-central1` and the other in `global`, and
  parcels are queried with asset type `compute.googleapis.com/Route` and
  location `global`
- **THEN** exactly the route in `global` is returned

#### Scenario: Filter by estate uses the register

- **WHEN** `payments` is declared, one of three parcels is assigned to it, and
  parcels are queried with estate commons
- **THEN** exactly the two parcels still in the commons are returned

#### Scenario: Filter by membership induced from a label

- **WHEN** `payments` is declared, a parcel carries label `estate=payments`
  with no decision about it, and parcels are queried with estate `payments`
- **THEN** that parcel is returned

#### Scenario: Asset type matches exactly

- **WHEN** parcels are queried with asset type `compute.googleapis.com/Rout`
  or `Route`
- **THEN** no parcel is returned

#### Scenario: Empty filter selects every parcel

- **WHEN** parcels are queried with an empty filter
- **THEN** every currently existing parcel is returned, the same parcels the
  parcel listing returns

#### Scenario: Filter by an undeclared estate is rejected

- **WHEN** parcels are queried with an estate that has not been declared
- **THEN** the query returns the error that the estate is not declared

### Requirement: Parcels carry their observed display name and key type

The parcel query SHALL return each parcel's currently observed display name and
key type, and SHALL leave either unset when it was not observed. (S2.1, S2.14,
S2.19, E6.5.)

#### Scenario: Observed values are returned

- **WHEN** a parcel was observed with display name `Training images`, a service
  account key with key type `system-managed`, and parcels are queried
- **THEN** the first carries that display name and no key type, and the second
  that key type and no display name

#### Scenario: Parcels surveyed before the facts existed

- **WHEN** the only survey of a parcel recorded neither fact, and parcels are
  queried
- **THEN** the parcel is returned with both unset and its other facts intact

### Requirement: Display name and key type do not affect classification

A parcel's display name and key type SHALL NOT change its membership, title, or
environment, and under the starter rules SHALL NOT raise, resolve, or reopen a
finding. (S2.2, S2.11, E6.3.)

#### Scenario: Decisions hold when the facts first appear

- **WHEN** a finding on a parcel is adjudicated, and the next survey observes
  the same facts plus a display name and a key type for the first time
- **THEN** the finding stays resolved with the same fingerprint, and the
  parcel's estate, title, and environment are unchanged

#### Scenario: System-managed key is an ordinary parcel

- **WHEN** a system-managed key is surveyed with no decisions and no labels
- **THEN** it is in the commons with title orphan, and has the same two open
  findings as any other unclassified parcel
