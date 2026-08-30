# G6: Limitations and Exclusions

## Exclusions

### G6.1: No provisioning or mutation of cloud state

v1 is read-side only. Cadastre never creates, modifies, or deletes GCP
resources. When the owner "accepts the model" for a divergence, the result is a
**standing divergence flag** for the owner to act on manually — never an
automated remediation. Deferred to a possible future control-plane phase.

### G6.2: No MCP server in v1

Exposing cadastre as an MCP server for agent consumption is a likely future
direction but is not part of v1. The architecture deliberately keeps the core
render-agnostic so an MCP server can later be added as another thin projection
(the CLI is the reference shape for it).

### G6.3: No web UI

The tool is deliberately terminal-only: a single binary, no browser, no frontend
toolchain. A web UI is deferred and only warranted if rich visualization
(trend charts, dependency graphs) later becomes central. It is not in the plan.

### G6.4: No surveying below the Cloud Asset Inventory horizon

v1 registers only resources visible to Cloud Asset Inventory. Sub-parcels below
that horizon are out of scope: in-cluster Kubernetes workloads (e.g., KServe
InferenceServices, Deployments running on a GKE cluster) and individual databases
within a Cloud SQL instance. These would require additional surveyors (the
Kubernetes API, the Cloud SQL admin API), deferred to a later phase.

### G6.5: No estate-to-estate dependency modeling in v1

Relationships between estates — a workload "tenanting" on a platform, or an
estate holding an "easement" over a resource owned by another estate — are noted
as a future dependency layer but are not modeled in v1. All sharing, hosting, and
layering is deferred; v1 keeps membership a strict partition (one parcel, one
estate).

## Known Limitations

- **Periodic, not live.** Cadastre's picture is only as current as the last
  survey. Freshness is surfaced; staleness is expected between syncs.
- **Partial surveys are possible.** If an enrichment source is unavailable, some
  facts will be `unknown` (a coverage gap) rather than failures, and "not
  observed" is distinguished from "observed absent."
- **Single-tenant, single-operator.** The tool assumes one owner and is not
  designed for multi-user or team workflows.
- **Conformance is only as good as the available surveyors.** A rule whose
  required fact has no surveyor yet evaluates to `unknown`, not pass/fail.
