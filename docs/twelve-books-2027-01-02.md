# The twelve books of a project

A project hands its readers a set of books. `specarch document books`
writes four of them. This document designs the complete set of twelve. It
says what each book holds and where each chapter comes from in the
meta-model. It gives each addition with an example. It also designs the
three versions of the technical specification, the types of a named
implementation standard, and what moves between books. It changes no code,
schema or generator. ADR-277 records the design as proposed.

In short:

- The set has twelve books, in the order of the life cycle. Eight are made
  from documents that exist. Four need a new document: the project plan,
  the functional specification, the technical implementation specification,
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
- The new data is small: one key on a requirement, two record kinds, two
  keys on a risk, two keys on a secret, one key on an entity and one key in
  an implementation file.
- Every new rule is a warning in the problems file. A specification
  without any of this reads as it does today.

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

A chapter with no data says so, and it names the key or the record that
fills it. A book whose every chapter has no data is not written. The run
then names the book, the reason and the first key to fill. Thus a small
tool does not get twelve books of empty chapters, and no book is left out
silently.

## 2. The project plan

The document is `plan`. Most of its data are records beside the
specification, because a plan has dates and names of people that change
often (ADR-245 gives this reason for the work packages).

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

The business requirements, the requirements specification and the test
document keep their chapters (ADR-248). The test document also holds the
test runs, which are the report of the tests.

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
| 1. Purpose and scope | `info.description`, `problem`, `outOfScope` | None |
| 2. Functions | The accepted requirements of kind `functional`: ID, statement, priority, acceptance criteria; the roles, pages, flows and scenarios of each, through `satisfies` and the steps of the scenarios | `topic` of a requirement |
| 3. Roles and rights | `roles`, `permissions`, `separationOfDuties`, and each row policy in words | None |
| 4. User stories and flows | `needs` with their stakeholders, `flows`, `scenarios`, `workflows` with the as-is beside the to-be | None |
| 5. Pages, fields and commands | `pages` with fields, columns, actions and states; `menus`; `commands` with arguments and options | None |
| 6. Business rules | `algorithms` (description, decision table, worked examples), the `constraints` and `validity` of an entity, each `guard`, the `fieldConditions` and `checks` of a page | None |
| 7. Messages and refusals | `errors`, the states of a page, the `remedies` of a command | None |
| 8. Inputs and outputs | The fields that a page sends; the files that a command reads and writes; `dependencies` and `channels` by their description | None |
| 9. Reports | Each page of kind `list` or `view` that reads a view of `views` | None |
| 10. States | `stateField` and `transitions` of an entity, as a state diagram; the steps of a workflow | None |
| 11. Logical data model | `entities` and their `relations` as an entity diagram; the meaning of each entity; each attribute with its meaning and the type name of section 7 | None |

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
specification prints. One table of plain data names it. The table is in
`spec/design/enums/`, as the table of the delivery modes is, and the
program holds the same table. A test checks that the two agree, and that
the document prints each key of the table.

| Sections | Their functional part |
|---|---|
| `problem`, `goals`, `outOfScope`, `qualityGoals`, `stakeholders`, `stakeholdersComplete`, `needs`, `requirements`, `glossary`, `assumptions`, `constraints` | The whole section |
| `roles`, `permissions`, `separationOfDuties`, `enums`, `pages`, `menus`, `flows`, `scenarios`, `workflows`, `errors`, `commands`, `accessibility`, `signIn`, `session` | The whole section |
| `entities` | `description`, `properties` with their type, format, width, bounds, `required` and `sensitivity`, `relations`, `stateField`, `transitions`, `validity`, `constraints` |
| `algorithms` | `description`, `inputs`, `output`, `table`, `examples` |
| `views` | `description`, `properties` |
| Each other section | Nothing: it is technical |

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

`specarch approve` gets one option, `--baseline functional|designed|built`.
The approval record gets three keys.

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
      commit: 7d865e959b2466918c9863afca942d0fb89d7c9a
      dumps:
        - kind: routeTable
          file: records/evidence/routes.json
          digest: sha256:fcde2b2edba56bf408601fb721fe9b5c338d10ee429ea04fae5511b68fbf8fb9

- `baseline` names the version that the record approves.
- `functionalDigest` is the digest of the functional part (4.2).
- `code`, in a `built` record only, names the commit of the code and each
  dump that `specarch check` compared.

The record is `records/approvals/<version>-<baseline>.yaml`. A later
approval of the same version and baseline replaces it. A record without
`baseline` is read as `designed`, and it keeps the rule of today: each
later change of a file cancels it.

A baseline is read again from the `commit` of its record. `specarch diff`
and the document `differences` read the files of that commit from git. The
books of a baseline are written at its approval, so a reader has the text
as it was approved. When git cannot read the commit, the document says so
as a gap, and the run goes on.

### 5.2 What each baseline needs

`approve` writes no record while the specification has an error, while the
approving role was never heard, or while a document on disk is not the one
that the specification gives now. These rules exist. Each baseline adds its
own.

| Baseline | What it needs |
|---|---|
| `functional` | No `must` or `should` question on a section of the functional part. Each accepted functional requirement has acceptance criteria. Each entity and each of its attributes has a description. |
| `designed` | No `must` or `should` question. Each function has a technical part, and each technical part is needed (5.3). Each implementation file has a row for each field type, and its named standard is known (section 7). The functional part is the one of the `functional` approval of this version. |
| `built` | A `designed` approval of this version exists. The functional part is the approved one. `specarch check` finds no difference between the specification and the dumps of the code. Each element that differs from the `designed` baseline has a reason (5.4). |

A `designed` approval with no `functional` approval of the same version
counts for both, because the role reads both books then. The record gets
the warning `baseline_functional_together`, and the cover says that the two
were approved together. Thus a small project approves one time, as today.

### 5.3 The checks between the functional and the technical part

A technical section is a section with no functional part in the table of
4.2, such as `paths`, `jobs`, `channels`, `processes` and `gateways`. The
technical keys of an entity and of an algorithm count too.

| Rule | It warns at | When |
|---|---|---|
| `function_not_designed` | An accepted functional requirement | No element of a technical section satisfies it, the design has a technical section, and no other stakeholder owns it |
| `element_unneeded` | An element of a technical section | It names no requirement under `satisfies`, no element that names one reaches it through the references, and it is not `audience: internal` |
| `baseline_functional_changed` | `info.version` | A `designed` or `built` approval of this version exists, and the digest of the functional part is not its `functionalDigest` |
| `entity_not_in_model` | An entity | It has a table in an implementation file and no description or attribute with a meaning, so one data model shows it and the other does not |

`requirement_unsatisfied` stays as it is. A technical part that no
function needs is marked `audience: internal` when it is for the people
who build and run the system, such as a health endpoint. It can also name a
requirement of kind `quality`, `interface` or `constraint`.

What the checks derive today, and what is an addition:

| The link | Derived today from | Addition |
|---|---|---|
| A function to its pages | `satisfies` of a page | None |
| A function to its operations, commands, entities, algorithms and jobs | `satisfies` of each element | None |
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
baseline. `specarch generate` goes on, because an approval with
`baseline: designed` is cancelled only by a change of the functional part.
An element with no reason gets the warning `baseline_change_unexplained`.

A change of the functional part changes what a user sees. It gets
`baseline_functional_changed`, and `generate` refuses until a role approves
`functional` again. `--unapproved` still writes a marked draft.

### 5.5 The difference report

The document `differences` compares the baselines of one version. It uses
the comparison of `specarch diff`.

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

`specarch approve --baseline built` takes the dumps that `specarch check`
takes. It runs the same comparison. It writes the record only when the
comparison finds no difference. Otherwise it prints each difference and
writes nothing.

Version 2 of the technical specification shows the result in a chapter
"Agreement with the code". The chapter has one row for each dump: its
kind, what was compared, the number of elements, and the commit of the
code. It also lists what `check` does not compare, such as the pages and
the algorithms, with the tests that cover each.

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
function lists its technical parts: operations, commands, entities,
algorithms, jobs and tables. Each part is a link to its entry in the body.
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
| 6. Layout | `layout`: each package and the design elements that it implements | None |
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
with a personal field and no `retention`.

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
| Libraries, layout, mappings, bindings, tasks and the idioms table of the technical specification | `technical-specification`, in "Deployment and implementation" | `technical-implementation-specification` |
| The test runs | No book | `test-document` |
| The risks | No book | `project-plan`; the threats also in `security-and-privacy` |

No reader loses a part silently:

- The front matter of a book that a part left gets a table "Parts in other
  books". Each row names the part and its book.
- The chapter of the technical specification that held the implementation
  keeps its heading and its deployment view. It names the book that holds
  the rest.
- A test of the build item lists the documents of the four books of today.
  It fails when one of them is in no book.
- The tab Others of the page shows each value that no book prints
  (ADR-276).

The security parts of the design stay in the technical specification,
because they say how the system is built. The security book shows them
again as one view. The fact is written one time, in the specification.

## 10. The page

`document html` has a tab for each book of `document books` (ADR-276). So
the page gets its twelve tabs with no change of the page. ADR-276 decided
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
| 2. The versions | `topic`; the table of the functional part; `approve --baseline`; the documents `functional` and `differences`; the chapters Functions and "Agreement with the code"; the rules of 5.3 and 5.4 |
| 3. The project plan | The records `milestone` and `team`; the documents `plan` and `closing` |
| 4. Security and privacy | `threatens`, `residual`, `protectedBy`, `whenLeaked`, `retention`; the document `security` |
| 5. The technical implementation specification | The standard file, `standard` of an implementation file, the names of a type system; the document `implementation` |

Each phase records its decision and its requirements in `spec/` before the
code, and passes `specarch validate spec examples`.
