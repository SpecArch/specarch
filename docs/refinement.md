# From an old document to code: partial specifications, open questions and approval

A specification is rarely written from nothing. Most start from what exists:
a prose document, a running system, a folder of code. SpecArch reads such a
source into a specification that says exactly what the source supports, marks
how each element is known, lists what is still unknown as questions to the
people who can answer them, and refuses to generate code until the questions
are answered and the people the system is for have read and approved the
result in document form. This document is the design of that path. Most of it is built; the
last section says what is built and what the dispatcher queues next.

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
- Code: `specarch approve` records that a stakeholder read current
  documents and approves this exact specification; `specarch generate` refuses to run
  without that record, or while a question blocks what the target reads.
- Acceptance: a build, a marked draft or the approved output, is put in
  front of the people who will use the system, who see it there first and
  not in the documents. A remark is a change request or a defect record
  with the build it is against, where it was seen, what was observed and
  expected, and its cause; it comes back into the specification as a
  decision, a question or a rejection, and the next build carries the
  change (`docs/acceptance.md`). The path is a loop, not a line, because a
  specification is never complete.

The standards behind it are ISO/IEC/IEEE 29148:2018, whose rule for a complete
set of requirements is that it holds no "to be defined", "to be specified" or
"to be resolved" clause, and that resolving them is iterative within a time
set by risk (5.2.6); the same standard counts closure of such items as a
measure of the requirements work (6.6.3) and makes requirements validation
subject to approval by the project authority and the key stakeholders
(6.3.3.6). IEEE Std 830-1998, which 29148 replaced, said what a "to be
determined" item must carry: why it is open, what must be done to close it,
who is responsible and by when (4.3.3). An open question in SpecArch is that
item, with those fields. The decision that closes one is an architecture
decision record in the form of Michael Nygard.

## Why a question, and not a placeholder

The Low IQ Tax principle (`docs/principles.md`, rule 6) forbids placeholders:
nothing half-defined is accepted as defined. A value typed in to make the
schema pass ("TBD", "14 days (check this)", a made-up permission) is exactly
the thing the rule is against, because it looks like data and every tool
downstream treats it as data.

An open question is the opposite of a placeholder. It says, in the
specification itself, that something is not known, what it is, who decides
it, and what cannot be finished until it is. The validator treats the
question as the only licence for an element to be incomplete: a required key
may be missing exactly where a question says it is unknown, and nowhere
else. So the "partial mode" the requirement asked for needs no switch. A specification with
open questions is a partial specification; one without is complete. There is
nothing to turn on, and no second set of rules to learn (principle 8).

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

The three priorities follow 29148's note that the time to resolve an open
item is set by risk and dependency. `must` is the item everything depends
on, `could` the one nothing does.

### Where a question is written

A question is written in the folder of the stage it is about, with the
elements it blocks: a question about a requirement under `requirements/`,
one about an entity under `design/`. A stage that has no folder has its
questions in the root file, like its other sections. `questions` is the one
section that every stage folder may hold; the loader merges them into one
section, and the validator checks that a question sits in the stage of what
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

An element that is not even known by name is not blocked by pointer; the
question blocks its section and names it in the question text. Writing an
element as an empty mapping and blocking it, or blocking its section, are
not two ways to say one thing: the first says the element exists and is
referred to (a relation may target it), the second says the section is not
yet complete.

The pointer's section and name must resolve; after them, the key tokens must
resolve down to at most one missing leaf, which is the key the question is
about (`question_block`). The covering applies to `must` questions only: a
`should` question is about an element that is written, so a key missing at
its pointer is an ordinary error.

### What the validator does with them

- `validate` prints no line per open question. Authors and agents run it
  after every edit, and a list of a hundred known questions would bury
  the errors. The count goes into the summary line on standard error:
  `specarch: 1 input checked: 0 errors, 2 warnings, 12 open questions`.
- A required key missing at or under a pointer a `must` question blocks is
  covered: it is not reported, and `gaps` lists it under the question
  instead. A pointer to an element, written out in part or only by name,
  covers what is missing at or under it; a pointer to a key that is not
  there covers that key alone. So is a
  warning about the blocked element (its acceptance criteria, its
  traceability, its missing test cases), a permission no role grants when
  the question blocks that permission, and a schema or a view named like
  an entity, or a schema like a view, when the question blocks that schema
  or view, as `merge` writes and asks it (ADR-132). A wrong value next to
  the gap is still an error.
- The rules: `question_block` (every `blocks` entry is a stage, a section,
  or a pointer that resolves as described), `stakeholder` (`decidedBy` is a
  stakeholder of the specification), `question_stage` (the question sits in
  the stage of what it blocks) and `question_answered` (an accepted decision
  that `answers` a question which is still open; below).

## Origin: how an element is known

Every element that may carry `why` and `cites` may carry `origin`:

| `origin` | Means | Must also carry |
|---|---|---|
| `stated` | the source says it; the element paraphrases the source | `cites`, at least one citation, naming the source and where in it (`origin_citation`) |
| `inferred` | the source does not say it; it was concluded from evidence, such as code, data or the source's silence | `why`, saying from what and how (`origin_reason`) |
| `decided` | a stakeholder decided it, answering a question or correcting the source | `decidedIn`, the decision record (`origin_decision`) |

The three words the requirement used were stated, inferred and missing. Missing is not a
value of `origin`, because a missing element has no element to put the value
on: the open question is the missing mark, and it carries what a mark could
not (who decides, what it blocks). The third value is instead `decided`,
which is where every answered question ends up, so that a reader can tell
what the source said from what a stakeholder settled.

An element without `origin` was written spec-first, as every element of
SpecArch's own specification is. A specification built from sources says
so once, in its root file, with `info.tracksOrigin: true`; from then on every
element of a section that has no `origin` is reported, as a warning
(`origin_missing`), since the stage's unfinished work is to say where each
thing came from. The trigger is declared, not inferred from the presence of
one `origin` somewhere, so that one marked element never turns a quiet
specification into three hundred warnings. The warning covers the named
objects of the sections, and a section that is one element, such as
`caller` or `session`, as that element; a field, a parameter or a step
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

The record's `context` carries the question, `decision` the answer,
`consequences` the elements written or changed because of it, `date` when,
and `cites` the material the answer rests on. An answer the stakeholder gave
in words, typed in the agent queue's panel or said in a meeting, is declared
as a source of kind `interview` with its date; a document they provided is a
source of kind `document`. The affected elements then carry
`origin: decided` and `decidedIn: ADR-021`, and the question is removed from
the specification, because it is no longer true that the thing is unknown.

So who, when and from what are the decision's `decidedBy`, `date` and
`cites`; the question's ID lives on in `answers`, as text, since the question
itself is gone. The validator refuses an accepted decision that `answers` a
question still present (`question_answered`): either the question is open,
and the decision is `proposed`, or it is answered, and the question goes.

`specarch decide` does the two edits in one step (ADR-155):

    specarch decide Q-12 --by head-librarian --answer "14 days, as for an ordinary copy." --source head-librarian-interview spec

It writes the record as `design/decisions/<ID>.yaml`, a file of its own
under the next ID (`ADR-` and the largest number any decision carries
plus one, at least three digits), accepted and dated `--date` or today:
the question as its title, the question with its options, what it blocked
and its Insight as the context, the answer as the decision, the entries
to be written from it as the consequences, the question's ID under
`answers` and the role under `decidedBy`; with `--source` the record is
stated and cites that source with the answer as what it says. It takes the
question's entry out of the file that holds it by editing the text, the
way the marks are written: the lines from the problem marks above its key
to the last line of its value, and the `questions` key with them when the
entry was its only one; a file left with nothing but blank and comment
lines is removed, and an entry not in block style is refused with its
line, to be taken out by hand. Then it prints one line per entry the
question blocked, with the file and line of the deepest entry that exists
and the keys missing there, and what the entry is to carry:

    requirements/all.yaml:4: #/requirements/CASE-1/priority: write priority from ADR-002; mark #/requirements/CASE-1 with origin: decided and decidedIn: ADR-002

A question may block a decision, such as which engine to use inside a stack
an earlier decision set. No decision is decided by another
(`origin_decision`), so the new record rests on the blocked one instead:
decide writes `restsOn` with it in the record, and prints that the blocked
decision keeps its own origin, or is set to `status: superseded` with
`supersededBy` the new record when the answer replaces it (ADR-208). A
specification on a meta-model before 1.0 has no `restsOn`, and the line says
to add it after `specarch upgrade`:

    design/all.yaml:10: #/decisions/ADR-001: ADR-002 rests on ADR-001, written as restsOn in its record; ADR-001 keeps its own origin, since a decision is not decided by another decision, or, when ADR-002 replaces it, set status: superseded and supersededBy: ADR-002 on ADR-001

The command writes nothing into those entries: the answer is prose and the
entry is data, so what the answer becomes there is the agent's reading of
it, which the validator checks. From that run on, the keys a `must`
question covered are errors at their entries until they are written. It
refuses a question ID the specification does not hold, naming the open
ones, a `--by` that is not a stakeholder, a `--source` the root file does
not declare, and, when the specification tracks origin, a run without
`--source`, since the record would be the one element without an origin;
and it refuses a specification whose `stages` do not list design, where
decisions live, rather than editing the root file.

A decision taken on top of earlier ones names them under `restsOn`, and
`specarch decision why` and `specarch decision rests` print the chain
each way (`docs/conventions.md`, Why, citations and origin).

Decisions follow Nygard's form because they already did, and because the
form fits: an answered question is a decision with a context (the question),
a decision (the answer) and consequences (what changed). A decision is
specification, not a record under `records/`, for the same reason the
existing decisions are: it describes why the system is as it is now, and a
later decision supersedes it rather than editing it. A change to an approved
specification is a change request, as `docs/maintenance.md` designs; an
answer to an open question of an unapproved one is not, since nothing was
promised yet.

## Asking a person

A question is recorded well; it also has to be asked well. People answer
one question with a choice better than a list, so the agent asks one at a
time, in the order that moves the most work, with an answer it
recommends, and records each answer before it asks the next (ADR-209). The
method comes from Spec Kit's clarify command (github.com/github/spec-kit,
MIT), with two differences: the order is computed from the specification,
and there is no fixed number of questions.

    specarch gaps --next spec

prints, per specification given, the one open question ranked first:

| Rank | Why |
|---|---|
| priority: `must`, then `should`, then `could` | a must question leaves keys undefined and stops everything that reads them |
| more outputs held up first | the documents of the outputs table whose sections it blocks, and code generation or each code target: the answer that releases more work is worth more |
| more `blocks` entries first | among equals, the answer that settles more entries |
| earlier stage first | an answer in requirements shapes design, not the other way |
| lower ID, as gaps orders IDs | so the order is the same on every run |

With it go who decides, what it blocks with the keys missing there, the
outputs it holds up, why it is asked (the question's `why`), the options,
each with its consequences or what to explain when none is written
(ADR-255), how many questions are open, and the `decide` line that records the answer, with `--source`
naming the interview source the root file declares (a document source for
a material question), or a line saying which to declare or choose:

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

With `--json` the same is under `next`, one entry per specification: the
root file, the title, `openQuestions`, and `question` (null when none is
open) with its fields, `consequences` keyed by the option's text beside
`options`, `holdsUp`, `decide` as arguments and
`recommendation: null`. The program does not recommend: the agent fills
`recommendation` with an answer and its reason before it passes the
object on, to a queue or to the stakeholder.

The procedure, which `specarch help asking` prints:

1. Run `specarch gaps --next`. Ask the stakeholder it names, a role; when
   the person at hand is not that role, pass the question on.
2. Put that one question alone, in its own words, with what it is about
   and what it blocks.
3. Give two to five options, the question's own or ones written from the
   specification and its sources, each with its meaning and what choosing
   it leads to, one marked recommended with its reason and how sure the
   agent is, so the person can accept it in a word once every option has
   been explained.
4. Record the answer with the printed `decide` line: the full text of the
   option chosen, never "yes" or "2", and `--source` the interview.
5. Write the entries `decide` lists, then `specarch validate`.
6. Run `specarch gaps --next` again: an answer can settle other questions
   or open new ones, so a second question is never asked from the first
   ranking.

An option is never put by its ID alone: "is A-1 ok?" cannot be answered,
since the person knows neither what A-1 is nor what choosing it leads to.
In the message the person reads, the agent says what the question is
about and why it must be decided now, what each option is in the
system's own terms, what each leads to (what changes, what it costs, what
it makes easier or harder later, what is hard to undo, who is affected),
and which it recommends and why, and only then asks. What each option
leads to is written once beside the question, under `consequences` keyed
by the option's text, so every agent and every person who asks tells the
same thing and a reviewer reads it with the specification; validate warns
of an option of a `must` or `should` decision question without it
(`question_consequences`, ADR-255). The rule is in the agent guide,
AGENTS.md and the skill that `specarch skill --out` writes into a
project, so a new project's agents have it from the start.

It stops when no `must` or `should` question is left, or when the person
stops. Spec Kit stops after five questions to keep a session short;
SpecArch has no cap, since a specification is never complete and a must
question left unasked leaves keys undefined, and `gaps` lists what is
left. A material question is asked the same way, as a request for the
file, and recorded with the document received as its source.

How unsure the people are of an answer is not in the specification:
`certainty` is set only on questions a reader asks about code. So the
program ranks on what an answer unblocks, and the agent states its
uncertainty in the reason of its recommendation. The recommendation is not
a key of the question either: it would change the meta-model and write a
guess into the design that no person has seen, and the decision record
already keeps what was decided and where it came from.

## Approval

A specification is approved by reading its documents. The approval is a
record, since it happens once per version:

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
writes it, after checking that the specification has no error, that no
`must` or `should` question is open, that `--by` is a stakeholder of the
specification and was heard (a communication, session, test session,
interview or decision names it, as the rule `unheard` reads it), that the
record `--session` names is a session, test session or communication that
lists that role (ADR-239), and that at least one document target is configured and every configured
document on disk is what the specification generates now, so that what the
approver read is what is approved. The date is today unless given. The record
lives beside the specification's folder, under `records/`, where the
commissioning records and the records of `docs/maintenance.md` live.

The digest is over the specification's files, not its version: the version
does not change while a specification is being written, and an approval must
be void the moment a file changes. It is the SHA-256 of every `.yaml` file
under the specification's folder, taken in byte order of their paths
relative to that folder, each as its path, a zero byte, its bytes and a zero
byte. Any edit to any of those files, a comment included, voids the
approval, and the approver reads and approves again.

In 29148's words, the approved specification is a baseline (clause 3, a
formally approved version of a configuration item), and requirements
validation is subject to approval by the project authority and the key
stakeholders (6.3.3.6). The record names the role that gave it.

The record's shape is checked by `approve`, which writes it, and by
`generate`, which reads it. The record schema that `docs/maintenance.md`
plans will hold it beside the other kinds; until then the shape is fixed here
and in `docs/conventions.md`.

## The gate on code generation

`specarch generate <target>` validates first, as it always did, then:

1. If a `must` or `should` question blocks a section or element the target
   reads, it refuses with status 1 and names the questions. What a target
   reads is declared in the implementation file, under `targets.<name>.reads`,
   as a list of sections; a target that does not declare it reads every
   section. The plug-in protocol has no word for what a plug-in reads, so the
   declaration sits with the target's other settings, where the person who
   installed the plug-in writes it.
2. If `records/approvals/<version>.yaml` is missing, or its digest is not the
   digest of the files now, it refuses with status 1 and says why, and how to
   approve.

`--unapproved` lets a run through both, on purpose and visibly; the
refusal is the default. What it writes is a draft: every file says it is
one, names the questions that block what the target reads and the
approval's state, and carries each gap's mark at its entry (ADR-066,
ADR-086). A specification with such a question cannot be approved, so the
two refusals are one case, output from a specification not approved yet.

`could` questions hold nothing. The documents are never refused: a
specification with open questions is exactly what the documents must show,
so that the people who decide can see them.

## The readiness report

`specarch gaps <folder>...` prints the open questions and what they hold up,
summary first:

- the counts: open questions by priority, and when the specification tracks
  origin, the elements by origin and the elements without one;
- the questions, grouped by stage in life-cycle order and within a stage by
  priority then ID, each with its kind, who decides, what it blocks (and for
  a blocked element, which keys are missing), its options, its Insight and
  Notes;
- the outputs: one row per document target and per code target the
  implementation files name, saying whether it is ready, a draft (the
  questions that concern it), or waits (the questions, and the approval that
  is missing or void).

A specification with errors is listed all the same: its errors come after
the summary as problem lines, its questions are those of what could be
read, a document is a draft while an error is in what it reads, and code
generation waits on every error. It exits 0 when no `must` or
`should` question is open and there is no error, 1 when one is open or
the specification has errors, and 2 on a usage error. The same text is the
document target `questions`, written as `questions.md` into the documents'
folder by `specarch document questions`, so that the open questions are
handed over with the other documents and read by the stakeholders who decide
them. A specification without open questions gets a one-paragraph document
saying so; that is a fact worth handing over, not a placeholder.

## The documents during refinement

Every document shows the open questions where they bite:

- Under an element's heading, or after a table labelled with the row, after
  the Origin line and before the Insight: `Open question Q-12 (must,
  decision): What is the loan period for a reference copy? Decided by the
  head librarian.` One paragraph per question that blocks the element or a
  key of it.
- At the top of a document whose sections a question blocks, after the
  summary paragraph: `Draft: 3 open questions concern this document (Q-3,
  Q-7, Q-12); see the open questions document, or run specarch gaps.`

Which sections a document reads is fixed in the documentor: the requirements
specification reads the requirements stage; the test plan the tests and the
requirements; the traceability matrix the needs, requirements, tests, checks,
monitors and every design section; the deployment guide the deployment
stage and the monitors; the commissioning procedure the checks and the
sign-off; the technical specification everything. A question that blocks a
stage concerns every document that reads a section of it.

## Fit with the agent queue

The agent that builds a specification from a source writes the questions as
it goes, and ends its item with `specarch gaps`. To ask, it follows Asking
a person above: `specarch gaps --next --json` gives the one question to put
next, which it passes on with its recommendation filled. A dispatcher
that takes them all at once turns each
`must` and `should` question into one question to the person it is for,
with the options when the question has them, the `decidedBy` role saying
whose answer it is, and `blocks` saying what waits. The answer comes back
to the agent, which records the decision and removes the question with
`specarch decide`, edits the elements the command printed and validates;
nothing is re-extracted. A `could` question is listed in the
report and asked when there is time for it.

For that the report has a machine-readable form: `problems.sarif`, which
`specarch document problems` writes beside `problems.txt`
(`docs/diagnostics.md`, section 4), holds every question as a result of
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

The agent queue's side reads the log after `specarch document problems`,
takes every result of kind `open`, and for each `must` and `should` one
puts `question` and `options` to the person who holds the role
`decidedBy`, with `blocks` saying what waits and `why` saying why it is
asked; a `could` one it lists and asks when there is time. With the answer
it declares the answer as a source of kind `interview` in the root file,
and runs, in the folder `specification` resolved from the log's folder:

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

The fourth bucket needs the outline of the old document, so that an
uncited clause can be found. A source lists it as its `clauses`, each a
number and a title; `specarch gaps` shows, per source, the elements each
clause produced, and the comparison the clauses that produced nothing
(`docs/from-sources.md`). A citation that names a clause the source does
not list is the warning `source_clause`. The decisions and the questions
are not compared: they are the refinement's own record. The comparison
is a refinement document like the questions document and the problems
files: never a draft, not in the outputs table, and not among the
documents an approval is of.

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

Everything the validator does is in both builds, with the same output: the
loader's handling of `questions`, the seven rules, the covering of missing
keys and warnings, and the count of open questions. `gaps`, `approve` and
the `questions` document are verbs in the family of `document` and
`generate`, which the Swift build does not have; it answers them with status
2, as it does those, and its implementation file says so.

## Implementation items

Built in the item that wrote this design, specification first:

1. The schema: `questions`, `origin`, `decidedIn`, `tracksOrigin`,
   `answers`, `decidedBy` and `reads`; both validator builds read
   `questions` from any stage folder; the seven rules, the covering, the
   count; conformance cases for each.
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
   (ADR-156): the log carries what Fit with the agent queue lists. The
   dispatcher's reading of it, and its putting the questions to the people
   who decide, is the agent queue's own item.
3. The document target `comparison` is built (ADR-157,
   `spec/tests/document-writes-comparison`); the rule for a citation that
   names a clause its source does not list is `source_clause`.
4. The approval record in the record schema of `docs/maintenance.md`, when
   that schema is built (its item 2), with the rule that an approval's
   version is the specification's.
5. `reads` declared by a plug-in itself, in its answer to a probe request,
   once a plug-in exists that would use it.
