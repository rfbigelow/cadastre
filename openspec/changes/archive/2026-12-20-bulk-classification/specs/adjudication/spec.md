## ADDED Requirements

### Requirement: Parcels are classified in batches

A batch classification command SHALL take a parcel selection, one registered
fact (membership, environment, or title), and one value. It SHALL record one
classify decision per selected parcel, of the same kind and content as the
single-parcel assign, set-environment, or set-title command would record. The
decision schema SHALL be unchanged, and the command SHALL record no selector.
(S2.24, S2.1, S2.10, S2.14, E6.4.)

#### Scenario: Assigning every route at once

- **WHEN** `payments` is declared and a batch assigns the parcels whose asset
  type is `compute.googleapis.com/Route` (three of five parcels) to `payments`
- **THEN** the decision log grows by exactly three classify decisions, each
  with one route as subject, fact membership, and value `payments`, and the
  register holds each route's membership as `payments` with provenance
  adjudicated

#### Scenario: Setting title and environment in a batch

- **WHEN** a batch sets title deliberately-mine on two parcels, and another
  batch sets environment `experiment` on the same two parcels
- **THEN** the log grows by four classify decisions, and the parcel query
  reports both parcels with title deliberately-mine and environment
  `experiment`

#### Scenario: Batch decisions replay like single decisions

- **WHEN** the decisions a batch recorded are replayed through reconciliation
  together with the same observations
- **THEN** the register equals the one produced by recording the same
  classifications one at a time with the single-parcel commands

### Requirement: A batch selection is resolved at command time

A batch SHALL classify exactly the existing parcels that its selection matches
when the command runs: the explicitly named parcels together with every
parcel the selection's filter matches, each once. A parcel first observed
after the command SHALL NOT be classified by it and SHALL land in the commons
as any new parcel does. (S2.24, S2.1, S2.2.)

#### Scenario: A later parcel is not classified

- **WHEN** a batch assigns every `compute.googleapis.com/Route` to `payments`,
  and a later survey observes a new route
- **THEN** the new route is in the commons with title orphan and no decision
  names it

#### Scenario: Named parcels and filter matches are combined

- **WHEN** a batch names one subnetwork explicitly and filters by asset type
  `compute.googleapis.com/Route`, with two routes existing
- **THEN** exactly three decisions are recorded: one for the subnetwork and
  one for each route

#### Scenario: A parcel selected twice is classified once

- **WHEN** a batch names a route explicitly and also filters by asset type
  `compute.googleapis.com/Route`
- **THEN** exactly one decision is recorded for that route

### Requirement: A batch is validated in full and recorded all or nothing

A batch SHALL be checked before anything is appended, with the same checks as
the single-parcel commands: the value is valid for the fact, an assigned estate
is the commons or declared, a filter's estate is the commons or declared, and
every named parcel exists. If any check fails, or the decision log fails to
append, the command SHALL be rejected and the decision log SHALL be identical to
its state before the command. (S2.14, S2.24, E6.2, E6.3.)

#### Scenario: Assignment to an undeclared estate rejects the whole batch

- **WHEN** a batch selecting three existing parcels assigns them to an estate
  that has not been declared
- **THEN** the command returns the error that the estate is not declared and
  the decision log is unchanged

#### Scenario: One unknown parcel rejects the whole batch

- **WHEN** a batch names two existing parcels and one identity that is not
  among the currently existing parcels
- **THEN** the command returns the unknown-parcel error and the decision log is
  unchanged

#### Scenario: Invalid values reject the whole batch

- **WHEN** a batch sets an invalid title, or an empty environment, on existing
  parcels
- **THEN** the command is rejected with the same error the single-parcel
  command returns and the decision log is unchanged

#### Scenario: Only the classification facts are accepted

- **WHEN** a batch names a fact other than membership, environment, or title
- **THEN** the command is rejected and the decision log is unchanged

#### Scenario: A failed append leaves no partial batch

- **WHEN** a valid batch of three parcels is run against a decision log whose
  batch append fails
- **THEN** the command returns an error and no decision of the batch is in the
  log

### Requirement: An empty selection is rejected

A batch whose selection matches no existing parcel SHALL be rejected with an
error stating that the selection matches no parcel, and SHALL record nothing.
A selection with neither named parcels nor filter criteria SHALL be treated as
empty, never as every parcel. (S2.24, S2.14.)

#### Scenario: Filter that matches nothing

- **WHEN** a batch filters by asset type `sqladmin.googleapis.com/Instance` and
  no such parcel exists
- **THEN** the command returns the empty-selection error and the decision log
  is unchanged

#### Scenario: Selection with no criteria

- **WHEN** a batch names no parcel and sets no filter criterion
- **THEN** the command returns the empty-selection error and the decision log
  is unchanged

### Requirement: Parcels already recorded with the value are skipped

A selected parcel SHALL be skipped, with no decision recorded for it, when the
register already holds an adjudicated record for that parcel and fact with the
batch's value. A parcel whose value is only induced, inherited from its estate,
or a default SHALL NOT be skipped. A batch whose selected parcels are all
skipped SHALL succeed, record nothing, and report every parcel as skipped.
(S2.14, S2.10, E6.3, E6.6.)

#### Scenario: Adjudicated match is skipped

- **WHEN** one of three selected parcels was already assigned to `payments` by
  an earlier decision and a batch assigns all three to `payments`
- **THEN** exactly two decisions are recorded, and the command reports the
  already-assigned parcel as skipped

#### Scenario: Induced membership is pinned, not skipped

- **WHEN** `payments` is declared, a parcel's membership in `payments` is
  induced from its label `estate=payments`, and a batch assigns it to
  `payments`
- **THEN** one decision is recorded for it and its membership record's
  provenance becomes adjudicated

#### Scenario: Inherited environment is recorded as an override

- **WHEN** a member of `payments`, whose environment is `prod`, has no
  environment of its own and a batch sets its environment to `prod`
- **THEN** one decision is recorded for it and the parcel holds its own
  environment record `prod`

#### Scenario: Default title is recorded

- **WHEN** a parcel with no title record (title orphan by default) is selected
  by a batch setting title orphan
- **THEN** one decision is recorded for it

#### Scenario: Re-running a batch records nothing

- **WHEN** a batch assigning three parcels, named explicitly or selected by
  asset type, to `payments` succeeds and the same batch is run again
- **THEN** the second run succeeds, records no decision, and reports all three
  parcels as skipped

### Requirement: A batch is recorded in identity order with one decision time

The decisions of one batch SHALL be appended in ascending order of parcel
identity, so their sequences increase in that order. All of them SHALL carry
the same decision time, read once from the clock. (S2.14, S2.20, E6.4.)

#### Scenario: Sequence follows parcel identity

- **WHEN** a batch names parcels `.../routes/c`, `.../routes/a`, and
  `.../routes/b` in that order
- **THEN** the recorded decisions' sequences increase in the order
  `.../routes/a`, `.../routes/b`, `.../routes/c`, and all three carry the same
  decision time

### Requirement: A batch can be planned without recording

A plan query SHALL take the same selection, fact, and value as the batch
command. It SHALL apply the same checks and rejections and return the parcels
the batch would record and those it would skip, without appending anything.
(S2.14, S2.24.)

#### Scenario: Plan matches the command

- **WHEN** a batch is planned and then run, with no other command or survey in
  between
- **THEN** the plan's parcels to record are exactly the subjects of the
  recorded decisions, in the same order, and its skipped parcels are exactly
  those the command reports skipped

#### Scenario: Planning records nothing

- **WHEN** a valid batch is planned
- **THEN** the decision log is unchanged

#### Scenario: Planning an invalid batch is rejected

- **WHEN** a batch assigning to an undeclared estate is planned
- **THEN** the plan query returns the error that the estate is not declared
