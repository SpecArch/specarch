# specarch document

```
specarch document <target> [--out <out>] [--check] [--audience <audience>] [--language <language>] [--format <format>] [--book <book>] [--open] [--template <template>] [--port <port>] [--by <by>] [--name <name>] [--dry-run] <paths>...
```

Write a document from a specification.

Validates its input first and prints the errors of an invalid
specification. Then it writes its documents all the same, from what it
could read, and exits 1 (ADR-065). It writes the document into the
folder that the target owns, and nothing outside it. The one exception
is the regions between `specarch:generate` markers in the hand-written
`specarch.md` beside the root file. Every generated file starts with a
header. The header names the root file, its `info.version`, each
implementation file, and the meta-model version. With `--check` it
writes nothing: it makes the output in memory and compares it with
what is on disk. A specification can have implementation files that
name no output folder for the target, and no `--out`. Then it has no
such document. It gets a warning at the targets of its first
implementation file, and the command passes over it. It writes or
checks the others (ADR-073).

The intent target writes `intent.md`, about one page that people read
before anything else (ADR-244). It holds these parts:

- the problem, with whom it hurts and how things stand today;
- the goals, each with its measure, baseline, target, by, priority
  and status, and the needs that serve it;
- what is out of scope, with until and the needs it rules out;
- the quality goals in rank order.

A part that the specification does not state says so, and it names the
key that states it. The techspec opens its chapter 1 with the same
parts, the stated ones only, before the stakeholders. The principles
come there too, under Working principles, as one table with a row for
each rule (ADR-264). A row says how the design follows the rule and
what it means for the code. It also says what checks the rule and what
it rests on. A principle with no rules has one row, which says that no
rule is written. In a document for everyone, a rule that an internal
test checks says an internal test. A decision that
weighs quality goals names them highest rank first. The traceability
matrix gains a Goals column once the specification writes a goal: the
goals that each requirement's needs serve. The progress report gains a
Goals section. For each goal it gives the baseline, the target and the
latest reading. The reading is none recorded, since no record holds a
monitor's reading. It also gives how many of the requirements that
serve the goal are met. A requirement is met once its release is
released.

The techspec target writes `techspec.md`. It is an arc42 technical
specification of the whole specification, with chapters only for what
it holds. Diagrams are Mermaid:

- an entity diagram, with the full name of the table at an entity in a
  namespace (ADR-265);
- a state diagram for each entity with a state field;
- a sequence diagram for each operation and command;
- a flowchart of the pages;
- a flowchart of each workflow's steps, with each deadline on the
  edge it takes. Beside it are the pages that ask for it, its inbox
  and the messages it publishes when it ends;
- a permissions table.

Chapter 2 comes from the constraints and assumptions. Chapter 6 gives
each operation what it takes and what it answers. First come its
parameters, the path's and its own. Its own parameter replaces one of
the same name and place. Each parameter has where it goes, its type,
whether it is required, its limits and its description. Then comes its
request body, field by field. A nested field has its path, and a list
item's field comes after []. Then comes each response with its status,
its meaning and its body, and the problem document it answers with. A
body declared in place is shown field by field. A reference to an
entity, a view or a schema links to its heading. A reference to an
enum links to the enums table. When two headings share a name, the
later one's link ends in -1, as a Markdown renderer numbers it.

An operation can take no parameters, no request body or no response.
Then the chapter says so and names the open questions that block what
it leaves out, on the operation or on its path. It writes each of them
below in full, with who decides it. It also names a question that
blocks the whole operation or its whole path. For an operation that
declares everything, it writes that question after the responses.

When the design declares handshakes, chapter 6 lists them first. Each
handshake has its key agreement, signature, cipher, establishing
operation, lifetime and envelopes. It also has what a client does for
it, in five steps. An operation that names a handshake says that it
travels in that envelope. Its sequence diagram notes it and marks the
request and the answer sealed. An operation that streams a file says
so, with the media type and the bound, in place of a field table. Its
success response reads the file, streamed (ADR-145, ADR-146). Chapter
6 ends with the scenarios, grouped by topic. Each has its steps as a
table, a sequence diagram drawn from them, and the tests that prove it
(ADR-251).

Chapter 7 comes from the deployment and commissioning stages and from
each implementation file. Chapter 12 comes from the glossary. Chapter
13 comes from the needs and requirements. It holds the traceability
matrix of what satisfies and what verifies each requirement. It also
holds a requirement's harm once the requirement names one. A marker
names what goes in its region: `erDiagram`, `stateDiagram <Entity>`,
`sequenceDiagram <operationId or command>`, `flowchart pages` or
`permissions`.

Given an estate file, the techspec target also writes `estate.md`, the
estate's module map. It writes it into `--out`, or else into the
`docs` folder beside the estate file. An estate has no implementation
file to name a folder. The map holds the modules, each with the
version that the estate holds it at and where its specification is. It
holds the estate's problems at their entries. It holds the references
between the modules through their dependencies, as a Mermaid flowchart
and a table. A specification that a dependency names and the estate
does not list is drawn apart. It writes the modules' own documents as
when each one is named (ADR-113). The module map is Markdown only,
whatever the formats. A `--format` can name docx or pdf. Then it still
writes the map as `estate.md`, and a warning (`document_format`) at
the estate file says so. It writes each module's techspec in the
formats asked (ADR-249).

The requirements target writes `requirements.md`. It holds the
stakeholders, and the needs with the requirements that refine them.
Each requirement has its attributes and acceptance criteria. When the
design has scenarios, it holds the scenarios grouped by topic. Each
has its stakeholder, its steps as a table, a sequence diagram drawn
from them, the tests that prove it and its problems marked (ADR-251).

The testplan target writes `testplan.md`. Its first section is for an
implementation file that declares the tests target (ADR-213). It
counts, by kind of subject, the tests that apply that the target
writes with their bodies. Such a test is a test of an operation, a
command or a page that gives input or expect. It also counts the tests
with a body written by hand. Then come the levels, and how each
implementation's suites run the tests. Then comes every design test as
a test case, grouped by subject. Then comes each state machine with
its state diagram. Each path from an initial to a terminal state
follows, each with the tests that walk it. Last come the derived cases
left out: each case of rank other that no test covers, with its
subject and the reason.

The traceability target writes `traceability.md`. It traces needs to
requirements, and requirements to what satisfies and verifies them. It
gives a requirement's harm once the requirement names one. When the
design has scenarios, it traces requirements to the scenarios whose
steps name them. It traces each scenario to its requirements,
operations and tests. Last come the gaps that the validator warns
about, among them the must requirements that no scenario names
(ADR-251).

The deployment target writes `deployment.md`. It holds the
environments and the path that a release takes, and the settings. It
holds each installation of each implementation, with its servers and
setting values; it only names a secret. It holds release, rollback and
the migrations. The commissioning target writes `commissioning.md`. It
holds the checks by environment in the order that a release reaches
them, each step with a Result column. It ends with the sign-off sheet.

The handover target writes `handover.md` for the customer's engineers
who run an environment (`runBy: customer`). These engineers know
nothing of SpecArch (ADR-129). It holds these parts:

- what they receive and how the source reaches them;
- what stays whose responsibility;
- the rules for the code: each rule of a principle, what it means for
  the code and what checks it. A principle with no rules has one
  line, which says so;
- how each implementation that installs such an environment builds a
  release: its toolchain, the build's steps and task, and its base
  images by digest. It also gives how to compare a build with the
  vendor's, and the task that writes the software bill of materials;
- the licences of its dependencies;
- what the hosts must provide: a deployment's infrastructure. When
  the deployment has links or listens, it also gives its links, ports
  and network diagram, with or without an infrastructure;
- every setting with its type and where a secret's value comes from,
  and the values that the vendor gives;
- the migrations in the order they apply;
- how to install a release, with the tool and files that the vendor
  installs with, and how to roll it back;
- how to back up and restore data;
- what is watched in that environment and how the vendor watches it;
- the checks to run after installing, each step with a Result
  column;
- the acceptance tests and the sign-off sheet.

A specification can have implementation files that name an output
folder for it, but no handover. Then the command passes over it with a
warning of rule handover, as for one with no output folder.

The questions target writes `questions.md`. It holds the open
questions by stage, with what each blocks and who decides. It holds
the references into other specifications that do not resolve. It holds
which outputs are ready, drafts or waiting. It is the same text that
`gaps` prints. It reads every specification given in one run before it
checks any. So a reference into another one given with it resolves
there. When the specification has errors, it lists them after its
summary as problem lines. A document whose sections hold an error is a
draft, and code generation waits on every error.

Every other document shows an element's origin as an Origin line. It
shows the open questions about the element as Open question
paragraphs, each with who decides it. For a question with no
decidedBy, the paragraph says that no role is named. A decidedBy
can hold a value that is not one role name, such as a list. The
paragraph then names that form and does not call the key missing. The
document starts with a Draft notice when a must or should question blocks what
it reads. It marks each error and warning with a
Problem paragraph: `**Problem on <name>:** <severity>: <rule>:
<message> [<id>]`. The paragraph is at the deepest element it shows
that holds the problem's pointer. A problem in an implementation file
is at the deepest entry of that file that it shows. An example is a
deployment in the technical specification, the deployment guide and
the handover. The document starts with a Problems notice when the
specification has an error or the document has a warning. The notice
says that the specification is invalid. It gives how many errors and
warnings concern the document: those in the sections it reads, or at
an element it shows. After it comes the Problem paragraph of each
problem that it shows no element for. In the technical specification,
a question can hold open a workflow's trigger, its subject, an
approval's permission and deadline, or a step's operation. The
document writes each of them as what it is, with the question that
holds it and the name it gives. It does so in the text and in the
flowchart.

The comparison target writes `comparison.md`: the old documents
against the refined specification (ADR-157). It holds these parts in
order:

- the elements that a source states, under each source by clause
  with what it says, as kept;
- the inferred elements, with what they come from, as clarified;
- the decided elements with their decision and its reason. Such an
  element is corrected when it cites a source other than an interview,
  and added otherwise;
- for every source that lists its clauses, the clauses that no
  element cites, as dropped. It names those that only a question cites
  as asked about;
- the elements without an origin.

It does not compare the decisions and the questions. It is a
refinement document, like questions and problems. It is never a draft,
it is not in the outputs table, and an approval is never of it.

The changes and releases targets come from the records beside the
specification, and their header also names the records folder. The
changes target writes `changes.md`: the change requests and the
defects, open ones first. Each one has its status and where it was
raised. A remark from acceptance has the build it is against, where it
was seen, and what was observed and expected. Each one has its cause
and the questions that its analysis raised. It has what it affects or
violates, and its decision. Under each open change request comes what
it reaches in the specification as it is now (ADR-083):

- the elements that its pointers name, and the tests about them;
- the pages, operations, commands and channels that read an entity
  or enum among them;
- the code targets whose reads take a section that it touches;
- the documents that show one of them;
- the approval that it voids.

A workflow can keep its as-is under asIs. Then a section Transitions
follows the defects (ADR-236). For each workflow, it gives what moving
from the as-is to the to-be adds, changes and removes. This covers its
trigger, subject and messages, and its steps. It covers the approvers
and performers at each step, and the operations it calls. It covers
the forms and inboxes that rest on it. It covers the tests about it,
or about an operation that it calls or no longer calls. Every document
made from the specification shows an open change request at the
element that it names, beside the open questions.

The releases target writes `releases.md`: the releases, newest first
(ADR-223). Each one holds what it includes, grouped as added, changed,
removed and fixed. Each change has where it was raised and its cause.
It counts the release's changes for each cause. Neither the changes
nor the releases document is ever a draft.

The communications and timeline targets also come from the records
(ADR-220). The communications target writes `communications.md`. First
comes every communication, session and test session in time order.
Each one has its direction, parties, channel and instant. It has its
words, marked verbatim or in summary, and its reply. It has its
evidence with its media type and SHA-256, or the mark that it was
recorded without any. It has what it touches. Then comes the history
of each stakeholder; one never heard says so. Then comes the history
of each question, decision and element that the records touch.

The timeline target writes `timeline.md`. First comes one table, in
time order, of every event of the records and of the specification's
decisions. An event with an instant is placed at it. An event with a
date alone is at the start of that day in the specification's
`timeZone`, or UTC when it has none. An event with no date yet is
last. Then come the same events by stakeholder, by requirement,
decision and element, and by release. A document for everyone
(`--audience external`) leaves out of both the person label and what
touches an internal element. Neither document is ever a draft.

The testruns target writes `testruns.md` from the test-run records
(ADR-230). First comes every run, oldest first. Each run has its
instant, environment, version and build. It has its passed, failed,
errored, skipped and unmapped results. Then come the failures per
element and per requirement. The element is the one that each test is
about, and the requirement comes from each test's verifies. Each run
has one column. The column holds the failed and errored results of
those tests in that run, or a dash when none of them ran. The open
defects that name the element or the requirement follow. Then come the
results that map to no test. Last come each run's results. It is never
a draft. The timeline places each test run at its instant.

The progress target writes `progress.md` from the specification and
the records (ADR-237). It holds these parts:

- the elements of each stage by section;
- the open questions by priority and by the role that decides them.
  A priority that is not must, should or could has a column of its
  own, named with the value as written. A question with no decidedBy
  is on a row that says so. A question whose decidedBy is not one
  role name, such as a list, is on a row that names that form. So
  the rows add up to the total;
- each role that the validator warns unheard, with the warning;
- whether a role has confirmed the stakeholder list complete, as
  stakeholdersComplete records it, with each problem marked on it.
  Else it says that the list is not confirmed, and it names the open
  must questions that hold it up. It shows the stakeholders banner
  while nothing holds it;
- each change request with the hours estimated and spent that it
  records. A figure is missing where the request records none. A value
  that is not a number above 0 is shown as written and marked not
  counted. It gives the sums of each column over the requests that
  record it. It names as missing the requests with no counted figure;
- a burn-up, with one point per release in version order.

The burn-up counts the distinct elements that the change requests of
each release name under affects adds and changes. It counts each
reference as the element it names. A requirement counts once, by its
ID or its pointer. A pointer inside an element counts as that element.
Some references are to what Size does not count. These are a question,
an extension key, a whole section, or an element that the
specification does not hold. It names them below the table with why,
and it leaves them out. The count is cumulative. It counts as approved
once the request's decision approves it and the request is not
withdrawn or rejected. It counts as generated once the request is
implemented or released. Beside these are the elements that the
specification holds now. It invents no figure: no average, forecast or
filled-in effort. A document for everyone counts no internal element,
and no question that is only about one. It is never a draft.

The problems target writes `problems.txt` and `problems.sarif`
(ADR-065), for an invalid specification too. `problems.txt` starts
with a line that names the specification and its version. The line
gives the counts of errors, warnings and open questions by priority. A
second line names the root file that it came from. Then comes one line
per problem: `file:line:column: severity: pointer: rule: message
[id]`. The lines are in the order of file, line, column, pointer, rule
and id. Its notes follow each one: `file:line:column: note: text`. The
problems are validate's errors and warnings and the open questions. A
question is at its entry in the questions file. Its notes are each
source that it cites, and each entry that it blocks, with the keys
missing there. The diagnostics that it covers are not problems of
their own. An error's or a warning's note is each citation of the
nearest element above its entry that cites. Paths are relative to the
folder that holds the written files.

`problems.sarif` is one SARIF 2.1.0 run of the same problems, in the
same order. It has these parts:

- `columnKind` unicodeCodePoints;
- locations relative to the base id PROBLEMSDIR;
- the id as the partial fingerprint `specarchId/v1`;
- the pointer as a logical location, and the notes as related
  locations;
- a question's fields as properties: the question as one paragraph,
  its priority, kind, certainty, decider, options, blocked entries and
  Insight;
- the specification's folder relative to the log, its title and its
  version as the run's properties;
- the rules used, listed under the tool. Each design security rule
  has properties.tags [security] (ADR-247).

The property keys and the rule ids are the interface of the tools that
read the log, and they stay (ADR-156). A specification that it cannot
read at all also gets its problems. An example is one whose root file
has no entry that parses. It reads a file that does not parse as far
as its entries parse (ADR-080).

The problems target also marks each problem in the YAML files of the
specification that it read, hand-written or not (ADR-066). The mark is
a comment line `# specarch-problem: severity: rule: message [id]`,
with the entry's indentation. It goes above the line where the entry
starts in block style: the key of its pair or the `-` of its item. For
an entry inside a flow collection or a block scalar, it goes above the
block-style entry that holds it. The marks of one entry are in the
order of the problems file. It marks a problem about a file as a whole
above the file's first line that is not blank or a comment. A run
takes out every line that starts with `# specarch-problem:` after its
indentation. Then it writes the marks of the problems it finds, and it
edits the text to do so. So a fixed problem loses its mark, and no
other line changes. The problems files give the lines of the marked
files. A message can name a line. So it writes the marks and reads the
specification again until the two agree, and a second run writes the
same bytes. With `--check`, it compares the marked files like any
output.

The html target writes `index.html`: the whole specification as one
page (ADR-276). The page holds its styles, script and diagrams inside
it. Its Content-Security-Policy allows no request, so it opens from
the disk and works offline (ADR-088). Its title is info.title. The
page has these tabs:

- a tab for each book that the books target writes for the
  specification, in the same order. It holds the documents of the
  book, its front matter and its list of problems and gaps, with the
  same text. A book with no data in the specification has no tab.
  The tab Others names it with the reason (ADR-278);
- a tab for each folder in `page/` beside the root file. It is a book
  that SpecArch does not write yet, and the tab says so. A folder
  with the name of a book of the books target gets no tab. Its files
  come in Others, also when that book is not written for the
  specification;
- the tab Others, for what no book shows. It has the values that no
  book prints, each with its pointer and its file and line. It has
  the problems in the order of the problems file. It has the screens
  that specarch-gen-ui writes, without their scripts, and the
  Markdown and SVG files that stand in `page/`. The tab gives how many
  values are left. An empty Others is not on the page.

Every mapping and list item has an id. The id of an element is its
pointer in the URI fragment form of RFC 6901. Every byte that a
fragment cannot hold is percent-encoded, so
`/paths/~1loans~1{loanId}` is `/paths/~1loans~1%7BloanId%7D`. A reader
links to it with `#` and the id, and the page opens the tab and the
line. A search finds text in every tab. In print and without
JavaScript, all tabs stand one after the other. The page follows the
system's light or dark colours, with a choice of colours, size and
width that the browser keeps. The page shows no tick (ADR-262).

The contents list of a tab shows its headings in up to five levels. A
reader opens and closes each level. Three or more headings that begin
with the same words stand in one group with those words. In a table
with a column for the action of a step, all columns have the same
width. The action then stays easy to read.

The page is made with Python 3.9 or later, from the files render.py,
template.html, page.css and page.js inside the program. `--template`
names a folder, and a file with one of these names in it is used in
place of the one inside the program. Before it writes a page that
changed, the command opens it in Chrome, without a window. When the
page does not draw, the file on disk stays. Without Chrome it writes
the page and says on standard error that the drawing was not checked.
`CHROME` in the environment names the program to use, or `off` for
none.

With `--open`, the html target writes no page. It serves the page of
one specification on 127.0.0.1, opens it in the browser, and runs
until it is stopped. The page then has a panel at the right with
Validate and the commands that only read. A person can tick an
element or a line as verified. A person can change the width of the
panel with the mouse or the arrow keys, and the browser keeps it.
The server writes a tick on an element
with `specarch verify`, and any other tick in `verified.txt` beside
the root file. It writes nothing else. It makes the page again after
a change of the specification or of the template.

The brd target writes `brd.md`: the business requirements document, in
the order of the business requirements specification of ISO/IEC/IEEE
29148 (ADR-248). It holds these parts:

- the purpose, from the description and the owners;
- the intent parts that the specification states. A part that it
  does not state says so and names its key;
- the stakeholders;
- the needs with the requirements that refine each;
- each requirement at business level: its statement, priority and
  status, the needs it refines, and the goals that those needs serve.
  It has no design or test links;
- the constraints, the assumptions and the glossary.

The risks target writes `risks.md`: the risks alone, for the regular
reading (ADR-263). It gives how many risks there are by status, and a
table of all of them. Then it gives each risk in full. That is its
effect, what is done against it, how it is watched, the steps to take
when it happens, and what it comes from. It names the decisions that
name the risk. The mark `!` stands at a risk that nobody has read and
promised to act on. It also stands at a risk that changed after its
tick. A tick that `verify` writes takes the mark away. The
requirements document and chapter 11 of the technical specification
hold the same table and the same risks. A specification with no risk
has neither chapter, and its `risks.md` says so.

It can write every Markdown document in three formats (ADR-249). The
choice comes from --format, or else from the formats that its entry
under targets lists, or else md. md writes `<target>.md`. docx and pdf
write `<target>.docx` and `<target>.pdf`. Each is the same document as
a book of its own, rendered from that Markdown. So the three carry the
same text, ids, links, tables and marks. html and problems write their
own files and take no --format.

The books target writes eight books into its folder (ADR-248, ADR-249,
ADR-278), as PDF unless --format names docx:

- `business-requirements`, from the brd document;
- `requirements-specification`, from the requirements and
  traceability documents;
- `technical-specification`, from the techspec document;
- `test-document`, from the testplan, testruns and traceability
  documents;
- `installation-and-release`, from the deployment, commissioning,
  handover and releases documents;
- `operations-guide`, from the operations document;
- `user-manual`, from the manual document;
- `project-records`, from the progress, changes, communications,
  timeline, questions and comparison documents.

The first four books are always written. Each of the four others is
written only when the specification holds data for it.
`installation-and-release` needs a section of the deployment or the
commissioning stage, a deployment in an implementation file, or a
release record. `operations-guide` needs a section of the operation
stage, jobs, processes, channels or dependencies, or a deployment in
an implementation file. `user-manual` needs a role that a person
holds, or menus, flows, pages or commands. `project-records` needs a
record beside the specification, a question, an element with an
origin, or a source that lists its clauses. For each book that is not
written, the command prints one note on standard output. The note
names the book, the reason and the first key to fill. --book names
the books to write. When no named book has data, the command writes
nothing and exits 2.

The front matter of the technical specification has the table "Parts
in other books". It names the deployment guide and the operations
guide, each with its book. A specification with no handover has no
handover document. The front matter of `installation-and-release`
then says so.

It writes each book from the Markdown that those targets write for the
same specification, audience and language. A book, of the books target
or of one document, opens with front matter. The front matter holds
the book's title and the specification's title, version and date. It
holds the status: the approval and the open must and should questions.
It holds the owners, the root file and the meta-model, and the
documents that the book holds. It holds the change history, one row
per release record, newest first. The date is the approval's when the
version is approved. Else it is the date of the release record of that
version. Else the front matter says that the version has no date, and
it marks that as a gap. Nothing comes from the clock, so a second run
writes the same bytes in every format.

A table of contents of the headings to the third level follows. Its
last entry is the Problems and gaps list, which ends the book. The
list holds every paragraph of its documents of these kinds: Problem,
Open question, Open change request, Draft and Stakeholders
unconfirmed. It also holds every gap of the front matter. Each item is
marked at its entry. The list gives the items in book order under the
heading of their document; the front matter's items are under Front
matter. Each item and its mark link both ways. Each heading is a
bookmark and a link target. A link between the documents of a book
goes to its heading. An element's id is a key that holds a digit or a
hyphen. Such an id in a sentence or a table cell links to the first
heading that is that id. Else it links to the first table row that it
starts. It prints a link that leads outside the book with its target.
The pages are A4. The header holds the book and the specification's
version, and the footer holds the page. A table that crosses a page
repeats its header row.

A pdf draws every Mermaid block (ADR-250). internal/diagram reads the
Mermaid that the document targets write: flowchart, stateDiagram-v2,
erDiagram and sequenceDiagram. It lays out a flowchart or a state
diagram as a layered graph. It shows each entity as a table, with its
relations' cardinalities. It shows a sequence as lifelines with the
messages in order. It scales the drawing to the column and to a page.
It shows it as a Figure, with its description and its labels as text.
It prints a block that it cannot read as its source, under a label
that gives the line and why. A docx prints a Mermaid block as its
labelled source, and the Markdown keeps it as Mermaid.

A pdf has the tag of the document's language and has its header and
footer artifacts. Its text is real text in the embedded Go fonts, with
its Unicode map. A character that the fonts lack is written as its
code point. Its table of contents gives each entry's page. A docx uses
Word's own heading styles, so the navigation pane finds the headings.
It names its fonts (Calibri, and Courier New for code), and it does
not embed them. Its table of contents is a field whose entries are
written and linked. Word adds their page numbers when the reader
updates it. The Problems and gaps list links each number to its mark.

In every document, an element's why is an Insight and each citation is
a Note (ADR-015). A document that cites sources ends with them.

Every document marks an element whose audience is internal. It writes
an Audience paragraph at the element's own heading, or after the table
that holds it. It writes `(internal)` after its name in a traceability
row. It shows its `audience` key on its card in the html page. With
`--audience external`, it writes a document for everyone (ADR-119). It
leaves out every internal element with what is inside it. It also
leaves out these parts:

- the satisfies, verifies and needs entries that name an internal
  requirement or need;
- an implementation file's mapping of an internal element, and its
  satisfies entries that name an internal requirement;
- the open questions whose every pointer is at or under an internal
  element;
- the errors, warnings and references at an internal element;
- the name and the role of each reader whose role is internal, and
  the problems at the tick of that reader (ADR-262);
- the internal role at each key that holds a stakeholder, and the
  problems at that key. The key can be in the specification, in an
  implementation file or in a record. The document says an internal
  stakeholder there. Examples are decidedBy of a decision,
  stakeholders of a need, ownedBy of a mapping and raisedBy of a
  change request. The sentence about the approval says it too. ADR-119
  lists the keys;
- each other problem whose text gives such a role. Examples are a
  problem at a role in a record and one at the session of an approval.

It treats a role that is no stakeholder of the specification as
internal at each of these keys. Such a role is possibly an internal one
with a typing error.

At a risk, it leaves out each name of an internal element (ADR-263).
It also leaves out the internal stakeholder who accepts the risk. The
chapter Risks and the risks target name no reader whose role is
internal. A problem at such a name is left out too. At a decision, it
leaves out the name of an internal risk.

The summary says how many elements it left out in each section. It
needs `--out`, since the folder that the implementation files name
holds the documents with every element. It writes no region of
`specarch.md`. It refuses the problems target, whose files are for the
people who fix the specification.

With `--language id`, it writes a document in Indonesian; English is
the default (`--language en`). It uses the catalog of the language's
texts that SpecArch carries (ADR-241). It translates the headings,
tables and sentences that the documents write. The technical terms
that practitioners say in English stay as they are: requirement,
stakeholder, entity, field, deploy, release and test case. Some texts
stay as they are in every language:

- the specification's own words;
- the messages of the validator, the approval and the derived cases;
- the problem lines of problems.txt and problems.sarif;
- the generated-file header, the Mermaid keywords and the element
  names.

Like a document for everyone, it needs `--out`. The reason is that
approve compares the English documents in the folder that the
implementation files name. It writes no region of `specarch.md`.

A requirement that another stakeholder owns (`ownedBy`) is held
elsewhere. The traceability target lists it under Requirements held
elsewhere, with the stakeholder and the requirement that fulfils it.
It leaves it out of the matrix and the gaps. The techspec names it
after its traceability table. The requirements target names it among
its attributes. The html page names it in place of what satisfies and
verifies it.

## Arguments

- `<target>` (required; one of `intent`, `techspec`, `requirements`, `testplan`, `traceability`, `deployment`, `commissioning`, `handover`, `questions`, `problems`, `comparison`, `changes`, `releases`, `communications`, `timeline`, `testruns`, `progress`, `html`, `manual`, `operations`, `brd`, `risks`, `books`): The document to write, one of DocumentTarget's values.
- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Options

- `--out <out>`: The folder the target owns. Without it, the folder the implementation files' `targets` name for the target, relative to each implementation file; they must agree.
- `--check`: Make the output in memory and fail when the files on disk differ. Writes nothing.
- `--audience <audience>` (one of `external`): external writes a document for everyone, without the internal elements (ADR-119). Needs --out, a folder other than the one the implementation files name for the target; not for the problems target.
- `--language <language>` (one of `en`, `id`): The language the documents are written in, en (the default) or id (Indonesian), with the technical terms practitioners say in English kept (ADR-241). A language other than en needs --out, a folder other than the one the implementation files name for the target.
- `--format <format>`: The formats to write: md, docx or pdf, several of them separated by commas, or all for every format that the target writes (ADR-249). It writes <target>.md, <target>.docx and <target>.pdf in the target's folder, in that order. Without it, it writes the formats that the target's entry under targets lists in formats, where the implementation files that name them agree. Without that, it writes md. The books target writes pdf (by default) and docx. html and problems take no --format.
- `--book <book>`: The books to write, for the books target: one name, or several separated by commas (ADR-278). The names are business-requirements, requirements-specification, technical-specification, test-document, installation-and-release, operations-guide, user-manual and project-records. Without it, the target writes each book that the specification holds data for.
- `--open`: For the html target, serve the page of one specification on this machine, and write no page. Not with --out, --check, --dry-run or --audience.
- `--template <template>`: For the html target, a folder with files to use in place of render.py, template.html, page.css, page.js and serve.py inside the program.
- `--port <port>`: The port of --open. A free port when not given.
- `--by <by>`: The role that ticks on the page of --open, a stakeholder of the specification by key. Without it, the page saves no tick.
- `--name <name>`: The name of the person who ticks on the page of --open. The user.name of git when not given.
- `--dry-run`: Make the documents in memory and write nothing; print each file it would write, the problem marks in the specification included, as would write <path>. Not with --check.

## Reads

- `{paths}`: The specifications and their implementation files.
- `specarch.md`: The hand-written document beside each root file, when there is one.
- `records/ beside each specification's folder`: The change, defect and release records, for the changes and releases targets. Every record, for the communications, timeline and progress targets. The test-run and defect records, for the testruns target.
- `{out}`: The current output, with `--check`.
- `page/ beside the root file`: The Markdown and SVG files that the project adds, for the html target.
- `{template}`: The files used in place of those inside the program, for the html target.
- `verified.txt beside the root file`: The ticks of lines that are no element, with --open.

## Writes

- `{out}/<target>.md`: The document, in the md format. Nothing is written with `--check`.
- `{out}/<target>.docx`: The document as a Word book of its own, in the docx format: front matter, contents, the document and its problems and gaps. Nothing is written with `--check`.
- `{out}/<target>.pdf`: The document as a PDF book of its own, in the pdf format. Nothing is written with `--check`.
- `{out}/index.html`: The page, for the html target. Nothing is written with `--check` or `--open`.
- `the elements of the specification, and verified.txt beside the root file`: The ticks of a person on the page of --open, and nothing else.
- `{out}/business-requirements.pdf`: The business requirements book, for the books target, with requirements-specification, technical-specification and test-document beside it, each .pdf, or .docx in the docx format. Also installation-and-release, operations-guide, user-manual and project-records, each when the specification holds data for it. With --book, only the books that it names. Nothing is written with `--check`.
- `specarch.md`: Only the regions between markers. Nothing is written with `--check`.
- `{out}/problems.txt`: The problems, for the problems target, written whether or not the specification is valid. Nothing is written with `--check`.
- `{out}/problems.sarif`: The same problems as a SARIF 2.1.0 log, for the problems target.
- `{paths}`: For the problems target, the marks of the problems in every YAML file of the specification it read; no other line of a file changes. Nothing is written with `--check`.

## Standard output

The errors of an invalid specification and the errors of a
marker, one line each; a warning for each specification with no
output folder for the target, or, for the handover target, with no
handover; for the books target, a note for each book that is not
written, with the reason and the first key to fill; for techspec
over an estate with a `--format` that names
docx or pdf, a warning that the module map is written as Markdown
only. With `--check`, one line per file that differs or is
missing.

## Standard error

A usage message on a usage error, the reason a file cannot be read or written, for html the reason a drawing or a screen could not be made and whether Chrome checked the page, with --open the address of the page, and a one-line count at the end.

## Exit status

- 0: written, or with `--check` the output is current.
- 1: a specification has an error (after document writes its files, or with `--check` compares them). Or a marker is wrong, or with `--check` the output differs. Then: Settle the errors and the markers it prints; with --check, run it once without --check to write the current output, then run it again.
- 2: usage error. Or this build does not offer the target. Or --format has a value other than md, docx, pdf or all. Or the target does not write the format. Or --book names a value that is no book, comes two times, or comes for a target other than books. Or no book that --book names has data in a specification given. Or for html or problems, the implementation files of one name different formats for the target. Or --audience has a value other than external. Or --audience comes without --out or for the problems target. Or --language has a value other than en or id. Or a language other than en comes without --out. Or --audience external or such a language has an --out that the implementation files name for the target. Or no specification given names an output folder (or, for the handover target, holds a handover). Or for html, python3 is missing or the page could not be made. Or --open, --template, --port, --by or --name comes with another target. Or --open comes with an option that it does not take, or with more than one specification. Or --by is no stakeholder of the specification. Or the implementation files of one name different output folders. Or a file could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
