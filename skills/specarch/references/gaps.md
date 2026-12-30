# specarch gaps

```
specarch gaps [--next] <paths>...
```

List the open questions and what they hold up.

Validates its input first. It prints the problems of each estate
given, one line each as validate prints them, since no module's
document holds them (ADR-113). Then it prints the open questions
document, of a specification with errors too (ADR-065). That is the
text `document questions` writes, from its title. It gives the counts
by priority. It gives the decisions each stakeholder must take and the
material each must provide; a material question counts only as the
second. It gives the elements by origin when the specification tracks
it. It gives how many elements are verified, changed after they were
verified, and not verified (ADR-262). Tables list the elements of each
state, with the role, the person and the time of each tick. An
element that could not be read is in no count, and the line says so.
When the specification has errors,
it gives them, one problem line each. Then come the decision questions of what could be read. They go
in groups by stage in life-cycle order, and within a stage by priority
then ID. Then come the material questions in a group of their own,
Material to provide, in the same order (ADR-120). Each question gives
who decides, or for material whom it is needed from. A question with
no decidedBy says that no role is named. The counts per stakeholder
give such questions last, with the same text. Each question gives what
it blocks, and for a blocked element, which keys are missing there. It
gives the name it gives for the key it blocks, with the file and line
of the element that leaves the key out. It gives its options, and the
decision that opened it when one did. With that decision come the
questions that decision answered, and so on back along the chain. Last
come its Insight and Notes.

Then come the open risks and the risks that need a tick (ADR-263).
Each has its status, its impact and what is missing. The mark `!`
stands at a risk that nobody has read and promised to act on, and at
a risk that changed after its tick. A risk changes neither the state
of an output nor the exit status.

Then come the references into other specifications that are not
resolved. Each gives where it stands, and the specification and
version it names. Each gives what it waits on: the specification not
given, or the must question that blocks the element there. Then, when
a source lists its clauses, comes the coverage. For each such source,
it gives the elements each clause produced and how many clauses
produced nothing. It also gives the citations outside the listed
clauses. Then come the outputs, one row per document target and per
code target the implementation files name. Each output is ready, a
draft or waiting. A draft gives the questions and the errors that
concern it. Waiting gives the errors, the questions, and the approval
that is missing or void. The questions are given per stage as how
many, and the first three by priority then ID.

With `--next` it prints the same problem lines. Then, for each
specification given, it prints only the one open question to put to a
person next (ADR-209). Priority ranks first: must, should, could. Then
comes how many outputs it holds up, more first. These outputs are the
documents of the outputs table whose sections it blocks, and code
generation. Then comes how many entries it blocks, more first. Then
comes the stage in life-cycle order, then the ID as gaps orders IDs. A
line names the specification, the question with its priority and kind,
and how many questions are open. Then comes the question. Then come
who decides it, or for material whom it is needed from, and what it
blocks, with the keys missing there. Then come the outputs it holds
up. Then comes why it is asked: the question's why, or what to say
when none is written. Then come its options, each on its line with a
Consequences line under it (ADR-255). That line is the text the
question gives for the option under consequences, or what to explain
when none is written. Last comes the decide command that records the
answer. It holds the question, the stakeholder, the folder and
`--source`. `--source` names the interview source the root file
declares, or for material the document source. When there is none, it
says which to declare. When there are several, it says which to
choose. A specification without an open question prints that it has
none.

A question can have no decidedBy. The text then says that no role is
named. It tells the reader to find the role and to write it under
decidedBy before the question is put. The command has `<stakeholder>`
in the place of the stakeholder.

The text ends with the rule for whoever puts the question. Say what it
is about and what it blocks. Explain every option and its consequences
before naming any by its number. Then recommend one and why. The
errors of an invalid specification are printed first as problem lines.
Its next question is still ranked from what could be read. With
`--json` the output object holds `next`, one entry per specification.
An entry holds `specification` (the root file), `openQuestions`, and
`question`, null when none is open. The question has `id`, `question`,
`kind`, `priority`, `decidedBy`, `stage` and `blocks`. It has
`missing`, the keys missing per blocked pointer, and `holdsUp` and
`options`. It has `consequences`, what follows from each option, keyed
by the option's text, only those written. It has `insight`,
`certainty` and `names` as the question has them. It has `decide`, the
command as arguments, with the answer as `<answer>`. When the question
names no role, `decidedBy` is empty and the command has
`<stakeholder>`. It has `recommendation`, always null. The agent fills
it with the answer it recommends and why before it puts the question
(`specarch help asking`).

The intent comes before any open question, on every profile (ADR-244).
The first gap in the intent is printed in the question's place. The
first such gap is a specification with requirements and no problem, as
the validator's `problem_missing` sees it. The next is the first
accepted goal with no measure or no target. The entry names the rule
and the pointer and the question in plain words. It names who to ask
(the owner of the system) and the keys the answer is written as. It
names the open question ranked first that comes after it. With
`--json` each entry holds `intent`, beside `question` as before.
`intent` is null when there is none, and otherwise holds `rule`,
`pointer`, `question` and `keys`. The exit status stays that of the
open questions and the errors alone. Nothing refuses a specification
for missing intent.

## Arguments

- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Options

- `--next`: Print only the one open question to ask next per specification, ranked by what its answer unblocks, with the decide command that records the answer.

## Reads

- `{paths}`: The specifications and their implementation files.
- `records/approvals/<version>.yaml`: The approval of the specification's version, beside its folder, when there is one.

## Standard output

The problems of each estate given, then the open questions document of each specification, with its errors listed in it; with --next the errors as problem lines and each specification's next question, and with --json that question as data under next.

## Standard error

A usage message on a usage error, and the reason on an unreadable path.

## Exit status

- 0: no must or should question is open and no specification has an error.
- 1: at least one must or should question is open, or a specification or an estate has an error. Then: Answer the open must and should questions it lists with specarch decide and settle the errors, then run it again.
- 2: usage error, or a path that could not be read. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
