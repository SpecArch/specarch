# From a result back to the specification: acceptance and change requests

A specification is never complete (`docs/principles.md`). People leave
things out, and some of what they write is wrong in a way that nobody sees.
The system is in front of them before they see it. The people who will use
the system come to the user acceptance test, not to the requirements
meetings. What they bring is a change request about something they saw. This
document designs the loop that takes such a remark back into the
specification and out again in the next build. The decision is ADR-083,
accepted. ADR-221 to ADR-224 are the four points that the owner settled on
2026-10-31, and section 8 says what each decided. Section 7 lists the steps.

In short:

- Show a result early. SpecArch writes the documents for an incomplete or
  invalid specification. It generates a marked draft of the code, the UI
  included, and runs it before approval. The draft says that it is a draft.
  This is the owner's option B for ADR-066, `generate --unapproved`
  (ADR-086).
- Trace the result to the specification. Every generated screen, field,
  action, endpoint, message and test carries the JSON pointer of its
  element. It carries the problem id when it is marked. A build for
  acceptance shows the pointer to the tester, and production does not.
- A remark is a change request record. It says who asked, when, against
  which build, where they saw it and what they saw and expected. It says why
  the result was not what was wanted:
  - the specification left it out
  - the specification said it wrongly
  - the specification was right and the need changed
  - nobody asked the people who use it

  A remark that the system does not do what the specification says is a
  defect.
- The remark enters the specification as a decision, as a question or not at
  all (a rejection). A decision record names the change request, and
  elements have origin decided. Before anything changes, SpecArch lists what
  the remark reaches: elements, tests, generated outputs, documents and the
  approval it voids.
- The next build carries the change, its regenerated output and tests. The
  release notes list the change requests it answers, with why each was asked
  for.

Everything here reuses what exists. That is the change and defect records
and their statuses (`docs/maintenance.md`), origin, questions, decisions and
approval (`docs/refinement.md`). It is also `specarch diff`, the problems
file and its marks (`docs/diagnostics.md`), and the `changes` and `releases`
documents. No second mechanism is added beside any of them.

## The loop

    specification  ->  draft or approved build  ->  acceptance  ->  change request  ->  specification
    (incomplete)       generate, every element      testers name    record: who, when,    change, decision
                       traced, problems marked      the element     build, seen, expected  or question

One round is this sequence:

1. Generate.
2. Build.
3. Put the build in front of the people who will use it.
4. Take their remarks as change requests.
5. Analyse each against the specification.
6. Change the specification.
7. Generate again.

Repeat the round until someone accepts a build. Approval (ADR-019) is where
a round ends with code that may be released. It is not where the results
first appear.

These are the standards behind it. ISO/IEC/IEEE 12207:2017 puts validation
beside verification (6.4.11 and 6.4.9). Validation checks that the system
does what its users need in its intended environment. Verification checks it
against the specification. ISO/IEC/IEEE 29148:2018 says that a set of
requirements leaves things open, and resolving them is iterative (5.2.6).
ISO/IEC/IEEE 14764:2022 names the kinds of change that the change request
already uses. A trace that only goes from the specification to the code
serves the author. The trace back from a screen to the element serves the
person who looks at the screen. That is the person who finds what was left
out.

## 1. Show a result early

- Documents. Every document is written for an incomplete or invalid
  specification, with the open questions and problems marked where they
  are (`docs/diagnostics.md`, step 6). They are the first result, and the
  one a reviewer reads.
- Code. The approval gate stays for the code that may be released (ADR-019).
  Beside it, the marked draft lets `generate --unapproved` write a draft
  while questions are open or the approval is missing. It marks every gap at
  the entry (ADR-066, ADR-086). A tester runs a draft of the server and the
  UI. A draft says that it is one in every file. A build made from it will
  say so on every screen and in every answer (section 2, step 5). So nobody
  takes it for the approved output.
- Build identity. Every generated file outside the specification (code, SQL,
  OpenAPI, tests, UI) names the specification's `info.version` and digest.
  The approval record keeps that digest (ADR-019), taken without the problem
  mark lines. So a build says exactly which specification it came from,
  approved or not, and a change request can name it. The fragments that
  extract, merge and derive write are part of the specification. So they
  name no digest: it would be a digest of themselves. A checked-in generated
  file changes with every edit of the specification. So `generate --check`
  asks you to generate it again after each edit.

## 2. Trace a result to the specification

The id of an element is its JSON pointer into the merged specification. The
records, the problems and `diff` already use it: `#/pages/loans`,
`#/paths/~1loans/post`, `#/entities/Loan/properties/dueDate`,
`#/tests/borrow-limit`. No second id scheme is added. A marked element also
carries the id of each problem at it (`docs/diagnostics.md`, 2.3), the same
id that its mark shows.

Each generated form carries the pointer where that form keeps data a
reader does not see by default:

| Output | Trace |
|---|---|
| UI (web) | `data-specarch-element="<pointer>"` on the element drawn for a page, section, field, column or action, and `data-specarch-problems="<id> <id>"` when it is marked |
| UI (native) | the accessibility identifier, which UI tests already read, set to the pointer |
| Server code | a comment `// specarch: <pointer>` above each handler and type; each log line of a request names the operation's pointer |
| API answer | in an environment that shows the trace, the header `Specarch-Element: <pointer>` on every answer, and the problem type's pointer on a refusal |
| OpenAPI | `x-specarch-element` on each operation and schema whose name alone does not give the pointer |
| Messages | the header `specarch-element` on each message, in an environment that shows the trace |
| SQL | `-- specarch: <pointer>` above each table and column |
| Tests | the test's pointer in its name or a comment, and in every failure message |
| Documents | the element's heading |
| HTML page | the element's id, its pointer in the URI fragment form of RFC 6901, shown beside its name, so `index.html#/entities/Loan` opens at it |

The header name carries no `X-` prefix (RFC 6648, section 3).

A pointer names the inside of the system, so only a tester sees it. An
environment of the deployment stage says `trace: true` when its builds show
the trace. The UI then draws a small overlay. It shows the pointer of what
is under the pointer or the focus, and the build's version and digest. It
offers to copy a remark as the start of a change request record (section 3).
The API sends the header, and the web UI carries its data attributes.
Without `trace: true` nothing reaches a user. The web UI is built without
the attributes, since its HTML goes to every browser. The API sends no
header, and only comments in the server code and the SQL keep the pointer.
`trace: true` on an environment that promotes to none (the last one,
production) is a warning at that key. It shows the inside of the system to
its users.

## 3. A remark is a change request

A remark from acceptance is a change request record
(`records/changes/CR-12.yaml`), or a defect record when the system does
not do what the specification says. Both records keep their statuses and
rules (`docs/maintenance.md`). They gain what a remark on a build needs:

| Field | On | Holds |
|---|---|---|
| `phase` | change, defect | `development`, `acceptance` or `production`: acceptance is a remark made at the user acceptance test, on a build that is not released |
| `against` | change, defect | the build the remark is about: `version` (the specification's `info.version`, a pre-release one included), `digest` (the specification's digest the build names), `environment` (a key of the deployment stage) and `build` (the commit or build id, as in a commissioning record). Required in the acceptance phase. A defect keeps its own `environment` and has no second one under `against` |
| `seenAt` | change, defect | the pointers the tester copied from the trace: where it showed, before anyone has analysed what changes. Checked to resolve while the change or defect is open, since what it points at may be removed by the change itself |
| `observed`, `expected` | change, defect | what the tester saw, and what they expected, in their words. Required in the acceptance phase |
| `cause` | change | why the result was not what was wanted: `omitted` (the specification left it out: nobody wrote it, and nobody was asked about it), `wrong` (the specification said it, and it was not what was meant), `changed` (the specification said what was meant, and the need changed after it was written) or `unheard` (the stakeholder who uses it was absent or never asked when the requirement was taken; pick it when the `unheard` warning, a session they missed or a communication record shows they were not heard). Required once the change is analysed, rejected included |
| `questions` | change | the questions the analysis wrote, by ID. The IDs are text, as in a decision's `answers`, since an answered question leaves the specification; only a change still open (proposed or analysed) has them checked to be questions of the specification |

`raisedBy` on a change and `reportedBy` on a defect stay a role, a
stakeholder key of the specification, never a person's name. `observed` and
`expected` are the tester's words and hold no customer data. More people
read a record than a ticket system.

### Spec wrong, spec silent, need changed, system wrong

Five answers to "why is this not what I wanted" are all normal, and the
records keep them apart:

| What happened | Record | Measured against |
|---|---|---|
| The system does not do what the specification says | defect | the specification |
| The specification did not say it | change, `cause: omitted` | what the users need |
| The specification said it, and it was not what was meant | change, `cause: wrong` | what the users need |
| The specification was right, and the need changed | change, `cause: changed` | what the users need now |
| The specification was written without the people who use it | change, `cause: unheard` | what the users need, asked of them |

A defect triaged `not-a-defect` names the change that it became, and that
change's `cause` says which of the other four it was. The `releases`
document counts each release's changes by cause. A release with many
omitted, wrong or unheard causes says that the requirements work left gaps.
A release with many changed causes says only that the need moved. SpecArch
keeps unheard apart from omitted because its remedy is different: not a
better pen, but a chair at the table. The `unheard` warning names the role
that needs that chair.

### Analysis: a decision, a question or a rejection

The analyst reads the remark against the specification and does one of
three things:

1. **A change that the deciding role can settle now.** The role that owns
   the affected requirement (`docs/maintenance.md`) approves it with a
   decision record in the specification. The record names the change request
   under `answers`, as a decision names a question it answers, with
   `decidedBy` and `cites`. The elements that it changes carry
   `origin: decided` and `decidedIn`. `affects` lists them, and the version
   rule sets `impact`.
2. **A change that needs someone else's decision or material.** The
   analysis writes an open question in the specification, priority by
   what waits, and the change names it under `questions`. When the
   question is answered, the decision that answers it names both.
3. **No change.** The decision on the record is rejected, with its why.

A decision names the change request it settles, once, and the specification
gains nothing else from the record. No element carries the list of the
changes that touched it, which `docs/maintenance.md` forbids as a change
log. A decision is the specification's own account of why an element is as
it is. The request it settles is part of that account, as the question is.
Origin keeps its three values. The element is known because a stakeholder
decided it, and the record says that the decision started at acceptance.

## 4. What it reaches, before it changes

During the analysis of a change, the `changes` document shows under each
open change what it reaches. That is what its `affects` and `seenAt` reach
in the specification as it is now:

- the elements under each pointer;
- the tests that verify a requirement it names or whose subject is under
  one of its pointers;
- the pages, operations, commands and channels that read an entity or a
  setting under one of its pointers;
- the code targets whose `reads` take a section it touches, and the
  documents that show an element it touches;
- the approval it voids. Any change to a file voids the current approval
  (ADR-019). The line says which version and which documents the approver
  read.

Approval stays whole: the digest is over every file, because a person
approves exactly what they read. A second approval is cheap because the
approver reads only what changed. `specarch diff` between the approved
specification and the working tree lists every changed element with the
change request or defect that covers it. Its `covered` check refuses a
changed element that no record names. A planned release record for the
version under test holds the change requests of the round, so the check runs
before the release.

`diff` cannot do that today. The approval record keeps a digest and no
commit, so nothing says which tree was approved. Within one pre-release
(`1.5.0-dev` approved, `1.5.0-dev` edited) the `version` check fails, since
the new version is not after the old one. So the approval record gains the
`commit` it was made at, as a release record has one. `diff` skips the
`version` check when both sides have the same `info.version`, the case of a
round of acceptance inside one pre-release. `covered` still runs (step 8).
The skip holds only for a version not yet released. When a release record
beside the old folder marks that version released, `version` fails. A new
release under the number of a shipped one breaks Semantic Versioning.

## 5. Regenerate and show again

After the specification changes, the round closes the usual way. Validate,
run `document`, run `derive` for the new cases and run `generate` (draft or
approved). Then make a new build whose version and digest differ. The change
moves to implemented
when the specification and the code carry it. The tester checks it in the
next build. A remark that the change did not fix is a new change request,
not a reopened one. The first one's decision stands as made, and the new
one's `reason` names the first.

The `releases` document lists, for each version, the change requests it
answers, grouped as added, changed, removed and fixed. Each has its phase
and cause. So the notes of a release that closed a round of acceptance say
what the users asked for and why.

## 6. Gaps in the documents that exist

Checked against the principle, the existing design has these gaps; each is
a step below.

- `docs/refinement.md`: the path ends at code, and nothing comes back
  from a result. Its only reviewer reads documents, which the people who
  will use the system do not. "A change to an approved specification is a
  change request" names no acceptance phase and no build.
- `docs/from-sources.md`: the procedure ends at approval. It has no step for
  remarks on the first build, and its agent instructions do not say how to
  record one.
- ADR-017 and ADR-019: a question is the only way to mark something unknown.
  Nothing marks, at the element, what is known to be unwanted (an open
  change request). The approval is whole, which is right. But nothing yet
  shows the approver the difference from the approved version without a
  manual checkout of the old one.
- `docs/diagnostics.md`: a mark names a problem, but an element without a
  problem carries no id, so a tester cannot name it. An open change
  request is not shown at its element in the documents.
- `docs/maintenance.md`: the change and defect records have no acceptance
  phase, no build and no observed and expected. They have no cause and no
  link to the question that an analysis wrote. The `changes` document shows
  no reach.
- `docs/generators.md`: no generator writes a trace, and no generated file
  names the specification's digest.

## 7. Steps

Every step is built; the case named is the test that verifies SA-57 for
it.

1. **The principle and this design**: `docs/principles.md`, the check in
   `CLAUDE.md`, this document, ADR-083 and SA-57.
2. **The records for acceptance**: `phase: acceptance`, `against`, `seenAt`,
   `observed`, `expected`, `cause` and `questions` in the record schema and
   both validator builds. `record_ref` checks their references (a change's
   `questions` only while it is open). The schema requires what an
   acceptance remark says and the cause of an analysed change. CR-3 of the
   library lending example. The cases `validate-acceptance-valid` and
   `validate-acceptance-record`.
3. **A decision answers a change request**: `answers` names a change record
   in both builds, under the rule `change_answered`. An accepted decision
   that answers a change whose decision is not approved is an error.
   `docs/maintenance.md` names the two exceptions to the rule that the
   specification never points back at a record. The case is
   `validate-change-answered`.
4. **The trace in generated output**: the pointer in SQL, the Go server,
   OpenAPI and the tests. The tests are Go, Dart and Swift (the pointer
   under a failure in the Go tests alone). Also the version and digest in
   every generated
   header (`docs/generators.md`, rule 1).
5. **The trace shown in an acceptance build**: `trace` on an environment and
   `generate --environment` with `--out`. Also the data attributes and the
   overlay in the plain web UI. Also the answer header in the Go server.
   Also
   the warning `environment_trace` for a last environment that shows it. The
   cases are `generate-ui-trace`, `generate-go-dxlib-trace`,
   `generate-environment-unknown`, `generate-trace-without-out` and
   `validate-environment-trace`.
6. **Reach and marks of open changes**: the reach of section 4 in the
   `changes` document. Also an open change request shown at its element in
   every document, beside the open questions. The case is
   `document-writes-changes-reach`.
7. **Release notes and the procedure**: phase and cause in the `releases`
   document and the count by cause. Also the return arrow in
   `docs/refinement.md`'s path, and a round of acceptance in
   `docs/from-sources.md` and its agent instructions.
8. **diff against the approval**: the approval record's `commit`. `diff`
   skips the `version` check when both sides have the same `info.version`.
   The case is `diff-same-version`.

These are not in these steps, and are open:

- the pointer in the screens that the TypeScript, Vue and SwiftUI stacks
  draw. Their page schema is data read by hand-written runtimes (a member of
  that schema and a change in each runtime)
- the native accessibility identifiers
- the pointer under a failure in the Dart and Swift tests
- the problem type's pointer on a refusal from the Go server
- the header on a message and the pointer in a request's log line, which no
  generator writes yet

## 8. What the owner decided

The owner settled these on 2026-10-31; each is a decision of the
specification resting on ADR-083, and ADR-083 is accepted.

1. **A decision names the change request it settles under `answers`**
   (ADR-221), as it names a question, with `decidedBy` and `cites`. The
   elements it changes carry `origin: decided` and `decidedIn`. It is a link
   from the specification to a record. `docs/maintenance.md` names it as one
   of two exceptions. The rule is that the specification never points back
   at its records. The other exception is a citation of a communication
   record. The owner rejected the alternative, where the change's `decision`
   names the decision record and the specification stays silent. The request
   that a decision settles is part of the specification's account of why an
   element is so.
2. **Only an environment with `trace: true` shows the trace** (ADR-222),
   such as a user acceptance test environment. The last environment, the one
   with no `promotesTo`, gets a warning when it shows it. The alternative
   was every build except the last environment's without a key. It takes the
   trace away from a project whose last environment is not its production,
   or that tests in it.
3. **Four causes, required once a change is analysed** (ADR-223): `omitted`,
   `wrong`, `changed` and `unheard`. Each has a plain description of what it
   means and when to pick it. The schema, the documents and the help hold
   it. The
   `releases` document counts a release's changes by cause.
4. **Approval stays whole** (ADR-224): the digest is over every file,
   because a person approves exactly what they read (ADR-019). `diff`
   against the approval's `commit` keeps the cost of approving again down,
   not approval of part of a specification.
