# Proposal: observed-names-and-key-types

## Why

`parcels list` can leave the owner unable to tell what a parcel is. Some
resources are named only by a numeric ID, although their source also reports a
display name ([#16](https://github.com/rfbigelow/cadastre/issues/16)). Service
account keys that Google creates and rotates look the same as risky keys the
owner created ([#18](https://github.com/rfbigelow/cadastre/issues/18)). Cloud
Asset Inventory already reports both facts; cadastre keeps them only in the raw
payload.

## What Changes

- **Display name becomes an observed fact.** A survey records it for any
  resource that reports one. `parcels list` shows it in its own column and JSON
  field, next to the unchanged name.
- **Key type becomes an observed fact.** A survey records it for service
  account keys. `parcels list` shows it beside the asset type, for example
  `iam.googleapis.com/ServiceAccountKey (system-managed)`, and as a JSON field.
- **System-managed keys are labeled, never skipped.** Every key the source
  reports stays a parcel, because observations are ground truth.
- **Existing JSON fields are unchanged.** `displayName` and `keyType` are added
  and omitted when not observed.

Labeling does not reduce findings: a system-managed key is still an ordinary
parcel that the owner classifies.

### PEGS coverage

- **Implements:** S2.15 and S2.19 (two more facts from the Cloud Asset
  Inventory survey), and S2.23 and S2.25 (showing them, S3.1).
- **Preserves:** E6.1 (no new API calls), E6.4 and E6.5 (a missing key type is
  never read as user-managed).
- **Deliberately defers:**
  - Exempting system-managed keys from conformance rules (S2.4, S2.8), or
    inducing a title from the key type (S2.2).
  - Filtering parcels by key type or display name (S2.14).
  - Key expiry, including keys the source still reports after they expire.
  - Display names in other output, such as `findings list`.
  - Closing a fact the source stops reporting while its parcel still exists
    (S2.19). This gap already exists for labels; see the design's risks.
- **Requirements books:** no change. S2.19 does not enumerate the vocabulary.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `survey`: service account keys are observed whatever their type.
- `observation-store`: the fact vocabulary gains display name and key type.
- `parcels`: a parcel carries both facts, and neither affects its register
  values or findings.
- `cli`: `parcels list` renders both, and display names are not references.

## Impact

- `core/`: two fact keys and value types, the supplier table, and two `Parcel`
  fields. The engine, the register and the rules do not change.
- `surveyor/cai` and `surveyor/fake`: supply the new facts.
- `cli/parcels.go` and its golden file: the new column changes the text layout.
- `store/` and `cmd/`: untouched. No migration and no new dependency.
- README Status is updated.
