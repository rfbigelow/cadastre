# E4: Assumptions

### E4.1: Projections exist but are unreliable and inconsistent

**We assume that:** The estate carries some labels, possibly some Terraform/IaC,
a project/folder hierarchy, and naming conventions — but that these are partial,
of varying reliability, and frequently disagree with one another.
**This matters because:** The entire reconciliation premise (inducing a model
from lossy projections and surfacing their disagreements) depends on it. It is
also why the tool exists.
**If wrong:** If projections were complete and consistent, much of the drift
machinery would be unnecessary; the value would shift toward presentation alone.
Affects G3.1–G3.3, S2 drift detection.

### E4.2: Personal scale

**We assume that:** The estate is small (tens to low hundreds of resources) and
surveys are infrequent.
**This matters because:** It justifies snapshot/change-log storage with full
history, periodic full surveys, and not optimizing heavily for sync performance.
**If wrong:** Larger scale would pressure the change-log/retention design (P-book)
and sync strategy. Affects E3.5, the persistence model.

### E4.3: CAI is a sufficient primary source

**We assume that:** CAI covers enough of the estate that it can serve as the
single primary surveyor, with Monitoring/Billing enrichment only where needed.
**This matters because:** The architecture deliberately avoids fanning out across
per-service clients.
**If wrong:** More enrichment surveyors would be needed sooner; the surveyor port
already accommodates this, but coverage gaps (`unknown` results) would be larger.
Affects S2 conformance evaluation, E3.4.

### E4.4: A single GCP identity has read access across the estate

**We assume that:** ADC with read-only IAM can see the whole estate.
**This matters because:** Partial visibility would create systematic coverage
gaps indistinguishable from absent resources without care.
**If wrong:** Survey coverage recording becomes even more important; some estates
would be permanently under-covered. Affects E3.3, existence-drift handling.

### E4.5: The owner can articulate "what good looks like"

**We assume that:** The owner can express conformance standards as rules (in Go),
and is willing to recompile to change them.
**This matters because:** Rules-as-code in core is the chosen approach; no
hot-editable rule DSL is provided in v1.
**If wrong:** A data-driven/CEL rule mechanism would be needed. Affects S2
conformance, P2/P5 technology choices.
