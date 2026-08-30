# E2: Environment Components

## E2.1: Cloud Asset Inventory (CAI) API

**Type:** External API (GCP)
**Description:** The primary, unified inventory of GCP resources across services.
The principal source for *surveys*.
**Interaction:** Inbound (read-only). The CAI *surveyor* queries it and
translates responses into core `Observation` values. Cadastre never writes.
**Owner:** Google. Schema and coverage can change without notice; the surveyor
adapter absorbs such changes so core stays GCP-agnostic.

## E2.2: Cloud Monitoring API

**Type:** External API (GCP)
**Description:** Source for monitoring/alerting facts that CAI does not carry
(e.g., whether alerting policies exist for a subject). An **enrichment**
surveyor, used only where needed.
**Interaction:** Inbound (read-only). Produces observations for specific
conformance facts.
**Owner:** Google.

## E2.3: Cloud Billing API

**Type:** External API (GCP)
**Description:** Source for budget/billing facts (e.g., whether a budget covers
an estate). An **enrichment** surveyor.
**Interaction:** Inbound (read-only).
**Owner:** Google.

## E2.4: GCP IAM

**Type:** External service (GCP)
**Description:** Governs the read-only access cadastre is granted, and is itself a
subject of conformance facts ("sane IAM" — no overly-permissive bindings, no
public buckets, no broad primitive roles).
**Interaction:** Inbound (read-only). IAM facts arrive via CAI and/or enrichment
surveyors.
**Owner:** Google / the owner's GCP configuration.

## E2.5: GCP resources and projections

**Type:** External entities (GCP)
**Description:** The estate itself — the *GCP resources* that become *parcels* —
together with the *projections* of intent that already exist on them: *labels*,
*Terraform/IaC*, the *project/folder hierarchy*, and *naming conventions*.
**Interaction:** Inbound (read-only), observed through CAI (and IaC source where
available).
**Owner:** The owner-operator (who created them) and Google (who hosts them).

## E2.6: Postgres

**Type:** Database
**Description:** The persistence store behind the **persistence port**. Holds the
ground-truth input streams (observations, decisions), the materialized
projections (register, findings, scores), and survey/coverage metadata. It is
also the concurrency boundary between separate binary invocations (a scheduled
sync and a running TUI).
**Interaction:** Bidirectional, but only through the core's persistence port.
Presentations never access it directly.
**Owner:** The owner-operator (self-hosted/local).

## E2.7: Application Default Credentials

**Type:** External mechanism (GCP)
**Description:** Supplies the credentials cadastre uses to call GCP APIs, scoped
to read-only IAM.
**Interaction:** Used by all surveyor adapters.
**Owner:** Google SDK / the owner's local environment.

## E2.8: GitHub

**Type:** External service
**Description:** Hosts the source code and these requirements.
**Interaction:** Development-time only; not part of the running system.
**Owner:** GitHub / the owner.
