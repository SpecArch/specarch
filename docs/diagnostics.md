# Problems: one list, and a mark at every entry

SpecArch reports every problem of a specification the way a compiler reports
the problems of a program. It gives one list, sorted by file and line, that
an editor can jump through. It also gives a mark at the entry in every file
that SpecArch writes. This document designs that list, the problem record
behind
it, its machine form and the marks. It splits the work into steps. It
applies the first principle of `docs/principles.md`, and the decision is
ADR-065.

In short:

- A problem is an error, a warning or an open question. Each has a stable
  id, a severity, a rule and a one-line message that says how to fix it. It
  has the file, line and column of the entry and its JSON pointer. It has
  notes that point at the sources it came from and at the entries it blocks.
- `specarch document problems` writes two files from the same problems.
  `problems.txt` is the list that a person opens, one compiler line per
  problem. `problems.sarif` is the machine form, in SARIF 2.1.0. It writes
  them for an invalid specification too, which is when they are needed most.
- Every file that SpecArch writes marks the entry that a problem touches
  with the problem's line, in that file's own comment form.
  `document problems` marks the fragments that an author writes as well. The
  next run writes the marks again from the problems it finds, so a fixed
  problem loses its mark.

## 1. What exists, and how it is unified

Most of the pieces exist. They are joined, not replaced.

| What exists | What it becomes |
|---|---|
| validate's line | The problem line, `file:line:column: severity: /pointer: rule: message [id]` (section 3), printed by validate in both builds and by generate for a plug-in's diagnostics. |
| validate's errors and warnings | Problems of severity error and warning, with the same rule and message. |
| A diagnostic's message, "what is wrong and how to fix it" | Stays the one place that says how to fix it (section 2.4). |
| Open questions (`questions:`), listed by `gaps` and the questions document | Problems of severity question. Their id is the question's id (`Q-4`). The questions document stays the document for the people who decide. |
| The diagnostics an open question covers (a key it leaves out) | Notes of that question, at the entry that leaves the key out, not problems of their own: the question already says why the key is missing. |
| The Open question paragraph at an element in every document, and the `(open in Q-1)` text where a key is shown | The mark of a question problem in a Markdown document. Errors and warnings get the same paragraph (step 6). |
| The Draft notice at the top of a document | The file-level summary of the marks below it. |
| `gaps`'s place of the element that leaves a key out | The question's note at that place. |
| extract's "could not hold" lines, which go only to standard output | Could questions in the tree it writes, citing the source line, so they are problems like any other (step 5). |
| The fragment schemas' hints in the editor | Stay as they are: they help while typing, before any run. |
| The machine form the agent queue needs | `problems.sarif`, which holds every question with its fields (section 4). |

## 2. The problem record

A problem has these parts. The design entity is `Problem`.

### 2.1 Severity

`error`, `warning` or `question`. An error makes the specification invalid,
a warning leaves it valid, and a question is an open question of any
priority (must, should or could). The priority is in the message, as the
questions document writes it: `(must, decision)`.

A rule of style is a warning and never an error, so a specification that
breaks it still compiles. The writing standard (`writing_standard`, ADR-256)
is one. It gives one warning, at the text's line, per text that breaks a
measurable rule. The rule is of Simplified Technical English, or of Bahasa
Indonesia Teknik Sederhana where `info.writingStandard` names `bits`
(ADR-258). `info.writingStandard: none` turns it off. "The writing standard"
in `docs/conventions.md` lists what it finds and what a person judges.

The checks of the delivery modes (ADR-259, ADR-260) are warnings too, so a
missing or wrong process record never stops a build. They are:

- `delivery_mode_missing`: no `info.deliveryMode`, or a value that is not a
  mode
- `mode_bleed`: a record of the other mode
- `cycle_check`: a cycle queue outside 3 to 7 items, or a closed cycle with
  open work. It also covers a work package without its boundary, data
  impacts, invariants or acceptance criteria.
- `gate_signoff`: a sign-off with no gate, signer or locked files, or a gate
  signed before the gate it follows
- `scope_lock`: a locked file changed after its sign-off with no approved
  change request. The request must name the file and be decided on or after
  the sign-off.
- `change_request_check`: a `risk`, `scheduleImpactDays`, `waitsFor` or
  `lockedFiles` of a change request that breaks its shape. In a waterfall
  project it also covers a broken `effort` or `decision`, and an approved
  change request with no decision.

A cycle or a gate sign-off that breaks its shape is a warning of
`cycle_check` or `gate_signoff` too. It carries the message that the schema,
the file name or the YAML gives in another record. A sign-off with a date
that is not a date does not make validate exit 1. `docs/delivery-modes.md`
gives each one.

### 2.2 Place: file, line, column, pointer

- The file is the fragment that the author edits. It is named relative to
  the folder that holds the problems file. So the line works from there and
  does not depend on the folder that a run starts in.
- Lines and columns start at 1, as GCC, Clang, the Go tools and SARIF count
  them. LSP counts from 0; a reader for an LSP client subtracts one. A
  column counts Unicode characters, as the YAML parsers of both builds do.
- In an expression, the column is the one inside the expression, which the
  expression parser knows. It counts from the expression's first character:
  after the quote of a quoted scalar, or from the block's indentation in a
  block scalar. Otherwise the problem may be on the line of the node that
  the pointer names. Then it is that node's column (its value, or else its
  key).
  Otherwise it is the column of the first character on the line that is not
  a space.
- A problem about the whole file (`/`) is at line 1, column 1, where the
  file starts.
- A question is at its own entry in the questions file, where it is
  answered.

### 2.3 Id

A problem's id names what is wrong, not where it is printed, so that it
stays the same while lines move above it:

- a question: its own id, `Q-4`;
- an error or a warning: `<rule>@<file>#<pointer>`, with the file relative
  to the specification's folder, such as
  `relation_target@design/design.yaml#/entities/Loan/relations/member/target`.
  When one rule reports more than one problem at one pointer, each gets a
  tag after the rule. The tag is eight hex digits of the FNV-1a hash of its
  message:
  `test_case_missing.585bd96d@design/design.yaml#/paths/~1members/post`. A
  number in the order of the problems would shift the others' ids when one
  is fixed, and the tag does not. Problems that share the message as well
  are numbered `-2`, `-3` and on.

The id is long, but every part of it is a word that the reader already
knows. It leads to the entry without the problems file. A hash of the whole
record would be short and say nothing (principles, rule 1). The tag is a
hash only where the readable part cannot tell two problems apart. The record
alone gives the id, so both validator builds give the same id. SARIF calls
it a partial fingerprint, which exists for the same reason: to know a result
again in the next run although its line moved.

### 2.4 Message, and how to fix it

The message is the diagnostic's message: one plain sentence that says what
is wrong and how to fix it. It is not split into a message and a fix. Every
rule already writes it that way, in more than three hundred places and in
two builds. A separate fix field would be a second place to say one thing. A
question's message is its question, who decides it and how it is answered:
"Answer with a decision record that names Q-4 under answers."

### 2.5 Notes

A note is a place that helps with the problem, printed after it:

- `source`: each citation of the element that the problem is at, or of the
  question. When the source's `url` is a folder beside the specification and
  the clause is `path:line`, the note is at that file and line. Otherwise it
  is at the citation in the specification. Its text names the source, the
  clause and what it says.
- `blocks`: for a question, each entry that it blocks. The note is at the
  entry, or at the element that leaves the blocked key out, with the keys
  missing there.
  A stage or a section has no entry, so the message names it instead.

## 3. The problems file

`specarch document problems` writes `problems.txt` into the folder that the
`problems` target owns, as every document does. It writes it for an invalid
specification too, and the command then exits 1. The folder comes from
`--out` or from the implementation files. An implementation file with an
entry that does not parse still names it (section 6, step 8). Every other
document is written for an invalid specification too, with its errors marked
(section 5.1). `gaps` lists the errors with the questions.

The file starts with two lines that are not problem lines: what it is, and
the counts. Then one line per problem, sorted by file, line, column,
pointer, rule and id, each followed by its notes:

```
Problems of Lending Desk, version 0.1.0: 0 errors, 22 warnings, 7 open questions (4 must, 3 should, 0 could).
Generated by specarch document problems from ../spec/specarch.yaml. Do not edit this file: fix the specification and generate again.

../spec/implementation/questions.yaml:3:3: question: /questions/Q-4: open_question: (should, decision) Renewing a loan is in the manual but not in the service. Build it as the manual describes, or take it out of the manual? It blocks implementation. Decided by desk-manager. Answer with a decision record that names Q-4 under answers. [Q-4]
../spec/implementation/questions.yaml:12:9: note: source desk-manual, clause 4.1: A member may renew a loan once.
../sources/code/lending/routes.go:14:1: note: source desk-code, clause lending/routes.go:14: Routes serves no renew route.
```

The manual's clause 4.1 is not a line of a file, so its note is at the
citation. The code's clause is a line, so its note is at that line of the
code.

The line is the GNU form `file:line:column: severity: text`, which GCC,
Clang, the Go tools, Emacs, Vim and most CI log readers parse. After the
severity it keeps validate's order: pointer, rule, message; the id closes
the line in brackets. A specification with no problem gets the two lines
only, the first saying "no problems".

### 3.1 What the editor reads

The editor (`myowncodeeditor`, `Sources/Core/SpecArch.swift`) parses the
problem line, from validate and from the problems file. It:

1. accepts an optional column: when the place ends in `:<line>:<column>`,
   it takes both, and jumps to the column;
2. accepts the severities `question` and `note`, showing a note under the
   problem before it;
3. takes the id in brackets at the end of the message of a line with a
   column, and shows it;
4. Offer `problems.txt` of the open specification as its Problems list. Do
   this when the file is there, beside what validate prints on save.

A line without a column still reads, with no column and no id.

## 4. The machine form: SARIF 2.1.0

`problems.sarif` holds the same problems as one SARIF 2.1.0 log. SARIF is
the OASIS standard for the results of static analysis. GCC and Clang emit
it, and GitHub code scanning, Azure DevOps and the SARIF viewers read it.
SpecArch uses it, not a JSON form of its own, because a reader that knows
SARIF already knows this one. The standard already answers the questions
that an own format would have to:

- how to say which rule
- how sure the tool is
- where in a file
- how to know a result again in the next run

Why SARIF is the way it is, and how SpecArch keeps its rules:

- It was made so that results from many tools can be merged, compared
  between runs and managed in one place. So a result says its rule
  (`ruleId`), and a `partialFingerprints` entry lets the next run recognise
  it although its line moved. SpecArch writes the id of section 2.3 there,
  as `specarchId/v1`.
- It separates whether a result is a failure (`kind`) from how bad a failure
  is (`level`). The reason is that some tools can prove a problem and some
  can only say they could not decide. An error is `kind: fail, level: error`,
  and a
  warning `kind: fail, level: warning`. An open question is
  `kind: open, level: none`. The standard's `open` means that the tool
  lacked the information to decide, and that someone must supply it. That is
  what a question is. A result whose kind is not `fail` has level `none`.
- Columns were ambiguous between tools, so a run says how it counts them.
  The standard's default is UTF-16 code units; SpecArch counts Unicode
  characters, so it writes `columnKind: unicodeCodePoints` rather than
  leaving the default to mislead.
- A `fixes` entry in SARIF is an exact edit of the file, which a tool can
  apply. SpecArch's message says what to do, not an edit, so it writes no
  `fixes`; the message is the result's `message.text`.
- Locations are relative to the base id `PROBLEMSDIR`, the folder holding
  the log, which the reader supplies, as SARIF allows. An absolute path
  would differ between machines and break byte-identical runs.

The rest of the mapping is this. The pointer is a logical location
(`fullyQualifiedName`, kind `element`), and notes are `relatedLocations`. A
question's fields are in the result's `properties`: its text, priority,
kind, certainty, decider, options, blocked entries and Insight. The run's
`properties` hold the specification's folder relative to the log, its title
and its version. `tool.driver.rules` lists the rules that the log uses. That
is everything that the agent queue needs of a question. So the queue reads
this log, and SpecArch has no JSON form of its own. The property keys are
its interface and stay (ADR-156; `docs/refinement.md`, Fit with the agent
queue, lists them). The outputs table stays in the questions document.

### 4.1 The design security rules

Seven rules find weaknesses that a specification shows before any code is
written (ADR-247). Each is a warning at the element to change, so the
specification is still read whole and valid. The SARIF log lists each one it
uses under `tool.driver.rules` with `properties.tags: [security]`. SARIF
readers group security results by that tag. A rule's id is its name below
and does not change between releases. A tool that traces a finding from the
specification into the code cites it. A rename would be a breaking change of
the problems file.

| Rule | What it finds | What to change |
|---|---|---|
| `object_unscoped` | An operation that reaches one record by its key in the path (a parameter `<entity>Id`, or `id`) whose permission every caller holds (`signedIn`, or `public` on anything but a read), on an entity no role limits with a row policy: any caller reaches any record by changing the key (broken object level authorisation). At the `permission`. | Give the operation a permission a role grants, or give the roles a row policy on the entity that compares a field with `caller.<property>`. |
| `internal_key_exposed` | A path or query parameter named as an identifier (`id`, or ending in `Id`, `ID`, `_id`) whose schema is a whole number, and a request body or response that carries an entity's whole-number primary key or a whole number named as an identifier: a caller counts through records nobody gave it. At the parameter, the request body or the response. | Address and carry the record by a public identifier, a field of format `uuid` with `generatedDefault: identifier`, and keep the number inside the system. |
| `refusal_reveals_record` | A `403` on an operation that reaches one record by its key with a permission every caller holds: the 403 can only refuse that record, so it tells that the record exists. At the `403`. A missing `404` is not warned, since a key no record has, or one outside a row policy, is derived as refused as not found either way. | Answer `404`, as for a key no record has (RFC 9110 lets a server hide that a record exists this way). |
| `query_from_caller` | A parameter named as the field to sort by, a filter, the fields to return or a query (`sort`, `orderBy`, `filter`, `where`, `fields`, `sql` and the like), and a request body property named as a query (`sql`, `rawQuery`, `statement`), whose schema lists no values it allows. At the parameter or the property. | List the fields under `listOf.sortable` or `listOf.filterable`, give the parameter an `enum`, or a closed object with `additionalProperties: false`; name what a caller may ask for as operations of their own rather than taking a query. |
| `duties_unseparated` | A requirement whose `controls` list `separationOfDuties` that no set under `separationOfDuties` satisfies, and a permission that satisfies it that no satisfying set names. At the `controls` entry or the permission. A workflow's approval is not warned: its derived case already refuses a requester who approves their own request. | Add a set naming the permissions, with `satisfies: [<requirement>]`, or name the permission in it. |
| `secret_unprotected` | An entity's field of `sensitivity: credential`, or named as one (ending in `password`, `passphrase`, `secret`, `apiKey`, `privateKey`, `accessToken`, `refreshToken`) with no sensitivity, that has no `atRest`; and a setting marked `secret` with no `rotation`. At the field, or at the setting's `secret`. Only in a file on meta-model 1.0 or later, whose schema has `hashed` and `rotation`. | `atRest: hashed` for a value only compared (a password), `atRest: encrypted` for one the system sends on; `rotation`, such as `P90D`, on the setting. |
| `audit_not_append_only` | A requirement whose `controls` list `auditTrail` that no entity and no `securityEvents` satisfies, an entity that satisfies it and is not `appendOnly`, and an `appendOnly` entity with soft deletion, with `transitions` (a move from one state to another changes the record), or that an operation or a command changes or deletes (a PUT, PATCH or DELETE on it, or an operation's or a command's `guard` naming it). | Name the entity that keeps the trail, with `appendOnly: true` and `satisfies`; record a change, a state move included, as a new record, and take soft deletion away. |

The rules come from these:

- OWASP API Security Top 10 (API1:2023, broken object level authorisation)
  for the first three
- the OWASP Authorization Cheat Sheet's deny by default
- NIST SP 800-63B for hashing a password
- NIST SP 800-57 Part 1 for a secret's cryptoperiod
- ANSI INCITS 359's static separation of duty, which `separationOfDuties`
  already follows

## 5. Marks at the entry

Every file that SpecArch writes marks the entry that a problem touches with
the problem's line, from the severity on. The mark is in that file's comment
form, on the line above the entry with the entry's indentation. A mark is
written from the problems of the run that writes the file, in the order of
the problems file. So two runs write the same bytes. A file that SpecArch
writes again loses the marks of fixed problems.

| Output | Mark |
|---|---|
| Specification fragments (YAML) | `# specarch-problem: error: relation_target: ... [id]` above the entry |
| Markdown documents | the Open question paragraph for a question (as now), and a Problem paragraph for an error or a warning, at the element |
| HTML page | a mark at the deepest element the page shows that holds the pointer, linked to the problem in the list at the end of the page, which links back; an element an open question blocks links to the question |
| BPMN 2.0 XML | `<!-- specarch-problem: ... -->` before the element; `--` in the text is written `- -`, which XML forbids in a comment |
| Go, Swift, Dart, TypeScript, JavaScript, tests, UI | `// specarch-problem: ...` above the declaration, or under the header of a file that is the entry (a page) |
| HTML and CSS of the UI | `<!-- specarch-problem: ... -->` and `/* specarch-problem: ... */` under the header, with `--` written `- -` and `*/` written `* /` |
| SQL | `-- specarch-problem: ...` above the statement or column |
| OpenAPI | `x-specarch-marks`, a list of `{id, severity, rule, message}` on the object; JSON keeps no comment, OpenAPI allows `x-` keys on its objects, and `x-specarch-problems` already names the problem catalogue |

In a YAML fragment:

- The mark goes above the line where the entry starts in block style: the
  key of its pair, or the `-` of its item. When the entry sits inside a flow
  collection (`{ ... }`) or a block scalar, the mark goes above the nearest
  block-style entry that holds it. So a mark never lands inside a scalar's
  text.
- A line that starts with `# specarch-problem:` after its indentation is
  SpecArch's own. A run removes every such line from a file that it marks
  and writes the current marks. It never touches any other line, so the
  file's own formatting and comments stay. The edit is on the text, not by
  writing the YAML out again.
- A problem may be about the file as a whole. Or its pointer may lead to no
  entry of the file (a file that does not parse). It is marked above the
  file's first line that is not blank or a comment, so a schema line at the
  top stays first.
- Only the problem's own entry is marked. A note, at a source or at an entry
  that a question blocks, is not. A question is marked at its entry in the
  questions file, where it is answered.
- A mark moves every line below it down. So the problems file gives the
  lines of the marked files: the lines in it are the lines on disk after
  the run. A mark is a comment, which no validator reads, so the marked
  files have the same problems.
- `document problems` marks every YAML file in the specification's folder
  that the specification read. Those are the root file, its fragments, its
  implementation files and a fragment that does not parse. It never touches
  a file that the specification does not read, such as an input of a
  conformance case. With `--check` it writes nothing. It fails when a file's
  marks are not the ones that it would write, as for any output.
- `extract` and `merge` mark the tree they write, and `derive` the draft
  tests it writes; only `document problems` edits a file an author wrote.
- A mark is not part of what is approved. The approval digest leaves the
  mark lines out, so writing or removing marks never voids an approval.

### 5.1 In a Markdown document

A document marks an error or a warning with a Problem paragraph. It is the
problem's line from the severity on, without the pointer, which the place of
the paragraph and the id already give:

```
**Problem on orders:** error: relation_target: Ordr is not an entity of the specification; did you mean Order? [relation_target@specarch.yaml#/entities/Customer/relations/orders/target]
```

- The paragraph stands at the deepest element that the document shows and
  that holds the problem's pointer. That is where its Origin line and Open
  question paragraphs stand: after a table for a row, under the heading for
  an element with one. A pointer is deeper than the element that a document
  shows (`/entities/Customer/relations/orders/target` under
  `/entities/Customer`). So SpecArch makes the document once to learn which
  elements it shows, and again with each paragraph at its element.
- While the specification has errors, a Problems notice stands under the
  summary, with the Draft notice. It says that the specification is invalid
  and how many errors and warnings concern the document. Those are the ones
  in the sections it reads, and any at an element it shows. After it comes
  the Problem paragraph of each one that the document shows no element for.
  Such a one is an `info` key, a whole fragment, or an implementation file
  in the technical specification. So none is left out. A valid specification
  gets the notice
  only where a warning concerns the document.
- The open questions document lists the errors after its summary as problem
  lines. In its table a document is a draft while an error is in what it
  reads, and code generation waits on every error. This is what `gaps`
  prints. Its questions are those of what could be read.
- The command prints the errors, writes every document, and exits 1;
  with `--check` it compares and exits 1 as well.

`generate` writes the marks of every code target from the problems the
plug-in request carries (`docs/generators.md`, Plug-ins), by one rule
(`internal/mark`, ADR-086):

- A warning is marked at the deepest entry the file shows that holds its
  pointer, an open question at each entry it blocks. A question that
  blocks a whole section the file shows is marked under the header.
- A problem may be at an entry that the file leaves out. Examples are one
  that another stakeholder owns and a page that the target does not write.
  It is
  not marked in that file, and the problems file lists it.
- `specarch` gives the target's own problems their ids and hands them to the
  plug-in on a second run. They are marked the same way. No entry may hold a
  problem, such as one about the target's settings. It is marked where the
  output as a whole is: under the header of the file that stands for it.
- Each target puts the marks in these places:

- SQL: above the `CREATE TABLE` of an entity and above the first column of a
  field. In a later migration, above the first statement that changes the
  entity's table
- OpenAPI: on the schema, the property and the operation
- go-dxlib: above the table's entry, the operation's request type and the
  job's task
- a test file: above the test or worked example
- the web UI: under the header of each file of a page. The marks of the
  screens as a whole are in `events.js` of the plain JavaScript UI and
  `application.ts` of the TypeScript one
- BPMN: before the element, in the BPMN file and in its SVG. There, marks
  for an operation or a role stand before the start event or the task that
  names them
- A migration is written once, so it keeps the marks of the run that wrote
  it. The next migration carries the marks of what it changes.
- A draft says so under the header of every file, with the notice that the
  request carries. The notice gives the questions that block what the target
  reads, and the approval's state. OpenAPI also carries it as
  `x-specarch-draft` on `info`,
  and the SVG of a workflow shows it on the picture.

A source SpecArch reads, such as a BPMN file given
to `extract workflows`, is never marked: a problem cites it in a note
instead.

## 6. Steps

1. **The problems file.** Add the `Problem` record and
   `specarch document problems`, which writes `problems.txt` and
   `problems.sarif` for a valid or an invalid specification. Add the ids,
   the derived column and the source and blocks notes. Add conformance
   cases, and make both examples carry a problems file. The output of
   validate is unchanged.
2. **The editor reads it** (an item for `myowncodeeditor`): section 3.1.
3. **validate prints the new line**, after step 2. Add the column and id in
   both builds, with the column inside an expression from its parser. Record
   every validate case again.
4. **Marks in specification fragments.** Write them in every tree that
   extract, merge and derive write (ADR-066). Write them in hand-written
   fragments when `document problems` runs. Do it on every run.
5. **extract's "could not hold" lines become could questions** in the tree,
   each citing the source line.
6. **Documents are written for an invalid specification**, marked, with
   status 1. Add a Problem paragraph at the element for an error or a
   warning. `gaps` lists the errors with the questions instead of refusing.
7. **Marks in generated code, SQL, OpenAPI, tests and UI**, and a marked
   draft (ADR-066). A must or should question may block what a target reads,
   or the version has no approval. Then `generate` may write a draft. It
   marks every gap at its entry. It labels every file as a draft. It never
   takes a draft for the approved output.
8. **A fragment that does not parse keeps what can be read** (ADR-080). Read
   the file entry by entry by its indentation. Keep an entry that parses.
   Hold a broken one by its name with no value. Leave it out when it is a
   key at the top of the file. Each is one yaml_syntax error at its
   line and pointer, with nothing else reported of it. A line whose name
   cannot be told is reported at the entry that holds it. That entry is held
   too when nothing in it could be read. A file that holds only sections in
   which nothing could be read has one error at each line that was not read.
   A line `---` or `...` ends the document and is not an entry. Only the
   first document of such a file is read. A second document with content is
   one error at its `---`, and nothing in it is reported. A second document
   in a file that parses is an error at the same line, also when it is empty.
   So one broken entry
   stops causing errors in every file that refers to it. An implementation
   file with a broken entry still names its output folders. The message is
   the validator's own sentence for the class of the error. It says what is
   wrong and what to do, the same in both builds. The YAML parser's own
   message follows on standard error, marked `yaml parser (<parser>)`
   (ADR-177). The
   text after that marker is the parser's message unchanged, with its own
   line numbers. They may count from 0 or name another line of the same
   entry, so read the line before the marker. Both builds give an error for
   a tag that runs into a `,` `[` `]` `{` or `}`. They give one for a `?`
   inside a value of a `[ ]` or `{ }`. YAML parsers read them in different
   ways. A file with
   bytes that are not UTF-8 is an error too.
