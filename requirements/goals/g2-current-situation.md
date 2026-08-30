# G2: Current Situation

## Current Processes

Today the owner has **no live GCP estate** and no tooling of this kind. The
representative workloads the project is designed for (see [g5](g5-usage-scenarios.md)
and the System book) are planned rather than running. When such an estate
exists, the only available views are:

- The **GCP console** and `gcloud` / `gcloud asset` — accurate but flat
  inventories with no opinion about service/environment/ownership boundaries or
  conformance.
- **Resource labels, naming conventions, Terraform/IaC, and the project/folder
  hierarchy** — ad-hoc, partial encodings of intent, each lossy on a different
  axis and frequently in disagreement with one another.

There is, in short, no single place where the *meaning* of the estate is
recorded, compared against reality, or tracked over time.

## Pain Points

- **Meaning is implicit and scattered.** Intent lives in the owner's head and in
  inconsistent artifacts; nothing reconciles them.
- **No opinion, no standard.** Nothing states what "good" looks like or measures
  the estate against it.
- **No history or diffing.** The console shows the present; there is no record of
  how the estate or its conformance changed over time.
- **Disagreeing projections.** Labels, Terraform, and hierarchy routinely
  conflict, and nothing surfaces or resolves the conflict.

## Previous Attempts

None. This is a greenfield project. Prior art that informs it (rather than prior
attempts at it) includes Kubernetes controllers and GitOps (reconciliation
loops), `terraform plan` (desired-vs-observed diffing), and k9s (TUI navigation
over a resource estate).
