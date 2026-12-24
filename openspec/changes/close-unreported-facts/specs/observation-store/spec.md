# Spec Delta

## ADDED Requirements

### Requirement: A fact no longer reported for an observed parcel is closed

When a survey observes a parcel in a scope it covered, every current fact of
that parcel from the same source that the survey does not report SHALL be
closed at the survey time, with no new row. A fact SHALL stay current when the
parcel was observed only in scopes the survey failed to cover, or when the
running version does not know the fact. (S2.19, S2.17, E6.5.)

#### Scenario: Removed labels are closed

- **WHEN** a parcel was observed with labels, and a later covering survey
  observes it with none
- **THEN** its labels row ends at the later survey's time, no labels row is
  current, and its other facts keep their existing rows

#### Scenario: Any optional fact is closed

- **WHEN** a parcel was observed with a location, a display name, and a key
  type, and a later covering survey observes it with none of them
- **THEN** none of the three is current, and its existence, asset type, and
  name are

#### Scenario: Diff reports the closed fact

- **WHEN** a parcel's labels were closed at survey T2 after being observed at
  T1
- **THEN** a diff over [T1, T2] reports the labels with their old value and no
  new value, and no other change

#### Scenario: A failed scope closes nothing

- **WHEN** a survey observes a parcel without its earlier labels and then fails
  to cover that scope
- **THEN** the labels stay current

#### Scenario: Another source closes nothing

- **WHEN** a parcel's labels were observed by one source, and a later survey
  covers only a scope of a different source and observes the parcel there
  without labels
- **THEN** the labels stay current

#### Scenario: Closing survives a change of scope

- **WHEN** a parcel's labels were observed in one scope, and a later survey
  covers a different scope of the same source and observes the parcel there
  without labels
- **THEN** the labels are closed

#### Scenario: A fact reported again opens a new row

- **WHEN** a parcel's labels were closed, and a later survey observes the same
  labels again
- **THEN** a new labels row begins at that survey's time, and the earlier row
  keeps its interval

#### Scenario: An unknown fact is left alone

- **WHEN** the store holds a current fact that the running version's sources do
  not supply, and a covering survey observes the parcel without it
- **THEN** that fact stays current

#### Scenario: Failed ingest closes nothing

- **WHEN** an ingest that would close a fact fails partway through
- **THEN** the fact is still current
