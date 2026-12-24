# Spec Delta

## MODIFIED Requirements

### Requirement: Every parcel belongs to the commons pending adjudication

Membership SHALL be a strict partition: every parcel belongs to exactly one
estate, as determined by the register. A parcel with no membership record and no
parcel to follow SHALL belong to the commons and, with no other record, have
title orphan and environment unset. Membership, title, and environment SHALL
change only through the register: by owner decision, induction or inheritance,
never by the parcel listing itself. (S2.1, S2.2, E6.2.)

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

#### Scenario: Listing shows inherited values

- **WHEN** `payments` has title auto-created, a service account is assigned to
  it, neither the account nor its key has any other record, and parcels are
  queried with estate `payments`
- **THEN** the account and the key are both returned, with estate `payments` and
  title auto-created
