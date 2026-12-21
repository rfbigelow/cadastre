# Proposal: stable-aggregate-waivers

## Why

A waiver on an `estate-single-location` finding reopens whenever a parcel joins
or leaves the estate, even when the estate still spans the same regions
([#15](https://github.com/rfbigelow/cadastre/issues/15)). Estates that hold
provider-created resources gain parcels often, so the owner has to waive the
same divergence again and again. S2.11 promises the opposite: a decided finding
stays quiet until its evidence *materially* changes.

## What Changes

- **A rule can summarize the reads it depends on.** An aggregate rule can
  declare that a group of its reads matters only through a derived value. The
  evidence fingerprint then digests that value instead of the individual reads.
- **`estate-single-location` is fingerprinted on its set of regions.** A
  decision on it holds until a region is added to the estate or removed from
  it. Members may come, go, or move between regions already in the set.
- **The evidence stays complete.** `findings show` still lists the member set
  and every member's location, plus the summary the fingerprint rests on.
- **Unknown is unaffected.** An unobservable fact read inside a summary still
  makes the evaluation `unknown` (E6.5).
- **Existing decisions on this rule reopen once.** The fingerprints of all
  `estate-single-location` findings change, so the owner adjudicates each
  again after upgrading. No other rule's fingerprints change.

**Accepted tradeoff:** a new parcel in a region the owner has already accepted
no longer prompts a review of the waiver.

### PEGS coverage

- **Implements:** S2.11 (what counts as a material change) for aggregate
  predicates (S2.8). No interface in S3 changes.
- **Preserves:** E6.3 (no decision is rewritten), E6.4 (the fingerprint is
  still a pure function of observations and decisions), and E6.5.
- **Deliberately defers:**
  - Waivers scoped to particular regions or parcels.
  - Carrying existing decisions over to the new fingerprints.
  - Any change to the scalar rules or to classification drift (S2.5).
- **Requirements books:** no change. S2.11 already defines "material" by a
  fact's normalized form.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `conformance-rules`: an evaluation's fingerprint can rest on a summary of
  its reads, and the single-location rule summarizes by region.
- `findings`: the fingerprint requirement accounts for summarized evidence.

## Impact

- `core/`: the recording fact view and the evaluator (`facts.go`, `rule.go`,
  `evidence.go`). The `Rule` interface does not change.
- `core/rules/starter.go`: `EstateSingleLocation` uses the summary.
- `cli/`: no code change. `findings show` prints one more evidence line for
  this rule.
- `store/`, `surveyor/` and `cmd/`: untouched. No migration, no dependencies.
- `REVIEW.md` and the README Status section are updated.
