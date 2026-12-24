# Spec Delta

## ADDED Requirements

### Requirement: Service account keys are observed whatever their type

A survey SHALL observe every service account key the source reports, whether
Google or the owner manages it, and SHALL record its key type when the source
reports one. It SHALL NOT skip a key because of its type, and SHALL NOT infer a
type the source did not report. (S2.15, S2.18, E6.5.)

#### Scenario: System-managed key is observed and labeled

- **WHEN** a survey finds a service account key whose reported type is
  `SYSTEM_MANAGED`
- **THEN** the key's existence is observed and its key type is observed as
  `system-managed`

#### Scenario: User-managed key is observed and labeled

- **WHEN** a survey finds a service account key whose reported type is
  `USER_MANAGED`
- **THEN** the key's existence is observed and its key type is observed as
  `user-managed`

#### Scenario: Missing key type is not guessed

- **WHEN** a survey finds a service account key with a missing, empty, or
  `KEY_TYPE_UNSPECIFIED` type
- **THEN** the key's existence is observed and no key type is observed for it

#### Scenario: Key type is read only from service account keys

- **WHEN** a survey finds a resource of another asset type whose data has a
  `keyType` field
- **THEN** no key type is observed for it
