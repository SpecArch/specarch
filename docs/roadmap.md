# Roadmap

Order of work after meta-model 0.1. Each step produces something that checks
the one before it. The validator checks the meta-model and the generators
check the validator. The real projects check all of it.

Each entry says where it stands in the code. It is built, with the release
that first carried it and the file or conformance case that shows it. It is
partly built, with what is missing, or it is not built. A release is a tag;
1.11.0 is the latest.

## Releases

| Release | What it first carried |
|---|---|
| 0.1.0, 2026-10-07 | the validator in Go and in Swift (`cmd/specarch`, `swift/`) with the conformance suite `spec/tests/`; the documents techspec, requirements, test plan, traceability, deployment guide and commissioning procedure; the operation stage and its monitors |
| 0.2.0, 2026-10-08 | open questions, `specarch gaps`, the `questions` document, `specarch approve` and the gate on `generate` |
| 0.3.0, 2026-10-08 | `specarch derive`; `specarch diff`; change, defect, release and commissioning records with their rules; the `changes` and `releases` documents; `guard`, `dependencies`, `idempotencyKey`, `validity` and `session` |
| 0.4.0, 2026-10-08 | `specarch-gen-openapi`, with the dxlib dialect; `specarch-gen-sql`; `specarch-gen-go-dxlib`; `specarch-gen-tests-go`; `specarch idioms`; `views`, `jobs` and menus |
| 0.5.0, 2026-10-09 | `specarch extract` with the outline, database, router, documents, OpenAPI, permissions and pages readers; `specarch merge`; `specarch-gen-ui` for list pages in plain JavaScript; `specarch-gen-tests-swift` and `specarch-gen-tests-dart`; the page events, states and theme |
| 0.6.0, 2026-10-13 | meta-model 0.2 (`schema/specarch-design-0.2.schema.json`); the workflows reader; the Go reader on dxlib, `net/http` and the common routers; the Swift, JavaScript, Vue and Dart readers; `specarch-gen-ui-typescript` on Next.js and Carbon; `specarch-gen-bpmn`; the `problems` and `html` documents |
| 0.6.1 to 0.6.4, 2026-10-14 | the plans for the estate and for meta-model 0.3; the first estate points (a dump committed outside the code's repository, role names on the wire); a request body decoded into a struct in `extract go`; fixes to `merge` and the readers |
| 0.7.0, 2026-10-19 | the estate (`specarch-estate.yaml`, references between specifications, the module map); `specarch check`; `specarch facts`; `specarch-gen-sqlc`; indexes in `generate sql`; `implies`, `audience`, `middlewares`, the workflow table, documents in another language; the `handover` document |
| 0.7.1, 2026-10-20 | the techspec's parameters, request body and responses per operation; `extract go` reading a dxlib handler's decoded body and JSON answers where the registration declares none (ADR-140); every operation's handler followed into the code, recorded with its source and drawn as a flowchart (ADR-144); the designs of the diagram keywords (`docs/diagrams.md`) and of the gateway (`docs/gateway.md`), proposed; dxlib's encrypted API type as a handshake an operation names and large files as a stream it declares (ADR-145, ADR-146), read by `extract go`, served by the dxlib dialect and the go-dxlib target with a Go client, and shown in the techspec; this roadmap matched to the code |
| 0.7.2, 2026-10-20 | `specarch-gen-ui-swiftui`, the screens for the iPhone in SwiftUI (ADR-147), with `generate` finding a plug-in by the target's framework before the file's language, and the pages read once for both UI generators that write a page as data (`internal/genscreens`); the diagram keywords (ADR-133 to ADR-139): `specarch model`, the context, component, deployment and network diagrams with their markers, the rules `channel`, `depends_on`, `server`, `link` and `link_missing`, and lanes and ids in the BPMN output; caller context (ADR-106 to ADR-111, ADR-159): the identity module and the references into it, the chain by induction through `calls`, one audience per module, the scope case, the identity module's matrix and the chains in the techspec, and the readers of the client, application, caller and audience checks and of a grant's `client` and `through`; the user manual and the operations guide, with `remedy` on a problem type and `response` on a monitor (ADR-160); the gateway (ADR-141 to ADR-143): `gateways` with the rule `gateway`, its documents, the estate's gateway module, and the gateway table read by `extract gateway` and compared by `check`; `specarch-gen-scripts`, the guarded operational scripts in psql for PostgreSQL (ADR-158); meta-model 0.3 (`schema/specarch-design-0.3.schema.json`), named by `specarch version` in both builds; `specarch-gen-ui`'s view, form and task pages and the navigation between pages in plain JavaScript (ADR-152, ADR-153); `specarch decide`, `problems.sarif` and the `comparison` document (ADR-155 to ADR-157) |
| 0.7.3, 2026-10-21 | every call of the plain JavaScript screens through one transport, under the names on the wire `wireNames` gives, with dxlib's pre-key handshake and the streams (ADR-164); a command-line tool's commands in the user manual, with `info.program` and a command's `remedies` (ADR-165); a job's `deadLetter` and its steps in the operations guide (ADR-166); `specarch-gen-scripts` for MariaDB beside PostgreSQL (ADR-167) and a guard's `writes` (ADR-168); the client, application, caller and audience checks and the event writers in the swift, javascript and dart readers (ADR-169); `through` on a rule of the permission table (ADR-170); the derived cases reading the identity module given in the same run (ADR-171); `link_missing` held by a must question on the environment a deployment installs (ADR-172); `specarch model` listing an operation's `via` and a role's `through`; `RUN_INSTRUCTION.md`, a specification from documents and code with the command alone; fixes to `generate ui`, `generate sql` on MariaDB, `derive`, `approve` and the handover and operations documents (BUG-035, BUG-036, BUG-038, BUG-041 to BUG-044, BUG-046, BUG-047, BUG-050 to BUG-052) |
| 0.7.4, 2026-10-22 | the swift, javascript and dart readers asking for the transaction token and `via` at a `Txn-Token` header read, as `extract go` does (ADR-173), which closes caller context; ADR-167 and ADR-168 accepted; both builds reading every YAML scalar as yaml.v3 does, integers in every base, floats with underscores and every tagged form held by one table of scalar forms (ADR-174 to ADR-176); a YAML syntax error worded the same by both builds, with the parser's own message on standard error, and the texts one build read and the other refused refused by both (ADR-177); fixes to `derive`, `validate`'s suggested test names, `extract go`'s question count, `extract javascript`'s mounted routers and the documents' marks at an implementation file's entry (BUG-030, BUG-031, BUG-033, BUG-045, BUG-048, BUG-049, BUG-054 to BUG-056) |
| 0.7.5, 2026-10-22 | every check that compares or counts an integer, the derived case names and the technical specification, manual and site reading a design's integer written in hexadecimal, octal, binary or with underscores as the schema check reads it, through one reader per build (ADR-178), held by `validate-integer-forms` and three document cases; fixes to `list_of`, `limits`, separation of duties and the derived case names (BUG-057, BUG-058) |
| 1.0.0, 2026-10-25 | meta-model 1.0.0, the first stable version (ADR-186, `docs/meta-model-1.0.0.md`): the design schema and its fragments at 1.0 with the version line in three parts, a role's `rows` renamed `rowPolicies` and the handover's `source` renamed `sourceDelivery` (the old keys deprecated and still read), the schema's conditionals requiring the key they read; the implementation file, record, idiom, estate and vocabulary formats and the model document at 1.0.0; 0.3, 0.2 and 0.1 read beside 1.0.0 with a warning; `specarch upgrade` with `--dry-run` in both builds, and extract and merge writing 1.0.0 trees; the tenant scope said once with `tenant` (ADR-179); the generated dxlib service applying the rows rules (ADR-180); `content` pages (ADR-181); sign-in through an OpenID Connect provider in the three UI generators (ADR-182); `custom` pages (ADR-183); generation across the estate with `--estate` (ADR-184); `storage: json` and the value object check on a field typed by another module's schema; a reference inside another module's element resolved through that module's dependencies (ADR-185); fixes to the flow step checks, the Next.js paging names and references across modules (BUG-060 to BUG-063) |
| 1.1.0, 2026-10-25 | the installed program saying what it can do and how to use it, from the definitions it was built with (ADR-187, SA-96): `specarch help <topic>` with the area guides and each command's reference, `specarch guide [--agent]`, `specarch capabilities [--json]` as an MCP-compatible tool listing with a JSON Schema 2020-12 input schema per command and per plug-in target, `--capabilities` in every plug-in, `--json` on every command with versioned output and error objects and stable error codes, `--dry-run` on every command that writes, and `AGENTS.md` kept equal to `specarch guide --agent` |
| 1.2.0, 2026-10-26 | a decision naming the decisions it rests on under `restsOn`, one optional key in the 1.0 design and implementation schemas (ADR-188, SA-97); both validators refusing a `restsOn` entry naming a missing decision and a chain that comes back to its own decision (`decision_cycle`, at every entry on the cycle), and warning at a current decision resting on a superseded one (`decision_superseded`, naming the successor); `specarch decision why` and `specarch decision rests` printing the chain each way, with `--json`; the technical specification and the site linking `restsOn` and `supersededBy`; the goal and the principle that a change carries its reason in `docs/principles.md` |
| 1.3.0, 2026-10-28 | `specarch try` in both builds, evaluating an algorithm's formula on its worked examples or on `--inputs`, with a proposed definition from `--file`, printing every operation and call with its value and failing a result whose type does not fit the output (ADR-195, SA-100); the idea record in `records/ideas/`, a proposal with its status, decision and what it `became`, checked in both validators (`idea_decision`, `idea_question`, `record_ref`) and named by `decision why` and `decision rests` (ADR-196, SA-101); `timeZone` at the root of the design, an IANA name, with `date()` of an instant read in it in both builds and `time_zone` at a wrong name or a `date()` without it (SA-99); the state machine and date-time designs, `docs/state-machines.md` (ADR-189 to ADR-194, SA-98), designed and not yet built; a role's home page, the reserved permission `signedIn`, a field's mode by permission and the navigation warnings (`role_home`, `navigation`), with the three ui generators opening each person's home (ADR-197, SA-102), and `navigate: callerHome` on a task page's answer (ADR-206); the workflow step kinds `decision`, `task` and `wait` and an operation step's `onFailure` and `compensatedBy`, checked in both validators, written and read in BPMN 2.0 (ADR-198, SA-103); an algorithm given as a decision table with a hit policy of `unique` or `first`, checked for overlap and gaps (`decision_table`, `table_overlap`, `table_gap`) and evaluated by `try` (ADR-199, SA-104); a dependency's authentication, rate limit and operations and a call's mapping, idempotency key, retries, error mapping and fire-and-forget mode, checked (`integration`) with the cases they make derived (ADR-200, SA-105); an idea's `inputMode: walkthrough` |
| 1.4.0, 2026-10-31 | a call's mapping holding worked examples, each its `inputs`, `sent`, `answer` and `kept`, checked in both validators under `example_input`, `example_expected`, `example_mismatch` and `example_error` (ADR-207, SA-106); `specarch try` taking an operationId and evaluating the mapping examples of its calls, `--json` under `tryOperation`; the Go, Swift and Dart test generators writing a test per mapping example through `MappingHarness`; `specarch decide` answering a question that blocks a decision with a record that rests on it, writing `restsOn` (ADR-208, BUG-065) |
| 1.5.0, 2026-11-04 | `specarch gaps --next`, one question at a time ranked by what its answer unblocks (ADR-209, SA-107); `specarch init`, `specarch help start` and the lean profile (ADR-210, SA-108); `processes`, the long-running programs a service manager watches, read from systemd units by `extract systemd` (ADR-211, SA-109); `extract documents` reading PDF, Word, PowerPoint, Excel and email (ADR-212, SA-110); `derive` drafting the fixture, input and expect the design fixes, and `--fill` (ADR-213, SA-111); `specarch mcp` and `specarch skill` (ADR-214, SA-112); `extract tables`, `check register` and the register generator for CSV, TSV and Excel registers (ADR-215, SA-113); `routes`, the application's document, a folder of files and a health check beside the operations (ADR-216, SA-114); a question blocking a key inside an extension block (ADR-217); `specarch-gen-ui-vue-htm`, web screens with no build step (ADR-218, SA-115); `specarch-gen-seed`, the development seed (ADR-219, SA-116); the communication, session, test session and deploy records, `specarch log`, `decide --record`, the communications and timeline documents and the rules `evidence`, `record_cited` and `unheard` (ADR-220, SA-117, SA-118); the acceptance loop settled: a remark from acceptance as a change record with its build, place and `cause`, required once analysed, a decision answering it, the approval's commit, and what an open change reaches (ADR-083, ADR-221, ADR-223, ADR-224); the specification's digest and element pointer in every generated file, and the trace in a build for an environment with `trace: true` (ADR-222, SA-57); the guide by situation in English and Indonesian (ADR-225, SA-119); an integration test per call into another module of an estate (ADR-226, SA-120); `generate deploy` (ADR-227, SA-121); test-run records and `specarch log test-run` from JUnit XML (ADR-230, SA-125); the technology-fit warning (ADR-231, SA-126); `specarch compare` (ADR-232, SA-127); a test package for a customer's environment, `generate tests --package` and `specarch run` (ADR-233, SA-128); the stakeholder confirmation, `stakeholdersComplete` and the warning `stakeholders_unconfirmed` (ADR-234, SA-129); `extract tests`, Gherkin feature files and test sheets read into tests, kept by `merge` (ADR-235, SA-131); a workflow keeping its as-is beside the to-be under `asIs`, the transition in the changes document and `specarch diff`, and `generate --as-is` (ADR-236, SA-130); `document progress`, the size, open work, unheard roles, the stakeholder list's confirmation, the effort a change request records and a burn-up per release, with `effort` on a change record (ADR-237, SA-132) |
| 1.6.0, 2026-11-05 | the intent stated in the requirements stage, `problem`, `goals` with their measures, `outOfScope` and `qualityGoals` in rank order, with the warnings `problem_missing`, `goal_unmeasured`, `goal_unserved`, `need_without_goal`, `scope_conflict` and `quality_goal_rank`, `specarch document intent`, `gaps --next` asking for the intent first and `init --problem`, `--goal` and `--out-of-scope` (ADR-244, SA-135 to SA-139; ADR-242 proposed for the work packages); `approve` refusing a role never heard and naming the session the documents were read in with `--session` (ADR-239, SA-133); `document --language` writing every document target in English or Indonesian (ADR-241, SA-134) and an Indonesian vocabulary for `extract documents` (ADR-240); the PDF reader reading tables from a tagged PDF's structure tree and refusing a PDF with no text layer (ADR-212, SA-110); the landing checks, regeneration and the release scan's govulncheck run on a Linux runner, and the Swift validator built and tested on Linux (ADR-243); the fixes BUG-073 and BUG-074 |
| 1.7.0, 2026-11-07 | work packages as records in `records/work-packages/`, each with its release, requirements, the packages it comes after, a status, an assignee and effort, checked by the error `work_package_cycle` and the warnings `work_package_order`, `work_package_overlap`, `work_package_release`, `work_package_not_ready`, `work_package_unverified` and `work_package_unconfigured`, listed in `document progress` and grouping the tests in `document testplan` (ADR-245, SA-140 to SA-142); `specarch plan`, which proposes packages for the accepted requirements of a planned release, names the one to start with `--next`, prints a one-page `--brief`, and writes or reads a tracker's CSV or JSON with `--export` and `--import` (ADR-246, SA-143 to SA-145); `specarch diff` failing the version check when a specification keeps the version of a released one (BUG-075) |
| 1.8.0, 2026-11-23 | seven design security warnings at the element to change, tagged as security rules in the problems file's SARIF: `object_unscoped`, `internal_key_exposed`, `refusal_reveals_record`, `query_from_caller`, `duties_unseparated`, `secret_unprotected` and `audit_not_append_only`, and a hashed field refused as a key, unique or searchable (ADR-247, SA-146, SA-147); `specarch document brd`, the business requirements document in the order of ISO/IEC/IEEE 29148, and `specarch document books`, the business requirements, requirements, technical and test books with front matter, a table of contents and the problems and gaps list (ADR-248, SA-148); `specarch document --format md\|docx\|pdf\|all`, every Markdown document as Markdown, Word or PDF, rendered by SpecArch's own writers, and `formats` on a targets entry with the warning `document_format` (ADR-249, SA-149) |
| 1.8.1, 2026-11-25 | every pdf, a document's or a book's, draws the Mermaid diagrams its Markdown carries, the entity diagram, the state diagrams, the sequences, the pages, the workflows and the context, component, deployment and network diagrams, as tagged figures laid out by SpecArch's own renderer, instead of printing their source (ADR-250) |
| 1.8.2, 2026-11-25 | scenarios, each one case of one stakeholder told as ordered steps across the operations, requirements, entity changes and tests, with branches as steps under a condition, checked by `validate` with a warning for a must requirement no scenario names, and shown by topic with a sequence diagram in the requirements and technical specification documents and traced both ways in the traceability matrix (ADR-251 to ADR-254, SA-150); a question's `consequences` per option, warned of where a must or should decision question leaves an option unexplained, and `gaps --next` printing why a question is asked and each option with its consequences, in text and `--json` (ADR-255, SA-151) |
| 1.8.3, 2026-12-01 | a menu, and an entry inside it at any depth, may carry `why`, `cites`, `origin` and `decidedIn`, so the `origin_missing` warning on a menu can be followed; the technical specification writes them after the menu; a file on an earlier meta-model, whose menu cannot hold them, is not warned (SA-18, BUG-077) |
| 1.9.0, 2026-12-14 | the two delivery modes, simplified scrum and simplified waterfall: `info.deliveryMode` in the design root, cycle and gate sign-off records, `specarch log signoff`, and the scope lock that finds a change to a locked file with no change request after its sign-off, each as a warning at its entry (ADR-259, ADR-260, SA-154 to SA-156); the writing standard, `info.writingStandard` of `ste` (Simplified Technical English, the default), `bits` (Bahasa Indonesia Teknik Sederhana) or `none`, with the warning `writing_standard` at each text that breaks it (ADR-256 to ADR-258, SA-152, SA-153); SpecArch's own texts written in its official languages; `origin_missing` and `diff` taking a section that is one object as one element (SA-18, SA-25, BUG-078, BUG-079) |
| 1.10.0, 2026-12-31 | who verified each element and when, the key `verified`, with `specarch verify` (ADR-262, SA-157); the section `risks` with the document `risks` and `info.refusesOpenHighRisks`, and `x-risks` changed to it by `upgrade` (ADR-263, SA-158); the section `principles`, the working principles with a check for each rule (ADR-264, SA-159); `namespace`, the schema of an entity's table, in the generated SQL and in the readers (ADR-265, SA-160); one style for every diagram, with the warning `diagram_budget` (ADR-261); generated SQL that each engine accepts and that keeps each value (ADR-266 to ADR-271, ADR-273 to ADR-275, SA-161); the errors `stakeholder` at a `decidedBy` and `enum_value` at a value of the wrong type (BUG-101, BUG-119); no internal role in a document for everyone (ADR-119); the same bytes of a pdf and an SVG on each processor (BUG-081, BUG-083); one build of the command, in Go (ADR-272). The release 1.9.0 has no tag of its own, so this tag also carries it |
| 1.11.0, 2027-01-02 | the page of `document html` with a tab for each book of `document books` and the tab Others for each value that no book shows, drawn by a Python program and a template that a project can replace, with the folder `page/` of a specification for what the project adds (ADR-276, SA-60); `document html --open`, which serves the page of one specification on this machine, where a person validates it, runs the commands that only read and ticks an element as verified (SA-162); a contents list of five levels, equal columns in a table of steps and a panel of chosen width in that page; a Markdown table of a text kept as a table in the page and in the books; a question with no `decidedBy` said as such by `gaps --next` and the documents (BUG-126) |

## 1. Validator CLI

Built, 0.1.0. Specified first, in SpecArch: `spec/` is the specification of
the `specarch` command, every stage of it, and `spec/implementation/go/` the
Go implementation of it. The validator checks the tree, which is the first
self-hosting check.

The program has one implementation of the specification, in Go, for macOS,
Linux, Windows and Android, with its own implementation file (ADR-272). It
passes the conformance suite, the tests stage `spec/tests/`. The suite holds
only inputs and the expected exit status, output and files, with no code of
any language, so another implementation can run it.

A single binary, `specarch validate <files>`, written in Go in this
repository. It checks design and implementation files and does what
JSON Schema cannot:

- cross-references: relation targets, primary-key fields, page columns and
  fields, transition states, requirement prefixes, `emits` targets, `source`
  and `submit` operation IDs, `algorithm` names;
- the expression language of `check` constraints and formulas, parsed, not
  pattern-matched;
- worked examples: the validator evaluates the formula on the inputs of each
  example. It must produce the expected value, so a wrong example fails
  validation rather than becoming a wrong test;
- fail-closed access: every operation and page has a permission that exists.
  Every permission is `public` or granted by at least one role;
- the interface boundary: no stack-specific key in a specification and no
  design in an implementation file. The `implements` and pointers of an
  implementation file resolve in its specification;
- the tree: the root file's `stages` and the folders agree, every file
  holds only its stage's sections, and every name is defined once;
- the life cycle: every link between stages resolves, no secret carries a
  value, and the traceability gaps are reported.

The program reads the JSON Schemas in `schema/` with
`santhosh-tekuri/jsonschema`, so the schema stays the single definition. The
conformance suite holds valid and invalid trees for every rule. The CI of
the repository runs `specarch validate spec examples` on
every push to `main` and every pull request. The validator is the first
thing to be in version control and anyone can run it. The lessons from an
earlier in-house language made this the first requirement.

A short on-ramp for small tools. `specarch init` writes the smallest
specification that validates, and `specarch help start` shows a first entity
and operation. `info.profile: lean` makes the tests that `specarch derive`
would write warnings rather than errors. It keeps every other rule, the
permission on every operation among them (ADR-210, SA-108,
`spec/tests/init-*`, `spec/tests/validate-profile-*`): built on main, in no
release yet. Setting a project up in one command follows Spec Kit.

Long-running processes are `processes` in the design, a program that a
service manager starts and watches, with no permission. It says how it runs
(`always`, `scheduled`, `onDemand`), the jobs it runs and the settings it
reads. It says the POSIX signals and exit statuses that it honours, when it
is restarted and the limit after which it is given up. It says its health
and its monitors. The validator has the rule `process`. A process
implies cases: a signal, a setting missing, an exit status, a restart and
the crash loop. They use `process:` as the subject of a test. The process is
in the technical specification and the operations guide.
`specarch extract systemd` reads service and timer units into processes and
asks for what a unit leaves to the host. The record is ADR-211, SA-109
(`spec/tests/validate-processes-*`, `spec/tests/derive-processes`,
`spec/tests/extract-systemd-*`, `examples/release-watcher/`). It is built on
main, in no release yet. Spec Kit's free-form specification showed the gap.

`specarch extract documents` reads PDF, Word, PowerPoint, Excel and email
messages beside Markdown. Each has a reader of its own and no conversion. It
cites the clause, page, slide, cell range or attachment of the file that it
read. It computes the clause numbers of Word from the numbering of the
document, which a conversion to Markdown loses. The record is ADR-212,
SA-110 (`spec/tests/extract-documents-word`, `-pdf`, `-powerpoint`,
`-excel`, `-email`). It is built on main, in no release yet. A capture trial
beside Spec Kit, which starts from whatever its agent is given to read,
showed the gap. A PDF with no text layer is refused as a scanned document,
with what to do (`spec/tests/extract-documents-pdf-no-text`). A tagged PDF's
tables are read from its structure tree as rows and cells
(`spec/tests/extract-documents-pdf-tagged`), an untagged one's as lines. Not
built: the tables of an untagged PDF, which the file does not mark, and the
text of a scanned page.

`specarch extract tables` reads CSV, TSV and Excel registers into entities.
It infers the type of each column from every value of every file of the
register, and every doubt is a question at the field. It reads a template
and its instructions as the statement of the fields, and checks a filled
file against them. `specarch check` compares a register file with its
entity. `specarch generate register` writes the template that
`extract tables` reads back. The record is ADR-215, SA-113
(`spec/tests/extract-tables-register`, `-mixed-column`, `-two-periods`,
`-template`, `check-register`, `generate-register`). It is built on main, in
no release yet. Registers and spreadsheets are the data model of many real
systems. They are kept in a records repository beside the controlled
documents, and SpecArch could not read them. Not built: a register whose
header is not its first row, and a column of a form the rules do not name,
read as text.

`specarch derive` drafts the fixture, input and expect that the design fixes
for the case of an operation. `derive --fill` adds them to the tests that
have none. The test plan counts the tests that the `tests` target writes
with their bodies, by kind of subject. The record is ADR-213, SA-111
(`spec/tests/derive-drafts-calls`, `spec/tests/derive-fill`,
`spec/tests/document-testplan-bodies`). It is built on main, in no release
yet. In the library lending example 68 of 198 tests get
their
bodies, against 12. Spec Kit's tasks step, which turns every item into work
an agent carries out, showed the gap. Next, derive drafts the call of a
page. The `tests` target already writes the body of a page test that gives
its input or expect (47 tests of the example). Then comes a call of the
`tests` target for a constraint and a transition. Then come the other
subjects, through optional harness methods in the Go, Swift and Dart
plug-ins (39 tests of the example).

Agents find SpecArch in the two places that their clients look.
`specarch mcp` serves every command as a tool of the Model Context Protocol,
revision 2025-11-25, over standard input and output. Its tools are the
entries of `capabilities --json`, and each call runs with `--json`.
`specarch skill --out
<folder>` writes an agent skill in the Agent Skills format, the agent guide
and one reference per command. They are held for this release in
`skills/specarch/`, and a test checks them (ADR-214, SA-112,
`spec/tests/mcp-*`, `spec/tests/skill-*`, `specarch help agents`): built on
main, in no release yet. Spec Kit, which installs its commands for each
coding agent it supports, showed the gap. Next: the stateless revision
2026-07-28 of the protocol (`server/discover`), once its schema is read; a
client that speaks both falls back to `initialize` now.

One guide says which feature to use in which real situation, for people and
for agents: `docs/guide-by-situation.md`. It has one section per situation.
The situations are starting a new system, interviewing, customer documents,
existing code, registers and daemons. They are also a conversation recorded,
a requirement made more detailed, a draft before approval and approving.
Next are building, CI, a small change and a large change late. Last are an
absent user who objects at the acceptance test, approving again with diff,
release, the formats moving and agents. Each has when it happens, what to
run, a worked example with the output of the program, what to watch for and
the deeper document. `docs/id/guide-by-situation.md` is the same guide in
Indonesian under the same situation ids. `specarch help situations` is the
index built into the program, and `guide` and `guide --agent` name it. A
test fails when the three hold different situations. It also fails when a
command, document target, extract source, plug-in, help topic or format is
missing from either guide. The record is ADR-225, SA-119
(`spec/tests/help-situations`, `cmd/specarch/situations_test.go`). It is
built on main, in no release yet.

## 2. Targets, in order of payoff

Documents are `specarch document <target> <folders>`, built into the
program. Built: techspec, requirements, test plan, traceability, deployment
guide and commissioning procedure (0.1.0), questions (0.2.0), changes and
releases (0.3.0). Also problems and the HTML site (0.6.0), and the handover
(0.7.0). `document --audience external` leaves out the internal elements
(0.7.0). The user manual and the operations guide are built too (0.7.2,
ADR-160). Code is `specarch generate <target> <folders>`, each target a
plug-in `specarch-gen-<target>` found on PATH (`docs/generators.md` has the
protocol). Every target writes into a folder it owns. It reads the
specification for the design and the implementation file for the target
choices. These are the folder, the downstream code generator and its
settings, and the type that each field maps to. The implementation schema
records the defaults, never a specification. They are PostgreSQL for SQL,
plain JavaScript for the web UI and SwiftUI for the iPhone UI. Generated
files carry a header naming the root file and version they came from. A
generator never edits a hand-written file; Markdown documents are updated
only between the `specarch:generate` markers. Every emitter has a `--check`
form that regenerates and fails on a difference. CI runs it on every
document and code target that the examples use. The one exception is the
`tests` target of the library lending example. It writes into the tree of
the service that the example does not hold. The rules and the pattern each
target follows are in `docs/generators.md`. `specarch idioms` (0.4.0) lists
the idioms each implementation file uses and compares an override with the
shipped idiom.

1. Built, 0.1.0: the technical specification in Markdown, arc42 layout, with
   the generated Mermaid diagrams. These are entity, state, sequence, pages
   and permissions matrix, and with an estate the module map. In 0.7.1 it
   shows the parameters, request body and responses of each operation field
   by field (`spec/tests/document-techspec-requests`). It also shows the
   steps of each handler as a flowchart
   (`spec/tests/document-techspec-handler`). Highest payoff: it is what
   reviewers read, and it makes the YAML visible.
2. Built, 0.4.0, standard dialect: `specarch-gen-openapi` writes the OpenAPI
   3.1 document (`spec/tests/generate-openapi`). Fields map one to one,
   since the keywords are OpenAPI's. Permissions become the security scheme
   that the target names plus a `x-specarch-permission` extension per
   operation. Refusals are RFC 9457 problem documents, and lists page
   through the paginated-list idiom. Server interfaces and types for most
   stacks then come from a standard OpenAPI code generator per stack, not
   from SpecArch. Built, 0.4.0, for Go on dxlib: the dxlib dialect of the
   OpenAPI document (`spec/tests/generate-openapi-dxlib`) and
   `specarch-gen-go-dxlib`. The latter writes the tables, handlers, seeds
   and tasks of a dxlib service (`spec/tests/generate-go-dxlib`).
3. Built, 0.4.0: `specarch-gen-sql`, the first migration, the snapshot and
   the differ (`spec/tests/generate-sql`). Indexes from the settings of a
   mapping are built in 0.7.0 (ADR-121,
   `spec/tests/generate-sql-index-changed`). SQL migrations are new files
   only, in PostgreSQL by default. SQL Server, Oracle and MariaDB render
   through the type-rendering idiom of `docs/idioms.md`, with the table in
   `docs/dxlib-lessons.md`. The generator diffs the spec against the last
   generated snapshot and writes a forward migration. A deployed migration
   is never regenerated or edited. A destructive step is its own file, so a
   live column changes by expand and contract across releases. Constraints
   become real database constraints. `check` expressions are translated. A
   constraint that the target cannot express fails generation rather than
   being dropped. Built, 0.7.0: `specarch-gen-sqlc` writes the sqlc queries
   the design derives against those migrations, in PostgreSQL (ADR-123,
   `spec/tests/generate-sqlc-queries`). Built: `specarch-gen-seed` writes
   `seed.sql`, the development rows for those tables. It draws them from the
   entities with a fixed seed, so the file is the same bytes on every run.
   It writes the four dialects. It refuses a required encrypted field at the
   field (ADR-219, `spec/tests/generate-seed` and the cases beside it).
4. UI page definitions for the target component library. There is one
   generator per library. It emits the own component usage of the project,
   so generated screens look like the hand-built ones. The default for the
   iPhone is SwiftUI. The default for the web is plain JavaScript: native ES
   modules in the browser. It needs no package install, no bundler and no
   build step. Any third-party library is a pinned file (OSI licence, SBOM
   recorded) committed next to the generated code. Generated web pages and
   components talk through one small event bus instead of calling each
   other. It is a hand-readable module of a few lines with no library behind
   it. Every event name is declared once, in one file, as an UPPERCASE
   constant with its payload shape. Every subscription is registered where
   its component is created. There are no wildcard or computed event names.
   An optional debug log of every event lets you follow the flow. The
   specification's events stay neutral; the bus is how the plain JavaScript
   web implementation carries them. Next.js has a router and the props of
   React. So the events of a page are navigation in its `page.tsx`, and no
   bus is written (`docs/ui-nextjs-carbon.md`). The design keywords that a
   generator reads are built, 0.5.0 (`docs/ui-design.md`). They are page
   events and flows, states, sections and compact columns. They are also the
   accessibility target and the theme.
   - Built for the web in plain JavaScript: `specarch-gen-ui` writes list
     pages (0.5.0, ADR-040, `spec/tests/generate-ui`). In 0.7.2 it writes
     view pages and the navigation between pages, from a menu, a link, a
     selected row and an event (ADR-152, `spec/tests/generate-ui-view`). It
     also writes form and task pages with their checks, conditions, pickers,
     values and child rows (ADR-153, `spec/tests/generate-ui-form`). It
     writes every page of `examples/library-lending/web/`, checked against
     the member view and form written by hand first
     (`examples/library-lending/web/reference/`). In 0.7.3 it writes the
     names on the wire by `wireNames` (`spec/tests/generate-ui-wire-names`).
     Every call goes through `transport.js`, in the dxlib dialect too, with
     the pre-key envelope and the streams of dxlib (ADR-164,
     `spec/tests/generate-ui-dxlib`). The modules of the member view and
     form have moved on from the ones written by hand. Their calls name the
     path of an operation with its {parameters} left in. Not built: the
     first real project's screen to check it against.
   - Built, 0.6.0, for the web on Next.js and Carbon, for a project whose
     screens are built there. `specarch-gen-ui-typescript` writes task pages
     such as sign-in (ADR-067), lists, forms, views, server routes, strings
     and the theme. A project overrides the components as an idiom, and the
     generator compares pages built by hand as data. These are all seven
     steps of `docs/ui-nextjs-carbon.md`
     (`spec/tests/generate-ui-typescript`,
     `spec/tests/generate-ui-typescript-hand-built`,
     `examples/library-lending/web-nextjs/`).
   - Built, 0.7.2, for the iPhone in SwiftUI. `specarch-gen-ui-swiftui`
     writes the same task pages, lists, forms, views, navigation (one
     `Route` enum that the stack of the app follows), strings and theme. It
     writes them into a Swift package whose `Package.swift` the project
     writes. Each page is a Swift literal typed by the schema type of its
     component. A project overrides the components as the `swiftui`
     rendering of the idiom, found by the framework of the target before the
     language of the file. The one analysis that the TypeScript generator
     uses reads the pages (ADR-147, `docs/ui-swiftui.md`,
     `spec/tests/generate-ui-swiftui`,
     `spec/tests/generate-ui-swiftui-refused`,
     `examples/library-lending/ios/`).
   - This one is for the web with no build step, on the runtime-only build
     of Vue and htm. It is for a project that loads its files as written
     under a strict content security policy. `specarch-gen-ui-vue-htm`
     writes the menus, pages and actions as plain data files, one data file
     per page compared by value. It writes one `api.call` over the plain
     JavaScript transport in both dialects. It writes the components once.
     The `list-page` part of the idiom names the table, so that the virtual
     table of a project replaces it. `index.html` loads the vendored files
     with the integrity that `libraries.<name>.files` of the implementation
     file gives each. It writes a vendor manifest. The same analysis as for
     the TypeScript and SwiftUI screens reads the pages (ADR-218,
     `docs/ui-vue-htm.md`, `spec/tests/generate-ui-vue-htm` and the cases
     beside it, `examples/library-lending/web-vue/`).
   - Not built, accepted for later: a Flutter screen generator and a Go
     generator for a framework other than dxlib (`docs/later-features.md`).
5. Other DSL formats come on request, limited to what that DSL can execute.
   A concept that the target cannot represent is reported, not silently
   omitted. Built, 0.6.0: `specarch-gen-bpmn` writes each workflow as a BPMN
   2.0 file with its diagram, and as SVG. The cases are
   `spec/tests/generate-bpmn` and `examples/library-lending/workflows/`.
6. Built: tests from the specification. The specification gives the business
   cases: every design test (golden and red, given, when and then) and every
   worked example. The implementation file gives the target: the test
   framework, the suites, fixtures and how each suite runs. There is one
   generated test per design test and per worked example. The given, when
   and then are written into the test as its steps.
   `docs/test-generation.md` designs the step before it. `specarch derive`
   (0.3.0, `spec/tests/derive-writes-drafts`) writes the derived cases as
   tests. It chooses the red paths by the harm that a requirement names and
   by how often users make the mistake. The test plan lists the cases left
   out. Structured `fixture`, `input` and `expect` on a test give the
   generator something to run. The targets: `specarch-gen-tests-go` (0.4.0,
   `cmd/specarch-gen-tests-go`; its case `spec/tests/generate-tests-go` came
   in 0.5.0), `specarch-gen-tests-swift` and `specarch-gen-tests-dart`
   (0.5.0, `spec/tests/generate-tests-swift`,
   `spec/tests/generate-tests-dart`).
7. Built, 0.7.2: the user manual and the operations guide (ADR-160). The
   manual is written from the flows, menus, pages, roles and problem types.
   The `remedy` of a problem type says what the person does next. The
   operations guide comes from the environments and deployments and the
   monitors with their `response`. It also comes from jobs, channels,
   dependencies, endpoints and settings. It holds the backup, restore and
   rollback steps. SpecArch writes both for any specification that names
   their folder. It says an empty section in one sentence that names its
   key. The cases are `spec/tests/document-writes-manual`,
   `document-manual-none`, `document-writes-operations` and
   `document-operations-none`. The commands of a command-line tool came in
   0.7.3 (ADR-165, `spec/tests/document-writes-manual-cli`). Each has its
   usage line from `info.program`, its arguments, options, files and exit
   statuses with the `remedies` of a command. The own manual of SpecArch is
   `docs/manual.md`. What a person does with an item that a job keeps apart
   came in 0.7.3 (ADR-166, `spec/tests/document-writes-operations`). The
   `deadLetter` of the job names the role that handles it and where it is
   kept. It names the steps to look at it, try it again or discard it. The
   handover document (0.7.0) says what a customer who runs the system
   receives. Not planned until a project asks: other project documents.
8. Built: guarded operational scripts for data changes on live systems:
   preconditions, dry run by default, postconditions with exact counts,
   idempotent. The `guard` on an operation or a command that they are
   emitted from came in 0.3.0 (`spec/tests/validate-guard`).
   `specarch-gen-scripts` (0.7.2, ADR-158, `spec/tests/generate-scripts`)
   writes a psql script for PostgreSQL per guarded entry. The entry is one
   whose change something says. That is a transition that it triggers, a PUT
   by its key or a DELETE by its key. It warns at the guard for every other
   change with no `writes`, which you write by hand. It writes the same
   scripts for the mariadb client on MariaDB (0.7.3, ADR-167,
   `spec/tests/generate-scripts-mariadb`). The `writes` of the guard says
   what any other change writes. That is the fields that it sets to a value
   the operator gives or a literal. Or it says that it deletes the records.
   The scripts are written from it (0.7.3, ADR-168,
   `spec/tests/validate-guard-writes`). Not built: SQL Server and Oracle.

"Any language or framework" means any stack that has a generator written for
it. Generators are added one stack at a time, driven by the real projects
below.

## 3. Sync gates in CI

Built. The checks that keep a spec and its code equal are in
`docs/sync-gates.md`. The spec validates and the routes of the built router
match `paths` in both directions. A database built from every migration
matches `entities`, and regenerating everything leaves the working tree
unchanged. Each gate compares only what can be derived exactly and reports
the rest. `specarch check` (0.7.0, `spec/tests/check-fails-on-a-difference`)
runs the route and database gates. It compares the grants on the dumps that
the readers read, with an allowlist that only shrinks (ADR-124). The CI of
the lending desk runs it. `generate --check` and `document --check` are the
regeneration gate.

## 4. The owner's finished applications as specifications

The first real test. Each finished personal application in the collection of
the owner is written as a specification by extraction. Follow
`docs/extraction.md`: find where the running system reads each fact and
extract mechanically. Regenerate what the generators can produce, compare it
with the code, and only then review by hand. The comparison is recorded, and
so is every concept the code has that the meta-model cannot express. Those
gaps, collected across the applications, are the input to the next
meta-model. Being personal projects, the resulting specifications can be
published here as examples; none is published yet. CI runs the readers on
generic examples instead. These are the lending desk, the notice board, the
reading list and the room booking in `examples/`, each extracted twice and
compared.

`specarch extract <source>` is built one reader at a time, in the steps of
`docs/extraction.md`, Building extract. Built: outline, database, router,
documents, OpenAPI, permissions and pages (0.5.0). Then workflows, Go
(dxlib, `net/http` and the common routers), Swift, JavaScript and TypeScript
with Vue, and Dart (0.6.0). Then the workflow table (0.7.0).
`specarch merge` (0.5.0) joins their trees, and `specarch facts` (0.7.0)
writes the code-facts dump the Swift, JavaScript and Dart readers read. In
0.7.1 `extract go` follows each operation's handler into the code and
records its steps with the source (ADR-144,
`spec/tests/extract-go-handlers`). What the extraction cannot settle becomes
open questions. The path from there to approved code is
`docs/refinement.md`. `gaps`, the decisions that answer questions, `approve`
and the gate on `generate` are built (0.2.0). `specarch decide`, which
answers a question with the decision record and takes the question out, is
built (0.7.2, ADR-155, `spec/tests/decide-*`). So is the side of SpecArch of
the dispatcher that reads `problems.sarif`, the log that carries what the
agent queue needs of each question (ADR-156). So is the document target
`comparison`, the old documents against the refined specification (ADR-157,
`document-writes-comparison`). The dispatcher's own reading of the log is
the agent queue's item. The procedure in `docs/from-sources.md` writes a
system with both documents and code. `gaps` shows which section of each
source produced which elements. `specarch help asking` says how the
questions are put to a person, one at a time with a recommended answer and
no fixed number. `specarch gaps --next` ranks the question to ask next by
what its answer unblocks, with `--json` for an agent. The record is ADR-209,
SA-107 (`spec/tests/gaps-next-*`). It is built on main, in no release yet.

Here are the candidates, in rough order of size. These are a menu-bar agent
manager (macOS) and a home solar monitoring system (Go services on a small
board plus an iPhone app). Also a phone browser and a code editor with a
remote-control protocol. The remote-control protocol is the interesting one.
Two applications share it, so both must be able to import its specification.

## 5. Meta-model 0.2 and after

Meta-model 0.2 is built, 0.6.0 (`schema/specarch-design-0.2.schema.json`),
driven by the gaps found in step 4 and by the first request for generated
screens. `docs/meta-model-0.2.md` is the plan: what is taken, what waits
and why, and the steps that build it, each with what done looks like.
Built, in the order they were built:

- `separationOfDuties`: sets of permissions one holder must never have
  together; the validator checks that no role grants them
  (`spec/tests/validate-separation-of-duties`);
- task pages, a page that submits to an operation without loading a
  record (sign-in, a second factor; `spec/tests/validate-task-pages`);
- content pages, ordered blocks of headings, paragraphs, images and
  links that load and send nothing, written by both web generators
  (ADR-181; `spec/tests/validate-page-content`);
- custom pages are screens that the project builds by hand (an editor, a
  live view). The design holds their route, guard, menu entry, flows and
  derived tests. The generated route imports the screen of the project
  (ADR-183; `spec/tests/validate-page-custom`);
- `signIn` is the sign-in of a person at an identity provider with the
  authorisation code flow and PKCE of OpenID Connect. It has the six derived
  refusals of the callback and `navigate: signIn`, written by the three UI
  generators (ADR-182; `spec/tests/validate-sign-in-oidc`);
- `workflows` is a request that finishes after people approve it (trigger,
  form, approval and operation steps, deadlines). It is an object of its
  own, not an annotation on an endpoint. `flows` remains the navigation of a
  person across pages (`spec/tests/validate-workflow`);
- the page elements of a back-office screen are lookup fields and row
  actions that depend on the row. They are a confirmation with a reason, the
  mode of a field, checks across fields, child rows and maker-checker on a
  page (`spec/tests/validate-child-rows`,
  `spec/tests/validate-maker-checker`);
- value objects, `schemas`: data passed around but not stored
  (`spec/tests/validate-value-objects`);
- These are a unique constraint with a condition and an element served only
  behind a setting. They are the target release of a requirement and a name
  on the wire. The cases are `spec/tests/validate-unique-where`,
  `spec/tests/validate-enabled-by`,
  `spec/tests/validate-requirement-release` and
  `spec/tests/validate-wire-names`;
- a schema per fragment file (`schema/specarch-fragment-*-0.2.schema.json`);
- missing test scenarios as errors, the one change that breaks a 0.1 file
  and so the one that moved the version
  (`spec/tests/validate-meta-model-0-2-missing-test`);
- the workflows reader of `specarch extract`
  (`spec/tests/extract-workflows-writes-tree`).

These are built before 0.2 and kept in 0.1, since none breaks an existing
file. `guard` (0.3.0) is the input to generator 8, and the generated script
checks its postcondition. A read model is `views` (0.4.0), and background
jobs and schedules are `jobs` (0.4.0). The other keywords that
`docs/dxlib-lessons.md` found needed are the sensitivity of a field,
encryption at rest, audited entities and soft delete and list operations.
They are also a problem catalogue for error responses, limits on an
operation and menus. The red paths of `docs/test-generation.md` needed
`dependencies` with a time limit per call, `idempotencyKey`, `validity` on
an entity and `session` (0.3.0).

Built, 0.7.2: meta-model 0.3, all five steps of `docs/meta-model-0.3.md`
(ADR-094 to ADR-097, ADR-154). It adds the caller as something that an
expression can name, and the rows that a role reaches (a member sees only
their own loans). `generate sql` writes them as row security policies. It
adds machine clients with a proof, `callers` as the explicit list, `nobody`
and `through`. It adds tokens with their claims, checks and audience, the
transaction token, `via` and security events, with the schemes that
`generate openapi` writes. In `extract go` it adds a question for the
callers of a route that a client check or a signature check guards. It also
adds one for the claims where golang-jwt mints a token. These are not
planned until a project asks. They are interfaces beyond HTTP, messaging and
the command line, and sets and lists in the expression language. Also more
than one deliverable per specification. Seed data is built for development
rows (`specarch-gen-seed`, ADR-219). A seed per profile, a different set of
rows per environment, waits for a project that asks.

Built: meta-model 1.0.0, the first stable version (ADR-186,
`docs/meta-model-1.0.0.md`). It says what it freezes and what a 1.x may add.
It has the deprecation rule with `rowPolicies` and `sourceDelivery` as its
first two renames. It reads every earlier version (0.3, 0.2 and 0.1) beside
it with a warning. Every other format is at 1.0.0 with its 0.1 read beside
it. The conditionals of the schema require the key that they read. It adds
`specarch upgrade`. SpecArch's own specification and every
example are on 1.0.0. It takes the place of the breaking meta-model 0.4 that
`docs/decision-tracking-2026-10-25.md` planned: the reasons of a decision
stay warnings, never errors in a 1.x.

Built, 0.6.2 to 0.7.0: an estate of many modules, each specified on its own
by a team that may only read the code. `docs/estate.md` designs it, with all
fourteen of its items (ADR-098 to ADR-124). These are a dump committed
outside the repository of the code, references between specifications and an
umbrella that lists the modules (`spec/tests/validate-estate`). They are
documents in another language, role names on the wire and authorisation by
path pattern through `implies`. They are a gate by caller kind, a printed
workflow table, the audience of an element and a requirement held elsewhere.
Last are the sqlc queries and `specarch check`. Every keyword in it is an
addition to 0.2. Still owed in it: the sqlc check against a real project's
first query file.

Built, 0.7.2: caller context, all five items of `docs/caller-context.md`
(ADR-106 to ADR-111, and ADR-159 for the readers). The services of the same
estate call each other on behalf of a person. The design decides the four
inputs of an authorisation decision beyond the person and the roles. The
first is the application that the person signed in through, as a condition
on a grant. It is `kind`, `softwareVersion` and `softwareStatement` on a
client keyed by its `software_id`, and `through` on a role, checked at every
hop. The second is the calling service, with grants of its own and `callers`
as an explicit subset. The third is the delegation chain as one Transaction
Token across the trust domain. `via` on each operation names its immediate
callers, and every service has a workload-identity proof. The fourth is the
audience per hop as `aud`, fixed per token kind. It comes with the
confused-deputy red cases and a security event for every refusal. Items 1 to
3 came with 0.3's steps 3 and 4. Item 4 keeps clients, roles and the trust
domain in an identity module that the other modules name by reference
(`<dependency>#/permissions/<name>`, `#/clients/<name>`, `#/roles/<name>`,
`trustDomain`). They are counted as unresolved while that module is not
given. It finds the chain by induction through `calls` when the modules are
given together. A client named in `via` is the module of its name. It
refuses two modules that accept one audience and derives the scope case. It
draws the matrix of the identity module and each chain in the techspec
(`spec/tests/validate-caller-*`, `gaps-caller-alone`,
`document-techspec-caller-estate`). Item 5 reads `applicationChecks`,
`callerChecks`, `audienceChecks`, `eventWriters` and `clientArgument` in
`extract go`. It reads the `client` and `through` of a grant in
`extract permissions` (`extract-go-caller-checks`,
`extract-permissions-client-through`). It reads the same checks in the
swift, javascript and dart readers (ADR-169, `extract-swift-caller-checks`,
`extract-javascript-caller-checks`, `extract-dart-caller-checks`). The
derived cases read the identity module given in the same run. These are the
`through` cases of its roles and the event clause with its identifier under
the trust domain (ADR-171, `derive-caller-estate`,
`validate-caller-identity-cases`, `validate-caller-identity-case-waits`). A
client named in `callers` by reference to the identity module gets the same
cases as a client of the module's own (ADR-171). `specarch model` lists an
operation's `via` and a role's `through` among its references
(`model-lists-via-and-through`). `through` on a rule of the permission
table, a pattern row included, came in 0.7.3 (ADR-170,
`extract-permissions-pattern-through`). The swift, javascript and dart
readers ask for the transaction token and `via` of an operation whose
handler reads the `Txn-Token` header. They do so as `extract go` does, in
0.7.4 (ADR-173, `extract-swift-txn-token`, `extract-javascript-txn-token`,
`extract-dart-txn-token`). Every item of caller context is built.

Built, 0.7.2: the diagram keywords. An editor that draws every diagram from
a specification can draw the system context, the components of an
implementation, the deployment topology and the network. `docs/diagrams.md`
decides the keywords (ADR-133 to ADR-139), built in its six items in order.
First is `specarch model`, one canonical JSON document that a program reads
the specification through, the same bytes on every run. Second is `kind`
and `protocol` on a dependency and `carriedBy` on a channel. The context
diagram is in chapter 3 of the technical specification, with the rule
`channel`. Third is `dependsOn` on a layout entry, filled by `extract go`
from the imports, with the component diagram in chapter 5 and the rule
`depends_on`. Fourth is `name`, `kind`, `runs` and `dependency` on a server,
with the deployment diagram in chapter 7 and the deployment guide and the
rule `server`. Fifth is `zone`, `listens` and `links`, with the network
diagram, the links and ports of the handover, the rule `link` and the
warning `link_missing`. The warning checks that every declared call and data
access has a link. A must question holds it and blocks the environment that
the deployment installs (ADR-172). Sixth is a lane set and an id per element
in the BPMN output and its SVG. Every diagram has its marker (`context`,
`components <stack>`, `deployment <deployment>`, `network <deployment>`),
and a file without the keys renders as before. Of its gaps, the cross-system
view was built before (the estate's module map, ADR-113). The
library-lending example uses every key.

Built, 0.7.2: the gateway (`docs/gateway.md`, ADR-141 to ADR-143). A gateway
in front of the services of an estate verifies the token and reads one
claim. It forwards every request that no operation answers to the service
that the value of the claim names. It is `gateways` in the design: the
token, the claim, the forwards, the calls, the middlewares and the refusals,
and no permission. The validator checks it as the rule `gateway`. The forwards
by `aud` fix the audience of the token (`token_audience`). `link_missing`
warns of a link of a gateway to each forwarded server. In an estate run,
each forward is checked against the audiences that the module it names
accepts (`spec/tests/validate-gateway`, `validate-gateway-wrong`,
`validate-gateway-estate-wrong`). A gateway is a subject of tests with its
derived cases. It is drawn in the context diagram and has a section in
chapter 6 of the technical specification and in the test plan.
`generate openapi` names it but does not describe it
(`document-techspec-gateway`, `document-testplan-gateway`,
`generate-openapi-gateway`). The project prints its table of services around
`tools/gateways/dump-gateway.sh`, and `extract gateway` reads it, with the
servers of the deployment under `--implementation-out`. `check` compares its
forwards by value and by the dependency that each goes to. `merge` leaves
out the fallback question of the Go reader that a tree with a gateway
answers. One gateway answers one question over the whole merge. It keeps a
catch-all question, or the question of a second code tree, that no gateway
is left for open. The cases are `extract-gateway`,
`extract-gateway-value-twice`, `check-gateway-forward-removed` and
`check-gateway-forward-moved`. They are also `merge-gateway-fallback`,
`merge-gateway-catch-all-kept`, `merge-gateway-two-trees` and
`merge-gateway-fallback-across-trees`. `extract go` reads a package-level
string constant as the literal that it names, and a package-level list
assigned once as a literal list. It asks a must question that blocks
`gateways` at every fallback handler and catch-all route (BUG-028 and
BUG-029 fixed; `extract-go-routes-constants`,
`extract-go-routes-fallbacks`). The library estate's third module,
`library-gateway`, forwards to the lending desk and the catalogue service,
its table extracted and checked in CI. These are left out by design: a
prefix or a method list on a gateway, routing by a header and rewriting the
request. Also a code reader of the forwarding, which waits for an http
binding that names the verifier and the lookup.

Built, 0.7.1 and 0.7.2: dxlib's encrypted API type and large files. An
endpoint whose API type makes its request and response an encrypted envelope
after a Diffie-Hellman key exchange is an operation with a `handshake`. One
that uploads or downloads a file as a stream rather than a body is an
operation with a `stream`. The design declares the handshakes in a section
of their own and the streams with their direction and limits (ADR-145,
ADR-146; `validate-handshake`, `validate-stream`).
`extract go` reads both from the endpoint type of a dxlib registration. It
asks where the type is computed or one that dxlib never finished
(`extract-go-dxlib-envelope-stream`). The dxlib dialect writes the type of
each operation. The go-dxlib target writes the exchange, the envelope hooks,
the stream helpers and a Go client. The client performs the handshake and
streams a file, proved over a real dxlib service
(`generate-openapi-dxlib-envelope-stream`,
`generate-go-dxlib-envelope-stream`, `internal/gendxlib/roundtrip_test.go`).
The technical specification shows the handshake in five steps and the
envelope of each encrypted operation. It shows a streamed file in place of a
body table (`document-techspec-envelope-stream`). Section 5a lists the four
parts built after it.

`routes` (ADR-216; `validate-routes-valid`, `validate-routes-refused`,
`derive-routes`, `generate-go-dxlib-routes`, `document-techspec-routes`)
declares the fixed routes that a server answers beside its operations. These
are the document of the browser application with its content security policy
and a nonce per response. They are also a folder of files and a health
check. Each has its permission and caching. The validator checks them. They
are a subject of derived tests, listed in the technical specification, and
the go-dxlib target writes them as raw handlers. One is left for later:
`specarch check` comparing the routes with the code. Today `extract go` asks
about a file server or a catch-all that it cannot tell from a gateway. Also
a dxlib GET surface for the sign-in callback, which the generator still
names as the work of the project. And also the same handlers for the other
server stacks. A question may block a key inside a root `x-` block
(ADR-217).

## 5a. The handshake and the streams, end to end

Built, 0.7.2 unless named, each with its proof:

- **The handshake in the screens** (ADR-161). The TypeScript screens call a
  service in the dxlib dialect as it serves it. The plug-in request tells
  them the dialect by `apiDialect`. `screens/transport.ts` performs the
  pre-key handshake of dxlib in the browser through the Web Crypto API. It
  seals and opens the envelope, and renews the handshake when the service
  answers that it is used up. A task page streams the file it picks to an
  upload, and an action saves the file a download answers. The round trip
  drives the transport on Node against the generated vault
  (`generate-ui-typescript-dxlib`, `generate-ui-typescript-dxlib-refused`,
  `validate-task-page-upload`).
- **The handshake and the streams in the plain JavaScript screens**
  (ADR-164, 0.7.3). Every call of the plain JavaScript pages goes through
  `transport.js`, the TypeScript transport in plain JavaScript, in either
  dialect. So a list, a form, a view and their actions call an encrypted
  operation in the envelope of dxlib. A task page uploads the file that it
  picks, and an action saves a download. The round trip drives
  `transport.js` against the generated vault beside `transport.ts`
  (`generate-ui-dxlib`, `generate-ui-handshake-refused`).
- **The extract leg of the round trip.** `extract go` reads the vault
  written by hand on dxlib (`extract-go-dxlib-vault`). Decision records
  committed beside the tree answer its questions
  (`generate-go-dxlib-extracted-vault`). The service and client regenerated
  from it pass the same round trip as the vault written as a specification
  (`TestExtractedRoundTrip`).
- **An upload's parameters** (ADR-162). `stream.parameters` holds the values
  that travel beside the file, as one JSON object in a header the stack
  names, X-Var for dxlib. The validator checks it
  (`validate-stream-parameters`). The dxlib dialect writes it as
  `x-dxlib-parameters`, the go-dxlib handler reads it and its client sends
  it. `extract go` writes it from the registration of an upload stream. The
  TypeScript task page sends its fields beside the file. That is an error in
  the standard dialect, which names no header. The technical specification
  lists it. Both vault round trips upload with a required parameter.
- **The V3 and V4 envelopes** (ADR-163). The implementation file serves a
  handshake in the persistent-session types of dxlib with the
  `settings.envelopes` of the openapi target. The dxlib dialect writes the
  type and go-dxlib writes the hooks, which carry the bytes of the pre-key
  envelope. The clients renew on `REFRESH_SESSION` as on `REFRESH_PREKEY`
  (`generate-openapi-dxlib-session`, `generate-go-dxlib-session`, and the
  round trip run in V2, V3 and V4). `extract go` reads a V3 or V4 endpoint
  as the handshake `session` when the module's hooks open and seal dxlib's
  datablock (`extract-go-dxlib-session`).

These are left out by design: a download stream in a V3 or V4 envelope,
which no dxlib type carries. Also hooks that make their own bytes, another
cipher or a bootstrap through the hook, which `extract go` asks about rather
than reads. Also parameters beside a body read whole as raw bytes, which
stay a note.

## 6. Changes, defects, releases and operation

Built. The life after commissioning, designed in `docs/maintenance.md`:
change requests, defects, releases and incidents as records beside the
specification, and an operation stage with monitors. Built in this order:

1. the operation stage and its monitors (0.1.0,
   `spec/tests/validate-monitor-valid`);
2. records and their rules, including commissioning records checked
   against the checks that exist (0.3.0, `spec/tests/validate-records-valid`,
   `spec/tests/validate-commissioning-record`);
3. release records and the version rules (0.3.0,
   `spec/tests/validate-release-bump`, `records/releases/`);
4. `specarch diff <old> <new>`, which compares two versions of a
   specification and checks a release's version step (0.3.0,
   `spec/tests/diff-version-step`);
5. the documentor targets `changes` and `releases` (0.3.0,
   `spec/tests/document-writes-changes`,
   `spec/tests/document-writes-releases`);
6. ideas as records beside the specification, with their status and what
   they became (ADR-196, `spec/tests/validate-ideas-valid`);
7. who said what and when (ADR-220) covers communication, session,
   test-session and deploy records. Each has an instant and its offset, and
   evidence hashed with SHA-256. It covers a citation that names a
   communication record, and the `at` and `participants` of an interview. It
   has the rules `evidence`, `record_cited` and `unheard`.
   The cases are `spec/tests/validate-communications-valid`,
   `validate-evidence`, `validate-record-cited` and `validate-unheard`.
   `specarch log` writes one record from options alone and asks for what is
   missing, and `specarch decide --record` cites it
   (`spec/tests/log-writes-record`, `log-asks-missing`,
   `decide-cites-record`). The documentor targets are `communications` and
   `timeline` (`spec/tests/document-writes-communications`,
   `document-writes-timeline`). Built, unreleased.
8. the acceptance loop (ADR-083, settled by the owner in ADR-221 to ADR-224,
   `docs/acceptance.md`). A remark from the user acceptance test is a change
   or defect record. It holds the build it is against, where it was seen and
   what was observed and expected. It also holds its cause (omitted, wrong,
   changed or unheard). A decision names the change that it settles under
   `answers` (`change_answered`). Every generated header carries the digest.
   The pointer trace is in SQL, the Go server, OpenAPI and the Go tests. It
   adds `trace: true` on an environment, `generate --environment` and the
   web overlay (`environment_trace`). The `changes` document shows the reach
   of an open change, and every document shows the change at its element.
   The `releases` document shows phase and cause. It adds the `commit` of
   the approval and `diff` within one pre-release
   (`spec/tests/validate-acceptance-valid`, `validate-change-answered`,
   `generate-ui-trace`, `generate-go-dxlib-trace`,
   `document-writes-changes-reach`, `diff-same-version`). Built, unreleased.
   These are open: the pointer in the screens of the TypeScript, Vue and
   SwiftUI stacks. Also open are the native accessibility identifiers, a
   message header and the log line of a request.
9. test runs (ADR-230) have a test-run record per run of the tests. Each
   result maps to its test and so to the elements and requirements that it
   verifies. The rule `test_unmapped` is built
   (`spec/tests/validate-test-run-ref`). `specarch log test-run` imports a
   JUnit XML file under `records/` as the evidence of the run. It opens a
   defect for a failure only when you ask
   (`spec/tests/log-test-run-writes-record` and its refusals). The
   documentor target `testruns` shows the failures per element and per
   requirement, run by run (`spec/tests/document-writes-testruns`). The
   timeline shows the runs (`document-writes-timeline-test-runs`). Built,
   unreleased.
10. the test package (ADR-233, ADR-235).
    `specarch generate tests --package <environment>` writes every test and
    every derived case that no test covers as requests to the servers of an
    environment. A test that an open question holds up is held back until it
    has an answer (`spec/tests/generate-tests-package`). `specarch run` runs
    it with the headers of the callers and a setup program. It writes JUnit
    XML (`run-package-skips`, `run-package-no-answer` and its refusals).
    `log test-run` maps a derived case to the element of its subject
    (`log-test-run-maps-derived-cases`). `specarch extract tests` reads
    Gherkin feature files and test sheets into tests. Each part left out
    gets a question, and merge keeps them
    (`extract-tests-incomplete-scripts`, `merge-keeps-read-tests`). Built,
    unreleased.

## Not planned

A grammar or parser of SpecArch's own, a hosted service, or a promise of
complete generation. Algorithm bodies stay hand-written; generation stops at
what can be derived from the spec.
