# Spec Delta

## ADDED Requirements

### Requirement: Display names are not parcel references

A command SHALL NOT resolve a parcel reference by display name, because display
names are not unique and can change. (S2.24, S3.1.)

#### Scenario: Display name as a reference is rejected

- **WHEN** exactly one parcel has display name `Training images`, and the owner
  runs `parcels assign "Training images" payments`
- **THEN** the command exits non-zero with a message that no parcel matches,
  and no decision is recorded

### Requirement: The parcel listing shows display names and key types

`parcels list` SHALL render each parcel's display name in addition to its name,
and a service account key's type in addition to its asset type, wherever one
was observed. The text form SHALL keep each parcel on one row, whatever
characters its display name contains. (S2.23, S2.25, S3.1.)

#### Scenario: Listing display names

- **WHEN** one parcel was observed with name `1234567890` and display name
  `Training images`, another with name `vm` and no display name, and the owner
  runs `parcels list`
- **THEN** the text output shows the first with both values and the second with
  `-` as its display name, and in the JSON output the first has `name` and
  `displayName` while the second has no `displayName`

#### Scenario: Listing key types

- **WHEN** a system-managed and a user-managed service account key were
  observed, and the owner runs `parcels list`
- **THEN** the text output shows their types as
  `iam.googleapis.com/ServiceAccountKey (system-managed)` and
  `iam.googleapis.com/ServiceAccountKey (user-managed)`, and in the JSON output
  `assetType` is the plain asset type and `keyType` holds the key type

#### Scenario: Control characters cannot break the text listing

- **WHEN** a parcel's display name contains a tab, a newline, or a terminal
  escape character, and the owner runs `parcels list`
- **THEN** the text output keeps the parcel on one row with each such character
  shown as a space, and the JSON output carries the observed value

## MODIFIED Requirements

### Requirement: Parcels can be listed from the command line

A `parcels list` command SHALL render each parcel's identity, name, asset
type, location, estate, effective environment, and title, as the
register resolves them, read via the core query API only. An `--estate`
filter SHALL restrict the listing to that estate's members, the commons
included. `--asset-type` and `--location` filters SHALL restrict the listing
to parcels with exactly that asset type or location, and filters SHALL combine
conjunctively. (S2.23, S2.1, S2.14, S3.1, S3.3.)

#### Scenario: Listing after a survey

- **WHEN** the owner runs `parcels list` after at least one survey has been
  ingested
- **THEN** every currently existing parcel is rendered with identity, asset
  type, location, estate, effective environment, and title

#### Scenario: Listing reflects classification

- **WHEN** `payments` is declared with environment `prod`, a parcel is
  assigned to it, and the owner runs `parcels list`
- **THEN** that parcel is rendered with estate `payments` and environment
  `prod` in both the text and the JSON output, and every other parcel with
  estate `commons` and an unset environment

#### Scenario: Listing the commons

- **WHEN** one of two parcels has been assigned to `payments` and the owner
  runs `parcels list --estate commons`
- **THEN** only the parcel still in the commons is rendered

#### Scenario: Filtering by an undeclared estate is rejected

- **WHEN** the owner runs `parcels list --estate` naming an estate that has not
  been declared
- **THEN** the command exits non-zero with a message that the estate is not
  declared

#### Scenario: Listing by asset type and location

- **WHEN** the estate holds two `compute.googleapis.com/Route` parcels, one in
  `global` and one in `us-central1`, and a `compute.googleapis.com/Subnetwork`
  in `global`, and the owner runs
  `parcels list --asset-type compute.googleapis.com/Route --location global`
- **THEN** only the route in `global` is rendered
