# reconciliation Specification

## Purpose

The pure reconciliation engine: a deterministic function from ground truth
(observations, decisions) and rules to the register and findings, with
conformance and pinned-record classification drift detection.

## Requirements

### Requirement: Reconciliation is a pure, deterministic function

Reconciliation SHALL compute the register and findings from exactly: the
currently valid observations with their coverage, the decision log, and the
rule set. It SHALL have no side effects, SHALL read nothing else, and SHALL
produce identical output for identical input regardless of the order in which
observations are supplied. Decisions SHALL be applied in decision order. (S2.3,
E6.4, S6.1.)

#### Scenario: Same inputs, same outputs

- **WHEN** reconciliation runs twice over the same observations, decisions, and
  rules, with observations supplied in a different order
- **THEN** the two registers and the two finding sets are identical

#### Scenario: Continuous computation equals replay

- **WHEN** the same sequence of surveys and decisions is reconciled after every
  step, and separately reconciled once from the accumulated ground truth
- **THEN** the final register and findings are identical in both runs

### Requirement: Projections are computed on read from ground truth

Every query that answers from the register or findings SHALL obtain them by
reconciling the current ground truth; no command SHALL store a register value
or a finding. (S2.3, S2.14, E6.4; materialized projection storage, S2.21, is a
later cache over this behavior.)

#### Scenario: A decision is visible on the next query

- **WHEN** the owner assigns a parcel in the commons to the declared estate
  `payments` and immediately queries findings, with no survey or other
  command in between
- **THEN** the findings query returns no `parcel-assigned` finding for that
  parcel

### Requirement: Conformance drift is detected per rule and subject

For every rule and every subject the rule applies to, reconciliation SHALL
evaluate the rule and SHALL raise one conformance finding per `fail` result,
with subject = the evaluated subject, fact = the rule's name, register claim =
the rule's expectation, and observed claim = what was found. `pass`,
`not-applicable`, `waived`, and `unknown` SHALL raise no finding. (S2.4, S2.8,
S2.9.)

#### Scenario: Failing rule raises a finding

- **WHEN** a parcel in the commons is reconciled under the starter rule that
  every parcel is assigned
- **THEN** exactly one conformance finding exists for (that parcel, that rule)

#### Scenario: Passing rule raises nothing

- **WHEN** a parcel assigned to a declared estate is reconciled under the same
  rule
- **THEN** no conformance finding exists for (that parcel, that rule)

#### Scenario: First reconciliation of an unlabeled estate

- **WHEN** an estate with no labels and no decisions is reconciled after a
  complete survey, under the starter rules
- **THEN** every parcel has exactly two findings, both conformance findings,
  one for `parcel-assigned` and one for `environment-set`, all open, and no
  other finding exists

### Requirement: Classification drift is detected on pinned records

For every adjudicated record whose induced value differs, reconciliation SHALL
raise one classification-drift finding with subject and fact of the record,
register claim = the adjudicated value, observed claim = the induced value.
Records with no induced value or with an agreeing induced value SHALL raise
none. (S2.5 pinned-record case, E6.6, S6.4; the `stale` case is deferred.)

#### Scenario: Pin versus label

- **WHEN** `payments` and `billing` are declared, a parcel's membership is
  adjudicated to `payments`, and the parcel carries label `estate=billing`
- **THEN** exactly one classification-drift finding exists for (parcel,
  membership), with register claim `payments` and observed claim `billing`

#### Scenario: Environment pin versus label

- **WHEN** a parcel's environment is adjudicated to `prod` and the parcel
  carries label `environment=dev`
- **THEN** exactly one classification-drift finding exists for (parcel,
  environment), with register claim `prod` and observed claim `dev`

#### Scenario: Pin with no induction

- **WHEN** membership is adjudicated and the parcel carries no `estate` label,
  or an `estate` label naming an undeclared estate
- **THEN** no classification-drift finding exists for (parcel, membership)

### Requirement: Resolving one finding may surface another

Findings SHALL be recomputed in full on every reconciliation; a decision that
changes the register SHALL cause any newly failing rule to raise its own
finding on the next reconciliation, and any no-longer-failing rule's finding
to disappear. (S2.9 iterative convergence, S4.2.)

#### Scenario: Assignment resolves one finding and exposes another

- **WHEN** a parcel with findings for the assignment rule and the environment
  rule is assigned to an estate whose environment is unset
- **THEN** on the next reconciliation the assignment finding is gone and the
  environment finding remains with the same identity

#### Scenario: Setting the estate environment clears the remaining finding

- **WHEN** a parcel with no environment of its own is the only member of a
  declared estate whose environment is unset, and the estate's environment is
  then set to `prod`
- **THEN** on the next reconciliation the parcel's `environment-set` finding
  is gone and the parcel has no conformance finding under the starter rules
