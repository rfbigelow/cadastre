# Spec Delta

## ADDED Requirements

### Requirement: A resource listed without its data makes the scope partial

When the source lists a resource but omits its data, the survey SHALL mark that
scope as failed, because the resource's facts were not observed. It SHALL still
record what the source did report, and SHALL continue with the scope's other
resources. (S2.15, S2.17, E6.5.)

#### Scenario: Missing data does not read as removed facts

- **WHEN** a parcel was observed with labels, and a later survey finds it listed
  without its data
- **THEN** the later survey reports as partial and the labels stay current

#### Scenario: Other resources are still observed

- **WHEN** a scope lists a resource without its data, followed by a complete
  resource on a later page
- **THEN** the existence of both is observed, along with every fact of the
  complete one, and the scope is marked failed

#### Scenario: Data without optional fields is complete

- **WHEN** a scope lists a resource whose data has no labels
- **THEN** the scope is covered
