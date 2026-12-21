## ADDED Requirements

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
