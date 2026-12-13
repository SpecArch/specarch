# Why a decision was taken: the reason behind every edit of a specification

An analyst or an architect who opens an element months later wants to know:

- why it is here and why it changed
- who decided, and on what evidence
- what was rejected
- what question or change request caused it

This document says what SpecArch records of that today, and what a reader
can and cannot answer. It gives the smallest design that closes the gaps
without turning every keystroke into a form. It says how the record stays
honest when an agent writes the specification, what the editor would
need, and a plan in phases. It changes no code, schema or generator. Every
claim names its source in parentheses, or says it is an assumption.

In short:

- SpecArch already has one place for the reason behind the specification:
  the decision record (`decisions`, an architecture decision record after
  Nygard). It has `why` for the reasoning, `cites` for the evidence,
  `decidedBy` for the role and `date`. It has `answers` for the question it
  settled, `supersededBy` for what replaced it and `decidedIn` on the
  element it settled. A change request has a required `reason` and a
  decision with a required `why`. Nothing else is needed as a construct.
- The gaps are in what is required and what is linked.

  - `why` is optional on a decision.
  - `decidedBy` is required only when the decision answers a question.
  - An element may name a decision only with `origin: decided`, so an
    element written spec-first cannot point at the decision behind it.
  - Nothing holds the alternatives rejected.
  - A delete, a rename, a status change, a withdrawn release and a
    deprecated decision leave no reason anywhere but git.
  - Nothing lists the elements with no reason behind them.
- The smallest closing design is additive to meta-model 0.3:

  - `alternatives` and `proposedBy` on a decision
  - `governs` from a decision to the elements it covers
  - a warning for an accepted decision without `why`
  - a reason summary in `specarch gaps`
  - the diff against the approval that `docs/acceptance.md` already plans,
    with each changed element's reason beside it

  Making `why` required on an accepted decision would be the one breaking
  change. The owner decided on 2026-10-25 that a missing reason stays a
  warning. Meta-model 1.0.0 freezes the format with no reason required
  (ADR-186, `docs/meta-model-1.0.0.md`).
- An agent never writes a reason as the owner's. Its own conclusion is
  `origin: inferred` with `why`, or a decision with `status: proposed` and
  `proposedBy: agent`, with a question for a human to confirm. "Reason not
  recorded" is the absence of `why`, listed by `gaps`, never a sentence.

## 1. What SpecArch holds today

### 1.1 Where a reason can live

| Place | Holds | Required | Source |
|---|---|---|---|
| `why` on an element | the rationale in plain words; a document renders it as an Insight | optional, on 50 of the 86 object shapes of the design schema (every named element, a question, a decision; not a field, a parameter or a step, which trace through their holder) | `schema/specarch-design-0.3.schema.json` `$defs/why`; `docs/conventions.md`, Insight and Notes |
| `cites` on an element | the sources it rests on: `source`, `clause`, `says` | optional; required with `origin: stated` (`origin_citation`) | same schema; `docs/refinement.md`, Origin |
| `origin`, `decidedIn` | how the element is known: `stated`, `inferred` (needs `why`, `origin_reason`), `decided` (needs `decidedIn`, an accepted decision, `origin_decision`) | optional; `origin_missing` warns for every element without one when `info.tracksOrigin` is true | `docs/refinement.md`, Origin; `internal/validate/questions.go`, `checkOrigin` |
| `decisions`, one record per ID | `title`, `status` (proposed, accepted, deprecated, superseded), `date`, `context`, `decision`, `consequences`; `why`, `cites`, `satisfies`, `answers`, `opens`, `decidedBy`, `supersededBy` | the first six; `supersededBy` with status superseded; `decidedBy` with `answers` | design schema `$defs/decision`, `required` and `dependentRequired` |
| `questions` | `question`, `kind`, `priority`, `blocks`, `decidedBy`; `options`, `why`, `cites` | the first five | `schema/specarch-fragment-questions-0.3.schema.json` |
| a change record | `reason` (why it is asked for); `decision` with `by`, `date`, `outcome`, `why`; `affects` with `adds`, `changes`, `removes` | `reason` always; `decision.why` with the decision; `affects` once analysed | `schema/specarch-record-0.1.schema.json` `$defs/change`; `docs/maintenance.md`, Change requests |
| a defect record | `violates`, `test`, `duplicateOf`, `change` | no reason field | record schema `$defs/defect` |
| a release record | `version`, `status`, `date`, `includes`, `commit` | no reason field; the reasons are in the included changes | record schema `$defs/release` |
| an incident record | `summary`, `impact`, `noChange` (why no change follows) | `noChange` is the only reason-like field, optional | record schema `$defs/incident` |
| a commissioning record | `results` with a `note` per check, `signoff` by role and date | `note` optional | record schema `$defs/commissioning` |
| an approval record | `approvedBy`, `date`, `documents`, `digest` | no textual reason, by design: the reason is that the role read the documents and no must or should question was open | `docs/refinement.md`, Approval; ADR-019 |
| the problems file | every error, warning and open question with a stable id and its entry | always | `docs/principles.md`, rule 2; `docs/diagnostics.md` |
| git | the commit that changed the lines (`git log -L <first>,<last>:<file>`, `git blame`), the message, a tag per release (`v0.7.5`) | always, outside the specification | `docs/maintenance.md`: "that link lives in git, where history belongs; the validator does not read it" |
| `history/` of this repository | one prose file per day: what changed and why, the owner's decisions, commit hashes | for this repository's own work, by its `CLAUDE.md`; not a SpecArch construct | `CLAUDE.md`, History |

Two rules shape all of it. A specification describes the system as it is
now, and never points back at the records. So no element carries the list of
the changes that touched it. That would be a change log under another name
(`docs/maintenance.md`, The test that decides where a thing lives;
`docs/principles.md`, Documents). And a record or a decision names people
only by role, a stakeholder key. It never names a person
(`docs/maintenance.md`, Records; `docs/refinement.md`, The decision that
closes a question).

### 1.2 What the editor offers around them

The Spec panel of the owner's editor (`apps/myowncodeeditor/docs/specarch.md`)
shows every element as a card with its `why`, `cites`, origin and decision
as fields, and offers:

- **Answer…** on a question, which runs `specarch decide` and opens the
  decision's card (Spec panel, Answer).
- **Remark…** on any card or row. It is written as a question that blocks
  the element, or as a change request with the remark as its `reason`
  (Review mode).
- **Review round** and **Compare since approval…**, the questions,
  decisions and change requests newer than the approval's last commit,
  and `specarch diff` from that commit (Review mode).
- **Compare release…** and **Suggest impact…** over `specarch diff` and
  the records (Release and environments; Reach and Suggest impact).
- **Rename…**, **Move to Its Own File**, **Merge into** and **Delete…**,
  which rewrite references and list the references that a delete would
  break. They record no reason (`kit/specarch-panel-design.md`, 4.4).
- The change request's Approve and Reject with who, when and why, and the
  defect's and incident's steps (Defects and incidents on the record
  cards).

Not built, and listed in its own plan, are two things. **Decide this…** on
an element's card is one sheet that writes the decision and sets `decidedIn`
(item 10 of `docs/specarch-sdlc-recommendations.md`). **History** on a card
shows the commits that touched the element's lines by `git log -L`. It gives
the release and change request per commit (item 15 there; no
`SpecHistory.swift` exists).

### 1.3 For each kind of edit: is the reason recorded

| Edit | Reason recorded | Where | Required | Source |
|---|---|---|---|---|
| add, spec-first | only if the author writes `why` or `cites` | the element | no | design schema |
| add, from a source | yes: `origin` with `cites` (stated) or `why` (inferred) | the element | with `tracksOrigin`, by `origin_missing` and the three origin rules | `docs/refinement.md`, Origin |
| add or change that answers a question | yes: the decision's `context` (the question), `decision`, `consequences`, `decidedBy`, `cites` (the interview); `why` optional | the decision; `decidedIn` on the element | the record's six fields and `decidedBy`; `why` no | `docs/refinement.md`, The decision that closes a question; `specarch decide` |
| change of an element inside development, no question | no | git only | no | `docs/refinement.md`, The decision that closes a question: an answer to an open question of an unapproved specification is not a change request |
| change of an approved or released element | yes when a change request exists: its `reason` and `decision.why`; `diff`'s `covered` check refuses a changed element no record names, at release time | the change record | `reason` yes; the record itself only at release (`covered`), not at the edit | `docs/maintenance.md`, The diff verb |
| delete | as a change: `affects.removes` on a change record; otherwise nothing | the change record, or git | no, except through `covered` at release | same |
| rename | no; `diff` sees a removal and an addition (major) | git | no | `docs/maintenance.md`, the impact table; the editor's Rename… |
| move to another file | no; it is layout, no element changes | git | no | `kit/specarch-panel-design.md`, 4.4 |
| requirement status (proposed, accepted, rejected, retired) | no field for the reason of the step; `why` on the requirement is about the requirement, not the step | the requirement, if the author writes `why` | no | design schema `$defs/requirement` |
| decision status: proposed to accepted | no | git | no | design schema |
| decision superseded | the successor, `supersededBy`; the old one carries no why of its own | the old decision | `supersededBy` yes | design schema `then.required` |
| decision deprecated | no (no pointer, no why) | git | no | design schema |
| a field `deprecated: true` | no | git | no | design schema, a property's `deprecated` |
| change request approved or rejected | yes: `decision.by`, `date`, `outcome`, `why` | the change record | yes (`change_decision`) | record schema; `docs/maintenance.md` |
| change request withdrawn | no | git | no | record schema |
| defect triage (confirmed, not-a-defect, duplicate) | partly: `change` names the request a not-a-defect became, `duplicateOf` the other defect; no why | the defect record | no | record schema |
| release released | no reason; what it includes carries the reasons | the release record | no | record schema |
| release withdrawn | no | git | no | record schema |
| approval | the role, the date, the documents read, the digest; no text | the approval record | yes, written by `specarch approve` | `docs/refinement.md`, Approval |
| commissioning sign-off | `note` per check; the signing role and date | the commissioning record | `note` no | record schema |

These edits leave no reason at all today:

- a change inside development that no question drove
- a delete that no change request covers
- a rename or a move
- every status step of a requirement, and of a decision except superseded
- a deprecated decision or a deprecated field
- a withdrawn change request or a withdrawn release
- a defect's triage

Git holds when and what for each of them. In this repository the commit
message holds the why. The repository's rule is that a commit says what
changed and why (`git log`, the messages of this repository).

### 1.4 What this repository's own specification shows

The count on 2026-10-25 in `spec/design/decisions/` is this: 176 decisions,
174 accepted, one proposed (ADR-083) and one superseded (ADR-007, by
ADR-010). Five carry no `why` (ADR-001, ADR-002, ADR-006, ADR-007, ADR-009).
None carries `decidedBy`, and no element of the specification carries
`decidedIn`. The owner writes the specification spec-first, so the decider
is the owner by default and nothing says so. Every commit's author is the
owner, whether the owner or an agent wrote it
(`git log --format='%an' | sort -u` prints one name). So `git blame` cannot
tell them apart either.

## 2. What a reader can answer now about an element

| Question | Answered by | What is missing |
|---|---|---|
| Why is it here? | `why` and `cites` on the element when written; `origin` and `decidedIn`, which leads to the decision's `context`, `decision` and `why` | nothing is required of a spec-first element; a decision's `why` is optional; an element written spec-first cannot name the decision behind it, since `decidedIn` without `origin: decided` is the error `origin_decision` (`internal/validate/questions.go`), and `origin` means "built from sources" |
| Why did it change? | a change request whose `affects` names it, found by reading `records/changes/` (the `changes` document; the editor's Reach), and the decision that answers it; `git log -L` for the commit | no link from the element or the decision to the change (ADR-083, section 8.1 of `docs/acceptance.md`, undecided); inside development, before a release, nothing is required at all; `diff` compares releases, not the approval (ADR-083 step 8) |
| Who decided? | `decidedBy` on a decision that answers a question; `decision.by` on a change; `approvedBy` on the approval; always a role | a decision that answers no question names nobody; a person is never named, by design (`docs/maintenance.md`, Records), and a reader who wants the person goes to git, where every commit is the owner's |
| On what evidence? | `cites` on the element and on the decision, each naming a declared source with its clause and what it says; an answer given in words is a source of kind `interview` with its date | optional everywhere except with `origin: stated`; a spec-first element cites nothing unless the author did |
| What alternatives were rejected? | nothing structural; some decisions write them into `why` or `context` as prose (ADR-155's `why`: "chosen over re-encoding") | no field; Nygard's form has none (`docs/refinement.md`), MADR's "considered options" is the usual addition (assumption: MADR 4.0, the Markdown Any Decision Records template) |
| What question caused it? | `answers` on the decision, the question's ID as text, since the question left the specification; `opens` for the half left open | the question's text survives only as the decision's `context`, which `specarch decide` writes from it; a hand-written decision may leave it out |
| What change request caused it? | the change record's `affects`, read backwards | nothing on the decision (ADR-083, 8.1) |
| What is missing? | `origin_missing` when `tracksOrigin` is true; `gaps` counts elements by origin | nothing lists elements without a `why`, decisions without a `why` or a `decidedBy`, or retired and deprecated things without a reason |

## 3. The smallest design that closes the gaps

Three principles bound it. The first is one way to say one thing
(`docs/principles.md`, Low IQ Tax rule 4). The decision record is the
reason's one home, so no second "decision record element" is added. A change
request keeps its own `reason`, because a request is not a decision. The
second is no placeholders (rule 6). The absence of `why` is what "reason not
recorded" means, and a report lists it. It is never a string in `why`. The
third is that the unit of a reason is a decision or a change request, not an
edit. A person who makes ten edits for one decision writes one record, and a
keystroke never opens a form.

Each part below says whether it is additive to meta-model 0.3 or breaking.
Additive means that a valid 0.3 file stays valid: a new optional key, a new
warning or a new line of output. Breaking means that a valid 0.3 file
becomes invalid. That moves the meta-model to 0.4 by the rule of ADR-052 and
ADR-094. It moves the program to 0.8.0, the minor step that a breaking
change takes before 1.0.0 under `docs/maintenance.md`, Releases and
versions.

### 3.1 The decision record, extended

The item's wish list maps onto what exists:

- statement is `decision`, and reason is `why`
- evidence is `cites`, decider is `decidedBy` and date is `date`
- supersedes is the inverse of `supersededBy`
- the elements that it governs are the inverse of `decidedIn`

Three keys are added, all optional:

| Key | Holds | Rule | Additive |
|---|---|---|---|
| `alternatives` | the options considered and not taken, each `option` (one line) and `why` (why it was rejected), both required, in the form of MADR's considered options | none beyond the schema; the techspec's decisions section and the decision's card list them | yes |
| `governs` | the elements this decision shapes, as `#/` pointers, for an element that is not `origin: decided`: a spec-first element, or one stated by a source and then shaped by a decision (a loan period the source gives, kept for a reason the decision records) | `decision_governs`: every pointer resolves (error, as `question_block`); the inverse of `decidedIn` is not repeated here (warning, `decision_governs_twice`), since one fact is said once | yes |
| `proposedBy` | who wrote a proposed decision: a stakeholder role, or `agent` (section 4) | `decision_proposer`: an accepted decision with `proposedBy: agent` carries `decidedBy`, the human role that confirmed it (error) | yes |

`supersedes` is not added. The link exists as `supersededBy` on the old
decision, which the status rule already requires. Writing it twice would be
two ways to say one thing. The techspec's decisions section already shows it
(`internal/generate/techspec.go`). `specarch model` lists `satisfies`,
`verifies` and `decidedIn` among its references and not `supersededBy`
(`internal/validate/model.go`, `anywhere`). So phase 1 adds it there, with
`governs`, for the editor to walk both ways (`docs/diagrams.md`, G).

`governs` is the one new direction. It is needed because `decidedIn` is tied
to origin. Relaxing `origin_decision`, so that `decidedIn` may stand without
`origin`, would change what `origin` means (how the element is known, from
sources). It would also let one element name one decision only, while
several may govern an element. That is an owner's decision (section 3.6,
question 3): `governs` on the decision, or `decidedIn` as a list allowed
without origin, which is breaking.

Two warnings are added, both additive. `decision_reason` is an accepted
decision without `why`, since a decision whose reasoning is not written is
what this design is for. Four of this repository's own would warn: ADR-001,
ADR-002, ADR-006 and ADR-009. They stay listed until the owner gives the
reason (section 6 and question 7). ADR-007 lacks `why` too but is
superseded, outside the rule on purpose. The reason for that step is its
successor's `why`, and ADR-010 carries one. `decision_decider` is an
accepted decision without `decidedBy`. It is reported only when the
specification says `tracksOrigin: true`, as `origin_missing` is. So a
spec-first specification like this one does not get 174 warnings for a
decider that everyone knows. Making `why` required on an accepted decision,
or `decidedBy` on every accepted decision, is breaking: meta-model 0.4,
0.8.0, and the owner's call (question 1).

### 3.2 A reason on a change request and on a delete

A change request's `reason` and its `decision.why` are already required
(record schema). What is missing is the tie between an edit and a record. It
exists in one place: `specarch diff`'s `covered` check. It refuses a changed
or removed element that no change request's `affects` or defect's `violates`
of the release names (`docs/maintenance.md`, The diff verb). So a delete of
a released element already needs a change request, with its reason, before
the next release. Two gaps stay:

- Between an approval and a release, inside one pre-release version, no
  check runs. `diff` has no approved tree to compare with, since the
  approval record keeps a digest and no commit. Its `version` check fails
  within one pre-release. ADR-083 step 8 (`docs/acceptance.md`, section 7)
  closes it. The approval record gains `commit`. `diff` skips `version` when
  both sides carry the same `info.version`, while `covered` still runs.
  Additive (a new optional key on a record, a new case in `diff`).
- An element that is retired or deprecated, not removed: a requirement with
  `status: retired`, a decision with `status: deprecated` or a field with
  `deprecated: true`. A warning, `retired_reason`, goes to one that carries
  no reason for the step itself.

  The step's reason is one thing, the only one that `validate` can check. It
  is a change record, implemented or released, whose `affects.removes` names
  the element. Its `reason` and `decision.why` are the reason, both already
  required. The record schema requires `reason`. `change_decision` requires
  `decision` with `why` on an implemented or released record
  (`docs/maintenance.md`, What the validator will check). The record schema
  says a removed requirement "may instead stay with status retired".
  `change_applied` allows it, and `validate` reads `records/` beside the
  specification for `record_ref` and `change_applied`
  (`internal/validate/records.go`). `change_applied` is extended so that a
  `removes` pointer may also resolve to a decision with `status: deprecated`
  or a field with `deprecated: true`.

  A decision with a successor is superseded, not deprecated. `supersededBy`
  is its step's reason, so the warning does not reach it. A deprecated field
  inherits its entity's record. The warning names the element and says what
  closes it: a change record whose `affects.removes` names it, or removing
  the element. A change record may be raised during development
  (`phase: development`, `docs/maintenance.md`, Change requests), so the
  warning holds there too. A requirement that no longer applies before any
  approval is as well removed.

  Two things never count. The first is the element's own `why`. It is about
  the requirement or the decision, not about the step (section 1.3, the
  requirement-status row). A requirement accepted with a `why` and retired
  later would otherwise never warn. The second is an accepted decision whose
  `governs` names the element. `governs` names what the decision shapes
  (section 3.1). So the decision that shaped a requirement when it was
  written still governs it once it is retired. `validate` cannot tell that
  decision from one taken for the retirement. It sees one version, and the
  element carries no date for the step. The validator never reads git
  (`docs/maintenance.md`, Change requests, and the last paragraph of section
  6).

  Two alternatives are rejected for those reasons. One is a key of its own
  for the step's reason (a retirement reason on the element). That is a
  second home for a reason that the change record already holds, two ways to
  say one thing. The other is the `governs` branch, a check that `validate`
  cannot run. A decision taken for a retirement is still written when there
  is one to write, beside the change record. The two are linked as question
  2 settles (E5), and the record is what the warning reads. Additive as a
  warning. An error would be breaking (question 5).

### 3.3 The rule "an element changed since approval has a change record with a reason"

It cannot be a `validate` rule. The validator sees one version at a time.
The specification never points back at the records, and the approval holds
no tree (`docs/maintenance.md`, Releases and versions; `docs/refinement.md`,
Approval). It is `specarch diff <approved> <working>` with `covered`. Once
ADR-083 step 8 gives `diff` the approved commit, the editor's Compare since
approval… runs it. So does the agent before it finishes an item. Two
additions to `diff`'s output make it the reader's view. First, after each
changed element it prints the reason beside it: the covering change
request's `reason` and its `decision.why`. Or it prints the accepted
decision newer than the old side whose `governs`, or an element's
`decidedIn`, names it. `diff` can tell that from an older decision because
it holds both sides, where `validate` cannot (section 3.2). Second, for an
element with neither, it prints `reason: none recorded` as a line, not as a
value in any file. Additive: `diff` gains lines, and its golden cases are
rewritten.

### 3.4 The view of what has no reason

`specarch gaps` is the readiness report, summary first, and already counts
elements by origin (`docs/refinement.md`, The readiness report). It gains
one section, Reasons, left out when there is nothing to say:

- elements with no `why`, `cites`, `decidedIn` or decision whose `governs`
  names them, by section, named up to the first three per section with the
  count;
- accepted decisions without `why`, and without `decidedBy` when
  `tracksOrigin` is true;
- proposed decisions by `proposedBy`, so that an agent's proposals are
  listed with the questions that wait on a human;
- retired requirements and deprecated decisions without a reason for the
  step (section 3.2): no change record, implemented or released, names
  them under `affects.removes`.

The same figures go into the `questions` document, which is the one handed
to the stakeholders who decide (`docs/refinement.md`). The editor computes
the same list from `specarch model`'s references, filtered by `through:
decidedIn` and `governs`, without a verb of its own. Additive: new output.

### 3.5 Additive and breaking, in one table

| Part | Meta-model 0.3 | Breaking (0.4, program 0.8.0) | Owner's decision |
|---|---|---|---|
| `alternatives` on a decision | additive | | no |
| `governs` on a decision, `decision_governs`, `decision_governs_twice` | additive | the alternative, `decidedIn` as a list without origin | yes, question 3 |
| `proposedBy` on a decision, `decision_proposer` | additive | | yes, question 4 |
| `decision_reason` warning | additive | `why` required on an accepted decision | yes, question 1 |
| `decision_decider` warning with `tracksOrigin` | additive | `decidedBy` required on every accepted decision | yes, question 1 |
| `retired_reason` warning, `change_applied` letting `removes` resolve to a deprecated decision or field | additive | `retired_reason` as an error | yes, question 5 |
| approval `commit`, `diff` inside one pre-release (ADR-083 step 8) | additive | | already open under ADR-083 |
| the reason beside each element in `diff` | additive | | no |
| Reasons section in `gaps` and the `questions` document | additive | | no |
| a decision naming the change request it settles (ADR-083, 8.1) | additive either way | | yes, open since 2026-10-09 |

### 3.6 For the owner to decide

1. Required or warned: `why` on an accepted decision, and `decidedBy` on
   one that answers no question. Decided on 2026-10-25: warnings, never
   errors in a 1.x; meta-model 1.0.0 takes the place of 0.4 (ADR-186).
2. ADR-083, section 8.1. The question is which side names the other. A
   decision names the change request it settles under `answers`, or the
   change's `decision` names the decision record. The former is the one link
   from the specification into the
   records. It is needed for "what change request caused it" to be
   answerable from the element. Recommended: the first, as
   `docs/acceptance.md` designs it, since a reader starts at the element.
3. `governs` on the decision, or `decidedIn` allowed without origin and as
   a list. Recommended: `governs`, additive, and `origin` keeps one
   meaning.
4. `proposedBy: agent` as a value beside the stakeholder roles, or a
   declared stakeholder for the agent. Recommended: the value. A stakeholder
   is a party that the system is for. The rule in section 4 needs to tell an
   agent's proposal from a role's without reading the stakeholders.
5. A retired requirement or a deprecated decision without a reason for the
   step: a warning or an error. That reason is a change record, implemented
   or released, whose `affects.removes` names it. It is the one reason that
   `validate` can check. The element's own `why` and a decision's `governs`
   do not count (section 3.2).
6. Which of the editor items of section 5 to queue.
7. The reason for the four accepted decisions of this repository without
   `why` (ADR-001, ADR-002, ADR-006, ADR-009). They are the owner's
   decisions and the reason is not recorded, so no agent writes it (section
   4). Either the owner writes the four, or the agent writes one question
   per decision. Each is kind `decision`, priority `could`, blocking
   `#/decisions/<ID>` and decided by the owner's role. The agent writes
   `why` from the answer and cites it. This specification declares no owner
   role (`spec/requirements/stakeholders/stakeholders.yaml`: specification
   author, implementer, reviewer, operator, CI job). `decidedBy` must name a
   declared stakeholder (`docs/refinement.md`, the `stakeholder` rule). So
   the questions need one declared first. An example is `project-owner`, the
   role that decides this specification. Recommended: the role and the
   questions, in
   phase 1. So `decision_reason` and the open questions name the same four
   until the owner answers.

## 4. When an AI agent writes the specification

The rules, each resting on one that exists:

- **An agent never writes a reason as the owner's.** `decidedBy` names the
  role that decided. Only a decision that the role gave, in words or in a
  document, carries it. The answer is declared as a source of kind
  `interview` or `document` with its date. The decision cites it with the
  answer as what it says (`docs/refinement.md`, The decision that closes a
  question; `specarch decide --by --source`). An agent writes `decidedBy`
  only through that path, never from its own reading.
- **An agent's own conclusion is marked as its own.** An agent may conclude
  a fact from code or from a source's silence. Then the element is
  `origin: inferred` with a `why` that says from what, and a `should`
  question asks the owner to confirm it. `docs/from-sources.md` (section 2,
  "only the code has it") already prescribes this. An agent may also propose
  a design choice. Then it writes a decision with `status: proposed` and
  `proposedBy: agent`, its reasoning under `why` and the options it saw
  under `alternatives`. It also writes a question of kind `decision`,
  priority `should`, that blocks `#/decisions/<ID>`. The role that owns it
  decides it. The decision's option and the alternatives are its `options`.
  The question covers no missing key, since the decision is fully written.
  The decision does not list that question under `opens`, since
  `question_opened` refuses a decision that opens a question it later
  answers. The element that the proposal would shape stays as it is, or is
  written with the question blocking it. ADR-017 says that the question is
  the one licence for an incomplete element. A proposed decision governs
  nothing.
  An element rests only on an accepted decision (`origin_decision`), and
  `governs` follows the same rule (`decision_governs`).
- **A human confirms.** The owner answers the question. The agent then does
  these:

  - sets `status: accepted`
  - names the question under `answers`, which makes `decidedBy` required by
    the schema's `dependentRequired`
  - sets `decidedBy` to the answering role
  - removes the question
  - makes the decision cite the answer as its source, as every answered
    question does

  `specarch decide` writes a new decision today. A form that accepts an
  existing proposed one, `specarch decide <Q> --accept <ADR>`, is a later
  step (section 6, phase 3). Until then the agent makes the two edits by
  hand and validates. `decision_proposer` refuses an accepted decision with
  `proposedBy: agent` and no `decidedBy`, so an agent cannot accept its own
  proposal by mistake.
- **An unknown reason is an absence, never a sentence.** When the reason for
  an existing element is not known, `why` is left out. Sometimes the absence
  matters: a public element, a delete or a retirement. Then the agent writes
  a question of kind `material` or `decision`, priority `could` unless
  something waits, asking the role for the reason. The Reasons section of
  `gaps` lists the element until then. A `why` of "unknown", "reason not
  recorded" or "to be confirmed" is a placeholder (`docs/principles.md`,
  rule 6), and the agent never writes one. The validator could refuse such
  text, but a list of forbidden words is itself a guess. So the rule stays a
  rule for agents and reviewers (assumption: no validator rule).
- **Where the agent's own reason belongs.** Why the agent did what it did in
  an item goes into the commit message. In this repository it also goes into
  the day's `history/` file, as `CLAUDE.md` (History) requires. The
  specification's `why` is about the system. In a specification that tracks
  origin it is the stakeholders' account, not the agent's diary.
- **The editor's rule holds on the other side**: the Spec panel never
  answers for the owner. It never runs an agent from a card
  (`apps/myowncodeeditor/CLAUDE.md`, SpecArch and the Spec panel).

These rules go into `docs/from-sources.md`, section 5, the instructions
pasted into a specified repository, as two more lines.

## 5. What the editor would need

Items for the owner to approve, none built here, each naming what in
SpecArch it waits on. They belong to `apps/myowncodeeditor` and are
written here only so the owner sees the whole.

| Item | What | Waits on |
|---|---|---|
| E1 Why panel on every card | one disclosure on each element's card: `why`, `cites` as Notes, origin, the decision from `decidedIn` or from any decision's `governs` (title, decision, why, decidedBy, date, alternatives, a link to its card), the change requests whose `affects` name the element with each `reason` and `decision.why` (as Reach reads them), the question that blocks it; when all are empty, the line "No reason recorded" with Decide this… and Ask why… (a `could` question to a role) | nothing for what exists; `governs` and `alternatives` for those |
| E2 Decide this… | sdlc item 10 as planned: one sheet that writes the decision and sets `decidedIn` with `origin: decided`, or `governs` on the decision for a spec-first element | `governs` for the second form |
| E3 History on the card | sdlc item 15 as planned: `git log -L` over the element's lines, each commit with its message, the release that includes it and the change request or defect that names it; At <ref>… beside it | nothing |
| E4 A prompt at save | on ⌘S of a card whose edit changed an element that an approval or a released release covers: Decide this…, Change request…, or Save without a reason; the third records nothing and the Review round lists the element under "changed without a reason"; never per field, never on an unreleased element | the approval's `commit` (ADR-083 step 8) to know what is covered; until then the editor's own last-commit reading |
| E5 Delete…, Retire…, Deprecate… | the same three choices on Delete…; Retire… on a requirement and Deprecate… on a decision write the status and offer three: Decide this… (a decision for the retirement, and beside it the change record whose `affects.removes` names the element, the two linked as question 2 settles, since the record is what `retired_reason` reads), Change request… (the record alone, `affects.removes` naming it), or proceed with nothing recorded; the editor never asks for `why` on the element, since that is not the step's reason (section 3.2) | the record schema as it is; E2 for the first choice; `retired_reason` to show the warning after the third |
| E6 Reasons beside the diff | Compare since approval… and the Review round show, per changed element, the reason `diff` prints, and a filter "without a reason" | section 3.3 |
| E7 Agent proposals | a proposed decision with `proposedBy: agent` carries a badge "proposed by an agent, not confirmed"; Accept… asks the role and writes `status: accepted`, `decidedBy` and the question's removal; an agent is never offered the button | `proposedBy`, `decision_proposer` |
| E8 Filter: without a reason | Filters > Without a reason, the Reasons section of `gaps` computed from the model, each row opening its card | nothing; `specarch model` already lists `decidedIn`; `governs` once it exists |

## 6. A plan in phases

The smallest first step is phase 1 alone. It needs no design decision of the
owner's and adds no required key. The four reasons it asks for are the
owner's to give (question 7). It gives the reader the two things most asked
for: the reasoning on every decision and the list of what has none.

1. **Phase 1, additive, 0.7.x.** It adds:

- `alternatives` on a decision
- the warning `decision_reason`
- the Reasons section in `gaps` and the `questions` document (elements and
  decisions without a reason, by section)
- one question for each of the four accepted decisions without `why`
  (ADR-001, ADR-002, ADR-006, ADR-009): kind `decision`, priority `could`,
  blocking `#/decisions/<ID>`

The owner's role decides those questions, and it is declared first since the
specification has none (question 7), as section 4 prescribes. The agent
writes no `why` of its own for them. Each is written from the owner's answer
and cites it, and until then `decision_reason` lists them. Spec first: write
the keyword in `spec/`, with the ADR for this design. Change both validator
builds and add a conformance case in `spec/tests/`, `docs/conventions.md`
and `docs/refinement.md`. Then do E1 and E8 in the editor.
2. **Phase 2, additive.** Build ADR-083 step 8 (the approval's `commit`,
   `diff` inside one pre-release) and the reason beside each element in
   `diff`'s output. The agent runs it before finishing an item on an
   approved specification. Build `retired_reason` and the `change_applied`
   extension, both read from `records/`. They wait on no question (question
   5 asks only whether the warning becomes an error, phase 5). Then do E6
   and E4.
3. **Phase 3, additive, after question 4**: `proposedBy` and
   `decision_proposer`; `specarch decide <Q> --accept <ADR>`; the two
   lines in `docs/from-sources.md`'s agent instructions. Then E7.
4. **Phase 4, additive, after question 3**: `governs`,
   `decision_governs` and `decision_governs_twice`; `decision_decider`
   under `tracksOrigin`. Then E2, E5, E3.
5. **Phase 5, not taken.** Three changes would make a valid 1.0.0 file
   invalid, which no 1.x may do. They are `why` required on an accepted
   decision, `decidedBy` on every accepted decision and `retired_reason` as
   an error. Question 1
   is decided for the warnings, so the reasons stay the warnings of phases
   1, 2 and 4 (ADR-186).

Left out on purpose:

- a reason per field, parameter or step (they trace through their holder, as
  `why` does today)
- a comment or reviewer-remark record (S8 of the editor's plan: questions
  and change requests are the construct)
- a person's name anywhere (roles only)
- any reading of git by the validator (`docs/maintenance.md`)
