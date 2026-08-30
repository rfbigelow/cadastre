# Delta Spec: cli

## Purpose

One-shot, stateless command-line queries over the core query API, rendering
human-readable text and stable JSON, and never touching the estate or the
database directly.

## ADDED Requirements

### Requirement: Parcels can be listed from the command line

A `parcels list` command SHALL render each parcel's identity, asset type,
location, estate (the commons), and title, read via the core query API only.
(S2.23, S3.1, S3.3.)

#### Scenario: Listing after a survey

- **WHEN** the owner runs `parcels list` after at least one survey has been
  ingested
- **THEN** every currently existing parcel is rendered with identity, asset
  type, location, estate, and title

### Requirement: Freshness and coverage are queryable

A freshness command SHALL report when the estate was last surveyed and what
that survey covered, and SHALL warn visibly when the latest survey was
partial. (S2.23, S2.17, E3.3.)

#### Scenario: Partial survey warns

- **WHEN** the latest survey has any failed source in its coverage
- **THEN** the freshness output includes a visible partial-coverage warning
  naming the failed sources

#### Scenario: Never surveyed

- **WHEN** freshness is queried before any survey has been ingested
- **THEN** the output states that the estate has never been surveyed

### Requirement: Output renders as text or JSON

Every query command SHALL support human-readable text (default) and JSON
output selected by flag; the JSON form SHALL be well-formed and stable enough
to script against. (S2.25, S3.1; the JSON shape is the basis for a future MCP
projection, G6.2.)

#### Scenario: JSON output

- **WHEN** a query command runs with the JSON output flag
- **THEN** stdout contains only well-formed JSON representing the same result
  as the text form

### Requirement: Queries never survey

No CLI query SHALL trigger a survey or any GCP API call; surveying happens
only through sync mode (or a future explicit on-demand action). (E3.3, S3.1.)

#### Scenario: Query without GCP access

- **WHEN** any query command runs on a machine with no GCP credentials
- **THEN** the command succeeds against the local store without attempting any
  GCP call
