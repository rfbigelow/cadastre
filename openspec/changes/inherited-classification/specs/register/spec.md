# Spec Delta

## MODIFIED Requirements

### Requirement: The register holds one record per subject and registered fact

For each subject (a parcel or an estate) and each registered fact —
membership, environment, title — the register SHALL hold at most one record:
a value and a provenance of either `induced-from-<source>` or `adjudicated`.
A parcel's fact with no record SHALL resolve to the value it inherits, if any,
and otherwise to its default: membership commons, environment unset, title
orphan. An inherited value SHALL NOT be a record. (S2.2; *record*, *provenance*
in E1.)

#### Scenario: Record lookup

- **WHEN** a parcel has been assigned to the declared estate `payments`
- **THEN** the record query for (parcel, membership) returns value `payments`
  and provenance adjudicated

#### Scenario: Absent record resolves to the default

- **WHEN** no decision and no label concerns a parcel's membership, and it is not
  part of another parcel
- **THEN** the record query for (parcel, membership) reports no record, and
  the parcel's effective membership is the commons

#### Scenario: Inherited membership is not a record

- **WHEN** a key with no decision and no label follows its service account in
  `payments`
- **THEN** the record query for (key, membership) reports no record, and the
  key's effective membership is `payments`

#### Scenario: Setting an inherited value records it

- **WHEN** a parcel inherits title auto-created from its estate, and the owner
  sets the parcel's title to auto-created, alone or in a batch
- **THEN** the register holds (parcel, title) = auto-created, adjudicated, and it
  stays so when the estate's title changes
