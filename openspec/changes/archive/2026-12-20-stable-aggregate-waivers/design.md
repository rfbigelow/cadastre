# Design: stable-aggregate-waivers

## Context

See proposal.md for the motivation. Decision numbers prefixed "FR" refer to
`archive/2026-12-14-first-reconciliation/design.md`.

- Rules read through `core.Facts`, which records every read as an evidence
  tuple. The evaluator digests all of them into the fingerprint (FR-D6, FR-D7).
- `EstateSingleLocation` leaks membership into the fingerprint twice:
  1. `Facts.Members` records the whole member list.
  2. `Facts.Location` records a tuple per member, including an `absent` tuple
     for a member with no location.

  Fixing only the first would not fix the issue.
- FR-D6 rejected rules that declare their inputs, because a declaration drifts
  from what the predicate reads. This design has to keep that property.

## Goals / Non-Goals

**Goals:**

- Fingerprint a rule on what its verdict depends on, without letting it read
  anything unrecorded.
- Leave every other rule's fingerprints byte-identical, so their decisions are
  not disturbed.

**Non-Goals:**

- Inferring summaries automatically. Rules opt in.
- Changing `Finding`, `Decision`, the ports, or stored data.

## Decisions

### D1: A summarizing scope on the recording view

`Facts` gains
`Summarize(s Subject, name string, read func() []string) []string`. It runs
`read`, during which the rule reads through the same `Facts` as usual, and
treats the values `read` returned as a set: core sorts them and removes
duplicates. It then records one tuple (subject `s`, fact `summary/<name>`,
state present, the set encoded as a JSON array) and returns the set.

`Facts` keeps two tuple lists:

| List | Holds | Used for |
|---|---|---|
| evidence | every read and every summary | `Evaluation.Evidence`, `findings show` |
| basis | reads made outside any summary, and outermost summaries | the fingerprint |

For a rule that never calls `Summarize` the lists are equal, so its
fingerprints do not change. Nested calls are allowed; only the outermost
summary enters the basis. The `summary/` prefix keeps summaries from colliding
with `register/` and `observed/` facts.

Core puts the set in canonical form, so a rule that returns its values in map
order cannot make decisions reopen at random. The JSON encoding keeps values
that contain a separator distinct.

*Alternatives rejected:*

- *Drop the member list from `Facts.Members`.* It leaves the per-member
  location tuples in the fingerprint, and it weakens every aggregate rule,
  including those whose verdict does depend on membership.
- *A read that is not recorded.* It hides what a rule consulted, and invites
  skipping the unobservable check.
- *The verdict names its own basis.* It is a declaration separate from the
  reads, which is what FR-D6 rejected. A summary encloses its reads instead.
- *The rule returns one ready-made string.* Fingerprint stability would then
  depend on every rule remembering to sort.
- *Fingerprint the observed claim.* It ties decisions to display text, so
  rewording a message would reopen them.

### D2: Evidence stays complete; only the fingerprint narrows

The summarized reads remain in `Evaluation.Evidence`. The owner needs them to
see which parcel is in which region, and that is the only place `findings
show` gets it.

*Alternative rejected:* recording only the summary. The evidence and the
fingerprint's input would be the same list, which is simpler, but
`findings show` would no longer identify the parcels behind the divergence.

The consequence is that `Evidence.Fingerprint()` on a finding's evidence no
longer always equals the finding's fingerprint. Callers must use
`Finding.Fingerprint`, as they all do today. The comment on `Evidence` says so.

### D3: Unobservability is tracked on the view, not the lists

`Facts.record` sets the `unobservable` flag for any read, inside a summary or
not, and the evaluator checks it first, as today. No path through `Summarize`
can turn an unobservable read into a pass or a fail (E6.5).

### D4: The single-location rule summarizes its regions

`EstateSingleLocation.Evaluate` makes its `Members` and `Location` reads inside
`Summarize(s, "regions", …)`, which returns the region set. The verdict logic
does not change. The number of regional members, which decides not-applicable,
is not in the summary: a failure already implies two or more regions, and only
a failure raises a finding or is matched against a waiver. An estate that drops
to one region passes (or is not applicable) whatever has been waived, and its
waiver stays in the log unapplied.

Regions are compared after `Region` reduces zones, so a member moving between
two zones of one region no longer reopens a decision either.

### D5: Existing decisions reopen once

Decisions are append-only (E6.3) and store the old fingerprint, so existing
decisions on this rule stop matching and their findings show as reopened. The
owner adjudicates them again.

*Alternative rejected:* also accepting the old fingerprint. The engine would
carry two fingerprint schemes for good, to save a handful of commands once.

## Risks / Trade-offs

- [A rule summarizes away something its verdict depends on, so a material
  change goes unnoticed] → Rules opt in, summaries appear in `findings show`,
  and REVIEW.md gains a check that a summary determines the verdict.
- [A parcel lands in an accepted region unnoticed] → Accepted in the proposal.
  A parcel that is not in an estate still raises `parcel-assigned`.
- [A decision applies again if the region set changes and later changes back]
  → This is how fingerprints already behave for every rule (S2.11).

## Migration Plan

1. Merge and rebuild the binary. There is no schema change.
2. Run `findings list`, and re-adjudicate each reopened
   `estate-single-location` finding that had been decided.

To roll back, use the previous binary. Decisions made before the upgrade match
again, and any made after it show as reopened.
