# After commissioning: changes, defects, releases and operation

A specification describes a system as it is now. After commissioning the
system keeps changing: a stakeholder asks for something new, someone finds a
defect, a release goes out, the live system misbehaves. This document is the
design of how SpecArch records that life, during development and in
production, without turning the specification into a change log. The
operation stage, the records with their rules, the release rules, the diff
verb and the two documents made from the records are built. The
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
  once. If you write them into the specification, each leaves a trail of
  what used to be. A specification that grows with every event is a change
  log, which `docs/principles.md` forbids.
- If it describes what is true of the system now, it belongs in the
  specification. A monitor and its threshold describe the live system the
  way a requirement does, so they are specification.

The stage design already applies this rule to commissioning. The results of
a run are records under `records/commissioning/`, because a design file
rewritten after every run would be a log.

So change requests, defects, releases and incidents are records. The
specification never points back at them: no element carries a list of the
changes that touched it. That list would be a change log under another name,
and the documentor can compute it from the records, which point forward into
the specification. There are two exceptions. A citation: a decision or an
element may cite a communication record, what a stakeholder said, with
`record` in place of `source`. The reason is that what was said is where the
element came from, as a source is (ADR-220). A decision also names the
change request that it settles under `answers`, as it names the question it
answers. The request is part of the account of the specification of why an
element is as it is (ADR-221, `docs/acceptance.md`).

## Records

Records live in `records/` beside the specification's folder, one file per
record, in a folder per kind. A specification in `project/spec/` keeps its
records in `project/records/`. A `records/` folder inside the folder of the
specification is a layout error, because everything in that folder is
specification.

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
walking the folders, and the validator checks the two agree.
`specarch approve` writes an approval (`docs/conventions.md`, Approval
records), and it is checked like the others.

A record points into the specification in one of two ways. You name a
requirement by its ID, `LIB-5`, as `satisfies` names it. Everything else is
a `#/` pointer into the merged specification: `#/entities/Loan`,
`#/tests/borrow-limit`, `#/environments/production`,
`#/configuration/LATE_FEE`. A list that can hold several kinds of element
does not allow a bare name. `production` could be an environment, a test and
a setting at once. A reference that could mean two things is an error under
`docs/principles.md`. A field that holds one kind of element (a defect's
`test`, an incident's `monitor`) takes the bare name, as `environment` does
in the specification.

A record names people only by role: a stakeholder key of the specification,
such as `head-librarian`, never a person's name. It holds no host secret, no
customer data and no personal data. The schema enforces the role (a role
field must be a stakeholder key, checked as a reference). The same reasoning
as the `secret_value` rule applies to the rest: more people read and copy
records than a ticket system.

A project that keeps change requests or defects in an external tracker does
not copy them into records. It declares the tracker under `sources`, the way
it declares an external requirement set today. There are two more kinds,
`change-set` and `defect-set`, each with a `prefix`. A release then lists
`JIRA-120` and the validator resolves it to the tracker, as it resolves
`JIRA-12` in `satisfies` now. One tracker that holds several kinds is
declared once per kind; the prefixes may be the same.

## Change requests

A change request asks for the system to be different. That is a new
capability, a change to one, a removal, or an adaptation to a new
environment. It can be raised during development or in production.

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

Analysis is a status of its own, because an approval without a written
impact is the usual way a small request breaks an interface.

A change from acceptance ends in one of three ways (`docs/acceptance.md`,
section 3). The first is a decision record of the specification that names
it under `answers`, with `decidedBy` the role that approved it. The elements
that it changes carry `origin: decided` and `decidedIn`. The second is an
open question that the change names under `questions`. A decision that names
both answers it later. The third is a rejection on the record.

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
says and the reporter wanted something else. That is a change request, and
the defect names it under `change`. Triage against the specification is the
point of keeping one: a defect is measured against a requirement, not
against what someone expected.

A defect that only an incident in production found needs a test that
reproduces it before you fix it. Then the same defect cannot come back
unseen. The test is an ordinary test of the specification, red or golden,
and it verifies the requirement the defect violates.

## Releases and versions

The system's version is the specification's `info.version`, a Semantic
Versioning 2.0.0 version. The specification is what clients, deployers and
testers rely on, so a version that describes it is the one that tells them
what changed.

Rules 6 to 8 of SemVer count these as the public interface of a SpecArch
specification. They are the paths and their operations, and the commands
with their arguments and exit statuses. They are the channels and their
messages and the routes of the pages. They are the settings that a deployer
gives values to, with the fields of every entity and enum that they carry.

| Impact | When |
|---|---|
| `major` | a part of the public interface is removed or changes so that a client written for the previous version breaks (rule 8) |
| `minor` | something is added to the public interface and nothing a client relies on changes (rule 7) |
| `patch` | nothing in the public interface changes: a defect fix, or a change inside the system (rule 6) |

Before 1.0.0 the step for a `major` change is the minor number: 0.3.0 after
0.2.x. SemVer rule 4 says that in major version zero anything may change at
any time. So the standard itself asks for no step there, and a rule that
asked for none would check nothing for a young system. Cargo and the caret
ranges of npm already treat the minor number as the breaking step under
1.0.0. So a client that pins `^0.2` is protected the way `^1.2` protects one
after 1.0.0. A `minor` or `patch` change before 1.0.0 needs the patch step.

SemVer precedence (rule 11) orders versions: major, minor and patch as
numbers. A version with a pre-release tag is below the same version without
one.

A release record holds `version` (its file name), `status` (planned,
released or withdrawn), the `date` and the change requests and defects that
it `includes`. It holds the `specificationVersion` (`info.version` at
release, equal to `version`) and the version of each implementation file
(`implementations: { go: 1.4.0 }`). It holds the commissioning records of
the run that accepted it, and an optional `commit`.

While a release is being built, `info.version` carries its version with a
pre-release tag (rule 9), such as `1.5.0-dev`. A release record with status
planned exists for `1.5.0`. On release the tag is dropped in the same commit
that sets the record to released.

Version N+1 relates to version N through two things. The release record of
N+1 says what it carries. Git holds both specifications, one tag per
release, and `specarch diff <old> <new>` compares them. It lists what was
added, changed and removed, and classifies each by the table above. It
checks that the version step of the release is at least as large as the
largest change. It also checks that the `affects` of a change request names
every changed element, or the `violates` of a defect that the release
includes does. The validator, which sees one version at a time, cannot make
either check.

### The diff verb

`specarch diff <old> <new>` takes two specification folders. The old one is
normally the tag of the previous release, checked out on its own
(`git worktree add ../v1.4.0 v1.4.0`). For a second approval it is the
`commit` of the approval record, checked out the same way. The new one is
the working tree. `diff` validates both first and prints the errors of a
specification that has them. It compares it as far as it can be read, and
then exits 1 whatever the checks find (ADR-065). The records read are the
new one's: the `records/` beside the new folder. The release is the record
of the new `info.version` with any pre-release tag dropped. So `1.5.0-dev`
is checked against `records/releases/1.5.0.yaml`, and the step is measured
from the old `info.version`.

`diff` compares one element at a time. That is each named object of a
section (`#/entities/Loan`, `#/requirements/LIB-5`, `#/tests/borrow-limit`)
and each operation (`#/paths/~1loans/post`). It is also each source and each
section that is one object (`#/caller`, `#/session`, `#/release`). The
schema of the meta-model can define a section with properties of its own,
not as a map of named elements. Such a section is one object. So `diff`
lists a change inside it once, at the section, never by the key that
changed. `diff` does not compare `info`, `stages`, `specarch` or
`stakeholdersComplete`. The version always changes, the stages are layout,
and the confirmation of the stakeholder list is the record of the list
itself.

The public interface of the table above is, element by element: every
operation, command, channel and setting, and the `route` of every page. It
is also every entity and enum that one of those reaches through `$ref`,
directly or through another entity. Every other element is inside the
system, so any change to it is `patch`.

A public element that is added is `minor` and one that is removed is
`major`. A public element that changes takes the largest impact of its
changes, each found by these rules, in this order. A tick, the `verified`
or `x-verified` of an element, is no change: it says who read the element.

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

The last row is cautious on purpose. Some schema bounds move, such as a
`maxLength` that grows. Such a move keeps old clients working when the bound
limits what they send, and breaks them when it limits what they receive. The
diff cannot tell which side of the interface a schema is on. `diff` calls a
change that it cannot show to be safe `major`, with the reason printed, so a
person decides. Calling it `minor` would let a breaking release through
unseen.

Standard output is the change list, one line per element in pointer order,
`<impact> <added|changed|removed> <pointer>`. For a changed public element,
the change that decided its impact follows. Then there is one line per
failed check, starting `error:`. The checks:

- `version`: the version of the release is after the old one. It steps from
  it by at least the largest impact in the list, with the step before 1.0.0
  as above. The line names the version to release instead. This check is
  left out when both folders carry the same `info.version`. That is the
  commit of the approval checked out beside the working tree, inside one
  pre-release during a round of acceptance (`docs/acceptance.md`, step 8).
  The release record of that version is still required, and `covered` still
  runs. This check is not left out when a release record beside the old
  folder marks that version released. A released version is never given to
  another release. So the line names the version to step to, even when no
  element changed.
- `covered`: the release includes a change request whose `affects`, or a
  defect whose `violates`, names every element in the list. An entry names
  an element when one of the two pointers is a prefix of the other, and a
  requirement ID names `#/requirements/<ID>`. A release can include an ID
  that a tracker keeps, whose `affects` the diff cannot read. Then `diff`
  prints an element that no record names as a `warning:` line instead of an
  error.

The exit status is 0 when every check passes. It is 1 when a check fails,
when there is no release record for the new version or when a specification
has errors. It is 2 on a usage error or a folder that cannot be read.

## Operation

Operation (12207, 6.4.12) is a stage of the specification only as far as the
flows above need it. That is what is watched on the live system, so that an
incident can say which promise it broke.

A new stage, `operation`, holds one section, `monitors`. A monitor says what
is measured, in which environment and the `objective` that it must meet. The
objective is one verifiable sentence ("nine calls in ten answer within 300
ms over a day"). The monitor also names the requirements that it `verifies`.
It carries `why` and `cites` like every element. The tool that measures, the
query and where an alert goes are implementation: the implementation file's
deployments name, per monitor, how that stack watches it.

An incident record holds `id`, `detected` (date), `environment` and the
`monitor` that caught it. When no monitor did, it holds the role that
reported it (`reportedBy`). It also holds a `summary`, the `impact`,
`status` (open or resolved) and the `defects` and `changes` that follow from
it. A resolved incident that leads to neither says why in `noChange`.

Rollback is already the deployment stage's `rollback`; an incident record
says whether it was used in `rollbackUsed`, true or false.

A commissioning record holds the `environment`, the `date`, the `version` of
the specification it ran against, the `build` and the `operator` as a role.
It holds the `results` keyed by check name, each with `result` (pass, fail
or skipped) and a `note`. It holds the `signoff` with the role that signed
and the date.

## Ideas

An idea is one proposal for the specification, taken in before the
specification says it. Its source is one of these, which is the `inputMode`
of the idea. It is a conversation (`chat`), a row of a decision table or a
spreadsheet (`table`), or a worked example (`example`). It is a passage of a
document (`document`), code or a database (`code`), or a transcribed
recording (`voice`). It is also a review comment (`review`) or a guided
walkthrough, a step-by-step interview over the specification
(`walkthrough`). A change request asks for an approved specification to be
different. An idea comes before the specification says anything, so SpecArch
keeps the two apart (ADR-196).

An idea record holds `id`, a one-line `statement`, `raised` (date) and
`raisedBy` when a person gave it. It holds `inputMode`, and `cites`
(citations of declared sources, as an element cites them) or `location`.
`location` says where in what it came from, such as the file and turn of a
conversation. It holds `about` (a requirement ID or a `#/` pointer), the
proposed `text` and its `status`. A person sets the status; a model or an
importer only proposes:

| Status | Means |
|---|---|
| `proposed` | taken in, not yet looked at |
| `discussed` | talked over, not decided |
| `accepted` | its text taken into the specification; `decision` with outcome accepted, and `became.decision` when it was a choice recorded as a decision |
| `rejected` | nothing taken in; `decision` with outcome rejected and the reason in `why` |
| `question` | turned into an open question a stakeholder decides; `became.question` names it |

`became` names, each by ID, the `decision`, `question`, `change` or `defect`
the idea turned into. A decision never names the idea that it came from,
since the specification never points at its records. `specarch decision why`
and `decision rests` read the ideas and print `from idea` and their IDs on
the line of each decision.

An idea about an element that the specification does not have yet points
where it would go. That is under an element that exists, or
`#/<section>/<name>` under a section of the meta-model, such as
`#/algorithms/reservationFee`. `about` is checked only while the idea is
open (proposed, discussed or question). A decided idea is history, and the
element that it was about may be renamed or removed later.

## Communications, sessions, test sessions and deploys

Requirements come out of conversations: a meeting, a chat message, an email,
a call. The analyst types into the chat of an agent what was asked and what
was answered. The record of it is kept beside the specification like the
other records. So who said what and when is traceable. The decision that it
led to cites it. It is shown before a stakeholder objects at acceptance
(ADR-220). The agent writes the record with `specarch log`, which takes
every field as an option and asks for the ones it was not given. It never
fills in who, when or what was said.

A communication record holds `id` and `direction`. `in` means that the
stakeholder said it to the project, and `out` means the reverse. It holds
`from` and `to` (roles) and `person`. `person` is a label for the person on
the side of the stakeholder when the role alone does not say who. A document
for everyone leaves it out. It holds `at` (an instant with its offset, RFC
3339, `"2026-10-31T10:15:00+07:00"`), `channel` and `type`. It holds `words`
(`form`: `verbatim` or `summary`, and `text`), `reply` for a question that
the stakeholder asked and `recordedBy` (the role that wrote it down). It
holds `session` (the session or test session it was said in), `source` (the
interview it belongs to), `evidence` and `links`.

| Key | Values |
|---|---|
| `channel` | `meeting`, `chat`, `email`, `call`, `document` |
| `type` | `answer`: to a question of the specification, which `links.questions` names; `question`: the stakeholder asked, `reply` is what was said back; `request`: for the system to be different, which becomes or links a change request or an idea; `information`; `objection` |
| `evidence` | a list, each `path` under `records/` (named from there, `evidence/COM-12-chat.txt`), `mediaType` and `sha256` (`sha256:` and 64 hex digits); a record without it is valid and reads in the documents as recorded without evidence |
| `links` | `questions` (open, or answered by a decision), `decisions`, `elements` (requirement IDs and `#/` pointers), `changes`, `defects`, `ideas`, each a list of IDs |

A session record is a meeting or a call. It holds `id`, `title`, `channel`,
`start` and `end` (instants), `invited` and `present` (roles), `recordedBy`,
`summary`, `source`, `evidence` and `links`. Who was absent is `invited`
minus `present`, which is derived and never written. A test session record
adds `level` (`sit`, `uat`, `other`), `environment`, the `version` and
`build` tested, and `result` (`passed`, `failed`, `incomplete`). The remarks
that became change requests or defects are its `links`. A deploy record is
one installation: `id`, `version`, `environment`, `at`, `by`, `build`,
`result` (`succeeded`, `failed`, `rolled-back`), `note`, `evidence` and
`links`. A release record stays what it is, the version that was made. A
deploy is each time that version was installed somewhere.

Every instant on these records carries its offset, as RFC 3339 writes it,
because the person who types knows what the clock read there. The records
that carry a date alone (the `raised` of a change, the `date` of a release)
keep it. The timeline places such an event at the start of its day in the
`timeZone` of the specification.

The validator checks the links (`record_ref`), the evidence files and their
hashes (`evidence`) and the records that a citation names (`record_cited`).
From the first day, it warns at a stakeholder nobody heard (`unheard`). That
is a role that an accepted requirement needs, through its needs or
`ownedBy`, or that a page of an approved specification is for. The warning
applies while no communication names the role as `from` or `to`, and no
session or test session lists it `present`. It also needs that no interview
source lists it among its `participants` and no decision is `decidedBy` it.
The warning names the role and the requirements and pages, so the risk of
that role objecting first at the user acceptance test shows early. While you
keep no communication, session or test session record yet, every such role
is unheard. The warning adds that none is kept yet, and to start by logging
the first conversation. `specarch approve` reads the same definition of
heard. It refuses a `--by` role never heard. The `session` of an approval
record names the session, test session or communication record in which the
role read the documents. That record must list the role (`approval_session`,
ADR-239).

## Test runs

A test session says that people tested a build and how it went. A test run
says which test passed and which failed on a build, as the runner reported
it (ADR-230). Most runners write, or convert to, a JUnit XML file. Put it
under `records/`, such as `records/evidence/TR-4-junit.xml`, and record it:

    specarch log test-run --results records/evidence/TR-4-junit.xml \
      --environment staging --version 1.3.0 --build git:4f2a9c1 \
      --at 2026-11-03T14:05:00+07:00 --by tester spec

The record is `records/test-runs/TR-4.yaml`. It holds `environment`,
`version` (a release record, when the build is one), `build` and `digest`.
The `digest` is the digest of the specification that the build was generated
from, as the approval keeps it. It holds `at` with its offset, `by` (the
role that ran it), the results file as `evidence` and `results`. There is
one result per testcase in the order of the file. Each has its `name` as the
file writes it and the `test` it maps to. It has `outcome` (`passed`,
`failed`, `error`, `skipped`), `message` and the `defect` that it opened.
Nothing else is read from the file: its timestamp has no offset, and its
hostname is no environment of the specification.

A testcase maps to a test by its name, cut at the first `/` and with a
trailing argument list such as `()` taken off. The name can be the name of
the test. It can be `Test` or `test` and the name in Pascal case. The Go and
Swift test generators name `return-late` as `TestReturnLate` and
`testReturnLate()`. It can also begin with the name and a colon
(`return-late: operation returnLoan, golden scenario`, the display name).
The generated tests of the worked examples of an algorithm or a call mapping
have no entry under `tests`. A testcase named as one of them names the
element under `element` and no `test`. Examples are
`TestAlgorithmLateFee/returned on time`,
`testMappingReturnLoanFeeLedgerPostChargeSent(...)`,
`algorithm lateFee: worked examples` and
`mapping of returnLoan's call to feeLedger postCharge ...`. The element is
the algorithm (`#/algorithms/lateFee`) or the path of the operation
(`#/paths/~1loans~1{loanId}~1return`). The validator checks that the pointer
resolves, and a failed worked example opens no defect. A testcase that maps
to nothing, or to two, is kept without `test` or `element` and printed as
`unmapped: <name>: <why>`. The validator warns of it (`test_unmapped`) until
someone writes its `test` or `element`, or the specification gains the test.
`specarch log test-run` and the testruns document place a test on its
element by the one function, `generate.TestElement`.

A failure opens a defect only when you ask: `--open-defect <test>`, with
`--severity` and `--phase`, writes `records/defects/DEF-<n>.yaml`. The role
of the run reports it. It violates the requirements that the test verifies
(or the element it is about when it verifies none) and names the test.
`observed` comes from the message of the failure and `expected` from the
`then` of the test. At acceptance, its `against` is the version, digest and
build of the run. A test fails for a flaky host as well as for a fault, so
the person who imports the run decides which failures are defects.

## Work packages

A work package is one piece of the delivery that a programmer, a team or an
agent takes as a whole. A tracker may call it an epic or a batch (ADR-242,
ADR-245). It is a record, not part of the specification. It changes when
someone is ill or finishes early, while the system that it builds does not.
Release records are kept apart for the same reason.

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

`requirements` is its only content, by ID. Its design elements are those
that satisfy them and its tests those that verify them. So naming either
would say the same thing twice. `after` names the packages that must be done
first. `assignedTo` is the name of a person or a team, the one detail of a
person that a record holds. The documents for everyone leave it out.
`status` is `proposed`, `planned`, `ready`, `in-progress`, `done` or
`withdrawn`; `ready` and `done` are checked, as QA's entry and exit
criteria. `effort` has the change request's shape, `estimatedHours` and
`spentHours`.

A chain of `after` links that comes back to its package is an error,
`work_package_cycle`. Every other rule is a warning, and none applies to a
withdrawn package:

- `work_package_order`: an element that satisfies one of its requirements
  names another element, by the references that `specarch model` lists. Only
  packages outside its `after` chain build that other element. A one-to-many
  or many-to-many relation does not count, since the related rows hold the
  key. An element that no package builds is unplanned, not out of order.
- `work_package_overlap`: two packages hold one requirement; split it.
- `work_package_release`: the requirement's `release` is not the package's.
- `work_package_unconfigured`: a requirement adds a setting that is not
  secret, has no default and that no deployment gives a value. The setting
  satisfies the requirement, or an element that satisfies it names the
  setting, such as the configuration of a process. It warns when some
  deployment gives any setting a value.
- `work_package_not_ready`, on a package marked `ready`: a requirement not
  accepted or without acceptance criteria, an open question on an element
  that satisfies one, or `work_package_order`.
- `work_package_unverified`, on a package marked `done`: a golden or red
  test of its requirements has no passed result in the test-run records.

`specarch document progress` adds a Work packages section when a package is
recorded. It has one row per package with what blocks it. It lists the
accepted requirements of a planned release that no package holds, as
unplanned. The test plan adds Tests by work package, so QA tests each
package as it lands.

`specarch plan` works the packages (ADR-246):

- `specarch plan <folder>` proposes packages for the accepted requirements
  of each planned release that no package holds. Use `--release <version>`
  for one release, with the accepted requirements that name none.
  Requirements that a common element meets go together. Groups that need
  each other become one. Each comes after the package that builds what its
  elements need. Each is written as a record with status `proposed`; a
  person accepts it by setting `planned`, or splits or merges it first.
- `specarch plan --next <folder>` prints the first planned or ready package
  whose `after` packages are done and that passes the readiness check
  (`work_package_not_ready`, `work_package_order`). Otherwise it says what
  each waits on.
- `specarch plan --brief WP-3 <folder>` prints one page for whoever takes
  the package, a person or an agent. It says whether it can start, its
  requirements with their acceptance criteria and the elements to build. It
  says the tests that must pass, the goals that it serves and what is out of
  scope near it. It says the quality goals in rank order, and the settings,
  migrations, jobs, processes and monitors that it changes in operation.
- `specarch plan --export csv|json <folder>` prints the packages for a
  tracker; `--import <file>` reads the tracker's file back. The
  specification owns `title`, `release`, `after` and `requirements`. The
  tracker owns `status`, `assignedTo` and `effort`. The import writes the
  fields of the tracker. It warns, with both values, at a field of the
  specification that the file changes.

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

`monitors` adds no new rule. The `environment` of a monitor uses the
existing `environment` rule and its `verifies` the existing `requirement`
rule. The traceability warning counts a monitor as verifying the
requirements that it names.

## What the documentor will make

Five targets join `DocumentTarget`, after the first set of documents:

- `changes`: the change and defect register. A table of the change requests
  and one of the defects. Open items come first (a change that is proposed,
  analysed or approved, a defect that is reported or confirmed). Then come
  the done ones, then the ones closed without a change. Within each group
  they are by ID. After each table there is one paragraph per item. It says
  who raised it and when, and its type and urgency or its severity. For a
  remark from acceptance, it gives the build it is against, where it was
  seen and what was observed and expected. It gives the reason and cause and
  the questions that its analysis raised. It gives what it affects or
  violates, the test that shows a fix and the decision with its why. Under
  each open change request is what it reaches in the specification as it is
  now (`docs/acceptance.md`, section 4). These are the elements that its
  pointers name and the tests about them. They are also the pages,
  operations, commands and channels that read an entity or enum among them.
  They are also the code targets whose `reads` take a section it touches,
  the documents that show one and the approval it voids. Every other
  document shows an open change request at the element it names, beside the
  open questions.
- `releases`: release notes, newest first by SemVer's precedence. For each
  version there is its status and date, then what it includes. These are
  grouped as added, changed, removed (from the `affects` of each change) and
  fixed (the defects). Each has the phase it was raised in and, for a
  change, its cause. An included ID that a tracker keeps is listed apart.
  The document counts the changes of the release by cause. So a release with
  many omitted, wrong or unheard says that the requirements work left gaps.
  One with many changed says only that the need moved. Then come the
  specification and implementation versions, the commissioning runs that
  accepted it and the commit.

- `communications`: the communication history. First comes every
  communication, session and test session in time order. Each has its
  direction, parties, channel, instant and words marked verbatim or in
  summary. It has the reply, the evidence or the mark that it has none, and
  what it touches. Then comes the history of each stakeholder, and a
  stakeholder never heard is named so. Then comes the history of each
  question, decision and element.
- `timeline` shows every event in one table in time order, from the records
  and the decisions of the specification. These are communications,
  sessions, test sessions, test runs, deploys, releases, commissioning runs,
  incidents and defects. They are also change requests raised and decided,
  ideas raised and decided, decisions and approvals. Each has its instant or
  date, what it says and what it links. Then the same events come by
  stakeholder, by requirement, decision and element, and by release. An
  event with a date alone is placed at the start of its day in the
  specification's `timeZone`; one with no date yet comes last.

- `testruns`: the test runs and their trend. First comes every run, oldest
  first, with its environment, version, build and its passed, failed,
  errored, skipped and unmapped results. Then come the failures per element
  (the element that each test is about) and per requirement (the `verifies`
  of each test), one column per run. A cell counts the failed and errored
  results of those tests in that run. On the row of an element it also
  counts the results that name it as their `element`. It shows a dash when
  none of them ran, with the open defects on each. Then come the results
  that map to no test, and then the results of each run. With
  `--audience external`, a result whose test, element of that test, or
  element is internal is left out and counted. The unmapped results are
  counted, not named. The timeline places each run at its instant.
- `progress`: the progress report, from the specification and the records
  (ADR-235). The document lists the elements of each stage by section. It
  lists the open questions by priority and by the role that decides them. A
  priority that is not must, should or could has a column of its own and is
  named. A question with no `decidedBy` is on a row that says so. It lists
  each role warned unheard, whether a role has confirmed the stakeholder
  list complete, and each change request with the hours that it records. The
  hours are estimated and spent, with `missing` where it records none. Each
  column is summed over the requests that record it, and the requests with
  no effort are named. It also shows a burn-up, one point per release in
  version order. It counts the distinct elements that the included change
  requests name under `affects` adds and changes, each as the element it
  names. The size does not count some references: a question, an extension
  key, or an element that the specification does not hold. The document
  names each with why and leaves it out. The count is cumulative. It counts
  approved when the request is approved, and generated when it is
  implemented or released. It shows them beside the elements that the
  specification holds now. It makes no average, forecast or filled-in
  figure.

All five read the records beside the specification and name the records
folder in their generated-from header. They are never drafts: an open
question is about the specification, and these are made from what happened.
For the same reason they are not rows of the open questions document's
Outputs table, which says what can be made from the specification now.

The rule that documents carry no change-log text is about documents made
from the specification, which describe the system as it is. These five are
made from records, which are history by nature, so they read as history;
that is what they are for.

## What this changes in the stage design, and why

- A seventh stage, `operation`, after `commissioning`, with the section
  `monitors`. 12207 places operation after transition and validation. A
  monitor is a promise about the live system, like a requirement, so it
  belongs in the specification. This touches the stage list and the section
  map in both validator builds, the design schema, `docs/stages.md` and
  `docs/conventions.md`.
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

1. The operation stage adds `operation` and `monitors` in the schema and
   both loaders, and the traceability warning that counts monitors. It adds
   the per-monitor entry of the implementation file, `docs/stages.md` and
   `docs/conventions.md`. It adds monitors in the specification of SpecArch
   itself and of library-lending.
2. Records adds the record schema, reading `records/` beside a specification
   in both builds, and these rules. They are `record_name`, `record_ref`,
   `change_applied`, `change_decision`, `defect_test`, `defect_duplicate`,
   `incident_link` and `commissioning_record`. It adds the source kinds
   `change-set` and `defect-set`, and example records in library-lending.
3. Releases: the rules `release_contents`, `release_bump` and
   `release_version` in both builds, and release records for SpecArch's
   own versions.
4. `specarch diff <old> <new>`: the change list, the classification by the
   version rule, and the two checks against the release records. Go only,
   like the other verbs.
5. The documentor targets `changes` and `releases`, after the first set
   of documents.
