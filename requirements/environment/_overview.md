# Environment Overview

## Key External Systems and Entities

Cadastre operates against **Google Cloud Platform**. Its primary window onto the
estate is the **Cloud Asset Inventory (CAI) API**, a unified inventory across
services, supplemented selectively by the **Cloud Monitoring** and **Cloud
Billing** APIs for conformance facts CAI does not carry (alerting, budgets).
Authentication is via **Application Default Credentials** with **read-only IAM**.
State is persisted in **Postgres**. Code and history live in **GitHub**. See
[e2](e2-components.md).

The environment also supplies the **projections** that the domain model is
induced from and reconciled against: resource **labels**, **Terraform/IaC**, the
GCP **project/folder hierarchy**, and **naming conventions** — each a lossy view
of intent on a different axis.

## Critical Constraints

- **Read-only by mandate.** IAM grants read access only; the tool cannot mutate
  cloud state even if asked (reinforces G6.1). See [e3](e3-constraints.md).
- **The CAI survey horizon.** CAI sees GCP resources (a GKE cluster, a Cloud SQL
  instance) but not sub-resources (in-cluster workloads, databases within an
  instance). This bounds the grain of what can be registered.
- **Periodic, eventually-consistent visibility.** The estate is observed at
  survey instants; between surveys the picture is stale, and CAI itself has
  ingestion latency.

## Important Assumptions

- A single owner-operator with a single GCP identity and read access across the
  estate.
- The estate is small (personal scale), so storage and sync cost are not
  binding constraints.
- The projections (labels, Terraform, hierarchy) exist but are unreliable and
  mutually inconsistent — which is the reason the tool exists. See
  [e4](e4-assumptions.md).

## Chapter Index

| Chapter | Contents |
|---------|----------|
| [e1](e1-glossary.md) | Definitions of domain terms used in requirements |
| [e2](e2-components.md) | External entities the system interacts with |
| [e3](e3-constraints.md) | External limitations the system must respect |
| [e4](e4-assumptions.md) | Assumed properties of the environment |
| [e5](e5-effects.md) | Changes the system will cause in the environment |
| [e6](e6-invariants.md) | Environmental properties that must remain true |
