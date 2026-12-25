# From an old document to code: partial specifications, open questions and approval

A specification is rarely written from nothing. Most start from what exists:
a prose document, a running system, a folder of code. SpecArch reads such a
source into a specification that says exactly what the source supports. It
marks how each element is known. It lists what is still unknown as questions
to the people who can answer them. It refuses to generate code until the
questions have answers. It also refuses until the people the system is for
have read the result as documents and approved it. This document is the
design of that path. Most of it is built; the last section says what is
built and what the dispatcher queues next.

The path is:

    old document  ->  specification  ->  validation  ->  refinement  ->  refined documents  ->  code  ->  acceptance
                      extract, or an      validate        decide, and       document             approve,     a build in front
                      agent by hand       gaps            edit the spec     (and gaps)           generate     of its users
                            ^                                                                                      |
                            |          a remark is a change request: decision, question or rejection               |
                            +--------------------------------------------------------------------------------------+

- Old document: the prose documents of an existing system, or its code, are
  the input. They are declared as sources of the specification, so that
  every element can cite where it came from.
- Specification: the partial specification extracted from them. Every
  element carries its origin (stated, inferred or decided). What the source
  does not say is not invented: it is written as an open question.
- Validation: `specarch validate` checks the specification as always, and
  counts the open questions. `specarch gaps` lists them by stage, with what
  each blocks, who decides it, and which outputs are possible now.
- Refinement: the deciding stakeholder answers a question with a decision or
  with material. The answer becomes a decision record, the affected elements
  are written or corrected, the question is removed, and the specification is
  validated again. The list of questions shrinks until nothing blocks.
- Refined documents: `specarch document` writes the human documents from the
  specification, open questions marked in place. The stakeholders read
  them. That is how a specification is reviewed: in the form its readers
  will use.
- Code: `specarch approve` records that a stakeholder read current documents
  and approves this exact specification. `specarch generate` refuses to run
  without that record, or while a question blocks what the target reads.
- Acceptance: a build, a marked draft or the approved output, is put in
  front of the people who will use the system. They see the system there
  first and not in the documents. A remark is a change request or a defect
  record. It holds the build it is against, where it was seen, what was
  observed and expected, and its cause. It comes back into the specification
  as a decision, a question or a rejection. The next build carries the
  change (`docs/acceptance.md`). The path is a loop, not a line, because a
  specification is never complete.

The standard behind it is ISO/IEC/IEEE 29148:2018. Its rule for a complete
set of requirements is that the set holds no "to be defined", "to be
specified" or "to be resolved" clause. It says that you resolve them
iteratively within a time set by risk (5.2.6). It counts closure of such
items as a measure of the requirements work (6.6.3). It makes requirements
validation subject to approval by the project authority and the key
stakeholders (6.3.3.6). 29148 replaced IEEE Std 830-1998. That standard said
what a "to be determined" item must carry. That is why it is open, what must
be done to close it, who is responsible and by when (4.3.3). An open
question in SpecArch is that item, with those fields. The decision that
closes one is an architecture decision record in the form of Michael Nygard.

## Why a question, and not a placeholder

The Low IQ Tax principle (`docs/principles.md`, rule 6) forbids
placeholders: nothing half-defined is accepted as defined. Someone can type
in a value to make the schema pass ("TBD", "14 days (check this)", a made-up
permission). The rule is against exactly this, because it looks like data
and every tool downstream treats it as data.

An open question is the opposite of a placeholder. It says, in the
specification itself, that something is not known, what it is, who decides
it, and what cannot be finished until it is. The validator treats the
question as the only licence for an element to be incomplete. A required key
may be missing exactly where a question says it is unknown, and nowhere
else. So the "partial mode" the requirement asked for needs no switch. A
specification with open questions is a partial specification; one without is
complete. There is nothing to turn on, and no second set of rules to learn
(principle 8).

## Open questions

`questions` is a section of the specification. Each question is a named
object whose key is an ID in the usual form, such as `Q-12` or `OPEN-3`.

| Field | Holds |
|---|---|
| `question` | what is asked, as one plain question |
| `kind` | `decision`: the stakeholder decides; `material`: the stakeholder provides something to read (a document, a file, a screenshot, a record) |
| `priority` | `must`: what it blocks is not defined, and nothing that reads it can be generated; `should`: what it blocks is written as inferred and the stakeholder should confirm it before it is built on; `could`: the answer would improve the specification, but nothing waits for it |
| `blocks` | what cannot be final until it is answered: a stage name, a section name, or a pointer to an element (`#/entities/Loan`, `#/paths/~1loans/post`) or to a key of one (`#/requirements/BR-3/priority`) |
| `decidedBy` | the stakeholder who decides or provides, by key; a role, never a person |
| `options` | for a decision with a known set of answers: the answers, two or more, so that the question can be put as a choice |
| `names` | for a question that blocks one key a reader left out: the name the source gives there, such as the operation a workflow's trigger names, which only another surface declares; `specarch merge` writes it at the key and leaves the question out once a tree declares an element of that name |
| `why`, `cites` | why the question arises, and where in the source the ambiguity is |

29148 notes that risk and dependency set the time to resolve an open item.
The three priorities follow that note. `must` is the item everything depends
on, `could` the one nothing does.

### Where a question is written

You write a question in the folder of the stage it is about, with the
elements it blocks. A question about a requirement is under `requirements/`,
and one about an entity is under `design/`. A stage that has no folder has
its questions in the root file, like its other sections. `questions` is the
one section that every stage folder may hold. The loader merges them into
one section. The validator checks that a question sits in the stage of what
it blocks (`question_stage`). A question that blocks two stages is two
questions.

### What `blocks` may name

- A stage or section name, such as `tests` or `permissions`: the stage or
  section as a whole is not yet written, or not yet complete. Such a block
  covers no missing key; it says which outputs wait.
- A pointer to an element, `#/<section>/<name>`: the element exists by name
  but is not, or not fully, described. The element is written as far as it
  is known, down to an empty mapping when nothing but its name is known.
  The validator covers every required key missing at or under that pointer,
  and the warnings about the element.
- A pointer to a key of an element, `#/requirements/BR-3/priority`: that one
  key is unknown. The validator covers the missing key, and nothing else of
  the element. A response's `problem`, which a response must name once the
  specification declares problem types, is such a key.

An element can be unknown even by name. Such an element is not blocked by a
pointer. The question blocks its section and names it in the question text.
You can write an element as an empty mapping and block it, or block its
section. These are not two ways to say one thing. The first says that the
element exists and something refers to it (a relation may target it). The
second says that the section is not yet complete.

The section and name of the pointer must resolve. After them, the key tokens
must resolve down to at most one missing leaf, which is the key that the
question is about (`question_block`). The covering applies to `must`
questions only. A `should` question is about an element that is written, so
a key missing at its pointer is an ordinary error.

### What the validator does with them

- `validate` prints no line per open question. Authors and agents run it
  after every edit, and a list of a hundred known questions would bury
  the errors. The count goes into the summary line on standard error:
  `specarch: 1 input checked: 0 errors, 2 warnings, 12 open questions`.
- A required key can be missing at or under a pointer that a `must` question
  blocks. Such a key is covered: it is not reported, and `gaps` lists it
  under the question instead. A pointer to an element, written out in part
  or only by name, covers what is missing at or under it. A pointer to a key
  that is not there covers that key alone. So is a warning about the blocked
  element (its acceptance criteria, its traceability, its missing test
  cases). So is a permission that no role grants, when the question blocks
  that permission. So are a schema or view named like an entity, and a
  schema like a view, when the question blocks that schema or view. `merge`
  writes and asks it that way (ADR-132). A wrong value next to the gap is
  still an error.
- The rules are these. `question_block`: every `blocks` entry is a stage, a
  section, or a pointer that resolves as described. `stakeholder`:
  `decidedBy` is a stakeholder of the specification. `question_stage`: the
  question sits in the stage of what it blocks. `question_answered`: an
  accepted decision that `answers` a question which is still open (see
  below).

## Origin: how an element is known

Every element that may carry `why` and `cites` may carry `origin`:

| `origin` | Means | Must also carry |
|---|---|---|
| `stated` | the source says it; the element paraphrases the source | `cites`, at least one citation, naming the source and where in it (`origin_citation`) |
| `inferred` | the source does not say it; it was concluded from evidence, such as code, data or the source's silence | `why`, saying from what and how (`origin_reason`) |
| `decided` | a stakeholder decided it, answering a question or correcting the source | `decidedIn`, the decision record (`origin_decision`) |

The three words the requirement used were stated, inferred and missing.
Missing is not a value of `origin`, because a missing element has no element
to put the value on. The open question is the missing mark. It carries what
a mark could not: who decides and what it blocks. The third value is instead
`decided`, which is where every answered question ends up. So a reader can
tell what the source said from what a stakeholder settled.

An element without `origin` was written spec-first, as every element of
SpecArch's own specification is. A specification built from sources says so
once, in its root file, with `info.tracksOrigin: true`. From then on, every
element of a section that has no `origin` gets a warning (`origin_missing`).
The unfinished work of the stage is to say where each thing came from. You
declare the trigger. The validator does not infer it from the presence of
one `origin` somewhere. So one marked element never turns a quiet
specification into three hundred warnings. The warning covers the named
objects of the sections. It covers a section that is one element, such as
`caller` or `session`, as that element. A field, a parameter or a step
inherits the origin of the element that holds it unless it says otherwise.
`theme` and `accessibility`, which carry neither `why` nor `cites`, have no
origin and are not covered.

In the documents, an element's origin is one line before its Insight and
Notes: `Origin: stated in <source>, clause <x>`, `Origin: inferred`
(the Insight then says from what), or `Origin: decided in ADR-021`.

## The decision that closes a question

An answer is recorded as a decision in `decisions`, the architecture
decision records the specification already keeps, with two more fields:

| Field | Holds |
|---|---|
| `answers` | the questions this decision answers, by ID |
| `decidedBy` | the stakeholder who decided, by key; required with `answers` |

The `context` of the record carries the question, and `decision` carries the
answer. `consequences` carries the elements written or changed because of
it. `date` says when, and `cites` names the material that the answer rests
on. A stakeholder can give an answer in words, typed in the panel of the
agent queue or said in a meeting. It is declared as a source of kind
`interview` with its date. A document that they provided is a source of kind
`document`. The affected elements then carry `origin: decided` and
`decidedIn: ADR-021`. The question is removed from the specification,
because it is no longer true that the thing is unknown.

So who, when and from what are the `decidedBy`, `date` and `cites` of the
decision. The ID of the question lives on in `answers`, as text, since the
question itself is gone. The validator refuses an accepted decision that
`answers` a question which is still present (`question_answered`). Either
the question is open and the decision is `proposed`, or it is answered and
the question goes.

`specarch decide` does the two edits in one step (ADR-155):

    specarch decide Q-12 --by head-librarian --answer "14 days, as for an ordinary copy." --source head-librarian-interview spec

It writes the record as `design/decisions/<ID>.yaml`, a file of its own
under the next ID. The ID is `ADR-` and the largest number that any decision
carries plus one, at least three digits. The record is accepted and dated
`--date` or today. Its title is the question. Its context is the question
with its options, what it blocked and its Insight. Its decision is the
answer. Its consequences are the entries to be written from it. `answers`
holds the ID of the question and `decidedBy` holds the role. With
`--source`, the record is stated and cites that source with the answer as
what it says. It takes the entry of the question out of the file that holds
it by editing the text, the way it writes the marks. It removes the lines
from the problem marks above its key to the last line of its value. It also
removes the `questions` key with them when the entry was its only one. It
removes a file that is left with nothing but blank and comment lines. It
refuses an entry that is not in block style, with its line, so that you take
it out by hand. Then it prints one line per entry that the question blocked.
The line has the file and line of the deepest entry that exists and the keys
missing there, and what the entry is to carry:

    requirements/all.yaml:4: #/requirements/CASE-1/priority: write priority from ADR-002; mark #/requirements/CASE-1 with origin: decided and decidedIn: ADR-002

A question may block a decision, such as which engine to use inside a stack
an earlier decision set. No decision decides another (`origin_decision`), so
the new record rests on the blocked one instead. decide writes `restsOn`
with it in the record. It prints that the blocked decision keeps its own
origin. When the answer replaces it, it sets it to `status: superseded` with
`supersededBy` the new record (ADR-208). A specification on a meta-model
before 1.0 has no `restsOn`, and the line says to add it after
`specarch upgrade`:

    design/all.yaml:10: #/decisions/ADR-001: ADR-002 rests on ADR-001, written as restsOn in its record; ADR-001 keeps its own origin, since a decision is not decided by another decision, or, when ADR-002 replaces it, set status: superseded and supersededBy: ADR-002 on ADR-001

The command writes nothing into those entries. The answer is prose and the
entry is data. So the agent reads what the answer becomes there, and the
validator checks it. From that run on, the keys a `must` question covered
are errors at their entries until they are written. It refuses a question ID
that the specification does not hold, and names the open ones. It refuses a
`--by` that is not a stakeholder and a `--source` that the root file does
not declare. When the specification tracks origin, it refuses a run without
`--source`, since the record would be the one element without an origin. It
also refuses a specification whose `stages` do not list design, where
decisions live. It does not edit the root file.

A decision taken on top of earlier ones names them under `restsOn`.
`specarch decision why` and `specarch decision rests` print the chain each
way (`docs/conventions.md`, Why, citations and origin).

Decisions follow the form of Nygard because they already did, and because
the form fits. An answered question is a decision with a context (the
question), a decision (the answer) and consequences (what changed). A
decision is specification, not a record under `records/`, for the same
reason as the existing decisions. It describes why the system is as it is
now, and a later decision supersedes it rather than editing it. A change to
an approved specification is a change request, as `docs/maintenance.md`
designs. An answer to an open question of an unapproved one is not, since
nothing was promised yet.

## Asking a person

A question is recorded well; it also has to be asked well. People answer one
question with a choice better than a list. So the agent asks one at a time,
in the order that moves the most work, with an answer that it recommends. It
records each answer before it asks the next (ADR-209). The method comes from
the clarify command of Spec Kit (github.com/github/spec-kit, MIT), with two
differences. SpecArch computes the order from the specification, and there
is no fixed number of questions.

    specarch gaps --next spec

prints, per specification given, the one open question ranked first:

| Rank | Why |
|---|---|
| priority: `must`, then `should`, then `could` | a must question leaves keys undefined and stops everything that reads them |
| more outputs held up first | the documents of the outputs table whose sections it blocks, and code generation or each code target: the answer that releases more work is worth more |
| more `blocks` entries first | among equals, the answer that settles more entries |
| earlier stage first | an answer in requirements shapes design, not the other way |
| lower ID, as gaps orders IDs | so the order is the same on every run |

With it go who decides and what it blocks, with the keys missing there. It
also shows the outputs that it holds up and why it is asked (the `why` of
the question). It shows the options, each with its consequences, or what to
explain when none is written (ADR-255). It shows how many questions are
open. It gives the `decide` line that records the answer, with `--source`
naming the interview source that the root file declares. For a material
question it names a document source. Or it prints a line that says which
source to declare or choose:

    Next question in Case (spec/specarch.yaml), ranked first of 3 open questions: Q-1 (must, decision)

    How important is the five-book limit, and how is it shown to be met?

    - Decided by: owner
    - Blocks: #/requirements/CASE-1/priority, #/requirements/CASE-1/acceptance
    - Holds up: techspec document, requirements document, testplan document, traceability document, html document, code target echo and code target sql
    - Why it is asked: The old document lists the limit under "rules" without saying whether a release without it is acceptable.
    - Options, each with what choosing it leads to:
      1. must
         Consequences: not written; say what changes, what it costs, what it makes easier or harder later, what is hard to undo and who is affected
      2. should
         Consequences: not written; say what changes, what it costs, what it makes easier or harder later, what is hard to undo and who is affected
    - Record the answer: specarch decide Q-1 --by owner --answer "<answer>" --source owner-answer spec

    Put it to owner alone: say what it is about and what it blocks, explain every option and its consequences before naming any by its number, then recommend one and why; specarch help asking.

That is the case `gaps-next-json` as text, its folder named `spec`.

With `--json` the same is under `next`, one entry per specification. It has
the root file, the title, `openQuestions` and `question` (null when none is
open). `question` has its fields, `consequences` keyed by the text of the
option beside `options`, `holdsUp`, `decide` as arguments and
`recommendation: null`. The program does not recommend. The agent fills
`recommendation` with an answer and its reason before it passes the object
on, to a queue or to the stakeholder.

The procedure, which `specarch help asking` prints:

1. Run `specarch gaps --next`. Ask the stakeholder it names, a role; when
   the person at hand is not that role, pass the question on.
2. Put that one question alone, in its own words, with what it is about
   and what it blocks.
3. Give two to five options, from the question itself or written from the
   specification and its sources. Give each its meaning and what choosing it
   leads to. Mark one as recommended, with its reason and how sure you are.
   Then the person can accept it in a word after every option is explained.
4. Record the answer with the printed `decide` line. Use the full text of
   the option chosen, never "yes" or "2", and `--source` the interview.
5. Write the entries `decide` lists, then `specarch validate`.
6. Run `specarch gaps --next` again. An answer can settle other questions or
   open new ones. So you never ask a second question from the first ranking.

An option is never put by its ID alone: "is A-1 ok?" cannot be answered,
since the person knows neither what A-1 is nor what choosing it leads to. In
the message that the person reads, the agent says what the question is about
and why it must be decided now. It says what each option is in the terms of
the system, and what each leads to. That means what changes, what it costs
and what it makes easier or harder later. It also means what is hard to undo
and who is affected. It says which option it recommends and why, and only
then asks. You write what each option leads to once beside the question,
under `consequences` keyed by the text of the option. So every agent and
every person who asks tells the same thing, and a reviewer reads it with the
specification. validate warns of an option of a `must` or `should` decision
question without it (`question_consequences`, ADR-255). The rule is in the
agent guide, AGENTS.md and the skill that `specarch skill --out` writes into
a project. So the agents of a new project have it from the start.

It stops when no `must` or `should` question is left, or when the person
stops. Spec Kit stops after five questions to keep a session short. SpecArch
has no cap, since a specification is never complete and an unasked must
question leaves keys undefined. `gaps` lists what is left. A material
question is asked the same way, as a request for the file, and recorded with
the document received as its source.

How unsure the people are of an answer is not in the specification:
`certainty` is set only on questions a reader asks about code. So the
program ranks on what an answer unblocks, and the agent states its
uncertainty in the reason of its recommendation. The recommendation is not a
key of the question either. A key would change the meta-model and write a
guess into the design that no person has seen. The decision record already
keeps what was decided and where it came from.

## Approval

Stakeholders approve a specification by reading its documents. The approval
is a record, since it happens once per version:

    records/approvals/<version>.yaml

    specarchRecord: "1.0.0"
    kind: approval
    version: 1.0.0
    approvedBy: product-owner
    date: "2026-10-08"
    session: SES-4
    documents: [techspec, requirements, testplan]
    digest: sha256:9f86d081...

`specarch approve --by <stakeholder> [--session <ID>] [--date <date>] <folder>`
writes it after its checks. The specification has no error and no open
`must` or `should` question. `--by` is a stakeholder of the specification
and was heard. A communication, session, test session, interview or decision
names that stakeholder, as the rule `unheard` reads it. The record that
`--session` names is a session, test session or communication that lists
that role (ADR-239). At least one document target is configured, and every
configured document on disk is what the specification generates now. So what
the approver read is what is approved. The date is today unless given. The
record lives beside the specification's folder, under `records/`, where the
commissioning records and the records of `docs/maintenance.md` live.

The digest is over the files of the specification, not its version. The
version does not change while a specification is being written, and an
approval must be void the moment a file changes. It is the SHA-256 of every
`.yaml` file under the folder of the specification, in byte order of their
paths relative to that folder. Each goes in as its path, a zero byte, its
bytes and a zero byte. Two things of a file are left out: its problem marks,
and the ticks of its elements (`verified`, ADR-262). They say what a run
found and who read an element, not what was approved. Any other edit to any
of those files, a comment included, voids the approval. The approver then
reads and approves again.

In the words of 29148, the approved specification is a baseline (clause 3, a
formally approved version of a configuration item). Requirements validation
is subject to approval by the project authority and the key stakeholders
(6.3.3.6). The record names the role that gave it.

`approve`, which writes the record, and `generate`, which reads it, check
the shape of the record. The record schema that `docs/maintenance.md` plans
will hold it beside the other kinds; until then the shape is fixed here and
in `docs/conventions.md`.

## The gate on code generation

`specarch generate <target>` validates first, as it always did, then:

1. A `must` or `should` question can block a section or element that the
   target reads. It then refuses with status 1 and names the questions. The
   implementation file declares what a target reads, under
   `targets.<name>.reads`, as a list of sections. A target that does not
   declare it reads every section. The plug-in protocol has no word for what
   a plug-in reads. So the declaration sits with the other settings of the
   target, where the person who installed the plug-in writes it.
2. If `records/approvals/<version>.yaml` is missing, or its digest is not
   the digest of the files now, it refuses with status 1. It says why, and
   how to approve.

`--unapproved` lets a run through both, on purpose and visibly; the refusal
is the default. What it writes is a draft. Every file says that it is one.
It names the questions that block what the target reads and the state of the
approval. It carries the mark of each gap at its entry (ADR-066, ADR-086). A
specification with such a question cannot be approved, so the two refusals
are one case, output from a specification not approved yet.

`could` questions hold nothing. The documents are never refused. A
specification with open questions is exactly what the documents must show,
so that the people who decide can see them.

## The readiness report

`specarch gaps <folder>...` prints the open questions and what they hold up,
summary first:

- the counts: open questions by priority, and when the specification tracks
  origin, the elements by origin and the elements without one;
- the questions, grouped by stage in life-cycle order and within a stage by
  priority then ID. Each has its kind, who decides, what it blocks (and for
  a blocked element, which keys are missing), its options, its Insight and
  Notes;
- the outputs: one row per document target and per code target that the
  implementation files name. The row says if the output is ready, a draft
  (the questions that concern it), or waits. A waiting output lists the
  questions, and the approval that is missing or void.

A specification with errors is listed all the same. Its errors come after
the summary as problem lines. Its questions are those of what could be read.
A document is a draft while an error is in what it reads, and code
generation waits on every error. It exits 0 when no `must` or `should`
question is open and there is no error. It exits 1 when one is open or the
specification has errors, and 2 on a usage error. The same text is the
document target `questions`. `specarch document questions` writes it as
`questions.md` into the documents folder. So you hand over the open
questions with the other documents, and the stakeholders who decide them
read them. A specification without open questions gets a one-paragraph
document saying so; that is a fact worth handing over, not a placeholder.

## The documents during refinement

Every document shows the open questions where they bite:

- It goes under the heading of an element, or after a table labelled with
  the row. It comes after the Origin line and before the Insight:
  `Open question Q-12 (must, decision): What is the loan period for a reference copy? Decided by the head librarian.`
  Each question that blocks the element or a key of it has one paragraph.
- At the top of a document whose sections a question blocks, after the
  summary paragraph: `Draft: 3 open questions concern this document (Q-3,
  Q-7, Q-12); see the open questions document, or run specarch gaps.`

The documentor fixes which sections a document reads. The requirements
specification reads the requirements stage. The test plan reads the tests
and the requirements. The traceability matrix reads the needs, requirements,
tests, checks, monitors and every design section. The deployment guide reads
the deployment stage and the monitors. The commissioning procedure reads the
checks and the sign-off. The technical specification reads everything. A
question that blocks a stage concerns every document that reads a section of
it.

## Fit with the agent queue

The agent that builds a specification from a source writes the questions as
it goes, and ends its item with `specarch gaps`. To ask, it follows Asking a
person above: `specarch gaps --next --json` gives the one question to put
next, which it passes on with its recommendation filled. A dispatcher that
takes them all at once turns each `must` and `should` question into one
question to the person it is for. It gives the options when the question has
them. The `decidedBy` role says whose answer it is, and `blocks` says what
waits. The answer comes back to the agent. The agent records the decision
and removes the question with `specarch decide`, edits the elements that the
command printed and validates. Nothing is extracted again. A `could`
question is listed in the report and asked when there is time for it.

For that the report has a machine-readable form.
`specarch document problems` writes `problems.sarif` beside `problems.txt`
(`docs/diagnostics.md`, section 4). It holds every question as a result of
kind `open`. The interface is the property bags, and their keys stay: a
later release adds a key and never renames or takes one away (ADR-156).

| Where | Key | Holds |
|---|---|---|
| `runs[0].properties` | `specification` | the specification's folder, relative to the folder the log is in; what `specarch decide` is run on |
| | `title`, `version` | the specification's title and version, to name it to a person |
| a result with `kind: open` | `partialFingerprints.specarchId/v1` | the question's ID, such as `Q-12`; the same between runs, and what `specarch decide` is given |
| | `message.text` | the question with its priority, kind, decider and how to answer, as one sentence, for a reader who sees only the message |
| | `locations[0]` | the questions file and line, and the pointer `/questions/<ID>` |
| | `relatedLocations` | each entry the question blocks, with the keys missing there, and each source it cites, one note each |
| `…properties` | `question` | the question as one paragraph |
| | `priority` | `must`, `should` or `could` |
| | `questionKind` | `decision` or `material` |
| | `certainty` | `certain` or `suspected`, for a question a reader asked about code; absent otherwise |
| | `decidedBy` | the stakeholder's key; absent when the question names none, which the dispatcher asks the owner about |
| | `options` | the options, in the question's order; absent when there are none |
| | `blocks` | the `blocks` entries as written, a stage, a section or a pointer each |
| | `why` | the question's Insight, why it is open; absent when there is none |

The side of the agent queue reads the log after `specarch document problems`
and takes every result of kind `open`. For each `must` and `should` one, it
puts `question` and `options` to the person who holds the role `decidedBy`.
`blocks` says what waits and `why` says why it is asked. It lists a `could`
one and asks when there is time. With the answer it declares the answer as a
source of kind `interview` in the root file. Then it runs this in the folder
`specification`, resolved from the folder of the log:

    specarch decide <specarchId/v1> --by <decidedBy> --answer "<the answer>" --source <that source> .

Then it hands the lines `decide` printed to the agent, which writes the
entries from the answer and validates. The outputs table stays in the
questions document, where the people who read it look.

## Old document against refined document

Before approving, the reviewer wants to see what the refinement changed
against the old document: what was clarified, added, corrected or dropped, and why.
`specarch document comparison` writes it as `comparison.md` (ADR-157),
derived from what this design adds, without a separate comparison format:

| Bucket | How it is known |
|---|---|
| kept | elements with `origin: stated`, with the clause of the old document they cite; one whose citation names no source is listed apart, with the validator's error at it; an element in two tables, citing two sources or a named and a nameless one, has its problems marked once, under the first |
| clarified | elements with `origin: inferred`: the old document left them implicit; the Insight says from what they were concluded |
| added or corrected | elements with `origin: decided`, each with its decision and the decision's `why`: corrected when the element cites a source other than an interview, since that source said something at that place; added otherwise |
| dropped | clauses of the old document that no element cites; a clause only a question cites is named as asked about, and a decision's citation does not count, since the decisions are not compared |

The fourth bucket needs the outline of the old document, so that an uncited
clause can be found. A source lists it as its `clauses`, each a number and a
title. `specarch gaps` shows, per source, the elements that each clause
produced. The comparison shows the clauses that produced nothing
(`docs/from-sources.md`). A citation that names a clause the source does not
list is the warning `source_clause`. The decisions and the questions are not
compared: they are the refinement's own record. The comparison is a
refinement document like the questions document and the problems files. It
is never a draft, it is not in the outputs table, and it is not among the
documents that an approval is of.

## Stack-neutral and stack-specific

| In the specification (stack-neutral) | In the implementation file (one stack) |
|---|---|
| questions, their priorities and what they block | which sections each code target reads (`targets.<name>.reads`) |
| origin and the decisions that answer questions | |
| the approval record, beside the specification | |

## What this changes in the stage design, and why

- A section `questions` that every stage folder may hold. The one exception
  to "one section, one stage", because a question belongs with what it is
  about, and questions arise at every stage.
- `origin` and `decidedIn` on every element that carries `why` and `cites`,
  in the specification and in implementation files; `tracksOrigin` in
  `info`.
- `answers` and `decidedBy` on a decision.
- `reads` on a target of an implementation file.
- The record kind `approval`, under `records/approvals/`.
- Verbs: `gaps` and `approve`; `generate` gains `--unapproved` and the gate;
  `document` gains the target `questions`.
- Rules: `question_block`, `question_stage`, `question_answered`,
  `origin_citation`, `origin_reason`, `origin_decision` and the warning
  `origin_missing`. `decidedBy` uses the existing `stakeholder` rule.

## The Go and the Swift build

Everything that the validator does is in both builds, with the same output.
That covers the handling of `questions` by the loader, the seven rules and
the covering of missing keys and warnings. It covers the count of open
questions. `gaps`, `approve` and the `questions` document are verbs in the
family of `document` and `generate`. The Swift build does not have them. It
answers them with status 2, as it does those, and its implementation file
says so.

## Implementation items

Built in the item that wrote this design, specification first:

1. The schema has `questions`, `origin`, `decidedIn`, `tracksOrigin`,
   `answers`, `decidedBy` and `reads`. Both validator builds read
   `questions` from any stage folder. They have the seven rules, the
   covering and the count, with conformance cases for each.
2. `specarch gaps` and the document target `questions`; the Origin line, the
   open-question paragraphs and the draft notice in every document.
3. `specarch approve`, the approval record and the gate in `generate`, with
   `--unapproved` and `reads`.
4. `docs/stages.md`, `docs/conventions.md`, `docs/generators.md`,
   `docs/extraction.md`, the README and the roadmap.

For the dispatcher to queue, in this order:

1. `specarch decide` is built (ADR-155, `spec/tests/decide-*`), as The
   decision that closes a question describes it.
2. SpecArch's side of the dispatcher reading `problems.sarif` is built
   (ADR-156): the log carries what Fit with the agent queue lists. The agent
   queue has its own item for this. It covers how the dispatcher reads it
   and asks the people who decide.
3. The document target `comparison` is built (ADR-157,
   `spec/tests/document-writes-comparison`). The rule for a citation that
   names a clause its source does not list is `source_clause`.
4. Build the approval record in the record schema of `docs/maintenance.md`
   when that schema is built (its item 2). Add the rule that the version of
   an approval is the version of the specification.
5. A plug-in declares `reads` itself, in its answer to a probe request, when
   a plug-in exists that would use it.
