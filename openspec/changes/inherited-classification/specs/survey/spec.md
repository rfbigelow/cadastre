# Spec Delta

## ADDED Requirements

### Requirement: A service account key is observed as part of its service account

A survey SHALL observe a service account key as part of the parcel the source
reports as its parent. It SHALL NOT observe any other resource as part of
another parcel. When the source reports a key without a parent, the survey SHALL
NOT infer one, SHALL still record what was reported, and SHALL mark the scope as
failed. (S2.15, S2.17, S2.18, E6.5.)

#### Scenario: Key is part of its service account

- **WHEN** a survey finds a service account and a key whose reported parent is
  that account
- **THEN** the key is observed as part of the service account's parcel

#### Scenario: Other parents are not recorded

- **WHEN** a survey finds a bucket whose reported parent is a project
- **THEN** the bucket is not observed as part of any parcel

#### Scenario: Missing parent is not guessed

- **WHEN** a survey finds a service account key with no reported parent
- **THEN** the existence of the key and of the scope's other resources is
  observed, the key is not observed as part of any parcel, and the scope is
  marked failed

#### Scenario: Missing parent does not detach a key

- **WHEN** a key was observed as part of its service account, and a later survey
  finds the key with no reported parent
- **THEN** the key is still part of the service account
