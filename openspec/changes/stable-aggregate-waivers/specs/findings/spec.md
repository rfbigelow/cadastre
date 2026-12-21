# Spec Delta

## MODIFIED Requirements

### Requirement: The fingerprint digests normalized evidence

A finding's fingerprint SHALL be a digest over the normalized values of the
evidence consulted, with a summary standing in for the reads it summarizes, so
that cosmetic changes in a source (label ordering, casing of a location) leave
the fingerprint unchanged and material changes alter it. (S2.11; *evidence
fingerprint*, *normalization* in E1.)

#### Scenario: Cosmetic churn leaves the fingerprint unchanged

- **WHEN** a later survey observes the same labels in a different order, or a
  location consulted by the finding's evidence in different letter case
- **THEN** the finding's fingerprint is unchanged

#### Scenario: Unrelated label change leaves the fingerprint unchanged

- **WHEN** a finding's evidence consulted only a parcel's `estate` label and a
  later survey adds, removes, or changes a different label on that parcel
- **THEN** the finding's fingerprint is unchanged

#### Scenario: Material change alters the fingerprint

- **WHEN** a later survey observes a different normalized value for a fact
  the finding's evidence consulted, and that changes an entry the fingerprint
  digests (for example, an estate's only member in `us-west1` moves to
  `us-east1`, which changes the estate's region set)
- **THEN** the finding's fingerprint differs
