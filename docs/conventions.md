# Conventions

How a SpecArch specification is laid out on disk, how the YAML is organised,
what the Markdown sections are, and which diagrams are generated.

## The tree

A project keeps its specification in a `spec/` folder at the repository root
(or wherever its own rules say). The specification is that folder: its root
file `specarch.yaml`, and one folder per life-cycle stage it keeps.

    spec/
      specarch.yaml                  the root: specarch, info, stages, sources
      specarch.md                    the hand-written explanation, with generated regions
      requirements/                  problem, goals, outOfScope, qualityGoals, stakeholders, stakeholdersComplete, needs, requirements, glossary, assumptions, constraints, risks
      design/                        principles, enums, entities, permissions, roles, paths, commands, channels, pages, algorithms, decisions
      implementation/<stack>/        <name>.<stack>.specarch-implementation.yaml, and its .md when it needs one
      tests/<name>/                  test.yaml, and the scenario's own input and expected-output files
      deployment/                    environments, configuration, release, rollback, migrations, handover
      commissioning/                 checks, signoff
      operation/                     monitors, backup, restore
      <stage>/questions.yaml         the open questions about that stage, in any stage folder
      page/                          the Markdown and SVG files the project adds to the page of `document html`; no stage, and never read as a section
      verified.txt                   the marks of the people who read that page, on the lines that are no element

The rules, each of which the validator checks under the rule `layout`:

- The root file lists the stages it keeps under `stages`, in life-cycle
  order. A listed stage has a folder of that name. The validator refuses a
  folder that is neither a listed stage nor `page/`, and a listed stage
  without a folder.
- A stage that is not listed has no folder. Its sections, if it has any,
  are written in the root file itself; an implementation file then sits
  beside the root file. So a tiny specification is one file, and a project
  adds a folder when a stage grows.
- A file under a stage folder is a mapping whose keys are sections of that
  stage, each holding named objects: `entities: { Loan: ... }`. A file may
  hold one object or a few. A sub-folder named after a section holds only
  that section. `spec/` and the example use one convention: one sub-folder
  per section and one object per file. The file takes the object's name in
  kebab-case (`design/entities/loan.yaml`, `design/decisions/ADR-001.yaml`).
  The small sections (`permissions`, `roles`) are in one file each. The
  single-object sections (`problem`, `stakeholdersComplete`, `release`,
  `rollback`, `handover`, `signoff`, `backup`, `restore`) are one file each,
  `deployment/release.yaml`.
- Each test is a folder `tests/<name>/` holding `test.yaml`, the test
  itself. The folder also holds any input and expected-output files the
  scenario needs. The validator reads only `test.yaml` in a test folder. A
  file directly under `tests/` is refused.
- An implementation file lives under `implementation/<stack>/`, and the
  folder's name is the stack in the file's name.
- Files end in `.yaml`; `.md` and other files in a stage folder are left
  alone. Folders starting with a dot are skipped.

The validator reads the tree as one document, in the shape the schema
describes: the root file's keys, then every section merged from its files. A
name is defined once within its section across the whole tree; a second
definition is refused with both files named. Because the document is one,
every reference is the plain key it would be in one file: `target: Loan`,
`$ref: "#/entities/Loan"`, `satisfies: [LIB-3]`, `source: iso-29148`. No
reference ever names a file, so objects move between files without breaking
one. A diagnostic names the file and line of the node. It also names the
YAML path in the merged document, which an implementation file's pointers
use.

The first line of the root file is the editor hint:

    # yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/v1.10.0/schema/specarch-design-1.0.schema.json

For an implementation file:

    # yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/v1.10.0/schema/specarch-implementation-1.0.schema.json

A hint names the newest release tag that serves its schema. A release with
changed schemas moves every hint, and the schema line `extract` writes, to
its own tag before tagging. A release with unchanged schemas leaves them at
the tag they name (`docs/deployment.md`, Release).

The design schema describes the merged document. So a file under a stage
folder, which holds only some sections, has a schema of its own:

| File | Its schema |
|---|---|
| a file under `requirements/`, `design/`, `deployment/`, `commissioning/` or `operation/` | `specarch-fragment-<stage>-1.0.schema.json`, that stage's sections and `questions` |
| `tests/<name>/test.yaml` | `specarch-fragment-test-1.0.schema.json`, one test |
| a file directly under `tests/` or `implementation/` | `specarch-fragment-questions-1.0.schema.json`, only `questions` |

A tree on an earlier meta-model names the `-0.3` schema of each kind,
written from `specarch-design-0.3.schema.json`.

A fragment's hint names the same commit or tag as the root file's, here
for a file under `design/entities/`:

    # yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/<commit or tag>/schema/specarch-fragment-design-1.0.schema.json

`tools/fragment-schemas` writes each from its design schema and copies the
stage's sections and the definitions they reach. So a keyword has one
definition. `go test ./...` fails when the design schema changes and nobody
wrote them again (`go run ./tools/fragment-schemas`). One file alone cannot
show what spans files. Examples are a reference to an object in another
file, a name defined twice and a sub-folder holding a second section.
Another is a required key that an open must question blocks. The editor
reports it as missing, and `specarch validate` excuses it while the question
is open. The editor checks each file as it is written; `specarch validate`
checks the whole tree.

The specifications here name the schemas by a path relative to the file
(`../../../schema/specarch-fragment-design-1.0.schema.json`). This is
because they use the schemas beside them, not a released tag.
`go run ./tools/fragment-schemas` writes those lines too.

### Meta-model versions

The root file's `specarch` line names the meta-model version the
specification is written against, in three parts, `major.minor.patch`, after
OpenAPI's `openapi: 3.1.0` and AsyncAPI's `asyncapi: 3.0.0`:
`specarch: "1.0.0"`. The major and minor read a version. The patch is not
looked at, since no patch changes what is valid or what a file means:
`"1.0.4"` is read as 1.0. `"1.0"` is refused, since two spellings of one
version are two ways to say one thing. There is one design schema per major
and minor, `specarch-design-1.0.schema.json`, as OpenAPI publishes one
schema per minor.

From 1.0.0 the meta-model follows Semantic Versioning 2.0.0, read for a file
format (`docs/meta-model-1.0.0.md`). A file valid on 1.0.0 stays valid and
means the same on every 1.x. A 1.x minor only adds: an optional key, a
value, a derived case or a warning. A patch makes no valid file invalid. A
rule that would make a valid file invalid waits for 2.0.0, or is a warning
in a 1.x. This applies even where the schema accepts what this document
rules out.

A file may be on an earlier meta-model, `"0.1"`, `"0.2"` or `"0.3"`. It is
checked against `specarch-design-0.3.schema.json` and read under its own
version's rules beside 1.0.0. It gives one warning at the line
(`meta_model_version`) naming `specarch upgrade`, which moves it (ADR-186).
A version line the program does not read is an error at the line. That is a
later version or one with fewer than three parts. The file is then read as
1.0.0, so every other problem in it is still listed.

A version deprecates a renamed key and does not remove it. Its schema marks
it with JSON Schema's `deprecated: true`, which editors show struck through.
The validator reads it as its replacement and warns at each use
(`meta_model_deprecated`). A key given under both spellings in one object is
an error, and only the next major version removes it. Meta-model 1.0.0
renamed two keys, each a word that meant two things:

| Before 1.0.0 | From 1.0.0 | Why |
|---|---|---|
| `rows` on a role | `rowPolicies` | `rows` on a view's property is the records of a one-to-many relation; the role's is one policy per entity, after PostgreSQL's row security policies |
| `source` on the handover | `sourceDelivery` | `source` is a declared source on a citation and an operation on a page or a picker; the handover's is how the source code reaches the customer |

A file on 0.3 or earlier keeps the old spelling, which its own schema knows.
A plug-in reads one shape, the newest. The request carries every renamed key
under its new name, whichever version the file declares. A problem a plug-in
reports at the new key goes at the key the file gives.

The other formats say their own version under a key of their own, in three
parts, read the same way. These are an implementation file
`specarchImplementation: "1.0.0"`, a record `specarchRecord`, an idiom
`specarchIdiom`, an estate `specarchEstate` and a vocabulary
`specarchVocabulary`. The document `specarch model` prints carries
`specarchModel`. Each was 0.1 before 1.0.0, with the same shape. A file on
0.1 is checked against the `-0.1` schema of its kind and read beside 1.0. A
version line of its the program does not read is an error at the line. The
file is read as 1.0.0. A vocabulary on 0.1 is read with no warning, since a
vocabulary is taken whole or refused.

Pin the schema version a project is written against. A project moves to a
new meta-model version on purpose, in its own change, with
`specarch upgrade`. It reads each specification as `validate` does, with
every file it reads from. These are the implementation files, the idioms,
the records beside it and a named estate. It rewrites only what the move
names: the version lines, the first line's editor hint and the renamed keys.
It edits the text at the line and column the parser gives, so comments,
order and quoting stay byte for byte. It lists as a step left to the author
what it cannot do mechanically. That is every error the specification would
have on 1.0.0 but not on its own version. Examples are a field named
`caller` in a 0.2 file and a test a 0.1 file lacks, which `specarch derive`
writes. Others are a key given under both spellings and a file the parser
cannot read. Its other problems are `validate`'s and are not counted, so an
incomplete specification upgrades cleanly. `--dry-run` prints every change
as `<file>:<line>:<column>: <old> -> <new>` and every step, and writes
nothing. The exit status is 0 when nothing is left to the author and 1 when
a step is.

### Profiles: lean and full

`info.profile` says how much the validator demands of a first draft
(ADR-210). Left out, the profile is `full`: every demand is an error. `lean`
is for a small tool or an internal daemon. On `lean`, the relaxed demands
are exactly the tests `specarch derive` would write. A subject's success
(`test_golden_missing`, where the design gives it) and each chosen derived
case (`test_case_missing`) are warnings, not errors. One warning at
`info.profile` (`profile`) names them and says how to tighten.

| Rule | full | lean |
|---|---|---|
| `test_golden_missing`, where the design gives the success | error | warning |
| `test_case_missing` | error | warning |
| every other rule, the schema's required keys and the permission on every operation and command among them | as it is | as on full |

A permission stays required on lean. Access is closed unless granted, so an
operation without one would be open by omission. `public` and `signedIn` say
open in one word. A response's `description` is OpenAPI's own requirement,
and `summary` and `primaryKey` are what the documents and generators print
and key by. Tighten by writing `profile: full` or removing the key.
`specarch derive` writes the drafts on either profile, each into a folder of
its own under the tests stage. So `stages` lists `tests` first
(`spec/tests/derive-lean-profile`). `specarch init --profile lean <folder>`
starts a specification on lean, and `specarch help start` shows a first
entity and operation that validate.

## Design and implementation

A specification has two sides, and every fact belongs in exactly one of
them.

The **SpecArch Definition** (SDF) is the design side: the root file and
every stage folder but `implementation/`. It is neutral about language,
compiler and framework. It covers stakeholders, needs and requirements, and
entities, enums, operations, commands, events, pages, permissions and roles.
It covers algorithms with a formula or a decision table, worked examples and
pseudocode, and tests. It covers environments and who runs each, settings,
release, rollback and migration steps. It covers the handover to a customer
who runs an environment, and commissioning checks and sign-off. It covers
monitors of the live system, backup and restore, and the decisions that hold
whatever the stack.

A **SpecArch Implementation File** (SIF,
`<name>.<stack>.specarch-implementation.yaml`, root key
`specarchImplementation`) is one stack's implementation of one
specification. Under `implements` it names the root file and the
`info.version` it was written against. It holds everything that depends on
the stack and nothing else. These are the language and toolchain with
versions (`stack`) and every library with its version and licence
(`libraries`). They are the package layout, the design objects each package
implements and the packages it depends on (`layout`). They are how each
design object maps onto the stack (`mappings`, each with optional `why`,
`cites`, `origin` and `ownedBy`, below). They are the framework per
interface kind (`bindings`) and the document and code targets with folders
and settings (`targets`). They are build, test and CI commands (`tasks`),
test suites with their levels (`testing`) and excluded or overridden shipped
idioms, with reasons (`idioms`). They are real servers, hosts, ports, the
values of non-secret settings per environment, the release, the install and
what the hosts must provide (`deployments`). They are also implementation
decisions (`decisions`). The idioms SpecArch ships, under `idioms/`, apply
to every implementation file by default. An override or a project's own
idiom is a file in the `idioms/` folder beside the implementation file. It
is checked against `schema/specarch-idiom-1.0.schema.json`. `docs/idioms.md`
is the design, and `specarch idioms` lists what each file uses. Its schema,
`schema/specarch-implementation-1.0.schema.json`, has no keyword for an
entity, an operation or any other design object, so an implementation file
cannot add or change design. One specification can have several
implementation files, one per stack; the `<stack>` part of the name tells
them apart (`library-lending.go.specarch-implementation.yaml`).

A layout entry's `dependsOn`, CycloneDX's word, lists the other layout keys
the package calls, imports or links against. The technical specification
draws them as the implementation's component diagram. The marker
`components <stack>` draws it in a hand-written `specarch.md`. A name that
is no key of the layout, or the entry's own key, is an error at the entry
(`depends_on`). A cycle is not an error, since Go forbids one and other
stacks allow it. An entry without `dependsOn` says nothing of what it
depends on, and the diagram draws no arrow from it.
`extract go --implementation <file> --implementation-out <new file>` writes,
for each layout entry whose Go files it reads, the packages of the same
module they import, test files left out (ADR-133). A file outside the folder
of the module is left out too. An import of a package of the module that no
entry holds gives no dependency, and one line of the output names the
package, the entries that import it and the entry to add. A package of another
module gets no such line, also when its path starts with the path of this
module. The key of a module's
root package is `"."`. That entry stands for the root package alone, and not
for a folder that has no entry.

A binding is a technology the implementation adopts for one interface kind.
The design says whether it has anything of that kind: `paths`, `routes` or
`gateways` for `http`. It is `channels` or a `messageBroker` dependency for
`messaging`, `commands` for `cli`, `pages` for `ui`, `entities` or `views`
for `storage`. A binding whose kind the design has nothing of is a warning
at the binding, `technology_unjustified`. It is not a warning when an idiom
of the file's stacks approves the framework under `technologies`
(`docs/idioms.md`). It is also not one when the binding is decided,
`origin: decided` with `decidedIn`. The accepted decision must satisfy a
requirement and name under `alternatives` the simpler option it rejected.
The warning names what the design lacks and each way to justify the binding,
or the gaps of the decision it names. A binding on the `standard library`
adopts nothing and is not checked (ADR-231).

A deployment's server may say what it is and what runs on it, for the
deployment diagram (ADR-136):

    servers:
      - { name: api, url: "https://library.example", runs: { packages: [internal/api] } }
      - { name: db, kind: database, url: "postgresql://db.internal:5432", runs: { targets: [sql] } }
      - { name: bus, dependency: eventBus, url: "amqps://bus.internal:5671" }

`name` is kebab-case and unique within the deployment. `kind` is one of
`service`, `database`, `messageBroker`, `proxy` and `fileStore`, the
dependency's words where the thing is the same. A `service` is a host that
runs this implementation's packages, and a server with no kind is one.
`runs` lists layout keys under `packages` and target keys under `targets`.
`dependency` names the design's dependency that the server is in this
environment. It is then drawn as that dependency and says no `kind` or
`runs` of its own. Each of these is checked at the entry under the rule
`server`. They are a name used twice, a package or target the file lacks,
and packages on a server not of kind `service`. They are also a `kind` or
`runs` beside `dependency`, and an undeclared dependency. The technical
specification and the deployment guide draw a deployment once one of its
servers uses a key; a deployment without them renders as before.

Three more keys say the network (ADR-137): `zone` on a server, `listens` on
a server and `links` on a deployment. `zone` is IEC 62443's word, a
kebab-case name for servers that share security requirements. Each `listens`
entry is a `port` and the `protocol` on it. Each link is a firewall rule in
NIST SP 800-41's form, `from` a named server `to` a named server. It gives a
`port` the target listens on, and a `description` when the reason is not
plain. A link the other way is another link.

    servers:
      - { name: api, url: "https://library.example", zone: application, listens: [{ port: 8080, protocol: http }], runs: { packages: [internal/api] } }
      - { name: db, kind: database, url: "postgresql://db.internal:5432", zone: data, listens: [{ port: 5432, protocol: postgresql }], runs: { targets: [sql] } }
    links:
      - { from: api, to: db, port: 5432 }

A link is an error at the entry (`link`) when it names no server of the
deployment or joins a server to itself. So is one that names a port the
target does not listen on. Once a deployment declares `links`, the validator
runs the firewall check and warns at a server (`link_missing`). Its packages
implement an operation or job that calls a dependency, or uses a channel a
dependency carries. It has no link to the server that is that dependency in
the deployment. It also warns at a server whose packages implement an
entity, or a job that reads or writes one. Such a server has no link to the
database server that runs `sql`. An open must question that blocks the
deployment's environment (`#/environments/production`), the `environments`
section or the `deployment` stage holds the warning. The `link` errors stay
(ADR-172). The package that implements a job places it
(`implements: ["#/jobs/markOverdue"]`). The documents then draw the
deployment as its network. They draw a subgraph per zone and an edge per
link with its port and the target's protocol. They draw the dependencies no
server is apart. The marker `network <deployment>` draws it in a
hand-written `specarch.md`. The handover document prints the links and the
ports before the infrastructure's sentences, which say what the keys do not.

Pointers from an implementation file into its specification are JSON
pointers from the merged document's root: `#/entities/Loan`,
`#/commands/validate`, `#/paths/~1loans/post`. Write a `/` inside a key as
`~1`. The validator checks that `implements` names the root file at the same
`info.version` and that every pointer resolves. So every implementation of a
design notices its change.

Targets read the specification for the design and the implementation file
for the target choices. These are which folder a target owns, the settings
of its code generator and the type a decimal maps to.

An operation's mapping may hold under `handler` what its handler does, as
`specarch extract go` read it from the code (ADR-144). It holds the commit
read, the depth followed and `functions`. The handler comes first, then each
function of the same code its steps reach. Each has its name, file, first
and last line, `steps` and `source` at that commit. Each line is without
trailing spaces and tabs and without the first line's indentation. A step
has an `id`, a `kind`, its `text` in plain words, its `file`, `firstLine`
and `lastLine`. An `id` is `s` and its number in the order written. The
kinds are `input`, `branch`, `choice`, `loop`, `database`, `transaction`,
`call`, `external`, `response`, `return` and `statement`. Its kind adds
keys: `parameter`; `then` and `otherwise`; `cases` of `when` and `steps`;
`body`; `table`, `access` and `transaction`; `function` or `stopped`;
`dependency`; `status` and `problem`. The record is implementation because
what a handler does on one stack is that stack's; the design says what the
operation answers. The technical specification draws each function as a
flowchart whose nodes carry the steps' ids, with the source under it. The
validator warns `handler_source` when a record's source no longer matches
the cited file at the function's lines. It reads the file from the
specification's root through the code source's `url`.
`specarch extract go --implementation-out` writes the records into a
fragment, after the mapping of each table that the code declares. Given
`--implementation`, it prints how each handler's steps changed since the
file's record.

Another stakeholder may own an element, such as a table another team keeps
or a route another service answers behind the same gateway. Its mapping
marks it with `ownedBy`, naming a stakeholder of the specification:

```yaml
mappings:
  "#/entities/Book":
    target: table books
    ownedBy: catalogue-team
```

The specification still describes the element. Validate, diff, gaps, the
documents and the generation gate read it as any other. So do the generated
tests, which check the running system. No generator that builds code or data
writes it, nor anything under its pointer. An element that refers to it,
such as a foreign key or a schema reference, still does. The mark is per
mapping because the parts another team owns are rarely a whole file. It sits
in the implementation file because who builds what is one implementation's
choice, not design (ADR-046). An `ownedBy` that names no stakeholder is the
error `stakeholder`.

The stakeholder list is confirmed complete by a role, not by a rule
(ADR-234). Until the root holds `stakeholdersComplete`, validate warns
`stakeholders_unconfirmed` at the list. Every generated document and the
site overview carry a banner under their title, and `specarch approve` warns
and goes on. Writing order stays free, so you write the needs, the design
and the rest before you confirm the list. Once nobody with an interest in
the system is missing, the stakeholder who confirms it writes, beside the
stakeholders:

```yaml
stakeholdersComplete:
  by: library-board
  date: "2026-09-15"
  source: desk-interview
```

`by` is a stakeholder (`stakeholder`). `source`, when given, is a declared
source (`source`), checked as a decision's `decidedBy` and `cites` are. A
confirmation taken where no declared source records it leaves `source` out.
A must question that blocks the stakeholders holds the warning and the
banner alike. The gap is then already asked about and the documents name the
question. A specification that lists no stakeholders is told to list them
first, since `by` names one of them. A file on a meta-model before 1.0.0 has
no `stakeholdersComplete` in its schema. So it gets neither the warning nor
the banner. Its `meta_model_version` warning already tells it to upgrade.
The key is the refinement's own record, not an element of the system. `diff`
and the comparison leave it out, and origin tracking asks it for no origin.

### The intent

A specification says why the system is built and what counts as success
before anything else (ADR-242, ADR-244). It says so in four optional
sections of the requirements stage. These are the business requirements of
ISO/IEC/IEEE 29148 (9.3) and section 1 of arc42:

```yaml
problem:
  statement: Members cannot see which books are on the shelf, so a third of the visits end without a loan.
  stakeholders: [member, librarian]
  today: 31 percent of visits counted at the desk in March end without a loan.
goals:
  GOAL-1:
    statement: Fewer visits end without a loan.
    measure: Share of visits counted at the desk that end without a loan.
    baseline: 31 percent (March 2026)
    target: 15 percent
    by: 1.0.0
    priority: must
    status: accepted
    measuredBy: [visits-without-loan]
outOfScope:
  OUT-1:
    statement: Members cannot reserve a book online.
    why: Reservations need a hold shelf the library does not have.
    until: 2.0.0
    needs: [NEED-7]
qualityGoals:
  QG-1:
    rank: 1
    quality: functional-suitability
    statement: A loan shown as returned has been returned.
```

- `problem` is one object; its `stakeholders` are stakeholders
  (`stakeholder`) and its `cites` citations, as on every element.
- A goal is the owner's outcome for the whole system, not one stakeholder's
  need. `measure`, `baseline` and `target` are plain sentences with a number
  and its unit (Planguage). `by` is a release as a requirement's `release`
  is (`record_ref`). `status` is proposed, accepted, met or dropped, and
  `measuredBy` names the monitors that read it (`monitor`). A need names the
  goals it serves under `goals` (`goal`), so the chain is goal, need,
  requirement, design element, test.
- An out-of-scope entry is a boundary decided before anyone asks. `until` is
  the release it may come back in (`record_ref`). `needs` lists the needs it
  rules out (`need`), which keep their own status.
- A quality goal's `quality` is a characteristic of ISO/IEC 25010:2023. The
  characteristics are functional-suitability, performance-efficiency,
  compatibility, interaction-capability, reliability, security,
  maintainability, flexibility and safety. Its `rank` is the order that
  decides a trade-off, and `requirements` the quality requirements that make
  it concrete (`requirement`). A decision names the quality goals it weighed
  under `weighs` (`quality_goal`).

Every rule about the intent is a warning, at the entry and in the problems
file. `problem_missing` is requirements and no problem, anchored at the
requirements and held by a must question blocking the problem. It does not
apply on a meta-model before 1.0.0. `goal_unmeasured` is an accepted goal
without `measure` or `target`. `goal_unserved` is an accepted goal no
accepted need names. `need_without_goal` is an accepted need naming no goal,
only once a goal exists. `scope_conflict` is an accepted requirement
refining a need ruled out. `quality_goal_rank` is two quality goals of one
rank. On the lean profile, `specarch gaps --next` asks a missing problem
first instead of warning `problem_missing`. It asks a missing problem and
then an unmeasured goal first on every profile. `specarch init` writes the
problem, the goals and what is out of scope from `--problem`, `--goal` and
`--out-of-scope`, or asks for them on a terminal. `specarch document intent`
writes them as one page, and the techspec opens its first chapter with them.
The traceability matrix gains a Goals column once someone writes a goal.

### The interface boundary

In short, design holds what clients need. It goes in the specification. If
only the people building or running one particular implementation need it,
it goes in the implementation file.

| Specification (design) | Implementation file (one stack) |
|---|---|
| the kind of interface: HTTP (`paths`), messaging (`channels`), command line (`commands`) | the framework binding: router, middleware, how handlers implement the generated interface; the CLI library |
| the fixed routes beside the operations (`routes`): the application's document with its content security policy, a folder of files, a health check, each with its path, permission and caching | the HTML template, the folder on disk, how the nonce is put on the elements, the health probe's checks |
| operations with operationId, method and path; parameters, request bodies, responses with schemas, status codes and error shapes | code-generator configuration: package names, strict-server mode, `x-oapi-codegen-*` extensions, protoc plugins |
| channels and messages | the messaging client and its settings |
| commands, arguments, options and exit codes | |
| the permission each operation, command and page needs; roles | |
| environments, what each is for and who runs it; the settings and which are secret; release, rollback, backup, restore and migration steps; the handover to a customer who runs an environment | servers, hosts, ports and the values of the non-secret settings per deployment; the exact commands; how a release is built (the task, the base images by digest, the software bill of materials), how it is installed and what the hosts must provide |
| the commissioning checks and the sign-off | |
| the monitors: what is measured, in which environment, and the objective | the tool that measures, how, and where an alert goes, per monitor in each deployment |

A standalone `openapi.yaml` or `asyncapi.yaml` is made from the
specification. It is never a third source kept by hand.

Both schemas enforce the boundary. The specification schema refuses
extension keys that name one implementation. These are `x-oapi-codegen-*`,
`x-go-*` and the other language prefixes. They are also `x-server`,
`x-host`, `x-port`, `x-deploy`, `x-router`, `x-framework` and the rest of
the schema's `stackSpecificKey` pattern. The implementation schema is closed
and has no design keyword. The validator reports each case with its own
rule, `stack_key` or `design_key`. Other interface kinds (gRPC, file
exchange, a serial protocol) have no keyword yet; they are items in
`docs/roadmap.md`.

### No change log inside a file

A specification or implementation file says what is true now. Text such as
"previously", "changed from", "updated on" or "new in" does not belong in a
description. A project's history lives in its own history files and in git.
Version fields stay, because they describe the current file. The validator
warns on the most common change-log phrases (`change_log`).

## Why, citations and origin

Every element at every stage may carry three optional fields, the same
everywhere:

- `why`: the rationale in plain words, why the element is the way it is
  and what was concluded. A document renders it as an Insight next to the
  element.
- `cites` is a list of citations. Each names a `source` declared in the root
  file, the `clause` where relevant, and what the source `says` that applies
  here. Or, in place of `source`, it names a `record` with `says` and no
  `clause`. A `record` is the communication record beside the specification
  of what a stakeholder said. `record_cited` checks it exists and is an
  answer or information. A document renders each as a Note under the
  Insight.
- `origin`: how the element is known. `stated`: a source says it, and
  `cites` names the source and where in it (`origin_citation` otherwise).
  `inferred`: it was concluded from evidence, and `why` says from what
  (`origin_reason`). `decided`: a stakeholder settled it, and `decidedIn`
  names the accepted decision (`origin_decision`). An element without
  `origin` was written spec-first. A specification built from sources says
  `tracksOrigin: true` in `info`; the validator then warns for every element
  of a section without an origin (`origin_missing`). A section that is one
  element is warned of once, at the section. These are `problem`, `caller`,
  `tenant`, `securityEvents`, `session`, `signIn`, `release`, `rollback`,
  `handover`, `signoff`, `backup` and `restore`. What is inside it, such as
  the properties of `caller`, inherits its origin. `theme` and
  `accessibility` have no `why`, `cites` or `origin`, so they are not warned
  of. A document renders the origin as one line, **Origin:**, before the
  Insight. `docs/refinement.md` is the design.

An Insight is one paragraph that starts with **Insight:**, a Note one that
starts with **Note:** and reads "From <title>, <edition>, clause <clause>:
<what it says>", with the source's URL after it when there is one. They
follow the description of an element that has its own heading. An element
shown as a row of a table gets them after the table, labelled with the
row's name: **Insight on LIB-5:**. A document whose Notes cite sources ends
with a Sources table of exactly those. The traceability matrix names
elements by ID only, so it carries none.

Declare sources once under `sources` in the root file, keyed by kebab-case
name. Each has its `kind`, `title`, `edition`, `author`, `date` and `url`.
The kinds are standard, regulation, document, interview, system and code.
For an external tracker they are requirement-set, change-set or defect-set,
each with its `prefix`. A source has `givenOutside: true` when the system's
owners gave it to outside parties. Examples are a published interface or a
contract. Then `specarch merge` asks a `must` question about an element only
it or only the code has. A source not in English has `language`, a BCP 47
tag such as `de`. The tag names the vocabulary that reads its words
(`docs/vocabularies.md`). A citation of an undeclared source is refused
(`source`). When the source lists its `clauses`, a citation that names no
clause is a warning (`source_clause`). So is one not listed or part of a
listed one. A `system` is a running system that someone observed. `code` is
a system's source code, read at the commit its `edition` names. A citation
of it names a file and line, or a package and function, as its clause. A
source may list its `clauses`, each with a `title`: the numbered sections of
a document, or the files and folders of code. `specarch gaps` then shows
which elements each clause produced and which clauses produced nothing. A
citation falls under the longest listed clause it equals or starts with,
followed by a dot, a colon, a slash or a space. `docs/from-sources.md` is
the procedure that uses them. Decisions keep their context, decision and
consequences. The context is what was true and at stake. `why` is the
reasoning that led from it to the decision. A decision that answers open
questions names them under `answers` and the deciding stakeholder under
`decidedBy`. That role must be a stakeholder of the specification
(`stakeholder`). Declare an answer given in words as a source of kind
`interview` with its date. It may carry `at`, the instant it was held with
its offset, and `participants`, the roles present. Or the answer is a
communication record, written by `specarch log`, that the decision cites
with `record` (`specarch decide --record`, ADR-220). A decision that answers
a question only in part names the questions it raised under `opens`. A
decision names the earlier decisions it rests on under `restsOn`, by ID.
Each must be a decision of the specification (`decision`). The chain may not
come back to the decision itself (`decision_cycle`). A decision not itself
superseded that rests on a superseded one is a warning naming the successor
(`decision_superseded`). The successor itself gets no warning. Never edit a
decision into a different decision. A change is a new record that rests on
what still holds and supersedes the old one. The old one says
`status: superseded` and names it under `supersededBy`.
`specarch decision why <ID> <folder>` prints the chain a decision rests on,
earliest first. `specarch decision rests <ID> <folder>` prints the decisions
that rest on it, nearest first, one per line after a summary line. A
decision names under `alternatives` the simpler options it considered and
did not take. Each is an `option` with `why` it was not taken, after MADR's
considered options. A decision that justifies a binding the design does not
need names at least one (`technology_unjustified`, ADR-231).

## Verified elements

An element may say who read it and found it right, and when, under the
keyword `verified` (ADR-262):

    decisions:
      ADR-7:
        verified: { by: system-analyst, name: "Alex Example", at: "2026-12-25T23:50:00+07:00", text: "4c6b29bc4db8" }
        title: ...

This line is a tick. It has four fields, and all of them are required:

- `by`: the role, a stakeholder by key. Another key gets a warning
  (`verified_by`).
- `name`: the name of the person.
- `at`: the date and time, with the time zone.
- `text`: the digest of what the person read. It is the first 12
  hexadecimal digits of the SHA-256 of the element in the canonical JSON of
  RFC 8785, without `verified` and `x-verified`. The element is the one that
  `specarch model` prints. So a comment, the order of keys or a quoting
  style does not change the digest.

`verified` is a list when more than one role verified the element, one tick
per role. An element is `info`, each entry of a section of named entries,
each section that is one object, and each operation of a path. A relation, a
constraint, a message and a nested menu entry are not elements: the tick of
their element covers them. A file under `implementation/` has no ticks.

`specarch verify --by <role> --name <person> <folder>` writes the ticks, of
every element or of each one that `--element` names by its pointer.
`--undo` takes them out. Nothing else in a file changes. When an element
changes after its tick, `specarch validate` warns `verified_changed`: the
person reads the element and verifies it again. An element with no tick gets
no warning. `specarch gaps` and the questions document count the elements
verified, changed and not verified, and list them. When a part of the
specification could not be read, the count says that it leaves it out. A
tick is not part of what is approved or locked, so it voids no approval and
no scope lock. `specarch diff` does not compare ticks. `specarch upgrade`
renames an `x-verified` that holds a tick to `verified`.

## Risks

A risk is what can go wrong with the project or with the design. The section
`risks` of the requirements stage holds each one, keyed `RISK-` and a number
(ADR-263):

    risks:
      RISK-2:
        statement: A late fee is wrong by a cent.
        effect: A member pays too much, and the library loses the trust of its members.
        mitigations:
          - statement: The system carries each amount as a decimal string and never as a float.
            decision: ADR-002
        watch:
          - statement: The library board compares ten fees with the policy sheet each year.
        scenario:
          - The librarian waives the difference and tells the member.
          - The library's IT staff find each other loan with a wrong fee.
        status: reduced
        from: [LIB-5]
        likelihood: low
        impact: high

- `statement` says what can go wrong, and `effect` says what can happen
  then. Both are required, and so is `status`.
- `mitigations` lists what is done against the risk. An entry can name the
  `decision`, `requirement`, `test`, `monitor` or `job` that does it.
- `watch` lists how the risk is watched and how often. An entry can name a
  `job` or a `monitor`.
- `scenario` lists the steps to take when the risk happens, in order. It is
  not a scenario of the section `scenarios`.
- `from` lists the decisions, assumptions, constraints and requirements that
  the risk comes from.
- `acceptedBy` names the stakeholder who accepts the risk.
- `likelihood` and `impact` are `low`, `medium` or `high`.

| Status | Meaning |
|---|---|
| `open` | nothing works against the risk yet |
| `reduced` | the mitigations work, and the risk is smaller |
| `accepted` | a stakeholder takes the risk as it is |
| `closed` | the risk can no longer happen |
| `happened` | the risk became real; `defects` or `changes` names the record |

A decision names its risks under `risks: [RISK-2]`, so its consequences do
not repeat them. An implementation file holds no risks.

Each gap of a risk is a warning, because people must read a risk with a gap
too:

| Rule | Warns when |
|---|---|
| `risk_scenario` | a risk has no scenario |
| `risk_unmitigated` | an open risk has no mitigation |
| `risk_accepted_by` | an accepted risk names nobody in `acceptedBy` |
| `risk_reference` | a mitigation, an entry of `watch` or of `from`, or a decision's `risks` names an element that does not exist |
| `risk_from` | `from` names a superseded or deprecated decision, or a rejected or retired requirement |
| `risk_happened` | a risk that happened names no defect and no change request |

An `acceptedBy` that is no stakeholder is an error (`stakeholder`). So is a
defect or a change request that is no record (`record_ref`).

The tick of a risk, `verified`, says that a person read the risk and
promises to do what it plans. `specarch gaps`, the chapter Risks of the
requirements document and of the technical specification, and the document
target `risks` show `!` at a risk with no tick. They show it too at a risk
that changed after its tick. `specarch verify --element '#/risks/RISK-2'`
writes the tick, and the tick takes the `!` away. The documents then need
to be written again.

`info.refusesOpenHighRisks: true` makes `specarch approve` refuse a
specification with an open risk of high impact. The default is false.
`specarch upgrade` changes the extension `x-risks` to `risks`.

## Principles

A principle is an idea that the design and the code follow. The section
`principles` of the design stage holds each one, keyed by a kebab-case name
(ADR-264):

    principles:
      one-source:
        name: One source for one fact
        statement: Each fact stands in one place, and each other place reads it there.
        rules:
          - statement: A list is read from its table.
            design: The list of loans reads the table of loans.
            code: No package keeps a copy of the loans.
            check: { test: list-the-loans }
            restsOn: [ADR-004]
        why: Two copies of one fact differ after the first change.

- `name` is what people call the principle. `statement` is one sentence with
  the idea. `rules` lists its rules in order. All three are required.
- A rule has a `statement`, and says how this design follows it (`design`),
  what it means for the code (`code`) and what checks it (`check`). All four
  are required. A rule that lacks one of them is an error at the rule
  (`schema`).
- `check` has one key. `program` names the program that checks the rule.
  `test` names a test of the section `tests`. `review` says which review
  reads for it.
- `restsOn`, at a principle and at a rule, lists the decisions that it rests
  on.

A `test` that does not exist is an error (`principle_check`). So is a decision
in `restsOn` that does not exist (`decision`). A superseded decision there is
a warning (`decision_superseded`).

The technical specification shows the principles in chapter 1, under Working
principles, as one table with a row for each rule. `specarch plan --brief` and the handover document give each rule,
what it means for the code and what checks it, because their readers write
code. An implementation file holds no principles.

An incomplete principle stays in each of these. A principle with no rules has
one row or one line, with its name and its statement, and it says that no rule
is written. A part of a rule that is not written says `nothing named here`. In
a document for everyone, a rule that an internal test checks says `an internal
test`.

## Change records

Describe a change for review as a list of departures and then one record for
each decision it makes (`docs/principles.md`, A change carries its reason).
The form holds wherever a change is put to a reviewer: a commit message, a
pull request, a change request's analysis. It is not a keyword of the
meta-model.

Departures come first: every way the change differs from what was asked,
something left out, added or done differently, one line each with the
reason. A change with none says so in one line.

A decision that is a real fork, with another reasonable way to go, is a
record with five keys in this order:

- `goal`: what the change accomplishes, in the asker's terms.
- `why`: why this way: the alternative considered and why it lost. It is
  the same key, with the same meaning, as the `why` of an element and of
  a decision record.
- `where`: the entries the change touches, by ID or name, or by file and key.
- `proof`: how it was shown to work: the check, test or command run, and
  its result.
- `undo`: how to take it back, and what taking it back costs.

```text
goal: a member sees only their own loans
why: a row policy on the member role, not a filter on each operation;
  the filters are each simpler, but one forgotten filter shows every
  loan, and a row policy holds for every operation at once
where: role member, rowPolicies on Loan
proof: specarch validate passes; the design test member-sees-own-loans passes
  and its red case, a member reading another member's loan, is refused
undo: remove the member role's rowPolicies entry; no stored data depends on it
```

An obvious choice, one with no other reasonable way to go, is one line:
where, then what it does.

```text
Loan.lateFee: a decimal carried as a string, as every money amount in the specification
```

A decision that outlives the change, one later work builds on, becomes a
decision record under `decisions` (Why, citations and origin). It rests on
the decisions it builds on under `restsOn`. The change record's `why` names
it by ID instead of repeating it, so a reason has one home.

## Delivery modes

A specification names its delivery mode in `info.deliveryMode`: `scrum` for
a product the team owns, or `waterfall` for a client project. The key has no
default, and a specification without it gets the warning
`delivery_mode_missing`. Both modes use the same specification files and the
same trace. Only the process records differ. A scrum project keeps cycle
records in `records/cycles/`. A waterfall project keeps gate sign-off
records in `records/gate-signoffs/` and change requests with `waitsFor` and
`lockedFiles`. Every check of a mode is a warning. `docs/delivery-modes.md`
gives the design (ADR-259, ADR-260), and
`docs/implementation-notes/delivery-modes.md` gives the method.

## Open questions

Do not invent what the sources do not say and do not leave it blank. It is
an open question, in the section `questions`, the one section every stage
folder may hold. Write a question in the folder of the stage it is about.
Put it beside the elements it blocks, as `questions.yaml` or under a
`questions/` sub-folder. Under `tests/` and `implementation/`, whose other
entries are folders, it is a file directly there. A stage with no folder has
its questions in the root file.

    questions:
      Q-12:
        question: What is the loan period for a reference copy?
        kind: decision
        priority: must
        blocks: ["#/entities/Loan/properties/dueOn"]
        decidedBy: head-librarian
        options: ["14 days, as for an ordinary copy", "Reference copies are not lent"]
        consequences:
          "14 days, as for an ordinary copy": Reference copies leave the building like any other; the lending rule needs no new case, and a lost reference copy is a gap on the shelf until it is replaced.
          "Reference copies are not lent": The desk refuses a reference copy and the lending rule gains a check on the copy's kind; members read it in the room, and the copy is always there.
        why: The policy sheet gives periods for ordinary copies only.

Each question says what is asked and its `kind` (`decision`, or `material`
to provide). It says its `priority`: `must` (what it blocks is undefined),
`should` (inferred, to confirm) or `could` (nothing waits). It says what it
`blocks`: a stage, a section, or a pointer to an element or one of its keys.
It says who decides (`decidedBy`, a stakeholder key) and the `options` when
the answer is a choice. It says `consequences`: what follows from each
option, keyed by the option's exact `options` text. Each entry says what
changes, what it costs and what it makes easier or harder later. It says
what is hard to undo and who is affected (ADR-255). Write them once, beside
the question, so whoever puts it explains every option the same way.
`specarch gaps --next` prints them under each option. Never ask the person
to choose an option by its ID alone (`specarch help asking`). validate warns
at an option of a `must` or `should` decision question with no entry. An
entry that names no option of its question is an error at the entry
(`question_consequences`). A question a reader asks about code checked
against the specification also says its `certainty` (ADR-144). `certain`
means the code as written cannot work or disagrees with the specification.
`suspected` means a run or a person must confirm it. The problems file, the
SARIF log and the documents show it beside the priority and the kind. The ID
is an upper-case prefix of one or more letters, a dash and a number.

The question is the one licence for an element to be incomplete. A `must`
question covers a required key missing at or under the pointer it blocks.
The validator then reports neither it nor the warnings about that element,
and the idiom checks skip it. `specarch gaps` lists the missing keys under
the question. A pointer to an element covers what is missing at or under it.
That holds for an element written in part, such as a field with its width
and no `type`. It also holds for one known only by name, such as an entity
or field written as an empty mapping and blocked by pointer. A pointer to
one absent key, such as `#/workflows/<name>/trigger`, covers that key alone.
When the key's value decides what else the element needs, block the element.
Examples are a field's `type` or a constraint's `kind`. A pointer may go as
deep as the keys exist, with at most the last one missing. It may go into an
element's own `x-` block (`#/pages/<name>/x-form/defaults/amount`). A
pointer goes into a root `x-` block as into an element
(`#/x-form/values/amount`, ADR-217). Such a block is about no stage. So its
question may sit in any file, and `specarch gaps` lists it after the stages,
under Extension blocks. SpecArch still gives no `x-` key a meaning: the
question holds the key as unknown, and nothing else reads it. Coverage also
applies to a permission no role grants when the question blocks that
permission. It applies to a response that names no problem while problem
types are declared, when the question blocks its problem. It applies to a
schema or view named like an entity, or a schema like a view, when the
question blocks it. `specarch merge` writes and asks it that way (ADR-132).
Nothing else is covered: a wrong value beside the gap is still an error, and
a `should` question covers no missing key.

The validator checks that every `blocks` entry resolves (`question_block`).
It checks that a question sits in the stage of what it blocks and blocks one
stage (`question_stage`). It checks that `decidedBy` is a stakeholder
(`stakeholder`). It checks that no accepted decision `answers` a question
still present (`question_answered`). It checks that every question a
decision `opens` is open or answered, and not one that decision answers
(`question_opened`). `validate` counts the open questions in its summary
line and lists none. `specarch gaps` and the document `questions` list them
by stage, with what each holds up and which outputs are ready, drafts or
waiting. Each output's questions are counted per stage with the first three
named. A question of kind `material` asks a stakeholder to provide something
to read rather than to decide. So both list it in a group of its own,
Material to provide, with whom it is needed from. They count it apart from
the decisions each stakeholder must take. A question is removed when it is
answered; the answer is a decision with `answers` and `decidedBy`, and the
elements it settled carry `origin: decided`. A decision that answers a
question only in part keeps the open half as its own question and names it
under `opens`. `gaps` shows that question with the decision that opened it
and the questions it answered, back along the chain.

## The writing standard

The text of a specification follows Simplified Technical English by
default, in the style of ASD-STE100 (ADR-256). People who decide on a
specification read it, and many of them read English as a second language.
Short, plain sentences make each decision faster to take and harder to
read wrongly. SpecArch writes the rules here in its own words. It does not
copy the ASD-STE100 text or its dictionary, which has its own licence.

The rules:

- Write up to 20 words in a sentence of an instruction, and up to 25 words
  in a sentence of a description.
- Put one idea in each sentence.
- Use the active voice and the simple present tense where possible.
- Use the imperative for an instruction: "Close the loan", not "The loan
  should be closed".
- Write the articles (a, an, the).
- Use one word for one thing, and the same word each time.
- Do not use idioms, slang or figures of speech.
- Use a list or a table for steps, choices and comparisons.
- Keep technical names exactly as the code and the tools write them.

### What the validator finds, and what a person judges

The rule `writing_standard` reads the prose of a specification: the keys
`description`, `summary`, `statement`, `definition`, `acceptance`,
`context`, `decision`, `consequences` and `why` hold a description. The
`action` and `check` of a step hold an instruction. A step is one of a
procedure such as `release`, a migration's `steps` or `rollback`, a check, a
monitor's `response` or a dead-letter queue. A flow step's `action` is the
label of an action on a page, so it is not read. The keys under
`valueDescriptions` are the values of an enum, so the texts there are not
read either. A name, a title, a message that a user sees and a formula are
not read. The rules do not read data: the examples of an algorithm, a
mapping or a field, the `when` and `then` of a decision rule. They also skip
the `default` and `const` of a field and the `$value` of a design token.

| Rule | Found by the validator | How |
|---|---|---|
| Sentence length | yes | It splits the text into sentences and counts the words of each. |
| Active voice | in part | It finds a passive that names its agent with "by", such as "is read by". A passive without "by" ("the record is kept") is often the plainest way to state a rule, so a person judges it. |
| No idioms | in part | It finds an idiom from a short closed list, such as "on the fly". Other idioms and figures of speech are for a person to find. |
| One idea in each sentence | no | A person judges it. |
| One word for one thing | no | A person judges it; the glossary names the words of the domain. |
| The articles, the imperative, the simple present | no | A person judges it. |
| A list or a table for steps | no | A person judges it. |
| Technical names exactly | no | A person judges it. |

How the validator reads a text:

- A sentence ends at a full stop, a question mark or an exclamation mark,
  also before a closing bracket or quote, straight or curly. An abbreviation such as "e.g."
  ends no sentence, and neither does the dot inside a version number.
- A heading is a sentence, a list item starts one, and the lines of one
  paragraph join into one.
- Fenced code and table rows are left out. A code span counts as one word.
- A span in double quotes, straight or curly, is a mention, not a use. The
  passive and idiom rules do not read it, but its words still count. A full
  stop inside the span ends no sentence; one just before the closing quote
  ends the sentence that holds the quote.

Every finding is a warning, never an error. A text that breaks the
standard is still read whole, the specification stays valid, and the exit
status does not change. The validator gives one warning per text, at the
text's line. The message names each rule that the text breaks, sentence by
sentence, for example `sentence 2 has 31 words, more than 25 for a
description`.

### Indonesian text: Bahasa Indonesia Teknik Sederhana

A specification written in Indonesian follows Bahasa Indonesia Teknik
Sederhana, the standard `bits` (ADR-258). It is the Indonesian counterpart
of Simplified Technical English, written for how Indonesian engineers speak.
Popular English terms such as deploy, requirement and review stay in the
text. The standard lives in its own folder,
`standards/bahasa-indonesia-teknik-sederhana`, with its rules in Indonesian
(`ATURAN.md`), its term list (`ISTILAH.md`) and its check. The folder can
move to a repository of its own.

The validator finds a sentence over 20 or 25 words and a passive with di- or
ter- that names its agent with "oleh". It finds, from closed lists, an
idiom, a filler phrase or a stiff translation of a technical term. It also
finds more than two "yang" in one sentence and a long chain of nouns. A
passive without "oleh" is normal Indonesian and is not flagged. It reads a
text as the ste check does: the same keys, sentences, code spans and quotes.
Each finding is in Indonesian, inside the same English warning:

```text
warning: writing_standard: the text breaks the writing standard bits: kalimat 1 pakai pasif dengan oleh ("dikirim oleh"); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting; tulis kalimat pendek, satu ide per kalimat, or set info.writingStandard to none
```

### Choosing the standard, or turning it off

`info.writingStandard` names the standard: `ste`, the default, `bits` for
Indonesian text, or `none`, which stops the check. A specification with text
in both languages gives a list, `[ste, bits]`. The validator then checks
each text by one standard. It counts the common words of each language in
the text, and the language with more of them wins. On a tie, the first
standard in the list wins. An estate file has its own `info.writingStandard`
for its own description and the descriptions of its modules. A module's
specification sets its own, because the validator also reads a module
without its estate; the estate's value does not pass down.

```yaml
info:
  title: Library lending desk
  version: 0.4.0
  writingStandard: [ste, bits]
```

## YAML layout

Top-level keys appear in this order, which is life-cycle order. A target
does not care; a reader does. In a tree, each section is in its stage's
folder and only the first four are in the root file.

1. `specarch`, `info`, `stages`, `sources`
2. `problem`, `goals`, `outOfScope`, `qualityGoals`, `stakeholders`, `stakeholdersComplete`, `needs`, `requirements`, `glossary`, `assumptions`, `constraints`, `risks`
3. `principles`, `enums`
4. `entities`
5. `permissions`, `roles`, `session`
6. `paths`, `routes`
7. `commands`
8. `channels`, `dependencies`, `jobs`, `processes`, `gateways`, `workflows`, `errors`
9. `pages`, `menus`, `flows`, `scenarios`
10. `algorithms`
11. `tests`
12. `decisions`
13. `environments`, `configuration`, `release`, `rollback`, `migrations`
14. `checks`, `signoff`
15. `monitors`

Inside an entity: `description`, `type`, `namespace`, `properties`, `required`,
`primaryKey`, `relations`, `constraints`, `stateField`, `transitions`,
`satisfies`, `why`, `cites`. Fields appear in form order: identity first,
then the fields a person fills in, then the fields the system sets.

Short objects are written on one line with flow style:
`{ type: string, format: uuid, readOnly: true }`. Anything with a
`description` longer than a few words goes block style. Prose longer than one
line uses a literal block (`|`).

Always quote three values, because YAML would otherwise read them as
something else. They are dates (`date: "2026-10-07"`, else a timestamp),
decimal amounts (`"0.50"`, else a float), and flow-style strings containing
a comma, a colon or a question mark. The schema rejects the unquoted forms,
so the mistake is caught, but it is better not to make it. A `says` or
`statement` with a comma in it is written in block style or in double
quotes.

### Names

| Thing | Case | Example |
|---|---|---|
| entity, enum, message | PascalCase | `Loan`, `LoanStatus`, `LoanCreated` |
| field, relation, algorithm, operationId, input, setting | camelCase | `dueOn`, `createLoan`, `dailyRate` |
| enum value | snake_case | `set_null`, `overdue` |
| namespace of an entity | snake_case | `lending` |
| constraint of an entity | snake_case, prefixed with the entity | `loan_due_after_loaned` |
| permission | dotted lower-case, `area.verb` | `loans.create` |
| role, page, stakeholder, source, environment, migration, check, test, principle | kebab-case | `librarian`, `members-list`, `iso-29148`, `production` |
| channel | dotted lower-case | `loan.lifecycle` |
| command | kebab-case words separated by spaces | `validate`, `document techspec` |
| command argument, option | kebab-case | `paths`, `out` |
| decision | `ADR-` and three or more digits | `ADR-001` |
| requirement, need, assumption, constraint | an upper-case prefix, a dash and an ID | `LIB-5`, `NEED-1`, `ASSUME-1`, `CON-1` |
| risk | `RISK-` and a number | `RISK-1` |
| glossary term | as written | `late fee` |

The schema enforces these patterns. Targets rely on them to derive names in
the output (table names, URL segments, constant names) without a mapping table.

A field keeps its camelCase name in the specification however the interface
writes it. An API whose JSON names its properties in snake_case says so
once, with `info.wireNames: snake_case`. Then every property of every
entity, view, body, parameter schema and message payload goes on the wire in
snake case. For example `loanedOn` is `loaned_on`, and `userID` and `userId`
are both `user_id`. The validator refuses two properties of one object that
would meet there (`wire_name`). A parameter's name is written as it is on
the wire, and is not mapped (ADR-062).

A role keeps its kebab-case name in the specification in the same way. A
system whose token roles claim and permission tables write a role in upper
snake case says so once, with `info.roleNames: upper_snake`. Every role then
goes on the wire as its name in capitals with each hyphen an underscore
(`desk-supervisor` is `DESK_SUPERVISOR`). The validator refuses two roles
that would meet there (`wire_name`, ADR-099).

In SQL, a table is the entity's name in snake case (`LoanStatus` is
`loan_status`), unless the implementation file's mapping names it
(`target: table loans`). A table of an entity with a `namespace` stands in
it, and each statement writes the full name, `lending.loans`. The names of
its constraints, indexes and policies are made of the table's own name. So
the mapping of an entity with no `namespace` names no schema. A
column is the field's name in snake case (`dueOn` is `due_on`). A primary key is `pk_<table>` and the check of a
type-rendering row `ck_<table>_<column>`. A foreign key is
`fk_<table>_<column>`. A declared unique or check constraint keeps its own
name. A plain index under a mapping's `indexes` is
`ix_<table>_<column>_<column>`, its columns in its order, unless it names
its own. A row security policy of a role's row policy (`rowPolicies`) is
`rls_<table>_<role>`, the role's hyphens as underscores. It applies to the
database role the mapping of `#/roles/<name>` gives, or the role's name with
underscores. Identifiers are written in lower case and without quotes. A
name that the engine refuses without quotes, such as `order`, has them
(ADR-274). [generators.md](generators.md) gives the form of each dialect.

### Types

Every value has a concrete type, and the type says how wide it is. A design
that only says "number" leaves each implementation to guess, and the guesses
differ. In JavaScript every number is a 64-bit float. So an int64 ID above
2^53 silently loses its last digits, and `1` and `"1"` are easy to mix up.
Stating the concrete type is what makes a correct implementation possible.

A field's `type` says how the value travels in JSON; its `format` says what
the value is. The types, one line each:

| Type | Written as | Holds |
|---|---|---|
| int32 | `type: integer, format: int32` | a signed 32-bit integer; safe as a JSON number everywhere |
| int | `type: integer, format: int64` | a signed 64-bit integer, as a JSON number; needs `minimum` and `maximum` within plus or minus 2^53 - 1 (9007199254740991) |
| int, carried as text | `type: string, format: int64` | a signed 64-bit integer that may exceed 2^53, carried as a JSON string of digits |
| uint | `type: integer, format: uint64` or `type: string, format: uint64` | an unsigned 64-bit integer, with the same rule for 2^53 |
| double | `type: number, format: double` | a 64-bit IEEE float: approximate, never for money |
| decimal | `type: string, format: decimal, precision: P, scale: S` | an exact decimal of P digits, S after the point, carried as a JSON string |
| string | `type: string` | text; a string of digits (a card number, a postcode) is a string, never a number |
| bool | `type: boolean` | true or false |
| bytes | `type: string, format: byte` | binary data, base64 in JSON |
| date | `type: string, format: date` | a calendar date, `"2026-10-07"` |
| timestamp | `type: string, format: date-time` | an instant, RFC 3339 with its offset, `"2026-10-07T09:30:00Z"`; two writings of one instant are one value, and the offset written is not kept |
| duration | `type: string, format: duration` | a length of time, ISO 8601, `"PT2H"` |
| time of day | `type: string, format: time` | a time of day without a date, RFC 3339 partial time, `"09:30:00"` |
| enum | `$ref: "#/enums/Name"` | one of the enum's values, carried as a string |
| map | `type: object, additionalProperties: { ... }` | an object whose members are any text and whose values all have the field's type; `additionalProperties: true` for values of any type |

The schema refuses an `integer` without `int32`, `int64` or `uint64`, a
`number` without `double`, and a decimal without `precision` and `scale`.
The validator refuses an int64 or uint64 carried as a JSON number without
bounds inside 2^53 (`unsafe_integer`). Either bound it, or carry it as a
string. `format` keeps its JSON Schema and OpenAPI meaning; `uint64` and
`decimal` are SpecArch's additions to the format list, because neither
standard names them.

A map is JSON Schema's `additionalProperties` on an object (ADR-125). It is
a field for the type of every member the object's `properties` do not name.
`true` means members of any value, and `false` means none. With no
`properties` the object is a map, whose keys are data and never wire-named.
With both, the named members are fixed and the rest follow
`additionalProperties`. Any value is written `true`, never `{}`, and the
keyword goes on an object only. `patternProperties` and `propertyNames` are
not in the subset. A key pattern names no member a stack's type can hold, so
a generator could only leave it unchecked. An entity and a value object name
their members, so a map is a field of one, stored as JSON.

### Where each keyword comes from

Every keyword in the meta-model is either borrowed from a standard, with its
standard meaning, or marked as SpecArch's own. Borrowed keywords are never
redefined.

| Keyword | Origin | Notes |
|---|---|---|
| `info`, `paths`, `parameters`, `requestBody`, `responses`, `content`, `operationId`, `summary`, `deprecated` | OpenAPI 3 | bounded subset: `in` is path, query or header; no callbacks, links or servers |
| `type`, `title`, `properties`, `required`, `additionalProperties`, `enum`, `const`, `format`, `default`, `examples`, `minimum`, `maximum`, `exclusiveMinimum`, `exclusiveMaximum`, `multipleOf`, `minLength`, `maxLength`, `pattern`, `items`, `minItems`, `maxItems`, `uniqueItems`, `readOnly`, `writeOnly`, `$ref` | JSON Schema 2020-12 | `$ref` is restricted to `#/entities/X`, `#/enums/X`, `#/views/X` and `#/schemas/X`, of this specification or, as `<dependency>#/...`, of another one a dependency names (References between specifications); nullability is written `type: [string, "null"]` as JSON Schema does |
| `channels`, `messages`, `payload` | AsyncAPI | one level: channel, messages, payload; no servers, bindings or operations objects |
| `x-*` | OpenAPI convention | allowed in every object, ignored by validation |
| `stages`, `sources`, `givenOutside` | SpecArch | the root file's list of stage folders and its registry of cited sources, each marked when it was given to parties outside |
| `language` (on a source) | BCP 47 | the language subtag and the subtags after it; the tag names the vocabulary a document is read by |
| `stakeholders`, `needs`, `requirements`, `statement`, `priority`, `status`, `acceptance`, `verification` | SpecArch, after ISO/IEC/IEEE 29148 | the requirements stage: the standard's stakeholders (5.2.2), needs (6.3), requirements (6.4) and attributes (5.2.8); priority after MoSCoW; verification methods after MIL-STD-961E |
| `stakeholdersComplete`, `by`, `date`, `source` (of the confirmation) | SpecArch, after ISO/IEC/IEEE 29148 5.2.2 | the role that confirmed the stakeholder list is complete, when, and the declared source it rests on, when there is one; until it is set, `stakeholders_unconfirmed` warns, every document carries a banner and approve warns (ADR-234) |
| `problem`, `goals`, `outOfScope`, `qualityGoals`, `measure`, `baseline`, `target`, `by`, `measuredBy`, `until`, `rank`, `quality`; `goals` on a need, `weighs` on a decision | SpecArch, after ISO/IEC/IEEE 29148 9.3, arc42 section 1, Planguage and ISO/IEC 25010:2023 | the intent of the specification (ADR-242, ADR-244): the problem, the goals with how they are measured, what is out of scope on purpose and the quality goals in rank order; see The intent |
| `risks`, `effect`, `mitigations`, `watch`, `scenario` (of a risk), `acceptedBy`, `from` (of a risk), `likelihood`, `impact`, `info.refusesOpenHighRisks` | SpecArch, after arc42 section 11 | what can go wrong, what is done against it, how it is watched and the steps to take when it happens (ADR-263); see Risks |
| `glossary`, `assumptions`, `constraints` (top level) | SpecArch, after ISO/IEC/IEEE 29148 | 9.2.3, 9.5.19 and 9.6.16 of the standard; arc42 sections 2 and 12 |
| `satisfies`, `verifies` | SpecArch, after SysML and 29148 6.5 | the satisfy and verify relations from a design element or a test to a requirement |
| `why`, `cites`, `source`, `clause`, `says` | SpecArch | the rationale and the citations every element may carry; 29148 (5.2.8) names rationale and source as attributes |
| `verified`, `by`, `name`, `at`, `text` (of a tick) | SpecArch, with the digest over RFC 8785's canonical JSON | who read the element and found it right, when, and the digest of what the person read; a list with one tick per role (ADR-262) |
| `principles`, `rules`, `design`, `code`, `check`, `program`, `test`, `review`, `restsOn` (of a principle and a rule) | SpecArch | the principles that the design and the code follow, each rule with its use in the design, its meaning for the code and what checks it (ADR-264); see Principles |
| `namespace` (of an entity) | SpecArch, after the schema of ISO SQL | the namespace in which the table of the entity stands; `schema` is JSON Schema's word here, so the key has the other name (ADR-265); see The namespace of an entity |
| `primaryKey`, `relations`, `constraints`, `stateField`, `transitions` | SpecArch | data-model concepts JSON Schema has no words for |
| `where` (of a unique constraint) | SpecArch, after PostgreSQL's partial index and SQL Server's filtered index | the records a unique constraint holds among; ISO SQL leaves indexes out, so no standard names it |
| `enabledBy` | SpecArch | the boolean setting that switches an operation, command or page on |
| `release` (of a requirement) | SpecArch | the release a requirement is meant for, by the version of its release record, as a change or a defect names the release it shipped in |
| `fulfilledBy` | SpecArch, after JSON Schema's `$ref` as a URI reference | beside `ownedBy` on a requirement, the requirement of another specification that fulfils it, `<dependency>#/requirements/<id>` (ADR-119) |
| `audience` | SpecArch | `internal` on an element for the people who build and run the system only; left out, it is for everyone, and `document --audience external` leaves the internal elements out and counts them (ADR-119) |
| `generatedDefault` | SpecArch | a default the database computes, which `default` cannot hold since it is no value: `identifier`, a new random UUID, on a field of format `uuid`, or `currentTime`, the instant the record is written, on a `date-time`; never beside `default`. The type-rendering idiom names each dialect's expression (ADR-121) |
| `precision`, `scale` | SpecArch | decimal size; JSON Schema has no decimal type, so `format: decimal` on a string carries them |
| `valueDescriptions` | SpecArch | per-value meaning of an enum |
| `commands`, `arguments`, `options`, `reads`, `writes`, `standardOutput`, `standardError`, `exitCodes`, `remedies`, `repeatable`, `info.program` | SpecArch | command-line interfaces; no standard describes one. `info.program` is the name typed before a command's words, `remedies` what the person does after each status a command fails with (ADR-165) |
| `permissions`, `roles`, `permission` | SpecArch | OpenAPI's `security` names a scheme, not a right; SpecArch needs the right |
| `caller` | SpecArch | the one record of who is making the call, with properties as JSON Schema has them; `caller.<property>` in an expression is CEL's own field access, kept to this one record so that every name is still a declared column of one record and a generator renders a rule without a join (ADR-095) |
| `clients`, `kind` (of a client), `softwareVersion`, `softwareStatement`, `roles` (of a client) | SpecArch, after RFC 7591 and RFC 6749 | a client keyed by its `software_id`, with the RFC's `software_version` as an admitted range and its `software_statement` as whether the version is the publisher's; `client_id` is a deployment value (ADR-096, ADR-106) |
| `proof`, `signedRequest`, `algorithm`, `covers`, `mutualTls` | SpecArch, after RFC 9421 (HTTP Message Signatures) and RFC 8705 | how a client proves its identity on each request; the algorithm names and covered components are the RFC's (ADR-096) |
| `callers`, `people` | SpecArch | the explicit subset of who may call an operation or command; `people` reserved for anyone signed in (ADR-110) |
| `nobody` | SpecArch | the reserved permission of a route closed on purpose, beside `public` (ADR-096) |
| `signedIn` | SpecArch | the reserved permission every caller holds once signed in, beside `public` and `nobody`, for what every person has whatever their role (ADR-197) |
| `home` (of a role) | SpecArch | the page a holder of the role is shown after signing in and when opening the application (ADR-197) |
| `readOnlyUnless`, `hiddenUnless` | SpecArch | a field's mode on a form or a view by a permission the caller holds, beside `readOnlyWhen` and `hiddenWhen` over the record (ADR-197) |
| `through` (of a role) | SpecArch, after RFC 8693's `client_id` claim | the clients a grant holds through, checked against the application the token carries (ADR-106, ADR-108) |
| `tokens`, `format`, `lifetime`, `signature` (of a token), `claims`, `checks`, `default`, `token` (on an operation) | SpecArch, after RFC 7519, RFC 9068, RFC 7518 and RFC 8725 | a token format: its kind, lifetime, algorithm, claims as properties, checks over them and whether it is the default (ADR-097) |
| `trustDomain` | SpecArch, after the OAuth Transaction Tokens draft | in the identity module's root file, the URI naming the trust domain: the `aud` of every transaction token and the base of every security event's identifier (ADR-107) |
| `timeZone` | SpecArch, after RFC 9557 and the IANA Time Zone Database (RFC 6557) | in the root file, the specification's one time zone, a name of the database spelled as it spells it (`Asia/Jakarta`, `UTC`): the zone a date or a wall-clock reading meets the clock in, never the implementation's; `date()` of an instant reads it, and UTC without it (ADR-193) |
| `<dependency>#/permissions/<name>`, `<dependency>#/clients/<name>`, `<dependency>#/roles/<name>` | SpecArch | a permission, client or role of another module, named through a dependency: a role of the identity module grants each module's permissions, and `via`, `callers` and a test's caller name the identity module's clients and roles (ADR-107) |
| `tokenType`, `via` | SpecArch, after the OAuth Transaction Tokens draft | `txn_token` is the suffix of the draft's token type identifier; `via` names the immediate callers of a hop (ADR-111) |
| `iss`, `sub`, `aud`, `exp`, `nbf`, `iat`, `jti` | RFC 7519 | registered claims, written as the registry names them |
| `act`, `scope`, `client_id`, `may_act` | RFC 8693 | registered claims |
| `cnf` | RFC 7800 | registered claim |
| `txn`, `events`, `toe` | RFC 8417 | registered claims |
| `auth_time`, `acr`, `amr`, `azp` | OpenID Connect Core | registered claims |
| `req_wl`, `rctx`, `tctx` | the OAuth Transaction Tokens draft | its claims, pending registration |
| `securityEvents`, `store`, `alarm` | SpecArch, after RFC 8417 and OWASP ASVS 5.0 V16 | where every refusal's security event goes (ADR-109) |
| `rowPolicies` (of a role; `rows` before 1.0.0) | SpecArch, after PostgreSQL's `CREATE POLICY ... USING (...)` | the rows a role reaches in an entity, one bool expression per entity, permissive across roles as the policies are; ISO SQL has no row security, so the one engine that models it names it (ADR-095, ADR-186) |
| `tenant`, `property`, `key`, `shared` | SpecArch | the tenant scope said once: the caller's property, the field every tenant-owned entity carries and the entities every tenant reads whole, from which every role's row policy over those entities is derived; no standard names a tenant scope, and PostgreSQL's policies are still written one per role and table, which is what the derived rules become (ADR-179) |
| `separationOfDuties`, `cardinality` | ANSI INCITS 359 (RBAC), static separation of duty | a set and a number no holder may reach; stated over permissions, not roles, because the specification declares the duties and the roles that grant them |
| `session`, `idleTimeout`, `absoluteTimeout` | SpecArch, after the OWASP Session Management Cheat Sheet | how a signed-in session ends; the two timeouts are the cheat sheet's |
| `signIn`, `provider`, `client`, `flow`, `pkce`, `callback`, `identityToken`, `logout`, `backChannel` | SpecArch, after OpenID Connect Core 1.0, RFC 6749, RFC 7636 and OpenID Connect Back-Channel Logout 1.0 | how a person signs in at an identity provider: the authorisation code flow with PKCE, the callback of this system, the identity token and the provider's back-channel logout (ADR-182) |
| `nonce` | OpenID Connect Core | a claim of the identity token, written as the standard names it |
| `middlewares`, `refusals` | SpecArch | the steps a request passes before an operation's handler, declared once with what each checks or does and the refusals it answers, each a `status`, a `problem` and a `condition`; an operation lists the ones it runs, in order, `[]` for none. No standard names them: OpenAPI's `security` says how a caller proves who it is, not what runs (ADR-131) |
| `dependencies`, `timeout`, `calls` | SpecArch | external systems an operation calls, each with a time limit per call |
| `auth`, `credential`, `rate`, `operations` on a dependency | SpecArch; auth's values after RFC 7617, RFC 6750, RFC 6749 4.4 and RFC 8705; an operation's `method`, `path`, `channel`, `message`, `request`, `responses` after OpenAPI and AsyncAPI, one level deep | how this system proves itself to the dependency, the secret setting that holds what it sends, how often it may call, and the operations of a dependency with no specification (ADR-200) |
| `call`, `mapping`, `send`, `receive`, `idempotencyKey`, `retries`, `errors`, `mode`, `callback` on a calls entry | SpecArch; `retries` and `limit` as a job's | a call's contract: what is sent from our values and kept from the answer, the key that tells a repeated call, what is tried again, which answers become the operation's, and whether it waits (ADR-200) |
| `examples` on a call's mapping, each `inputs`, `sent`, `answer`, `kept` | SpecArch, after an algorithm's worked examples | worked examples of a mapping: our values and what is sent from them, their answer and what is kept from it, each checked and turned into a test (ADR-207) |
| `kind` on a dependency, `carriedBy` on a channel | SpecArch | what a dependency is (five kinds, after C4's software system and containers), and the dependencies a channel lives on; AsyncAPI's channel `servers` names hosts, which a design file excludes (ADR-134) |
| `protocol` on a dependency | AsyncAPI, the server object | how the dependency is reached, a lowercase URI scheme name, kept open |
| `dependsOn` on a layout entry, in an implementation file | CycloneDX, a component's dependencies | the other packages of the layout this one calls, imports or links against (ADR-133) |
| `name`, `kind`, `runs`, `dependency` on a deployment's server, in an implementation file | SpecArch, after C4's deployment node and container instance | what a server is, what of the implementation runs on it, and which dependency it is in that environment; C4's words name the thing placed, not the placing (ADR-136) |
| `zone` on a server, in an implementation file | IEC 62443-3-2, the zone | a grouping of servers that share security requirements (ADR-137) |
| `listens` on a server, `links` on a deployment, in an implementation file | NIST SP 800-41, a firewall rule | what a server accepts, and the directed connections allowed between servers on a port; IEC 62443's conduit joins zones, and the check needs the host and the port (ADR-137) |
| `specification`, `version` (on a dependency), `name` (in `info`) | SpecArch, after JSON Schema's `$ref` as a URI reference | a dependency that is another specification, named by its `info.name` and pinned to its `info.version`; its elements are named `<dependency>#/<pointer>` |
| `specarchEstate`, `modules`, `location` | SpecArch | an estate file: the modules' specifications by `info.name`, each with its folder and the version held |
| `idempotencyKey` | SpecArch, after RFC 9110 9.2.2 and the IETF Idempotency-Key header draft | a header that tells a repeated request from a new one, on a method that is not idempotent by itself |
| `validity`, `from`, `until` | SpecArch | the fields that bound when a record is current |
| `guard`, `precondition`, `recordsChanged` | SpecArch | what is checked together with a data change |
| `writes`, `set`, `delete`, `given` | SpecArch | what a guarded change writes when no keyword of its entry says it: the fields it sets, each to the value the operator gives or a literal, or that it deletes the records; no standard says what an operator's correction writes (ADR-168) |
| `sensitivity`, `atRest`, `lookup`, `audited`, `deletion`, `appendOnly` | SpecArch | how sensitive a field is and how it is stored, and what the system keeps about each record of an entity; `atRest: hashed` after NIST SP 800-63B's salted one-way hash of a memorised secret (ADR-247) |
| `controls` on a requirement | SpecArch | the security controls a requirement asks for, `separationOfDuties` and `auditTrail`, which the validator then looks for in the design (ADR-247) |
| `rotation` on a secret setting | SpecArch, after NIST SP 800-57 Part 1's cryptoperiod | the longest time one value of a secret is used before it is replaced, an ISO 8601 duration (ADR-247) |
| `listOf`, `searchable`, `filterable`, `sortable`, `pageSize` | SpecArch | a list's whitelists and page size, which a client must know |
| `limits`, `maxRequestBytes`, `maxResponseBytes`, `rate`, `requests`, `per`, `burst` | SpecArch | the request size and rate a client keeps to, and the largest download it must be ready for |
| `handshakes`, `keyAgreement`, `signature`, `cipher`, `establishedBy`, `lifetime`, `uses`, `handshake` | SpecArch, after RFC 7748 (the key agreements), RFC 8032 (the signatures) and OpenSSL's cipher names | a key exchange a client performs once, after which the operations that name it travel in an encrypted, signed envelope; declared once, named by each operation that travels in it (ADR-145) |
| `stream`, `direction` | SpecArch | an operation whose request body (`upload`) or success response (`download`) is a file passed through as it arrives, never read whole; the media type and the binary string stay in OpenAPI's `requestBody` and `responses` (ADR-146) |
| `jobs`, `trigger`, `schedule`, `every`, `consumes`, `role`, `retries`, `limit`, `then` | SpecArch | work the system does on its own; a schedule is the five fields of cron, in UTC |
| `processes`, `runs`, `signals`, `restart`, `when`, `delay`, `limit`, `times`, `within`, `exceptExitCodes`, `health` | SpecArch; the restart keys after systemd's `Restart=`, `RestartSec=`, `StartLimitBurst=`, `StartLimitIntervalSec=` and `RestartPreventExitStatus=`, the signal names POSIX's | a long-running process a service manager starts and watches: how it runs, the jobs it runs, the settings it reads, the signals and exit statuses it honours, when it is restarted and given up, its health and monitors (ADR-211) |
| `gateways` | SpecArch, after RFC 9110's gateway (section 3.7) | an intermediary that forwards every request no operation answers, as received, to the service a claim of the verified token names; it names no permission (ADR-141) |
| `claim`, `value` on a gateway | SpecArch, after RFC 7519's claim | the claim whose value selects the service, and one value of it; for `aud` an absolute URI (RFC 8707, section 2) |
| `forwards` | SpecArch | a gateway's table of services, one row per value with the dependency it selects |
| `token`, `calls`, `middlewares`, `refusals`, `dependency` on a gateway | SpecArch | as on an operation, a middleware and a server: the token verified, the dependencies called besides the forwards, the middlewares run first, the answers given in place of the service's, the dependency a row forwards to |
| `menus`, `title`, `page`, `items` | SpecArch | the navigation: a tree whose leaves open pages |
| `routes`, `serves`, `contentSecurityPolicy`, `caching`, `store`, `maxAgeSeconds`, `immutable` | SpecArch; the directives and sources CSP Level 3's, `nonce` for its per-response nonce, the caching words RFC 9111's and RFC 8246's | the fixed routes a server answers beside its operations: the application's document, the files of a folder, a health check, each with its path, permission, policy and caching (ADR-216) |
| `workflows`, `trigger`, `subject`, `steps`, `approvers`, `performers`, `deadline`, `onDeadline`, `escalateTo`, `branches`, `onFailure`, `compensatedBy`, `after`, `at`, `message`, `asIs` | BPMN 2.0, a subset with no loops and no parallel paths | a request that finishes after people approve it or work on it: an approval or a task is a user task with its potential owners and a timer, an operation step a service task, a decision an exclusive gateway, a wait an intermediate catch event, a failure an error boundary event, `compensatedBy` a compensation handler |
| `views`, `from`, `path`, `count`, `rows` | SpecArch, after the SQL view of ISO/IEC 9075 | a read model: an entity's row with fields read through its relations, counts and the rows of a one-to-many relation added, never written |
| `schemas` | OpenAPI 3, `components.schemas` | value objects: named object schemas with no key and no table, data passed around but not stored |
| `errors`, `status`, `title`, `condition`, `remedy`, `type`, `problem` | RFC 9457, Problem Details for HTTP APIs | the catalogue of problem types; `condition` and `remedy`, what the person who meets the problem does next (ADR-160), are SpecArch's, the standard's other members are the document's own at run time |
| a duration (`timeout`, `idleTimeout`, `absoluteTimeout`) | ISO 8601, the form JSON Schema's `format: duration` names | days, hours, minutes and seconds only (`PT5S`, `P1DT12H`): weeks, months and years depend on the calendar, so a limit written in them would not mean the same every day |
| `emits`, `algorithm` | SpecArch | links from an operation to its events and its computation |
| `pages`, `kind`, `route`, `entity`, `source`, `submit`, `columns`, `fields`, `filters`, `actions` | SpecArch | UI page definitions; a page of kind `task` submits to an operation without loading a record |
| `onSubmitted`, `onSelect`, `then`, `navigate`, `with`, `message` | SpecArch, after the events and navigation flows of OMG IFML 1.0 | where an event of a page leads, and the status message it carries (WCAG 2.2, 4.1.3); `navigate: signIn` leaves for the identity provider's sign-in (ADR-182), and `navigate: callerHome` leads a task page's answer to the caller's home (ADR-206) |
| `flows`, `actor`, `steps`, `event`, `action` | SpecArch, after IFML's navigation flows | a task a person does across pages, step by step |
| `scenarios`, `topic`, `stakeholder`, `steps`, `actor`, `when`, `precondition`, `operation`, `requirements`, `entity`, `change`, `tests`, `result`, a test's `proves`, `info.scenarioCoverage` | SpecArch, after the runtime scenarios of arc42 (section 6) and the scenarios of a use case | one case of the system as a sequence across operations, requirements, entity changes and tests, its branches steps under a condition in words (ADR-251) |
| `info.writingStandard` | SpecArch, after the Simplified Technical English of ASD-STE100 | the writing standard of the specification's text, `ste`, `bits` or `none`, or a list of `ste` and `bits`; see "The writing standard" (ADR-256, ADR-258) |
| `states`, `empty`, `filteredEmpty`, `failed`, `message`, `field` | SpecArch | what a page shows when it is empty or fails |
| `sections`, `title`, `fields` | SpecArch | a form's or a view's fields in titled groups, in reading order |
| `compactColumns` | SpecArch, after the compact size class of Apple's Human Interface Guidelines and Material Design 3 | the columns a list keeps on a compact screen |
| `childRows`, `relation`, `maximum`, `lockLoadedRows` | SpecArch | the records of a one-to-many relation edited as rows under a form |
| `accessibility`, `standard`, `level` | WCAG 2.2 | the accessibility the user interface conforms to |
| `theme`, `tokens`, `$type`, `$value`, `$description`, `colorSpace`, `components`, `alpha`, `hex`, `unit` | W3C Design Tokens Community Group, Format Module 2025.10 | the visual design as design tokens |
| `modes`, `pairs`, `text`, `background`, `use` | SpecArch | the values a mode gives tokens, and the colours shown together, whose contrast is checked |
| `algorithms`, `inputs`, `output`, `formula`, `examples` (of an algorithm), `pseudocode` | SpecArch | IEEE 1016 algorithm viewpoint, made testable |
| `table`, `hitPolicy`, `unique`, `first`, `rules`, `when`, `then` (of an algorithm) | DMN 1.5 decision table | an algorithm given as cases: a condition per input, the output per rule, and which rule wins (ADR-199) |
| `decisions` and the ADR fields | SpecArch, after Michael Nygard's record | the common ADR shape: context, decision, consequences, plus `why` |
| `consequences` (of a question) | SpecArch | what follows from each option of a question, keyed by the option's text: what changes, what it costs, what it makes easier or harder later, what is hard to undo and who is affected; printed under each option by `specarch gaps --next` and the questions document (ADR-255) |
| `opens` (of a decision) | SpecArch | the questions a decision raised, by ID, the open half of an answer given in part; each is open or answered by a later decision (ADR-120) |
| `restsOn` (of a decision) | SpecArch, after the links between records in Nygard's form | the earlier decisions a decision rests on, by ID; `supersededBy` is the one link Nygard's record has, from the old decision to the one that replaced it, and `restsOn` runs the other way, from a decision to what it builds on (ADR-188) |
| `alternatives` (of a decision) | SpecArch, after MADR's considered options | the simpler options a decision considered and did not take, each `option` with `why`; a decision that justifies a binding the design does not need names at least one (ADR-231) |
| `technologies` (of an idiom) | SpecArch | the technologies an idiom approves, each by a kebab-case name with `why` and the `names` implementation files write it under; an idiom that renders one of the file's stacks approves them whatever the design reads (ADR-231) |
| `tests`, `scenario`, `level`, `given`, `when`, `then`, `covers`, `notApplicable` | SpecArch, after ISO/IEC/IEEE 29119 and Gherkin | design tests; the levels are 29119-1's; given, when and then are the Gherkin words, without Gherkin's file format |
| `environments`, `promotesTo`, `trace`, `configuration`, `secret`, `release`, `rollback`, `migrations`, `steps`, `action`, `check` | SpecArch, after ISO/IEC/IEEE 12207 6.4.10 | the deployment stage: the transition process, written as environments, settings and steps |
| `runBy`, `handover`, `to`, `sourceDelivery` (of a handover; `source` before 1.0.0), `responsibilities` | SpecArch, after ISO/IEC/IEEE 12207 6.1.1 and 6.1.2 | who runs an environment, the vendor or the customer (12207's supplier and acquirer), and what a customer who runs one receives (ADR-129) |
| `checks`, `signoff`, `criteria`, `signers` | SpecArch, after ISO/IEC/IEEE 12207 6.4.11 and IEC 62381 | the commissioning stage: validation on the installed system, the site acceptance test |
| `monitors`, `objective`, `response` | SpecArch, after ISO/IEC/IEEE 12207 6.4.12 | the operation stage: what is watched on the live system, and the steps the operator takes when the objective is missed (ADR-160) |
| `backup`, `restore` | SpecArch, after ISO/IEC/IEEE 12207 6.4.12 | the operation stage: how the live system's data is saved and put back, as procedures (ADR-129) |
| `testing`, `suites`, `designTests`, `designTestsOf`, `implementationOnly` | SpecArch | in implementation files: how one stack runs the design tests |
| `stack`, `targets`, `deployments`, `environment` (of a deployment) | SpecArch | in implementation files: the stack, the output folders per target, and where the system really runs |
| `ownedBy` | SpecArch | the stakeholder that owns what someone else builds: on a requirement, the one whose component fulfils it, so nothing here satisfies or verifies it (ADR-119); in implementation files, on a mapping, the one that owns an element the project describes but does not generate |
| `permissionChecks`, `package`, `function`, `permissionArgument` | SpecArch | in implementation files: on a binding, the project's own permission checks, which `specarch extract` reads routes' permissions through (ADR-081) |
| `middlewares` (in implementation files) | SpecArch | on the http binding, the function of the code each middleware of the design is, by its name: its `package` and `function` (ADR-131) |
| `indexes` | SpecArch | in implementation files: on an entity's mapping, the plain indexes of its table, each its `fields` and, when the database already names it otherwise, its `name`; an index is physical design, so it stays out of the design file, and a unique index is the entity's unique constraint (ADR-121) |
| `listRoutes`, `postSegment` | SpecArch | in implementation files: on the http binding, that every list is served two ways, by GET and by POST at its path with `postSegment` added, its parameters in a body; `generate openapi` writes the POST twin of each list (ADR-121) |
| `clientChecks`, `clientArgument`, `signatureChecks`, `applicationChecks`, `applicationArgument`, `callerChecks`, `callerArgument`, `audienceChecks`, `audienceArgument`, `eventWriters` | SpecArch | in implementation files: on the http binding, the project's own checks of the clients, a request's signature, the application the person signed in through, the immediate caller and a token's audience, each with the argument that carries the names, and the functions that write a security event, which `specarch extract go`, `swift`, `javascript` and `dart` read (ADR-154, ADR-159, ADR-169) |
| `bypassedFor` | SpecArch | in implementation files: on a permission check, the kind of caller it lets through whatever its roles grant, `client`, which `specarch extract go` asks about at every operation the check guards (ADR-114) |
| `schemaFile` | SpecArch | in implementation files: on the ui binding, the name of the file beside a page's file that holds its schema, by the project's convention, which `specarch extract pages` reads and `specarch-gen-ui-typescript` writes; `page.schema.ts` when left out (ADR-115) |
| `components`, `component`, `binds`, `nameProperty` | SpecArch | in implementation files: on the ui binding, the components of the project's UI library that bind a field or name a column, which `specarch extract` reads a screen's fields and columns through (ADR-091) |

### Traceability links

A design or deployment element names under `satisfies` the requirements it
meets. These are entity, enum, relation, constraint, transition, permission,
role and operation. They are command, channel, message, page, algorithm,
decision, environment and setting. They are release, rollback, migration and
an implementation decision. A test, a commissioning check or a monitor names
the ones it shows to be met under `verifies`. A requirement names the needs
it refines under `needs`. A field, a parameter, a response, an action or a
worked example carries no link; each traces through the object that holds
it. Every ID must be a requirement of the specification, or belong to an
external set declared under `sources` with kind `requirement-set` and its
prefix (`requirement`).

The lists are optional, because a specification is written in order and a
project may not have written its requirements down. Once someone writes
them, the validator warns for every gap. A need no requirement refines is
`need_unrefined`, unless its status is rejected. A requirement without
acceptance criteria is `acceptance_missing`. Once the specification has a
design, a requirement nothing satisfies is `requirement_unsatisfied`. Once
it has tests, checks or monitors, one nothing verifies is
`requirement_unverified`. Chapter 13 of the techspec is the matrix.

Another stakeholder's component may hold a requirement (ADR-119). The
requirement carries `ownedBy`, a stakeholder of the specification
(`stakeholder`). It may name the requirement of another specification that
fulfils it, `fulfilledBy: <dependency>#/requirements/<id>`. That is checked
as any reference into another specification once the same run gives that one
(`reference`). Otherwise it counts as unresolved. Nothing here need satisfy
or verify it, so it draws neither `requirement_unsatisfied` nor
`requirement_unverified`; it still needs acceptance criteria. The
traceability document lists it under Requirements held elsewhere.

### Audience

An element written only for the people who build and run the system says
`audience: internal` (ADR-119). Examples are a note from inside the team or
a requirement proposal below the promises. An element with no `audience` is
for everyone. The key goes on any element named by a key, and an element
inside an internal one is internal with it. An element for everyone may not
name an internal one through a `$ref`, a relation's `target`, a page's
`entity` or a requirement's `needs` (`audience`). A document for everyone
would then name what it may not show.
`specarch document --audience external --out <folder>` writes a document for
everyone. It leaves out the internal elements, with the links,
implementation mappings, open questions and problems that concern only them.
At a risk, it leaves out each name of an internal element. This includes the
stakeholder who accepts the risk. It names no reader whose role is internal
and does not give the role. It also leaves out each problem at the tick of such
a reader. The list of the elements by reading says "an internal reader" there.
At every other key of the specification, of an implementation file and of a
record that holds a stakeholder, the document says "an internal stakeholder" in
the place of an internal role. Examples are the `decidedBy` of
a decision or of an open question, the `stakeholders` of a need, the `ownedBy`
of a requirement or of a mapping, and the `actor` of a scenario's step. Examples
in a record are the `raisedBy` of a change request, the `present` of a session
and the `approvedBy` of an approval. A role
that is no stakeholder of the specification is treated as internal at all these
keys, since it can be an internal role with a typing error. A problem whose
text gives such a role is left out too. Examples are a problem at a role in a
record and one at the session of an approval.
The summary counts what it left out in each section. Without the flag, a
document holds everything and marks each internal element.

`specarch document --language id --out <folder>` writes a document in
Indonesian, the technical terms practitioners say in English kept
(ADR-241, [`languages.md`](languages.md)); English is the default.

### Access control is fail-closed

Every operation, command and page names exactly one `permission`. Leaving it
out is a schema error. The permission `public` is reserved for things open
to everyone and must be written out; there is no default. A role lists the
permissions it grants and cannot be empty. A permission may list `implies`,
the permissions its holder holds too, transitively (ADR-100): `v1.all`
implying `v1.get` lets a holder of `v1.all` call what `v1.get` guards. Every
check of what a role grants counts what its permissions imply. The
techspec's matrix marks an implied one with the permission it comes through.
An undeclared name, `public` on either side and a cycle are refused
(`implies`).

The permission `signedIn` is reserved too, declared under `permissions` like
`public`. Every person or client that signed in holds it, and no role grants
it. So a page every person has, such as their own profile, needs no grant to
every role by name (ADR-197). The validator refuses a role that lists it
(`reserved_name`). It neither implies nor is implied, and a set of
`separationOfDuties` does not name it, as for `public`. Its derived cases
are `denied when not signed in` and, with a session,
`denied with expired session`. It is the one permission name with a capital,
which no specification could declare before it was reserved.

### The caller and the row policies of a role

A specification may declare the caller: who is making the call, as the
service knows it after checking the session or token. It is one record with
the properties of a value object (ADR-095):

    caller:
      description: Who is making the call, once the session has been checked.
      properties:
        memberId: { type: [string, "null"], format: uuid, description: The member signed in; null for staff. }

A role may then limit the rows it reaches in an entity with a row policy. It
is one expression per entity under `rowPolicies` over that entity's fields
and the caller's properties, written `caller.<property>`. It gives true or
false in the subset of Expressions below. A file on 0.3 or earlier writes
the key `rows`:

    roles:
      member:
        description: A card holder.
        permissions: [catalogue.read, loans.read]
        rowPolicies:
          Loan: memberId == caller.memberId

A holder of the role reads and changes only the records the rule holds for.
An entity not listed is reached whole. A caller holding several roles
reaches the union of their rows. PostgreSQL's permissive row security
policies are the model. A row policy grants nothing: the permission a holder
needs is still the role's. A property the caller may lack allows null, and a
comparison with it is false when it is null. So a rule
`memberId == caller.memberId` reaches no row for a caller with no member
identifier, the fail-closed answer. What a caller sees outside their rows is
settled once. A list shows only the rows. A read of one record by its key
answers not found, never forbidden, so an identifier does not reveal whether
a record exists. The server refuses a change that would leave the rows. Each
is a derived case for every operation over the entity whose permission the
role holds. The entity is the one its answer or request body is or its
`guard` or `listOf` names. For an operation that reaches it by its key
alone, it is the one its path parameter `<entity>Id` is the key of. Examples
are a delete with no body and an action on one record. The cases are
`shows only the rows of <role>`,
`a record outside the rows of <role> is not found` and
`a change outside the rows of <role> is refused`. A job acting as the role
gets `acts only on the rows of <role> in <entity>`. The validator refuses a
rule keyed by a name that is not an entity (`row_policies`). It also refuses
one that does not give true or false, or names what is neither the entity's
field nor the caller's property. It refuses a dot anywhere but in
`caller.<property>`. It refuses a property the caller does not declare and
the caller named outside a row policy (`caller_property`). The name `caller`
is reserved wherever an expression's names come from. A file on 0.3 refuses
a field, a schema's or view's property or an algorithm's input of that name
(`reserved_name`). A file on 0.2 reads it with the version warning
(ADR-094). The roles a caller holds are not a property: a rule is written
per role. A test's fixture names the caller as a role, or as an object with
`role` and a value for each property the test needs.

A tenant scope, every record of an organisation reached only by that
organisation's callers, is said once (ADR-179):

```yaml
tenant:
  property: organisationId   # the caller's property
  key: organisationId        # the field every tenant-owned entity carries
  shared: [Country]          # the entities every tenant reads whole
```

The document as read holds, for every role and every entity with a field
named `key` that `shared` does not list, the rule
`<key> == caller.<property>`. It is under the role's `rowPolicies`, at the
position of `tenant`. `specarch model`, the derived cases, the documents and
every generator read it as if written. A rule the role writes for that
entity stands in its place, alone. An organisation's own record, whose
identifier is `id` rather than the key, gets `id == caller.organisationId`
on each role. A role that sees every tenant's records gets `true`. The
validator refuses at the entity one that has no field named `key`, is not
under `shared` and no own rule limits on every role. So an entity left out
is never reached whole. It also refuses a `shared` name that is no entity
and a shared entity that carries the key. It refuses a property the caller
does not declare and a key the entity cannot compare with the property
(`tenant`). A scope in a specification with no roles is refused at `tenant`,
since there is no role to derive a rule for. A derived rule is checked once,
at the entity, never at the role.

### Machine clients, callers, a route closed on purpose, and the clients a grant holds through

A program that calls the system is a client (ADR-096, ADR-106, ADR-110). Its
key is its `software_id` of RFC 7591, the publisher's name for the software
across its versions, in kebab-case. An `application` is where a person signs
in. A `service` calls on its own account, with the `roles` it holds. It has
a `proof` of its identity on each request, or carries a person's call:

    clients:
      fee-ledger-batch:
        description: The finance system's batch, which reads the day's loans to reconcile the fee ledger.
        kind: service
        roles: [auditor]
        proof:
          kind: signedRequest
          algorithm: hmac-sha256
          covers: ["@method", "@path", content-digest, date]

A client holds roles as a person does, so what it may do is said once,
through permissions, and the fail-closed rule stays one rule. `proof` is
`signedRequest` or `mutualTls`, the client certificate of RFC 8705.
`signedRequest` is a signature over the named parts of the request after RFC 9421.
It has the `algorithm` the two sides agree on, from the ones the RFC
registers. It has the `covers` it signs: `@method`, `@path` and other
derived components, or a header field by its lower-case name. The algorithm
is design, not stack, because the client cannot sign without knowing it; the
key is a secret and is never in a specification. A client with roles must
have a proof, and so must a service (`client`). An application without one
is a public client. Its name in a token is the issuer's word and no proof of
origin. `softwareVersion` is the range the client is admitted at, lower
bound included and upper bound excluded. Each bound is a Semantic Versioning
2.0.0 version, written `>=1.2.0 <2.0.0`. It is checked once at the edge
against the token's `softwareVersion` claim, which the issuer fills from the
registration. So a specification whose tokens declare no such claim is
refused (`software_version`). `softwareStatement: true` says the version is
the publisher's, from the signed statement the issuer verified. That makes
the check a security check rather than a compatibility one. The `client_id`
the authorisation server issues differs per environment, so it is a
deployment value of the implementation file
(`deployments.<environment>.clients.<name>.clientId`), never a design key.

An operation or command says who may call it with `callers`, the explicit
subset. It holds `people`, the reserved word for anyone signed in (the roles
decide which people), and clients by name:

    get:
      operationId: listLoans
      permission: loans.read
      callers: [people, fee-ledger-batch]

Left out, `callers` is `[people]`: a client is refused. There is no `all`: a
client added later is admitted only once someone writes it on the route,
which is the fail-open the estate declined. The validator refuses an empty
list (`callers`). It refuses a name that is neither `people` nor a declared
client, and a client twice. It refuses a service with no roles, which only
carries a person's call. It refuses a client none of whose roles grants the
permission, directly or by `implies`. A route that exists and is open to
nobody uses the reserved permission `nobody`, declared under `permissions`
beside `public`. No role is asked to grant it. The validator refuses a role
that grants it and `enabledBy` on such a route. The route stays in the
OpenAPI document and the techspec, marked closed. So a client still calling
it gets the problem the design declares, not a 404 that looks like a wrong
path.

A role may narrow a grant to the clients it holds through, keyed by
permission beside `rowPolicies`:

    roles:
      invoice-manager:
        permissions: [invoices.read, invoices.delete]
        through:
          invoices.delete: [admin-web]

The check is at every hop against the application the token carries:
`client_id` on an access token and `tctx.application` on a transaction
token. So `through` needs a token that declares one of them. A session
carries none, and a specification with neither is refused (`through`). So
are a permission the role does not grant, an undeclared client and an empty
list. Listing nobody is not written: to close the grant, drop the
permission.

The derived cases are these. `refused for every caller` is for a closed
route. `refused for a signed-in person` is where `people` is absent.
`refused for every caller not listed` is where `callers` is written.
`refused with a bad signature from <client>` is for every route a signing
client may call. `refused through a client not listed for <role>` is at
every operation, command and page naming a permission the role narrows.
`refused with <client> at a version outside its admitted range` is at the
edge. Once any service is declared, `refused for a service's own token` is
at every operation for people. That is the confused deputy: a service calls
with its own proof or token in place of the person's. The person, with their
rows, roles and `through`, would then be lost (ADR-108).

### Tokens, the delegation chain, the audience and security events

A service that issues tokens declares each format under `tokens`
(ADR-097, ADR-108, ADR-109, ADR-111):

    tokens:
      access:
        description: What a signed-in person presents on every call.
        format: jwt
        lifetime: PT15M
        signature: ES256
        claims:
          sub: { description: The person's identifier. }
          aud: { const: https://loans.example.org }
          client_id: { description: The application the person signed in through. }
          memberId: { type: [string, "null"], format: uuid, description: The member signed in; null for staff. }
        default: true
      transaction:
        description: What a hop presents when it calls the next on a person's behalf, inside the trust domain.
        format: jwt
        tokenType: txn_token
        lifetime: PT5M
        signature: ES256
        claims:
          txn: { description: The transaction's identifier, one for the whole call. }
          sub: { description: The person acted for. }
          scope: { description: The permission the edge operation checked. }
          req_wl: { description: The edge workload that requested the token. }
          tctx:
            properties:
              application: { description: The software_id of the application the person signed in through. }

`format` is `jwt` (RFC 7519, with the access-token profile of RFC 9068) or
`opaque`, a reference the service looks up. `lifetime` is how long one is
valid. `signature` names an algorithm of RFC 7518 or RFC 8037 (`ES256`,
`RS256`, `EdDSA`, `HS256` and the rest). The validator refuses `none`, as
RFC 8725 says a verifier must refuse it. The algorithm is design because the
verifier is often another service. `claims` are JSON Schema properties,
camelCase like every property and on the wire as `info.wireNames` says. The
exception is the registered claims of the JSON Web Token Claims registry
that SpecArch knows. They are `iss`, `sub`, `aud`, `exp`, `nbf`, `iat`,
`jti` of RFC 7519. They are `act`, `scope`, `client_id`, `may_act` of RFC
8693 and `cnf` of RFC 7800. They are `txn`, `events`, `toe` of RFC 8417 and
`auth_time`, `acr`, `amr`, `azp` of OpenID Connect Core. While the
Transaction Tokens draft is a draft, they are also its `req_wl`, `rctx` and
`tctx`. Write them as the registry names them. They go on the wire as
registered whatever `info.wireNames` says, and carry the registering
document's type without retyping. The validator refuses any other underscore
name (`claim`). A claim fills the caller's property of the same name, null
when the token carried has no such claim. The validator refuses a claim and
a caller property of one name and different types. `checks` are bool
expressions over the claims, each a derived red case wherever the token is
accepted. Every operation accepts the one token marked `default` unless it
names another with `token`. The exception is an operation only clients call
(`callers` without `people`). It accepts the token the first listed client
with a `token` proof presents. When every listed client proves itself
otherwise, such as a signed request or certificate, it accepts none, since
the default is a person's token. A specification with a session and no
tokens writes none of this.

`tokenType` is `access_token`, the default, or `txn_token`. A `txn_token` is
a transaction token of the OAuth Transaction Tokens draft. It is one
short-lived JWT, minted once at the edge and passed unmodified through every
hop of a call. It travels in the `Txn-Token` header and never in
`Authorization`. It declares `txn`, `sub`, `scope` (the permission the edge
checked) and `req_wl` (the edge workload). It has no `aud`, since its
audience is the trust domain. It declares `tctx.application`, the
application the person signed in through, immutable from the edge on. Every
hop checks `through` against it. An operation accepting a transaction token,
or a token declaring `act`, names `via`, its immediate callers on a person's
behalf. These are services with a workload-identity proof (`mutualTls`,
`spiffe` or `wimse`). Write each out, since a wildcard would admit a hop
added later without anyone writing it. The validator refuses `via`
elsewhere. A `token` proof names an access token a client presents, never a
transaction token, since a workload must not authenticate itself with one.

An access token some operation accepts fixes its audience. `aud` has `const`
naming the service, or `enum` naming the few it stands for. Each is a URI
when it has a colon (RFC 9068, section 4; RFC 8707; RFC 9700, section 2.3).
So a token minted for one service is refused at the next (`token_audience`).
A transaction token writes no `aud` and is refused at a wrong hop by the
caller's workload identity instead.

Every refusal of a caller is a security event with a fixed rule and
severity. `token_audience`, `via` and the confused deputy (`deputy`) are
high. `callers`, `through` and a version outside the range with a software
statement are medium. A self-asserted version and an expired token are low.
A specification with tokens and clients declares `securityEvents`. It holds
`store`, the dependency that is the append-only store, and `alarm`, the
alarm channel dependency. An event of severity high goes to the alarm
channel too. So does a repeat for one client within the deployment's window
(`security_events`). An event is a Security Event Token (RFC 8417). It holds
the rule, the severity, the operation, the client, the subject and the hash
of the refused token, never the token. Once `securityEvents` is declared,
every derived refusal says which event it writes, so the generated tests
check it.

The derived cases are these. `denied with expired <token>` is on every
operation accepting a token, as a session gives
`denied with expired session`. `<check> fails on <token>` is for each check.
`refused when the actor is the subject` is for a token declaring `act`.
`refused with a token for another audience` is for an access token.
`refused with a caller not listed in via` is where `via` is written. Once a
service exists, the confused deputy's token forms apply.
`refused for a person's token requested by a service with no actor` is on an
access token. `refused with a req_wl that is not an edge`,
`refused with a txn differing from the one received` and
`refused with a scope no edge of its chain checked` are on a transaction
token.

### Signing in at an identity provider

A person signs in at an identity provider through `signIn`, one object
of the design: OpenID Connect's authorisation code flow with PKCE
(ADR-182).

    signIn:
      description: Staff sign in at the organisation's identity provider.
      kind: oidc
      provider: identityProvider
      client: desk-web
      flow: authorizationCode
      pkce: true
      callback: finishSignIn
      identityToken: identity
      logout:
        backChannel: endProviderSession

`provider` is a dependency of kind `identityProvider`, and `client` the
`application` client the person signs in through. `flow` is
`authorizationCode` and `pkce` is `true`, with the S256 method of RFC 7636.
RFC 9700, section 2.1.1, asks that of every client. `callback` is this
system's operation the provider sends the person back to. It is a GET taking
`code` and `state` as required query parameters. It names the provider under
`calls`, since it exchanges the code there. Its body, the exchange, the
checks and the session, is the service's. `identityToken` is the token,
under `tokens`, the exchange returns: a JWT declaring `iss`, `aud` and
`nonce`. `logout.backChannel` is the operation the provider calls when the
person signs out there (OpenID Connect Back-Channel Logout 1.0), which only
service clients may call. Each reference that does not hold is refused at
its key (`sign_in`).

The provider's issuer and keys and the client's client_id differ per
environment and registration. So they are the deployment's, never the
design's. They are `deployments.<environment>.signIn.issuerUrl`,
`signIn.jwksUri` and `clients.<client>.clientId`. `issuerUrl` is the issuer
of every identity token and the base of the discovery document. `jwksUri`
applies when the keys are not the discovery document's. `clientId` is the
identity token's audience. The validator refuses a `const` or `enum` on the
identity token's `iss` or `aud`. It refuses a deployment of a specification
with `signIn` that gives no `signIn` or no `clientId` for the client.

A page leaves for the provider with the event `navigate: signIn` (see Page
events). The generated screens send the browser to the discovery document's
authorisation endpoint, with a new state, nonce and PKCE verifier. All three
go to the callback in the `__Host-sign-in` cookie on the callback's origin.
The deployment serves that origin on the page's own origin for the web.

The derived cases are on the callback, each critical and refused with no
session started. They are `state does not match` (RFC 6749, 10.12; RFC 9700,
4.7) and `code used twice` (RFC 6749, 4.1.2; RFC 9700, 4.5). They are
`signature invalid` (OpenID Connect Core, 3.1.3.7, step 6) and
`issuer differs` (step 2; RFC 9700, 4.4, the mix-up). They are
`identity token expired` (step 9) and `nonce replayed` (step 11). Once
`securityEvents` is declared each names its event: `sign_in_state` medium,
`sign_in_code`, `sign_in_signature`, `sign_in_issuer` and `sign_in_nonce`
high, `sign_in_expired` low. The callback derives none of the token cases of
an operation a signed-in caller calls, since no token is issued before it.
The techspec shows the flow as a sequence diagram with the checks and the
clause that asks for each.

### Separation of duties

`separationOfDuties` holds sets of permissions one holder must never have
together. It follows the static separation of duty of the ANSI RBAC standard
(INCITS 359). That states it as a set and a cardinality: no one holds that
many of the set at once.

    separationOfDuties:
      lend-and-write-off:
        description: Whoever lends a copy must not be able to write the loss off.
        permissions: [loans.create, loans.writeoff]
        cardinality: 2

A set names two or more declared permissions, none of them `public`.
`cardinality` is how many of them one holder may not reach. It is at least
2, at most the number the set names, and 2 when left out. A role that grants
`cardinality` or more of a set is refused (`separation_of_duties`). The
validator cannot see one person holding two roles that each grant part of a
set, because who holds which role is data. For each set, the techspec lists
the role combinations that together reach it, as roles never to give one
person.

### Sessions

A specification may declare how a signed-in session ends:

    session:
      idleTimeout: PT30M
      absoluteTimeout: PT12H

`idleTimeout` is the time without a request after which the session expires.
`absoluteTimeout` is the time after signing in after which it expires
whatever the caller does. Give at least one, and neither is zero
(`session`). The two are the OWASP Session Management Cheat Sheet's, which
asks for both. Once a session is declared, every operation, command and page
whose permission is not `public` gets the derived red case
`denied with expired session`. So a session that outlives its limit is a
test, not a hope.

### Middlewares

The steps a request passes before an operation's handler runs are declared
once. Examples are a session check, a permission check, a tenant, a rate
limit and an audit line. Each has what it checks or does and the refusals it
answers instead of the handler:

    middlewares:
      require-session:
        description: Refuses a request that carries no session.
        refusals:
          - { status: 401, problem: session-missing }
      audit-log:
        description: Writes one audit line per request.

An operation lists the ones it runs, in the order they run, and `[]` when
it runs none:

    paths:
      /loans:
        get:
          middlewares: [require-session, audit-log]

A name an operation lists must be declared (`middleware`). A refusal's
problem is checked as a response's is (`problem`): under `errors`, of its
own status, and named once the catalogue exists. Once a specification
declares middlewares, an operation with no `middlewares` is a warning
(`middleware_missing`). A must question that blocks the operation or its
middlewares holds it. `[]` says it runs none. Which code function each
middleware is belongs to the implementation file, under
`bindings.http.middlewares`. The design says what is checked and not how a
framework chains it (ADR-131). The technical specification names each
operation's middlewares in its table of operations and runtime view. It
lists every middleware with its refusals and the operations that run it.

### Dependencies

An external system the operations call is declared once, with the time
limit of one call, and an operation names the ones it calls:

    dependencies:
      feeLedger:
        description: The finance system's ledger, where a late fee is posted.
        timeout: PT5S

    post:
      operationId: returnLoan
      calls: [feeLedger]

A `calls` entry must name a declared dependency, and a `timeout` is never
zero (`dependency`). The limit is on the dependency, not on the call site,
so that one system has one limit wherever it is called. An operation that
calls a dependency gets two derived red cases, `dependency fails <name>` and
`dependency times out <name>`. Both are critical whatever the operation's
harm, because nobody exercises them by hand. The expected outcome is the
operation's 502, 503 or 504 response when it declares one.

What a dependency is, how it is reached and which dependencies carry a
channel are said with three keys, for the context diagram (ADR-134):

    dependencies:
      eventBus:
        description: The library's message broker.
        timeout: PT1S
        kind: messageBroker
        protocol: amqp

    channels:
      loan.overdue:
        description: Published by the nightly job for each overdue loan.
        carriedBy: [eventBus]

`kind` is one of `system`, `database`, `messageBroker`, `fileStore` and
`identityProvider`, and `system` when left out. `system` is another software
system with an interface this one calls. `database` is a store another party
keeps that this system reads or writes directly. `messageBroker` carries
channels, and `fileStore` is a file exchange or object store.
`identityProvider` issues the tokens this system accepts, where `signIn`
sends a person. It sets the dependency's shape in the context diagram.
`protocol` is AsyncAPI's word: a lowercase URI scheme name (RFC 3986, 3.1),
such as `https`, `grpc`, `amqp`, `kafka`, `postgresql` or `sftp`. It stays
open as AsyncAPI keeps it. `carriedBy` names the dependencies a channel
lives on or is delivered to; a channel without it is this system's own,
drawn at its boundary. Which way a message goes is said where it is sent and
received: `emits` sends it, a job's `consumes` trigger receives it. A
`specification` on a dependency of kind `database`, `messageBroker` or
`fileStore` is an error (`dependency`): a specification is a system's. A
`carriedBy` entry that names no declared dependency, or one of kind
`database`, `fileStore` or `identityProvider`, is an error at the entry
(`channel`). The diagram still draws the channel.

### The integration contract

A dependency says how this system proves itself to it and how often it may
call. With no specification of its own it also gives its operations. A calls
entry that says how the call is made is an object with `call` and the call's
contract (ADR-200):

    dependencies:
      feeLedger:
        description: The finance system's ledger.
        timeout: PT5S
        protocol: https
        auth: bearer
        credential: feeLedgerToken
        rate: { requests: 20, per: PT1S, burst: 5 }
        operations:
          postCharge:
            description: Post a charge against a loan.
            method: post
            path: /charges
            request:
              properties:
                loan: { type: string, format: uuid }
                amount: { type: string, format: decimal, precision: 10, scale: 2 }
              required: [loan, amount]
            responses:
              "201": { description: Posted., properties: { entry: { type: string } } }
              "503": { description: The ledger is down. }

    post:
      operationId: returnLoan
      guard: { entity: Loan, precondition: 'status == "open"', recordsChanged: 1 }
      calls:
        - call: feeLedger#/operations/postCharge
          mapping:
            send: { loan: loanId, amount: lateFee }
            receive: { ledgerEntry: entry }
          idempotencyKey: { header: Idempotency-Key, value: loanId }
          retries: { limit: 2, delay: PT1S, backoff: exponential, on: ["503", timeout] }
          errors: { "503": "503", timeout: "503" }

`auth` is `none`, `apiKey`, `basic` (RFC 7617), `bearer` (RFC 6750),
`oauth2ClientCredentials` (RFC 6749, 4.4), `mutualTls` (RFC 8705) or
`signedRequest`. Any value but `none` names `credential`, a setting under
`configuration` marked `secret`, which holds what is sent. The value is
never in a specification, and the token URL or certificate file is
deployment. `rate` is what this system may send, written as an operation's
`limits.rate` is. `operations` is only for a dependency with no
`specification`. Each is a request (`method` and `path`) or a message sent
(`channel` and `message`). It has `request.properties` and
`request.required`. A request also has `responses` by status, the successful
ones with the `properties` they carry. A calls entry names one as
`<dependency>#/operations/<name>`.

A plain calls entry stays a name; it is a sync call with nothing more said.
In the object form, `mapping.send` gives each field of their request from an
expression. The expression is over the operation's parameters, its request
body's fields and the fields of the record its guard names.
`mapping.receive` gives each field of that record from an expression over
the fields of their successful answer. `idempotencyKey` gives the header and
the value sent, the same whenever the same call is made again. `retries`
gives `limit`, the tries after the first, `delay`, `backoff` (`fixed` or
`exponential`, twice the last wait) and `on`, the statuses and `timeout`
tried again. `errors` maps each of their statuses, or `timeout`, to a status
the operation answers. `mode` is `sync` (left out), `async`, which names the
channel message the answer comes back on under `callback`, or
`fireAndForget`.

Each is checked against both sides (`integration`, `setting`,
`expression_type`, `expression_name`). The errors are a credential that is
no setting or not secret, and operations beside a specification. Others are
an operation of neither or both kinds and a calls entry naming an undeclared
operation. Others are a mapping on a dependency named alone and a field sent
that their request lacks. Others are a required field left out, a wrong
value type and a name that is both a parameter and a record field. Others
are a kept field the record lacks and one from an answer with no fields.
Others are a `retries` or `errors` status that succeeds or that their
operation does not declare. Others are a status `errors` maps to that the
operation does not answer, and `errors` or `receive` on a call that does not
wait. So is an async call with no `callback`. A post or patch retried with
no `idempotencyKey` is a warning: a try whose answer was lost may act twice.
So is a value sent or kept that may be null where their field or the
record's takes none. A mapping on a call through another specification's
paths is read and not checked against that specification's fields.

A mapping may hold `examples`, worked examples of it (ADR-207). Each has
`name` and `note` as an algorithm's has them, and four records of values.
`inputs` are our values the send expressions read. `sent` is each field of
their request as send gives it. `answer` is the fields of their successful
answer. `kept` is each field of the record as receive gives it. An example
gives `sent` with `inputs`, `kept` with `answer`, or both:

```yaml
          mapping:
            send: { loan: loanId, amount: lateFee, kind: '"late fee"' }
            examples:
              - name: a week late
                inputs: { loanId: 3f2b8c1e-5d4a-4e6f-9a7b-1c2d3e4f5a6b, lateFee: "3.50" }
                sent: { loan: 3f2b8c1e-5d4a-4e6f-9a7b-1c2d3e4f5a6b, amount: "3.50", kind: late fee }
```

Each value is read at its field. An input is read at the parameter, request
body field or record field of that name. A sent value is read at their
request's field, an answer value at their answer's and a kept value at the
record's. `inputs` gives exactly the names the send expressions read, not
every name they may read, and `answer` the fields receive reads. `sent` and
`kept` give exactly the fields send and receive give. The validator
evaluates send on `inputs` and receive on `answer`. It reports what does not
hold as an algorithm's examples are reported: `example_input`,
`example_expected`, `example_mismatch`, `example_error`. `kept` on a call
that does not wait or whose mapping has no receive, and `sent` on a mapping
with no send, are `integration` errors. On a call through another
specification's paths the examples are read and not checked.
`specarch try <operationId>` prints each example's steps. The test
generators write a test per example through `MappingHarness`, which the
project's harness gives beside `Harness` with `Send` and `Receive`.

An operation's call adds derived cases, written as a failing dependency's
are. `dependency retries exhausted <call>` ends in the answer the call's
`errors` maps the first status of `on` to.
`dependency answers unmapped <call>` applies when `errors` maps a status
other than `timeout`. It is an answer `errors` does not name. `<call>` is
the dependency and the operation called (`feeLedger postCharge`). So two
calls to one dependency have cases of their own. Two calls that still read
the same add their place (`auditLog call 4`). `dependency rate exceeded
<name>` comes for a dependency with a `rate`, which a job or a gateway
calling it derives too. `dependency times out <name>` is answered as
`errors` maps `timeout`. Nothing waits for a call made fire and forget. Its
used-up retries and unmapped answer end with the operation succeeding all
the same. The same holds for a dependency the operation only calls fire and
forget when it fails, times out or passes its rate. The context diagram
writes a dependency's `auth` and `rate` on its node. The technical
specification says each call's contract under its operation. The workflow
diagram draws each dependency an operation step calls, the edge naming the
operation.

### References between specifications

A module of an estate is specified on its own, and still keeps another
module's key, picks from its list and calls its operations. The other module
is a dependency that names its specification and the version the references
were written against. The other specification gives itself that name in
`info`:

    # the registry's specarch.yaml
    info: { title: Customer registry, version: 2.4.0, name: customer-registry }

    # the loans module
    dependencies:
      customerRegistry:
        description: The registry of customers, whose numbers the loans keep.
        timeout: PT2S
        specification: customer-registry
        version: 2.4.0

An element of it is then named in `$ref`'s own form, a URI reference: the
dependency's name, `#`, and a pointer into that specification
(ADR-112). It stands where a name of this specification would:

| Where | Form | Example |
|---|---|---|
| a field's `$ref` | `<dependency>#/entities/X`, `#/enums/X`, `#/views/X` or `#/schemas/X` | `customerRegistry#/schemas/Address` |
| a many-to-one or one-to-one relation's `target`, a list page's `entity` | `<dependency>#/entities/X` | `customerRegistry#/entities/Customer` |
| a picker's `source`, a list page's `source`, a `calls` entry | `<dependency>#/paths/<path>/<method>`, the path with each `/` written `~1` | `customerRegistry#/paths/~1customers/get` |

A one-to-many or many-to-many relation cannot lead to another
specification's entity: its `via` would be in the other module's tables. A
page that shows another specification's records is a list, with its entity
and its list of one dependency. A picker of a relation to another
specification's entity picks from that specification's list.

Given the specification alone, `validate` checks what it can: the dependency
is declared with `specification` and the reference stands where it may. It
counts every reference as unresolved in its summary line, beside the open
questions. `gaps` lists them. That is a gap, not an error: one team
validates its module with no errors. Given the other specification in the
same run (`specarch validate loans/spec registry/spec`), each reference
resolves there and is checked as a local name is. The element exists, and a
list lists the entity it is read for. The columns, filters and picked fields
are fields of that entity. The dependency's `version` is the other's
`info.version`. Each wrong one is the error `reference` at the entry. A
reference to an element a must question blocks there waits on that question,
and `gaps` names it.

`generate sql` writes the column a relation to another specification keeps,
with its own `via` field's type and no foreign key. That table is in another
database. It adds a comment naming the specification and version. A field
typed by another specification's element, and a list page or picker reading
its list, need the run to give that specification. Give it in the folders or
through the estate
(`specarch generate openapi --estate specarch-estate.yaml loans/spec`).
`openapi` writes the element inline, marked
`x-specarch-ref: customer-registry#/schemas/Address`. `sql` and `go-dxlib`
write it as a schema of their own. The UI calls the other module's list at
the address the target's settings give the dependency (`docs/generators.md`,
ADR-184). Without it, every code target that would write such a field
refuses it as `reference` at the field. The UI targets refuse the list page
or picker. The techspec names each reference with the specification and
version it points at.

### Estates

An estate's modules are checked against each other where the estate is,
usually an umbrella repository that holds each module as a submodule. The
estate is the file `specarch-estate.yaml`, of a kind of its own
(`schema/specarch-estate-1.0.schema.json`). It lists each module's
specification by `info.name`, with the folder of its `specarch.yaml`
relative to the estate file. It gives the version the estate holds and
copies nothing of a module (ADR-113):

    # specarch-estate.yaml
    specarchEstate: "1.0.0"
    info: { title: Lending estate, version: 1.0.0 }
    modules:
      loans: { location: modules/loans/spec, version: 1.0.0 }
      customer-registry: { location: modules/registry/spec, version: 2.4.0 }

`validate`, `gaps` and `document`, given the estate file or a folder holding
one, read every module there once. So every reference between them resolves
as when both are named. Each module is checked against its entry, as the
error `module` at the module. Its folder holds a specification whose
`info.name` is the key and whose `info.version` is the version listed. No
module's operations or jobs call round a cycle of modules through their
dependencies. `gaps` prints the estate's problems before the modules' open
questions documents. `document techspec` also writes `estate.md`, the module
map, into `docs` beside the estate file (or `--out`). It shows the modules,
the version each is held at and the references between them as a flowchart.
Generators read one module at a time. `examples/estate` is an estate of the
lending desk and a catalogue service.

### Idempotency

GET, PUT and DELETE are idempotent by RFC 9110 (9.2.2): the same request
twice has the effect of once. A POST or PATCH is not, and a client that
loses the answer cannot safely retry it. An operation makes a retry safe by
naming a header parameter as its idempotency key:

    post:
      operationId: createLoan
      idempotencyKey: Idempotency-Key
      parameters:
        - { name: Idempotency-Key, in: header, required: true, schema: { type: string, format: uuid } }

A request repeated with the same key is answered as the first was and has no
second effect. A different request with a used key is refused. The key must
be a header parameter of the operation (`in: header`), and the keyword is
refused on a method RFC 9110 already makes idempotent (`idempotency_key`).
The header's name follows the IETF HTTP API working group's Idempotency-Key
draft; the project chooses it. The derived cases are the golden
`repeated with the same <key>` and the red
`<key> reused for another request`.

### Validity

An entity whose records are current for a period names the fields that
bound it:

    Member:
      validity: { from: joinedOn, until: membershipEndsOn }

`until` is the date or instant after which a record is expired. `from`,
which may be left out, is the one before which it is not yet valid. Both are
fields of the entity, of one format, `date` or `date-time` (`validity`).
Validity sits on the entity, not on a field, because a record is current or
not as a whole. The derivation uses it where a record is taken as input. An
operation may name such a record in its body through a relation of the
entity it returns. It gets the red cases `expired <field>` and, with `from`,
`not yet valid <field>`.

### Guards

An operation or a command that changes data may carry a guard. It names the
entity it writes, a precondition over that entity's fields and the exact
number of records it changes. The precondition must hold on each record as
it is at the moment of the change:

    post:
      operationId: returnLoan
      guard: { entity: Loan, precondition: 'status == "open" || status == "overdue"', recordsChanged: 1 }

The checks run with the change itself. So a writer who read a record before
another writer changed it is refused rather than overwriting. A change that
would touch more records than expected is refused as a whole. The entity
must exist (`guard`). The precondition is checked as a check constraint of
the entity is. It parses, names the entity's fields and gives true or false
(`expression_syntax`, `expression_name`, `expression_type`). The derived
cases are `guard precondition fails`, when there is a precondition, and
`concurrent write`, which is critical whatever the subject's harm. The guard
is also what the guarded operational scripts of `docs/generators.md` are
emitted from.

A transition the entry triggers says what the change writes. So does a PUT
or a DELETE of the entity by one path parameter. For any other entry, the
guard's `writes` says it (ADR-168). It is `set`, the fields it sets, or
`delete: true`, that it deletes the records. With a soft-deleted entity it
sets their soft-delete flag:

    commands:
      clear notes:
        guard:
          entity: Loan
          precondition: 'status == "returned"'
          recordsChanged: 2
          writes:
            set: { note: "null" }

Each value of `set` is one expression: `given`, the value the operator gives
at run time, or a literal of the field's type. A string is in double quotes
(one of an enum's values). Other literals are a number, `true`, `false` and
`null`. `null` is for a field not required or whose type allows null. A
value worked out from the record (`renewals + 1`) is refused. A record
already changed could not be told from one not yet changed, and a second run
would change it again. A field with no literal (a date, a timestamp) takes
`given`. The rule is `guard`. It refuses `writes` on a PUT or DELETE by its
key, which already say what they write. It refuses `delete` beside a
transition the entry triggers and a field the entity lacks. It refuses a key
field or the state field in `set`, since a transition moves the state. It
refuses a value that is neither `given` nor a literal of the field's type. A
transition the entry triggers still moves the state, and `set` adds its
fields to that change.

### Sensitive data, encryption at rest, audit fields and soft delete

A field says how sensitive its value is, and whether it is stored
encrypted:

    email: { type: string, format: email, sensitivity: personal, atRest: encrypted, lookup: hash }

`sensitivity` is `public`, `internal`, `personal` or `credential`.
`internal` is for staff only. `personal` is about a person: masked in logs
and shown only to who may see it. `credential` is a password or token. A
response that can carry a credential, through a `$ref` to its entity or
inline, is refused unless the field is `writeOnly`. `writeOnly` is JSON
Schema's word for a value sent and never returned. A personal field in the
response of a public operation is warned about (`sensitivity_exposed`).
Request bodies are not checked, since a credential arrives in one by design.

`atRest: encrypted` stores the value encrypted, so it cannot be compared in
storage. `lookup: hash` keeps a salted hash beside it, so it can still be a
key, unique, or found by equality. An encrypted field in a primary key or a
unique constraint needs the lookup. A lookup on a field that is not
encrypted is refused (`at_rest`).

`atRest: hashed` keeps only a salted one-way hash of the value. It is for a
password or another secret the system compares with what a caller sends and
never reads back. A hashed field is never a key, unique, searched, filtered
or sorted (`at_rest`, `list_of`). A credential field with no `atRest` is
warned about (`secret_unprotected`): hashed for what is only compared,
encrypted for what the system must send on.

An entity may be `audited: true`: every record carries `createdAt`,
`createdBy`, `lastModifiedAt` and `lastModifiedBy`, set by the system and
never by a caller. With `deletion: soft`, a delete sets a `deleted` flag and
keeps the record; a deleted record is not listed and reads as not found.
With `appendOnly: true`, a record is written once and never changed or
deleted, as an audit trail is kept. The validator warns about an operation
or command that changes or deletes one (`audit_not_append_only`). It warns
about transitions that move one between states, and about soft deletion. The
entity does not declare those fields, since the keyword already says them
(`audited`). The derivation gives a list of such an entity the golden case
`deleted <Entity> not listed`, and a read of one by id the red case
`deleted <Entity> read`. An idiom (`docs/idioms.md`) says how each is done
on a stack: the mask rules, the engine's encryption and key and the column
names. The idioms are pii-in-logs, encrypted-column, audit-fields and
soft-delete.

### Lists, limits and problem types

An operation that answers a page of an entity's records says so, with the
fields a client may search, filter and sort by:

    listOf:
      entity: Loan
      filterable: [status, memberId]
      sortable: [dueOn, loanedAt]
      pageSize: { default: 20, maximum: 100 }

A request outside the lists, or for a page above the maximum, is refused,
never ignored. An ignored filter answers rows the caller did not ask for.
The fields must be the entity's. An encrypted field is never searchable or
sortable, and filterable only with `lookup: hash`. The default page fits the
maximum (`list_of`). The parameter names and the answer's envelope are the
paginated-list idiom.

`limits` says the largest request body, `maxRequestBytes`, and a `rate`: so
many `requests` `per` a duration, with a `burst` of at least as many
(`limits`).

`errors` is the catalogue of problem types, in the shape of RFC 9457. Each
has a kebab-case name, its HTTP `status`, a short `title` and the
`condition` under which it is answered. The title does not change between
occurrences. A response names its type under `problem`, of its own status.
Once the catalogue exists, every 4xx and 5xx response names one (`problem`),
so a client can branch on the type without parsing a message.

An operation writes what it takes and what it answers. A request body that
is an object naming no property, without `additionalProperties`, takes
something the specification does not write (`request_body_open`). Responses
that are refusals alone leave the success unwritten
(`success_response_missing`). That is no 1xx, 2xx or 3xx response and no
`default`. Both are warnings. A must question that blocks the operation, its
body or its responses holds them, as a reader asks it when it cannot read
them. A body that takes any object says `additionalProperties: true`
(ADR-130).

### Jobs and menus

Work the system does on its own is a job, under `jobs`:

    markOverdue:
      description: Marks open loans past their due date overdue, and tells the member.
      trigger: { schedule: "0 2 * * *" }
      role: scheduler
      reads: [Loan]
      writes: [Loan]
      emits: [loan.overdue/LoanOverdue]
      retries: { limit: 3, then: deadLetter }
      deadLetter:
        role: librarian
        description: A loan the job could not mark is kept on the list of loans the job could not mark, with the error of its last try.
        steps:
          - { name: Look at it, action: Open the list and read the error., check: Why the loan was not marked is known. }
          - { name: Try it again, action: Try the loan again from the list., check: The loan is marked and leaves the list. }

The `trigger` is exactly one of `schedule`, the five fields of cron in UTC,
`every`, a duration, or `consumes`, a `channel/Message`. The job acts as a
`role`; it may also `calls` dependencies. The role, the entities and the
consumed message must exist (`job`); emitted messages and called
dependencies are checked as an operation's are (`emits`, `dependency`). A
test names a job as its subject with `job: <name>`. A job gets the cases
`runs twice`, critical on its own, the dependency cases for what it calls,
and `an item fails every try` when it retries.

A job whose `retries` say `deadLetter` keeps an item apart after its last
try. Its `deadLetter` says what becomes of that item. It names the `role`
whose people handle it, and a `description` of where it is kept and how to
find it, in the design's words. It gives the `steps` to look at it, then try
it again or discard it, each with a check (ADR-166). The operations guide
writes them under the job, or one sentence naming `deadLetter` when the job
has none. A `deadLetter` role that is not a role is an error (`job`). So is
a `deadLetter` on a job whose retries do not keep an item apart.

`menus` is the navigation, a tree of entries, each a `title` with a `page`
or with `items` of its own. Every page an entry opens must exist (`menu`).
An entry is shown to who may open its page. A menu, and an entry at any
depth, may carry `why`, `cites`, `origin` and `decidedIn`, so it says where
the navigation comes from. In a specification that tracks origin the
warning `origin_missing` is given for each menu under `menus` without an
`origin`, not for the entries inside it. A file on an earlier meta-model,
whose menu has no such key, is not given it for its menus. The techspec
writes them after the menu, each labelled with the titles on the way to
the entry, as in **Origin on Members › All members:**.

A role names its `home`, the page a holder is shown after signing in and
when opening the application (ADR-197):

    roles:
      librarian: { description: Staff at the desk., permissions: [members.read, loans.read], home: members-list }

The home is a page without route parameters the role may open, by a
permission it holds or `public` or `signedIn` (`role_home`). A person
holding several roles is shown the home of the first of them, in the order
the session answers them, that has one.

The validator warns, as `navigation`, of the gaps a person going through the
screens meets, each a question rather than an error. A page no menu entry,
action, event or link leads to is one, unless it is `public` or a role's
home. Others are a role that can open no menu entry and a menu entry whose
page no role can open. Others are an operation action on a page without
`states` whose operation answers a problem type, and a form with no
`onSubmitted`. The validator checks the first three once the specification
has `menus`. It leaves the roles a job acts as or a service client holds out
of the second, since no person signs in as them.

### Processes

A program a service manager starts and watches is a process, under
`processes` (ADR-211). Examples are a daemon kept running, a loop started on
a schedule and a program started on demand. It names no permission and acts
as no role. Nobody calls it, and its work is the jobs it runs, which keep
their roles.

    releaseWatcher:
      description: Asks the registry for a new release of each service and installs it.
      runs: always
      jobs: [sweep]
      configuration: [registryAddress, registryToken]
      signals:
        SIGTERM: { description: "finishes the release it is installing, then exits 0", within: PT30S }
        SIGHUP: { description: reads its settings again }
      exitCodes: { "0": it was asked to stop, "78": a setting is wrong }
      restart:
        when: onFailure
        delay: PT5S
        limit: { times: 5, within: PT10M }
        exceptExitCodes: ["78"]
      health: { description: it has asked the registry within the last two minutes, every: PT1M }
      monitors: [watcher-running]

`runs` is `always`, `scheduled` or `onDemand`. `always` means started when
the host starts and kept running. `scheduled` means started at a time,
exiting when its run is done. `onDemand` means started by a person or
another program. One place says when work happens, a job's trigger. A
scheduled process that runs jobs starts at each job's `schedule` or `every`
and writes no time of its own. A job that `consumes` messages is an error
under a scheduled or on-demand process. A consumer waits for messages, and
such a process exits when its work is done. A scheduled process that runs no
job writes its own `schedule` or `every`, one of them; a process that is not
scheduled writes neither. One process runs a job.

`configuration` names the settings it reads at start, each under
`configuration`; a secret is a setting marked `secret`. The POSIX name keys
each entry of `signals` (`SIGTERM`, `SIGINT`, `SIGHUP`, `SIGQUIT`,
`SIGUSR1`, `SIGUSR2`). Each says what the process does and, for the stop
signal, the time `within` which it does it. How a stack catches one is the
implementation's. `exitCodes` is a command's. `restart.when` is `always`,
`onFailure` or `never`. A restarted process writes its `limit`: `times`
starts `within` a duration, after which the service manager gives up. A
manager's own default differs from one to the next. It may write the `delay`
before each start. It may write `exceptExitCodes`, the statuses it is never
started again on, each one of its `exitCodes`. `health` says what healthy
means and how often it is looked at; `monitors` names the monitors of the
operation stage that watch it.

The validator reports as `process` a job, setting or monitor that does not
exist and a job two processes run. It reports a time written where it is not
said or missing where it is. It reports a consumer under a process that does
not run always and a restart with no limit. It reports restart keys besides
`when` on one never restarted, and an `exceptExitCodes` status `exitCodes`
lacks. A process given up after its limit that no monitor watches is a
`process` warning. A scheduled process with no time, or a restart with no
limit, is no error while an open must question asks for that key.
`specarch extract systemd` writes them that way when a unit leaves them to
the host. A test names a process with `process: <name>`, and may expect its
`exit` as a command's. A process gets no permission or caller case; its
cases are in the table under Tests.

### Fixed routes

A server answers a few requests that are no operation: the browser
application's document, the files under a folder, a probe of its health.
Each is a route under `routes` (ADR-216), GET and HEAD alone. It has a
`path`, what it `serves`, its `permission` (fail-closed as an operation's)
and its `caching`. None has an operationId, a body or a response a client
program reads. That is the line between a route and an operation. The
sign-in callback takes parameters and calls the provider, so it stays the
operation `signIn.callback` names.

    routes:
      app:
        description: The browser application's document, served at every page route.
        path: /
        serves: application
        permission: public
        contentSecurityPolicy:
          default-src: ["'self'"]
          script-src: ["'self'", nonce]
          style-src: ["'self'", nonce]
          img-src: ["'self'", "data:"]
          frame-ancestors: ["'none'"]
        caching: { store: false }
      assets:
        description: The application's scripts, styles, fonts and images, each named by a hash of its content.
        path: /assets/
        serves: files
        permission: public
        caching: { store: true, maxAgeSeconds: 31536000, immutable: true }
      health:
        description: Whether the service can answer, for the load balancer.
        path: /health
        serves: health
        permission: public
        caching: { store: false }

An `application` route and a `files` route are a prefix and end with a
slash. The application's document is answered at every path under it that no
other route or operation answers. The browser application's own routes live
there. So once an application route is declared, every page's `route` falls
under one (an error, `route`, otherwise). The files are answered at every
path under the prefix, and a folder is never listed. A `health` route is one
path, 200 while the service is healthy and 503 with the reason while it is
not. A path with a parameter is an operation. One route per path, and no
route on a path an operation answers.

`contentSecurityPolicy` belongs to an application route alone. A missing one
there is a warning, held by a must question that blocks the key. It is a
mapping of CSP Level 3 directives, each with its source expressions as the
standard writes them. Write `'self'` in single quotes, since without them a
keyword names a host. The word `nonce`, unquoted, stands for the nonce the
server makes for each response. The server sends it as `'nonce-<value>'` and
sets it on every script and style element of the document. It is read in
`script-src`, `script-src-elem`, `style-src`, `style-src-elem` and
`default-src`. It never sits beside `'unsafe-inline'`, which a browser that
reads the nonce ignores. It is never written as a value. A document with a
nonce is never stored (`store: false`), since a stored copy would carry a
nonce a later response's policy does not name. A policy naming neither
`default-src` nor `script-src` governs no script, a warning.

`caching` is the Cache-Control the route answers with (RFC 9111).
`store: false` is `no-store`. `store: true` with `maxAgeSeconds` is
`max-age`, `public` on a public route and `private` on any other. It adds
`immutable` (RFC 8246) when the file never changes while fresh, such as one
named by a hash of its content. A key that contradicts `store` is an error.

A route is a subject of tests, `route: <name>`, with the cases its kind
implies. These are its success, the callers it refuses and a method it does
not take. They are also a file that is not there, a path that climbs out of
the folder and the service unhealthy. A test's `expect.status` is one the
route answers. A files route's test names the file it requests,
`input: { file: 2026/march.pdf }`, which follows the prefix. The prefix
itself is a folder the route answers 404. The other routes take no input.
The technical specification lists the routes with each policy as its header
reads and each `Cache-Control` as the server sends it. The go-dxlib target
writes them as raw handlers that the service fills with its document,
folders and health check.

### Gateways

A gateway is a service that registers routes only for its health and
metrics, and forwards every other request. It forwards, whatever the method
and path, to the service a claim of the bearer token names. The word is RFC
9110's, and gateways are under `gateways` (ADR-141, `docs/gateway.md`):

    api:
      description: Forwards every request no path answers, as received, to the service the token's audience names.
      token: serviceAccess
      claim: aud
      forwards:
        - { value: "https://loans.library.example", dependency: loans }
        - { value: "https://catalogue.library.example", dependency: catalogue }
      calls: [identity]
      middlewares: [audit-log]
      refusals:
        - { status: 401, problem: token-invalid, condition: "The token is missing, badly signed or expired." }

`token` names the token verified, under `tokens`, and `claim` one it
declares, read from the verified token only. `forwards` is the table. Each
row is a `value` of the claim and the `dependency`, of kind `system` or
`identityProvider`, a request with it goes to as received. `calls` lists the
dependencies called besides, the identity provider whose keys the gateway
fetches among them; `middlewares` and `refusals` are an operation's and a
middleware's. A gateway names no permission: it decides nothing, and the
service behind it checks every path it serves. Every request no operation
under `paths` answers is forwarded. So write a path the gateway must not
forward as an operation that answers it, closed with `nobody` when nobody
may reach it.

The validator checks a named token, a declared claim, a non-empty `forwards`
and each value once. It checks a declared dependency of an HTTP-origin kind,
and no forward's dependency under `calls` too (`gateway`). When the claim is
`aud`, the forwards are the token's fixed audience. The token is the
services' and not this system's, so it is not `default`, and no operation
names it (`gateway`). Its `aud` declares no `const` or `enum`
(`token_audience`). ADR-097's one default is counted among the other tokens.
So a gateway module whose only token is the forwarded one has no default.
`middleware`, `middleware_missing`, `dependency` and `problem` reach a
gateway as they reach an operation. A server running a package that
implements it gets `link_missing` when no link leads to a forwarded or
called dependency's server. In an estate, a forward may name a module given
in the run. It must then be one of the `aud` values that module's access
tokens declare (`gateway`). A token forwarded by `aud` is left out of the
refusal of two modules accepting one audience.

A test names a gateway as its subject with `gateway: <name>`. A gateway
gets the golden case `forwarded to <dependency>` per forward; `refused
with no token`, `refused with a bad signature` and `denied with expired
<token>`, frequent; `refused with an unknown <claim>`, occasional; for
`aud` or a claim whose type is an array, `refused with a <claim> naming
two forwarded services`, rare; and the dependency cases for every
dependency forwarded to or called, critical.

### Workflows

A request that finishes later, after people approve it, is a workflow,
under `workflows`, keyed by kebab-case name:

    fee-waiver:
      description: A late fee is waived only after a desk supervisor approves it.
      trigger: requestFeeWaiver
      subject: FeeWaiverRequest
      steps:
        - name: approve
          kind: approval
          approvers: [desk-supervisor]
          permission: fees.approve
          deadline: P3D
          onDeadline: refuse
        - name: waive
          kind: operation
          operation: waiveFee

The steps take their meaning from BPMN 2.0, a subset with no loops and no
parallel paths. An `approval` is a user task: its `approvers` are its
potential owners and its `deadline` a timer on it. An `operation` step is a
service task. The steps run in order, and a refusal at an approval ends the
request. The `trigger` is the operation that starts the workflow. Its
request body is the workflow's form, and it answers 202, accepted and not
yet done (RFC 9110). The `subject` is the entity that holds the request
while it waits. An approval names the approver roles, the `permission` it
checks, a `deadline` (a duration above zero) and `onDeadline`. `refuse` ends
the request and `escalate` moves it to the later approval named under
`escalateTo`. An operation step names the operation the system calls once
every approval before it has passed.

Three more kinds of step, and two keys on an operation step, cover what
a workflow does beside approving (ADR-198):

    steps:
      - name: route
        kind: decision
        branches:
          - { when: "amountCents > 10000", to: approve }
          - { when: "amountCents == 0", end: refused }
          - { otherwise: true, to: check }
      - name: check
        kind: task
        performers: [clerk]
        permission: refunds.check
        deadline: P1D
        onDeadline: refuse
      - name: hold
        kind: operation
        operation: holdFunds
        compensatedBy: releaseFunds
      - name: pay
        kind: operation
        operation: payRefund
        onFailure: { retries: { limit: 3 }, end: failed }
      - name: paid
        kind: wait
        message: refunds/RefundPaid
        deadline: P5D
        onDeadline: refuse

- A `decision` is BPMN's exclusive gateway. Its `branches` are read in
  order. Each has `when`, a condition over the subject's fields giving true
  or false. The last may have `otherwise: true`, the default flow. Each has
  `to`, a later step the request goes on at, or `end`: `approved`, `refused`
  or `failed`.
- A `task` is a user task that is not an approval: its `performers` are
  the roles whose people do it, each granting its `permission`. It may
  have a `deadline` with `onDeadline`: `refuse`, or `escalate` to a later
  task named under `escalateTo`. A task is not refused, and the person who
  made the request may do it.
- A `wait` is an intermediate catch event waiting for exactly one of a
  `message`, `after` or `at`. A `message` is a channel/Message, with an
  optional `deadline` whose `onDeadline` is `refuse`. `after` is a duration
  since the step was reached. `at` is a moment, an expression over the
  subject giving an instant or a date. A date means the first instant of
  that day in the specification's `timeZone`. The moment may not be null,
  and a field the subject does not require may be. `after` and `at` are the
  words of a state machine's time transitions.
- `onFailure` on an operation step is an error boundary event. The operation
  is tried again up to `retries.limit` times. Then the request goes on at
  the later step under `to`, or ends with `end: failed`. Without it, a
  failure ends the request failed.
- `compensatedBy` on an operation step names the operation that undoes it,
  BPMN's compensation handler, outside the order of the steps. A request
  that ends refused or failed after the step was done calls it, the latest
  done step first.

Every `to`, `onFailure.to` and `escalateTo` names a later step, so a
workflow read from top to bottom is the order things can happen.

The person who made a request never approves it. The rule holds on every
approval and has no switch. Whether two people are one is known only when
the workflow runs, so it is a derived case, not a check.

The validator refuses, as `workflow`, a trigger that is not an operation or
does not answer 202. It refuses a subject that is not an entity and an
approver that is not a role or lacks the approval's permission. It refuses
an approval that checks the trigger's permission. It refuses a role granting
both the trigger's and an approval's permission while a separation-of-duties
set holds the pair, whatever the cardinality. It refuses a zero deadline, an
operation step naming no operation and an escalation to a step not a later
approval. It refuses two steps of one name. An approval's permission must be
declared (`permission_undeclared`). It refuses, as `workflow`, a task's
performer that is not a role or lacks the task's permission. It refuses an
escalation to a step not a later task and a branch or failure going to a
step not later. It refuses an `otherwise` not on the last branch, a last
branch with a condition and an undo or wait message naming nothing declared.
A condition naming no subject field or giving no true or false is
`expression_name` or `expression_type`. A wait's `at` that gives no instant
or date or may be null is `expression_type`. One that gives a date with no
`timeZone` is `time_zone`. A test names a workflow as its subject with
`workflow: <name>`. Besides its approvals' cases, it gets a case per branch
of each decision. It gets the deadline at each task and each wait for a
message, and a task done without its permission. It gets the failure of each
operation step with `onFailure`, critical. Each case where the request ends
after a step with `compensatedBy` names the undoing operation. Parallel
approvals, a number of approvals out of a pool and loops are outside the
subset. Write a workflow that needs one with a question.

#### The as-is beside the to-be

While a business process changes, the workflow keeps the process the
business runs today under `asIs`. It has the workflow's shape without
`asIs`. Its own keys are the to-be, the process the team builds (ADR-236):

    refund:
      description: A large refund is approved by a manager; the funds are held, then paid.
      trigger: askRefund
      subject: Refund
      steps:
        - { name: route, kind: decision, branches: [{ when: "amountCents > 10000", to: approve }, { otherwise: true, to: hold }] }
        - { name: approve, kind: approval, approvers: [manager], permission: refunds.approve, deadline: P2D, onDeadline: refuse }
        - { name: hold, kind: operation, operation: holdFunds, compensatedBy: releaseFunds }
        - { name: pay, kind: operation, operation: payRefund }
      asIs:
        description: A clerk checks every refund and approves it; it is paid, and a notice is faxed.
        trigger: askRefund
        subject: Refund
        steps:
          - { name: check, kind: task, performers: [clerk], permission: refunds.check }
          - { name: approve, kind: approval, approvers: [clerk], permission: refunds.approve, deadline: P5D, onDeadline: refuse }
          - { name: pay, kind: operation, operation: payRefund }
          - { name: notify, kind: operation, operation: faxNotice }

The validator checks the as-is by the workflow's rules, at its pointer under
`/workflows/<name>/asIs`, and an `asIs` inside it is refused (`schema`). Its
operations, roles, permissions, messages and subject are the specification's
own, so what the to-be stops using stays declared until `asIs` is removed.
The derived cases come from the to-be only, and a test's `workflow` or an
inbox page's `workflow` and `step` mean the to-be. The changes document
writes a section Transitions, and `specarch diff` a `transition` line per
part. It says what moving from the as-is to the to-be adds, changes and
removes. It covers the workflow's trigger, subject and messages, its steps
and the approvers and performers at each step. It covers the operations it
calls, the forms and inboxes that rest on it and its tests. It also covers
the tests about an operation it calls or no longer calls. Every generator
writes the to-be; `specarch generate --as-is` writes the as-is. When the
change is done, remove `asIs`.

### Maker-checker on a page

A form or task page that submits to a workflow's trigger makes the request,
and its submit is answered 202: accepted, and waiting for approval. The page
acts on that answer: a form with its `onSubmitted` and a task under
`onSubmitted."202"`. The event carries the message the person reads, which
is the page's pending state:

    fee-waiver-form:
      kind: form
      entity: FeeWaiverRequest
      submit: requestFeeWaiver
      onSubmitted: { navigate: loans-list, message: Sent for approval. A desk supervisor answers within three days. }

A list page may be the inbox of an approval step, listing the requests
that wait there:

    fee-waivers-inbox:
      kind: list
      entity: FeeWaiverRequest
      permission: fees.approve
      source: listFeeWaivers
      inbox: { workflow: fee-waiver, step: approve }

The inbox lists the workflow's `subject` and checks the step's `permission`,
so it opens to whoever may approve and to nobody else. A workflow names
under `emits` the channel messages it publishes when it ends, approved or
refused, as an operation does. So a page waiting on it knows how the end is
announced.

The validator refuses a page submitting to a trigger with no event for the
202 answer or no message in it. It refuses an inbox on a page that is not a
list, or naming no workflow or approval step of it. It refuses one listing
another entity than the subject or checking another permission than the
step's (`workflow`). A workflow's message that no channel declares is
`emits`. A form that makes a request gets the derived case
`sent for approval`, its 202 answer with the message shown. A task page has
it as its case for the 202 answer. Someone without the step's permission is
refused the inbox by the page's own `denied` case, so it lists nothing to
them.

### Page events

A page raises events: a form is submitted, a row of a list is selected,
an operation run from an action succeeds. Each says where it leads:

    member-form:
      kind: form
      submit: createMember
      onSubmitted: { navigate: member-view, with: { memberId: id }, message: The member is registered. }
    members-list:
      kind: list
      onSelect: { navigate: member-view, with: { memberId: id } }
      actions:
        - { label: Remove, kind: operation, target: removeMember, then: { message: The member is removed. } }

`onSubmitted` is a form's, `onSelect` a list's, and `then` an action's of
kind operation; an action of kind navigate leads already. `navigate` names a
page, and `with` gives exactly that page's route parameters. Each comes from
a field of the page's entity: the record submitted, selected or acted on. A
list's navigate action whose target's route takes a parameter gives it the
same way, under the action's own `with`, on each row. One whose target takes
none is a toolbar button. `with` on the action of a page that is not a list
is refused. A view fills its actions' routes from its record's fields of
their names. `navigate: signIn` names no page. It leaves the application for
the identity provider's sign-in (see Signing in at an identity provider).
Use it only from a task page's answer or an action's `then`, with no `with`
and no `message`. Anywhere else, or with no `signIn` declared, it is refused
(`sign_in`). `message` is a status message, a full sentence, announced
without moving focus (WCAG 2.2, 4.1.3). A full sentence starts with a
capital, a letter of a script without case or a digit. It ends with a full
stop, a question mark or an exclamation mark, in Latin or CJK form. An event
with only a message stays on the page. Every rule here is `flow`. The
concepts are IFML's events and navigation flows; its diagram notation is not
used, and the techspec draws the screen flow from the pages.

A flow is a task a person does across pages, under `flows`, keyed in
kebab case:

    lend-a-copy:
      description: A librarian finds the member at the desk, opens their record and lends them a copy.
      actor: librarian
      steps:
        - { page: members-list, event: select }
        - { page: member-view, event: action, action: Lend a book }
        - { page: loan-form, event: submitted }

The `actor` is a role, and it must be allowed to open every page on the
way and to take every action a step names. Each step is a page and the `event` on it: `select`, `submitted`, or
`action` with the action's label. Every event but the last must lead to
the next step's page (`flow`). The techspec draws each flow as its steps.
A test names a flow as its subject with `flow: <name>`; its golden case
walks the steps.

### Scenarios

A scenario is one case of the system told as a sequence across what the
design defines. It names the operations it calls, the requirements it
exercises, the entities it changes and the tests that check it. It is
design, not a stakeholder's want: the needs say what is wanted, a scenario
how one case runs through the design (ADR-251). Scenarios stand under
`scenarios`, keyed `SC-` and a number (ADR-253):

    SC-1:
      title: A member returns a book late and the late fee is charged
      topic: Returns
      stakeholder: member
      steps:
        - description: The librarian takes the book back at the desk and records the return.
          actor: librarian
          operation: returnLoan
          requirements: [LIB-5]
          tests: [return-late]
          result: The loan is returned with a late fee, and the copy is available again.
        - description: The fee ledger does not answer, so nothing is charged.
          actor: librarian
          when: the fee ledger does not answer within 5 seconds
          operation: returnLoan
          tests: [return-loan-dependency-times-out-fee-ledger]
          result: The desk is answered 503 and the loan stays as it was.

- `title`, `topic` and `stakeholder` are required. The topic groups the
  scenarios in the documents; the stakeholder, a key of `stakeholders`,
  is the one the case is for. A step's `actor` names another stakeholder
  that does the step; left out, the scenario's stakeholder does it
  (ADR-252).
- A step names what it exercises, at least one of these. They are an
  `operation` by operationId and the `requirements` by ID. They are an
  `entity` with how it changes under `change`, and the `tests` by name.
  `precondition` and `result` say, in one sentence each, what holds before
  and what is expected after.
- A step with `when` is a branch. It runs under that condition, a plain
  sentence, instead of going on as the earlier steps lead. A step without
  `when` is on the main path. The condition is words, not an expression,
  since a scenario has no subject whose fields an expression could read.
- A design test names the scenarios it proves under `proves: [SC-1]`.

What validate reports, each at its entry, the rest of the specification
read as it is:

| Rule | Where |
|---|---|
| `stakeholder` | a scenario's `stakeholder` or a step's `actor` that is no stakeholder |
| `operation` | a step's `operation` that is no operationId |
| `requirement` | a step's requirement that is none, as `satisfies` and `verifies` are checked |
| `scenario` | a scenario with no step, a step that names no operation, requirements, entity or tests, a step's entity or test that does not exist, a test's `proves` that names no scenario |
| `scenario_uncovered` | a warning at a requirement of priority `must`, neither rejected nor retired nor held elsewhere, that no step names, once the specification has a scenario; an error when `info.scenarioCoverage` is `error`, scenarios or none |

A requirement is covered only when a step names it under `requirements`. An
operation that satisfies it or a test that verifies it does not count. So
the warning says what a reader sees in the scenario. The requirements
specification has a section Scenarios. The techspec has a part Scenarios at
the end of its runtime view. Each groups by topic, with each scenario's
steps as a table, a sequence diagram drawn from them and the proving tests.
The traceability matrix traces requirements to scenarios and back. It lists
the uncovered must requirements among its gaps.

### Task pages

A page of kind `task` submits to an operation without loading a record.
Examples are sign-in, a second factor, a password reset and an e-mail
address confirmation.

    sign-in:
      kind: task
      title: Sign in
      route: /sign-in
      permission: public
      submit: signIn
      fields: [email, password]
      onSubmitted:
        "200": { navigate: home }
        "202": { navigate: second-factor, with: { challengeId: challengeId } }

A task page has no `entity`, `source`, `columns` or `filters`. Its `fields`,
or its `sections`' fields, are properties of the submit operation's request
body. Every property the body requires is among them. An operation that
takes no body cannot be a task's (`page`). So the rules a person sees are
the body's, written once, in the operation.

The success status the page acts on keys `onSubmitted`, each one declared by
the operation (`page`). Each event is a page event as above. Its `with`
takes the route parameters of the target page from properties of that
response's body (`flow`). A problem the operation answers is shown under the
page's failed states, which may name the field it is about. In a flow, a
`submitted` step on a task page leads on when any of its answers leads to
the next step's page.

The derived cases are one per answer. The first success the operation
declares is the golden case. Each other success is a golden case
`answered <status>`, and each problem type is a red case `fails with
<problem>`. A public task page has no denied cases and no expired
session. The techspec draws each answer as an edge labelled with its
status.

### Content pages

A page of kind `content` shows copy: headings, paragraphs, images and
links, in the order a person reads them, under its title. It loads and
sends nothing.

    home:
      kind: content
      title: Welcome
      route: /
      permission: public
      blocks:
        - heading: { level: 2, text: Who we are }
        - text: A small studio that builds things.
        - image: { path: images/studio.jpg, alternativeText: "The workshop, with two benches and a lathe." }
        - link: { page: contact, label: Write to us }
        - link: { href: "https://example.org/map", label: Our street on the map }

Each block is exactly one of four:

| Block | Holds |
|---|---|
| `heading` | `level`, 1 to 6, and `text`; the page's title is level 1 |
| `text` | a paragraph |
| `image` | `path`, where the project serves it, relative to the site's root (no scheme, no leading `/` or `\`, no `.` or `..` folder and no `?`, `#`, `%` or space, so it stays on the site), and `alternativeText` |
| `link` | `page`, a page of the specification, or `href`, an address outside it (https, http or mailto only), and `label` |

A content page has no `entity`, `source`, `submit`, `fields`, `sections`,
`columns`, `filters` or `actions` (`page`). `sections` keeps its one
meaning, a form's or view's fields in titled groups. A link to another page
is a link block. Its route takes no parameter. A link opens a page that
exists and whose route takes none, since no record gives a parameter
(`page`, `flow`). Two links of one label lead to one place (`page`). A
reader tells links apart by their labels (WCAG 2.2, 2.4.4), and a flow step
follows the first link of its label. `blocks` on any other kind is refused
(`page`). A web generator writes an image's path from the site's root, so a
page on a nested route such as `/about/team` loads `images/team.jpg` from
`/images/team.jpg`.

Every text of a block is a string key of the page, translated as its title
is. A web generator writes the heading's and paragraph's text, the image's
alternative text and the link's label. It writes them under
`<page>.blocks.<n>.text`, `.alternativeText` and `.label`, by the block's
place. A section's title is `<page>.sections.<n>`.

In a flow, a step on a content page takes its event `action` with the label
of a link. It leads where the link's page is. The derived cases are those of
any page: the golden case that it opens. A page that is not public also gets
`denied without <permission>`. Once the specification declares a session, it
gets `denied with expired session`. The techspec draws an edge per link to a
page, and the manual says where each link leads.

### Custom pages

A page of kind `custom` names a screen the project builds by hand, an
editor or a live view that no other kind draws. The generators write its
route, its guard and its menu entry, and the screen is the project's.

    editor:
      kind: custom
      title: Edit the document
      description: The document's text, edited by several writers at once.
      route: /documents/{id}/edit
      entity: Document
      permission: documents.edit
      actions:
        - { label: Done, kind: navigate, target: document }

It has `route`, `title` and `permission` as every page; `entity`, the
records the screen works on, and `description`, what the project builds
there, are optional. Its route may take parameters, which the project's
screen reads. It has no `source`, `submit`, `fields`, `sections`, `columns`,
`compactColumns`, `filters`, `blocks`, `childRows`, `onSubmitted`,
`onSelect`, `pickers`, `fieldConditions`, `checks`, `enteredTwice`, `states`
or `inbox`. Each is refused at its key: what the screen loads, sends and
shows is the project's. Its `actions` are of kind `navigate` only, the pages
the screen leads to. An action of kind `operation` is refused (`page`),
since the screen calls its operations itself.

In a flow, a step on a custom page takes its event `action` with the label
of one of its actions. The derived cases are those of any page that opens:
the golden case. A page that is not public also gets
`denied without <permission>` and, with a session,
`denied with expired session`. No case is for a record that is not found,
since what the screen loads is the project's. Each UI generator imports the
screen from a file the project writes and names in its output. So a missing
screen fails the build or load and never shows a blank page
(`docs/generators.md`). `generate --check` compares nothing of that file.
The techspec lists the page as the project's own screen with its
description. The manual says someone builds it by hand.

### Page states

A page may say what it shows when it is empty or fails:

    loans-list:
      kind: list
      filters: [status, memberId]
      states:
        empty: { message: No loans yet. A loan is made from a member's record. }
        filteredEmpty: { message: No loan matches these filters. }
        failed:
          loan-closed: { message: "This loan was already closed, so nothing changed." }
          default: { message: The loans cannot be shown or changed right now. Try again in a moment. }
    member-form:
      kind: form
      states:
        failed:
          email-taken: { message: Another member already has this email address., field: email }

`empty` is a list's, and `filteredEmpty` a list's with filters. The problem
types the page's operations can answer key `failed`. Those operations are
the one it reads or submits and those its actions run. `default` covers
every problem type not named. A form's failed state may name the `field` it
is about, so the message shows beside it (WCAG 2.2, 3.3.1). Every message is
a full sentence. Loading and submitting have no text. The stack draws them,
and offers to retry a failed read and to clear filters the same way on every
page.

A page without `states` shows what its stack shows. Once a page has
`states`, they are complete (`state`). A list has `empty`, and a list with
filters has `filteredEmpty`. Every problem type has a message or there is a
`default`. Nothing else is named. Each state is a derived case of the page:
`empty`, `filtered empty`, and `fails with <problem>`.

### Sections

A form or a view gives its fields once: as `fields`, or as `sections`. Each
section is a `title` and its `fields`, in reading order, which is the focus
order (WCAG 2.2, 2.4.3):

    member-view:
      kind: view
      sections:
        - { title: Member, fields: [cardNumber, fullName, email, tier] }
        - { title: Membership, fields: [joinedOn, membershipEndsOn, outstandingFees] }

A page with neither or both, a field in two sections, and sections on a
list are refused (`page`). Where the sections sit on a screen is the
stack's.

### Compact screens

A list says which of its columns a compact screen keeps, in order:

    loans-list:
      columns: [memberId, bookId, loanedAt, dueOn, status, lateFee]
      compactColumns: [memberId, dueOn, status]

Each must be one of the list's columns, and only a list has them
(`page`). How small compact is, and how a compact row is laid out, are the
stack's.

### Child rows

A form edits the records of a one-to-many relation of its entity as rows
under it. Each has a `title` and the `fields` of the relation's target shown
in a row. Each has the `maximum` number of rows, loaded and new together.
`lockLoadedRows: true` applies when the record's loaded rows cannot be
changed or removed. Then only new ones change:

    member-loans:
      kind: form
      entity: Member
      childRows:
        - { relation: loans, title: Loans, fields: [bookId, dueOn], maximum: 6, lockLoadedRows: true }

The target entity's own schema validates each row. Child rows on a page that
is not a form are refused (`page`). So are a relation named twice, and a
relation the form's entity lacks or that is not one-to-many. A field the
target lacks is refused (`field`). A many-to-one or one-to-one relation
holds one record, not rows, and the rows of a many-to-many relation are
records of its join entity. A maximum gives the page the derived case
`<relation> with more than <maximum> rows`. Whether rows are edited inline
or in a dialog is the stack's.

### Page elements

A form picks a field that holds another record's key from a list of those
records. It says when a field is read-only or hidden, checks rules across
its fields and asks for a field twice. A task checks and asks twice as a
form does. An action is offered only in some states and may ask for a
reason:

    loan-form:
      kind: form
      entity: Loan
      fields: [memberId, bookId, lentOn, dueOn, pin]
      pickers:
        memberId: { source: listMembers, shows: [cardNumber, fullName] }
      fieldConditions:
        dueOn: { readOnlyWhen: 'lentOn == dueOn' }
      checks:
        due-after-lent: { expression: dueOn > lentOn, message: A copy is due after the day it is lent., field: dueOn }
      enteredTwice: [pin]
    members-list:
      kind: list
      actions:
        - { label: Deactivate, kind: operation, target: deactivateMember, when: 'status == "active"', confirm: "Deactivate this member?", reason: reason }

- `pickers` are a form's, keyed by a field it shows. The record's entity is
  the target of the many-to-one relation of the page's entity whose `via` is
  the field. `source` is an operation whose `listOf` names that target.
  `shows` are the target's fields a person reads to choose. `fills` sets
  other fields of the form from the chosen record, each from a field of the
  same type. Every role that may open the form may also call the source
  (`picker`).
- `when` on an action is an expression over the record it acts on. That is a
  row of a list, or the record a view or an edit form shows. A form without
  `source` creates a record, so its actions have no `when`.
- `reason` applies on an action that runs an operation and has `confirm`. It
  names the request-body property that carries the reason typed in the
  confirmation, a string the body requires (`action`).
- `fieldConditions` are a form's or a view's, keyed by a field it shows.
  `readOnly`, `readOnlyWhen` and `hiddenWhen` are over the record.
  `readOnlyUnless` and `hiddenUnless` name a permission the caller must hold
  to change or see the field. So a field's mode differs by role without
  naming a role (ADR-197). The permission is declared, and some caller who
  opens the page lacks it. The validator refuses the page's own permission,
  `public`, `nobody`, and `signedIn` on a page that needs another
  (`form_field`). `hiddenUnless` hides a field on the page only. The
  operation still answers it, so the server leaves out of the response what
  a role must never receive. Every field of a view is read-only already. A
  page is one mode: a form without `source` creates, a form with one edits
  and a view shows. A field hidden in a mode is one that page does not list.
- `checks` are a form's or a task's, keyed in kebab case. Each is an
  `expression` over the fields it shows, a `message` in a full sentence and
  the `field` it shows beside. `enteredTwice` names fields a person types
  twice; the second entry is compared and never sent. On a task the fields
  are the properties of the request body it sends. So a confirmation the
  operation takes is checked against the password before the send:

      reset-password:
        kind: task
        submit: resetPassword
        fields: [code, newPassword, confirmPassword]
        checks:
          confirmation-matches: { expression: confirmPassword == newPassword, message: The two passwords are not the same., field: confirmPassword }

Each expression is in the subset under Expressions and gives true or false,
never null. On a form that creates a record it names the fields the form
shows. On a task it names the request body properties it shows, and
elsewhere the entity's fields. The misuses are `picker`, `action` and
`form_field`. An expression that does not parse, names what it cannot or has
the wrong type is an expression error. The techspec lists every element of
every page.

### Accessibility

The specification names its target once, in the design:

    accessibility: { standard: WCAG 2.2, level: AA }

With it, every field a page shows or filters by has a `title`
(`accessibility`). `title` is JSON Schema's keyword and the label a person
reads beside the field (WCAG 2.2, 3.3.2 and 2.4.6). No two actions of a page
share a label (4.1.2). Without it, neither is checked; the theme's contrast
is checked either way. The techspec lists the level's criteria that the
design settles or leaves to the generator, and says who meets each.
Commissioning checks every other criterion.

### Theme

The visual design is one object, `theme`, in `design/theme.yaml`. Its
`tokens` are in the format of the W3C Design Tokens Community Group. They
are groups and tokens, each token a `$value` and a `$type` given by it or a
group above. An alias of another token is written `{group.token}` and takes
that token's type when nothing else gives one. SpecArch keeps and does not
read the format's `$description`, `$extensions` and `$deprecated`:

    theme:
      tokens:
        color:
          $type: color
          text: { $value: { colorSpace: srgb, components: [0.1059, 0.1216, 0.1412], hex: "#1b1f24" } }
          background: { $value: { colorSpace: srgb, components: [1, 1, 1], hex: "#ffffff" } }
          accent: { $value: { colorSpace: srgb, components: [0.0431, 0.3608, 0.6784], hex: "#0b5cad" } }
          link: { $value: "{color.accent}" }
        space:
          $type: dimension
          small: { $value: { value: 8, unit: px } }
      modes:
        dark:
          color.text: { colorSpace: srgb, components: [0.902, 0.9098, 0.9216], hex: "#e6e8eb" }
          color.background: { colorSpace: srgb, components: [0.0627, 0.0706, 0.0784], hex: "#101214" }
          color.accent: { colorSpace: srgb, components: [0.4235, 0.6902, 0.9608], hex: "#6cb0f5" }
      pairs:
        - { text: color.text, background: color.background, use: text }
        - { text: color.link, background: color.background, use: text }

The types taken are color, dimension, fontFamily, fontWeight, duration (ms
or s) and number. color is in the srgb space, three components from 0 to 1,
with an `alpha` and a `hex` that match its colour. dimension is px or rem. A
number is written in decimals: a hexadecimal, octal or binary integer and a
digit separator are refused. `modes` gives tokens, by path, another value;
the tokens' own values are the default. Each pair is a `text` colour on a
`background` colour, with its `use`. The uses are `text`, `largeText` (18
point, or 14 point bold) and `control` (the parts of a control and
graphics). Its contrast must reach what WCAG 2.2 asks of the use, in every
mode. It is AAA when the accessibility target is AAA, and AA otherwise,
since WCAG asks no contrast at level A. The ratios are 4.5:1 for text and
3:1 for large text and controls. At AAA they are 7:1 and 4.5:1 for text
(1.4.3, 1.4.6, 1.4.11). A translucent colour in a pair is refused, since its
contrast depends on what lies beneath. Every rule here is `theme`. How a
token becomes code is the stack's.

### Views

A list page shows a row of one entity with names and counts joined onto
it. That row is a view, under `views`, named like an entity:

    LoanRow:
      description: A loan as the desk's list shows it.
      from: Loan
      properties:
        memberName: { path: member.fullName }
        branchName: { path: member.branch.name }
    MemberRow:
      from: Member
      properties:
        openLoans: { count: loans }
    MemberWithLoans:
      from: Member
      properties:
        loans: { rows: loans }

A view holds one row per record of its `from` entity and carries every field
of it, audit and deleted fields included. So its key still names one record.
Each property it adds is exactly one of `path`, `count` and `rows`. `path`
is relations separated by dots, each leading to one record (many-to-one or
one-to-one), ending in a field. `count` is a relation that leads to many
(one-to-many or many-to-many). `rows` is a one-to-many relation whose
records the view carries. A path has its field's type and is null when a
relation on it has no record. A count is a 64-bit integer and leaves out
softly deleted records. Rows are a list of the relation's target, empty when
it has none, without softly deleted records. The rows of a many-to-many
relation are records of its join entity, so they are carried through the
entity's one-to-many relation to the join entity. A property may not repeat
a field of the entity, and a view may not share an entity's name (`view`).

Rows are how a record is read with the records of a relation, as a form that
edits them as child rows loads it. A list holds one row per record, so a
view with rows is never a list's subject (`list_of`). Rows are no column in
SQL: a SQL view holds one row of plain columns per record. The rows are the
related table's own, read through the relation's key. A view that adds only
rows has no SQL view at all.

A view is never written. It may be a response item, as
`$ref: "#/views/LoanRow"`. It may be the subject of a list, as
`listOf: { view: LoanRow, ... }`, whose whitelists name the view's fields.
It is refused under a request body (`view`). The SQL standard lets a view be
updated only when it reads one table without grouping, and engines differ
beyond that. So a write goes to the entity, its one place. In SQL a view is
named as a table is: the view's name in snake case, unless the
implementation file's mapping names it (`target: view loan_rows`).

### The namespace of an entity

`namespace` at an entity says in which namespace of the database its table
stands (ADR-265). SQL calls it a schema:

    entities:
      Loan:
        type: object
        namespace: lending

Name one for each entity: that is the standard way. The full name,
`lending.loans`, then says to which part of the system a table belongs, and
two parts can each have a table `notes`. `specarch validate` does not report an
entity without one, so a small system can leave it out.

The generated SQL, the scripts, the seed data, the queries, the entity diagram
and the documents write the full name. The mapping of an implementation file
names the table alone, `target: table loans`. `specarch generate sql` refuses a
mapping that names a schema for an entity with no `namespace`. A view stands in the namespace of
the entity that it reads from. `docs/generators.md`, SQL migrations, says how
each engine gets its namespaces.

### Value objects

Data passed around but not stored, with no identity of its own, is a schema
under `schemas`. Examples are a diagnostic, a request's summary and a
token's claims. OpenAPI names such shapes the same way under
`components.schemas`:

    Diagnostic:
      description: One thing a check found, passed back and never kept.
      type: object
      properties:
        severity: { $ref: "#/enums/Severity" }
        text: { type: string, maxLength: 200 }
      required: [severity, text]

A schema has `type: object`, `properties` and `required`, and nothing only a
stored record has: no primary key, relations, constraints, states, validity,
audit or deletion. A request body, a response, a message's payload and
another schema's property refer to it as `$ref: "#/schemas/Diagnostic"`. A
derived case reads a request body's required properties through it as
through an entity. An entity may not relate to a schema, since a relation
leads to a record and a schema has none. A schema may not share the name of
an entity or a view, since all three become schemas of one interface
(`value_object`). `generate sql` writes no table for a schema;
`generate openapi` writes it under `components.schemas` as it is.

An entity's field may hold a schema, or a list of them, as a part of the
entity's record (ADR-063):

    Member:
      properties:
        address: { $ref: "#/schemas/Address" }
        preferences: { $ref: "#/schemas/Preferences", storage: json }
        phones: { type: array, items: { $ref: "#/schemas/Phone" } }

`storage` says how the value is kept in the entity's row. `columns`, the
default for one value, gives each part a column named after the path to it:
`address_street`, `address_location_latitude` for a schema inside the
address. A part's column is NOT NULL only where the part and every value
above it are required. An optional value gets a check that it is wholly
absent or has every required part. `json` keeps the whole value in one
column of the dialect's JSON type, and is the only storage for a list. A
list queried row by row has an identity, so it is an entity related to its
owner. In columns a value may not hold a list of schemas, itself at any
depth, or a reference to an entity. An optional one needs a required part
that is never null. Without it a row could not be told from one with every
part empty. `storage` goes only on an entity's own field that holds a
schema. Each is refused as `value_object`. In the interface the field is a
reference to the schema whatever its storage.

A specification read from sources finds the value again (ADR-077).
`extract openapi` writes an entity property referring to a component schema
as a reference, with `storage: json` where columns would be refused.
`extract database` writes a JSON column as a field of type `object`, with a
question asking which schema it holds. `specarch merge` writes each field
holding a schema out as `generate sql` does. It reads the code side's
columns back as that field where they are exactly what it writes. That means
every part's column, with type, width and nullability, and the check that an
optional value is absent or complete. Where they differ it asks at the
field. No tree may name a field while an entity's columns are every part of
a schema under one prefix. Then it asks whether they are one value.

### Secrets

A setting under `configuration` says whether it is a `secret`. A secret's
value is never written anywhere in a specification or an implementation
file: not as a `default`, not under a deployment's `configuration`. The
validator refuses both (`secret_value`). The setting's description says
where the value comes from, such as the host's secret store.

### Settings that switch an element on

An operation, a command or a page served only while a setting is on names it
under `enabledBy`. The setting is a boolean of `configuration`. The
validator refuses a name that is not a setting, or a setting of another type
(`setting`). A switch has two positions, and anything else would need a
comparison written somewhere. With the setting off the element is refused as
not available, and the derived case `disabled by <setting>` asks for a test
of it.

    paths:
      /exports:
        post:
          operationId: startExport
          enabledBy: exportsOn

### Expressions

`check` constraints and `formula` strings are written in a small subset of
CEL, the Common Expression Language (cel.dev). Its syntax is the one C, Java
and JavaScript use, so most readers already know it. Its type rules are
strict: values of different types never mix without a written conversion.
CEL is strict on purpose. An implicit conversion loses precision without
anyone seeing it (an int64 turned into a double, a decimal into a float). So
write every conversion where it happens.

A check is one expression that gives a bool, and so is the `where` of a
unique constraint. The fields must be unique only among the records it holds
for. A role's `rows` rule gives a bool over an entity's fields and the
caller's properties. A formula is one expression whose type is the
algorithm's output type. The validator parses every expression and refuses
anything outside the subset by name. It checks every name and type against
the declared fields and inputs. It evaluates every formula on its worked
examples.

Types in expressions are CEL's: `int`, `uint`, `double`, `string`, `bool`,
`bytes`, `timestamp` and `duration`. SpecArch adds three that CEL does not
have: `decimal`, `date` and enum values. `int` covers every integer field,
int32 included, and the field's width is checked when a value is computed.
CEL has no decimal because it was built for protocol buffers, which have
none; money needs one.

| Part | Example | Meaning |
|---|---|---|
| int | `21`, `-3` | a 64-bit integer |
| uint | `21u` | an unsigned 64-bit integer |
| double | `0.5`, `2.0` | a 64-bit float; `2` is an int and `2.0` a double |
| string | `"open"`, `'open'` | text, in double or single quotes |
| bool | `true`, `false` | |
| `null` | `returnedAt == null` | no value; only for a field that allows null |
| name | `dueOn` | a field of the entity (in a check or a row policy) or an input of the algorithm (in a formula) |
| `caller.<property>` | `memberId == caller.memberId` | a property of the caller, in a row policy only; the one place a `.` may appear |
| `( )` | `(a + b) * c` | grouping |
| `-x` | `-discount` | negation |
| `!x` | `!active` | not |
| `*`, `/`, `+`, `-` | `subtotal + tax` | arithmetic on two values of the same numeric type |
| `==`, `!=` | `status == "open"` | equal, not equal; same type on both sides |
| `<`, `<=`, `>`, `>=` | `copiesAvailable <= copiesOwned` | order; same type on both sides |
| `&&`, `\|\|` | `returnedAt == null \|\| returnedAt >= loanedAt` | and, or |
| `c ? a : b` | `daysLate > 0 ? 1 : 0` | `a` when `c` holds, otherwise `b`; both of one type |
| `int(x)` | `int(round(total, 0))` | to int, from uint, a string of digits, or a rounded decimal or double |
| `uint(x)` | `uint(count)` | to uint, from int or a string of digits |
| `double(x)` | `double(count)` | to double, from int, uint or decimal; the result is approximate |
| `decimal(x, scale)` | `decimal(daysLate, 0)`, `decimal("0.50", 2)` | to decimal with that scale, from int, uint, a quoted number, or a decimal of no larger scale |
| `string(x)` | `string(count)` | to string |
| `date(x)` | `dueOn > date(loanedAt)` | the calendar date of a timestamp in the specification's `timeZone`, and in UTC when it declares none, which `time_zone` warns of at the call; or a quoted date: `date("2026-10-07")` |
| `timestamp(x)` | `timestamp("2026-10-07T09:30:00Z")` | a quoted RFC 3339 instant |
| `duration(x)` | `duration("P14D")`, `duration("PT2H")` | a quoted ISO 8601 duration in days, hours, minutes and seconds |
| date `+`, `-` duration | `dueOn == loanedOn + duration("P14D")` | a date moved by whole days, the date first and the days written in place |
| `size(x)` | `size(fullName) <= 200` | the length of a string or a list, an int |
| `round(x, places)` | `round(total, 2)` | a decimal or double rounded half away from zero; a decimal result has that scale |
| `floor(x)`, `ceil(x)` | `floor(hours)` | down or up to a whole number, keeping the type |
| `min(a, b, ...)`, `max(a, b, ...)` | `min(fee, replacementCost)` | the smallest or largest of two or more values of one type |

A date moves only by whole days written in place. `loanedOn + 14` is
refused, since a number names no unit. So is `duration("PT12H")` added to a
date, since a date has no time of day. `duration` reads the ISO 8601 form
every other duration of the meta-model uses. It does not read CEL's
`"336h"`, which has no day because CEL has no date.

Decimal scales are tracked. `+` and `-` give the larger of the two scales,
`*` the sum of the scales, and `min`, `max` and `? :` the larger. `/` gives
an exact result of no fixed scale, so round it before you return it. A
formula's decimal result must have no more places than the output's `scale`:
write `round(x, 2)` where the design wants rounding. A conversion that would
lose information is refused unless the rounding is written:
`int(round(x, 0))`, `decimal(round(x, 2), 2)`. A double cannot be turned
into a decimal at all, because the digits it lost cannot be brought back.

Nothing else is in the subset. There is no `%`, no `in`, no lists or maps
written in the expression and no field access with `.`. There are no macros
(`has`, `all`, `exists`, `map`, `filter`) and no other function. Each is
refused with a message naming it. A function called as a method,
`name.size()`, is refused with the call that replaces it, `size(name)`.
`round(x, ...)` replaces one given arguments, `total.round(2)`, only when
the subset has that function. Any other method, `code.startsWith("a/")`, is
refused with the list of the subset's functions. So following a refusal
never leads to a second one. Comparisons do not chain: `a < b < c` is an
error, written `a < b && b < c`. CEL itself lets numbers of different types
be compared. SpecArch does not, so every operator follows one rule, and you
write a mixed comparison with a conversion. Anything a real specification
needs beyond this list is added on purpose, with an example here.

A worked example's values have the declared types. An int32 or int64 is a
YAML integer and an int64 carried as text a quoted string of digits. A
decimal is a quoted string (`"0.50"`) with no more places than its scale. A
date is a quoted date and a timestamp a quoted RFC 3339 instant.

### Decision tables

An algorithm gives `table` in place of `formula` when its rule is a choice
by cases, after DMN 1.5's decision table (ADR-199). The inputs are its
columns. Each of its `rules`, in order, has `when` and `then`. `when` is a
condition on each tested input by name. `then` is the output, written as an
example's expected value. An input a rule does not name matches any value,
so a rule with no `when` matches every input.

```yaml
algorithms:
  mayLend:
    inputs:
      tier: { $ref: "#/enums/MembershipTier" }
      loansOpen: { type: integer, format: int32, minimum: 0 }
      outstandingFees: { type: string, format: decimal, precision: 10, scale: 2, minimum: 0 }
    output: { type: boolean }
    table:
      hitPolicy: first
      rules:
        - when: { outstandingFees: '> "0.00"' }
          then: false
        - when: { tier: standard, loansOpen: "< 3" }
          then: true
        - when: { tier: extended, loansOpen: "< 6" }
          then: true
        - then: false
    pseudocode: ...
```

| Condition | Example | Matches |
|---|---|---|
| a value | `tier: standard`, `loansOpen: 3` | the input equals it; written as a worked example writes it |
| a comparison | `loansOpen: "< 6"`, `fee: '>= "12.50"'` | `<`, `<=`, `>`, `>=` or `!=` and a value |
| comparisons joined by `and` | `loansOpen: ">= 3 and < 6"` | a range: all of them hold |
| `null` | `returnedOn: null` | the input is null; only for an input that allows null |
| a list | `tier: [standard, extended]` | any of its items |

A value or a comparison never matches null. A table tests inputs of type
int, uint, decimal, double, date, enum, bool and string. A string and an
enum are tested only by a value or `!=`. A formula works out anything else.
An input of another type, such as a timestamp, may still be an input that no
rule names. Every rule matches any value of it, and the table is checked
over the others. A string or enum condition that begins with `<`, `>` or
`!=` is read as a comparison. So a table cannot match a value that itself
begins so, such as `<none>`. Test it with a formula.

`hitPolicy` is `unique` or `first`, always written. Under `unique` at most
one rule may match any inputs. Two rules that both match some inputs are
`table_overlap` at the later one, naming the inputs. Under `first` the first
matching rule gives the output. A rule the earlier ones always match first
is a `table_overlap` warning, since it is never reached. Under both, inputs
no rule matches are `table_gap` at `rules`, written as whens you can paste
in as rules. Under `first` a last rule with no `when` also takes them. Under
`unique` it would overlap every other rule. The input's `minimum`, `maximum`
and exclusive bounds, an int32's range and a uint's zero limit the question.
A condition or an output that cannot be read is `decision_table` at it, and
the table is then not checked for overlap and gaps. A condition that holds
for no value of its input is a `decision_table` warning, since the rule
matches nothing. An input whose bounds leave it no value is `decision_table`
at the input. An enum input whose `$ref` does not resolve is `ref_type` at
the `$ref` alone. With no rule naming it, the table is checked over the
other inputs. With a rule naming it, the table is not checked until the enum
resolves.

Each rule is a worked example. Its inputs are the first values it reaches,
under `first` those no earlier rule matches, and its expected value is its
`then`. `examples` is then optional. Given examples are evaluated through
the table as a formula's are. An example that two rules match under
`unique`, or that no rule matches, is `example_error`. `specarch try`
evaluates the table on each rule's example and each worked example, a step
per rule tested.

### Tests

Tests are part of the specification, split along the same line as everything
else. The specification's `tests` say what must hold on every stack. An
implementation file's `testing` says how one stack runs them, plus its own
code's tests (unit and integration suites, fixtures, mocks, performance
targets, platforms).

A design test is about one subject. It is an `operation`, `command`, `page`,
`route`, `job`, `gateway`, `flow`, `workflow` or `requirement`. It is also
an `entity`, with one of its `constraint`s or `transition`s or alone for its
state machine. It has a `level`, `system` or `acceptance`. A `system` test
exercises the system through its interfaces as a client would. An
`acceptance` test shows a stakeholder that a requirement is met, and names
it under `verifies`. Unit and integration tests belong to the
implementation's suites, which carry the same `level` key. It is marked
`scenario: golden` for the path that succeeds or `scenario: red` for a
failing path. It says what happens in three plain sentences: `given`, `when`
and `then`. For a generator a test may add `fixture`, `input` and `expect`.
`fixture` is the caller and existing records, `input` what the call carries.
`expect` is the status, exit, body, state and messages after. They use the
design's vocabulary and are checked against it (`test_data`;
`docs/test-generation.md` gives the shapes). There is no test language
beyond that. In a tree, each test is `tests/<name>/test.yaml`, with the
scenario's data files beside it, for what structured keys cannot hold. A
test says one thing one way, so a test with `input` has no `input/` folder.
One with `expect` has no `expected/` folder:

    tests/lend-limit-reached/test.yaml
    tests/lend-limit-reached/input/request.json
    tests/lend-limit-reached/expected/response.json

    operation: createLoan
    level: acceptance
    scenario: red
    covers: [response 409]
    given: a standard-tier member with three open loans
    when: createLoan is called for a fourth book
    then: it answers 409 and no loan is created
    verifies: [LIB-3]

Every operation, command, page, constraint and transition needs at least one
golden scenario and its red ones. Any golden test of it is its success case.
When there is none, the suggested test carries the design's outcome (the 2xx
response, exit 0, the page shown, the state reached). A requirement and a
state machine are subjects of a different kind: every case is golden and
asked for on its own.

A suggested test is named after its subject, then its case:
`create-loan-missing-member-id`. The subject's name becomes a valid test
name first, kebab-case with a letter first. Requirement `AB-1.2` gives
`ab-1-2-acceptance-1`. Every run of characters other than small letters and
digits becomes one hyphen. A name that starts with no letter takes its
subject key in front. Two subjects of one key with different names may give
the same valid name, as `AB-1.2` and `AB-1_2` do. Then each after the first
in document order takes a suffix, `-2`, `-3`. Subjects of different kinds
may give the same name, as page `sign-in` and operation `signIn` both give
`sign-in`. Then each takes its subject key in front: `page-sign-in-succeeds`
and `operation-sign-in-succeeds`.

- A `requirement` subject has one case per acceptance criterion,
  `acceptance 1`, `acceptance 2` and so on, with the criterion as its
  outcome; its tests are usually `level: acceptance`.
- An `entity` alone is its state machine, declared by `stateField` and
  `transitions`. Its cases are its paths from an initial state (one no
  transition reaches) to a terminal state (one no transition leaves). They
  take the transitions in document order and never visit a state twice.
  Their states name them: `open to overdue to returned`.

The validator derives the cases a subject needs from the rest of the
specification. Each case has a frequency, how often users make that
mistake:

| Found in the design | Case | Scenario | Frequency |
|---|---|---|---|
| a required field of a request body | `missing <field>` | red | frequent |
| a required part of a value object a body field holds, at any depth, or of each item of a list of them | `missing <field>.<part>` | red | frequent |
| `minimum` / `maximum` of a field or parameter | `<field> below minimum N` / `<field> above maximum N` | red | occasional |
| | `<field> at minimum N` / `<field> at maximum N` | golden | occasional |
| `exclusiveMinimum` / `exclusiveMaximum` | `<field> at exclusive minimum N` / `... maximum N` | red | occasional |
| `minLength` / `maxLength` | `<field> shorter than N characters` / `<field> longer than N characters` | red | occasional |
| | `<field> of N characters` | golden | occasional |
| `minItems` / `maxItems` | `<field> with fewer than N items` / `<field> with more than N items` | red | occasional |
| `pattern` | `<field> not matching its pattern` | red | frequent |
| an enum | `<field> not one of its values` | red | frequent |
| a format that values can break (email, uuid, date, decimal...) | `<field> not a valid <format>` | red | frequent |
| a permission other than `public` on an operation, command, page or route | `denied without <permission>` | red | frequent |
| `signedIn` on an operation, command, page or route, in place of the case above | `denied when not signed in` | red | frequent |
| a path parameter, or a route parameter of a page | `not found <parameter>` | red | frequent |
| a route | `method not allowed` | red | occasional |
| a route serving files | `not found file` | red | frequent |
| | `path outside the folder` | red | critical on its own |
| a route serving health | `unhealthy` | red | critical on its own |
| a body field that is the `via` of a relation of the entity the operation returns | `not found <field>` | red | frequent |
| a unique constraint of the entity a POST with a 201 response creates | `duplicate <constraint>` | red | occasional |
| a channel the operation `emits` on | `dependency fails <channel>` | red | rare |
| a dependency the operation `calls` | `dependency fails <dependency>`, `dependency times out <dependency>` | red | rare |
| an `idempotencyKey` | `repeated with the same <key>` | golden | frequent |
| | `<key> reused for another request` | red | occasional |
| a `handshake` on an operation | `expired handshake <name>` | red | frequent |
| a body field that is the `via` of a relation to an entity with `validity` | `expired <field>`, and with `from` `not yet valid <field>` | red | occasional |
| a GET answering a list of an entity with `deletion: soft` | `deleted <Entity> not listed` | golden | occasional |
| a GET by a path parameter answering an entity with `deletion: soft` | `deleted <Entity> read` | red | occasional |
| an operation with `listOf` | `page beyond last` | golden | occasional |
| an operation with `listOf` | `page size above <maximum>`; with `sortable`, `sort by a field not sortable`; with `filterable`, `filter by a field not filterable` | red | occasional |
| an operation with `limits.maxRequestBytes` | `request larger than <n> bytes` | red | occasional |
| an operation with `limits.rate` | `rate exceeded` | red | occasional |
| a job | `runs twice` | golden | critical on its own |
| a job that calls a dependency | `dependency fails <name>`, `dependency times out <name>` | red | critical on its own |
| a job with `retries` | `an item fails every try` | red | occasional |
| a process, for each signal it honours | `signal <name>` | golden | frequent for `SIGTERM`, which every stop and deploy sends; occasional otherwise |
| a process, for each setting it reads | `setting invalid <name>`, or for a secret `secret missing <name>` | red | frequent |
| a process | `exit <status>` for each non-zero exit code | red | frequent |
| a process restarted `always` or `onFailure` | `restarted after a crash`, and with its limit `crash loop given up` | red | critical on its own |
| an approval of a workflow | `refused at <step>`, `approval without <permission>` | red | frequent |
| | `deadline passes at <step>` | red | critical on its own |
| a workflow with an approval | `requester approves own request` | red | critical on its own |
| a `session`, for every permission other than `public` | `denied with expired session` | red | frequent |
| a `guard` with a precondition | `guard precondition fails` | red | occasional |
| a `guard` | `concurrent write` | red | rare |
| a 4xx or 5xx response | `response <status>` | red | occasional |
| a command | `usage error`, and `exit <status>` for each non-zero exit code | red | frequent |
| a check constraint / a unique constraint | `violates <constraint>` / `duplicate <constraint>` | red | occasional |
| a unique constraint with `where` | `duplicate outside the condition` | golden | occasional |
| an operation, command or page with `enabledBy` | `disabled by <setting>` | red | frequent |
| a check constraint that can be false in more than one way | `violates <constraint>: <clause> is false`, one per way (below) | red | occasional |
| an acceptance criterion of a requirement | `acceptance <N>` | golden | occasional |
| a path of a state machine | `<state> to <state> to ...` | golden | occasional |
| a transition | `from wrong state` | red | frequent |
| a picker of a form | `picker <field> finds nothing` | red | occasional |
| an action with `when` | `<label> not offered` | red | occasional |
| an action with `reason` | `<label> without a reason` | red | frequent |
| a check of a form | `violates <check>`, or one per way it can be false | red | frequent |
| a field entered twice | `<field> entered twice differently` | red | frequent |

A check constraint whose expression joins clauses with `&&` or `||` is a
decision table (ISO/IEC/IEEE 29119-4, 5.2.6). There is one red case per way
it can be false. Each clause of an `&&` fails alone, and all disjuncts of an
`||` fail together. The case names the false clauses in the expression's own
text, `violates copies_in_range: copies >= 0 is false`, so every build names
it alike. A constraint false in only one way keeps the plain
`violates <constraint>`. A case name holding a colon or a quote is quoted in
`covers`.

An acceptance case is chosen when its requirement names a `harm`. A path is
chosen when one of its transitions satisfies a requirement with a harm. The
others are left out, as below.

A field or a parameter's schema may replace the frequency of every case
derived from it with `mistakes`. The cases are its limits, pattern, enum and
format, and `missing` or `not found` for it:

    fullName: { type: string, maxLength: 200, mistakes: rare }
    email: { type: string, format: email, mistakes: frequent }

A requirement may name what is at stake when it is not met, under `harm`:
`data-loss`, `money`, `security`, `safety`, `privacy` or `availability`.
`priority` does not do this: it says whether a release may go without the
requirement, not what its failure costs.

    LIB-3:
      statement: A member shall have at most three open loans.
      harm: [money]

A requirement may also name the release it is meant for, under `release`, by
version. A release record of that version must exist, planned or released
(`record_ref`). So you write a scope split into a first and a later release
in the requirements. The test plan groups requirements by release with the
tests that verify each.

Each derived case then has a rank. It is `critical` when its subject
satisfies, under its own `satisfies`, a requirement with a harm. It is also
`critical` when nobody exercises it by hand (a failing or slow dependency,
two writers on one record). It is `frequent` when its frequency is frequent,
and `other` otherwise. The validator warns once for every critical or
frequent case no test lists under `covers` (`test_case_missing`), with a
test to copy. Cases of rank `other` that no test covers are left out. The
test plan lists them under "Derived cases left out", each with the reason.
Writing a test for one removes it from the list. Once a requirement names a
harm, the traceability matrices have a Harm column.

One test may cover several cases when they are one scenario (a lookup that
answers 404 covers `not found memberId` and `response 404`). A test with
`notApplicable` and a written reason, instead of given, when and then,
covers a case that does not apply. In a file on 0.2 or later, a test
`specarch derive` would write and nobody has is an error. That is a chosen
case no test covers (`test_case_missing`), and a subject with no golden test
when the design gives its success (`test_golden_missing`). A subject an open
must or should question holds up keeps a warning, since derive leaves its
tests out too until someone answers the question. So does a subject with no
red scenario and no derived red case (`test_red_missing`), which has no case
to write. Derive runs past these errors, since they are what it settles, and
`specarch extract` and `specarch merge` run it into every tree they write.
In a file that says `specarch: "0.1"` its missing tests are warnings. Its
one warning at the `specarch` line (`meta_model_version`) names
`specarch derive` before `specarch upgrade` (ADR-055). A file that says
`"0.2"` is told that 0.3 and later reserve the name `caller` (ADR-094).

An implementation file's suite names the design tests it runs, by name
(`designTests`) or by subject (`designTestsOf: [{ command: validate }]`), or
says `implementationOnly: true`. It carries its `level`: a suite that runs
design tests is `system` or `acceptance`, an implementation-only suite
`unit` or `integration`. The validator checks every name it gives exists.

### Commissioning records

A commissioning run's results are records, not design: a fact about one run.
They live outside the specification, one file per run, under
`records/commissioning/` beside the specification's folder, named by date
and environment (`records/commissioning/2026-10-07-production.yaml`). Each
holds the `environment`, the `date`, the specification `version` and the
build and the `operator` as a role. It holds `results` keyed by check name
with `result` (pass, fail or skipped) and a `note`. It holds the `signoff`
with who signed and when. The commissioning procedure
(`specarch document commissioning`) is the form a run fills in. A
commissioning record is one kind of record; `docs/maintenance.md` describes
them all and the rules the validator checks them against.

### Approval records

`specarch approve --by <stakeholder> --session <ID>` records that a
stakeholder read the documents of a specification and approves it for code
generation, as `records/approvals/<version>.yaml` beside the
specification's folder:

    specarchRecord: "1.0.0"
    kind: approval
    version: 1.4.0
    approvedBy: product-owner
    date: "2026-10-08"
    session: SES-4
    documents: [techspec, requirements, testplan]
    digest: sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
    commit: 13a7741636f5c3a996cded5502e9af89aeef6161

The record is written only when the specification has no error and no `must`
or `should` question. `--by` must be one of its stakeholders and have been
heard. Every configured document on disk must be what the specification
generates now. A role is heard, as the rule `unheard` reads it, when a
communication record names it as `from` or `to`. So is one a session or test
session lists under `present`, an interview source lists among its
`participants` or a decision names under `decidedBy`. approve refuses a role
never heard, whether or not anything relies on it. It says how to record the
session in which it read the documents (ADR-239). The session, given with
`--session`, is the session, test session or communication record in which
the role read them. It must list the role under `present`, or as `from` or
`to` of a communication (`approval_session`). It must be a record of exactly
one of those kinds (`record_ref`). approve refuses one that is not, and
validate checks every approval record's `session` the same way. Without
`--session` approve warns that the approval names no session, and writes the
record. The digest is the SHA-256 of every `.yaml` file under the
specification's folder, in byte order of their relative paths. Each file
counts as its path, a zero byte, its bytes and a zero byte, without its
problem marks and the ticks of its elements. Any later change to one of
those files voids the approval; a mark or a tick does not. The commit is the one the folder
was at. It is written when the folder is in a git repository with every file
under it committed. So `specarch diff` between that commit and the working
tree shows the next round's approver only what changed (ADR-224).
`specarch generate` refuses a target while a `must` or `should` question
blocks a section it reads. Those are the sections the implementation file
names under `targets.<name>.reads`, or every section. It also refuses
without an approval whose digest is the current files' digest.
`--unapproved` lets it through both and writes a draft that says so in every
file (ADR-086). An earlier approval of the same version is replaced.

### What the schema cannot check

JSON Schema validates shape: types, required keys, patterns, closed objects.
It does not know that `target: Loan` must name an entity of the
specification. It does not know that a `primaryKey` field must exist in
`properties`, or that a page's `columns` belong to its `entity`. It does not
know that a `transition` uses values of the state field's enum. It does not
know that a citation's `source` is declared or that a check's `environment`
exists. Those are cross-reference checks, made by `specarch validate`
together with the layout, expression, worked-example, access and
traceability checks. A tree that passes the schema can still fail the
validator.

## Markdown sections

The `specarch.md` file beside the root file explains the specification. The
sections follow arc42, trimmed to what a small system needs. Each heading is
fixed so a target can find it and so readers of different specifications
know where to look.

1. Introduction and goals: what the system is for, who uses it, the top
   quality goals.
2. Constraints: technical, organisational, legal; the `constraints` and
   `assumptions` of the requirements stage, explained.
3. Context: the system and its neighbours. The generated context diagram,
   once a dependency has a `kind` or a `protocol` or a channel a
   `carriedBy`.
4. Solution strategy: the few decisions that shape everything else, each
   pointing at its ADR.
5. Building blocks: generated entity diagram, then prose on each entity
   group.
6. Runtime view: for each operation, generated tables of its parameters,
   request body and responses, and a generated sequence diagram. A generated
   state diagram shows each entity with a `stateField`.
7. Deployment: the generated deployment diagram of each deployment whose
   servers are named. The environments, release and commissioning checks are
   in their stages.
8. Cross-cutting concepts: permissions table (generated), money, time,
   identifiers, error handling.
9. Architecture decisions: generated list from `decisions`, with a link to
   each.
10. Quality requirements: scenarios.
11. Risks and technical debt.
12. Glossary: the `glossary` section, explained where it needs it.
13. Requirements: the requirements and the traceability matrix are in the
    requirements stage and in the techspec; this section says where.

A section with nothing to say is left out; the others keep their numbers,
so section 8 is always cross-cutting concepts. A placeholder line would only
be noise for the reader.

## Mermaid diagrams: generated or hand-drawn

Generated diagrams sit between marker comments. A target replaces
everything between the markers and leaves the rest of the file alone. Never
edit inside the markers; edit the YAML.

    <!-- specarch:generate erDiagram -->
    ```mermaid
    erDiagram
      ...
    ```
    <!-- specarch:end -->

| Diagram | Marker | Source | Who draws it |
|---|---|---|---|
| `erDiagram` of entities, fields, keys, relations | `erDiagram` | `entities`, `relations` | generated |
| `stateDiagram-v2` of one entity with a `stateField` | `stateDiagram <Entity>` | `transitions` | generated |
| `sequenceDiagram` of one operation: client, service, algorithm, channels, answer | `sequenceDiagram <operationId>` | `paths`, `emits`, `algorithm` | generated |
| `sequenceDiagram` of one command: user, program, files read and written, exit statuses | `sequenceDiagram <command>` | `commands` | generated |
| `flowchart` of pages and their `actions` | `flowchart pages` | `pages` | generated |
| `flowchart` of one implementation's components: a node per layout entry, an edge per `dependsOn`, the libraries apart | `components <stack>` | an implementation file's `layout`, `dependsOn`, `libraries` (ADR-133) | generated |
| `flowchart` of one function of an operation's handler, a node per step by its id | | an implementation file's `mappings`, `handler` (ADR-144) | generated, in the technical specification only |
| permissions matrix (a Markdown table, not a diagram) | `permissions` | `roles`, `permissions` | generated |
| `flowchart` of the system's context in C4's style: a person per role, a system per service client, the dependencies by kind with their protocol, the channels they carry | `context` | `roles`, `clients`, `dependencies`, `channels`, `calls`, `emits`, `consumes` (ADR-134, ADR-135) | generated |
| `flowchart` of one deployment: a node per server with its name, kind, host and what it runs, a server that is a dependency drawn as that dependency | `deployment <deployment>` | an implementation file's `deployments`, `servers` with `name`, `kind`, `runs`, `dependency` (ADR-136) | generated |
| `flowchart` of one deployment's network: a subgraph per zone, an edge per link with its port and protocol, the dependencies no server is apart | `network <deployment>` | an implementation file's `deployments`, `zone`, `listens`, `links` (ADR-137) | generated |
| any explanatory sketch of an algorithm or a flow | | prose | hand-drawn |

`specarch document techspec` fills every marked region of the `specarch.md`
beside a root file. It writes the whole technical specification, every
generated diagram included, to `techspec.md` in the folder it owns. Its pdf
draws every diagram (`docs/document-formats.md`, Diagrams in the pdf). A
marker for something the specification does not have is an error. The
example in `examples/library-lending/` shows both.

## The rule for new keywords

Before adding a keyword, look for one in JSON Schema, OpenAPI, AsyncAPI or
that stage's standard that means the same. Take it with its exact meaning.
Add a SpecArch keyword only when none exists, mark it in the schema
description and add a row to the origin table above.
