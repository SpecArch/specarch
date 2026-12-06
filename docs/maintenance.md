# After commissioning: changes, defects, releases and operation

A specification describes a system as it is now. After commissioning the
system keeps changing: a stakeholder asks for something new, someone finds
a defect, a release goes out, the live system misbehaves. This document is
the design of how SpecArch records that life, during development and in
production, without turning the specification into a change log. The
operation stage, the records with their rules, the release rules, the
diff verb and the two documents made from the records are built, and the
implementation items are listed at the end.

The processes come from ISO/IEC/IEEE 12207:2017: configuration management
(6.3.5), operation (6.4.12) and maintenance (6.4.13). Versions follow
Semantic Versioning 2.0.0. The names of the kinds of change come from
ISO/IEC/IEEE 14764:2022 and ITIL 4.

## The test that decides where a thing lives

One question decides whether something belongs in the specification or
beside it: does the file change on every event, or grow with every event?

- If it does, it is a record. A change request moves through statuses, a
  defect is found and fixed, a release happens once, an incident happens
  once. Written into the specification, each would leave a trail of what
  used to be, and a specification that grows with every event is a change
  log, which `docs/principles.md` forbids.
- If it describes what is true of the system now, it belongs in the
  specification. A monitor and its threshold describe the live system the
  way a requirement does, so they are specification.

This is the rule the stage design already applies to commissioning: a
run's results are records under `records/commissioning/`, because a design
file rewritten after every run would be a log.

So change requests, defects, releases and incidents are records. The
specification never points back at them: no element carries a list of the
changes that touched it. That list would be a change log under another
name, and the documentor can compute it from the records, which point
forward into the specification. There are two exceptions. A citation: a
decision or an element may cite a communication record, what a
stakeholder said, with `record` in place of `source`, because what was
said is where the element came from, as a source is (ADR-220). And a
decision names the change request it settles under `answers`, as it
names the question it answers, because the request is part of the
specification's own account of why an element is as it is (ADR-221,
`docs/acceptance.md`).

## Records

Records live in `records/` beside the specification's folder, one file per
record, in a folder per kind. A specification in `project/spec/` keeps its
records in `project/records/`; a `records/` folder inside the
specification's own folder is a layout error, because everything in that
folder is specification.

| Folder | One file per | Kind | Named by |
|---|---|---|---|
| `records/changes/` | change request | `change` | its ID, `CR-12.yaml` |
| `records/defects/` | defect | `defect` | its ID, `DEF-7.yaml` |
| `records/releases/` | release | `release` | its version, `1.4.0.yaml` |
| `records/incidents/` | incident in production | `incident` | its ID, `INC-3.yaml` |
| `records/commissioning/` | commissioning run | `commissioning` | its date and environment, `2026-10-07-production.yaml` |
| `records/approvals/` | approval for code generation | `approval` | its version, `1.4.0.yaml` |
| `records/ideas/` | proposal for the specification | `idea` | its ID, `IDEA-4.yaml` |
| `records/communications/` | one thing a stakeholder said or was told | `communication` | its ID, `COM-12.yaml` |
| `records/sessions/` | a meeting or a call, with its attendance | `session` | its ID, `SES-3.yaml` |
| `records/test-sessions/` | a test session (SIT, UAT or other), with its attendance and result | `test-session` | its ID, `TS-2.yaml` |
| `records/deploys/` | one installation of a version on an environment | `deploy` | its ID, `DEP-5.yaml` |
| `records/test-runs/` | one run of the tests on one build, each result mapped to its test | `test-run` | its ID, `TR-4.yaml` |
| `records/work-packages/` | one piece of the delivery: the requirements it holds, its release and the packages before it | `work-package` | its ID, `WP-3.yaml` |
| `records/evidence/` | the files communication, session, test session, deploy and test-run records name as evidence | none: not records | any name; each record holds the path, media type and SHA-256 |

A record file starts with `specarchRecord: "1.0.0"` and `kind`, and has its
own schema, `schema/specarch-record-1.0.schema.json`, beside the other two.
The file name repeats the ID or version, so a reader finds a record by
walking the folders, and the validator checks the two agree. An approval
is written by `specarch approve` (`docs/conventions.md`, Approval records)
and is checked like the others.

A record points into the specification in one of two ways. A requirement
is named by its ID, `LIB-5`, as `satisfies` names it. Everything else is a
`#/` pointer into the merged specification: `#/entities/Loan`,
`#/tests/borrow-limit`, `#/environments/production`,
`#/configuration/LATE_FEE`. A bare name is not allowed in a list that can
hold several kinds of element, because `production` could be an
environment, a test and a setting at once, and a reference that could mean
two things is an error under `docs/principles.md`. A field that holds one
kind of element (a defect's `test`, an incident's `monitor`) takes the bare
name, as `environment` does in the specification.

A record names people only by role: a stakeholder key of the
specification, such as `head-librarian`, never a person's name. It holds no
host secret, no customer data and no personal data. The schema enforces the
role (a role field must be a stakeholder key, checked as a reference), and
the same reasoning as the `secret_value` rule applies to the rest: records
are read and copied by more people than a ticket system.

A project that keeps change requests or defects in an external tracker does
not copy them into records. It declares the tracker under `sources`, the
way an external requirement set is declared today, with two more kinds:
`change-set` and `defect-set`, each with a `prefix`. A release then lists
`JIRA-120` and the validator resolves it to the tracker, as it resolves
`JIRA-12` in `satisfies` now. One tracker that holds several kinds is
declared once per kind; the prefixes may be the same.

## Change requests

A change request asks for the system to be different: a new capability, a
change to one, a removal, or an adaptation to a new environment. It can be
raised during development or in production.

| Field | Holds |
|---|---|
| `id`, `title` | `CR-12`, and one line |
| `raisedBy`, `raised` | the stakeholder role, and the date |
| `phase` | `development`, `acceptance` (a remark at the user acceptance test, on a build that is not released) or `production` |
| `against` | the build an acceptance remark is about: `version` (the specification's `info.version`, a pre-release one included), `environment` (a key of the deployment stage), and when known `digest` (the specification's digest the build names) and `build` (the commit or build id). Required in the acceptance phase |
| `seenAt` | the pointers the tester copied from the build's trace: where it showed, before anyone has analysed what changes. Checked to resolve while the change is open |
| `observed`, `expected` | what the tester saw, and what they expected, in their words. Required in the acceptance phase |
| `type` | `additive`, `perfective`, `adaptive` or `preventive`: the maintenance types of ISO/IEC/IEEE 14764 other than corrective, which is a defect |
| `urgency` | `standard`, `normal` or `emergency`: the change types of ITIL 4 change enablement, which set how much assessment it gets before approval |
| `reason` | why it is asked for, in plain words |
| `cause` | why the result was not what was wanted, once analysed: `omitted` (the specification left it out; nobody wrote it and nobody was asked about it), `wrong` (the specification said it, and it was not what was meant), `changed` (the specification said what was meant, and the need changed after it was written) or `unheard` (the stakeholder who uses it was absent or never asked when the requirement was taken; pick it when the `unheard` warning, a session they missed or a communication record shows they were not heard). Required from analysed on, rejected included; the `releases` document counts a release's changes by it |
| `questions` | the open questions the analysis wrote, by ID; checked to be questions of the specification while the change is proposed or analysed |
| `affects` | what it changes, by stage: `adds`, `changes` and `removes`, each a list of references into the specification (requirement IDs, `#/` pointers such as `#/entities/Loan`, test names, environment and setting keys) |
| `impact` | `major`, `minor` or `patch`, by the version rule below |
| `effort` | optional: the hours the change takes, as the team recorded them, `estimatedHours` once it is analysed and `spentHours` once it is done, each a positive number and at least one given; the `progress` document sums each over the changes that record it and names the ones that record none as missing, never filling a figure in (ADR-235) |
| `decision` | `by` (a role), `date`, `outcome` (approved or rejected) and `why` |
| `release` | the version it shipped in, once released |
| `status` | below |

Statuses and transitions:

| From | To | Trigger | Who |
|---|---|---|---|
| proposed | analysed | the impact is written into `affects` and `impact` | the analyst role |
| analysed | approved, rejected | the decision | the role that owns the requirement it affects |
| approved | implemented | the specification and the code carry the change, in one commit or merge | the developer role |
| implemented | released | a release record includes it | the release manager role |
| proposed, analysed, approved | withdrawn | the requester takes it back | the requester |

Analysis is a status of its own because an approval without a written
impact is the usual way a small request turns out to break an interface.

A change from acceptance ends in one of three ways (`docs/acceptance.md`,
section 3): a decision record of the specification that names it under
`answers`, with `decidedBy` the role that approved it, the elements it
changes carrying `origin: decided` and `decidedIn`; an open question the
change names under `questions`, answered later by a decision that names
both; or a rejection on the record.

The commit that implements a change names its ID in the message. That link
lives in git, where history belongs; the validator does not read it.

## Defects

A defect is the system not doing what its specification says. Raised
during development or in production, it is the corrective maintenance of
14764.

| Field | Holds |
|---|---|
| `id`, `title` | `DEF-7`, and one line |
| `reportedBy`, `reported` | the role, and the date |
| `phase`, `environment` | where it was found: `development`, `acceptance` or `production`, and the environment key, required from acceptance on |
| `against` | the build an acceptance remark is about: `version`, and when known `digest` and `build`; the environment is the defect's own. Required in the acceptance phase |
| `seenAt` | the pointers the tester copied from the build's trace; checked to resolve while the defect is reported or confirmed |
| `observed`, `expected` | what the tester saw and expected, in their words. Required in the acceptance phase |
| `severity` | `critical`, `major`, `minor` or `cosmetic`: how badly it stops the system from meeting its requirements |
| `violates` | the requirement IDs, or `#/` pointers to the design elements, it breaks |
| `test` | the test in `tests/` that shows it is fixed: it fails before the fix and passes after |
| `incidents` | the incidents it caused, by ID |
| `duplicateOf` | for a duplicate, the defect it repeats |
| `change` | for one that is not a defect, the change request it became |
| `release` | the version the fix shipped in |
| `status` | below |

| From | To | Trigger |
|---|---|---|
| reported | confirmed, not-a-defect, duplicate | triage against the specification |
| confirmed | fixed | the fix is merged and `test` passes |
| fixed | released | a release record includes it |

`not-a-defect` is the answer when the system does what the specification
says and the reporter wanted something else; that is a change request, and
the defect names it under `change`. Triage against the specification is the point of
keeping one: a defect is measured against a requirement, not against what
someone expected.

A defect that only an incident in production found needs a test that
reproduces it before it can be fixed, so the same defect cannot come back
unseen. The test is an ordinary test of the specification, red or golden,
and it verifies the requirement the defect violates.

## Releases and versions

The system's version is the specification's `info.version`, a Semantic
Versioning 2.0.0 version. The specification is what clients, deployers and
testers rely on, so a version that describes it is the one that tells them
what changed.

What counts as the public interface of rules 6 to 8 of SemVer, for a
SpecArch specification: the paths and their operations, the commands with
their arguments and exit statuses, the channels and their messages, the
routes of the pages, and the settings a deployer gives values to, with the
fields of every entity and enum they carry.

| Impact | When |
|---|---|
| `major` | a part of the public interface is removed or changes so that a client written for the previous version breaks (rule 8) |
| `minor` | something is added to the public interface and nothing a client relies on changes (rule 7) |
| `patch` | nothing in the public interface changes: a defect fix, or a change inside the system (rule 6) |

Before 1.0.0 the step for a `major` change is the minor number: 0.3.0
after 0.2.x. SemVer rule 4 says that in major version zero anything may
change at any time, so the standard itself asks for no step there, and a
rule that asked for none would check nothing for a young system. The
minor number is the step Cargo and npm's caret ranges already treat as
breaking under 1.0.0, so a client that pins `^0.2` is protected the way
`^1.2` protects one after 1.0.0. A `minor` or `patch` change before 1.0.0
needs the patch step.

Versions are ordered by SemVer's precedence (rule 11): major, minor and
patch as numbers, and a version with a pre-release tag below the same
version without one.

A release record holds `version` (its file name), `status` (planned,
released or withdrawn), the `date`, the change requests and defects it
`includes`, the `specificationVersion` (`info.version` at release, equal to
`version`), the version of each implementation file
(`implementations: { go: 1.4.0 }`), the commissioning records of the run
that accepted it, and an optional `commit`.

While a release is being built, `info.version` carries its version with a
pre-release tag (rule 9), such as `1.5.0-dev`, and a release record with
status planned exists for `1.5.0`. On release the tag is dropped in the
same commit that sets the record to released.

Version N+1 relates to version N through two things. The release record of
N+1 says what it carries. Git holds both specifications, one tag per
release, and `specarch diff <old> <new>` compares them: it lists what was
added, changed and removed, classifies each by the table above, and checks
that the release's version step is at least as large as the largest
change, and that every changed element is named in the `affects` of a
change request or the `violates` of a defect the release includes. The
validator, which sees one version at a time, cannot make either check.

### The diff verb

`specarch diff <old> <new>` takes two specification folders. The old one
is normally the previous release's tag checked out on its own
(`git worktree add ../v1.4.0 v1.4.0`), or for a second approval the
`commit` of the approval record checked out the same way, the new one
the working tree. Both
are validated first, and the errors of a specification that has them are
printed; it is compared as far as it can be read, and the command then
exits 1 whatever the checks find (ADR-065). The records read are the new one's: the
`records/` beside the new folder. The release is the record of the new
`info.version` with any pre-release tag dropped, so `1.5.0-dev` is checked
against `records/releases/1.5.0.yaml`, and the step is measured from the
old `info.version`.

What is compared is one element at a time: each named object of a section
(`#/entities/Loan`, `#/requirements/LIB-5`, `#/tests/borrow-limit`), each
operation (`#/paths/~1loans/post`), each source, and each section that
is one object (`#/caller`, `#/session`, `#/release`). A section is one
object when the meta-model's schema defines it with properties of its own
rather than as a map of named elements, so a change inside it is listed
once, at the section, never by the key that changed. `info`, `stages`,
`specarch` and `stakeholdersComplete` are not compared: the version
always changes, the stages are layout, and the confirmation of the
stakeholder list is the list's own record.

The public interface of the table above is, element by element: every
operation, command, channel and setting; the `route` of every page; and
every entity and enum one of those reaches through `$ref`, directly or
through another entity. Every other element is inside the system, so any
change to it is `patch`.

A public element that is added is `minor` and one that is removed is
`major`. A public element that changes takes the largest impact of its
changes, each found by these rules, in this order:

| Change | Impact |
|---|---|
| a descriptive key: `description`, `summary`, `title`, `why`, `cites`, `examples`, `satisfies`, `verifies`, `origin`, `decidedIn`, or one starting `x-` | `patch` |
| a value added to an `enum` list, or a name removed from a `required` list | `minor` |
| a value removed from an `enum` list, or a name added to a `required` list | `major` |
| in a list whose items each have a `name` (parameters, arguments, options), an item added | `minor`, or `major` when it has `required: true` |
| in such a list, an item removed | `major` |
| a key added | `minor`, or `major` when the key is `required` and its value is not false |
| a key removed | `major` |
| any other value or list that differs | `major` |

The last row is cautious on purpose. A schema bound that moves, such as a
`maxLength` that grows, keeps old clients working when it bounds what they
send and breaks them when it bounds what they receive, and the diff
cannot tell which side of the interface a schema is on. A change it cannot
show to be safe is called `major`, with the reason printed, so a person
decides; calling it `minor` would let a breaking release through unseen.

Standard output is the change list, one line per element in pointer
order, `<impact> <added|changed|removed> <pointer>`, followed for a
changed public element by the change that decided its impact; then one
line per failed check, starting `error:`. The checks:

- `version`: the release's version is after the old one, and steps from
  it by at least the largest impact in the list, with the step before
  1.0.0 as above; the line names the version to release instead. Left
  out when both folders carry the same `info.version`: the approval's
  commit checked out beside the working tree, inside one pre-release
  during a round of acceptance (`docs/acceptance.md`, step 8); the release
  record of that version is still required and `covered` still runs.
  Not left out when a release record beside the old folder marks that
  version released: a released version is never given to another
  release, so the line names the version to step to, even with no
  element changed.
- `covered`: every element in the list is named by an entry of the
  `affects` of a change request, or of the `violates` of a defect, that
  the release includes. An entry names an element when one of the two
  pointers is a prefix of the other, and a requirement ID names
  `#/requirements/<ID>`. When the release includes an ID kept in a
  tracker, whose `affects` the diff cannot read, an element no record
  names is printed as a `warning:` line instead of an error.

The exit status is 0 when every check passes, 1 when one fails, there is
no release record for the new version or a specification has errors, and
2 on a usage error or a folder that cannot be read.

## Operation

Operation (12207, 6.4.12) is a stage of the specification only as far as
the flows above need it: what is watched on the live system, so that an
incident can say which promise it broke.

A new stage, `operation`, holds one section, `monitors`. A monitor says
what is measured, in which environment, the `objective` it must meet as
one verifiable sentence ("nine calls in ten answer within 300 ms over a
day"), and the requirements it `verifies`. It carries `why` and `cites`
like every element. The tool that measures, the query and where an alert
goes are implementation: the implementation file's deployments name, per
monitor, how that stack watches it.

An incident record holds `id`, `detected` (date), `environment`, the
`monitor` that caught it or, when no monitor did, the role that reported it
(`reportedBy`), a `summary`, the `impact`, `status` (open or resolved), and
the `defects` and `changes` that follow from it. A resolved incident that
leads to neither says why in `noChange`.

Rollback is already the deployment stage's `rollback`; an incident record
says whether it was used in `rollbackUsed`, true or false.

A commissioning record holds the `environment`, the `date`, the `version`
of the specification it ran against, the `build`, the `operator` as a
role, the `results` keyed by check name, each with `result` (pass, fail or
skipped) and a `note`, and the `signoff` with the role that signed and the
date.

## Ideas

An idea is one proposal for the specification, taken in before the
specification says it: from a conversation (`chat`), a row of a decision
table or a spreadsheet (`table`), a worked example (`example`), a passage
of a document (`document`), code or a database (`code`), a transcribed
recording (`voice`), a review comment (`review`) or a guided
walkthrough, a step-by-step interview over the specification
(`walkthrough`), the idea's `inputMode`. A change request asks for an approved specification to be
different; an idea comes before the specification says anything, so the
two are kept apart (ADR-196).

An idea record holds `id`, a one-line `statement`, `raised` (date),
`raisedBy` when a person gave it, `inputMode`, `cites` (citations of
declared sources, as an element cites them) or `location` (where in what
it came from: a conversation's file and turn, a table's row), `about` (a
requirement ID or a `#/` pointer), the proposed `text` and its `status`.
A person sets the status; a model or an importer only proposes:

| Status | Means |
|---|---|
| `proposed` | taken in, not yet looked at |
| `discussed` | talked over, not decided |
| `accepted` | its text taken into the specification; `decision` with outcome accepted, and `became.decision` when it was a choice recorded as a decision |
| `rejected` | nothing taken in; `decision` with outcome rejected and the reason in `why` |
| `question` | turned into an open question a stakeholder decides; `became.question` names it |

`became` names, each by ID, the `decision`, `question`, `change` or
`defect` the idea turned into. A decision never names the idea it came
from, since the specification never points at its records; `specarch
decision why` and `decision rests` read the ideas and print `from idea`
and their IDs on each decision's line.

An idea about an element the specification does not have yet points where
it would go: under an element that exists, or `#/<section>/<name>` under a
section of the meta-model, `#/algorithms/reservationFee`. `about` is
checked only while the idea is open (proposed, discussed or question): a
decided idea is history, and the element it was about may be renamed or
removed later.

## Communications, sessions, test sessions and deploys

Requirements come out of conversations: a meeting, a chat message, an
email, a call. The analyst types into an agent's chat what was asked and
what was answered, and the record of it is kept beside the specification
like the other records, so that who said what and when is traceable,
cited by the decision it led to, and shown before a stakeholder objects at
acceptance (ADR-220). The agent writes the record with `specarch log`,
which takes every field as an option and asks for the ones it was not
given; it never fills in who, when or what was said.

A communication record holds `id`, `direction` (`in`, said by the
stakeholder to the project; `out`, said by the project to the
stakeholder), `from` and `to` (roles), `person` (a label for the person on
the stakeholder's side when the role alone does not say who; a document
for everyone leaves it out), `at` (an instant with its offset, RFC 3339,
`"2026-10-31T10:15:00+07:00"`), `channel`, `type`, `words` (`form`:
`verbatim` or `summary`, and `text`), `reply` for a question the
stakeholder asked, `recordedBy` (the role that wrote it down), `session`
(the session or test session it was said in), `source` (the interview it
belongs to), `evidence` and `links`.

| Key | Values |
|---|---|
| `channel` | `meeting`, `chat`, `email`, `call`, `document` |
| `type` | `answer`: to a question of the specification, which `links.questions` names; `question`: the stakeholder asked, `reply` is what was said back; `request`: for the system to be different, which becomes or links a change request or an idea; `information`; `objection` |
| `evidence` | a list, each `path` under `records/` (named from there, `evidence/COM-12-chat.txt`), `mediaType` and `sha256` (`sha256:` and 64 hex digits); a record without it is valid and reads in the documents as recorded without evidence |
| `links` | `questions` (open, or answered by a decision), `decisions`, `elements` (requirement IDs and `#/` pointers), `changes`, `defects`, `ideas`, each a list of IDs |

A session record is a meeting or a call: `id`, `title`, `channel`, `start`
and `end` (instants), `invited` and `present` (roles; who was absent is
`invited` minus `present`, derived, never written), `recordedBy`,
`summary`, `source`, `evidence` and `links`. A test session record adds
`level` (`sit`, `uat`, `other`), `environment`, `version` and `build`
tested, and `result` (`passed`, `failed`, `incomplete`); the remarks that
became change requests or defects are its `links`. A deploy record is one
installation: `id`, `version`, `environment`, `at`, `by`, `build`,
`result` (`succeeded`, `failed`, `rolled-back`), `note`, `evidence` and
`links`; a release record stays what it is, the version that was made,
while a deploy is each time it was installed somewhere.

Every instant on these records carries its offset, as RFC 3339 writes it,
because the person typing knows what the clock read where they were; the
records that carry a date alone (a change's `raised`, a release's `date`)
keep it, and the timeline places such an event at the start of its day
in the specification's `timeZone`.

The validator checks the links (`record_ref`), the evidence files and
their hashes (`evidence`), the records a citation names (`record_cited`)
and, from the first day, warns at a stakeholder nobody heard
(`unheard`): a role an accepted requirement needs, through its needs or
`ownedBy`, or that a page of an approved specification is for, while no
communication names it as `from` or `to`, no session or test session
lists it `present`, no interview source lists it among its `participants`
and no decision is `decidedBy` it. The warning names the role and the
requirements and pages, so the risk of that role objecting first at the
user acceptance test shows early. While no communication, session or
test session record is kept yet, every such role is unheard, and the
warning adds that none is kept yet and to start by logging the first
conversation. `specarch approve` reads the same definition of heard: it
refuses a `--by` role never heard, and an approval record's `session`
names the session, test session or communication record in which the role
read the documents, which must list it (`approval_session`, ADR-239).

## Test runs

A test session says that people tested a build and how it went; a test
run says which test passed and which failed on a build, as the runner
reported it (ADR-230). Most runners write, or convert to, a JUnit XML
file. Put it under `records/`, such as `records/evidence/TR-4-junit.xml`,
and record it:

    specarch log test-run --results records/evidence/TR-4-junit.xml \
      --environment staging --version 1.3.0 --build git:4f2a9c1 \
      --at 2026-11-03T14:05:00+07:00 --by tester spec

The record, `records/test-runs/TR-4.yaml`, holds `environment`, `version`
(a release record, when the build is one), `build`, `digest` (the
specification's digest the build was generated from, as the approval
keeps it), `at` with its offset, `by` (the role that ran it), the results
file as `evidence`, and `results`: one per testcase in the file's order,
each with its `name` as the file writes it, the `test` it maps to,
`outcome` (`passed`, `failed`, `error`, `skipped`), `message` and the
`defect` it opened. Nothing else is read from the file: its timestamp has
no offset, and its hostname is no environment of the specification.

A testcase maps to a test when its name, cut at the first `/` and with a
trailing argument list such as `()` taken off, is the test's name, or `Test` or `test` and the
name in Pascal case (`TestReturnLate` and `testReturnLate()` for
`return-late`, as the Go and Swift test generators name them), or begins
with the name and a colon (`return-late: operation returnLoan, golden
scenario`, the display name). The generated tests of an algorithm's or a
call mapping's worked examples have no entry under `tests`: a testcase
named as one of them (`TestAlgorithmLateFee/returned on time`,
`testMappingReturnLoanFeeLedgerPostChargeSent(...)`, `algorithm lateFee:
worked examples`, `mapping of returnLoan's call to feeLedger postCharge
...`) names under `element` the algorithm (`#/algorithms/lateFee`) or the
path of the operation (`#/paths/~1loans~1{loanId}~1return`), and no
`test`; the validator checks that pointer resolves, and a worked example's
failure opens no defect. A testcase that maps to nothing, or to two, is
kept without `test` or `element`, printed as `unmapped: <name>: <why>`,
and warned by the validator (`test_unmapped`) until someone writes its
`test` or `element` or the specification gains the test. `specarch log
test-run` and the testruns document place a test on its element by the
one function, `generate.TestElement`.

A failure opens a defect only when asked: `--open-defect <test>`, with
`--severity` and `--phase`, writes `records/defects/DEF-<n>.yaml`,
reported by the run's role, violating the requirements the test verifies
(or the element it is about when it verifies none), naming the test, with
`observed` from the failure's message and `expected` from the test's
`then`; at acceptance its `against` is the run's version, digest and
build. A test fails for a flaky host as well as for a fault, so the person
who imports the run decides which failures are defects.

## Work packages

A work package is one piece of the delivery that a programmer, a team or
an agent takes as a whole; a tracker may call it an epic or a batch
(ADR-242, ADR-245). It is a record, not part of the specification,
because it changes when someone is ill or finishes early while the
system it builds does not, as release records are kept apart for the
same reason.

    specarchRecord: "1.0.0"
    kind: work-package
    id: WP-3
    release: 1.0.0
    title: Lend and return a book
    requirements: [LIB-4, LIB-5, LIB-9]
    after: [WP-1, WP-2]
    assignedTo: alex
    status: planned
    effort: { estimatedHours: 24 }
    why: Lending needs the member and catalogue entities of WP-1 and WP-2.

`requirements` is its only content, by ID: its design elements are those
that satisfy them and its tests those that verify them, so naming either
would say the same thing twice. `after` names the packages that must be
done first. `assignedTo` is the name of a person or a team, the one detail
of a person a record holds, and the documents for everyone leave it out.
`status` is `proposed`, `planned`, `ready`, `in-progress`, `done` or
`withdrawn`; `ready` and `done` are checked, as QA's entry and exit
criteria. `effort` has the change request's shape, `estimatedHours` and
`spentHours`.

A chain of `after` links that comes back to its package is an error,
`work_package_cycle`. Every other rule is a warning, and none applies to a
withdrawn package:

- `work_package_order`: an element that satisfies one of its requirements
  names another element, by the references `specarch model` lists, and
  only packages outside its `after` chain build that element. A
  one-to-many or many-to-many relation does not count, since the related
  rows hold the key; an element no package builds is unplanned, not out of
  order.
- `work_package_overlap`: two packages hold one requirement; split it.
- `work_package_release`: the requirement's `release` is not the package's.
- `work_package_unconfigured`: a requirement adds a setting (one that
  satisfies it, or one an element satisfying it names, such as a
  process's configuration) that is not secret, has no default and that no
  deployment gives a value; warned once some deployment gives any setting
  a value.
- `work_package_not_ready`, on a package marked `ready`: a requirement not
  accepted or without acceptance criteria, an open question on an element
  that satisfies one, or `work_package_order`.
- `work_package_unverified`, on a package marked `done`: a golden or red
  test of its requirements has no passed result in the test-run records.

`specarch document progress` adds a Work packages section once a package
is recorded: one row per package with what blocks it, and the accepted
requirements of a planned release that no package holds, as unplanned.
The test plan adds Tests by work package, so QA tests each package as it
lands.

`specarch plan` works the packages (ADR-246):

- `specarch plan <folder>` proposes packages for the accepted requirements
  of each planned release that no package holds (`--release <version>`
  for one release, with the accepted requirements that name none).
  Requirements met by a common element go together, groups that need each
  other become one, and each comes after the package that builds what its
  elements need. Each is written as a record with status `proposed`; a
  person accepts it by setting `planned`, or splits or merges it first.
- `specarch plan --next <folder>` prints the first planned or ready package
  whose `after` packages are done and that the readiness check
  (`work_package_not_ready`, `work_package_order`) passes, or what each
  waits on.
- `specarch plan --brief WP-3 <folder>` prints one page for whoever takes
  the package, a person or an agent: whether it can start, its
  requirements with their acceptance criteria, the elements to build, the
  tests that must pass, the goals it serves, what is out of scope near it,
  the quality goals in rank order, and the settings, migrations, jobs,
  processes and monitors it changes in operation.
- `specarch plan --export csv|json <folder>` prints the packages for a
  tracker; `--import <file>` reads the tracker's file back. The
  specification owns `title`, `release`, `after` and `requirements`, the
  tracker `status`, `assignedTo` and `effort`: the import writes the
  tracker's fields and warns, with both values, at a field of the
  specification the file changes.

## Stack-neutral and stack-specific

| In the specification or the records (stack-neutral) | In the implementation file (one stack) |
|---|---|
| change and defect statuses, `affects`, `impact`, `severity` | the tracker's URL template, when it is not a declared source |
| monitors, their objectives and environments | the monitoring tool, the query, alert routes |
| release versions and contents | the pipeline that builds and ships, image tags, the host |
| incident records | runbooks with commands |

## What the validator will check

Each rule reports against the record file and line it is about, as an
error unless it says warning.

| Rule | Checks |
|---|---|
| `record_name` | a record's file name equals its `id`, its `version` for a release or an approval, or its date and environment for a commissioning run, and it sits in the folder of its kind |
| `record_ref` | every role is a stakeholder of the specification; every requirement ID, `#/` pointer, test, environment, monitor, source, decision and question a record names resolves (a question a decision answers counts, and an idea's `about` is read as the Ideas section says); every change, defect, incident, release, commissioning run and work package it names is a record (a test run's version and each result's test and defect among them), or a change or defect whose prefix is that of a declared change-set or defect-set; the environment a change or defect from acceptance names under `against` is an environment, a `seenAt` pointer resolves while the record is open, a question a proposed or analysed change names is open or answered, and an answer record links a question or a change request; an approval's `session` is a session, test session or communication record, of exactly one of those kinds (ADR-239). A requirement's `release` is a release record that is planned or released. A change's `affects` belong to `change_applied`, a defect's `duplicateOf` to `defect_duplicate` and a commissioning run's checks to `commissioning_record` |
| `change_applied` | for a change that is implemented or released, every `adds` and `changes` reference resolves and every `removes` reference does not (a removed requirement may instead stay with status retired); for one still open (proposed, analysed or approved), `changes` and `removes` resolve, and an `adds` that already resolves is a warning. A requirement of an external set is taken as resolving and never as removed, since the validator cannot read the set |
| `change_decision` | a change that is approved, implemented or released has a `decision` with outcome approved; a rejected one has outcome rejected |
| `change_answered` | on a decision whose `answers` name a change request (a change record, or an ID of a declared change tracker; every other ID under `answers` is a question's): an accepted decision answers a change whose decision is approved, taken by the role `decidedBy` names (ADR-221). A proposed decision may answer a change still analysed |
| `defect_test` | a fixed or released defect names a `test` that verifies a requirement the defect violates, or whose subject (its operation, command, page or entity) is the element a violated `#/` pointer points into |
| `defect_duplicate` | a duplicate names a defect that exists and is not itself a duplicate |
| `release_contents` | a released release includes only changes that are implemented or released and defects that are fixed or released; a change or defect with status released names a released release that includes it, and one that a released release includes and whose status is released names that release |
| `release_bump` | a released version steps from the previous released version by at least the largest `impact` of what it includes, a defect counting as patch, with the step before 1.0.0 as above; withdrawn and planned releases are left out, and so is an ID of a tracker, whose impact the validator cannot read |
| `release_version` | once a release is released, `info.version` is the newest released version, or a later version with a pre-release tag whose release is planned; and a release's `specificationVersion` is its `version` |
| `incident_link` | a resolved incident links to a defect or a change, or says `noChange` (warning) |
| `idea_decision` | an accepted idea has a `decision` with outcome accepted; a rejected one has outcome rejected |
| `idea_question` | an idea whose status is question names the question under `became` |
| `evidence` | each file a record names as evidence is under `records/` and still has the SHA-256 the record holds; the message gives the hash the file has now |
| `record_cited` | a citation that names a communication record names one that exists and is an answer or information (a request, a question or an objection settles nothing by itself); a decision that answers questions or change requests cites an answer that links one of them, said by the role `decidedBy` names |
| `unheard` | a warning, at the stakeholder, from the first day: a role an accepted requirement needs or an approved specification's page is for, while no record, interview or decision shows it was heard; names the role and the elements; while no communication, session or test session record is kept, every such role is unheard and the warning says to start by logging the first conversation |
| `approval_session` | an approval's `session` names a session or test session that lists the approving role under `present`, or a communication from or to it; one that does not is an error, as `specarch approve --session` refuses it (ADR-239) |
| `test_unmapped` | a warning, at the result: a result of a test run names no `test` and no `element`, since its testcase maps to none or to two; the outcome counts for no element or requirement until its test or element is named |
| `commissioning_record` | a commissioning record's results name checks that exist, and its version is a release's |
| `work_package_cycle` | a work package's `after` chain does not come back to it; an error at each link on a cycle (ADR-245) |
| `work_package_order`, `work_package_overlap`, `work_package_release`, `work_package_unconfigured`, `work_package_not_ready`, `work_package_unverified` | warnings at a work package that is not withdrawn, as the Work packages section says (ADR-245) |

`monitors` adds no new rule: a monitor's `environment` uses the existing
`environment` rule, its `verifies` the existing `requirement` rule, and the
traceability warning counts a monitor as verifying the requirements it
names.

## What the documentor will make

Five targets join `DocumentTarget`, after the first set of documents:

- `changes`: the change and defect register. A table of the change
  requests and one of the defects, open items first (a change that is
  proposed, analysed or approved, a defect that is reported or confirmed),
  then the done ones, then the ones closed without a change; within each
  group by ID. After each table, one paragraph per item: who raised it and
  when, its type and urgency or its severity, for a remark from acceptance
  the build it is against, where it was seen and what was observed and
  expected, its reason and cause, the questions its analysis raised, what
  it affects or violates, the test that shows a fix, and the decision with
  its why. Under each open change request, what it reaches in the
  specification as it is now (`docs/acceptance.md`, section 4): the
  elements its pointers name, the tests about them, the pages,
  operations, commands and channels that read an entity or enum among
  them, the code targets whose `reads` take a section it touches, the
  documents that show one, and the approval it voids. Every other
  document shows an open change request at the element it names, beside
  the open questions.
- `releases`: release notes, newest first by SemVer's precedence. For each
  version its status and date, then what it includes, grouped as added,
  changed, removed (from the `affects` of each change) and fixed (the
  defects), each with the phase it was raised in and, for a change, its
  cause; an included ID kept in a tracker listed apart; the release's
  changes counted by cause, so a release with many omitted, wrong or
  unheard says the requirements work left gaps and one with many changed
  says only that the need moved; then the specification and
  implementation versions, the commissioning runs that accepted it and
  the commit.

- `communications`: the communication history. Every communication,
  session and test session in time order, each with its direction,
  parties, channel, instant, words marked verbatim or in summary, reply,
  evidence or the mark that it has none, and what it touches; then each
  stakeholder's history, one never heard said so; then each question,
  decision and element's.
- `timeline`: every event in one table in time order, from the records and
  the specification's decisions: communications, sessions, test sessions,
  test runs, deploys, releases, commissioning runs, incidents, defects,
  change requests raised and decided, ideas raised and decided, decisions and
  approvals, each with its instant or date, what it says and what it
  links; then the same events by stakeholder, by requirement, decision
  and element, and by release. An event with a date alone is placed at
  the start of its day in the specification's `timeZone`; one with no
  date yet comes last.

- `testruns`: the test runs and their trend. Every run oldest first with
  its environment, version, build and its passed, failed, errored,
  skipped and unmapped results; then the failures per element (the
  element each test is about) and per requirement (each test's
  `verifies`), one column per run, a cell counting the failed and errored
  results of those tests in that run, and on an element's row those of
  the results naming it as their `element`, and a dash when none of them
  ran, with the open defects on each; then the results that map to no
  test; then each run's results. With `--audience external` a result
  whose test, that test's element, or whose element is internal is left
  out and counted, and the unmapped results are counted, not named. The timeline places each run at its instant.
- `progress`: the progress report, from the specification and the records
  (ADR-235). The elements of each stage by section; the open questions by
  priority and by the role that decides them, a priority that is not must,
  should or could in a column of its own and named, and a question with no
  `decidedBy` on a row that says so; each role warned unheard;
  whether a role has confirmed the stakeholder list complete; each change
  request with the hours estimated and spent it records, `missing` where
  it records none, each column summed over the requests that record it
  and the requests with no effort named; and a burn-up, one point per
  release in version order, of the distinct elements the included change
  requests name under `affects` adds and changes, each as the element it
  names, a reference to what the size does not count (a question, an
  extension key, an element the specification does not hold) named with
  why and left out, cumulative, approved
  once the request is approved and generated once it is implemented or
  released, beside the elements the specification holds now. It makes no
  average, forecast or filled-in figure.

All five read the records beside the specification, name the records folder
in their generated-from header, and are never drafts: an open question is
about the specification, and these are made from what happened. For the
same reason they are not rows of the open questions document's Outputs
table, which says what can be made from the specification now.

The rule that documents carry no change-log text is about documents made
from the specification, which describe the system as it is. These five are
made from records, which are history by nature, so they read as history;
that is what they are for.

## What this changes in the stage design, and why

- A seventh stage, `operation`, after `commissioning`, with the section
  `monitors`. 12207 places operation after transition and validation, and
  a monitor is a promise about the live system, like a requirement, so it
  belongs in the specification. This touches the stage list and the
  section map in both validator builds, the design schema, `docs/stages.md`
  and `docs/conventions.md`.
- Two new source kinds, `change-set` and `defect-set`, beside
  `requirement-set`, so an external tracker is declared the one way it is
  declared today.
- The commissioning record becomes one kind of record file,
  with the shape `docs/conventions.md` already gives it, under the new
  record schema. No file in the repository holds one yet, so nothing moves.
- Nothing else in the stage design changes. In particular no element
  gains a back-reference to the changes or defects that touched it.

## Implementation items

In order; each changes the specification of `specarch` first, both
validator builds where it adds a rule, and the conformance cases.

1. The operation stage: `operation` and `monitors` in the schema and both
   loaders, the traceability warning counting monitors, the implementation
   file's per-monitor entry, `docs/stages.md` and `docs/conventions.md`,
   and monitors in SpecArch's own specification and library-lending.
2. Records: the record schema, reading `records/` beside a specification in
   both builds, and the rules `record_name`, `record_ref`,
   `change_applied`, `change_decision`, `defect_test`, `defect_duplicate`,
   `incident_link` and `commissioning_record`, with the source kinds
   `change-set` and `defect-set`, and example records in library-lending.
3. Releases: the rules `release_contents`, `release_bump` and
   `release_version` in both builds, and release records for SpecArch's
   own versions.
4. `specarch diff <old> <new>`: the change list, the classification by the
   version rule, and the two checks against the release records. Go only,
   like the other verbs.
5. The documentor targets `changes` and `releases`, after the first set
   of documents.
