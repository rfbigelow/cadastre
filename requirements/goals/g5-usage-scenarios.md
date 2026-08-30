# G5: High-Level Usage Scenarios

## G5.1: Periodic survey

**Actor:** Owner-operator (via a scheduled job)

**Goal:** Keep cadastre's picture of the estate reasonably current.

**Steps:**

1. On a schedule, cadastre reads the GCP estate.
2. It records what it observed, and what it covered, as of that moment.
3. It recomputes its view of services, environments, ownership, drift, and
   conformance.
4. The results are available the next time the owner looks, with a clear
   indication of how fresh they are.

## G5.2: Review the estate

**Actor:** Owner-operator

**Goal:** Understand what is running, organized by the owner's own concepts.

**Steps:**

1. The owner opens cadastre.
2. They browse their services (estates), each with its environment, ownership,
   and member resources.
3. They drill into a service to see its resources and its conformance status.

## G5.3: Review and adjudicate drift

**Actor:** Owner-operator

**Goal:** Resolve disagreements between the model and reality.

**Steps:**

1. The owner views the current findings.
2. For each finding, they see what the model says, what reality says, and why
   they differ.
3. They decide per finding: accept reality (the model is updated), accept the
   model (reality is flagged as needing correction), or waive it (acknowledged
   exception).
4. Their decisions are remembered and are not raised again unless the underlying
   facts change.

## G5.4: Classify an unassigned resource

**Actor:** Owner-operator

**Goal:** Bring an orphaned or auto-created resource into the model.

**Steps:**

1. The owner sees a resource currently in the default "commons" with unclear
   ownership.
2. They assign it to a service and/or set its title (deliberately-mine,
   auto-created, or to be removed).
3. Cadastre records the determination as adjudicated, and defends it on future
   surveys.

## G5.5: Track alignment over time

**Actor:** Owner-operator

**Goal:** See whether the estate is converging toward the model.

**Steps:**

1. The owner asks for the current coverage and conformance scores.
2. They compare against earlier surveys to see the trend.
3. They see waived items as a distinct category, not folded into the score.
