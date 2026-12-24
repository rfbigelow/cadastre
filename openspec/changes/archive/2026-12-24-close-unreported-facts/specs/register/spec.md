# Spec Delta

## ADDED Requirements

### Requirement: Removing a label ends what it induced

When a covering survey observes a parcel without a label it carried before, the
register SHALL no longer hold the record induced from that label, whether other
labels remain or not. An adjudicated record SHALL be unaffected. (S2.2, S2.19,
E6.5, E6.6.)

#### Scenario: Removing the estate label returns the parcel to the commons

- **WHEN** `payments` is declared, a parcel's membership was induced from
  `estate=payments` and never adjudicated, and a covering survey then observes
  the parcel with no labels
- **THEN** the parcel has no membership record, belongs to the commons, and has
  an open `parcel-assigned` finding

#### Scenario: Removing the environment label falls back to the estate

- **WHEN** a parcel is assigned to `payments`, whose environment is `prod`, its
  own environment was induced from `environment=dev`, and a covering survey
  then observes it with no labels
- **THEN** the parcel's effective environment is `prod`, and it has no
  `environment-set` finding

#### Scenario: A pin outlives the label

- **WHEN** a parcel's membership is adjudicated to `payments` while it carries
  `estate=billing`, both are declared, and a covering survey then observes it
  with no labels
- **THEN** its membership is still `payments`, adjudicated, and no
  classification-drift finding exists for it

#### Scenario: An uncovered survey changes nothing

- **WHEN** a parcel's membership was induced from a label, and the next survey
  fails to cover the parcel's scope
- **THEN** its membership is still induced from that label
