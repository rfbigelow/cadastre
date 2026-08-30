# E3: Constraints

## Regulatory and Legal

(None material for a personal, single-operator tool reading the owner's own
estate. Standard GCP terms of service apply.)

## Technical

### E3.1: Read-only access

**Source:** GCP IAM configuration (deliberately read-only) and the v1 scope
decision.
**Description:** Cadastre is granted read-only IAM and must not attempt to mutate
cloud state.
**Impact:** No provisioning/remediation is possible (reinforces G6.1). An
"accept-model" adjudication can only produce a *standing divergence* flag, never
an action.

### E3.2: The CAI survey horizon

**Source:** Cloud Asset Inventory coverage.
**Description:** CAI exposes GCP resources but not their sub-resources:
in-cluster Kubernetes objects on a GKE cluster, and individual databases within a
Cloud SQL instance, are not visible.
**Impact:** v1 *parcel* grain is bounded to CAI-visible resources; finer grain
requires future surveyors (Kubernetes API, Cloud SQL admin API). Estate
membership can only be as fine as the survey grain (G6.4).

### E3.3: Periodic, latent visibility

**Source:** The decision to sync periodically rather than query live, plus CAI's
own ingestion latency.
**Description:** The estate is observed only at survey instants and with some lag;
between surveys the picture is stale.
**Impact:** Presentations must surface freshness/staleness; existence drift must
be guarded by survey coverage so that "not observed" is not mistaken for
"deleted."

### E3.4: Per-fact surveyor availability

**Source:** The split between CAI and enrichment APIs.
**Description:** Some conformance facts (alerting, budgets) require enrichment
surveyors beyond CAI. Where the needed surveyor does not exist or is unavailable,
the fact is unobservable.
**Impact:** Such rules evaluate to `unknown` (a coverage gap), not pass/fail.

### E3.5: API quotas and rate limits

**Source:** GCP API quotas.
**Description:** GCP APIs impose rate/quota limits.
**Impact:** Surveyors must operate within quotas; at personal scale this is not
expected to bind, but sync should be resilient to throttling and partial failure.

## Organizational

### E3.6: Single operator, single identity

**Source:** The personal nature of the project.
**Description:** One owner-operator with one GCP identity; no multi-user,
multi-tenant, or team-collaboration requirements.
**Impact:** No authn/authz model beyond ADC; no concurrent-editor conflict model
beyond Postgres transactionality.
