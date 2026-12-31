# From documents and code to a specification

This document says how an agent writes the specification of a system that
already exists. The agent writes it from its prose documents and its code,
without inventing what they do not say. The result is a partial
specification:

- every element cites the document section or the code line that it came
  from
- every disagreement between them is a question
- `specarch gaps` shows what is still open and which parts of the sources
  produced nothing

The owner reads that and the generated documents and answers the questions.
The specification grows towards complete.

`examples/lending-desk/` is this procedure run on a small public sample. It
has a desk manual (`sources/manual.md`) and the Go service that it describes
(`sources/code/`). It has the specification written from both (`spec/`) and
the documents made from it (`docs/`). The service and the manual disagree on
purpose. They disagree on the loan period and on a member's phone number,
which only the manual has. They disagree on `GET /members/{cardNumber}`.
Only the service serves it, and it checks no permission. `extract.sh` reads
the same sources with every reader of `specarch extract` and merges them. It
is the mechanical counterpart of this procedure.

This is step 1 of bringing an existing system in. An agent does it by hand,
and the toolchain checks each step. `specarch extract`, the verb that reads
the sources mechanically, is built one reader at a time:

- the `database` reader writes the entities from a catalogue dump
- the `router` reader writes the operations and permissions from a route
  table that the router prints
- the `permissions` reader writes the roles from a permission table that the
  project's printer writes
- the `outline` reader records a surface that no reader reads yet, so it
  shows as not read

`specarch merge` joins the readers' trees, and a tree written from the
documents, by the rules of section 3.2. `docs/extraction.md` is the method
behind it, and `docs/refinement.md` the design of origin, questions and
approval.

## 1. Install and pin

The repository being specified pins one exact build of `specarch`, so
that every run of the agent and every reviewer sees the same rules.

With Go 1.27.5 or later, install by release tag:

    go install github.com/SpecArch/specarch/cmd/specarch@v1.10.0

or by commit, when what is needed is newer than the last tag:

    go install github.com/SpecArch/specarch/cmd/specarch@<full commit hash>

Go fetches the module through the module proxy and checks it against the
public checksum database, so the commit or tag names one exact content.
To see what is installed, and its checksum:

    go version -m "$(go env GOPATH)/bin/specarch"

The `mod` line names the module version and its `h1:` checksum. For a
commit, the version is a pseudo-version that ends in the first twelve
characters of the hash. Write both in the repository's agent instructions.
The agent runs the command at the start of each session and stops if either
differs. `specarch version` prints the version of the source that the
program was built from. Between two tags that is the last tag's, so it is
not the check.

The installed program carries its own guide, at its own version:

- `specarch guide --agent` prints the order of work that an agent follows,
  how to read a problem line and when to ask the owner
- `specarch help <topic>` explains an area or a command
- `specarch capabilities --json` lists every command as an MCP-compatible
  tool listing. It gives the inputs as JSON Schema, the outputs and exit
  codes, and the plug-ins found on PATH

Every command takes `--json` for output that a program reads. Every command
that writes takes `--dry-run`.

The schemas are compiled into the program, so validation needs nothing
else. An editor that should check the YAML as it is typed points at the
same commit:

    # yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/<commit or tag>/schema/specarch-design-1.0.schema.json

## 2. The folder

The specification lives in its own folder of the repository, such as
`spec/`, beside the documents and code it is read from. Its root file
declares the sources and says the specification tracks origin:

    specarch: "1.0.0"
    info: { title: <system>, version: 0.1.0, tracksOrigin: true }
    stages: [requirements, design, implementation]
    sources:
      <document-key>:
        kind: document
        title: <the document's own title>
        edition: <its version or date>
        url: <path to the file, from the root file>
        givenOutside: true
        clauses:
          - { clause: "3.2", title: <heading> }
      <code-key>:
        kind: code
        title: <the service>
        edition: <the full commit hash that was read>
        url: <path to the code, from the root file>
        clauses:
          - { clause: internal/lending/routes.go, title: <what is there> }

One source per document file. One source for the code, at the commit that
the agent read, since a later commit is a new edition. `givenOutside: true`
marks a source that the system's owners gave to parties outside. Examples
are a published interface, a manual handed to customers and a contract.
Leave it out for one that stayed inside. `clauses` is the outline. It lists
every section of the document that has a number or a heading. It lists every
file or folder of the code that holds behaviour (routes, handlers, models,
migrations, seeds, configuration). List the leaves of the outline, not their
parents. A parent listed beside its children shows as producing nothing when
everything cites a child. A reader's outline holds every clause that its
tree cites. It lists a file or section that it set aside with a question,
with a title that says so.

A citation names its source, the clause, and what the source says there:

    cites:
      - { source: desk-manual, clause: "3.3", says: "The loan period is 21 days." }
      - { source: desk-code, clause: "lending/model.go:8", says: "LoanPeriod is 14 days." }

For a document the clause is the section number, or the heading when the
section has none. For code it is the path from the code source's root, with
`:line`, or with a space and `package.Function`. A citation falls under the
longest listed clause that it equals or starts with, followed by a dot, a
colon, a slash or a space. When the source lists its clauses, the validator
warns of a citation that names no clause, or one that falls under no listed
clause (`source_clause`). The warning names the nearest listed clause.
`gaps` lists the same citations as outside the outline.

## 3. The procedure

### 3.1 Read the documents, section by section

For each section, in order:

1. Write every element that the section states: stakeholders, needs,
   requirements, entities and their fields, permissions and roles,
   operations and configuration. Give each `origin: stated` and a citation
   of that section, which says in plain words what the section says. A rule
   may forbid one person to do two duties (whoever lends must not write the
   loss off). Write such a rule as a `separationOfDuties` set over those
   duties' permissions.
2. The section may imply something without saying it. Then write it with
   `origin: inferred` and a `why` that says from what, or do not write it.
   Never fill a gap with a plausible value.
3. The section may leave open something that an element needs. Then write
   the element as far as you know it and add a question (section 3.5).
4. Where two documents disagree, add a question that cites both.

Read a section that holds nothing that the specification needs. It shows as
producing nothing in the coverage, and that is the record that it was read.
If it should have produced something, cite it.

### 3.2 Read the code, surface by surface

The code says what the system does today. Read it by the surfaces of the
table in `docs/extraction.md`. Read from the place where the running system
reads each fact, not from the file that looks like it. Read the routes that
the router serves and the tables after every migration. Read the permissions
where the running check reads them (often seed scripts) and the
configuration that the program loads. For each element that the code shows,
compare it with what the documents gave:

| Documents and code | What to write |
|---|---|
| agree | one element, `origin: stated`, citing the document section and the code line |
| disagree | the element as far as both agree, and a `must` question (`decision`) that cites both and says "the document says X, the code does Y"; the disputed key is left out, and the question blocks it; a field's type is kept, the union or the first tree's, and the question says so (ADR-122) |
| only the code has it | the element with `origin: inferred`, a `why` that starts "Undocumented, from code." and names the line, citing the code, and a question, `should` or `must` by the rule below, asking the owner to confirm it; a field, which holds no origin of its own, gets only the question |
| only the documents have it | the element as the documents state it, and a question, `should` or `must` by the rule below, in `implementation/questions.yaml`, blocking `implementation`, that starts "Not built yet." and cites the section and the code where it would be |

A question about an element that only one side has is `must`, not `should`,
in two cases. The first is an element that concerns security. That is a
role, a permission, an operation, or an entity or field that is `personal`
or a `credential`. The second is a source with the element that is marked
`givenOutside`. An undocumented route that the code serves is the usual way
to find an open endpoint. A promise made outside is not the project's alone
to break. So neither is left at `should`.

`specarch merge --out <folder> <tree>...` applies this table to the trees
that the readers write and to a tree written by hand from the documents. A
tree whose sources are all code is the code side, and any other tree is the
documents side.

- An element that only one side has is compared only where the other side
  has elements of the same section. For a field, it needs the same entity. A
  reader that never read a surface says nothing about it.
- A requirement of the documents side may give a number of days, such as
  "The loan period is 21 days.". It is compared with the code's check
  constraints that move a date by days. When exactly one has every word of
  the statement's subject in its name (`loans_loan_period`), it satisfies
  the requirement. A different number leaves the statement out with a `must`
  question that cites both.
- The documents may give a field as a schema kept in columns. Merge compares
  it with the columns that `specarch generate sql` writes for it,
  `address_street` and the rest. It is read back as that field where the
  code's columns and checks are exactly those. Where they differ, a `must`
  question at the field names each difference. A field that one side gives
  as a schema and the other as a JSON column is that schema kept as JSON.
  Columns may be every part of a schema under one prefix while no tree names
  the field. Merge then asks one `should` question and does not join them
  (ADR-077).
- Two code trees of one repository, read at different commits, become one
  source at the newest commit. This happens once git shows that every path
  that each tree read is unchanged up to it.
- Where two trees give one key different values, the key is left out and a
  `must` question cites both, whichever side they are on.
- A field's type is kept, not left out, since a field is not read without
  one. It is the union where the types differ only in whether null is
  allowed, else the first tree's. The other tree's format or width is left
  out with its type, and the question says what was kept (ADR-122).
- A role's grants are joined grant by grant once every tree is in. A tree's
  list says nothing of a permission that the tree does not declare. So the
  lists of several permission tables add up, with every tree's citation. A
  permission that one tree grants, and that another tree with the role
  declares and does not grant, is a disagreement. It is left out with a
  `must` question that names it (ADR-127). A role's grants left out can
  leave a permission that no role grants, and the question on the grants
  blocks that permission too.
- One tree may give a name to a schema and another to an entity or a view.
  Or one tree gives it to a view and another to an entity. Then both entries
  keep the name. A `must` question that blocks the schema or the view asks
  whether they are one element or two, and cites both. The validator holds
  the one-namespace error at that entry while the question is open
  (ADR-132). The merged tree always passes `validate`.
- One tree may refer to a named schema and another writes the shape in
  place. An OpenAPI document and a Go handler do so for one request body.
  The reference is kept when the shapes agree in all that both say. A key
  that both give and that differs is left out with a `must` question that
  names it. Properties that only one side lists are a `should` question at
  the position (ADR-117).
- A question of one tree whose every blocked key another tree gives is left
  out, since the other tree answers it. An example: the router asks what an
  operation answers, and the OpenAPI document says.
- An element that a tree knows only by name, as an empty mapping, is not
  given. The pages reader names the fields that a page shows, and the
  database gives their types.
- A source of the documents side whose operations share no path with the
  code side is reported as a placeholder. An example is the sample OpenAPI
  file that a service template ships.

The trees' questions are numbered again in the order that the trees are
given.

Never choose between a document and the code. Whichever is right is the
owner's decision, recorded as a decision record when it is answered
(`docs/refinement.md`, The decision that closes a question).

### 3.3 The keywords for what the sources show

Some facts have a keyword of their own. An agent that writes them as prose,
or leaves them out, loses the checks and the generated code that come with
the keyword. Look for each of these in both the documents and the code, and
cite where you read it. `docs/conventions.md` has every rule. Its sections
are "Sensitive data, encryption at rest, audit fields and soft delete" and
"Lists, limits and problem types". They are also "Jobs and menus" and
"Views".
`docs/idioms.md` has the idioms.

#### Sensitive data

Give every field a `sensitivity`: `public`, `internal` (for staff only),
`personal` (about a person) or `credential` (a password, a token, a secret,
a key). A credential that the system receives and never returns is
`writeOnly: true`. Otherwise the validator refuses a response that can carry
a credential. It warns about a personal field that a public operation
answers. In code, look at the struct tags and serializers that leave a field
out of a response. Look at the log masking and at the columns that keep a
password hash or token. Where the code returns a credential and the
documents say it must not, that is a `must` question.

#### Encryption at rest

A field stored encrypted is `atRest: encrypted`. The code may still find a
record by it (a login by email, a lookup by national number). It then keeps
a hash beside it, which is `lookup: hash`. Read the migrations and the
repository code for an encrypted column and a hash column next to it. The
cipher and key are implementation details. Write them in the implementation
file, not in the design.

#### Audit and soft delete

An entity whose records carry who created and last changed them, and when,
is `audited: true`. Do not declare those four fields, since the keyword says
them. An entity whose delete sets a flag and keeps the row is
`deletion: soft`. Read the table definitions and the delete handlers. A
document may say "records are never removed" while the code runs `DELETE`.
Then they disagree, and that is a question.

#### Lists

An operation that answers a page of records is `listOf`. It has the fields
that the code actually lets a caller search, filter and sort by, and the
default and largest page size. Read the query builder's whitelist, not the
handler's parameter names. A parameter that the code ignores is not
filterable.

#### Limits

The largest request body is `limits.maxRequestBytes`, and a rate limit is
`limits.rate` (`requests` per a duration, with a `burst`). For a service
that signs people in, find first the limits on the sign-in and the
password-reset operations. Read the middleware and its configuration. A
limit that the documents promise and the code does not apply is "Not built
yet." (section 3.2).

#### Problem types

The catalogue of errors that the system answers is `errors`, in the shape of
RFC 9457. It has a kebab-case name, the HTTP `status`, a short `title` and
the `condition`. Each 4xx and 5xx response names its type under `problem`.
Read the error constants and the code that maps them to statuses. Two codes
with the same meaning are one problem type. They are a question if the
documents name them differently.

#### Jobs and menus

Work that the system does on its own is a job under `jobs`. Examples are a
schedule, a worker on a queue and a retry loop. A job has its `trigger`, the
`role` that it acts as, what it reads and writes, and its `retries`. Read
the scheduler set-up and the worker entry points. A cron expression is
written in UTC. The navigation of an application with screens is `menus`, a
tree whose leaves open `pages`.

#### Views

A list that shows a record with names and counts joined from related records
reads from a view, under `views`. A view is `from` one entity. Its
properties are a `path` through relations to one record or a `count` of a
relation to many. Read the database views and the joins of the list queries.
A view that the code writes through is not a SpecArch view, and is a
question.

#### Idioms

The shipped idioms say how a stack does a common job, and they apply without
being declared (`docs/idioms.md`). Such jobs are the column types of each
SQL dialect, the audit columns and the soft-delete flag. They are also the
problem body and the list's parameter names and envelope. Run `specarch idioms spec`
to see
which apply to the implementation file. Where the code does it differently,
record that in the implementation file under `idioms`. Use an `override`
that names a file in the project's idioms folder. It replaces only the parts
that differ, and it may add to an idiom's contract but not weaken it. Or use
`exclude: true` with a `why` and a project idiom of its own. Cite each to
the code it was read from, like a mapping.

### 3.4 Write the implementation file from the code

The as-built implementation file,
`spec/implementation/go/<name>.go.specarch-implementation.yaml`, holds what
only the builders need. That is the language and its version, the libraries
with their licences and the package layout. It is also a mapping per design
element to the type, table or handler that builds it. Every mapping carries
`origin: stated` and cites the line it was read from:

    mappings:
      "#/paths/~1loans/post":
        target: lending.Server.LendBook
        origin: stated
        cites:
          - { source: desk-code, clause: "lending/routes.go:17", says: "The route." }

`specarch extract database --implementation-out <file>` writes the mappings
of the tables it read into an implementation fragment. Each has the table's
target and its plain indexes under `indexes`, citing the catalogue
(ADR-121). Copy them into the implementation file as they are, with the
source key that the file's specification uses. The target names the table
alone, as `table loans`. The entity names the table's schema as its
`namespace` (ADR-265). A schema whose name is not in snake_case, such as
`Sales`, cannot be a namespace. It stays in the target, and a must question
asks for the namespace. `specarch generate sql` accepts the fragment for
`public` and for each schema in snake_case. For another schema name it stops
with exit status 1 until you answer the question. To answer it, write
`namespace` at each entity and remove the schema from the target. A partition is read as its
table and gets no mapping. The mapping has no key for partitioning, so the
partitions stay a could question at the entity (ADR-128).

`specarch extract go --implementation-out <file>` writes the mapping of each
table that `NewModelDBTable` of dxlib declares, with the same target. It
writes no index. When the two fragments map one entity, keep the mapping of
`extract database`, because it also holds the indexes. An implementation
file holds each entity one time.

Without `--implementation-out`, neither reader gives the name of a table.
`specarch generate sql` then makes the name from the entity, such as
`desk.desk_loans` for the table `desk.loans`. One should question, at each
entity whose table gets another name, gives the name of each such table.
`specarch generate sql` stops with exit status 1 while the question is open.
With `--unapproved` it writes the other names in a draft. To close the
question, do one of these:

- Run the reader again with `--implementation-out` and copy the mappings. The
  reader then does not ask the question.
- Write the mappings by hand, and answer the question with a decision record.
  The mappings alone leave it open.

An element of the design that no mapping names is not built, and has the
question of section 3.2 saying so.

### 3.5 Questions

A question says what is unknown, who decides it, and what waits on it:

    questions:
      Q-1:
        question: Is the loan period 21 days, as the manual says, or 14 days, as the service does?
        kind: decision
        priority: must
        blocks: ["#/requirements/LEND-4/statement"]
        decidedBy: desk-manager
        options: ["21 days: the service changes", "14 days: the manual changes"]
        cites: [ ...both sources... ]

- `must`: what it blocks is not written, and nothing that reads it can be
  made. Use it for a disagreement and for anything a reader would
  otherwise have to guess.
- `should`: what it blocks is written as inferred or as not built, and the
  owner confirms it before it is built on.
- `could`: nothing waits on it.

A question sits in the stage folder of what it blocks. `decidedBy` names a
stakeholder by role, never a person. `docs/conventions.md`, Open
questions, has every rule.

To get the answers, ask one question at a time. `specarch gaps --next` names
the one to put next, and `specarch help asking` is the procedure
(`docs/refinement.md`, Asking a person).

### 3.6 Check after every step

    specarch validate spec

must report no errors. A missing test is an error in 0.2.
`specarch derive spec` drafts every one it can, and `specarch extract` and
`specarch merge` have already drafted those of their trees. A test of a
subject that an open must or should question holds up stays a warning until
the question is answered. So does every missing test on the lean profile
(`info.profile`, `docs/conventions.md`). Every other warning is work. Then:

    specarch gaps spec

prints the open questions by stage, the elements by origin, the coverage
of each source and which outputs can be made. It exits 1 while a `must` or
`should` question is open, which is the normal state of a partial
specification. Then write the documents the owner reads:

    specarch document questions spec
    specarch document requirements spec
    specarch document techspec spec
    specarch document traceability spec

Each target is configured in the implementation file, under `targets`,
with the folder it writes to. `specarch document <target> --check spec`
exits 1 when a committed document is not what the specification makes
now; run it before each commit.

### 3.7 A round of acceptance

The people who will use the system do not read the documents. They see the
system when a build is in front of them, and that is where they ask for
changes (`docs/acceptance.md`). A round is:

1. Build. `specarch generate <target> --unapproved spec` writes a marked
   draft while questions are open, or the approved output after `approve`.
   Every file names the specification's version and digest. A build for an
   environment with `trace: true` shows each screen's and field's pointer to
   the tester.
2. Record each remark as it is made. Use `specarch log` for what was said
   (an objection or a request, linked to the elements seen). Then write a
   change request in `records/changes/` with `phase: acceptance`. Give the
   build under `against`, the pointers under `seenAt`, and `observed` and
   `expected` in the tester's words. A remark that the system does not do
   what the specification says is a defect record instead.
3. Analyse each against the specification. Write `affects`, `impact` and
   `cause` (omitted, wrong, changed or unheard). The `changes` document then
   shows what the change reaches before anything moves. End it as one of
   three things. A decision record names the change under `answers` and
   cites the answer given. The role that owns the requirement decides it.
   Or the change names an open question under `questions`. Or it is a
   rejection.
4. Change the specification, validate, document and generate again. The next
   build has a new digest. `specarch diff` between the approval's commit and
   the working tree lists what changed and the record that covers each
   element. So the second approval is of the difference.

## 4. What the owner reads

- `questions.md`, the same text as `specarch gaps`: what to decide, with
  the options, and the coverage of each source. A document section or a
  code file that produced nothing is where to look first.
- `requirements.md` and `techspec.md`: the refined documents, each element
  with its Origin line and the open questions that concern it in place.
  A document that a question concerns starts with a Draft line.
- `traceability.md`: what builds each requirement.
- `comparison.md`: the old documents against the refined specification. It
  shows what was kept from each by clause, clarified, added or corrected,
  and which of their clauses no element cites.

The owner answers in words. The agent declares the answers as a source of
kind `interview` with the date, records each answer with `specarch decide
<question> --by <role> --answer "<the answer>" --source <that source>
spec`, which writes the decision (`answers` names the question,
`decidedBy` the role, the answer cited), removes the question and prints
the entries it blocked; the agent writes those from the answer, with
`origin: decided` and `decidedIn`, and validates again. When no `must`
or `should` question is left, `specarch approve` records the owner's
approval, and code generation may start.

## 5. The agent's instructions

Paste this into the agent instructions of the repository being specified,
with the pinned version and checksum filled in:

    ## Specification

    The specification of this system is in spec/, written from the
    documents in <docs folder> and the code in <code folder> by the
    procedure in SpecArch's docs/from-sources.md.

    - Tool: specarch, pinned to <module version> (<h1 checksum>). Install
      with `go install github.com/SpecArch/specarch/cmd/specarch@<commit or tag>`;
      at the start of each session check `go version -m "$(go env GOPATH)/bin/specarch"`
      shows that version and checksum, and stop if it does not.
    - Every element carries origin and cites the document section or the
      code file and line it came from. Nothing is invented: what the
      sources do not say is a question, and a disagreement between a
      document and the code is a must question citing both.
    - Use the keywords of section 3.3 for sensitivity (credentials
      writeOnly), encryption at rest, audit, soft delete, lists, limits,
      problem types, jobs, menus and views, and record where the code
      departs from a shipped idiom under idioms in the implementation file.
    - Code only: origin inferred, why "Undocumented, from code. ...", and
      a should question. Documents only: a should question in
      spec/implementation/questions.yaml, "Not built yet. ...".
    - After every edit run `specarch validate spec` (no errors), then
      `specarch gaps spec`, and regenerate the documents with
      `specarch document <target> spec` for questions, requirements,
      techspec and traceability. End each work item with the gaps output.
    - A remark from a build in front of its users is a change request
      (or a defect) record with phase acceptance, the build it is
      against, where it was seen, what was observed and expected, and
      once analysed its cause; it ends in a decision that names it under
      answers, in a question it names, or in a rejection. Never apply a
      remark to generated code: the next generation overwrites it.

## 6. Not built yet

- `specarch extract` for pages: the agent reads that surface by hand into
  a tree of its own and merges it with the readers' trees with
  `specarch merge`.
- The dispatcher's reading of `problems.sarif`: the log carries what it
  needs (`docs/refinement.md`, Fit with the agent queue). Until the
  dispatcher reads it, it reads the text.
