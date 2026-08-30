# P6: Risk and Mitigation Analysis

## Risks

### P6.1: Scope creep toward provisioning

**Likelihood:** Medium
**Impact:** High
**Description:** The natural pull from "detect drift" to "fix drift" could drag
the project into a control plane, breaking the read-only boundary and exploding
scope.
**Affected areas:** G6.1, E6.1, the whole System book.
**Mitigation:** Read-only IAM enforces the boundary at the credential level
(P2.2); accept-model is defined to produce only a standing divergence (S2.10).
**Contingency:** If provisioning is genuinely wanted, treat it as a separate
future phase with its own requirements, not a v1 extension.

### P6.2: Over-engineering the model before a real estate exists

**Likelihood:** High
**Impact:** Medium
**Description:** With no live estate yet (G2/E4), the model could be elaborated in
the abstract beyond what reality justifies.
**Affected areas:** S2.1–S2.13; P3.
**Mitigation:** Build the core against a fake surveyor and concrete representative
workloads (the inference cluster, RAG service, agent); keep deferred items
deferred (S5); stand up a minimal real estate early to test CAI-dependent
behavior.
**Contingency:** Cut speculative model features that no real finding exercises.

### P6.3: CAI coverage falls short of "primary source"

**Likelihood:** Medium
**Impact:** Medium
**Description:** CAI may not carry enough, forcing earlier/broader enrichment than
planned and larger `unknown` coverage gaps.
**Affected areas:** E4.3, E3.2, E3.4; S2.15–S2.16.
**Mitigation:** The surveyor port already supports multiple adapters; `unknown` is
a first-class result so gaps are honest, not silent.
**Contingency:** Add enrichment surveyors sooner; revisit E4.3.

### P6.4: The cadastral metaphor becomes ornamental

**Likelihood:** Medium
**Impact:** Low–Medium
**Description:** Load-bearing ubiquitous language could degrade into cute naming
that obscures rather than clarifies, aging badly.
**Affected areas:** E1; the whole model's legibility (G3.5).
**Mitigation:** Each metaphor term maps to a precise concept defined in E1; drop
or rename any term that stops earning its keep.
**Contingency:** Fall back to plainer names for any concept where the metaphor
over-reaches.

### P6.5: Solo project loses momentum

**Likelihood:** Medium
**Impact:** Medium
**Description:** As a personal project with no deadlines, it may stall.
**Affected areas:** P3.
**Mitigation:** Phased milestones that each deliver standalone value (M1 core, M3
usable CLI); useful on day one against an unaligned estate (G3).
**Contingency:** Ship the CLI value (M3) even if the TUI (M5) is delayed.

### P6.6: Postgres concurrency between sync and TUI

**Likelihood:** Low
**Impact:** Medium
**Description:** A scheduled sync writing while the TUI reads/commands could cause
inconsistent reads or conflicts.
**Affected areas:** S2.32, E2.6.
**Mitigation:** All writes go through core commands; transactional/idempotent
commands; Postgres as the single concurrency boundary.
**Contingency:** Serialize sync and interactive sessions if conflicts appear.
