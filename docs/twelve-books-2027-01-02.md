# The twelve books of a project

A project hands its readers a set of books. `specarch document books`
writes eight of them (ADR-278). Four are the books of ADR-248, which this
document names the four books of today. Four are the books of phase 1
(section 13). This document designs the complete set of twelve. It
says what each book holds and where each chapter comes from in the
meta-model. It gives each addition with an example. It also designs the
three versions of the technical specification, the types of a named
implementation standard, and what moves between books. It changes no code,
schema or generator. ADR-277 records the design as proposed.

In short:

- The set has twelve books, in the order of the life cycle. Six books need
  no new document. Two books get one new document beside the documents
  that they have: the technical specification and the project records.
  Four books are written from a new document: the project plan, the
  functional specification, the technical implementation specification,
  and security and privacy.
- There is one technical specification with three versions. Version 0 is
  the functional specification: what the system does. Version 1 is the
  technical specification as designed. Version 2 is the technical
  specification as built, and it agrees with the code.
- `specarch approve --baseline functional|designed|built` records each
  version. A baseline is read again from its git commit.
- A function is an accepted functional requirement. The functional
  specification and the technical specification show the same functions,
  in the same order, with the same IDs.
- The design keeps the neutral types. A named implementation standard
  gives each type a name and a translation. The functional specification
  prints the name, and the technical specification prints the translation.
- The additions are small, and section 14 lists each of them. A
  specification gets six keys. The records get two kinds, and the approval
  record gets three keys. An implementation file gets one key. An idiom
  file gets one concern, one key and two matchers of a type row. The
  commands get two options of `approve`, two options of `diff` and six
  document targets.
- Every new rule is a warning in the problems file. A specification that
  uses none of the new parts gets no new problem: section 14 names the
  part that starts each rule. The books of such a specification change,
  and section 9 says how.

The owner took the nine choices of section 12 on 2027-01-02.

## 1. The set

| No. | Book (the base name of its file) | Its readers | The documents it is made of | State |
|---|---|---|---|---|
| 1 | `project-plan` | The project manager, the owner | `plan`, `risks` | The document `plan` is an addition |
| 2 | `business-requirements` | The people who pay and decide | `brd` | Exists |
| 3 | `requirements-specification` | The analyst, the customer | `requirements`, `traceability` | Exists |
| 4 | `functional-specification` | The users, the analyst, the customer | `functional` | An addition; it is version 0 of the technical specification |
| 5 | `technical-specification` | The people who build the system | `techspec`, `differences` | Exists; it gets its versions, a chapter Functions and the difference report |
| 6 | `technical-implementation-specification` | The programmers of one stack | `implementation` | An addition; it is written from the implementation files |
| 7 | `security-and-privacy` | The security officer, the auditor | `security` | An addition |
| 8 | `test-document` | The testers | `testplan`, `testruns`, `traceability` | Exists; the test runs are added to it |
| 9 | `installation-and-release` | The people who install a release | `deployment`, `commissioning`, `handover`, `releases` | Made from documents that exist |
| 10 | `operations-guide` | The people who run the live system | `operations` | Made from a document that exists |
| 11 | `user-manual` | The users | `manual` | Made from a document that exists |
| 12 | `project-records` | The project manager, the auditor | `progress`, `changes`, `communications`, `timeline`, `questions`, `comparison`, `closing` | Made from documents that exist; the document `closing` is an addition |

The rules of ADR-248 and ADR-249 hold for each book. A book is made from
the Markdown of its documents. It has front matter, a table of contents and
a list of its problems and gaps. It is written as `pdf` or `docx`, in
English or Indonesian.

The six new document targets are `plan`, `functional`, `implementation`,
`security`, `differences` and `closing`. Each can be written alone as
Markdown, Word or PDF, like each other document.

A chapter of a new document with no data says so, and it names the key or
the record that fills it. The documents that exist keep their rule of
today (section 3), and the four books of today are always written. One
of the eight other books is not written when each of its chapters has no
data. The run then names the book, the reason and the first key to fill.
Thus a small tool does not get twelve books of empty chapters, and no
book is left out silently.

## 2. The project plan

The document is `plan`. Most of its data are records beside the
specification, because a plan has dates and names of people that change
often (ADR-242 gives this reason for the work packages).

| Chapter | Its source today | Addition |
|---|---|---|
| 1. Scope | `problem`, `goals`, `outOfScope`; the requirements of each release, from `release` of a requirement | None |
| 2. Milestones | The release records with status `planned` and their dates; the cycle records of a scrum project; the gate sign-offs of a waterfall project | The record kind `milestone` |
| 3. Work packages and their order | The work-package records: `release`, `after`, `status`, `effort`, `assignedTo`, in the order of `specarch plan` | None |
| 4. Team and responsibilities | `stakeholders` with their `concerns`; `decidedBy` of each decision and open question; `ownedBy` of a requirement | The record kind `team` |
| 5. Way of work | `info.deliveryMode` with its cycles or gates, `principles` with their rules and checks, `info.writingStandard`, `info.profile` | None |
| 6. Communication | The channels of the communication records show the history only | `reports` of the `team` record |
| 7. Quality gates | What each baseline needs (section 5); the four gates of the waterfall; the ready and done checks of a work package; the `tasks` of each implementation file; the `checks` and `signoff` of commissioning; `info.scenarioCoverage` and `info.refusesOpenHighRisks` | None |
| 8. Risks | The document `risks` | None |

### 2.1 The milestone record

A milestone is a date that the project promises. A planned release is a
milestone already. The record is for a date that is no release, such as the
start of the acceptance test. It is kept in `records/milestones/`, named by
its ID.

    specarchRecord: "1.0.0"
    kind: milestone
    id: MS-2
    title: The acceptance test starts
    date: "2027-03-15"
    status: planned
    release: 1.2.0
    needs: [WP-3, WP-4]
    after: [MS-1]
    why: The staff of the customer are free for two weeks from this date.

`status` is `planned`, `reached`, `missed` or `withdrawn`. `reachedOn` is
the date on which it was reached. `needs` names the work packages that must
be done on that date. Three rules warn:

- `milestone_reference`: a release, a work package or a milestone that the
  record names does not exist.
- `milestone_late`: the date is in the past at the newest record beside the
  specification, and the status is `planned`. The rule reads no clock,
  because the same input must give the same problems.
- `milestone_order`: a milestone has a date before a milestone that it
  comes after.

### 2.2 The team record

A team record says who holds a role of the project, what the role does and
what it reports. It is kept in `records/team/`, named by the role.

    specarchRecord: "1.0.0"
    kind: team
    role: system-analyst
    members: [the analysis team]
    responsibilities:
      - Writes the requirements and the design.
      - Answers the open questions of the design stage.
    reports:
      - what: The progress document
        to: [product-owner]
        every: P1W
        channel: meeting

`role` and each entry of `to` are stakeholders of the specification.
`members` names people or a team, as `assignedTo` of a work package does.
`channel` takes the values of a communication record. A document for
everyone (`--audience external`) prints the role and leaves the members
out. One rule warns, `team_role`: a role or a reader that is no stakeholder.

## 3. The books that exist

Four books exist (ADR-248). Each keeps its chapters. The tables give each
chapter of today with its source. A chapter with no number is numbered in
the order in which it is written. Most chapters with nothing in the
specification are left out, and that rule of today stays for these books.

### 3.1 The business requirements

The book is the document `brd`. It follows the order of the business
requirements specification of ISO/IEC/IEEE 29148.

| Chapter | Its source |
|---|---|
| Purpose and scope | `info.description`, `info.owners` |
| Problem | `problem` |
| Goals | `goals` |
| Out of scope | `outOfScope` |
| Quality goals | `qualityGoals` |
| Stakeholders | `stakeholders`: `description`, `concerns` |
| Business needs | `needs`: `statement`, `stakeholders`, `goals`, `status`; the requirements that refine each need, from `needs` of a requirement |
| Business requirements | `requirements`: `statement`, `priority`, `status`, `needs`; the goals of each, through its needs |
| Constraints | `constraints`: `kind`, `statement` |
| Assumptions | `assumptions` |
| Glossary | `glossary` |
| Sources | Each entry of `sources` that the document cites |

### 3.2 The requirements specification

The book is the document `requirements`, then the document `traceability`.

| Chapter of `requirements` | Its source |
|---|---|
| Purpose and scope | `info.description`, `info.owners` |
| Stakeholders | `stakeholders`: `description`, `concerns` |
| Needs | `needs`; the requirements that refine each need |
| Requirements | `requirements`: each requirement with its `kind`, `priority`, `status`, `statement`, `verification`, `needs`, `harm` and `acceptance` |
| Scenarios | `scenarios`, by `topic` |
| Constraints | `constraints` |
| Assumptions | `assumptions` |
| Risks | `risks` |
| Glossary | `glossary` |
| Requirements kept elsewhere | Each entry of `sources` of kind `requirement-set` |
| Sources | Each entry of `sources` that the document cites |

| Chapter of `traceability` | Its source |
|---|---|
| Needs to requirements | `needs`; `needs` of a requirement |
| Requirements to design and verification | `requirements`; `satisfies` of each design element; `verifies` of each test, commissioning check and monitor |
| Requirements to scenarios | The steps of `scenarios` that name a requirement |
| Scenarios to requirements | `scenarios`: `topic`, and the requirements, operations and tests of the steps |
| Requirements held elsewhere | The requirements that another stakeholder fulfils: `ownedBy`, `fulfilledBy` |
| Gaps | Derived: a need that no requirement refines; a requirement with no acceptance criteria, with no design element, with no test, or of priority `must` with no scenario |

### 3.3 The test document

The book is the document `testplan`, then `testruns`, then `traceability`
(3.2). The document `testruns` exists, and it comes into this book. It is
the report of the tests.

| Chapter of `testplan` | Its source |
|---|---|
| Levels and how the tests run | `level` of each entry of `tests`; `testing` of each implementation file: the framework, the run command and the suites |
| Test cases | `tests`, by subject: `scenario`, `level`, `covers`, `verifies`, `given`, `when`, `then`, `notApplicable` |
| Requirements by release | `release` of a requirement; `verifies` of a test |
| Derived cases left out | Derived: each case that the design implies and that no test covers, with the reason |
| Sources | Each entry of `sources` that the document cites |

| Chapter of `testruns` | Its source |
|---|---|
| Test runs | The test-run records in `records/test-runs/` |
| Failures per element | The results of each run, through the subject of each test |
| Failures per requirement | The results of each run, through `verifies` of each test |
| Results that map to no test | The results that name no test of the specification |
| Results by run | Each result of each run; the defect records in `records/defects/` |

### 3.4 The technical specification

The book is the document `techspec`, then the document `differences`
(5.5). The chapters of `techspec` follow arc42 and keep its numbers. It
writes no chapter 4.

| Chapter of `techspec` | Its source |
|---|---|
| 1. Introduction and goals | `info.description`, `info.owners`, `problem`, `goals`, `outOfScope`, `qualityGoals`, `principles`, `stakeholders` |
| 2. Constraints | `constraints`, `assumptions` |
| 3. Context | The context diagram; the operations of `paths`; `commands`; `channels`; `dependencies` |
| 5. Building blocks | `entities` with the entity diagram; `views`; `schemas`; `enums`; the components, from `layout` of each implementation file |
| 6. Runtime view | `stateField` and `transitions` of each entity; `errors`; each operation of `paths`; `routes`; `gateways`; `handshakes`; `signIn`; `jobs`; `processes`; `workflows`; `commands`; `scenarios` |
| 7. Deployment and implementation | `environments`, `configuration`, `release`, `rollback`, `backup`, `restore`, `handover`, `migrations`, `checks`, `signoff`, `monitors`; each implementation file: `libraries`, `layout`, `mappings`, `bindings`, `targets`, `tasks`, `testing`, `idioms`, `deployments` |
| 8. Cross-cutting concepts | The fields with `sensitivity`; `permissions` and `roles`; `trustDomain`, `caller`, `tenant`, `clients`, `tokens`; `securityEvents`; `separationOfDuties`; `middlewares`; `session`; `pages` with `menus`, `accessibility` and `theme`; `flows`; `algorithms` |
| 9. Architecture decisions | `decisions` |
| 10. Quality requirements | `tests` |
| 11. Risks | `risks` |
| 12. Glossary | `glossary` |
| 13. Requirements | `needs`; `requirements`; the links of the traceability matrix |
| Sources | Each entry of `sources` that the document cites |

This design changes three chapters. The chapter "Functions" is new, and
it stands before chapter 5 (5.8). Chapter 5 gets the physical design of
each entity (5.8). Chapter 7 keeps its deployment view, and the parts of
each implementation file leave it (section 9). Version 2 gets the chapter
"Agreement with the code" after chapter 13 (5.6).

### 3.5 Four books from documents that exist

Four books are made from documents that exist, with no new data:

| Book | Chapters, in order | Source |
|---|---|---|
| `installation-and-release` | The deployment guide; the commissioning procedure and its sign-off sheet; the handover document; the release notes | The stages `deployment` and `commissioning`, the deployments of each implementation file, the release records |
| `operations-guide` | The operations guide | The stage `operation`, with `jobs`, `processes`, `channels`, `dependencies` and the deployments |
| `user-manual` | The user manual | `roles`, `menus`, `flows`, `pages`, `errors`, `commands` |
| `project-records` | The progress report; the change and defect register; the communication history; the timeline; the open questions; the comparison with the old documents; the closing report | The records beside the specification, `questions`, and the sources of a specification read from documents |

The closing report is the document `closing`. It has three chapters, all
from the records. "Delivered against planned" gives each release with its
planned date and its real date. It also gives the requirements and the work
packages of that release that are done. "Open items" gives the open change
requests, defects, questions and risks. "Sign-offs" gives the commissioning
sign-offs, the gate sign-offs and the approvals of each baseline.

## 4. The functional specification

The document is `functional`. It says what the system does as its users see
it. It does not say how the system is built. It is version 0 of the
technical specification (section 5).

| Chapter | Its source today | Addition |
|---|---|---|
| 1. Purpose and scope | `info.title`, `info.description`, `problem`, `goals`, `outOfScope` | None |
| 2. Functions | The accepted requirements of kind `functional`: ID, `statement`, `priority`, `acceptance`; the roles, pages, flows and scenarios of each, through `satisfies` and the steps of the scenarios | `topic` of a requirement |
| 3. Roles and rights | `roles` with each row policy in words, `permissions`, `separationOfDuties`; `session`: when a session ends | None |
| 4. User stories and flows | `needs`, each with the keys of its stakeholders; `flows`; `scenarios`; `workflows` with the as-is beside the to-be | None |
| 5. Pages, fields and commands | `pages` with fields, columns, actions and states; the operation that a page reads (`source`), and for a page of kind `form` whether it creates or edits; each field of a page of kind `task`, from the request body of the operation that it submits to (`submit`); `menus`; `commands` with `summary`, `description`, `permission`, `arguments` and `options` | None |
| 6. Business rules | `algorithms`: `description`, `inputs`, `output`, the decision table (`table`) and the worked examples (`examples`); the `constraints` and `validity` of an entity; the `guard` of each operation and of each command; the `fieldConditions` and `checks` of a page | None |
| 7. Messages and refusals | `errors`: `title`, `condition`, `remedy`; the states of a page; the `standardOutput`, `standardError`, `exitCodes` and `remedies` of a command | None |
| 8. Inputs and outputs | The fields that a page sends; the `reads` and `writes` of a command; the `description` of each entry of `dependencies` and `channels` | None |
| 9. Reports | Each page of kind `list` or `view` that reads a view: the operation under `source` of the page, and the view that this operation answers; the `description`, the entity under `from` and the `properties` of that view of `views` | None |
| 10. States | `stateField` and `transitions` of an entity, as a state diagram; the steps of a workflow | None |
| 11. Logical data model | `entities` and their `relations` as an entity diagram; the `description` of each entity; each attribute of `properties` with its `description`, the type name of section 7, `required` and `sensitivity`; each entry of `enums` with its values | None |
| 12. Glossary | `glossary` | None |

The chapters and the table of 4.2 are one list. Each value that a chapter
names here is in that table, and the table names the chapter that prints
each of its values.

The logical data model has no column types, no keys of the database and no
indexes. Those are in the technical specification (owner, 2026-12-31).
The two levels follow a public guidance, the Systems Development Life
Cycle Guidance of the United States Department of Justice (2003, archived).
Its functional requirements document asks for a logical data model and no
physical database (appendix C-14, 2.1). Its systems design document asks
for the refined model and the physical description (appendix C-19, 3.1).

### 4.1 A function

A function is an accepted requirement of kind `functional`. It has an ID, a
statement and acceptance criteria already. Each design element names the
requirements that it satisfies. Thus a function is written one time.

One key is new. `topic` on a requirement groups the functions of chapter 2.
A scenario has the same key with the same meaning.

    requirements:
      LL-12:
        statement: A member renews a loan one time.
        kind: functional
        topic: Loans
        priority: must
        status: accepted
        acceptance:
          - A loan that was renewed before is refused with the message loan-renewed-before.

Functions with the same topic stand together, in the order of their IDs. A
function with no topic stands under "Other functions", and the chapter
names the key.

### 4.2 The functional part

The functional part of a specification is each value that the functional
specification prints. One table of plain data names it, key by key. The
table is in `spec/design/enums/`, as the table of the delivery modes is,
and the program holds the same table. The document `functional` is
written from this table: it prints a value only when the table names its
key. A test checks that the two tables agree, and that a chapter prints
each key of the table.

This is the table by section. "Whole" is each key of each element of the
section.

| Section | Its functional part | Chapter |
|---|---|---|
| `info` | `title`, `description` | 1 |
| `problem`, `goals`, `outOfScope` | Whole | 1 |
| `requirements` | Of each requirement of kind `functional`: `statement`, `kind`, `topic`, `priority`, `status`, `acceptance` | 2 |
| `roles`, `permissions`, `separationOfDuties`, `session` | Whole | 3 |
| `needs`, `flows`, `scenarios`, `workflows` | Whole | 4; the steps of a workflow also in 10 |
| `pages` | Each key except `route` and `enabledBy`. `submit` counts only on a page of kind `task` | 5; `fieldConditions` and `checks` in 6; the states in 7; the fields that it sends in 8; the reports in 9 |
| `menus` | Whole | 5 |
| `commands` | Each key except `algorithm`, `callers` and `enabledBy` | 5; `guard` in 6; `standardOutput`, `standardError`, `exitCodes` and `remedies` in 7; `reads` and `writes` in 8 |
| `algorithms` | `description`, `inputs`, `output`, `table`, `examples` | 6 |
| `paths` | The `guard` of each operation. Of the operation that a page names under `source`: `view` of `listOf`, and each `$ref` of a response that names a view. Of the operation that a page of kind `task` names under `submit`: `requestBody` | 6; the view in 5 and 9; the request body in 5 and 8 |
| `schemas` | Each schema that such a request body reaches by `$ref` | 5 and 8 |
| `errors` | `title`, `condition`, `remedy` | 7 |
| `dependencies`, `channels` | `description` | 8 |
| `views` | `description`, `from`, `properties` | 9 |
| `entities` | `description`, `properties` with their type, format, width, bounds, `description`, `required` and `sensitivity`, `relations`, `stateField`, `transitions`, `validity`, `constraints` | 11; `constraints` and `validity` in 6; `stateField` and `transitions` in 10 |
| `enums` | Whole | 11 |
| `glossary` | Whole | 12 |
| Each other section, and each other key of the sections above | Nothing: it is technical | None |

Four keys of each element are never a functional part: `verified`,
`origin`, `cites` and `decidedIn`. They say who read the element and
where it comes from. The functional specification does not print them,
and they are not in the digest.

Some sections that a user also reads are not a functional part, because
another book holds them. `qualityGoals`, `stakeholders`, `assumptions` and
`constraints` are in the business requirements and the requirements
specification. `signIn`, `accessibility` and `theme` say how the system
is built, and they are in the technical specification.

Two keys of a page name an operation: `source` and `submit`. They are a
functional part where a user sees what the operation gives.

- A page of kind `list`, `view` or `form` reads its rows or its record
  through the operation under `source`. A form with `source` edits a
  record, and a form without it creates one. The operation can answer a
  view. It names the view under `view` of its `listOf`, or as a `$ref` of
  a response. A form that edits child rows loads such a view. So `source`
  counts on each page that has it. Chapter 5 names the operation of the
  page and the view that it answers, and it says whether a form creates
  or edits. Chapter 9 prints each page of kind `list` or `view` that
  reads a view, with the operation and the view. So a page that reads
  another view changes the digest, and so does an operation that answers
  another view.
- A page of kind `task` has no entity. Its fields are properties of the
  request body of the operation under `submit`, and that body holds the
  rules that a person sees. Chapters 5 and 8 print each field with its
  type name, `required` and its bounds from that body.

On a page of kind `form`, `submit` is technical. The form sends the
fields of its entity, and the table has those under `entities`. The two
keys have a cost. An operation that a page names under `source`, or a
task page under `submit`, can get another `operationId` or another path.
The digest then changes with no change for a user, and a role approves
`functional` again.

The digest of the functional part is the SHA-256 of these values in the
order of their pointers. Each value counts as its pointer, a zero byte, its
value as JSON with sorted keys and a zero byte. Problem marks and ticks do
not count, as in the digest of an approval. The digest does not change
with the language of a document or with a label of SpecArch.

## 5. One technical specification, three versions

| Version | Its name | What it says | When it is approved | Its book |
|---|---|---|---|---|
| 0 | `functional` | What the system does | Before the technical design starts | `functional-specification` |
| 1 | `designed` | How the team predicts that it will be built | Before the code starts | `technical-specification` |
| 2 | `built` | How it was really built | When the code is complete | `technical-specification` |

The three are baselines of one version of the specification. The end
product of a release is version 2 and the code, and the two agree.

### 5.1 The record of a baseline

`specarch approve` gets the option `--baseline functional|designed|built`.
The approval record gets three keys. A second option, `--dump`, is for
the `built` baseline (5.6).

    specarchRecord: "1.0.0"
    kind: approval
    version: 1.4.0
    baseline: built
    approvedBy: technical-lead
    date: "2027-04-02"
    session: SES-9
    documents: [functional, techspec, differences]
    digest: sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
    functionalDigest: sha256:2c26b46b68ffc68ff99b453c1d30413413422d706483bfa0f98a5e886266e7ae
    commit: 13a7741636f5c3a996cded5502e9af89aeef6161
    code:
      dumps:
        - kind: routeTable
          file: records/evidence/routes.json
          commit: 7d865e959b2466918c9863afca942d0fb89d7c9a
          digest: sha256:fcde2b2edba56bf408601fb721fe9b5c338d10ee429ea04fae5511b68fbf8fb9

- `baseline` names the version that the record approves.
- `functionalDigest` is the digest of the functional part (4.2).
- `code`, in a `built` record only, names each dump that `specarch check`
  compared (5.6). `commit` of a dump is the commit of the code that the
  dump names. A register file names no commit, and its entry has none.

The record is `records/approvals/<version>-<baseline>.yaml`. A later
approval of the same version and baseline replaces it. A record without
`baseline` is read as `designed`. It has no `functionalDigest`, so it
keeps the rule of today: each later change of a file cancels it. A
`designed` or a `built` record of the same version rules over it (5.4).

The newest approval record of a version is the record with the latest
`date` among its records that have a `functionalDigest`. On one date, the
`functional` record is the newest, then `built`, then `designed`. After
the first record of a version, only a `functional` approval brings a new
digest, because `designed` and `built` need the functional part of the
newest record (5.2). So on one date the `functional` record holds the
digest that a role approved last. The rules of 5.3 and 5.4 read this
record.

An approval has the date of `--date`, or the date of today. `approve
--baseline` refuses a date before the date of the newest approval record
of the version. It names that record and its date, and it writes
nothing. A date equal to that date passes, and the order of one date
holds. So a new record is never older than the newest record, and a new
`functional` record is the newest record of its version.

A baseline needs a commit. `approve` writes no `commit` today for a
folder with changes that are not committed. With `--baseline`, it refuses
in that case, and also when the folder is in no git repository. It names
each file that is not committed. So each record with `baseline` has a
`commit`, and each baseline can be read again. Without `--baseline`,
`approve` does what it does today.

`specarch diff` names a baseline by the base name of its record. It gets
two options.

    specarch diff --from 1.4.0-functional --to 1.4.0-designed spec
    specarch diff --from 1.4.0-designed spec

`--from` names the baseline of the earlier side. `--to` names the baseline
of the later side. Without `--to`, the later side is the folder as it is
now. With `--from`, the command takes one folder and not two. It reads
the files of that folder at the `commit` of the record from git. This is
new: `diff` reads two folders today, and a person checks a commit out
first. The command checks nothing out and writes no file. It computes the
digest of the files that it read, and it exits 2 with both digests when
this is not the `digest` of the record. It exits 2 with the reason when
the record has no `commit`, as a record of today can, or when git cannot
read the commit. The form with two folders stays as it is.

The document `differences` reads a baseline in the same way. When it
cannot read one, it says so as a gap with the reason, and the run goes on.

`approve --baseline` also writes the books that it approves. They are in
the folder `records/approvals/<version>-<baseline>/`, beside the record.
For `functional` the folder holds `functional-specification`. For
`designed` and `built` it holds `functional-specification` and
`technical-specification`. `approve` writes them as `specarch document
books` writes them with no option. A later approval of the same version
and baseline replaces the folder with the record. So a reader has the
text as it was approved, also after a later SpecArch words a book in
another way.

### 5.2 What each baseline needs

`approve` refuses today in nine cases
(`spec/design/commands/approve.yaml`). It writes no record:

1. while the specification has an error;
2. while a `must` or `should` question is open, on any section;
3. while an open risk has a high impact, when
   `info.refusesOpenHighRisks` is true;
4. when `--by` is no stakeholder of the specification;
5. when the role of `--by` was never heard;
6. when `--session` names no session, test session or communication
   record, or one that is held under two of those kinds;
7. when the record of `--session` does not list the role;
8. when no document target is configured;
9. when a configured document on disk is not the one that the
   specification gives now.

Each of the nine holds for each baseline, with one change. For the
`functional` baseline, refusal 2 reads only the questions that block a
value of the functional part. A question names what it blocks under
`blocks`. The technical design has not started at version 0, so its
questions are open then. The `designed` and the `built` baseline keep
refusal 2 on each section, as an approval without `--baseline` does.

`approve --baseline` adds the two refusals of 5.1: for a folder with no
commit, and for a date before the newest approval record of the version.
Each baseline also has needs of its own. `approve` prints each need that
is not met, with its entry, and writes no record.

| Baseline | What it needs more |
|---|---|
| `functional` | Each accepted functional requirement has acceptance criteria. Each entity and each of its attributes has a description. |
| `designed` | Each function has a technical part, and each technical part is needed (5.3). Each implementation file has a row for each field type, and its named standard is known (section 7). When an approval of this version exists, the functional part is the one of its newest approval record. |
| `built` | A `designed` approval of this version exists. The functional part is the one of the newest approval record of this version. A dump of each needed kind is given, and `specarch check` finds no difference that fails between the specification and these dumps (5.6). Each element that differs from the `designed` baseline has a reason (5.4). |

A `designed` approval with no `functional` approval of the same version
counts for both, because the role reads both books then. The record gets
the warning `baseline_functional_together`, and the cover says that the two
were approved together. Thus a small project approves one time, as today.

### 5.3 The checks between the functional and the technical part

A technical element is a design element that says how the system is
built. The elements of these sections are the technical elements: the
operations of `paths`, `commands`, `entities`, `views`, `algorithms`,
`jobs`, `channels`, `processes`, `gateways`, `dependencies` and
`middlewares`. The table of 4.2 gives the keys of each that are its
functional part. Its other keys are its technical part. A page, a menu, a
flow, a workflow, a scenario, a role, a permission and an error are no
technical elements.

A command is a functional part and a technical element. A user of a
command-line program sees the command, so most of its keys are a
functional part (4.2). Its keys `algorithm`, `callers` and `enabledBy`
are its technical part. A command that satisfies a function is a
technical part of that function. So a program that has only commands
gets no warning at each function.

| Rule | It warns at | When |
|---|---|---|
| `function_not_designed` | An accepted functional requirement | No technical element satisfies it, the design has a technical element, and no other stakeholder owns the requirement |
| `element_unneeded` | A technical element | It names no requirement under `satisfies`, no element that names one reaches it through the references, and it is not `audience: internal` |
| `baseline_functional_changed` | `info.version` | The digest of the functional part is not the `functionalDigest` of the newest approval record of this version (5.1) |
| `entity_without_meaning` | An entity | An implementation file writes a table for it, and it has no `description` or one of its attributes has none |
| `entity_without_table` | An entity | An implementation file has the target `sql`, no implementation file writes a table for the entity, and no mapping names another stakeholder as its owner |

`baseline_functional_changed` ends when a role approves `functional`
again. That record is then the newest one of the version, whatever the
other records hold, because `approve` refuses an earlier date (5.1). It
has the digest of the functional part as it is. The rule reads no record
without a `functionalDigest`.

The four other rules are silent until the specification uses baselines:
an approval record with the key `baseline` stands beside it, for any
version. So a specification of today gets none of them. Before the first
baseline, `approve --baseline` still checks the needs of 5.2 and prints
each one that is not met.

`requirement_unsatisfied` stays as it is. A technical element that no
function needs is marked `audience: internal` when it is for the people
who build and run the system, such as a health endpoint. It can also name
a requirement of kind `quality`, `interface` or `constraint`.

The two data models are made from the same `entities`. So each entity has
an entry in both books, and neither model leaves an entity out. A
document for everyone leaves the internal entities out of both books
(ADR-119). What can be empty is one of the two entries of an entity:

| The entry | It is empty when | The rule |
|---|---|---|
| The logical data model, in the functional specification | The entity has no `description`, or one of its attributes has none. The entry then has the name, the relations and the type names only. | `entity_without_meaning`, when the entity gets a table |
| The physical design, in the technical specification | No implementation file writes a table for the entity. | `entity_without_table` |

Two cases of an entity with no table are left alone on purpose. The entry
of the physical design then names the reason in place of the table.

- Another stakeholder owns the entity: `ownedBy` of its mapping in the
  implementation file names the owner. `specarch generate sql` writes no
  table for it, and `specarch check` does not compare it. The entry names
  the owner.
- No implementation file has the target `sql`. The system keeps no
  database of its own, as a command-line program. The chapter says so one
  time, and no entity gets a warning.

An entity with no table and no meaning gets no rule of this section. The
`functional` baseline needs its description (5.2).

`specarch generate sql` writes a table for each entity that no other
stakeholder owns. So `entity_without_table` finds nothing with the
generator of today. It is in the design because a later option of a
generator or of a mapping could leave an entity out of the physical
design, and the rule then says so.

Version 2 is compared with the database itself. The `built` approval
needs a catalogue dump when an implementation file writes tables (5.6).
`specarch check` has both directions already. `table_not_in_database`
is an entity whose table the database does not have.
`table_not_specified` is a table of the database that no entity gives.
The `built` baseline is approved only when `check` finds neither.

What the checks derive today, and what is an addition:

| The link | Derived today from | Addition |
|---|---|---|
| A function to its pages | `satisfies` of a page | None |
| A function to its technical elements | `satisfies` of each operation, command, entity, view, algorithm, job, channel, process, gateway, dependency and middleware | None |
| A function to its scenarios | The steps of a scenario that name the page, the operation or the requirement | None |
| A function to its tests | `verifies` of a test | None |
| A page to its operation and its entity | `source`, `submit` and `entity` of the page | None |
| The group of a function | Nothing | `topic` of a requirement |
| The version that a change concerns | The pointers under `affects` of a change record, read against the table of 4.2 | None |

### 5.4 A detail that comes out while the code is written

The code changes the technical specification, because some details show
only then. The rule of each phase holds: change the specification first,
then the code.

1. Change the element in the specification.
2. Record the reason. A change record gives it under `reason`, with the
   element under `affects` and `phase: development`. A choice between
   options is a decision record, and the element names it under
   `decidedIn`.
3. Run `specarch validate`. It says which part changed.

A change of a technical part needs no new approval before the `built`
baseline, and `specarch generate` goes on. After a `designed` approval,
an element that differs from the `designed` baseline with no reason gets
the warning `baseline_change_unexplained`.

`generate` needs an approval of version 1. It refuses today when the
approval record of the version is missing, and when the digest of that
record is not the digest of the files
(`spec/design/commands/generate.yaml`). With baselines, it looks for
three records of the version in this order, and the first that exists
rules:

1. `<version>-built.yaml`, then `<version>-designed.yaml`. Each has a
   `functionalDigest`. `generate` refuses in one case only: the digest of
   the functional part is not the `functionalDigest` of the newest
   approval record of this version (5.1).
2. `<version>.yaml`, a record without `baseline`. `generate` keeps the
   rule of today: it refuses when the digest of the files is not the
   `digest` of the record.

With none of the three, `generate` refuses, because no role approved
version 1. A `functional` record alone is this case. The refusal then
says that version 0 is approved and version 1 is not, and it names
`approve --baseline designed`. So no approved code is written before the
approval of version 1 (owner, 2026-12-31). A `designed` record that
counts for both versions (5.2) is a `designed` record, and `generate`
goes on with it. `--unapproved` writes a marked draft in each case of a
refusal, as today.

A change of the functional part changes what a user sees. It gets
`baseline_functional_changed`, and `generate` refuses. Both end when a
role approves `functional` again, because that record is then the newest
one and holds the new digest. The `designed` record stays, and nobody
approves `designed` again for this change. `--unapproved` still writes a
marked draft.

### 5.5 The difference report

The document `differences` compares the baselines of one version. It uses
the comparison of `specarch diff`, and it reads each baseline as 5.1 says.

| Part | It compares | It shows |
|---|---|---|
| From the last release | The `built` baseline of the version before, with `functional` | What this release adds, changes and drops for its users |
| 0 to 1 | `functional` with `designed` | The functions that changed while the design was made, and the technical parts that each function got |
| 1 to 2 | `designed` with `built` | Each element that the code changed |

Each line is an element that was added, changed or dropped, with its
reason. The reason is the change record or the defect that names the
element, or the decision under `decidedIn`. A line with no reason is
marked as a gap. A baseline that is not approved yet is compared with the
files as they are now, and the part says so.

### 5.6 The end check

`specarch approve` gets a second option, `--dump`, for the `built`
baseline only. It names one dump of the code, as the argument `dumps` of
`specarch check` does, and a command line can have it more than one
time.

    specarch approve --baseline built --by technical-lead --session SES-9 \
      --dump records/evidence/routes.json \
      --dump records/evidence/catalogue.json spec

`approve` runs the comparison of `check` on these dumps. It writes the
record only when `check` passes: the comparison finds no difference that
fails. Otherwise it prints each difference and writes nothing. A report
of `check` is a difference that `check` cannot derive exactly, and it is
a warning that never fails. It does not stop the record, and the chapter
of the book lists each report.

The end check takes no allowlist. An allowlist names the differences
that a team knows of and has not settled, and version 2 has none.

`check` reads one specification. So `approve --baseline built` takes one
specification. It exits 2 and names each one when its paths hold more
than one. `--dump` with another baseline, or with no `--baseline`, is a
usage error too.

The end check needs a dump of each kind that `check` compares for the
specification. `approve` prints each kind that is missing, and it writes
no record.

| Kind of dump | It is needed when |
|---|---|
| A route table | The specification has an operation that no other stakeholder owns |
| A permission table | A role of the specification grants a permission |
| A catalogue dump | An implementation file writes a table for an entity |
| A gateway table | The specification has a gateway; each gateway needs its table |

A register file is never needed. A specification with none of these
parts needs no dump, as a command-line program has none. Its record has
no `code`, and the chapter of the book says that `check` compares
nothing of this specification. A kind that the code of a project cannot
dump stops the `built` approval, and the refusal names the kind. Version
1 is then the newest baseline of that project. The design gives no way
around this: version 2 says that the specification and the code agree,
and only a comparison shows it.

The record lists each dump under `code` (5.1).

Version 2 of the technical specification shows the result in a chapter
"Agreement with the code", after chapter 13. The chapter has one row for
each dump: its kind, what was compared, the number of elements, and the
commit of the code. It lists each report of `check`. It also lists what
`check` does not compare, such as the pages and the algorithms, with the
tests that cover each. For a specification that needs no dump, the
chapter says that `check` compares nothing of it.

### 5.7 The cover, and the next release

The front matter of the two books gets one row. The specification keeps its
own version.

| Item | Value |
|---|---|
| Version | 1.4.0 |
| Technical specification version | 1: as designed, approved on 2027-02-10 |

The values are `0: functional`, `1: as designed` and `2: as built`. A
version that is not approved says so and names the last approved baseline.

The next release starts from version 2. The team raises `info.version` and
changes the functional part. `specarch diff` checks the step of the
version against the `built` baseline, as it does today against a release.
The first part of the next difference report shows what the release
changes for its users.

A waterfall project keeps its four gates. The gate
`specification-and-scope` comes before the `functional` baseline. The gate
`design-and-contract` goes with `designed`, and `build-and-quality` with
`built`. A scrum project has the three baselines with no gate.

### 5.8 The chapter Functions

The technical specification gets a chapter "Functions" before its building
blocks. It has the functions of the functional specification, in the same
order, under the same topics, with the same IDs and statements. Each
function lists the technical elements that satisfy it (5.3): operations,
commands, entities with their tables, views, algorithms, jobs, channels,
processes, gateways, dependencies and middlewares. Each part is a link to
its entry in the body.
In a book and on the page, each function links to the same function in the
other book.

The body of the technical specification keeps its order. Its entities get
the physical design: the table, each column with the type of the database,
the keys, the indexes and the constraints. These are the tables that
`specarch generate sql` writes through the implementation file.

## 6. The technical implementation specification

The document is `implementation`. It is written from each implementation
file of the specification, one part for each file.

| Chapter | Its source today | Addition |
|---|---|---|
| 1. The implementation standard | Nothing | `standard` of the implementation file, and the standard file (section 7) |
| 2. Stack | `stack`: language, toolchain, platforms | None |
| 3. The type system | The rows of the idiom `type-rendering` for each stack of the file | The names of the type system (section 7) |
| 4. Idioms | Each idiom that applies: its contract, its rendering and its tests; each override and exclusion with its `why` | None |
| 5. Libraries | `libraries` with version, licence and purpose; the approved technologies | None |
| 6. Layout and targets | `layout`: each package and the design elements that it implements; `targets`: each target with the folder that it owns | None |
| 7. Mappings and bindings | `mappings`, `bindings` | None |
| 8. Build, test and scan | `tasks`, `testing` | None |
| 9. Decisions | `decisions` of the implementation file | None |

The deployments of an implementation file stay in the deployment guide.

## 7. Types, and a named implementation standard

### 7.1 The standard

An implementation standard is a named set of idioms with one type system.
An organisation decides it one time for its projects. More than one
standard can exist, and a project names the one that it uses.

The standard is an idiom file of concern `standard`, as the approved
technologies are a file of concern `technologies`. It is in the idioms
folder of the project, or SpecArch ships it.

    specarchIdiom: "1.0.0"
    name: house-standard
    version: 2.0.0
    concern: standard
    stacks: [go, postgresql]
    description: The way each service of the organisation is built.
    why: One standard gives each service the same types, the same errors and the same lists.
    standard:
      typeSystem: house-types
      idioms:
        type-rendering: 1.4.3
        request-validation: 1.0.0
        error-response: 1.0.0

An implementation file names it with one new key:

    standard:
      name: house-standard
      version: 2.0.0

Three rules warn. `standard_unknown`: no standard file has the name.
`standard_version`: the version of the file is not the version named.
`standard_idiom`: an idiom of the standard is not among the idioms, or the
one found is older than the version that the standard names. An
implementation file with no `standard` is read as today. Chapter 1 of its
book then says that it names no standard, and gives the key.

The name of a standard is the project's own. SpecArch ships no named
standard in this design.

### 7.2 The names of the type system

The design keeps the neutral type: `type`, `format`, the width, the bounds,
the precision and the scale (`docs/conventions.md`, Types). Nothing of a
stack goes into the design. So a second standard gives other names with no
change of the design.

A type system is one more stack of the idiom `type-rendering`. Its rows
give a name in place of a column type. The shipped idioms use a stack for
the names of a library already.

    parts:
      types:
        stack:
          house-types:
            rows:
              - { type: string, format: decimal, render: money }
              - { type: string, format: email, render: email }
              - { type: integer, format: int64, minimumAtLeast: 1, render: int64p }
              - { type: string, sensitivity: personal, render: protected-string }
              - { type: string, maxLengthAtMost: 255, render: string255 }
              - { type: string, maxLengthAtMost: 1024, render: string1024 }

A row of a type system can match two more facts of a field,
`minimumAtLeast` and `sensitivity`, because a type name often holds them.
The rule `type_not_in_standard` warns at a field that no row of the type
system matches.

### 7.3 Where each book prints a type

| Book | What it prints for a field | From |
|---|---|---|
| Functional specification, logical data model and pages | The name of the type system, such as `string255` | The rows of the type system |
| Technical specification, physical design and interfaces | The name, and its translation: the column type of each dialect, the type of the language and the type in the API | The rows of each stack of the implementation file |
| Technical implementation specification, the type system | Each name one time, with what it holds and each translation | The same rows |

With no named standard, the functional specification prints the neutral
type in the words of the Types table, such as "decimal(12,2)".

## 8. Security and privacy

The document is `security`. It prints no value of a secret, and a test of
the build item proves it.

| Chapter | Its source today | Addition |
|---|---|---|
| 1. What is protected | The fields with `sensitivity` and `atRest`, by entity; the settings with `secret`; the requirements with `harm` | None |
| 2. Trust boundaries | `caller`, `clients`, each operation with `permission: public`, `gateways`, `dependencies`, `tenant`, `signIn`, `environments` | None |
| 3. Threats and their controls | `risks` with their `mitigations`; `controls` of a requirement; the design security rules of ADR-247 | `threatens` and `residual` of a risk |
| 4. Roles and permissions | `roles`, `permissions`, the row policies, `separationOfDuties` | None |
| 5. Sign-in, sessions and tokens | `signIn`, `session`, `tokens`, `clients` | None |
| 6. Secrets and keys | The settings with `secret` and `rotation`; the fields with `atRest` | `protectedBy` and `whenLeaked` of a secret |
| 7. Personal data and how long it is kept | The fields with `sensitivity: personal`; the masks of the idiom `pii-in-logs` | `retention` of an entity |
| 8. Audit records | `audited` and `appendOnly` of an entity, `securityEvents`, the control `auditTrail` | None |
| 9. What remains | The accepted risks with `acceptedBy`; the open warnings of the design security rules; the open questions on these sections | `residual` of a risk |

### 8.1 A threat

A threat is a risk that names what it attacks. One register holds both, so
the checks, the document `risks` and the acceptance of a risk work for a
threat too.

    risks:
      RISK-7:
        statement: A person who is not a member reads the loans of a member.
        effect: The reading history of a member becomes known.
        threatens: ["#/entities/Loan", "#/paths/~1loans/get"]
        mitigations:
          - statement: A member reads only the rows of that member.
            requirement: LL-31
        residual: A librarian can read each loan. The audit record shows each read.
        status: reduced

`threatens` names the elements that the threat attacks. `residual` says
what remains when the mitigations work. Two rules warn. `threat_reference`:
an element under `threatens` does not exist. `threat_residual`: a risk with
`threatens` and the status `reduced` or `accepted` has no `residual`.

### 8.2 The chain of keys

    configuration:
      databasePassword:
        description: The password of the service in the database.
        secret: true
        rotation: P90D
        protectedBy: vaultUnsealKey
        whenLeaked:
          opens: Each table of the database.
          steps:
            - Replace the password in the vault.
            - Start the service again.

`protectedBy` names the secret that opens this one. Chapter 6 draws the
chain from the first key to each secret. `whenLeaked` says what a leak
opens and what to do. The rule `secret_chain` warns at a `protectedBy` that
names no secret, and at a chain that comes back to itself.

### 8.3 How long personal data is kept

    entities:
      Loan:
        retention:
          keep: P5Y
          from: returnedAt
          then: anonymise
          why: The library counts the loans of each year. It does not need the member for that.

`keep` is a duration, `from` is a date field of the entity, and `then` is
`delete` or `anonymise`. The rule `retention_missing` warns at an entity
with a personal field and no `retention`. It is silent until one entity
of the specification has `retention`, as `need_without_goal` is silent
until a goal is written (ADR-242). Before that, chapter 7 lists each
entity with a personal field, and it says that nothing states how long
the data is kept. That line is a gap of the book and no problem.

### 8.4 The requests of a project

A project asked for four parts that this book shows. A list of dangers
with protection and what remains is 8.1. What opens when a secret leaks,
and the drawing of the chain of keys, are 8.2. A named zone of a system,
with its users, its content and its main wall, is not in this design. The
chapter "Trust boundaries" is derived with no zone. The item that judges
those requests decides on the zone.

## 9. What moves between books

| Part | Its book today | Its book in the set |
|---|---|---|
| The deployment guide | `technical-specification` | `installation-and-release` |
| The operations guide | `technical-specification` | `operations-guide` |
| The parts of each implementation file in chapter 7: libraries, layout, mappings, bindings, targets, tasks, testing and idioms | `technical-specification` | `technical-implementation-specification` |
| The test runs | No book | `test-document` |
| The risks | `requirements-specification` and `technical-specification`, each in a chapter Risks | They stay there. `project-plan` also has the document `risks`, and `security-and-privacy` shows the threats |

No reader loses a part silently:

- The front matter of a book that a part left gets a table "Parts in other
  books". Each row names the part and its book.
- Chapter 7 of the technical specification keeps its heading and its
  deployment view. That view is the environments, the configuration, the
  release, rollback, backup and restore steps, the handover, the
  migrations, the commissioning checks, the sign-off, the monitors and
  the deployments of each implementation file. The chapter names the book
  that holds the rest.
- A test of the build item lists the documents of the four books of today.
  It fails when one of them is in no book.
- The tab Others of the page shows each value that no book prints
  (ADR-276).

### 9.1 What changes in the books of today

The books of each project change, also of a project that uses no new
part of this design.

| Book | What changes |
|---|---|
| `business-requirements` | Nothing |
| `requirements-specification` | Nothing |
| `technical-specification` | The deployment guide and the operations guide leave it. The parts of each implementation file leave chapter 7. It gets the chapter "Functions", the physical design in chapter 5, the row "Technical specification version" and the table "Parts in other books". It gets the document `differences` |
| `test-document` | It gets the test runs |

`specarch document books` also writes the eight other books. The rule of
section 1 holds for each of the eight: a book with no data is not
written, and the run names it.

The security parts of the design stay in the technical specification,
because they say how the system is built. The security book shows them
again as one view. The fact is written one time, in the specification.

## 10. The page

`document html` has a tab for each book that `document books` writes for
the specification (ADR-276, ADR-278). So the page gets a tab for each of
the twelve books that is written, with no change of the page. ADR-276 decided
the parts of the page that every project needs: the ticks, the reload in
the server mode and the parts that a project adds. They stay as they are.
The new books change three things:

- The front matter of the two specification tabs shows the row "Technical
  specification version".
- A function in one of the two tabs links to the same function in the
  other tab.
- A project folder under `page/` with the name of a new book comes in
  Others, as ADR-276 says for a book that SpecArch writes.

An approval is not a button of the page. A person approves at the command
line, with the session in which the role read the books.

## 11. The standards, and the documents that have no book

### 11.1 Three standards

The texts of the three standards are not in the reference library, and
this design did not read them. It read the public summary of each at ISO,
the IEC store and IEEE, and the item names that a public table of contents
shows.

| Standard | What its public summary says | How the set compares |
|---|---|---|
| ISO/IEC/IEEE 15289:2019 | It gives the purpose and the content of the information items of the life cycle. Its generic types are policy, plan, procedure, report, request, specification and description. Items can be combined or divided for a project. | Each book is one or more of these types (table below). SpecArch combines items into twelve books, which the summary allows. |
| ISO/IEC/IEEE 12207 (2017 in the sources of SpecArch) | It gives the processes of the software life cycle, for an organisation or a project. | The six phases of `docs/sdlc.md` and the books follow the order of a life cycle. The three baselines use the word of configuration management. |
| ISO/IEC/IEEE 29148:2018 | It guides the requirements processes of 12207 and 15288, and the information items of requirements engineering. | The business requirements and the requirements specification follow it already (ADR-248). Its table of contents lists the logical database requirements in the software requirements specification, which the logical data model of section 4 answers. |

| Generic type | Books |
|---|---|
| Plan | `project-plan`; the test plan of `test-document` |
| Specification | `business-requirements`, `requirements-specification`, `functional-specification` |
| Description | `technical-specification`, `technical-implementation-specification`, `security-and-privacy` |
| Procedure | `installation-and-release`, `operations-guide`, `user-manual` |
| Report | The test runs of `test-document`; `project-records` |
| Request | The change requests of `project-records` |
| Policy | None: a policy belongs to an organisation, and a specification describes one system |

Not checked against the standards themselves:

- the content that 15289 asks of each information item, clause by clause;
- the list of its items in the 2019 edition. A public table of contents
  names a project management plan, a release plan, a risk management plan
  and user documentation, and no item with the name of a test plan;
- the processes and the outputs of 12207, and whether an edition after
  2017 changes them;
- the content of each specification of 29148 beyond the clauses that the
  decisions of SpecArch cite already.

### 11.2 Usual documents with no book of their own

| Document | Where its content is | Why it is no book |
|---|---|---|
| Database design | `technical-specification`: the physical design of each entity (5.8); the logical model in `functional-specification` | Both come from the same entities, so a third copy has no reader of its own |
| API document | `technical-specification`: the interfaces. The OpenAPI file that `specarch generate` writes is the form for tools | A client reads the OpenAPI file; a book of it repeats the technical specification |
| Training material | Not made. The user manual is its base | A course has exercises and an order of lessons that no specification states |
| Closing report | `project-records`: the document `closing` | It is a report from the records, and the records book holds the others |

## 12. Decisions

Taken by the owner on 2027-01-02, all as recommended:

1. A function is an accepted functional requirement, grouped by `topic`. A
   section `functions` would state each function two times.
2. `specarch approve --baseline` records the three versions, and a baseline
   is read again from its commit. The gate sign-offs are not the versions:
   a scrum project has none, and a gate locks whole folders.
3. A `designed` approval with no `functional` approval counts for both,
   with a warning. A changed functional part always needs a new approval.
4. The design keeps the neutral types. The functional specification prints
   the type name of the named standard, and the technical specification
   prints the translation.
5. The deployment guide and the operations guide leave the technical
   specification for their own books. A table names each moved part.
6. The technical specification gets a chapter Functions that follows the
   functional specification. Its body keeps its order.
7. Milestones and the team are records beside the specification.
8. A threat is a risk with `threatens` and `residual`.
9. The database design, the API document, the training material and the
   closing report get no book of their own.

## 13. Plan in phases

| Phase | What it builds |
|---|---|
| 1. Four books from documents that exist | `installation-and-release`, `operations-guide`, `user-manual`, `project-records`; the test runs in `test-document`; the table "Parts in other books"; a book with no data named with its reason |
| 2. The versions | `topic`; the table of the functional part; `approve --baseline` and `--dump`; the approval record that `generate` reads; `diff --from` and `--to`; the documents `functional` and `differences`; the chapters Functions and "Agreement with the code"; the rules of 5.3 and 5.4 |
| 3. The project plan | The records `milestone` and `team`; the documents `plan` and `closing` |
| 4. Security and privacy | `threatens`, `residual`, `protectedBy`, `whenLeaked`, `retention`; the document `security` |
| 5. The technical implementation specification | The standard file, `standard` of an implementation file, the names of a type system; the document `implementation` |

Each phase records its decision and its requirements in `spec/` before the
code, and passes `specarch validate spec examples`.

## 14. Each addition, and the part that starts each rule

| Where | The addition | Section |
|---|---|---|
| A requirement | The key `topic` | 4.1 |
| A risk | The keys `threatens` and `residual` | 8.1 |
| A setting that is a secret | The keys `protectedBy` and `whenLeaked` | 8.2 |
| An entity | The key `retention` | 8.3 |
| The records | The record kinds `milestone` and `team` | 2.1, 2.2 |
| The approval record | The keys `baseline`, `functionalDigest` and `code`; the folder of the approved books beside the record | 5.1, 5.6 |
| An implementation file | The key `standard` | 7.1 |
| An idiom file | The concern `standard` and the key `standard`; a type system as a stack of the idiom `type-rendering`; the matchers `minimumAtLeast` and `sensitivity` of a type row | 7.1, 7.2 |
| `specarch approve` | The options `--baseline` and `--dump`. With `--baseline`, two refusals: a folder with a file that is not committed, and a date before the newest approval record of the version. The `built` baseline needs a dump of each kind that `check` compares for the specification | 5.1, 5.6 |
| `specarch generate` | No option. It reads the `built` record, the `designed` record or the record without `baseline` of the version, and a `functional` record alone is not enough | 5.4 |
| `specarch diff` | The options `--from` and `--to`; it reads a commit from git | 5.1 |
| `specarch document` | The six targets `plan`, `functional`, `implementation`, `security`, `differences` and `closing`; eight more books of `books` | 1 |
| The enums of the design of SpecArch | The table of the functional part | 4.2 |

The six keys of the first four rows are the only new keys that a person
writes in a specification.

The design adds 19 rules. Each is a warning. A rule reads a specification
only when the specification uses the part that starts it.

| Rules | The part that starts them |
|---|---|
| `milestone_reference`, `milestone_late`, `milestone_order` | A milestone record |
| `team_role` | A team record |
| `baseline_functional_together` | An approval record with `baseline: designed` and no `functional` record of the same version |
| `function_not_designed`, `element_unneeded`, `entity_without_meaning`, `entity_without_table` | An approval record with the key `baseline`, for any version |
| `baseline_functional_changed` | An approval record of this version with a `functionalDigest` |
| `baseline_change_unexplained` | An approval record of this version with `baseline: designed` |
| `standard_unknown`, `standard_version`, `standard_idiom` | The key `standard` of an implementation file |
| `type_not_in_standard` | A named standard with a type system |
| `threat_reference`, `threat_residual` | The key `threatens` of a risk |
| `secret_chain` | The key `protectedBy` of a setting |
| `retention_missing` | The key `retention` of an entity |

So a specification that uses none of these parts gets no new problem. Its
books change as 9.1 says.
