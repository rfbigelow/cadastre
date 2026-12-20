# S3: Interfaces

## User Interfaces

### S3.1: Command-line interface (CLI)

**Type:** CLI (single binary, subcommands)
**Users:** Owner-operator (G7.2); also scripts/automation and (in future) an MCP
server reusing the same shape.
**Key characteristics:** One-shot and stateless; text output for humans and JSON
output for scripting; query families (estates, parcels, findings, score,
freshness) and command families (adjudicate, classify, sync, rebuild), with
subcommands grouped under the noun they act on (e.g. `findings adjudicate`,
`parcels assign`); reads and writes only through the core API (S2.14).
Reference projection of the core.

### S3.2: Interactive terminal UI (TUI)

**Type:** TUI (Bubble Tea), terminal-only
**Users:** Owner-operator (G7.2).
**Key characteristics:** k9s-style keyboard navigation across estates → parcels →
findings; always-visible freshness/staleness indicator; inline adjudication;
explicit on-demand survey with progress; holds view state only, never domain
state; issues the same commands as the CLI. No mouse dependence, no browser.

## API Interfaces

### S3.3: Core query/command API (internal)

**Type:** In-process Go API (not a network API in v1)
**Consumers:** CLI (S3.1), TUI (S3.2), sync mode, and a future MCP server.
**Authentication:** None at this layer; the process runs as the owner. GCP access
is authenticated separately via ADC.
**Key operations:** Queries (estates, parcels, findings, scores, freshness/
coverage); commands (ingest survey, record decision, rebuild). This is the
stable seam that makes presentations interchangeable (G3.4). Detailed operations
are in S2.14.

## Data Interfaces

### S3.4: GCP read APIs (inbound)

**Type:** External API clients (CAI, Monitoring, Billing)
**Direction:** Inbound (read-only)
**Format:** GCP API responses, translated by surveyor adapters into `Observation`
values. Authenticated via ADC with read-only IAM (E3.1). See E2.1–E2.4, E2.7.

### S3.5: Postgres (bidirectional, internal)

**Type:** Database connection behind the persistence port
**Direction:** Bidirectional
**Format:** Relational storage of ground-truth streams (observations, decisions),
materialized projections (register, findings, scores), and survey/coverage
metadata; change-log temporal model (S2.19). Accessed only by core (E2.6).
