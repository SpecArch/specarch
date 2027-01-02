# Targets

What every SpecArch target must do, document or code, and the pattern each
one follows. `specarch document <target>` writes a document;
`specarch generate <target>` writes code or data, through a plug-in. None of
the patterns is new. Each was found running in production, in a tool that
already does one piece of the job well. Examples are sqlc for queries,
protoc for service contracts and OpenAPI code generators with a strict
server mode. Another is migration tools that only add a file. SpecArch
copies those patterns rather than inventing its own. Where a standard tool
exists for a step, the emitter stops at that tool's input and lets it do the
rest.

## Rules for every emitter

1. One command, one folder. `specarch document <target> <folders>` and
   `specarch generate <target> <folders>` write into a folder the target
   owns and nothing outside it. It is the folder the implementation file
   names under `targets`, or `--out`. Every generated file starts with a
   header. It names the root file, its `info.version`, the meta-model
   version and the specification's digest, the one the approval record
   keeps. So a build names its exact specification, and a remark from
   acceptance can name it (`docs/acceptance.md`, section 1). Every output
   carries the JSON pointer of its source element, in the form of that
   output (`docs/acceptance.md`, section 2). SQL writes
   `-- specarch: #/entities/Loan` above a table and
   `-- specarch: #/entities/Loan/properties/dueOn` above a column. The Go
   server writes `// specarch: <pointer>` above each operation's request
   type and handler and each entity's table entry. OpenAPI writes
   `x-specarch-element` on each operation. The Go tests put a
   `// specarch: #/tests/<name>` comment on each test and the pointer in a
   failed one's log. The Dart and Swift tests carry the same comment on each
   test. The web UI carries the pointer in its data attributes only in
   traced builds. See the section Plain JavaScript for the web. See the
   section Plain JavaScript for the web.
2. Generated output is never edited by hand. A change goes into the spec and
   the output is regenerated. With `--check` the output is made in memory
   and compared with the disk, and the run fails when it differs. In CI
   that is the third gate in `docs/sync-gates.md`.
3. Hand-written files are never touched. The one exception is a Markdown
   document, which is rewritten only between its `specarch:generate`
   markers.
4. What the target cannot express is an error at that entry. A check
   constraint the database cannot evaluate is an error naming the object. So
   is a decimal the language has no type for and a page kind the component
   library does not render. Each is marked at the entry in the output, and
   the run exits 1. The rest of the output is still written, so one gap does
   not hide what else is ready. The entry is left out or written as far as
   the target can, and its mark says why. SQL is the exception. A migration
   is written once and applied in order, so one with a missing entry would
   be recorded as complete. So SQL writes no migration while it has an error
   (ADR-086). There is no warning-only mode. By the next release an omission
   only warned about is the same as a silent one.
5. One reviewed input becomes one typed output, and the input is the thing
   under review. This is the sqlc rule: the query is the spec, the function
   is derived, and nobody reviews the function. For SpecArch the YAML is the
   input and the review happens there.

## Plug-ins

An executable on PATH produces a code target that `specarch` does not build
in. It follows the pattern of `protoc-gen-*`, `git-*` and `kubectl-*`, with
protoc's protocol. The plug-in never touches the disk. For each
implementation file that names the target, the executable is
`specarch-gen-<target>-<stack>` when there is one, and
`specarch-gen-<target>` otherwise. The stack is first the target's framework
in lower case (`specarch-gen-ui-swiftui`). The framework is given under the
target or is the platform's default. Then it is the file's language in lower
case (`specarch-gen-tests-go`, `specarch-gen-ui-typescript`). One target can
then have a plug-in per framework, one per language and one for every stack.
Files that find the same plug-in and name the same output folder run it
together. Each run writes into the folder its files name. So two front ends
of one stack are two implementation files, each with its own output.
`specarch` validates the specification. Without `--out`, it passes over one
whose implementation files name no output folder for the target (an
`output_folder` warning, as for a document). It refuses while a must or
should question blocks a section the target reads. The implementation file
names those under `targets.<target>.reads`, or every section when it names
none. It refuses without an approval record of the files as they are.
`--unapproved` lets it through both, and the output is a draft
(`docs/refinement.md`). It then runs the plug-in once per specification, and
writes on its standard input one JSON object:

| Key | Holds |
|---|---|
| `specarch` | the meta-model version |
| `target` | the target name |
| `root` | the root file's path |
| `specification` | the merged, validated specification as plain values |
| `implementations` | one object per implementation file: `file`, `content` (the file as plain values), `settings` (the target's settings from it, when any), and `idioms`: each idiom the file uses, with its `name`, `version`, how it applies (`as`: shipped, overridden, project or excluded), the `content` of the idiom that applies and the project's `override`, so a plug-in renders through an override without reading the disk |
| `existing` | the text files already in the output folder, each a `path` in it and its `content`, so a plug-in that adds files knows what is there |
| `output` | the folder the files are for |
| `draft` | the notice every file of a draft carries, from "Draft:" to "this file is not the approved output", naming the questions that block what the target reads and the approval's state; empty for the approved output |
| `problems` | the specification's warnings and open questions in the order of its problems file, each with its `id`, `severity`, `rule`, `message`, the `pointer` into the merged specification it is marked at (empty for one outside it) and, for a question, what it `blocks`, so the output marks each one at its entry (`docs/diagnostics.md`, section 5); on a second run also the plug-in's own diagnostics, with `target: true` |
| `apiDialect` | `dxlib` when an implementation file's openapi target serves the API in the dxlib dialect, left out for the standard one, so a client target calls the operations as the service serves them although the service's file is not among its own |
| `apiEnvelopes` | the `settings.envelopes` of that openapi target, the dxlib type each handshake is served in (ADR-163), left out when it has none, so a target that writes the service's hooks serves the types the document names |
| `check` | true when the run is `--check`, which writes nothing, so a plug-in that refuses to write over a file built by hand answers its files for the comparison |
| `dependencies` | for openapi, sql, seed, go-dxlib and ui, the specifications of the run the specification's dependencies name, keyed by the dependency: the module's `specification` and `version`, its `content` as plain values, the `apiDialect` it is served in and the `idioms` of the implementation file that serves its API (the shipped ones when it has none), and the module's own `dependencies` that name a specification, by their key there, each with its `specification` and `version`; left out when the run gives none (Generating across the estate, below) |
| `modules` | for the same targets, the specifications of the run a dependency reaches through its own dependencies, at any depth, that the specification's dependencies do not name, by their `info.name`: `specification`, `version`, `content` and `dependencies` (ADR-185) |

The plug-in answers on its standard output with one JSON object and exits 0.
`files` has a `path` relative to the output folder and its `content` for
each. A file that is one object literal of data has
`comparison: "object-literal"`. A file that is not text, such as a workbook,
has `encoding: "base64"` with its bytes in base64 as content. `--check`
compares it byte for byte. `diagnostics` each have the validator's fields:
`file`, `line`, `severity`, `path`, `rule` and `message`. `specarch` prints
the diagnostics, refuses a path outside the output folder, and writes or
compares the files itself. So `--check` and rule 1 hold for every plug-in
without each implementing them. When a plug-in answers with diagnostics,
`specarch` gives each its place and id as validate does. It runs the plug-in
once more with them among the problems, so its files mark them too. That
run's answer is written, and an error makes the run exit 1 (rule 4). A
plug-in that exits with another status, or answers with anything else, fails
the run with status 2; its standard error is passed through. The request and
answer structs are in `cmd/specarch/generate.go`.

`--check` compares a generated file, one with the line that starts the
generated header, byte for byte. Someone built by hand a file with no such
line. It matches when it equals the output without its header, draft notice
and problem marks. The match is named on a line of its own rather than
counted. A differing file marked `comparison: "object-literal"` is read on
both sides in the subset of TypeScript that is also JSON5. The values are
compared. Each differing value is printed below the file's line by its path
in the literal, such as
`columns[1].sortable: true on disk; generate writes false`. A file on disk
outside that subset (an identifier, a function, a template string) is not
comparable. It is named with its line and counts as differing (ADR-093). So
a project points `--out` at its folder of pages built by hand and reads,
page by page, where they and the specification disagree.

Every shipped plug-in marks the problems by one rule, `internal/mark`. A
warning goes at the deepest entry its output shows that holds the warning's
pointer, a question at each entry it blocks. A question that blocks a whole
section goes under the header. A target's own problem that no entry holds,
such as one about its settings, marks the output as a whole. A problem at an
entry the output leaves out is in the problems file only. Each writes the
draft notice under its header, in every file.

### Generating across the estate

Another module's element may type a field. A list page or a picker may read
another module's list. Both go through a dependency, as
`<dependency>#/<pointer>` (`docs/estate.md`, ADR-112). `generate` writes
them when the run gives that module's specification (ADR-184). Give it in
the folders named, through an estate named as a folder or a file, or with
`--estate <file>`. The file's modules are read and checked with the estate,
while only the named folders are generated:

    specarch generate openapi --estate specarch-estate.yaml loans/spec

Without it, a reference is refused before the plug-in runs, as `reference`
at the entry, with nothing written. The other targets (sqlc, tests, scripts)
refuse it whatever the run gives. The shipped plug-ins read the request's
`dependencies` through `internal/xref`. Each element that types a field is
imported into the specification the plug-in writes. It keeps the element's
own name and marks it `x-specarch-ref` with the module and pointer. A schema
comes as a schema, an entity as a schema of its properties and required
fields, and an enum as an enum. What each names there comes in turn, so each
target writes it as one of its own. A reference inside an imported element
resolves through the dependencies of the module it came from. It reads them
from `modules` when the specification does not name that module itself. So a
specification declares only the modules it names. A module the run does not
give is an error at the entry that led to it. The error names the module
chain and the dependency that names the module (ADR-185):

- `openapi` writes it inline where the field is, with the field's own
  keywords over the element's, and no component. The dxlib dialect's reader
  takes a `$ref` into the components only, so it writes it as a marked
  component.
- `sql` writes the columns and checks of the schema or entity, and the
  enum's check, as for its own. `seed` draws the rows of those columns as
  for its own.
- `go-dxlib` writes a value object of it, commented with the module and
  the pointer.
- `ui` draws the field as one holding a value. It writes a list page or
  picker over another module's list with that module's entity, wire names
  and paging names. Those follow the paginated-list idiom of the file that
  serves its API. On Next.js the screens call the list under the server
  routes after the module's name, `/api/customer-registry/customers`. That
  route forwards it with the session's token to the address the environment
  variable `settings.server.services.<dependency>` names. The services'
  settings sit beside the service's in `server/settings.ts`. In plain
  JavaScript the screens call it at `settings.services.<dependency>`. It is
  a URL or a path of their own origin starting with `/`, such as a reverse
  proxy's. SwiftUI calls the one service the app is given, so a call to
  another module is an error.

These are errors at the entry naming the module and pointer, and the rest is
written with them marked. One is a value typed by another module's view, or
an element whose name the specification already gives in a section written
under one name. Others are a schema that holds itself through the other
module and a call to another module in the dxlib dialect (either side). The
last are a call with no address in the settings and a local path under a
module's route. Each module's outputs follow the modules it reads, so a
module is generated again after one it reads changes.

### Owned elements

A plug-in that builds code or data leaves out every element another
stakeholder owns. That is one whose mapping in an implementation file of the
request names a stakeholder under `ownedBy`, and everything under its
pointer (`docs/conventions.md`, ADR-046). It still writes what refers to an
owned element, such as a foreign key to an owned table. The shipped plug-ins
read the marks through `internal/ownership`. A plug-in that writes tests
keeps owned elements, since a test checks the running system rather than
building it.

## Markdown technical specification

`specarch document techspec` writes `techspec.md` for a specification. It
has the arc42 chapters of `docs/conventions.md`, each only when the
specification has something for it, with the generated Mermaid diagrams and
tables. Chapter 2 comes from the constraints and assumptions. Chapter 6
gives each operation its parameters, the path's and its own. It says where
each goes, its type, whether it is required, its limits and its description.
It gives its request body field by field, a nested field written as
`label.text` and a list item's field as `books[].isbn`. It gives each
response with its status, meaning and body, a body declared in place listed
field by field. A referenced entity, view or schema links to its heading, an
enum to the enums table. Of two headings with one name, the later one's
anchor ends in `-1`, as GitHub numbers it. An operation that takes no
parameters, request body or response says so in a sentence. It names the
open questions that block what it leaves out, on the operation or its path.
It writes each below in full with who decides it. That sentence also names a
question that blocks the whole operation or its whole path. When the
operation declares everything, it is written after its responses. Chapter 7
comes from the deployment and commissioning stages and then from each
implementation file. That is its stack, libraries, layout, mappings,
bindings, targets, tasks, testing, deployments and implementation decisions.
Chapter 12 comes from the glossary. Chapter 13 comes from the needs and
requirements with the traceability matrix of what satisfies and verifies
each requirement.

## The other documents

`specarch document requirements` writes `requirements.md`. It has purpose
and scope, the stakeholders and the needs with the requirements that refine
them. Each requirement has its attributes and acceptance criteria. Then come
the constraints, assumptions and glossary. `testplan` writes `testplan.md`.
It has the count of golden and red tests, the levels and how each
implementation's suites run them. It has every design test as a test case
under its subject. `traceability` writes `traceability.md`: needs to
requirements, requirements to what satisfies and verifies them, and the
gaps. `deployment` writes `deployment.md`. It has the environments and the
path a release takes, with who runs each once any environment says so. It
has the settings and each installation of each implementation with its
servers. It says how each is built and installed, what its hosts must
provide and its setting values, a secret only named. Then come release,
rollback, backup, restore, the handover and migrations. `commissioning`
writes `commissioning.md`: the checks by environment in the order a release
reaches them, a Result column for every step, and the sign-off sheet.
`handover` writes `handover.md` for the engineers of a customer who runs an
environment, who know nothing of SpecArch. It says what they receive, the
responsibilities and how each implementation builds a release with its
toolchain, base images and dependency licences. It says what the hosts must
provide, every setting, the migrations in order and how to install and roll
back a release. It covers backup and restore, what is watched, the checks
after installing, the acceptance tests and the sign-off sheet. A
specification with no handover is passed over with a warning (ADR-129).
`questions` writes `questions.md`. It has the open questions by stage with
what each blocks and who decides. It has a table of the outputs, each ready,
a draft or waiting. `specarch gaps` prints the same text and exits 1 while a
must or should question is open. `comparison` writes `comparison.md`: the
old documents against the refined specification (ADR-157). It derives it
from origin, citations and decisions. It shows what was kept from each
source by clause, clarified, added or corrected, and which outline clauses
no element cites. `manual` writes `manual.md` for the people who use the
system (ADR-160, ADR-165). It says who opens which page, the menus and each
flow as numbered steps. It gives each page's fields, actions and what to do
when it refuses. It gives each command's usage line from `info.program`, its
arguments, options, files, output and exit statuses, each with its remedy.
`operations` writes `operations.md` for the people who run it, with what a
person does with an item a job keeps apart (ADR-160, ADR-166).

`html` writes `index.html`, the whole specification as one page (ADR-088,
ADR-276). It opens from the disk and makes no request. Its styles, script
and diagrams are inside it, and a Content-Security-Policy allows nothing
else. It has a tab for each book that the `books` target writes for the
specification, with the text and the drawings of that book. A book with no
data has no tab. The tab Others comes last. It names each book that is not
written, with its reason. It holds each value of
the specification that no book shows, with its pointer, its file and its
line. A value of an implementation file stands there under the name of its
file. It holds the problems in the order of the problems file, each with a
link to its entry. It holds each workflow as `generate bpmn` draws it, and
each page's screen as `generate ui` writes it in plain JavaScript, without
its scripts. The Markdown and SVG files of the project's folder `page/` come
there too. Every element has an id that is its pointer in the URI fragment
form of RFC 6901. So `index.html#/entities/Loan` opens the tab and the line
of the entity, and a tester names what a remark is about by that pointer. A
search finds text in every tab. The colours follow the system's light or
dark setting, with a choice on the page. The diagrams and screens are made in
memory with the plug-ins' own logic. Python 3.9 or later draws the page, so
this target needs `python3` on PATH, and no other target does. `--open`
serves the page on this machine, where a person validates and ticks. The
README describes both modes, `--template` and the check in Chrome.

In every document, an element's `why` is a paragraph that starts with
**Insight:** and each citation one that starts with **Note:**. They go under
the element's heading, or after the table when the element is a row,
labelled with the row's name. Before them, an element that says how it is
known gets one line, **Origin:**. An element an open question blocks gets
one paragraph per question, **Open question Q-12 (must, decision):**. A
document whose sections a must or should question blocks starts with a
**Draft:** notice under its summary. A document that cites sources ends with
a table of them.

The techspec target also rewrites the generated diagrams and tables between
the markers of the hand-written `specarch.md` beside the root file. It
leaves every other line alone. A document with no markers gets nothing. A
marker for an object that does not exist is an error, not an empty block, so
a deleted entity cannot leave a stale diagram.

## OpenAPI document and the server interface

`specarch-gen-openapi` writes `openapi.yaml`, an OpenAPI 3.1 document, field
for field, since the keywords are OpenAPI's own; this is the standard
dialect. An entity or an enum is a schema under `components`, and an audited
entity's schema carries its four audit fields as read-only. SpecArch's own
field and operation keywords become `x-specarch-` extensions: `permission`,
`limits`, `emits`, `satisfies`, `precision`, `scale`, `sensitivity`,
`atRest` and `lookup`. The rationale and the test hints are left out.
Permissions become the security scheme the target's settings name under
`securityScheme` (its `name` and the OpenAPI scheme object). Every operation
that is not public requires it, plus the `x-specarch-permission` extension.
Without the setting the document has no scheme. A specification that
declares tokens gives the schemes itself (ADR-097, ADR-111). Each accepted
access token gives a bearer scheme of its name, with `bearerFormat: JWT` for
a JWT. A transaction token gives an `apiKey` scheme in the `Txn-Token`
header. Each operation's security requirement names the token it accepts.
The target's `securityScheme` setting is then not used, and a warning says
so. An operation's `callers` go into `x-specarch-callers`. A response that
names a problem type answers `application/problem+json` with RFC 9457's
problem schema and names the type in `x-specarch-problem`; the catalogue is
`x-specarch-problems`. A list takes the names of the applicable
paginated-list idiom. These are query parameters on a GET, properties of an
inline request body on another method, and the answer wrapped in the idiom's
envelope. The implementation file's http binding may say under `listRoutes`
that every list is served two ways. Then each list served by GET gains its
POST twin at its path with `postSegment` added, named after it with `Post`.
The list's parameters are in the body (ADR-121). The dxlib dialect serves
every operation as one POST, so it refuses the setting. A view is a
read-only schema of its own, marked `x-specarch-view` with its entity. It
has that entity's fields and the ones the view adds, each added one
read-only. A path has the type of the field it ends in. Null is allowed when
a relation on the way may have no record or the field is not required. A
count is a 64-bit integer of at least 0. A list over a view filters and
sorts by the view's fields. When the specification says
`info.wireNames: snake_case`, every property name the document writes goes
on the wire in snake_case (`loanedOn` is `loaned_on`). That covers entity,
view and inline object names, required lists, audit fields, filter and sort
fields, and paging parameters and envelope fields. A parameter keeps the
name the specification gives it (ADR-062).

With `dialect: dxlib` on the target, the document is the one dxlib's OpenAPI
reader binds. Every operation is a POST at `/<operationId>` with all its
parameters in one JSON body. This is dxlib's own command convention, since
dxlib routes by the URI alone. A field carries its dxlib type in
`x-dxlib-type` and keeps only the constraints dxlib's validator applies. The
others are a `maxLength`, a `pattern`, a `maximum` or a format dxlib does
not know. `x-specarch-unenforced` lists them on the field, for the go-dxlib
handler to check. A field that may be null takes dxlib's nullable type where
its base has one and is not required. A warning says so where the design
requires it, because dxlib reads a null and a left-out parameter as one
case, not given. A map of plain text is dxlib's `map-string-string`. Any
other map, or an object of any members, is `json-passthrough`, whose values
the go-dxlib handler decodes (ADR-125). A map's `additionalProperties` is
written as the design has it, its keys never wire-named. Permissions are
`x-dxlib-privileges` and no security scheme is written. A refusal is dxlib's
error body named by its problem type. A list uses the dxlib names and
envelope of the paginated-list idiom. The operation's transport is
`x-dxlib-endpoint-type` (ADR-145, ADR-146). An operation in the envelope of
a handshake of dxlib's primitives (x25519, ed25519, aes-256-cbc) is
`EndPointTypeHTTPEndToEndEncryptionV2`. It is
`EndPointTypeHTTPDownloadStreamV2` when it also streams a download. A
handshake of other primitives is an error at the operation, since no type of
dxlib's carries it. The openapi target's `settings.envelopes` may serve a
handshake in dxlib's persistent-session types instead, `{<handshake>: v3}`
or `v4` (ADR-163). Its operations are then
`EndPointTypeHTTPEndToEndEncryptionV3` or `V4`. A download stream under it
is an error at the operation, since dxlib's one enveloped download type is
the pre-key one. A setting that names no handshake or another type is an
error at the implementation file. An upload stream is
`EndPointTypeHTTPUploadStream` with a required `application/octet-stream`
body of a binary string. dxlib hands a handler an upload's body unread only
as that type. A design that names another binary media type gets
octet-stream and a warning at the operation. The go-dxlib client sends the
design's type, which dxlib accepts, since it does not read an upload
stream's Content-Type. An upload's parameters are `stream.parameters` with
the path's and the query's folded in. They are written as
`x-dxlib-parameters`, the object dxlib reads from the X-Var header beside an
upload's body (ADR-162). A download stream is
`EndPointTypeHTTPDownloadStream`. Its success response is described and
carries no content, since dxlib's reader takes a response's content only as
a JSON object. Every other operation is `EndPointTypeHTTPJSON`. The standard
dialect writes a handshake as `x-specarch-handshake` and a stream as
`x-specarch-stream`. Two limits are dxlib's to lift: its validator does not
apply JSON Schema's bounds, and its routes carry no method.

## Go for dxlib

`specarch-gen-go-dxlib` writes `specarch_dxlib.go` for the `go-dxlib`
target. The package is the one its `package` setting names (`service` when
none). The database is the one its `databaseNameId` setting names, which it
needs. The file holds a dxlib table per entity, with the search, order and
filter fields its lists allow. It is a DXTable when the entity is audited or
softly deleted and a DXRawTable otherwise. When an entity is listed through
a view, the table pages through that view as its list view, named as
`specarch-gen-sql` names it. dxlib then reads the table by key and counts
through the view too. This works because a view carries every field of its
entity. An entity listed through two views, or both directly and through a
view, is refused. The file also holds `Register`, which binds each handler
to its `operationId`, and a request struct and handler per operation. The
struct has a `Has` flag per field, read through dxlib's typed getters. A
field takes its design default when the value is not given. dxlib reads a
null and a left-out parameter alike, so `Has` is false for both. The handler
checks every constraint the dxlib dialect lists as unenforced. A list checks
the page size and runs the table's paging list. A create inserts the given
fields with a new identifier and the audit fields and answers the stored row
with 201. A read by identifier answers the row or the entity's not-found
refusal. Any other operation calls `body<Operation>`. Each job that repeats
at an interval becomes a task in `RegisterTasks` calling `job<Name>`. The
service writes both, and the compiler names what is missing. The sign-in
callback is such an operation. Its body exchanges the code, checks the
identity token and starts the session, as the service does it (ADR-182). The
generated tests call it as any other. Permissions, roles and the menu are
`Privileges`, `Roles` and `MenuItems`, data for the service to seed, with
`public` left out. Under `info.roleNames: upper_snake` a role's name id is
its wire form, `DESK_SUPERVISOR` for `desk-supervisor` (ADR-099). A role's
privileges are the ones it grants followed by the ones those imply, since
the check reads each by name (ADR-100). Wire names are snake_case, as in the
dxlib dialect, because dxlib's standard operations take a parameter's name
as its column's.

A parameter that holds a value object is read into a Go struct named after
its schema. A list of them is read into a slice of it. Each part is a
pointer, nil when not given, so the check refuses a value without a required
part, as dxlib refuses a missing parameter. A create writes a value kept in
columns into each part's column, named as `specarch-gen-sql` names it. It
writes a value kept as JSON as its text. A create or a read answers the
stored row in the interface's shape: columns gathered back and JSON read.
dxlib's paging list answers rows as stored, so a list of an entity holding a
value is warned about.

A map of text is read with dxlib's `GetParameterValueAsMapStringString` into
`map[string]string`. Any other typed map is read as JSON and decoded into
`map[string]T`, a pointer for a value that may be null. So a value of
another type is refused with 422 as a value object's is. A map of any value
stays dxlib's JSON (ADR-125). The limits of a map's values are not checked,
as a list's items' are not.

A handshake of dxlib's primitives (ADR-145) is served whole. `Register` sets
the two hooks dxlib calls for every endpoint of the envelope's types,
`openPreKeyEnvelope` and `sealPreKeyEnvelope`, over dxlib's datablock. The
operation the handshake names under `establishedBy` gets its body written.
It reads the client's keys as `a0`, `a1` and `a2` and makes the service's
Ed25519 and two X25519 pairs. It derives the two shared keys, stores the
handshake under a fresh index with the declared lifetime and answers `i`,
`b0`, `b1` and `b2`. An exchange that declares other fields is an error,
since the client and hooks assume dxlib_module's. The handshakes live in
`PreKeys`, a `PreKeyStore` the service replaces with one its instances
share; the in-memory store is written beside it. A handshake past its
lifetime or its declared `uses` is refused when its envelope is opened.
dxlib answers that as the plain 422 that tells the client to establish a new
one. Two handshakes of dxlib's primitives are refused, since dxlib sets one
pair of hooks. A handshake served as v3 or v4 sets `OnE2EEV3Unpack` and
`OnE2EEV3Pack`, or the V4 pair, instead. The hooks read `{i, d}` from the
body and open it as the pre-key hook does. They keep the keys the answer
needs in the state dxlib passes between them and seal the answer as `{d}`.
So the bytes and the client are the pre-key envelope's. dxlib refuses a used
or expired handshake with `REFRESH_SESSION` in place of `REFRESH_PREKEY`.
The round trip runs the vault in all three types. The handler of an
operation in the envelope is the same as any other's. dxlib opens the
envelope before the parameters are read and seals what the handler answers.

A stream (ADR-146) changes the handler's body call. An upload's body takes
the request body as a reader,
`body<Operation>(aepr, r, UploadStream(aepr, limit))`. `UploadStream` holds
it to `limits.maxRequestBytes`, since dxlib caps a streamed upload only by
its declared Content-Length and a chunked upload declares none. An upload's
parameters are read into the request struct as a body's are, from the values
dxlib fills from X-Var. A download's body streams the file through
`SendStream`, with the design's status, media type and
`limits.maxResponseBytes`, written as constants beside the handler. It sends
the headers, the status, then the bytes, as dxlib's own sender does. A file
above the limit is refused before a byte is sent. A failed copy abandons the
response, so a client never keeps a short file whole.

A second file, `specarch_dxlib_client.go`, is the client. It has `NewClient`
on a base URL, and a method per operation that calls it as the dialect
serves it, a POST at `/<operationId>`. `Handshake` performs the exchange and
holds the keys. An operation in the envelope is sealed and opened as the
hooks do, the status and answer being the inside ones. A plain refusal
(dxlib's `REFRESH_PREKEY`, or `REFRESH_SESSION` under V3 and V4) is answered
as it came, for the caller to call `Handshake` again. An upload streams from
a reader with its size as the design's media type, its parameters sent as
one JSON object in X-Var. A download streams into a writer and answers a
refusal's JSON instead of the file. The round-trip test of this repository
generates the vault fixture and binds the service to a dxlib API through the
document the dialect writes. It drives the client through the handshake, an
encrypted call and a refused second envelope. It drives a 40 MiB upload with
its parameters and download, hashed on both sides. It drives an upload
refused without a required parameter and an encrypted request answered with
a stream. It runs when `SPECARCH_DXLIB` names a dxlib checkout. It also
drives the TypeScript screens' `transport.ts` on Node when `node` is on
PATH. Its extract leg reads the same vault written by hand on dxlib
(`spec/tests/extract-go-dxlib-vault`) with `extract go`. It takes the tree
with each of its questions answered by a decision record
(`spec/tests/generate-go-dxlib-extracted-vault`). Every question is answered
and none left open, which the test checks against the extracted tree. It
runs the same round trip on the generated service and client. So code read
into a specification regenerates to code that behaves the same.

The handlers apply a role's `rows` rule themselves (ADR-180). That is a rule
written (ADR-095) or derived from the `tenant` scope (ADR-179). The
service's connection owns the tables, which row security does not bind, so
the policies `specarch-gen-sql` writes do not limit it. The file declares
`Caller`. It has `HasRole(nameId string) bool`, the role's name id as
`Roles` names it. It has a method per caller property, named and typed after
it, a pointer for a nullable one. The service writes
`callerOf(aepr *api.DXAPIEndPointRequest) (Caller, error)` beside the file
from its session, and the compiler names it when it is missing. Per entity
with a rule, `rows<Entity>(Caller)` answers the condition the rows a caller
reaches meet, and its parameters. It joins the rules of the roles the caller
holds with `OR`. It gives no condition when a role the caller holds has no
rule over the entity. It gives `1 = 0` when the caller holds none of the
roles. So a caller with several roles reaches the union, as the policies
give it. A rule is written in SQL every engine dxlib serves reads. Fields
are their columns. `==` and `!=` are `=` and `<>`, and the orderings stay as
they are. A comparison with `null` is `IS NULL` or `IS NOT NULL`. `&&`, `||`
and `!` are `AND`, `OR` and `NOT`. A boolean field alone is the field equal
to true. Every caller property and literal is a bound parameter
(`:caller_<property in snake case>`, `:rows_<entity>_<n>`), never text in
the SQL. A null property is a NULL parameter, so a comparison with it holds
for no row: the fail-closed answer.

The list adds the condition to the builder it pages with
(`DoRequestSearchPagingList`). A DXTable also leaves out deleted rows unless
`is_include_deleted` is given, as dxlib's own list does. The read by key
selects the row by its key and the condition (`SelectOneWithBuilder`; a
DXTable's deleted rows left out). So a record outside the rows answers the
entity's not found, as if no record had that key. The create inserts in a
transaction and selects the new row by its key and the condition. When it is
not found it rolls back and answers 403 with `<ENTITY>_OUTSIDE_ROWS`. That
is the `WITH CHECK` side, with the rule read by the engine over the stored
row. A rule outside that subset (arithmetic, a function, a comparison with
no column on either side) leaves its entity's handlers unfiltered. Every
rule over the entity is then a warning with the reason. Any other operation
over an entity with a rule is a warning per rule of a role that holds its
permission. The entity is found as `specarch derive` finds it for the rows
cases. It is the answer's, request body's, guard's or list's, or the one a
path parameter is the key of. The warning names the role and rule, and names
`rows<Entity>` for the body when the entity's rules are applied. So is every
job acting as a role on an entity it reads or writes. A system that is not
isolated says so at the entry. The round trip's tenant leg
(`spec/tests/generate-go-dxlib-rows`) applies the migration
`specarch-gen-sql` writes, policies included, to a PostgreSQL database named
by `SPECARCH_POSTGRES`. It stores two organisations' loans and drives the
generated client as each staff and as a member. It drives it as a member
whose `memberId` is null and as a caller holding no role. Each lists and
reads only its rows, and a loan of the other tenant is not found. A create
for it is refused with no row stored.

The file holds no data model besides those structs, since `specarch-gen-sql`
writes the schema.

A design with `routes` (ADR-216) adds a `Routes` type and `RegisterRoutes`
(`spec/tests/generate-go-dxlib-routes`). `Routes` has one field per route,
named after it, that the service fills with what only it has. That is the
function that builds the application's document from the nonce, the file
system of a files route and the health route's check. It also has `Allowed`,
which says whether the request's caller holds a permission. `RegisterRoutes`
mounts each route on the API's mux with dxlib's `RegisterRawHandler`,
outside the operation pipeline: GET and HEAD alone, 405 with `Allow`
otherwise. When `Allowed` refuses, it answers 401 with the reason for a
caller not signed in or expired. It does so for every refusal on a
`signedIn` route. `Allowed` says that by returning or wrapping
`ErrNotSignedIn`. It answers 403 with the reason otherwise. These are the
statuses the validator says the route answers. It answers 500 naming the nil
field when the service left one unset. It serves the application's document
with a 128-bit random nonce in the policy header and handed to the document.
It sets `Content-Type: text/html` and the route's `Cache-Control`. Files are
served through `http.FileServer` under the prefix, a folder answered 404
rather than listed. The health check answers 200 with `healthy` or 503 with
the error's text, never stored. Scheduled and consuming jobs, and the
seeding stay the service's, and the generator warns where a design asks for
them.

## Server code on other stacks

For a stack without a SpecArch generator, a standard OpenAPI code generator
turns the document into a typed server interface with request and response
types. Hand-written handlers implement that interface. The compiler then
refuses a handler whose signature does not match the spec. Use the
generator's strict mode where it has one. Decoding the request and typing
the response move into generated code, so a handler cannot return a status
or body the spec does not list.

The contract is fixed before either side is built. You may answer an
operation with 501 Not Implemented while its contract is final. The client
is built against the contract in the meantime, and the route-table gate sees
the stub as a served route. A list of stubs is a report, not a failure.

Where services talk through an interface definition language such as
protobuf, the same rule applies. The interface file is the contract,
reviewed and fixed first, and the rest is derived. An emitter for such a
format is generator 5 on the roadmap, written when a real project needs it.

## SQL migrations

`specarch-gen-sql` writes the migrations in the `sql` target's dialect:
PostgreSQL, SQL Server, Oracle or MariaDB. Each column goes through the
type-rendering idiom's rows for that dialect (`docs/idioms.md`). The first
row that matches the field gives its type, and the row's check becomes a
check constraint. Names follow `docs/conventions.md`. The audit, soft-delete
and encrypted-column idioms give their columns. An encrypted field looked up
by hash gains the hash column its keys use. A key or unique text column
needs a `maxLength` of at most 255. A field's `generatedDefault` is the
expression the idiom's `defaults` part names for the dialect. A dialect with
none for it is refused at the field, as Oracle is for `identifier` until an
override names one. Each plain index the entity's mapping lists under
`indexes` is a `CREATE INDEX` after its table. An index holds no data, so
the next migration creates an added index and drops a removed one in its
expand file. The first migration is `0001_expand.sql`, with `snapshot.yaml`
beside it. A run on an unchanged schema writes only the snapshot again, so
`generate --check` passes until the schema changes. A change is written as
the next `NNNN_expand.sql`. What can lose data is the next
`NNNN_contract.sql`, which the `sql` target's settings must allow with
`destructive: true`. A change the differ cannot tell from a rewrite is
refused with what to do by hand. Examples are a new type, key, default or
generated default, and a new required column without either.

A field that is encrypted at rest follows the same rule. When it becomes
required, the contract file makes its column `NOT NULL`, and also the hash
column of a field looked up by hash. When it becomes optional, the expand file
lets both hold NULL. On SQL Server, a warning at the field names each unique
constraint that reads the hash column. SQL Server refuses `NOT NULL` there while
one of them stands. So drop them before the contract file runs, and add them
again after it. A migration folder of an older generator can have no step for
such a change, though its `snapshot.yaml` says that the field is required. No
later migration looks for it. So compare the columns of the encrypted fields
with the design, and write the missing step in a migration of your own.

The check of an enum of plain strings accepts only the values as the design
writes them, so another case and a trailing space are refused on each dialect.
PostgreSQL and Oracle compare so with a plain `IN`. MariaDB and SQL Server
compare under a binary collation, because their usual collations ignore
case. SQL Server pads trailing spaces in `IN` under every collation, so its
check also refuses a value that ends in a space. The column is as wide as
the longest value of the enum. A space after that value does not fit.
PostgreSQL, MariaDB and SQL Server cut the space and store the value of the
enum. Oracle refuses the row. A string field that becomes an enum gets its
check in the contract file, because the version that runs can still write
another value. That step fails while a row holds one.

A list of enum values has no check of its words on any dialect, so the code
that writes the list checks each of them. On PostgreSQL such a list is an
array, `VARCHAR(8)[]`, and each item is as wide as the longest value. When the
enum gets a longer value, the next expand file makes the column wider. When the
enum loses its longest value, the contract file makes it narrower. An enum that
is encrypted at rest has no check either, since the column holds the
ciphertext, and a warning at the field says so.

On MariaDB and SQL Server, `snapshot.yaml` records the check of an enum
column under `enumCheck`. A snapshot without it has the plain `IN`. A check
that differs from the recorded one, and is not the plain `IN`, is written in a
contract migration, with a warning at the field. That step fails while a row
holds a value that the new check refuses. When the same run adds a value, the
expand file writes the old check again over the old and the new values, so the
column accepts the new value before the contract file runs. An override that
keeps the plain `IN` gets no step, and a later run without the override writes
it. A snapshot without the record, in a project whose override gives the
types, gets no step, and a warning says so.

An enum of integers, numbers or booleans, or of strings with a format such as
`date` or `uuid`, has a check of its values too (ADR-268). Each value is a
literal of the column's type, `opens_on IN (DATE '2026-12-31')`, so an equal
value in another writing passes: an instant with another offset, or `1.50`
for `1.5`. A column that holds text compares the text:

| Type | Text on | The value the column takes |
|---|---|---|
| duration | MariaDB, SQL Server | as the design writes it, so `P1DT12H` is not `PT36H` |
| date-time | MariaDB | in UTC with nine digits of a second, `2026-01-01T02:00:00.000000000Z` |
| uuid | MariaDB, Oracle | in lower case |

The default of the field and its values in `seed.sql` are the same literals.
On Oracle and MariaDB, the default of a date-time without an enum is a literal
of its column too (ADR-270): `TIMESTAMP '2026-07-01 00:00:00 +00:00'` on
Oracle, and the text with nine digits on MariaDB. A default that is not a
date-time with its offset is an error at the field there.

On Oracle, the default of a date, a time and base64 is a literal of its column
too, with an enum or without one (ADR-273):

| Format | Default on Oracle |
|---|---|
| `date` | `DATE '2026-07-01'` |
| `time` | `INTERVAL '0 09:00:00' DAY TO SECOND` |
| `byte` | `HEXTORAW('0102')`, and `EMPTY_BLOB()` for no bytes |

A default that is not of its format is an error at the field. So are three
defaults that Oracle cannot take: a time that it rounds to 24:00:00, such as
`23:59:59.5`, base64 of more than 2000 bytes, and no bytes in a `RAW` column of
an override. Oracle rounds each other time to the digits of a second of its
column, so `09:00:00.5` becomes `09:00:01` in a column of whole seconds.

An enum value that is not of the field's type, such as `2026-02-30` for a
date, is an error. `specarch validate` reports it at the value, with the rule
`enum_value`, so `generate` stops before it writes a file.

The migration has no check, and a warning at the field says why, where the
database cannot hold one. The code that writes the field then checks each
value:

- a `byte` field on Oracle, since a check there cannot compare a BLOB
- a `binary` field, since the design does not say how its value is written
- a duration in months or years where the column is an interval, and on Oracle
  one of 100 days or more, or with a fraction of a second
- a time, an instant or a PostgreSQL interval with more digits of a second than
  the column holds, since the engine rounds the value. The type of the column
  says the number, as `TIME(3)` does, and PostgreSQL holds six at most. A type
  without it holds six digits on PostgreSQL and Oracle, seven on SQL Server,
  and none in a `TIME` on MariaDB. The column of a time on Oracle is
  `INTERVAL DAY(0) TO SECOND(0)`, so it holds none. An instant on MariaDB is
  text with nine digits
- a field that is encrypted at rest, since the column holds the ciphertext
- a number in single precision, which only an override gives, such as `REAL`
- a column type of an override that this version writes no literal for

`snapshot.yaml` records these checks under `valueChecks`. A field without a
record gets its check in a contract migration, with a warning when it had the
enum before. That step fails while a row holds a value outside the list. On
MariaDB, a row that took the default of an older migration can hold an
instant without the nine digits, and the check refuses it too. A value that is
added is an expand step, and one that is removed is a contract step.

`snapshot.yaml` records `instantDefaults: true` when a date-time has such a
default on Oracle or MariaDB, unless a check under `valueChecks` holds the
default already. With a snapshot that does not record it, the next expand file
sets the default again, with a warning at the field. A person corrects the rows
that took the older default. On Oracle, `literalDefaults: true` does the same
for the default of a date, a time and base64.

SQL Server reads a text without the `N` prefix through the code page of the
database, which changes a letter that the code page does not have. So text
with a letter outside ASCII is written as `N'Ω'`, in a migration and in
`seed.sql` (ADR-267). Text with ASCII letters only stays `'open'`. A filtered
index refuses an `N` text beside a `VARCHAR` column, and every code page has
the ASCII letters. `snapshot.yaml` records `unicodeText: true` when an entity
holds such text, also where an expression writes the letter as an escape. With
a snapshot that does not record it, the next migration writes each enum check,
check constraint and filtered index with such text again. This is a step of
the contract file, with a warning at the entry. The step fails while a row holds a value that the new text refuses. A default gets
a warning only: the server gave it a name of its own, so a person sets it
again in a migration written by hand.

MariaDB reads a backslash in a text as an escape, so `'back\new'` holds a line
feed. Each backslash is therefore written twice, `'back\\new'`, in a migration
and in `seed.sql` (ADR-269). A session in the mode `NO_BACKSLASH_ESCAPES` reads
both. So a file with a backslash in a statement takes that mode out of the
session at its start, and gives the session its mode back at its end. When a
statement in between fails, the client stops and its session ends.
`snapshot.yaml` records `backslashText: true` when an entity holds such a text.
With a snapshot that does not record it, the next migration writes each enum
check and check constraint with such a text again in the contract file. It
also sets each such default again, in the expand file, or in the contract file
after the new check of an enum. Until then the column keeps the default that it
has. A warning stands at each entry.
The rows that hold the changed text stay, and a person corrects them before the
contract file runs.

On MariaDB, a migration changes the type of a column, or whether it can be
NULL, with a `MODIFY` that writes the whole column. A `MODIFY` with no `DEFAULT`
drops the default, so each one names it: `MODIFY place VARCHAR(40) DEFAULT
'desk' NULL`. The other engines keep the default of a column that changes. A
migration that an older generator wrote can hold a `MODIFY` with no `DEFAULT`.
`snapshot.yaml` does not show that, and no later migration looks for it. So
search the `MODIFY` statements of the applied migrations. Where the field has a
default, write `ALTER TABLE loan ALTER COLUMN place SET DEFAULT 'desk'` in a
migration of your own.

SQL Server counts the width of an `NVARCHAR` column in byte-pairs, and a
letter outside the basic plane, such as an emoji, is two of them. The width of
an enum column there is the number of byte-pairs of its longest value.
`snapshot.yaml` records `bytePairWidth: true` when that number is not the
number of characters. With a snapshot that does not record it, the next expand
file makes the column wider, with a warning at the field, and makes a view over
it again.

The same count applies to a text field with a `maxLength` (ADR-271). Its column
on SQL Server has two byte-pairs for each character, so a text of `maxLength`
emoji fits: `maxLength: 20` is `NVARCHAR(40)`. A text of more than 2000
characters is `NVARCHAR(MAX)`. `snapshot.yaml` records `bytePairText: true` when
there is such a column. With a snapshot that does not record it, the next expand
file makes each such column wider, with one warning. It drops the foreign keys
and the filtered indexes over the column first, and adds them again after it.

A warning at the entry says where SQL Server cannot do this:

| Where | What happens |
|---|---|
| A column that must become `NVARCHAR(MAX)`, or must leave it, and has a default or a check | The column stays, and a person changes it in a migration of their own |
| A text that gets an enum, or loses one, or leaves `NVARCHAR(MAX)`, and its column gets narrower while a key or an index reads it | An error, and a person writes the change by hand |
| A foreign key to or from the table of another stakeholder | That stakeholder drops the key or changes its column first |
| A primary key that can take more than 900 bytes, or another index that can take more than 1700 | SQL Server refuses a row whose key takes more, such as a primary key of 226 emoji |

SQL Server refuses to make a column narrower or `NOT NULL` while a unique
constraint or an index reads it (Msg 5074). So the contract file drops each of
these first, changes the column, and adds each again after the last change of
the table (ADR-275). It does so for a shorter `maxLength`, fewer digits, an enum
that loses its longest value and a field that becomes required. The expand file
does the same for a unique constraint over a field that becomes optional: SQL
Server takes one `NULL` in a unique constraint, so it becomes a unique index
with `WHERE code IS NOT NULL`. Each has the form that a first migration gives it.

While the constraint is away, the server takes a second row with the same value.
The last step then fails, so run the contract file while nothing writes to the
table.

| Where | What happens |
|---|---|
| A narrower column that a primary key or a foreign key reads | An error at the field that names the key, and a person writes the change by hand |
| The hash of an encrypted field that becomes required, in a unique constraint | A warning at the field, and a person drops the constraint and adds it again |

An older generator left the unique constraint as it was when its field became
optional. `snapshot.yaml` does not show that, and no later migration looks for
it. A later migration that drops the constraint writes `DROP INDEX`, which the
server refuses (Msg 3723). So look for a unique constraint over an optional field:

```sql
SELECT i.name, t.name, c.name
FROM sys.indexes i
JOIN sys.tables t ON t.object_id = i.object_id
JOIN sys.index_columns k ON k.object_id = i.object_id AND k.index_id = i.index_id
JOIN sys.columns c ON c.object_id = k.object_id AND c.column_id = k.column_id
WHERE i.is_unique_constraint = 1 AND c.is_nullable = 1;
```

Replace each one in a migration of your own:

```sql
ALTER TABLE part DROP CONSTRAINT part_code_once;
CREATE UNIQUE INDEX part_code_once ON part (code) WHERE code IS NOT NULL;
```

An entity with a `namespace` has its table in it, and each statement names the
table in full, as `lending.loans` (ADR-265). The names of its constraints,
indexes and policies stay without it. A view stands in the namespace of the
entity that it reads from. The first migration that needs a namespace creates
it before its first table:

| Dialect | What the migration writes |
|---|---|
| PostgreSQL | `CREATE SCHEMA IF NOT EXISTS lending;`, and nothing for `public` |
| SQL Server | `IF SCHEMA_ID('lending') IS NULL EXEC('CREATE SCHEMA lending');` |
| MariaDB | `CREATE SCHEMA IF NOT EXISTS lending;`, which makes a database |
| Oracle | a comment, with a warning: a schema is a user, and a person creates it first |

No migration drops a namespace, since another specification can have tables in
it. No migration writes a `GRANT`: a role that does not own the namespace gets
the right to use it from the deployment. A table that exists keeps its
namespace. A changed one is refused, and a person moves the table in a
migration written by hand. A mapping whose target names another schema than the
namespace is refused too. So is one that names a schema, as `table
lending.loans`, for an entity with no namespace. The names of its constraints
and indexes would hold a dot, and no engine reads such a name. Write `namespace:
lending` at the entity and `table loans` in the mapping. A migration folder
whose first file holds such a name never ran on an engine, so start a new
folder.

A migration writes a name without quotes, but for a keyword that the engine
refuses as a bare name (ADR-274). This holds for the name of a namespace, a
table, a view, a column, an index, a constraint and a database role. The name
`lending.order` becomes:

| Dialect | In a statement |
|---|---|
| PostgreSQL | `lending."order"` |
| SQL Server | `lending.[order]` |
| MariaDB | ``lending.`order` `` |
| Oracle | `lending."ORDER"` |

Each engine refuses other words. `limit` has quotes on PostgreSQL and MariaDB
only, and `user` on each dialect but MariaDB. Oracle keeps a name without quotes
in upper case, so the quoted name is in upper case too. A query that a person
writes for such a table needs the quotes. `snapshot.yaml` keeps the name of a
table, a column and an index without quotes. MariaDB refuses the name `primary`
for an index or a unique constraint in quotes too. Oracle refuses `rowid` for a
column, SQL Server `public` for a namespace, and PostgreSQL `none` for a database
role. Each is an error at the element, which needs another name.

The generator does not write an existing migration again. If the first migration
of a folder has such a name without quotes, the engine refused it. Start a new
folder, or correct that file by hand.

Each view becomes a SQL view, created after the tables and their foreign
keys. It lists its entity's columns by name and joins each relation a path
follows with a `LEFT JOIN`. So a record with no related record is still
listed. It counts a relation to many in a subquery that leaves out softly
deleted records (`COUNT_BIG` on SQL Server, whose `COUNT` is 32 bits). On
SQL Server the statement runs through `EXEC`, because `CREATE VIEW` must be
the first statement of a batch. A view's column list is fixed when created,
and PostgreSQL refuses to change the type of a column a view reads. So a
migration that changes a view, an entity it reads or an enum of a field it
reads drops that view first. It creates it again last. It does so in the
expand migration and again around a contract one. A view holds no rows, so
this never needs `destructive: true`. On MariaDB, Oracle, and SQL Server
outside a transaction, the view is missing while the migration runs. A list
through it fails until the migration ends. The validator refuses an added
field named like an audit, deleted or hash column and a path that ends in a
write-only field. It also refuses a many-to-many count whose join entity has
more than one relation to either side.

Every name of a table, its columns, constraints, indexes and foreign keys
must fit the dialect. The limit is 63 bytes on PostgreSQL, which cuts a
longer name silently, so two long names can become one. It is 64 characters
on MariaDB, and 128 characters on SQL Server and 128 bytes on Oracle, which
refuse a longer one. A column named after the path to a part of a value is
the likeliest to pass the limit. A name that does is refused at its source
field.

Migrations are new files only. The emitter keeps a snapshot of the spec
after the last generated migration and diffs the current spec against it. It
writes one new numbered forward migration and updates the snapshot in the
same run. The snapshot is committed with the migration. A migration that has
been applied anywhere is never regenerated or edited: regenerating it would
change history that a database has already recorded.

An entity or a view another stakeholder owns gets no table or view and no
migration statement. A foreign key to it is still written. The snapshot
keeps its shape and lists its pointer under `owned`. So marking a table this
project created as owned hands it over without a drop. Taking one back
starts from the shape the specification last gave it.

A destructive step (dropping a column or table, narrowing a type) is always
a file of its own. It is emitted only when you set `destructive: true`. That
keeps the expand-contract pattern honest for a column that live code reads.
Add the new column in one release, backfill it and switch the code. Remove
the old column in a later release, each in its own migration. The emitter
cannot tell a rename from a drop and an add, so a rename is written as those
two releases.

Constraints become real database constraints. A `check` expression is
translated into the target's dialect; one the target cannot express fails
generation (rule 4). Names are derived with the rules in
`docs/conventions.md`, so the database gate can derive them the same way.

A role's `rows` rule becomes a row security policy on PostgreSQL (ADR-095):
after the table and its indexes, `ALTER TABLE ... ENABLE ROW LEVEL SECURITY`
and one
`CREATE POLICY rls_<table>_<role> ON <table> FOR ALL TO <role> USING (...) WITH CHECK (...)`
per role, permissive. A role with a rule gets the rule, translated as a
check is. Each `caller.<property>` is written as the implementation file's
mapping of `#/caller/properties/<name>` gives it. That is a SQL expression,
such as `CAST(NULLIF(current_setting('app.member_id', true), '') AS UUID)`.
With no mapping it is
`CAST(NULLIF(current_setting('specarch.caller.<name in snake case>', true), '') AS <the property's type>)`.
Every other role gets `USING (true) WITH CHECK (true)`. PostgreSQL gives a
role with no policy on a row-secured table no row at all, and a role with no
rule reaches an entity whole. The second argument of `current_setting` makes
a never-set setting read as NULL. `NULLIF` makes one set to the empty string
read as NULL too. A setting set once in a session, by `SET LOCAL` or reset,
stays defined as the empty string. Casting that to a UUID is an error rather
than a false. A comparison with NULL holds for no row, so a caller whose
property is unset reaches nothing: the fail-closed answer. Row security is
not forced. The table's owner, the connection of the service and migrations,
reaches every row, as without a rule. A request reaches the caller's roles'
rows because the service runs `SET LOCAL ROLE` for them on each request. The
policy applies to the database role the mapping of `#/roles/<name>` gives
(`target: role
<name>`) or, with no mapping, to the role's name with each hyphen an
underscore. The roles are cluster state, like the database, so the migration
creates none. The policies of every role the session user belongs to apply
together, permissively. So a caller holding several roles reaches the union
of their rows. The snapshot keeps each policy's database role and condition
as written. A changed rule or mapping is dropped and created again in the
next expand migration. A removed rule puts the all-rows policy in its place.
The last rule gone on a table drops its policies and switches row security
off. None of it loses data. On SQL Server, Oracle and MariaDB this version
writes no policy. The rule is a warning at the rule and a comment at the
table. So the service's own filter is seen to be the only one, and the rule
is never dropped.

## Queries for sqlc

`specarch-gen-sqlc` writes the sqlc queries the design derives, in
PostgreSQL, against the tables `specarch-gen-sql` writes. It reads them
through the same model, so a query never names a column the migrations do
not create. Each table gets one file, `<table>.sql`, holding its queries in
path order. Each is named after its operation in PascalCase, the name sqlc
gives the Go method. Only keywords derive a query (ADR-123):

| The operation | The query |
|---|---|
| a POST whose request body is an entity, on a path with no parameter | an insert of every column but the ones the database draws and the soft-delete flag, answering the record |
| a GET answering an entity, on a path with one parameter, the entity's key of one field | the record by its key |
| a PUT or a PATCH whose request body is an entity, on such a path | the change of the record by its key: every column a caller may set and the change's audit columns; a PATCH keeps a column the request leaves out |
| `listOf` on an entity, on a path with no parameter | a page and its total, `<Operation>Total` |

A softly deleted record is not listed and reads as not found. A list filters
by each `filterable` field and each query parameter naming a field, by
equality and only when the argument is given. It searches the `searchable`
fields case-insensitively. It sorts by the wire name of a `sortable` field,
or the other way after a minus sign. Then it sorts by the key, so no record
shows on two pages. The page is the arguments `page_size` and `page_offset`.
sqlc builds no SQL at run time, so an optional filter is "the argument is
null or the column equals it". Each sort is a `CASE` term per direction.

You write every other query by hand beside them, which is sqlc's own rule.
Some are warnings at the operation, left to write by hand. They are a list
of a view, a list under a path parameter and a list with a parameter naming
no single-column field. Another is a read or change by a key of several
fields. A DELETE and every operation with no such keyword derive nothing. An
entity another stakeholder owns gets no query. A dialect other than
PostgreSQL is an error at the target. sqlc reads MariaDB as MySQL, which is
not written yet, and has no engine for SQL Server or Oracle.

The plug-in never writes over a query file it did not write.
`generate --check` compares it as a hand-built file: it matches when it
equals the output but for the header. A project that writes its queries by
hand points the target at its own folder. It reads where they and the
specification disagree. The lending desk does, and differs only at the phone
number its members table lacks.
`tools/sqlc/compile-queries.sh <migrations> <queries>` runs `sqlc vet`
(1.31.1, at a pinned digest) in a disposable Podman container. It
type-checks each query against the migrations. `sqlc compile` would pass a
column that does not exist.

## Development seed data

`specarch-gen-seed` writes `seed.sql`, the made-up rows a developer runs the
system against, for the tables `specarch-gen-sql` writes. It reads them
through the same model, so every table, column, type and key is the
migration's. The dialect is the `seed` target's. With none it is the `sql`
target's of the same implementation file, else PostgreSQL. Two that differ
are an error at the target (ADR-219). The target's settings give the count
of each entity and the seed:

    targets:
      sql: { output: ../../../migrations, dialect: postgresql }
      seed:
        output: ../../../seed
        settings:
          rows: { Book: 20, Member: 5 }
          seed: 7

An entity the settings do not name gets ten rows, one named with 0 none. The
plug-in draws every number from the seed through its own generator. So the
file has the same bytes on every run and platform. `generate --check`
compares it as it compares a migration. Another seed gives other rows. The
file is one `INSERT` per row. The tables are in an order every foreign key
can be satisfied in, each under a comment naming the entity and its count.
Its header names the dialect, the type-rendering version and the seed. It is
loaded once, into a database the migrations have just built; it truncates
nothing and the plug-in never touches a database.

A value follows its field, as the type-rendering idiom renders the column.
An integer, number or decimal lies inside the field's bounds (`minimum`,
`maximum`, the exclusive forms and `multipleOf`), at its precision and
scale. Without a maximum it stays within ten thousand of the lower bound.
Text is the field's words and the row's number, "Full name 3", within
`minLength` and `maxLength`. Where the words do not fit, it is the row's
number padded to `minLength` with the words' letters and zeros, "Co3". A
`pattern` gives a value drawn from its syntax tree and matched back against
it. A character class draws from its printable ASCII when it has any, so
`[^@ ]` gives readable text. An enum gives one of its values. A date,
instant, time of day and duration fall in 2026, each in the dialect's
literal. A uuid is version 4 and binary data is in the dialect's hex form.
An email, URI, host name and IP address use the ranges RFC 2606, RFC 5737
and RFC 3849 reserve for documentation. So no value is about a real person.
A field's `examples` are the first rows' values and a `const` every row's. A
value object kept as JSON reads them from the design's field, each member
typed by the schema's part, so a number stays a number. An optional field is
NULL in one row of four. A value object kept in columns is present or absent
as a whole. Its required parts are set whenever it is present, as the
migration's presence check asks. One kept as JSON, a list of value objects
and a map are JSON text. A list of scalars is PostgreSQL's array, and JSON
text elsewhere. The audit columns hold the first instant of 2026 plus the
row's hours and the actor `seed`. The soft-delete flag is false. A
`generatedDefault` is written out, so a child's foreign key can name the
value.

A key and a unique constraint never repeat. A column of one counts up with
the row where it can, from after its `examples`, skipping a value an example
holds. Each tuple is checked against earlier rows. A check constraint is
evaluated on every row as the validator evaluates a fixture's record, a list
read as its length. A row that repeats a tuple or breaks a check is drawn
again, up to a hundred times. The error names the key, unique or check the
last draw failed. A foreign key points at a row written earlier in the file.
An optional one is NULL in one row of four. A relation to the entity itself
points at an earlier row of it. A one-to-one relation points at the row of
the same rank, NULL beyond the other side's rows when optional.

What the file cannot hold is an error at the entry. The entity gets no rows,
the file says so under the entity's comment, the rest is written and the run
exits 1 (rule 4). The cases are these. A required field is encrypted at
rest, whose key and hash salt are the service's. Make such records through
the service or set the entity's rows to 0. A required relation points to an
entity with no rows or one another stakeholder owns. The entity requires a
relation to itself, or required relations form a cycle. A required
one-to-one relation has fewer rows across than the entity. No row satisfies
the entity's constraints in a hundred draws. A key or unique column has
fewer values than rows, such as a boolean or small enum. A pattern uses a
word boundary or gives no value within the field's length. An entity another
stakeholder owns gets no rows. These are errors at the target:
`settings.rows` naming something not an entity, a count below zero and a
non-integer seed.

## UI page definitions

Where the target project already renders lists, forms and views from a
schema object its component library reads, the emitter writes only that
object. The screen then looks like every other screen in the project,
because the same library draws it. Only when no such layer exists does the
emitter write components, and then it uses the project's own components in
the project's own style.

An emitter that writes whole pages in a state-management style the project
does not use is dead on arrival. One such generator was found in a codebase,
unused, next to hand-written screens. So the first emitter for a component
library is written against one hand-built screen in a real project. It must
reproduce that screen before it is accepted.

### Plain JavaScript for the web

A build for an environment whose entry says `trace: true`
(`specarch generate ui --environment <key>`, `docs/acceptance.md`) carries
the trace. It puts `data-specarch-element` on each page's `main` and each
view section, form control and view field. It puts it on each list column
header, link above a list and action a list row or view draws. The action's
pointer travels as `element` in the page data, and the runtime sets the
attribute. Each carries the pointer into the specification of what it draws.
`trace.js` is an overlay on every page that shows the pointer under the
focus or mouse, the environment, version and digest. It copies a remark as
the start of a change request record, with `seenAt` only when an element is
under it. Without `--environment`, or for one without `trace`, none of it is
written, since the HTML goes to every browser. The output folder holds that
untraced output. A traced build is refused unless `--out` names its folder.

`specarch-gen-ui` writes these for a `ui` target of platform `web` and
framework `plain-javascript`. Each list page is `<page>.html` and
`<page>.js`, and every screen event is once in `events.js`. It also writes
`transport.js`, `service.js` and `theme.css`. Nothing needs a package, a
bundler or a build step: the pages load native ES modules, and no
third-party file is written. A page reads its list a page at a time by the
paginated-list idiom's names. Only the answer to the latest request counts,
and a page past the last falls back to the last. It filters by a query
parameter of its source operation or, through the idiom's `filter` name, a
field `listOf` makes filterable. Any other filter is refused. On a compact
screen, below 600 CSS pixels, it hides the columns `compactColumns` leaves
out. It runs each operation action on a row while its `when` holds. A path
parameter comes from the row's field of that name or its primary key. The
action runs after its confirmation, with the reason it sends and its
message, its button disabled meanwhile. Each row's buttons and links carry
the row's first column, and focus stays on the same one when the list is
read again. A list whose operation's path takes a parameter, or whose
operation does not page, is refused. An action whose operation takes a
request body other than the reason it names is reported and left out. Its
states and event messages show in a status line announced without moving
focus. A refusal shows the failed state of its problem type, matched by the
response status. A page without states shows the generator's own sentences
in English.

Every event is an UPPERCASE constant with its payload, declared once in
`events.js`. Each part of a page subscribes where it is created. Set `DEBUG`
there to log every event. `theme.css` holds the tokens as custom properties,
the dark mode under `prefers-color-scheme`, and the shared rules. Those
rules use the tokens the target's `settings.tokens` names for each part:
`text`, `background`, `accent`, `danger`, `border`, `space` and `font`.
`settings.language` is the pages' `lang`, and is required. A token's name
must be letters, digits, `-` and `_`, and two tokens may not make one custom
property. A font family other than CSS's generic ones is written as a
string. Two events of the screens with one name, a page's and an
operation's, are refused.

Pages open each other by their files (ADR-152). `pages.js` declares once
every written page and every page another stakeholder owns: its file,
`<page>.html`, and its route's parameters. The parameters travel in the
query, so `/members/{memberId}` is `member-view.html?memberId=...`, and the
folder is served as is. A list's action that opens a page whose route takes
no parameter is a link above its table. One that gives a row's fields under
`with` is a link on each row. `onSelect` makes a row's first column a link.
An operation's `then.navigate` opens its page once it succeeds. A link's
parameters come from the fields `with` names, then the record's field of
that name, then a view's own route parameter. One nothing gives is refused
at the link. The message an event leaves for the page it opens travels in
the browser's session storage for that one load. It shows in that page's
status line. Every page carries the menu from `menus`, its own entry marked
current. A menu entry or link to an unwritten page is reported and left out.
So is a menu entry for a page whose route takes a parameter. The screens
guard no page: the service refuses, and the page shows the refusal as its
failed state. The target's `settings.session` may name the operation that
answers who is signed in, as for other ui generators. It names its
`signedIn`, `permissions` and `roles` for the homes. Then `session.js` reads
it once per page. The menu shows only entries whose page opens to the
person, `signedIn` held by everyone signed in. A field's `readOnlyUnless` or
`hiddenUnless` locks or hides it until the session answers the permission.
When the roles name their home pages and the session names the roles,
`index.html`, the screens' start, opens a home. It is the home of the first
role the session answers that has one, and a page named `index` is then
refused. An unwritten home is warned of at the role, and homes without
`roles` at `/roles`. Without `settings.session`, each home is warned of at
its role, as opening no home. Each `readOnlyUnless` or `hiddenUnless` is
warned at the key, as changeable or shown to everyone who opens the page
(ADR-197).

A view is `<page>.html` with its sections and each field's label and value
place. A value's parts are inside its place and a list's item is a template.
So the page reads without scripts. `<page>.js` hands `view.js` the load
operation by the route's parameters and the fields `fieldConditions` hides
while `hiddenWhen` holds. It also hands it the actions, failed states and
two events. Every confirmation is the one dialog of `ask.js`, which also
asks for the reason an action sends. An action's `when` and a field's
`hiddenWhen` become JavaScript functions of the record. They use names,
constants, comparisons, `&&`, `||`, `!` and `size`. Any other operator or
function, or an ordering of a decimal, is refused at the expression.

A content page is `<page>.html` alone, with no module, since it loads and
sends nothing (ADR-181). It has its blocks in order under the title. A
heading is the HTML heading of its level, and there are paragraphs and
images with their alternative text as `alt`. A link goes to the page's file
or to its address outside the specification. The validator refuses at the
block an image without its text and a link without its label. It also
refuses a link to a missing page or one whose route takes a parameter. The
page is left out. A content page that needs a permission is refused at its
`permission`. The screens are files a server hands to anyone, with the
page's text inside and no route guard. So nothing would keep the text from
who lacks the permission.

A custom page is `<page>.html` and `<page>.js` (ADR-183). The html has the
menu, the title and a notice naming `custom/<page>.js` that says the screen
did not load. The js imports `show` from `custom/<page>.js`, a module the
project writes. It removes the notice and calls `show` with the page's
`main` element, the route's parameters and the pages its actions open, each
with its label. `pages.js` names the module beside the page's file. A
missing or failing module fails the import, so the notice stays and the page
is never blank. The generator never writes that module, so
`generate --check` compares nothing of it. A custom page that needs a
permission is warned of at its `permission`. These screens have no route
guard, so the project's module checks the session before it shows anything.
The service refuses each call.

A form or a task is `<page>.html` whose fields are native controls, in its
sections as fieldsets (ADR-153). Each has the browser-checked attributes
from the property's keywords and `required` from the request body. The
controls are text, long text as a text area, email, password, date, number
with range and a boolean box. They are also a list of an enum's values, and
a picker-filled list of the picker's records. That list is read at its
largest page size and searched through the service when its `listOf`
searches. `form.js` checks a `pattern` as JSON Schema reads it. A value of a
schema is a fieldset of its parts, a required part asked for once any part
is given. A list of values and `childRows` are rows added from a template
and removed, up to their maximum. A form with a `source` loads its record by
its route's parameters. It shows the child rows that record carries locked,
never sent. `<page>.js` hands `form.js` what it sends, the `checks`, the
`fieldConditions` and the fields `enteredTwice` (compared, never sent). It
hands it the pickers and what follows each success: a form's one
`onSubmitted` for every success its operation answers. A workflow trigger's
202 is among them, and a task's is by status. It hands it each refusal by
status with its field, whose message the browser shows beside it. Each of
these is refused at its entry, and the rest of the page is still written. It
is a field of a type or format a form does not draw, or a value entered
twice or read-only. It is a list, long text, box or read-only field entered
twice, or a required body field shown read-only. It is a check naming no
field, or a check, refusal or picker fill naming an undrawn field. A body
field required and not shown is refused at the page, and that page is left
out.

Every name the screens read from a record or send goes on the wire by
`info.wireNames` (ADR-062). Under `snake_case` these are all the fields'
snake_case names: a list's columns and row key, path parameter and `with`
fields, `when` and `filterable` fields. They are also an action's reason, a
view's places and value parts, a form's controls and what it sends. They are
its checks, conditions, pickers, child rows and refusals, and the next
page's parameter field. The paginated-list idiom's names are mapped too. A
query parameter keeps its own name, and a route's parameters theirs, since
neither is mapped.

Every call of a page goes through `transport.js` (ADR-164), the TypeScript
screens' transport in plain JavaScript. It is made once in `service.js` with
the service's dialect and the handshakes the calls travel in. A page's
module names each call's operation, method and path with its `{parameters}`
left in, and the page hands the parameters by name. In the standard dialect
the call is the operation's method at its filled path. `apiDialect` names
the dxlib dialect when an implementation file's openapi target serves it.
The call is then a POST at `/<operationId>`, with the path's parameters
under snake-case names, query and body in one JSON body. A list and a picker
read the paginated-list idiom's dxlib names as dxlib writes them. The page
starts from 0, a filter is a member of `filter_key_values` and the records
are under `list.rows`. A call to an operation in a handshake's envelope
establishes dxlib's pre-key handshake through the Web Crypto API on its
first call. It seals the request, opens the answer and renews the handshake
once when the service answers `REFRESH_PREKEY` or `REFRESH_SESSION`. Such a
call with no implementation file in the dxlib dialect is refused at the
page. So is one whose handshake is not x25519, ed25519 and aes-256-cbc. A
task page whose submit streams an upload shows a file input of the body's
media type, labelled by the request body's description. It refuses a file
above `maxRequestBytes` before it is sent. It sends the chosen file as the
request body. Its fields, the stream's parameters, go in `X-Var` in the
dxlib dialect. They are refused in the standard one, which names no header
(ADR-162). An action, on a list's row or a view, whose operation streams a
download saves the file under the name its `Content-Disposition` gives. A
stream anywhere else is refused at the page.

A task page's answer or an action's `then` that navigates to `signIn` leaves
for the identity provider (ADR-182). The specification's `signIn` writes
`identity-provider.js`, which the page loads when the event comes. It reads
`identity-provider.json` beside the pages,
`{ "issuerUrl": ..., "clientId": ... }`. The deployment writes it from its
`signIn.issuerUrl` and the client's `clientId`. It reads the provider's
discovery document and refuses one naming another issuer. It makes a state,
a nonce and a PKCE verifier and keeps them in the `__Host-sign-in` cookie
the callback reads. It sends the browser to the authorisation endpoint with
the S256 challenge. The redirect URI is the callback's path on the page's
own origin. A document it cannot read is shown with its address and status.
A page named `identity-provider` is refused, since its file would take the
name. The dxlib dialect serves the callback only as a POST at
`/<operationId>`. A warning at `/signIn/callback` names the GET route the
service adds before the callback's body. The provider sends the browser back
with a GET.

Modes other than dark are reported and left out of this version. It is
checked against the library lending example's loans list, written by hand
before the generator (ADR-040). It is also checked against its member view
and member form, written by hand in
`examples/library-lending/web/reference/` before views and forms were
generated. Their HTML and `ask.js` are still compared. The example's forms
were run in a browser against a stub of the service. The first real plain
JavaScript project repeats the check against its own first screen.

### TypeScript on Next.js and Carbon

`specarch-gen-ui-typescript` writes each page of a `ui` target of platform
`web` and framework `nextjs-carbon` in a TypeScript implementation file. The
page is `page.schema.ts` (or the name `bindings.ui.schemaFile` gives,
ADR-115) and `page.tsx` under `app/` at the page's route. `{param}` becomes
`[param]`. It writes the components that read the schemas once under
`screens/`. It writes every text once in `strings.ts`, in the language
`settings.language` names, which is required. The schema file is data only:
one object literal typed with `satisfies`. Its keys are the names of the
`ui-components` idiom (`docs/idioms.md`), a project's override first. It is
laid out as prettier lays out an object literal at a width of 140.
`page.tsx` hands the component the schema, the texts it names and the routes
its events lead to. A content page's schema holds its title, permission and
blocks, each text a string key. `ContentPage` draws them in order under the
title, a link as a Carbon `Link` to the route of its page or to its address.
The same code as the plain JavaScript generator's reads the blocks
(ADR-181), so both refuse the same ones. A content page that needs a
permission is drawn inside the `Guard`, with the derived refusal test, and
warned of. Its texts travel to the browser with the page. So the guard keeps
the page from showing, not its text from who reads the files. A custom
page's schema holds its title, permission and actions, each label a string
key (ADR-183). Its `page.tsx` draws the default export of `./custom/<page>`,
a module the project writes beside it. It gets the schema, the texts, the
route's parameters and the routes of its actions, the props
`CustomPageProps` declares. It is inside the `Guard` with the derived
refusal test when it needs a permission. A missing module fails `tsc`, and
the generator never writes or compares it. On a task page, a field is a
string property of the request body. The text, email or password field part
draws it by its format and checks it by its keywords before sending. A
password shows its rules under it. A check across fields is written as a
rule in the data, of names, constants, comparisons, `&&`, `||`, `!` and
`size`. Any other operator or function is refused at the check. A refusal
shows under the field its failed state names, or above the form; each
success leads to its page, its message announced there. A page reads
`returnTo` from its query and hands it on to another task page. An event to
any other page goes to it instead, when the browser reads it as the same
origin. An answer that navigates to `signIn` carries the callback's path.
The page leaves through `signIn` of `service.ts` for the discovery
document's authorisation endpoint, as the plain JavaScript screens do.
`application.ts` names the provider's issuer and client_id from
`NEXT_PUBLIC_SIGN_IN_ISSUER_URL` and `NEXT_PUBLIC_SIGN_IN_CLIENT_ID`. The
deployment sets them from its `signIn.issuerUrl` and the client's `clientId`
(ADR-182). A list's or view's operation action whose `then` navigates to
`signIn` carries the callback's path too. It leaves the same way once the
operation succeeds, showing the reason when it cannot. When the screens call
a service on another origin than the page's, the redirect is refused at run
time with both origins named. The `__Host-sign-in` cookie would not reach
the callback. In the dxlib dialect the callback warns as the plain
JavaScript screens do. An action's `then` that navigates to a page is an
error at the action's `then`. A default failed state is the message for any
refusal the page names none for. Fields in sections, actions, `enabledBy`, a
permission other than public, and a success the operation answers with no
event are refused. The generator writes no package, lock file or
configuration, and refuses to write over a file in its output folder it did
not write.

Each list page is a schema and a `page.tsx` too, behind the guard. The
service pages, sorts, searches and filters, through the paginated-list
idiom's names on the wire. A column sorts when `listOf` makes its field
sortable, and a search box shows when `listOf` names searchable fields. A
filter is the operation's query parameter or, through the idiom's `filter`
name, a field `listOf` makes filterable. An enum is drawn as a list of its
values. The list has a column picker, a refresh that keeps its page, and
keeps `compactColumns` below Carbon's medium breakpoint. An action of kind
navigate whose page takes no route parameter is a toolbar button. One whose
page takes parameters, and an action of kind operation, are in each row's
menu. They show while their `when` holds for the row and the permission is
held. The first opens its page as a link, its route filled from the row's
fields its `with` names. It is refused with a `confirm`, since it asks none.
The second runs after its confirmation, sending the reason it names as the
only property of its body. `onSelect` opens its page from the row's first
column.

Every name the schemas read from a record or send goes on the wire by
`info.wireNames` (ADR-062), as for the plain JavaScript screens. Under
`snake_case` the fields of columns, filters, rows, views, forms and pickers
are snake_case names. So are those of checks, conditions, refusals, events
and session properties. So are the paginated-list idiom's names, `page_size`
and `total_items` among them. `generate openapi` writes the same ones. A
filter by a query parameter is sent under the parameter's own name, and a
route's parameters keep theirs, since neither is mapped. In the dxlib
dialect the idiom's names are dxlib's own, as the idiom writes them
(ADR-164). The same holds for the SwiftUI screens, which read the pages
through the same package.

`application.ts` holds the menu and how the session is read.
`settings.session` names the operation that answers who is signed in. It
names the boolean and the permission list in its answer, the role list when
`roles` names one, and the sign-in page. The guard and the menu ask one
function whether a page opens to the person. So a menu entry shows exactly
when its page opens, and a `signedIn` page opens to everyone signed in. When
the roles name their home pages and the session names the roles,
`application.ts` holds each role's home by route (ADR-197). `app/page.tsx`,
the start, opens the home of the first role the session answers that has
one, another stakeholder's page among them. A home this run does not write
is warned of at the role, which opens none. Without `roles` the homes are
warned of at `/roles`. When a page takes the route `/` it is that page, with
a warning at it. The guard sends someone signed out to sign in with
`returnTo` and shows anyone else the refusal. It never makes a refused page,
which so calls no operation. Each list, form and view that needs a
permission gets `tests/<page>.test.ts`, and the menu `tests/menu.test.ts`,
derived tests node's test runner runs. The side navigation draws one level
of groups. So a group inside a menu is an error at the entry. So is an entry
that opens a page whose route takes a parameter. An entry whose page this
version does not write is left out with a warning at the entry. It comes
back when its page is written. An entry for a page another stakeholder owns
stays. A page, a menu or a menu entry marked `ownedBy` is left out. A part
of the idiom that names `import` draws through that package, so a project's
override renders its lists through its own library (`docs/idioms.md`).

Each form and each view is a schema and a `page.tsx` behind the guard, with
its derived test, the route's parameters handed to the page. A form without
`source` creates a record; one with it loads the record first, from the
operation `source` names, its path filled from the route. Its fields come in
its sections, each under its title, on one page, as tabs or as steps, as
`settings.layouts` says per form. The part of its property's type and format
draws a field. The parts are text, a text area, email, password, number,
date, an enum's values and a check box. A text area holds a string over 255
characters or with no maximum. A field the page picks is a lookup that reads
its source a page at a time. It is searched through the service when
`listOf` names searchable fields, else among the one page read, with a
warning at the picker. A field is required when the request body requires
it. Its keywords check it before sending. It is typed a second time when the
page lists it under `enteredTwice`. `readOnly`, `readOnlyWhen`, `hiddenWhen`
and the checks are rules over the record, as on a task page.
`readOnlyUnless` and `hiddenUnless` make a field read-only or hidden for a
person the session does not give that permission. They fold into the same
two rules before the page is drawn. The form's values are typed as the
service has them, and an empty field is null. A hidden field is neither
checked nor sent. A rule that orders a decimal is refused, since the browser
cannot compare one exactly. The request sends the fields its body takes, and
an idempotency key in the header the operation names. The key is kept for
the retry of an unanswered request and chosen anew after an answer. A key
used again is answered as its first request was. A field `settings.hooks`
names for a form starts with the value of its hook. `page.client.tsx`, which
the generator writes, imports it from `page.hooks.ts` beside the page. The
project writes that file, so a missing hook fails `tsc`. A view shows its
sections read-only, a field hidden while its condition holds. It offers the
actions that open a page to whoever holds their permission. The validator
refuses a required request body property the form does not show, and a field
the body does not take that is not read-only. It refuses a hook or layout
for a page that is not a form, or a field it does not show.

A form's child rows are sent as the request body's array named for the
relation. Each row has the fields the array's items take. A field the items
do not take is shown on the loaded rows only. A form that loads its record
reads the loaded rows from the view property of its source that adds the
relation's rows (`rows`). It shows them read-only and sends only the added
rows, so its loaded rows must be locked. Added rows are drawn inline,
checked by their keywords, at least the body's `minItems` and, with the
loaded ones, at most the maximum. A view's operation action is offered while
its `when` holds for the record. It asks the list's confirmation with the
reason it requires, and reads the record again after success. An action that
leads to another page once it succeeds is refused. A form that submits to a
workflow's trigger acts on the 202 answer, its event the page's pending
state. An inbox is a list whose row actions are the approver's operations.
Rows in a dialog are not written. A page does not follow an approval to its
end, since that end is a channel message no browser reads (ADR-071).

A field holding a schema (ADR-063) is a nested section. It is a FormGroup
under the field's title with a field for each part, drawn and checked as a
field is. A part holding a schema is nested in its turn. A field holding a
list of schemas is a repeating group. It has an item per value with the
schema's parts, a button that removes it and one that adds an item. It
starts with the body's `minItems` and offers no more than its `maxItems`.
The list is sent as an array of its items. The parts come in the order of
their names, as every generator writes a schema's parts, since a plug-in
gets the specification as maps. An optional value is left out of the request
while none of its parts is given. Once one is, its required parts are
required, the rule the database's presence check holds. A form that loads
its record starts the parts and items from the record. A view shows a
value's parts under the field's label, and a list as a table with a column
per part. Each of these is refused, naming the path to the part (ADR-079).
They are a hook or second entry on a value and a value among child row
fields or in a list's column. They are also a schema that holds itself and a
part no field part draws.

It is checked against the library lending example's sign-in and
second-factor screens, written by hand before the generator (ADR-067). Its
lists are built on plain Carbon and through the stub of a fictional library
(ADR-068). Its forms and views are built on both (ADR-069). So are its child
rows, reasons and approvals (ADR-071), and the member's address and phone
numbers (ADR-079).

The screens call the service at `NEXT_PUBLIC_API_URL`, or with
`settings.server` the application's own server routes. There is a `route.ts`
per path a page calls, under the path `settings.server.routes` names. It has
a handler per method called and none for an operation marked `ownedBy`. A
handler forwards the method, body and the accept, content-type and
idempotency headers to the service. The service is at the environment
variable `settings.server.service` names, read on the server only. The
handler adds the value of the cookie `settings.server.token` names in the
header it names after its scheme, and no browser cookie. It answers the
service's status, body, type, location and cookies. So a session cookie
lands on the application's origin. A GET named under `settings.server.pages`
answers an array and has no `listOf`. It is read whole and answered a page
at a time in the paginated-list idiom's envelope. It uses the page size and
maximum given there, by the idiom's names. The plug-in gets those names
whether or not the design has a `listOf`. So `server/settings.ts` never
writes an empty name, and a file that excludes the idiom beside
`settings.server` is refused. The list that reads it offers no sort, search
or filter but its query parameters. These are refused: a service variable
starting `NEXT_PUBLIC_`, which Next.js sends the browser, and a page under
the routes' path. So is a paged operation that pages itself or answers no
array. `tests/server.test.ts` runs the forwarding and the paging against a
stub of fetch.

`settings.translations` lists the languages besides `settings.language`,
each read from `strings.<language>.json` in the output folder, a JSON object
of string keys and texts the project writes. A key the screens use with no
entry is an error. So is an entry with no text or one that drops a
placeholder such as `{count}`. An entry no screen uses is a warning.
`strings.ts` holds every language, typed so each translation has every key.
A page reads the language from the cookie the `LanguageChoice` component
sets for a year, through `chosenLanguage` in `language.ts`. Without one it
uses the specification's language.

`theme.scss` lays the theme over Carbon's: its light theme in `:root` and
its dark theme under `prefers-color-scheme: dark`. Each merges the colours
`settings.tokens` maps from a part to a token of the theme, the dark mode's
value where it gives one. The parts are text, background, accent, link,
danger and border. The `design-tokens` idiom (`docs/idioms.md`) says which
Carbon token takes each part (ADR-074). It reports a part no Carbon token
takes, a token that is not a colour and a mode other than dark. The
application's own styles use the file after Carbon's.

Neither UI target performs a handshake or streams a file. A page that uses
an operation in a handshake's envelope or streaming a file is an error at
the page. Such use is submit, load, pick or run. A plain `fetch` would send
JSON the service refuses (ADR-145, ADR-146). The handshake in the screens is
a roadmap item (`docs/roadmap.md`).

### SwiftUI for the iPhone

`specarch-gen-ui-swiftui` writes the same pages as data for a `ui` target of
platform `iphone` and framework `swiftui` (the platform's default) in a
Swift implementation file. They go into a Swift package the project writes
the `Package.swift` of, under the module `settings.module` names (`Screens`
when none). `docs/ui-swiftui.md` is its design and ADR-147 the decision. It
reads pages through `internal/genscreens`, as the TypeScript generator does,
so both accept and refuse the same design. Each page is two files.
`Sources/<module>/Pages/<Page>Schema.swift` is one `let` of the part's
schema type, its labels the `ui-components` idiom's names for `swiftui`.
Nested values are `.init`, dictionaries Swift dictionaries and rules `Rule`
literals. `Pages/<Page>View.swift` is the view that hands the schema to the
part's component with the routes its events lead to. `Routes.swift` is one
`Route` enum of every page written and every page an event leads to. It has
its route's parameters as associated values and the view each case opens,
which the app's `NavigationStack` follows. `Application.swift` holds how the
session is read, the sign-in page, the menu and each role's home as a route
(ADR-197). `MainMenu` opens that home once at the start for the first role
the session answers that has one. `Strings.swift` holds every text in every
language, the chosen one kept under a key in the app's defaults.
`Theme.swift` holds a `Color` per part through the `design-tokens` idiom.
The components are written once under `Screens/`, on SwiftUI and Foundation
alone. The router keeps the page sign-in was asked for from, so there is no
`returnTo` to check. `settings.server` is refused, since an app calls the
service directly at the URL it sets. A file is compared byte for byte, and
one built by hand without the header, as every generated file is. The lists,
forms and views take the same design keywords, settings, hooks, checks,
refusals and events as on the web, with the same refusals
(`generate-ui-swiftui-refused`). The exception is a rule that orders a
decimal, which the app compares exactly. A form's hooks come from
`<Page>Hooks`, a type the project writes beside the page. A list's row
actions are in its swipe and context menus and its sort is a toolbar menu of
sortable columns. Its page is turned under the rows. A view's page-opening
actions are in its toolbar. An action's confirmation is a sheet with the
reason it requires. A custom page's view draws `<Page>Screen`, a view the
project writes in the screens module beside `Pages/` (ADR-183). It draws it
inside the guard with its `CustomPageSchema`, the route's parameters and the
routes of its actions. So a missing screen fails the build. A task page's
answer, or a list's or view's operation action once it succeeds, may
navigate to `signIn`. It signs in through `IdentityProvider` of
`Screens/SignIn.swift`. The app sets the issuer and client_id at launch, as
it sets the service's URL. The system's web authentication session opens the
authorisation endpoint. It returns on the redirect's path on the service's
host, the service URL's path prefix included. This needs iOS 17.4 or macOS
14.4 and that host as an associated domain of the app. The page then calls
the callback with the code and state. The state, nonce and verifier go with
it in the `__Host-sign-in` cookie. Once it answers, the page reads the
session again and opens the page sign-in was asked for from, or the first
page (ADR-182). A sign-in the system gives no random bytes for is refused
with the `OSStatus` it gave. The reference is the library lending example's
sign-in and second-factor screens, written by hand first
(`examples/library-lending/ios`). `generate --check` reports them as
matching but for the header. Its lists, forms and views build and pass their
derived tests there.

### Vue with htm, the web with no build step

`specarch-gen-ui-vue-htm` writes the same pages as data for a browser
application with no Node.js, package manager or build step (ADR-218). It
works for a `ui` target of platform `web` and framework `vue-htm` in a
JavaScript implementation file. It has ES2020 modules loaded as written, on
Vue 3's runtime-only build. So there is no template compiler and nothing is
evaluated at run time. htm's tagged templates make the markup. So the
screens load under a content security policy with neither `unsafe-eval` nor
`unsafe-inline`. `docs/ui-vue-htm.md` is its design. It reads pages through
`internal/genscreens`, as the TypeScript and SwiftUI generators do. So the
three accept and refuse the same design. It writes into the target's output:

- `index.html` is the one document. It loads `theme.css`, the screens'
  stylesheet, the vendored files `settings.vendor` names in that order, each
  with its integrity, and `app.js` as a module. It has no inline script,
  inline style or event attribute. Under a declared application route
  (ADR-216) it names its files from that route through `base`, since the
  server answers the document at every page route.
- `config/menus.js`, `config/pages.js`, `config/actions.js` and
  `config/application.js` hold the configuration. It has the menu with each
  entry's title key, route and permission. It has the pages by name with
  each one's kind, title key, route, permission and data file. It has every
  operation the pages call by operationId with its method, path, permission
  and how it travels. That is the handshake, the stream and media type, and
  the path parameters' names in the dxlib body. It says where the service
  is, its dialect and handshakes, how the session is read and the sign-in
  route. It gives each role's home, how a route is written in the address
  bar and the languages.
- `pages/<page>.js` per page is one data file in one shape for every kind.
  It is
  `export const page = { name, kind, route, permission, schema, routes }`.
  The schema uses the `ui-components` idiom's names for `vue-htm`, each call
  reduced to its operation's name. `routes` are those its events lead to.
  `generate --check` compares it by value, as a TypeScript schema (ADR-093).
  So a project that wrote its data files by hand keeps its own layout.
- `app.js` imports the pages' data once and mounts the shell. The project's
  custom screens (`custom/<page>.js`, the default export a Vue component)
  are imported when their page opens. So are a form's hooks
  (`hooks/<page>.js`, a named export per field, keyed by the field's wire
  name). So a missing or failing module is reported on that page alone and
  the application is never blank.
- `api.js` has one `api.call(action, payload)` over `transport.js`, the
  plain JavaScript screens' transport (ADR-164). In the dxlib dialect every
  call is a POST at `/<operationId>` with its parameters in one body, the
  action-style pipeline. In the standard dialect it is the operation's
  method at its path. `api.upload` streams a file, and `api.pathOf` gives an
  action's path for a page that fills it from a record.
- The components are once under `screens/`, on Vue's runtime build and htm
  alone. They are the shell with the menu, language choice and notice, the
  router, the session and the guard. The router uses paths under the
  application route, or fragments after `#` when the design declares none,
  so a folder served as is still works. They are also the task, list, form,
  view and content pages, the fields and the lookup as an input with a
  datalist. The rest are the value and value-list fields, the child rows and
  the confirm `<dialog>`. `screens/table.js` re-exports the table component
  the idiom's `list-page` part names from its module. So a project replaces
  the shipped plain table by overriding that part alone. A component
  library's virtual table wrapped to the part's contract is one example.
- `strings.js` holds the specification's language and every translation, the
  chosen one kept in the browser's local storage and read by
  `screens/language.js`. `theme.css` is as the plain JavaScript generator
  writes it. `vendor/manifest.js` has a row per vendored file with the
  library's name, version, licence, file and integrity. `tests/` has a
  derived test per guarded page and for the menu, run with `node --test` on
  the data files and screen decision alone.

The implementation file declares the libraries' files under
`libraries.<name>.files`, each by path under the output folder with its
subresource integrity. That is `sha256-`, `sha384-` or `sha512-` and the
digest in base64. `settings.vendor` names the libraries `index.html` loads,
in order, `vue` and `htm` among them. The generator never fetches anything.
These are errors at the file: an integrity not in that form or of another
length. So is one that differs from the output file, naming both hashes,
since the browser would refuse the file. A library `settings.vendor` names
without files, or without `vue` or `htm`, is an error under the settings. A
file not yet in the output folder is a warning naming it. `settings.server`
is refused: these screens are files a server hands out as they are, and they
call the service directly. The lists, forms and views take the same design
keywords, settings, hooks, checks, refusals and events as the TypeScript
generator, with the same refusals (`generate-ui-vue-htm-refused`). The list
keeps `compactColumns` through the theme's `wide` class. The idiom replaces
its table (`generate-ui-vue-htm-table-override`). The example is the library
lending example's screens in `examples/library-lending/web-vue/`. Its
vendored files are committed beside the generated code with their hashes in
the implementation file.

## Tests from the specification

The specification says what is tested; the implementation file says with
what. One test per worked example and one per design test, in the
framework the implementation file's `testing` names, each named after its
example or test.

A worked example's test calls the hand-written algorithm body with the
example's `inputs` and asserts the `expected` value. Every value has its
declared type: decimals as decimals, never floating point. The validator
already checked that the formula gives `expected` on those inputs. So a
failing generated test points at the body, not the spec.

A design test becomes a test with three marked steps: its `given`, `when`
and `then`. The implementation fills the body where the sentences cannot
become code.

For Go, `specarch-gen-tests-go` writes one file, `specarch_design_test.go`,
into the folder of the `tests` target. The file declares a `Harness`
interface and calls `newHarness(t)`, which the project writes in its own
file beside it. It covers how a caller signs in and how a record is inserted
and read back through an entity's mapping. It covers how an operation is
called (the specification's path, its parameters filled from the input). It
covers how a command runs, a page opens and an algorithm's mapped function
is computed. A test whose design gives a fixture, input and expected outcome
is complete. One without a call calls `body<TestName>(t, h)`, which the
project writes too. So the package does not compile until every such body
exists. Values carry their type in the expression language, and decimals are
compared as decimals. An object, such as a value object a field holds,
carries its parts, and a list its items, each typed by its schema. A value
got is the value wanted when it holds every wanted part and the wanted items
in order. The package name is `specarchtests`, or the `package` the target's
`settings` give, which must be the package of the other files in that
folder. Its subject and scenario go into the test's name, so a failing red
test says which refusal broke. A design test marked `notApplicable` becomes
no test; its reason is printed in the generated file where the test would
be.

Swift and Dart get the same tests, calls and checks from the same reading of
the specification. They differ only in the language. A Flutter app's
language is Dart, so `specarch-gen-tests-dart` serves it. The implementation
file's `testing.framework` picks what the tests are written for. The plug-in
refuses by name a framework it does not write for, and writes nothing.

- `specarch-gen-tests-swift` writes `SpecArchDesignTests.swift` for Swift
  Testing, the only framework it writes for. The values, the `Harness`
  protocol and the checks are in a caseless `enum SpecArch`, so they do
  not collide with the test target's own types. The project writes
  `func makeHarness() async throws -> any SpecArch.Harness` and, for each
  test the design gives no call for,
  `func body<TestName>(_ h: any SpecArch.Harness) async throws`. A check
  records an issue at the line that called it, and the test goes on.
- `specarch-gen-tests-dart` writes `specarch_design.dart`, the values, the
  `Harness` interface and the checks, and `specarch_design_test.dart`, the
  tests, for `package:test` or `flutter_test` (`package:test` when the file
  names none). The project writes `specarch_harness.dart` beside them,
  importing `specarch_design.dart`, with `Future<Harness> newHarness()` and
  `Future<void> body<TestName>(Harness h)` for each test the design gives no
  call for. A check fails the test where it stands. The test file imports
  the framework, library and harness file only when its tests name something
  of each. So `dart analyze --fatal-infos` finds no unused import, even when
  every test has a hand-written body.

The harness methods are asynchronous and may throw on both stacks, since a
harness talks to a server, database or widget tree. One that need not can
answer at once. Decimals and numbers are compared exactly, whatever their
length, with the standard library alone. The whole text must be a number.
Both are brought to one form, digits and a power of ten, so the tests bring
the project no dependency. When the implementation files reached by one
plug-in name frameworks, each must be one it writes for. ADR-041 has the
reasons.

A test of an operation in a handshake's envelope or streaming a file says so
in a comment above its call (ADR-145, ADR-146). It leaves the handshake and
streaming to the harness, which the service writes. The test names the call,
and the harness establishes the handshake and seals the request, or streams
the body.

### Integration tests across an estate

`specarch generate tests --estate specarch-estate.yaml <module>` runs on a
module with its estate (ADR-226). The plug-in gets the specifications the
module's dependencies name. Beside the design tests, it writes one
integration test per operation of another module the module calls. A call is
a `calls` entry of an operation, job or gateway naming
`<dependency>#/paths/<path>/<method>`. It is also the `source` of a list
page or picker naming one. The dependency must name the other module's
`specification`. An operation called from several places is one test, and
its comment names every place. The test pins both modules by `info.name` and
`info.version`, the dependency, operation, method and path, and the caller's
`timeout`. It runs one path each:

- `golden`: a caller with the operation's permission sends the input of the
  called module's golden design test of that operation. It expects the
  success status and every field the answer requires, each record's for a
  list;
- `denied without <permission>`: a caller holding none, answered 403 when
  the operation declares it, else a refusal;
- `missing <field>`: each required query, header or body field is left out,
  answered 400, or 422 without a 400, else a refusal. A path parameter is
  not one. A name required in two places is one path, left out of every
  place;
- `answers <status>`: each other status the operation declares, in a state
  the harness arranges;
- `fails` and `times out`: the called module broken, and slower than the
  caller's time limit.

When the called module's design gives no golden input, the input is empty
and the harness fills every value the contract requires. A field to leave
out is named to the harness. The tests of the calls into one module go into
one file named after it. So a change in that module's contract changes that
file alone:

| Stack | File of the calls into a module | The harness the project writes |
|---|---|---|
| Go | `specarch_integration_<module>_test.go`, one test per call, a subtest per path | `func newIntegrationHarness(t *testing.T) IntegrationHarness` |
| Swift | `SpecArchIntegration<Module>Tests.swift`, a suite per module, a test per path | `func makeIntegrationHarness() async throws -> any SpecArch.IntegrationHarness` |
| Dart | `specarch_integration_<module>_test.dart`, a group per call, a test per path | `Future<IntegrationHarness> newIntegrationHarness()` in `specarch_harness.dart` |

`IntegrationHarness` and the shared types are declared in the design tests'
file, or the Dart library, only when the specification calls another module.
The shared types are `ModuleCall`, `CallRequest`, `Answer` and the checks.
`Call` makes the call as the calling module does, through its own client,
against a running instance of the called module. It calls as a caller with
the given permissions and answers what the caller received. `Arrange` puts
the called module in a state where the call answers the status. `Break`
makes it fail or answer late. What the caller does with an answer is its own
design tests' concern, through the derived dependency cases. A call into a
module the run does not give is not written. The design tests' file names
it, its place and the module in a comment.

## BPMN 2.0 workflows

`specarch generate bpmn` writes each workflow as `<workflow>.bpmn` and
`<workflow>.svg` (ADR-085). The `.bpmn` is a BPMN 2.0 XML file a modeller or
engine opens. The `.svg` is the same diagram as a picture for documents. The
process is the workflow in the BPMN subset of the meta-model (ADR-054,
ADR-198), with no loops and no parallel paths. It is in the form
`specarch extract workflows` reads:

| Workflow | BPMN |
|---|---|
| the workflow, its description | a process named after it, its documentation |
| `trigger` | the start event, whose message event names the operation on the file's interface |
| an approval step | a user task with a potential owner per role, an interrupting timer with the deadline on it, and an exclusive gateway after it whose default flow ends the request refused |
| `onDeadline: refuse`, `escalate` | the timer's flow to the refused end, or to the approval it escalates to |
| an operation step | a service task naming the operation on the interface |
| a decision step | an exclusive gateway named after the step, a flow per branch whose `conditionExpression` carries `when` in the language `urn:specarch:expression`, and its `otherwise` as the gateway's default flow |
| a task step | a user task with a potential owner per performer, with an interrupting timer when it has a deadline, and no gateway after it |
| a wait for a `message` | a receive task naming the message (`event-<channel>.<Message>`), with an interrupting timer when it has a deadline |
| a wait `after` or `at` | an intermediate catch event with a timer: `timeDuration`, or `timeDate` in the language `urn:specarch:expression` |
| `onFailure` | an interrupting error boundary event on the service task, its flow to the later step or the failed end; the retry limit stays in the specification |
| `compensatedBy` | a compensation boundary event on the service task, associated with a service task `undo-<step>` marked `isForCompensation`, naming the undoing operation; the refused and failed ends carry a compensate event definition |
| the end | one end event for the approved request, one for every refusal, and one for a failure when a step can fail |
| the system and the approving roles | a lane set `lanes`: the lane `lane`, named after `info.title`, with the start, the operation steps, the gateways and the ends, and a lane `lane-<role>` per role that approves first on a step, in the order of its first approval, with those approvals and their timers |

The references are written as the BPMN schema writes them, child elements
(`operationRef` in a message event definition, `resourceRef` in a potential
owner). An approval with several approvers sits in the first-listed role's
lane and keeps every role as a potential owner. A BPMN flow node is in one
lane. A role never listed first gets no lane of its own. Every workflow has
the lane set, one lane or many (ADR-139). BPMN DI lays the lanes as rows,
the system's on top, and steps left to right with fixed sizes, each a
multiple of 4. A flow between lanes turns halfway between its shapes,
clear of the texts under its source. Each flow has a port of its own on
each shape and a track of its own. Each timer is on its task's
bottom edge, its flow along the bottom of its lane. Every refusal is on a
line under the system's row. So the same workflow is always the same bytes.
The SVG draws the same coordinates in the diagram style
(`docs/diagram-style.md`) and follows the reader's light or dark scheme.
Each turn is a rounded arc, each crossing a hop, and each label sits on a
mask clear of the shapes and the lines. Every element is a group whose `id` is the BPMN element's id. The
ids are `start`, `step-<step>`, `deadline-<step>`, `decision-<step>`,
`failure-<step>`, `compensation-<step>`, `undo-<step>` and
`association-<step>`. The rest are `end-done`, `end-refused`, `end-failed`,
`flow-<n>`, `lanes`, `lane` and `lane-<role>`. A step's shapes carry
`data-step` with the step's name and a role's lane `data-role`. So a viewer
maps a click to the step and the step to the specification's entry.

A header comment says what the file holds. The subject, each approval or
task's permission and a failure's retry limit have no BPMN element. Neither
do events and requirements. All stay in the specification. A branch that
passes over steps runs along a line above the row. An undoing task stands in
a row above the step it undoes. Read back with `extract workflows`, the file
gives the same description, steps, approvers, deadlines and escalations. It
reads past the lanes, since each approval sits in the lane of a potential
owner. A lane set that does not is reported as left out. The trigger's and
steps' operations by name are in the questions `specarch merge` fills from
the specification's tree. The cases `generate-bpmn` and
`extract-workflows-reads-generated-bpmn` show the round trip.
`generate-bpmn-step-kinds` and `extract-workflows-reads-step-kinds` show it
for decisions, tasks, waits, failures and compensation. Each warning and
open question is marked before the element it concerns
(`docs/diagnostics.md`, section 5). A draft says so in a comment and visibly
in the SVG. A workflow another stakeholder owns is left out.

## Guarded operational scripts

A data change run against a live system (a correction, a backfill, a record
moved on by an operator) is safer emitted than typed. `specarch-gen-scripts`
writes one script per operation or command that carries a `guard`
(`docs/conventions.md`, Guards). It names it after the operationId or the
command's words in kebab case. It is a psql script for PostgreSQL or a
mariadb client script on MariaDB, as the target's dialect says. The guard
gives the entity, precondition and exact count. Keywords derive the change
itself (ADR-158), or the guard's `writes` says it when no keyword does
(ADR-168):

| The guarded entry | The change |
|---|---|
| the trigger of transitions of the guard's entity, all with one `to` that is none of their `from` states | sets the `stateField` to `to`, on the records in one of their `from` states |
| a PUT whose request body is the guard's entity, on a path with one parameter | sets every column a caller may set, by the key |
| a DELETE on a path with one parameter | deletes the record by the key, or sets its soft-delete flag |
| any other entry whose guard has `writes: { set: ... }` | sets each field named to the value the operator gives (`given`) or to the literal written, beside the transition the entry triggers when there is one |
| any other entry whose guard has `writes: { delete: true }` | deletes the records, or sets their soft-delete flag |

On a path with one parameter the change writes the record with the
operator's key. The entity's key must be one field and `recordsChanged` must
be 1. A command, or an operation on a path with no parameter, may trigger a
transition. It writes every record in a `from` state for which the
precondition holds, and their number must be `recordsChanged`. A `set` there
also leaves out records that already hold every value it writes. So a second
run finds none, and the count refuses it. A guarded POST or PATCH, and a
command no transition names, say only that something is written. So without
`writes` each is a warning at its guard. Someone writes its script by hand.
So are a `writes` that sets an encrypted field, and transitions of one
trigger with two `to` states. So is a transition back to its own state: a
moved record cannot be told from one not yet moved. So are a keyed change
whose `recordsChanged` is not 1 and an entity whose key is not one field. So
are a PUT that sets an encrypted field, which a script cannot encrypt, and a
PUT that sets no caller-settable column. An entity another stakeholder owns
gets no script. The columns are the ones `specarch-gen-sql` creates, read
through the same model, and the precondition is written as that generator
writes a check constraint.

Every value is a psql variable named after its column, given as
`psql -v id=... -f <script>.sql`. The script refuses an unset variable by
name before it reads anything. The exception is a nullable column's
variable, which left out sets NULL and is shown in brackets in the usage
line. The change's audit columns are set as well: a timestamp to `now()`,
any other from its variable. The script runs in one transaction, in five
steps:

1. Already applied: the script reports a record that already holds what the
   change writes, and leaves it as it is. That is the `to` state, the values
   or the soft-delete flag. The script ends without a change.
2. Precondition: the records the change would write are counted and locked.
   They are those matching the key, `from` states and precondition, not
   softly deleted. The script refuses unless there are `recordsChanged` of
   them.
3. The change, with the same condition in its `WHERE`.
4. Postcondition: the change wrote exactly `recordsChanged` records, and a
   record changed by its key holds what was written. Otherwise the script
   refuses.
5. Dry run by default: the transaction commits only with `-v apply=true`.
   Otherwise the script says how many records would change and rolls back,
   after running every check against live data.

The checks run with the change, as the guard promises. PostgreSQL's read
committed isolation evaluates an `UPDATE`'s or `DELETE`'s `WHERE` again on a
row another writer changed. So a record that no longer holds the
precondition is skipped, and the short count is refused. A second run finds
the record by its key already changed, says so and changes nothing. A hard
delete leaves no record to find. A key whose record was deleted cannot be
told from one that never named one. So the count refuses its second run,
which exits non-zero. So does a change of many records that finds none left
in a `from` state. Either way nothing changes. A refusal raises an exception
that names the entry, the entity, the condition and both counts; psql stops
on it and rolls the transaction back. A dialect other than PostgreSQL or
MariaDB is an error at the target. The plug-in never writes over a script in
the output folder it did not write, as for the sqlc queries.

On MariaDB (ADR-167) the steps and their messages are the same; the form
follows the mariadb client. Each value is a user variable named after its
column, given as
`mariadb --init-command="SET @id = '...'" <database> < <script>.sql`, with
`@apply = true` to commit. The script makes the session strict
(`STRICT_ALL_TABLES`), so a value too long for its column is refused rather
than cut. It runs as one compound statement (`BEGIN NOT ATOMIC` between
`DELIMITER` lines), so only the mariadb client runs it. MariaDB's `CAST`
converts what it can and warns, where PostgreSQL's refuses. So before
anything is read, the script checks each variable's text against its
column's form. It refuses one that does not match, by name. The forms are a
whole number for an integer column and a decimal with no more places than
the column's scale. They are also a uuid, a date, `true` or `false`, and a
date-time in the type-rendering idiom's UTC text with nine fractional
digits. The audit instant is written in that form too. The count is
`SELECT COUNT(*) ... FOR UPDATE`, the count written `ROW_COUNT()`, and a
refusal a `SIGNAL` whose message the client prints before it stops with exit
status 1.

## Register templates

`specarch generate register` writes, per entity, the register people fill in
and `specarch extract tables` reads back (ADR-215). `<Entity>.csv` is the
header row of field titles, the primary key's fields first and the others by
name. `<Entity>-instructions.csv` is the table of fields in the English
vocabulary's words: Field, Type, Required, Sensitivity, Values and
Description. Each row is a column with its type word. The type words are
`text`, `date`, `date-time`, `boolean`, `email`, `uuid`, `integer`,
`64-bit integer` and `decimal`. `integer` is a 32-bit integer.
`64-bit integer` is an `int64` or `uint64`, which reads back as a string of
format `int64`. The row also says whether the entity requires it, its
sensitivity and its allowed values. The values are its enum's, or those of
the enum it refers to, separated by `|`. The description gives a decimal's
precision and scale and a reference's entity and key. `<Entity>.xlsx` holds
both as the sheets `<Entity>` and `Instructions`. So the workbook is a
template `extract tables` takes with `--template`. A field that holds a list
or an object is no column and is named in a warning. A CSV file has no
comment, so the draft notice is in the workbook's title alone, and no
problem is marked in these files. An entity another stakeholder owns is left
out.

## Deployment files

`specarch generate deploy` writes, through `specarch-gen-deploy`, the files
that put the system into each deployment of an implementation file
(ADR-227). It uses the deployment stage (environments, configuration,
migrations, release, rollback) and the file's `deployments`. Those are
servers with kinds, ports and links, the settings' values, the build and the
method. The deploy target's settings say how:

| Setting | Holds |
|---|---|
| `deployments.<key>.form` | `compose`, `kubernetes` or `cloud-init`: the form the deployment is written in; a deployment with none, or with another word, is an error at the target and gets no file |
| `images.<server>` | the image each server runs, with its tag or digest, as the file names it; a server with none is an error and is named in a comment where it would be |
| `storage.<server>` | the size of a database server's volume claim on Kubernetes, such as `20Gi` |
| `fresh` | the compose deployments a fresh environment's script is written for |

A compose deployment is `<deployment>/compose.yaml` beside
`<deployment>/<deployment>.env`. It has one service per server that runs
something of the implementation. The database server is a container of the
sql target's dialect (postgresql or mariadb) with a named volume. Another
dialect is an error at the target, and you write its service by hand. The
ports it listens on are published, and the links from a server are
`depends_on`. The env file holds the value of every non-secret setting, the
deployment's or the schema's default, as `DAILY_RATE=0.50`. A setting's
variable is its key in upper snake case, in every form. A kubernetes
deployment is `<deployment>/kubernetes.yaml`. It has a Namespace
`<system>-<deployment>` and a ConfigMap of the values. It has a Deployment
and a Service per service server, and a StatefulSet with its volume claim
and a Service per database server. It has a NetworkPolicy for each server a
link leads to, allowing those links on their ports and nothing else. A
cloud-init deployment is one `<deployment>/<server>.cloud-init.yaml` per
server that runs something of the implementation. The host installs podman
and runs the server's image under systemd through a Quadlet unit (podman 4.4
or later). The values are in `/etc/<system>/<deployment>.env`. A server that
is a dependency of the design is named in a comment with its URL and gets no
container in any form.

A secret is referenced where each form reads it from the host, and never
written. Compose uses `${NAME:?reason}`, a variable of the Compose
environment it refuses to run without. Kubernetes uses a `secretKeyRef` into
the Secret `<system>-secrets`, which the operator makes. Cloud-init uses
`/etc/<system>/secrets.env`, which the operator writes on the host. The unit
checks its variables before it starts, naming each one it misses. A
database's password is such a secret, `<SERVER>_PASSWORD` in every form. The
image reads its own variable (`POSTGRES_PASSWORD`, `MARIADB_ROOT_PASSWORD`),
which Compose and Kubernetes set from it. On a host the unit copies that
line of `secrets.env` under the image's name into
`/run/<system>/<server>.env` before it starts. Only root reads that file. So
the value never reaches a command line, and the database's container reads
no other secret. The specification never holds a secret's value, and the
validator refuses one in a deployment. So the generated file is the one
place a value could have entered.

The release, the rollback and each migration are written once, at the
output's root, as `release.sh`, `rollback.sh` and `migrations/<name>.sh`.
Each is a runbook that prints each step with its action and check, in the
stage's order. It goes on only when the person running it answers yes.
`--yes` answers every step for a run whose checks are made elsewhere. A
migration's `--rollback` runs its rollback steps. It is refused with the
description that says why the migration cannot be reversed. A step of the
stage is prose, so the runbook holds the person to its order and its checks
rather than guessing a command.

For a compose deployment named under `fresh`, `<deployment>/fresh.sh` builds
an environment from nothing and tears it down. So a full regression never
runs on an environment an earlier test touched. It runs the build task (the
deployment's `build.task`, or the task named `build`). It starts the Compose
project under a name made for the run alone and waits for the database. On
postgresql it creates each design role as the database role the sql target's
row policies name. No migration creates one, and a cluster built from
nothing has none. It loads the sql target's migrations in order and the seed
target's `seed.sql` through the container's own client. It runs the
implementation's `testing.run` with the settings' values in the environment.
On any exit it takes the project down with its volumes, an interrupt,
termination or hang-up included. dash, `/bin/sh` on Debian and Ubuntu, runs
no exit trap when a signal ends the shell. So the script traps `INT`, `TERM`
and `HUP` and exits with the signal's status (130, 143, 129), which runs the
teardown. It takes the folder the tasks run in as its argument. It reads the
run's secrets, the throwaway database's password among them, from the
environment. `COMPOSE` names the compose command (`podman compose` when
unset). The script names the migrations and the seed relative to its own
folder, so it runs from anywhere. The run publishes the deployment's own
ports, as its Compose file does. The suite reaches each server at localhost
on its port. So one fresh run at a time fits on a host, not beside a running
project of the deployment. The run's name keeps the data apart, not the
ports. A fresh environment is written for a compose deployment alone. A
Compose project is built and torn down on one host with no provisioner,
where a cluster or set of hosts needs one. So a kubernetes or cloud-init
deployment under `fresh` is an error at the target.

Every file starts with the generated header and, in a draft, the draft
notice. The file shows each element with its pointer in a comment. An
environment has it at the top, a setting above its value, a step above its
line. The problems are marked at them.

## Other formats

Another DSL or configuration format is emitted on request, limited to what
that format can execute. The emitter reports by name a concept it cannot
represent (rule 4). A format that can only hold part of the spec gets a
partial document that says so in its header.

## Adding a target

A new target is written against a real project, not against the example. It
is accepted when its output is what that project would have written by hand.
Its `--check` form runs in that project's CI, and the matching gate in
`docs/sync-gates.md` is on. Code targets are plug-ins, added one stack at a
time, in the order the real projects on the roadmap need them. Document
targets are built into `specarch`, one per stage of the life cycle.
