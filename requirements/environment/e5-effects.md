# E5: Effects

The system is read-only with respect to GCP, so its effects on the environment
are minimal and confined to the owner's own workflow and local stores.

### E5.1: Read-only API traffic to GCP

**What changes:** GCP APIs (CAI, Monitoring, Billing) receive periodic read
queries.
**How it changes:** Adds modest, read-only request volume against the owner's
quotas; no change to any cloud resource.
**Who is affected:** The owner-operator (G7.2), via their API quota usage.

### E5.2: A new local source of truth about estate meaning

**What changes:** The owner gains a durable, authoritative record of the
*meaning* of their estate (the register and decisions) that previously existed
only implicitly.
**How it changes:** Over time the owner may rely on cadastre, rather than the GCP
console or memory, as the primary lens for estate structure and health; the
register and decision log become assets worth preserving.
**Who is affected:** The owner-operator (G7.2).

### E5.3: Projections may be reconciled toward the model

**What changes:** As the maturity arc progresses, the owner may adjust labels,
Terraform, or naming to match adjudicated determinations (manually — the tool
does not do this).
**How it changes:** The projections in the environment gradually become more
consistent with the model.
**Who is affected:** The owner-operator; the estate's labels/IaC (E2.5).
