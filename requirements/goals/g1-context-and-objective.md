# G1: Context and Objective

## Organizational Context

This is a **personal project** owned and operated by a single individual, who is
simultaneously the sole stakeholder, developer, and user. The domain is the
management of a **personal Google Cloud Platform estate** — the cloud resources
the owner runs for their own projects (for example, an inference-serving cluster,
a retrieval-augmented-generation service, and an agent service).

The project carries dual intent: it must be **useful** for managing the estate,
and it must have **portfolio and learning value**. Both are explicit goals, not
one subordinate to the other.

## Why This Project Is Needed

The GCP console and `gcloud` already present a complete, accurate inventory of
what exists. What they do not provide is an **opinionated** view: a mapping from
raw resources into the owner's own concepts (which resources constitute a
"service," which "environment" they belong to, whether something is
deliberately-mine versus auto-created versus orphaned), nor a notion of what
"good" looks like (is there monitoring? a budget? sane IAM?).

Without such a layer, the estate's *meaning* lives only in the owner's head and
in scattered, unreliable artifacts (labels, naming conventions, Terraform). The
owner needs a tool that captures that meaning explicitly, compares it against
reality, and helps the two converge over time — without a big-bang migration.

## Overall Objective

Build a Go-based read-side platform layer that maintains an opinionated domain
model of a personal GCP estate, periodically reconciles that model against
observed reality, and makes the resulting drift legible and adjudicable —
surfaced through a CLI and an interactive TUI over a shared, render-agnostic
core.

## Subprojects

The project is small enough not to require formal subprojects. Its natural
divisions are the architectural layers described in the System book: the core
(domain model, reconciliation engine, rules), the surveyors (input adapters),
the persistence adapter, and the presentation layers (CLI, TUI).
