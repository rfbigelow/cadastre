# G3: Expected Benefits

## Expected Benefits

### G3.1: Opinionated inventory

Raw GCP resources are rolled up into the owner's domain concepts —
**estate** (service), **environment**, and **title** (ownership/provenance) —
rather than presented as a flat resource list. The owner can ask "what services
do I have, in which environments, and what are they made of?" and get an answer
in their own terms. Achieved when every surveyed resource is presented as a
**parcel** belonging to exactly one estate, with environment and title attached.

### G3.2: Drift made legible and adjudicable

Disagreements between the domain model and observed reality (and among the
observed projections themselves) are surfaced as **atomic, actionable
findings**, and the owner can **adjudicate** each one — deciding which side is
authoritative. Decisions persist and are not re-raised unless the underlying
evidence materially changes. Achieved when the owner can run a reconciliation,
review findings, resolve them, and have those resolutions respected on
subsequent runs.

### G3.3: Conformance signal over time

The estate's alignment with the model is measured as a **gradient** along two
separate axes — **coverage** (how much is adjudicated/known) and **conformance**
(how much of what is applicable passes the rules) — with **waivers** tracked
separately. History is retained so the owner can see trends and diffs over time.
Achieved when coverage and conformance can be computed for any survey and
compared across surveys.

### G3.4: A reusable, render-agnostic core

The domain model, reconciliation engine, and persistence access live in a core
package with no knowledge of how results are rendered or where observations come
from. The CLI, the TUI, and a future MCP server are interchangeable projections
of the same model. Achieved when a new presentation can be added without
changing core, and all flows are testable through core alone.

### G3.5: Portfolio and learning value

The project demonstrably exercises domain-driven design in Go, ports-and-
adapters architecture, event-sourced persistence, a reconciliation loop, and TUI
engineering — and is legible enough to serve as a portfolio piece.

## Success Criteria

- The owner uses cadastre, rather than the GCP console, as their primary lens for
  understanding the estate's structure and health.
- Running the tool against a freshly-unaligned estate is useful on day one
  (it reports ~100% drift meaningfully), and the conformance/coverage scores
  measurably improve as the owner adjudicates over time.
- A second presentation layer (TUI after CLI) is added with no changes to core,
  validating G3.4.
- The codebase and these requirements stand on their own as a portfolio artifact.
