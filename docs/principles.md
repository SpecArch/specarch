# Principles

SpecArch follows three principles. First, it is a compiler for
specifications. It reads every definition, however incomplete or wrong, and
lists every problem where the author can find and fix it. A specification is
never complete, so SpecArch shows a result early, and a remark on it finds
its way back into the specification. Second, it follows the Low IQ Tax:
every file, key, message and document should cost its reader as little
thinking as possible. Third, a change carries its reason at the entry it
changes, so a review reads decisions, not lines of difference. All three
serve one goal, set out first.

## Goal

Machines write more and more code: generators, and assistants that write
code from a description. What they cannot do is decide what the system
should be. The people who design it and review it decide that, and their
decisions are now the slow part of a system's construction. Handing those
decisions to the machine as well does not remove them. The machine then
takes them by guess, and the system delivered is not the one that people
meant.

A specification is layered human decisions. Each rests on earlier ones: a
permission on a role, a role on a stakeholder, a screen on an operation, a
test on a requirement. SpecArch's goal is to make each decision cheap to
take, cheap to review and traceable to the decisions it rests on. Judge
every change to the toolchain or the format by one question: does it make a
human decision faster, more accurate or traceable?

The principles below serve that goal. The compiler never refuses an
incomplete definition. So a person can take a decision early, before the
rest is known, and correct it later. A specification is never complete. So a
change asked for at the acceptance test is a decision too, taken back into
the specification with what it reaches. The Low IQ Tax lets a person read a
decision once and read it correctly. A change carries its reason, so a
reviewer judges the decision and does not reconstruct it.

## A compiler for specifications

SpecArch is a validator and a compiler for specifications. People fix a
specification the way they fix code: from a compiler's list of errors, one
place at a time. A tool that refuses to read a definition, or quietly drops
the part it cannot use, hides exactly what the author has to fix. So:

1. SpecArch accepts an incomplete or wrong definition. It never refuses to
   read one and never silently drops any of it. What it cannot use is a
   problem, reported at the place it is.
2. SpecArch lists every problem in one problems file that the user can open.
   A problem is an error, a warning or an open question. Each has a stable
   id and the file, line and column of the entry. It also has its JSON
   pointer, its source and how to fix it.
3. Every output that SpecArch writes marks the entry that a problem touches.
   The outputs are specification fragments, documents, BPMN, code, SQL,
   OpenAPI, tests and screens. So a reader sees at once that the entry is
   wrong or incomplete. The problem's id leads to the exact place.

Reading everything and not guessing go together. SpecArch does not pick a
meaning for an ambiguous entry. It reads the entry, records the ambiguity as
a problem, and leaves the choice to the author. Where these documents say
that a rule refuses something, the refusal is an error in that list, at that
entry. It never leaves a definition unread. The validator's report is the
start of the problems file. It gives one line per problem with its file,
line, YAML path, rule and message.

### A specification is never complete

People never write a whole and complete specification. They always leave
something out. Some of what they write is wrong in a way that nobody sees
until the system is in front of them. The people who will use the
system rarely attend the requirements meetings. They attend the user
acceptance test, look at a screen and ask for a change. A specification that
compiles can still be the wrong one. The only way to find out is to show
what it builds. So:

4. SpecArch shows a result early. It writes the documents for an incomplete
   or invalid specification, marked where it is incomplete. It can generate
   code before approval for people to try, kept apart from the approved
   output (`docs/acceptance.md`). So people see something long before the
   specification is finished.
5. Everything that SpecArch generates says which element of the
   specification it came from. So a person can name the exact
   element that a remark is about. That person looks at a screen, an answer
   or a test.
6. A remark from someone who looks at the result is an input like any other.
   It is a change request. It says who asked, when and against which build.
   It also says what they saw and expected. It goes back into the
   specification as a decision, a question or a rejection. SpecArch shows
   what it reaches before anything changes. It comes out again in the next
   build. Both kinds of remark are normal. SpecArch keeps both: the
   specification was wrong or silent, or right and the need changed.

Every design choice and every decision record checks four things:

- Does this keep the definition readable when it is incomplete?
- Does every problem that it can meet surface in the problems file and at
  the entry?
- Does it make a result fast to show early?
- Is a change request from someone who looks at that result cheap to take
  back into the specification?

## The Low IQ Tax

Brain power is finite, and the reader is often tired, new, or the author six
months later. So SpecArch keeps what changes often apart from what rarely
changes, says everything plainly and explicitly, and reports what it cannot
interpret instead of guessing. The core of anything in SpecArch should be
understood in about five seconds.

### The rules

1. Write for the tired reader. Simplicity over magic. A file, a key or a
   message is too clever if its core takes more than five seconds to grasp.
2. Keep the changing apart from the fixed. What changes often (definitions,
   configuration, endpoints, values) lives apart from the logic that rarely
   changes. So a change to what a system does never means reading through
   how it does it. Put the needles in the needle box and the hay in the
   barn.
3. Clarity first, then brevity. Some repetition is fine when it makes a
   thing clearer.
4. No magic and no cleverness. Keep out hidden control flow, unwritten side
   effects, surprising defaults and shorthand names. Use full, explicit
   names. Say one thing one way. Follow the patterns already in use.
5. No needless indirection: no empty folders, files or layers, and no
   abstraction added for later.
6. No placeholders. No data means no line. Nothing half-defined is accepted
   as defined.
7. When not completely sure, stop and ask. For a tool this means ambiguity
   is an error.
8. Few modes. A small number of clear options beats negotiation and
   configurability.
9. Documents give the summary first and go from the big picture to the
   detail, in plain words, without decorative symbols.
10. Be concrete where the machine is. A design so abstract that it ignores
    register widths, languages and runtimes is only theory. A design that
    says "number" leaves every implementation to guess. A design that says
    "int64, carried as a string in JSON" lets each one get it right.
11. Before you adopt a standard, or deviate from one, ask why. Find out why
    it is the way it is and what led its authors there. Write that reason
    next to the choice. Relax a standard's rule for convenience only if you
    justify it. Say what the rule protects against and why that does not
    apply here.

## A change carries its reason

A change to a specification, to its implementation or to SpecArch itself
carries its reason at each entry it changes. The reason says what the change
is for and why it was done this way rather than another. A review then reads
decisions, not lines of difference. The reviewer judges each reason against
what was asked. The reviewer never has to work out from the text alone why
it is the way it is and what it accomplishes. Working that out is the Low IQ
Tax that the reviewer pays, once for every change. The reviewer pays it in
full even where the choice was obvious. So an obvious choice and a real fork
cost the same to read, and it is easy to miss the fork among them.

Two things follow. An obvious choice, one with no other reasonable way to
go, costs one line: what it does and where. A real fork costs a full record.
It holds the goal, the alternative considered and why it lost, and where the
change is. It also holds the proof that it works and how to undo it. Also,
list first every way the
change departs from what was asked: something left out, added or done
differently. The person who asked must see and accept it. The shape of the
record is in `docs/conventions.md`, Change records.

## How SpecArch applies them

### The two kinds of file

They are the needle box and the barn. The specification
says what the system is and does. An implementation file says how one stack
builds it. Generators and runtimes hold the logic. A change to the design
never touches a generator, and a library upgrade never touches the design.

### The meta-model

The meta-model uses full English words for its own keys
(`specarchImplementation`, `standardOutput`, `repeatable`, `exitCodes`).
Keywords borrowed from JSON Schema, OpenAPI and AsyncAPI keep their standard
spelling, because a reader who knows the standard already knows them. Every
object is closed: an unknown key is an error, not something ignored. The
smallest valid specification is a root file of two keys that reads top to
bottom.

### Types

Every value has a concrete type that says how wide it is. The types are
int32, int64, uint64, double, decimal with precision and scale, string,
bool, bytes, date, timestamp and duration. The reason is practical. In
JavaScript every number is
a 64-bit float. An int64 above 2^53 loses its last digits without an error,
and nothing in the language stops a mix-up of `1` and `"1"`. A design that
says only "number" cannot prevent that. A design that says "int64, carried
as a string in JSON" does. So the design also says how a value travels when
implementations would differ. Decimals and large integers travel as strings,
and a string of digits stays a string.

### Access

Access is fail-closed. An operation, command or page without a
permission is invalid, and a permission nobody is granted is reported. There
is no default that opens anything.

### Expressions

The expression language is a small subset of CEL, the Common Expression
Language. Most programmers already read its C-like syntax. It has a short,
closed list of operators and functions, and CEL's strict types. An int, a
double and a decimal never mix unless a conversion is written, because an
implicit conversion is exactly where precision is lost unseen. SpecArch
refuses anything outside the list with a message that names it.

### The validator

The validator's messages say what is wrong, where it is (file, line and
YAML path) and how to fix it, in one plain sentence each. It reports every
problem in one run. It does not guess: what it cannot interpret is an error
at the place it stops, and every other file is still read.

### Generated output

Generated code and documents are boring, explicit and readable by
someone who has never heard of SpecArch. They carry a header saying where
they came from, and they are never edited by hand.

### Documents

Design files, schemas, documents and the README always read as the current
truth. A change log only grows. The reader of a design wants the design as
it is now, not the story of how it got there. So none of them says
"previously", "changed from", "updated on" or "new in". The history of
changes lives in `history/`, one file per day, and in git. Version numbers
stay: they are facts about the current file.

Documents in this repository give the summary first. A section with
nothing to say is left out rather than filled with a placeholder.
