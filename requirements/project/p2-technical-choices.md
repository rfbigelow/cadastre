# P2: Imposed Technical Choices

These are constraints effectively imposed by the environment (where the estate
lives and how it must be accessed), as opposed to choices the owner is free to
make (those are in [p5](p5-technology.md)).

## Imposed Choices

### P2.1: Target platform is Google Cloud Platform

**What is imposed:** The tool must work against GCP, because that is where the
owner's estate runs.
**Imposed by:** The pre-existing estate (E2.5).
**Rationale:** The estate to be inventoried is on GCP.
**Impact:** Surveyors target GCP APIs; the domain model maps GCP resources to
parcels.

### P2.2: Read access via Application Default Credentials, read-only IAM

**What is imposed:** GCP's authentication mechanism (ADC) and the deliberately
read-only IAM grant.
**Imposed by:** GCP (E2.7) and the v1 read-only decision (E3.1).
**Rationale:** Standard GCP auth; read-only enforces the no-mutation boundary at
the credential level (E6.1).
**Impact:** No write paths possible; "accept-model" can only flag, not remediate
(G6.1).

### P2.3: Cloud Asset Inventory coverage shapes the parcel grain

**What is imposed:** What CAI can and cannot see (E3.2).
**Imposed by:** GCP's CAI service.
**Rationale:** CAI is the chosen primary source; its horizon is a hard external
limit.
**Impact:** v1 registers only CAI-visible resources; sub-resources require future
surveyors (G6.4).
