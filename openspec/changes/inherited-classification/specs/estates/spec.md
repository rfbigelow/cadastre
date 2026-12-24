# Spec Delta

## MODIFIED Requirements

### Requirement: Membership is a strict partition with the commons as default

Every parcel SHALL belong to exactly one estate at all times. A parcel with no
membership record SHALL belong to the commons, unless it follows the parcel it
is part of. Assigning a parcel to an estate SHALL move it out of its previous
estate; assigning it to the commons SHALL be the way to remove it from an
estate. Assigning to an undeclared estate SHALL be rejected. (S2.1, E6.2, S4.3,
S6.3.)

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
  to undeclared names), set-environment, and set-title commands is applied to
  parcels, some of which are part of others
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
estate's environment, otherwise unset, except where it follows the parcel it is
part of. Setting a parcel's environment SHALL record an override without
changing the estate. (S2.1; *environment (zone)* in E1.)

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
the owner on an estate or a parcel. A parcel's effective title SHALL be its own
title record if one exists, otherwise its estate's title, otherwise orphan,
except where it follows the parcel it is part of. Setting a parcel's title SHALL
record an override without changing the estate. (S2.1; *title* in E1.)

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

#### Scenario: Member inherits the estate title

- **WHEN** `payments` has title auto-created and a member parcel has no title of
  its own
- **THEN** the parcel's effective title is auto-created, and the record query
  for (parcel, title) reports no record

#### Scenario: A parcel's own title wins

- **WHEN** a member of `payments` (title auto-created) has its own title set to
  deliberately-mine
- **THEN** the parcel's effective title is deliberately-mine and the estate's
  title remains auto-created

#### Scenario: Nothing to inherit means orphan

- **WHEN** a parcel with no title of its own is in the commons, or in an estate
  whose title is unset
- **THEN** its effective title is orphan

## ADDED Requirements

### Requirement: A part follows the parcel it is part of

A parcel follows another when it is observed as part of it, the other currently
exists, and the parcel has no membership record. It SHALL then belong to the
other's estate and, where it has no record of its own, take the other's
effective environment and title. Following SHALL go one level: the other's
values are those it has without following anything itself. (S2.1, E6.2, E6.5.)

#### Scenario: Key follows its service account

- **WHEN** a service account is assigned to `payments` (environment `prod`,
  title deliberately-mine), and its key has no records
- **THEN** the key belongs to `payments` with environment `prod` and title
  deliberately-mine, and has no findings under the starter rules

#### Scenario: A rotated key needs no decision

- **WHEN** a survey finds an assigned service account's key gone and a new key
  in its place
- **THEN** the new key belongs to the service account's estate, and no decision
  was recorded

#### Scenario: The whole's own values are followed

- **WHEN** a service account in `payments` (environment `prod`, title
  auto-created) has its own environment `dev` and its own title
  deliberately-mine, and its key has no records
- **THEN** the key's environment is `dev` and its title deliberately-mine

#### Scenario: The part's own assignment wins

- **WHEN** a service account in `payments` has a key assigned to `billing`,
  whose environment is `dev`
- **THEN** the key belongs to `billing` with environment `dev`

#### Scenario: The part's own label wins

- **WHEN** `payments` and `billing` are declared, and a parcel labeled
  `estate=billing` is part of a parcel in `payments`
- **THEN** it belongs to `billing`

#### Scenario: Assigning a part to the commons detaches it

- **WHEN** a service account in `payments` has a key assigned to the commons
- **THEN** the key belongs to the commons

#### Scenario: Nothing to follow

- **WHEN** a key is part of a service account that no survey has observed, or
  that a covering survey observed absent
- **THEN** the key belongs to the commons, and has an open `parcel-assigned`
  finding

#### Scenario: A failed survey moves nothing

- **WHEN** a key follows its service account, and the next survey fails to cover
  their scope
- **THEN** the key still belongs to the service account's estate

#### Scenario: Following goes one level

- **WHEN** parcel A is part of B, B is part of C, only C has a record, and it
  assigns C to `payments`
- **THEN** B belongs to `payments` and A belongs to the commons

#### Scenario: A loop still has one estate

- **WHEN** two parcels with no records are each observed as part of the other
- **THEN** both belong to the commons
