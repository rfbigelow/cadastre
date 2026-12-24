# Design: close-unreported-facts

## Context

See proposal.md for motivation. What shapes the approach:

- `Service.IngestSurvey` already computes which parcels are absent and passes
  them to `Store.SaveSurvey`, which applies them in one transaction.
- Both stores hold at most one open row per (subject, fact). An unchanged row
  keeps the scope it was first observed in.
- `FactChange` already defines an empty new value as "ceased to be asserted",
  and a missing fact on a covered parcel already reads as absent. So a closed
  row needs no new representation.
- A failed scope can still leave observations in the survey, from the pages
  read before the failure.
- The owner's register was checked on 2026-12-24. No open labels, location, or
  display name lacks support in the latest survey, and none of the 1,413 raw
  payloads from 7 surveys lacks its data.

## Goals / Non-Goals

**Goals:** one rule, in core, that covers every optional fact and closes only
on positive evidence.

**Non-Goals:** rewriting past intervals, or changing how whole parcels are
found absent.

## Decisions

### D1: Core decides what to close; stores apply it

`IngestSurvey` computes the (subject, fact) pairs to close from
`CurrentFacts`, and `SaveSurvey` takes them in a new parameter beside `absent`.
Each store closes those rows in the same transaction.

- *Rejected: each store works it out.* It would duplicate coverage logic
  outside core and let the stores disagree.
- *Rejected: record an empty label map in the surveyor.* It fixes only labels,
  and every new optional fact would need its own empty value.

### D2: The closing rule

An open row is closed when all of these hold:

1. Its fact isn't existence. Absent parcels keep their own path.
2. This survey observed the parcel's existence in a scope that it covered and
   that belongs to the row's source.
3. This survey has no observation of that (subject, fact) from any scope.
4. The supplier table lists the row's source for that fact.

Condition 2 is the evidence E6.5 asks for: the source looked at the parcel,
finished looking, and did not report the fact.

- *Rejected: require the row's own scope to be covered.* The row keeps its first
  scope, so a fact would stay open forever once the owner surveys a folder
  instead of a project.

Condition 4 protects facts recorded by a newer version. Without it, running an
older binary would close every fact it doesn't know about.

### D3: A closed fact leaves no marker row

The row's interval ends and nothing opens. Reads then return "absent", exactly
as for a parcel that never had the fact, so fingerprints match in both cases.
Existence differs because its false value is itself a claim.

### D4: Missing data marks the scope failed

Without its `data`, a listed asset looks the same as one whose labels were all
removed. The CAI surveyor finishes the scope, recording what it can, and then
marks it failed.

- *Rejected: abort the scope at that asset.* It would hide every later resource.
- *Rejected: a per-parcel "facts not observed" signal.* It is more precise, but
  adds a concept to the port for a case never seen in 1,413 payloads. If a
  resource type turns out never to have data, its scope would always be
  partial, and this should be revisited.

## Risks / Trade-offs

- [A source briefly omits a field it normally reports] → The fact closes and
  reopens at the next survey. History shows both, and no decision is lost.
- [An environment changes without a finding] → Accepted; a changed label already
  behaves this way. `Diff` records it.
- [Enrichment sources may never report existence, so condition 2 would never
  close their facts] → Stale rather than wrongly closed. S2.16 must define what
  counts as observing a parcel.
- [One resource without data stops all closing in its scope, parcels included] →
  The survey reports as partial, and `freshness` names the scope.

## Migration Plan

No schema change. Facts that are already stale close at the next covering
`sync`, with that survey's time as their end. Past intervals are not rewritten.
The owner's register has none, so no change is expected.

Rollback: reinstall the old binary. Closed rows stay closed, which is correct.
