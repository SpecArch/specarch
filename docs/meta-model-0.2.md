# Meta-model 0.2

Meta-model 0.2 adds what extracting real systems and the first requests for
generated screens found missing:

- permissions that one holder must never have together
- approval workflows
- pages that are not about an entity, and the page elements that every
  back-office screen uses
- records that are passed but not stored
- a few smaller keywords

It ends with the one change that can break a file written for 0.1: a derived
case that no test covers becomes an error. The steps below build it in
order, each with what done looks like. `docs/roadmap.md`, section 5, keeps
the list of candidates. This file is the plan for the ones taken.

## What makes it 0.2

A keyword added to the meta-model has always been an addition that no
existing file breaks on. The meta-model stayed at 0.1 through views, jobs,
guards, sessions and the UI keywords. 0.2 follows the same rule. Every new
keyword in steps 1 to 10 is an addition to the one design schema, valid in a
file that says `specarch: "0.1"`. The version moves only with step 11, the
rule that turns a missing test into an error. That rule is the one that
makes a valid 0.1 file invalid (ADR-055).

The bump comes last so that the specifications in this repository are
migrated once. They are both examples and the trees that `specarch extract`
writes. They are migrated after every new keyword has brought its derived
cases, not once per step.

## The boundary with the UI generators

0.2 owns what a specification can say about a page: the keywords, the
validator's rules, the derived cases and what the technical specification
draws. A UI generator owns how a stack draws it. The web or iPhone generator
may need a page element that the design has no word for yet. That element is
a 0.2 step. Its rendering is the generator's step, which waits on the 0.2
step that gives it the word.

## Taken in 0.2

### Separation of duties

Sets of permissions that one holder must never have together, after the
static separation of duty of the ANSI RBAC standard (INCITS 359). The
standard states it as a set and a cardinality: no one holds that many of the
set at once.

    separationOfDuties:
      lend-and-write-off:
        description: Whoever lends a copy must not be able to write the loss off.
        permissions: [loans.create, loans.writeoff]
        cardinality: 2

`cardinality` is the number of the set's permissions one holder may not
reach, at least 2 and 2 when left out. The validator checks that every
permission named is declared and is not `public`, and that no role grants
`cardinality` or more of the set (`separation_of_duties`).

The validator cannot see one person who holds two roles that each grant part
of a set. Which person holds which role is data, not design. The technical
specification lists, for every set, the combinations of roles that together
reach its cardinality. It lists them as roles that one person must never
get. So the rule is written where a role assignment is reviewed. A
workflow's approval step (below) uses the same sets. The trigger's
permission and the approval's permission may be in one set. Then no role may
grant both.

### Workflows

A workflow is a request that finishes later, after people approve it, as its
own object. It is named `workflows`, because `flows` already names a
person's navigation across pages (ADR-034). The steps take their meaning
from BPMN 2.0, a subset of it:

- an approval step is a user task with its potential owners
- an operation step is a service task
- a deadline is a timer on the user task
- the steps run in order, and an approval's refusal ends the request

    workflows:
      fee-waiver:
        description: A late fee above the desk's limit is waived only after a second person approves.
        trigger: requestFeeWaiver
        subject: FeeWaiverRequest
        steps:
          - name: approve
            kind: approval
            approvers: [desk-supervisor]
            permission: fees.approve
            deadline: P3D
            onDeadline: refuse
          - name: waive
            kind: operation
            operation: waiveFee
        satisfies: [LIB-8]

- `trigger` is the operation that starts it. Its request body is the
  workflow's form, so there is no second schema for it. It must answer 202:
  the request is accepted and pending, not done.
- `subject` is the entity that holds the request while it waits. So a page
  can show where it is, and an approver's list can read it.
- An approval step names the roles that may approve and the permission it
  checks, which each of those roles grants. It names its deadline as an ISO
  8601 duration that is never zero, and what the deadline does. `refuse`
  ends the request. `escalate` names a later approval step.
- An operation step names an operation the system calls once every
  approval before it has passed.
- The person who made the request never approves it: the four-eyes rule
  is part of every approval step and has no switch. It is checked when the
  workflow runs, and the derived case `requester approves own request` is
  critical whatever the requirement's harm.

The validator checks these (`workflow`):

- the trigger exists and declares a 202 response
- the subject is an entity
- every role and permission is declared
- each approval's roles grant its permission
- the trigger's permission is not the approval's
- no role grants both when a separation-of-duties set holds the pair
- every operation step names an operation
- an escalation names a later approval
- the step names are unique

The derived cases are:

- the approved path (golden)
- a refusal at each approval
- each deadline passing
- the requester approving their own request
- someone without the approval's permission approving

The technical specification draws each workflow as a Mermaid flowchart of
its steps, with the deadline on the edge it takes. `specarch generate bpmn`
writes it as a BPMN 2.0 file with its diagram, which `extract workflows`
reads back.

The subset leaves out parallel approvals, a number of approvals out of a
pool, and loops, until a real workflow asks for one. A workflow that needs
one is written with a question.

### Pages that are not about an entity

A task page submits to an operation without loading a record: sign-in, a
second factor, a password reset, a confirmation of an e-mail address.

    sign-in:
      kind: task
      title: Sign in
      route: /sign-in
      permission: public
      submit: signIn
      fields: [email, password]
      onSubmitted:
        "200": { navigate: home }
        "202": { navigate: second-factor, with: { challengeId: challengeId } }

A task page has no `entity` and no `source`. Its fields are properties of
the submit operation's request body. Every property that the body requires
is one of them, since the request could not succeed otherwise. The key of
`onSubmitted` is the response status that the page acts on. Each key is a
status that the operation declares. `with` maps the target's route
parameters to properties
of that response's body (`page`, `flow`). The body's schema gives the
validation shown to the person. So a password rule is written once, in the
operation, and the screen shows the rule that the server applies. There is
one derived case per declared answer: golden for a success, and red for each
problem type. The session's expiry does not apply to a public page.

### Page elements

The elements every back-office screen uses and the design cannot say yet:

- a lookup field: a field that holds the key of another entity's record
  through a relation. It is picked from a list read from a list operation.
  It has the fields of the record it shows and the fields of the form that
  it fills from the chosen record;
- a row action available only in some states: `when`, an expression over
  the row in the expression subset, such as `status == "active"`;
- a confirmation that asks for a reason, sent with the request as a named
  property of its body;
- a field read-only or hidden by mode (create, edit, view) or by an
  expression over the record;
- a check across a form's fields, an expression over them with its
  message, and a field entered twice to confirm it and never sent;
- child rows: a form edits the records of a relation inline. It has the
  fields of each row, a maximum number of rows, and whether loaded rows are
  locked so that only new ones change.

Each has its validator rule: the relation, list operation, fields and
expressions resolve and type-check. Each has its derived cases. They cover a
lookup that finds nothing and an action offered in a state that its `when`
excludes. They cover a missing reason, a violated cross-field check and one
row over the maximum.
Each has its place in the technical specification's table per page.

### Maker-checker on a page

The submit operation of a form or task page may be a workflow's trigger. The
page then acts on the 202 answer. `onSubmitted` for it says where the page
leads and what it says ("Sent for approval."). The page gains the state
`pending`. A list page may name the workflow and approval step that it is
the inbox of. Its source lists the workflow's subject, and its permission
must be the step's permission. A workflow may name the channel message that
it publishes when it finishes. So a page that waits on it knows how the end
is announced. Derived cases: the pending message is shown, and the inbox
lists nothing to someone without the step's permission.

### Rows in a view

A form that loads a record and edits the rows of its one-to-many relation
needs the record's answer to carry those rows. A view could only add fields
read through relations to one record, and counts. A view property `rows`
names a one-to-many relation of the view's entity. The view carries that
relation's records as a list of its target, without the softly deleted ones.
`MemberWithLoans` is a member with `loans: { rows: loans }`, and the read
that loads the lending form answers it. A many-to-many relation's rows are
records of its join entity, carried through the entity's one-to-many
relation to it. A list holds one row per record, so a view with rows is
never a list's subject.

### Value objects

Data may be passed around but not stored and have no identity. Examples are
a diagnostic, a request summary and a token's claims as a body. It was
written as an entity with a made-up key. `schemas` holds a named object
schema with no key and no table, taken with its name from OpenAPI's
`components.schemas`. A request body, a response, a message or another
schema may refer to it. An entity may not relate to it, and the SQL
generator writes no table for it. An entity's field may hold one, in columns
of the entity's row or as one JSON value (ADR-063). `extract openapi` then
writes a component schema with no key as one, instead of an entity with a
question about its key. It writes an entity's property that refers to one as
a reference to it. `specarch merge` reads a field's columns, or a JSON
column, back as the field (ADR-077).

### Smaller keywords

- A unique constraint that holds only where a condition holds: `where`, an
  expression over the entity's fields, as a partial unique index. `generate
  sql` writes it on engines that have one (PostgreSQL, SQL Server) and
  refuses on those that have not, rather than dropping it.
- An operation, page or command served only when a setting is on:
  `enabledBy`, naming a boolean setting of `configuration`. The derived case
  `disabled by <setting>` checks that it is refused with the setting off.
- A requirement's target release: `release`, a version that a release record
  exists for or plans. So a split into a first and a later release is
  written in the requirement, and the test plan can group by it.
- A question's `certainty`, `certain` or `suspected`, on a question that a
  reader asks about code it checked against the specification (ADR-144). So
  a fault is told from a suspicion without reading the sentence. The
  implementation file, for its part, gains the handler record under a
  mapping. The record says what an operation's handler does, step by step,
  with its source.

### A name on the wire

A property's name must be camelCase. So an API whose wire names are
snake_case cannot be specified without renaming its contract. One rule per
specification says it: `info.wireNames: snake_case`. It applies to every
property of every body, parameter and message. The validator refuses two
properties that map to one wire name. It is one rule and not a name per
property, because an API names its properties one way throughout. A name per
property would be a second way to say the same thing on every field.

### A schema per fragment file

The tree's files each hold one stage's sections. An editor that validates
one file against the whole-specification schema reports as missing what the
other files hold. A script writes a schema per stage from the one design
schema, and CI checks that it is current. So each fragment's `$schema` line
has something to point at, without a second definition to maintain by hand.

### Middlewares

`middlewares` declares once each step that a request passes before an
operation's handler, with what it checks or does and its refusals. An
operation lists the ones it runs, in order. One that runs twice is named
twice (ADR-131). It is the design half of a chain that a framework binds.
The function that each one is goes in the implementation file
(`bindings.http.middlewares`). The readers write it from a dxlib service's
registrations and from the document that dxlib emits.

## Left out of 0.2

| Candidate | Why it waits |
|---|---|
| `guard` | Built. The only open point, a postcondition, is checked by the guarded operational scripts after the change (`docs/generators.md`), so it is the scripts generator's work, which no longer waits on the meta-model. |
| row-level permissions, gates by client identity or a signed header, token formats | Each needs the caller as something an expression can name: who is asking, through which client, with which claims. They are designed together in `docs/meta-model-0.3.md`, around that one concept. The four-eyes rule of a workflow needs no expression, so it does not wait. |
| golden tests of a designed but unbuilt command | Already settled: each extract step brings its own golden tests, `extract-not-offered` covers the sources not read yet, and `spec/` validates with no warning. |
| a fixed expression grammar | The expression subset is fixed by its table in `docs/conventions.md` and by the conformance cases both builds pass. A grammar written beside them would be a second definition to keep equal, and the conformance suite is the one both builds are held to. |
| interfaces beyond HTTP, messaging and the command line | No project being specified uses gRPC, file exchange or a serial protocol. The menu-bar application on the roadmap will show what a menu-bar interface needs when it is extracted. |
| sets and lists in the expression language | No rule asks for one yet. Separation of duties is a validator check, not a formula. |
| configuration as a first-class concept | Settings are built (`configuration`); what was missing, an element served only behind a setting, is `enabledBy` above. Seed data per profile waits for the permissions reader to show how seeds are read. |
| data held in a cache with an expiry, and tables kept but unused | Where data is held is an implementation choice; an unused table is a mapping marked `ownedBy` or a question. |
| more than one deliverable per specification | Which repository builds an element belongs to the implementation files; it waits for a second front end to be specified. |

## Building 0.2

Each step is one item, built spec first. It is built in both validator
builds where the validator changes, with conformance cases, the techspec
regenerated and a history entry. Steps 1 to 10 are additions to the 0.1
schema.

1. Separation of duties. Add `separationOfDuties` to the design schema and
   the rule `separation_of_duties` to both builds. Add the techspec's table
   of sets with the role combinations that reach each. Give the
   library-lending example a write-off permission and one set. Done when the
   example validates with its set (golden) and the techspec lists the set.
   Both builds must refuse each of these with the same output (red):

- a role that grants two permissions of a set
- a set that names an undeclared permission
- a set that names `public`
- a cardinality below 2
2. Task pages. Add `kind: task` and `onSubmitted` keyed by status. Extend
   the `page` and `flow` rules in both builds, with derived cases per
   answer. Give the library-lending example a sign-in page. Done when both
   of these hold:

- Both builds refuse a task page that names an entity, leaves out a required
  body property, or keys `onSubmitted` by an undeclared status (red).
- The example's sign-in page validates with its derived cases (golden), and
  the techspec draws it in the screen flow.

Item 052's task-form pages build on this step.
3. Workflows. Add `workflows`, the rule `workflow` in both builds, the
   derived cases and the techspec's flowchart. Give the library-lending
   example the fee waiver. Done when all of these hold:

- Each check listed under Workflows has a red case with the same output in
  both builds.
- The fee waiver validates (golden).
- `specarch derive` writes its five derived cases.
- The techspec draws it.

Item 052's maker-checker waits on this step and step 4.
4. Maker-checker on a page. Add the 202 answer on a form or task page and
   the state `pending`. Add the inbox list and a workflow's completion
   message. Both
   builds refuse a page that submits to a trigger with no event for 202
   (red). They also refuse an inbox whose permission is not its step's. Done
   when the example's fee waiver has a request page and an inbox (golden).
5. Page elements. Add lookup fields and `when` on row actions. Add a
   confirmation with a reason and a field's mode and condition. Add checks
   across a form's fields. Done when all of these hold:

- Each has a red case for what does not resolve or type-check, with the same
  output in both builds.
- The library-lending loan form picks its member and book by lookup.
- The members list offers Deactivate only to an active member.
- The derived cases are written.

Item 052's lookup, row-action, confirmation and cross-field steps build on
this step.
6. Child rows. Done when a form with child rows of a relation, a maximum and
   locked loaded rows validates (golden). Both builds refuse a child row
   over an entity that the relation does not reach (red). The derived case
   for one row over the maximum is written. Item 052's child-row step builds
   on this step.
7. Value objects. Add `schemas`, and make `extract openapi` write a
   component with no key as one. Done when all of these hold:

- A body and a message that refer to a schema validate.
- An entity that relates to one is refused (red).
- `generate sql` writes nothing for it.
- The lending desk's OpenAPI tree, with a component given no key, writes a
  schema and asks no key question.
8. The smaller keywords. Add `where` on a unique constraint, `enabledBy` and
   a requirement's `release`. Done when each has its red case in both builds
   and the test plan groups the requirements by release. `generate sql`
   writes the partial unique index in PostgreSQL and SQL Server, and refuses
   it in Oracle and MariaDB.
9. Built. A name on the wire, `info.wireNames: snake_case` (ADR-062). Each
   build has one mapping, applied by the validator, `extract openapi`,
   `merge` and `generate openapi`. Both builds refuse two properties of one
   object that map to one wire name, as `wire_name`. The lending desk's
   OpenAPI document names its properties in snake_case and extracts with no
   line about a name. Its tree and the merged specification carry the rule.
   `generate openapi` on the lending desk writes the document's names back.
   CI checks both.
10. A schema per fragment file. A script writes it from the design schema,
    and a CI check makes sure that it is current. Done when both of these
    hold:

- Every fragment in `spec/` and both examples validates in an editor against
  its stage's schema.
- CI fails when the design schema changes without the fragments' schemas.
11. Built. Meta-model 0.2. The design schema becomes `specarch-design-0.2`,
    and `specarch` accepts `"0.1"` and `"0.2"`. In a 0.2 file a derived case
    that no test covers is an error. The exception is a subject that an open
    must or should question holds up. It stays a warning. The reason is that
    `specarch derive` does not write its test either. In a 0.1 file it stays
    a warning. A 0.1 file also gets one warning that 0.1 is read until 1.0.
    `specarch extract` and `merge` write 0.2 trees and run the derivation
    into them. So their output carries the tests that derive writes. Move
    `spec/`, both examples and the lending desk's extraction script to 0.2.
    Done when all of these hold:

- Both builds refuse a 0.2 file that is missing a test, and warn for the
  same file as 0.1, with the same output.
- Every tree in the repository validates as 0.2 with no errors.
- The extract script's output is still byte-identical on two runs.
12. Built. The workflows reader, extract step 11.
    `specarch extract workflows` reads BPMN 2.0 XML with the standard
    library. It writes the user tasks, service tasks and timers of the
    subset as `workflows`. It writes anything outside the subset as a line
    and a question. It needs step 3 and extract step
    10. Done when a BPMN file added to the lending desk gives one workflow, validated and byte-identical. The file has one approval, a deadline and a service task. Merge joins its trigger to the router's operation. The file names an operation without declaring it. So the reader leaves the key out with a must question whose `names` carries the name. Merge writes it at the key once a tree declares it.
13. Built. Rows in a view (ADR-070). `rows` stands beside `path` and
    `count`. Both builds have two rules. The rule `view` covers a relation
    that is missing or not one-to-many. The rule `list_of` covers a list
    over a view with rows. `generate openapi` writes the rows as an array of
    the target's schema. `generate sql` writes no column for them, and no
    SQL view for a view that adds only rows. Done when the cases
    `validate-views` and `validate-views-valid` show both and the library's
    `getMember` answers `MemberWithLoans`. UI step 5 builds on this step.

## How 0.2 meets the extract steps

- Extract 8, permissions: unchanged; a separation-of-duties set is design
  and is not read from seeds. Once step 1 lands, a seed that grants one
  role two permissions of a set is a validator error on the merged tree.
- Extract 9, pages. A page folder whose schema submits to an operation
  without loading a record is written as a question until step 2 lands. Step
  2's item then lets the reader write it as a task page, if extract 9 is in
  by then.
- Extract 10, the lending desk end to end: runs on 0.1; step 11 migrates
  its script and output.
- The workflows reader, which `docs/extraction.md` leaves out, is step 12,
  after step 3 and extract 10.
