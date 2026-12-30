# Extraction

How an existing system gets its as-built specification, and what goes wrong
when that is done carelessly. This is the method behind the sixth rule in
the README: existing code enters by extraction, and from then on changes go
spec first.

## The method

1. Find the authoritative source for each surface. The place the running
   system actually reads a fact from, not the place the documentation says it
   lives. The table below lists the usual ones.
2. Extract mechanically. A script or a query reads each surface into the
   as-built spec. Nothing is typed in from a document or from memory.
3. Verify by regenerating. Run the generators on the as-built spec. Compare
   their output with the source: routes, tables and generated code. Check
   them against the router, the catalogue and the committed code. Record
   every difference.
4. Only then review by hand. A reviewer reads the spec, fixes what the
   extraction got wrong, and marks it the master. From that point a
   difference between spec and code is a defect in the code. The gates in
   `docs/sync-gates.md` keep it that way.
5. Record what the meta-model could not hold. Every concept the code has that
   the spec cannot express is listed with the extraction. Those lists are the
   input to the next meta-model version.
6. Write what the source does not say as open questions, never as guesses.
   Every element carries its `origin`. It is stated, with the citation of
   where the source says it, or inferred, with the reason. Or it is decided,
   once a stakeholder has answered. `specarch gaps` lists what is still open
   and which outputs you can already make. Generate code only once the
   stakeholders answer the questions and the owner approves the documents.
   `docs/refinement.md` is the design of that path. `docs/from-sources.md`
   is the procedure an agent follows when the system has both documents and
   code.

| Surface | Authoritative source | How to read it |
|---|---|---|
| endpoints | the built router | list its registered method and path pairs |
| data model | the database catalogue after every migration is applied | dump tables, columns, keys, indexes, checks |
| permissions | wherever the running authorisation check reads its rules | often tables filled by seed scripts, not a policy file |
| events | the publisher calls and the topic or channel registry | list topics, then the payload type each publisher sends |
| pages | the schema objects the component library renders from | read them as data |
| algorithms | the code, with the numbers from an existing test or a real record | the record becomes the first worked example |
| processes | the unit file the service manager runs, such as a systemd `.service` and its `.timer` | `specarch extract systemd`; what the unit leaves to the host's defaults is asked |
| registers | the CSV, TSV or Excel files people fill in, one per period or per source, and the template with its instructions sheet | `specarch extract tables`; the types come from every value of every file, the fields from the template and the instructions, and what they do not settle is asked |
| tests | the Gherkin feature files and the test sheets the team and the customer keep, complete or not | `specarch extract tests`; each scenario or row is a test inferred from the script, and its subject and every part the script leaves out are asked |
| decisions | commit history, review threads, chat | the only surface that is written by hand |

Where a surface has no reader yet, extraction is a manual method with this
checklist. That surface's reader is a small script kept in the project's
repository. `specarch extract <source>` is the verb that goes from existing
code or documents to a specification. `spec/design/commands/extract.yaml`
designs it, and "Building extract" below builds one reader at a time. The Go
build reads the sources `outline`, `database`, `router`, `documents`,
`tables`, `openapi`, `permissions` and `pages`. It also reads `workflows`,
`gateway`, `systemd`, `go`, `swift`, `javascript`, `dart` and `tests`.
`specarch merge` joins their trees. It answers a source not built yet with
status 2. The Swift build has no extract or merge verb.

## Building extract

The first real project to need `specarch extract` is a production service
written in Go behind an HTTP router. Its data is in Postgres under versioned
migrations. It has a web interface on a file-system router. It has several
hundred pages of design documents that have drifted from the code. The steps
below build the verb for it. Each step is a work item of its own. It changes
the specification of `specarch` first and adds its conformance cases. It
also grows `examples/lending-desk/` with the sources it reads.

Every reader shares these rules:

- A reader reads one surface and writes a partial specification tree into
  `--out`. The tree has a root file with `tracksOrigin: true`, one source
  per document file and one per code repository. Every element is
  `origin: stated` with `cites`, or `origin: inferred` with `why`. What the
  surface does not say is a question, never a value.
- What the meta-model cannot hold prints a line and is a `could` question in
  the tree. It cites where the source says it (its file and line when the
  reader knows the line). So it reaches the problems file with every other
  problem. A thing a `must` question already asks for gets no second
  question; its line names that question. The names of tables that an
  implementation file must map are a `should` question, because the generated
  SQL waits for them (ADR-265).
- Every pointer a question blocks resolves in the tree the reader writes. A
  reader asks at the place an element would have had and may then leave the
  element out. So as it writes the tree, it cuts each pointer. The pointer
  goes to the deepest element in the tree and at most one missing key under
  it. That key is the one the question is about. A body whose type the
  reader cannot find blocks the operation's missing `requestBody`, not a
  schema under it. A tree a reader writes passes `validate` on its own, with
  no error, since `merge` checks each tree before merging it. The
  conformance suite runs `validate` on every extract case's output.
- A code source is one repository, and its `edition` is the full hash of the
  commit the reader read, which the reader prints. It is the newest of the
  commits that last changed each path read. So a commit elsewhere in the
  repository leaves the output as it was. Git runs in the repository that
  holds the path, a submodule's own when the path is in one. The reader
  reads only tracked files. It refuses a path with changes not committed, or
  with files neither tracked nor ignored, since no commit names what it
  read. It also refuses a shallow clone, whose history cannot name the last
  change. A dump made from code, such as a catalogue or a route table, is
  itself committed. It names the commit and the path it was made from, and
  that commit is its edition. A dump older than the last change to that path
  is stale, and the reader refuses it.
- A team that may only read the code may commit a dump outside the code's
  repository. The dump then names, as `repository`, the folder of the code's
  repository from the root of its own. That folder must be a gitlink there
  (a submodule). The commit the gitlink records is the reference. The dump's
  commit must be the last change to its path at that commit. Else the dump
  is stale. The refusal names the dump's commit, the last change and the
  gitlink's commit. The code's checkout must hold that commit's files under
  the path, or the refusal gives the command that checks it out. The reader
  also refuses, with its reason, a folder that is no gitlink or a gitlink
  not checked out. It refuses a gitlink's commit the code's history does not
  hold. The edition and the `url` are the code's. So the output is byte for
  byte what the dump committed beside the code gives. No commit of the
  dump's own repository appears in it. Every dump script writes `repository`
  by itself when the dump file is in another repository than the code's
  (`tools/repository-key.sh`).
- Standard output is one line per object the meta-model could not hold, one
  line naming the commit read, and every count. Each count says what it
  counted and how.
- The same sources at the same commit give byte-identical output: no
  dates, no run times, no order taken from a map or the file system.
- The reader reports a fact found in more than one place at every place. It
  asks which one the running system uses, unless it can tell.
- A comment saying a file is generated from another source and must not be
  edited names that source. The reader reports it, so someone reads and
  reconciles it too.

Merging is a verb of its own, `specarch merge --out <folder> <tree>...`,
since its input is specifications and not a surface. Each tree is extracted
and checked on its own, then merged. You review the merge apart from the
readers. The same entity or operation from two trees becomes one element
with both citations. Where the sources disagree, or only one of them has an
element, the merge follows the table of `docs/from-sources.md`, section 3.2.
Step 4 brings this priority rule to it. The question is `must` when the
element concerns security: a role, a permission, an operation, a limit, or a
personal or credential field. It is also `must` when the source that has it
went to outside parties from the system's owners. Examples are a published
interface or a contract. Otherwise it is `should`. An undocumented route the
code serves is the usual way an open endpoint is found, so it is never left
at `should`.

Steps, in order:

1. Built. The usage text marks `extract` as designed, not built, in both
   builds. Both builds refuse it with the same message.
2. Built. The shared core, the outline reader and the database reader, under
   the requirement SA-44, with `extract.yaml` holding the rules above.
   `extract outline` writes a source with its files as clauses and no
   elements. It is for a surface no reader reads yet. An example is workflow
   definitions in a project's own format, before its printer of the workflow
   table exists. Then `specarch gaps` lists it as not read rather than
   losing it. `extract database` reads a catalogue dump into entities:
   columns, types, nullability, defaults, primary and foreign keys, unique
   keys and checks. The schema of a table becomes the entity's `namespace`
   (ADR-265). A check the expression subset can say becomes its
   expression. A list of allowed values becomes the field's enum. An index,
   a view and a type with no row in the type-rendering idiom each print a
   line. So does a check the subset cannot say. A partition is read as its
   table, and the partitions are one line at the table (ADR-128). SpecArch
   ships the catalogue query, `tools/catalogue/catalogue.sql`, and
   `tools/catalogue/dump-catalogue.sh`. The script starts a disposable
   PostgreSQL under Podman and applies every migration. It writes the dump
   with the commit it was made from. You commit the dump beside the code, so
   a run can repeat without a database. You run the script by hand. CI reads
   the committed dump and needs no Podman. The lending desk's migration
   checks that the due date is fourteen days after the loan date. So the
   loan period is in the catalogue. Its dump is
   `examples/lending-desk/sources/catalogue/catalogue.json`. Conformance
   cases build a throwaway git repository with a fixed author, committer and
   dates. So the hashes they record never change.
3. Built. The router reader is `extract router`. It gives one operation per
   method and path pair, with its path parameters and the permission it
   checks. It reads a route table that the running router prints, so only
   registered routes appear. SpecArch defines the route table's format
   (ADR-044). It is a JSON object with the version of the format and the
   router's folder. It has the commit that last changed it. It lists every
   route as its method and its path, with each parameter written `{name}`.
   It adds its one checked permission or null and its handler's name. The
   project prints the routes with a printer of its own, which builds the
   router as the server does. `tools/routes/dump-routes.sh` runs it in a
   committed folder and adds the version, the path and the commit. An
   operation takes its handler's name. A handler may serve a list two ways.
   One is a GET on a path. The other is a POST on that path with a literal
   segment added. It then gives two operations, the POST's name with `Post`
   added, each citing both routes (ADR-121). Its summary, responses, path
   parameters' values and permission description are must questions. So is a
   route that checks no permission. HEAD, OPTIONS and a path with a wildcard
   print a line. The lending desk's printer is `cmd/routetable`, and its
   dump is `examples/lending-desk/sources/routes/routes.json`. Its four
   routes come out as four operations with their parameters and permissions,
   validated and byte-identical.
4. Built. `specarch merge` has the priority rule above, also written into
   `docs/from-sources.md` section 3.2. The optional key `givenOutside` on a
   source marks it as given to outside parties, in the 0.1 design schema
   (ADR-045). Each tree is validated on its own first. The merge matches
   elements by name, an operation by path and method, a field by entity and
   name. It joins citations. When the trees give a key different values, it
   leaves the key out with a `must` question citing both. The rows for an
   element only one side has apply between the code side and the documents
   side. They apply only where the other side has elements of the same
   section or entity. Code sources of one repository read at different
   commits become one, at the newest commit. This needs git to show every
   path each tree read unchanged up to it. The lending desk's database and
   router trees merge into one specification at commit 1334b2b. It has the
   readers' eight questions. It validates with no errors, `specarch gaps`
   reads it, and a second run writes byte for byte. CI repeats it. A release
   tag after this step lets the first project use the database and router
   readers.
5. Built. A mark on an element says the project describes and compares it
   but does not generate it. It names the stakeholder that owns it:
   `ownedBy` on the element's mapping in the implementation file. You mark
   one element at a time, since one file often holds a single part another
   team owns. It is an optional key in the 0.1 implementation schema
   (ADR-046). Generators that build code or data skip it and everything
   under its pointer. They still write what refers to it, such as a foreign
   key. The tests target keeps it, since a test checks rather than builds.
   The comparisons and the gates still check it, and the technical
   specification names the owner beside the mapping. The SQL snapshot keeps
   an owned table's shape and lists it as owned. So handing a table over
   writes no drop. The lending desk's manual gives the book records to the
   catalogue team, and the mapping of Book says so. So `generate sql` and
   `generate openapi` leave Book out. The loans table keeps its foreign key
   to books. `validate` and `gaps` read Book as before. CI runs both
   generators twice and compares. A mark naming no stakeholder is the error
   `stakeholder` in both builds.
6. Built. The documents reader is `extract documents`, for Markdown
   (ADR-048). It follows date arithmetic in the expression subset (ADR-047):
   a date plus or minus `duration("P14D")`. So the catalogue's check on the
   loan period is an expression and only its message is a question. The
   source gets its outline as clauses: every heading and every paragraph
   that starts with a section number. A parent is a clause only when it
   holds text of its own. A commitment is a shall, must, will or should. It
   is also a number of something, a time of day, once or twice, or a time
   limit. A sentence that makes one becomes a requirement with
   `origin: stated` citing its clause, and its kind a question. Other prose
   produces no element and shows in the coverage. A commitment sentence
   whose subject is only a pronoun becomes a question, never a guess. A
   table headed Field gives an entity's fields. The reader takes a field's
   sensitivity from a table column headed sensitivity. A sentence that calls
   the field personal or a credential also gives it. Otherwise it leaves it
   for a question. `specarch merge` joins a requirement that gives a number
   of days to one code check. The check's name holds the words of the
   requirement's subject, and the check moves a date by days. The same
   number makes the check satisfy the requirement. A different one leaves
   the statement out with a `must` question citing both. The lending desk
   manual gives its outline and four commitments. Merged with the database
   and router trees, it gives the loan period, 21 days against 14, as one
   `must` question. The question cites clause 3.3 and the loans table,
   validated and byte-identical. CI repeats it. The words are a vocabulary,
   a data file per language (ADR-105, `docs/vocabularies.md`). English ships
   and is the default, and `--language` or `--vocabulary` names another. The
   source records its `language`. The reader skips a leading row-number
   column in every table, and `--given-outside` marks the source. The same
   reader takes PDF, Word, PowerPoint, Excel and email messages (ADR-212,
   SA-110). Each format has a reader of its own that gives the Markdown
   reader's headings, paragraphs and tables. So the rules above hold for all
   of them, and no file is converted first. A citation names what a reader
   of that file finds. It is Word's computed clause number (2.1.1, Annex A)
   or the page before a PDF's first heading. It is slide 3 and slide 3
   notes, a range or a cell as a formula writes it
   (`'Account fields'!B2:D5`). It is an attachment's name before its own
   clause (`lending-rules.docx: 2.1.1`). Pictures, charts, tracked changes,
   footnotes, scanned pages and running headers are each a line and a could
   question. So are quoted replies, the signature and other attachments. A
   PDF with no text on any page has no text layer. The reader refuses it as
   a scanned document and says to read a copy with a text layer. It refuses
   a page tree that gives no page to read as a PDF that does not parse. A
   PDF and its Markdown twin give the same requirements and questions,
   citing the same clauses. The PDF adds its pages. The reader reads a
   tagged PDF's tables from its structure tree as their rows and cells. So
   its table of fields gives an entity. It reads an untagged PDF's tables as
   their lines. The reader reads Word, PowerPoint, Excel and email with the
   standard library. It reads PDF with `github.com/ledongthuc/pdf`
   (BSD-3-Clause, no dependencies). It shares the workbook reader,
   `internal/xlsx`, with the tabular data source. Cases
   `spec/tests/extract-documents-word`, `-pdf`, `-pdf-markdown-twin`,
   `-pdf-no-text`, `-pdf-tagged`, `-pdf-untagged`, `-powerpoint`, `-excel`,
   `-email` and `-pdf-does-not-parse`.
7. Built. The OpenAPI reader is `extract openapi`, for OpenAPI 3.0 and 3.1,
   in YAML or JSON. It needs no dependency beyond the YAML library
   (ADR-049). It reads operations, parameters, request and response schemas,
   as a document source whose clauses are the JSON pointers read. A
   component schema of type object is an entity, its primary key a question,
   when an operation's 201 answers it. A path with a parameter that answers
   it also makes it one. Any other is a schema under `schemas`, with no key
   to ask for (ADR-058). The reader writes 3.0's nullable, example and
   boolean exclusive bounds in the 3.1 form. A security scheme is not a
   permission, so every operation's permission is a question. So is a number
   with no width the meta-model holds. What the meta-model cannot hold
   prints a line. A document whose property names are snake_case is read
   with `info.wireNames: snake_case`, each name in camelCase (ADR-062). The
   reader leaves out, with a line, a snake_case name in a document whose
   other names are camelCase. It does the same for a name that would not go
   back on the wire unchanged. `specarch merge` leaves out a tree's question
   when another tree gives every key it blocks. It reports as a placeholder
   a documents-side source with no path that the code serves. The lending
   desk's OpenAPI document,
   `examples/lending-desk/sources/openapi/openapi.yaml`, has the four routes
   and a renewal the router does not serve. Merged with the router tree it
   gives the summaries, responses and parameter values. It writes the
   renewal's refusal body as a schema with no key question and takes the
   permissions from the router. It asks one question naming
   `/loans/{loanId}/renew`, validated and byte-identical. CI repeats it. A
   sample document whose paths the router serves none of is reported as a
   placeholder.
8. Built. The permissions reader is `extract permissions`. It reads roles
   and the permissions each grants, from the tables and seed scripts the
   running check reads (ADR-050). SpecArch defines the permission table's
   format, as it does the route table's. It holds the version of the format
   and the folder the check is built from. It holds the commit that last
   changed it. It holds every grant as a role and a permission. It holds
   every check that runs only when a setting is present. Such a check passes
   everything when the setting is empty. Each such check has the check's
   name and the setting's. The project's own printer reads the grants where
   the running check reads them and declares those checks.
   `tools/permissions/dump-permissions.sh` runs it in a committed folder and
   adds the version, the path and the commit. The reader writes each role
   and each permission granted, with their descriptions as must questions.
   Each declared check prints a line and is a `must` question. A table may
   name no role in kebab-case and at least one in upper snake case. The
   reader reads it with `info.roleNames: upper_snake`, each role by its
   kebab-case name (ADR-099). `extract go` reads a seed's roles the same
   way. The reader leaves out an upper snake name in a table that names
   roles both ways. A line says why. It does the same for a name that would
   not go back on the wire unchanged. A check that reads a policy of path
   patterns is printed as the table's `rules` (ADR-100). Each rule is a
   role, a pattern, the methods and the path matcher. It adds `through` for
   a row that holds through one client only (ADR-170). The reader writes one
   permission per distinct pattern and method pair, named by a fixed rule.
   Each permission implies the ones its pattern covers, and a row's through
   goes on the role as a grant's does. With `--routes` the route table, it
   writes the routes too, each with the one permission every other match
   implies. An ambiguous route and a route no rule reaches are `must`
   questions. A rule no route reaches is a `could` one. `specarch merge`
   asks only once a question that two trees ask. A role may grant a
   permission that no operation, command or page checks, itself or through
   an implied permission. It reports that permission. The lending desk's
   roles move from a Go map to a roles table and a seed script. Its check
   reads them with `lending/grants.sql`. Its printer,
   `cmd/permissiontable/print.sh`, runs the migrations and the seeds in a
   disposable PostgreSQL under Podman and runs that query. Its dump is
   `examples/lending-desk/sources/permissions/permissions.json`. Its one
   role and three permissions come out validated and byte-identical. The
   merge reports a seed that grants a permission no route checks. CI repeats
   both.
9. Built. The pages reader is `extract pages`, for a file-system router tree
   such as an `app/` folder (ADR-057). It gives one page per folder that
   holds `page.tsx`, `page.ts`, `page.jsx` or `page.js`. It reads the files
   git tracks. A folder `[name]` is the parameter `{name}`. A folder in
   parentheses is a route group that adds nothing to the route. The reader
   refuses two folders that give one route. A catch-all segment, a parallel
   or intercepting route, a private folder and another page file each print
   a line. It asks for a route handler's methods (step 16). A page folder
   may hold `page.schema.ts`, the schema its component library renders from,
   or the file named under `bindings.ui.schemaFile` (ADR-115). The page then
   takes its content from it. The reader reads the file in the subset of
   TypeScript that is also JSON5. The TypeScript generator of ADR-051 writes
   that form. It takes its keys, named as the design's page keywords: kind,
   title, entity, permission, columns, fields, sections and filters. The
   operations it names are the router's. So the reader leaves out the page's
   source and submit with a must question that carries the name under
   `names`. `specarch merge` writes the name at the key once another tree
   declares that operation. The reader writes the entity by name with the
   fields the page shows, each known only by name. A must question asks its
   primary key and their types. `specarch merge` takes an element known only
   by name as not given, so the database tree answers that question.
   `validate` covers everything under a field known only by name that a must
   question blocks. The lending desk's
   `examples/lending-desk/sources/web/app/` sits beside its code so that its
   dumps stay current. It has a route group, a dynamic segment and one list
   page with a schema file. Its three pages come out with the parameter and
   that page's fields, validated and byte-identical. Merged with the
   database tree, the entity's question is answered. CI repeats it. In the
   whole example (step 10) the list page's source joins `listMemberLoans`,
   which the router and the OpenAPI document declare.
10. Built. This is the whole example:
    `examples/lending-desk/extract.sh <out folder>` runs every reader on the
    example's sources, each into a tree of its own. The sources are the
    manual, the OpenAPI document, the catalogue, the route table, the
    permission table and the app folder. It merges the trees in that order,
    validates the result and writes its gaps, each step's output beside the
    trees. It works inside the out folder and names what it writes relative
    to it. So two out folders side by side get the same bytes. The manual's
    table of a member's details has a phone number, personal, that the
    members table does not. The router serves `GET /members/{cardNumber}`,
    which checks no permission. Neither the manual nor the OpenAPI document
    mentions it. `specarch gaps` lists the phone number as a `must` question
    citing clause 2 and the members table. It lists the route as two: the
    router's, on its permission, and the merge's, undocumented, from code.
    The members table keeps a member's address in `address_street`,
    `address_city` and `address_postcode`. The OpenAPI document gives
    `Member` an `Address`. The document's `Member` and the table's `Members`
    are two entities, so no tree gives `Members` an address. So the merge
    asks whether the three columns are one value (ADR-077). The merged
    specification validates with no errors, and CI runs the script twice and
    compares the folders. A release tag after this step.

11. Built. The workflows reader, `extract workflows`, for BPMN 2.0 XML read
    with the standard library (step 12 of `docs/meta-model-0.2.md`). Each
    process is a workflow in the sequential subset of ADR-054. User tasks
    are approvals with their potential owners as roles and a timer as the
    deadline. An exclusive gateway after an approval with one flow to an end
    event is its refusal. Service tasks are operation steps. The steps
    ADR-198 adds are read back too. Another exclusive gateway is a decision,
    and a user task with no refusal after it is a task. A receive task or a
    catch event is a wait. An error boundary event is `onFailure` and a
    compensation handler is `compensatedBy`. BPMN names the operations a
    workflow calls but does not declare them. So the reader leaves out the
    trigger and each step's operation. A must question carries the name
    under `names`. `specarch merge` writes the name at the key once another
    tree declares that operation, and prints the question as joined.
    Everything outside the subset prints a line with its file and line and
    is asked for. The lending desk gains a write-off that a desk supervisor
    approves within two days. It adds `sources/workflows/write-off.bpmn`,
    the routes for the request and the write-off, and the supervisor's role
    in the seeds. The request route answers 202. End to end, the merge joins
    the trigger to the router's operation, documented with its 202 in the
    OpenAPI document. It joins the write-off step to the router's operation.
    The merged specification validates with no errors. The approval's
    permission and the subject stay must questions, since BPMN has neither.
    SpecArch defines the workflow table (ADR-118) for definitions in a
    project's own format. It does the same for the route and permission
    tables. It holds the version, the folder the engine loads definitions
    from and the commit that last changed it. It lists every workflow as its
    name, file, description and trigger, the operation's name and the form's
    fields. It lists its steps in order: an approval, an operation step or a
    step of another kind. An approval has its approvers, deadline and what
    the deadline does. It lists the messages the workflow emits when it
    ends. The project's printer loads the definitions as the engine does. So
    no one reads a folder the engine does not load.
    `tools/workflows/dump-workflows.sh` runs it in a committed folder and
    adds the version, the path and the commit. `extract workflows --table`
    writes each workflow as the BPMN reader writes a process, with the same
    questions at the same keys. `specarch merge` joins the two readings of
    one workflow into one with both citations. The case
    `merge-workflows-table-and-bpmn` merges the table's write-off with the
    BPMN file's. A standard workflow format gets a reader of its own, as
    BPMN 2.0 has. A format of a project's own gets this table. A gateway's
    table of services, loaded from a file of the project's own, is read the
    same way (ADR-142). SpecArch defines the gateway table: the gateway's
    name, the claim it reads and the environment of its addresses. It has a
    row per forward: the claim's value, the service's name, the setting for
    its address and the address. `tools/gateways/dump-gateway.sh` wraps the
    project's printer. `extract gateway` writes the gateway, a dependency
    per service and a setting per address. It puts the deployment's servers
    under `--implementation-out`. `merge` leaves out the Go reader's
    question at the fallback handler that the table's gateway answers. The
    library estate's gateway is the example
    (`examples/estate/sources/gateway`).

The steps from 12 read source code itself, by a parser of each language, for
what no running system prints (ADR-075). `docs/reading-code.md` sets out per
language and framework what is read from source. It also sets out what stays
with a printer, the code-facts dump, and how a parsed tree merges with the
printed ones. The dxlib services are ADR-076. Each step adds its readers'
idioms, a generic example under `examples/` and conformance cases, and
changes `extract.yaml` first.

12. Built. dxlib's emitted document (ADR-076). `extract openapi` reads an
    operation that carries `x-dxlib-endpoint-type` in dxlib's dialect. The
    one name in `x-dxlib-privileges` is its permission, stated and declared.
    Its description and the role that grants it are must questions. Each of
    these is a must question, never written as public: none or more than one
    name. So is a name not lower-case words joined by dots, `public`, and a
    value not a list of names. dxlib grants `public` like any other
    privilege. The security an operation is given prints a line, since it is
    not its permission. The conformance case reads a document in that
    dialect with each of these. A name in dxlib_module's capitals maps to a
    permission name by the fixed rule of ADR-076, inferred. A document
    wholly in the dialect is a printed code source (step 13).
13. Built. The shared core of a parsed reader and Go on dxlib's endpoints.
    `reading: printed` and `reading: parsed` on a code source are in the 0.1
    design schema, which both validator builds share. Router, database and
    permissions write `printed`. An OpenAPI document wholly in dxlib's
    dialect is a printed code source. `specarch merge` writes the rows of
    `docs/reading-code.md` for operations. The parsed tree asks whether the
    running system registers an operation. It leaves that question out where
    a printed tree has the operation. An operation only the parsed tree
    declares is a must question citing its line. One only the printed tree
    has is a could question. `extract go` reads a module's tracked files
    with `go/parser`. dxlib's `NewEndPoint` calls with literal values become
    operations. Each cites the registration's and the handler's `path:line`,
    with the handler, the middleware chain and the privileges in the
    citation. It gives the middlewares it runs in order, each declared once
    with its doc comment and refusals (ADR-131). It gives the parameters,
    content type and responses the call declares (ADR-130). Where the call
    declares none, it takes the body and its checks from the struct the
    handler decodes `RequestBodyAsBytes` into. It takes the responses from
    the literal maps the handler answers with `WriteResponseAsJSON`
    (ADR-140). It also reads the parameters the handler reads and the
    problems it answers. A registration in a loop, behind a condition or
    computed is a must question. So is a parameter read the endpoint does
    not declare, and a reason that names no problem. `NewWSEndPoint` and
    `RegisterHandler` print a line. Both readers map dxlib_module's
    privilege names to permission names by the fixed rule of ADR-076.
    `examples/notice-board` is a service on dxlib with the document dxlib
    emitted from it committed. Its `extract.sh` merges the two readings, and
    each operation has two citations.
14. Built. Go on dxlib's tables, seeds and configuration. `extract go`
    writes each table `NewModelDBTable` declares with a literal schema and
    name as an entity. It is the one `extract database` writes for it,
    with the schema as its `namespace` (ADR-265). With
    `--implementation-out` it writes the table's mapping, with the target
    that `extract database` writes. Its
    column types are dxlib's data types as the catalogue writes them. It
    leaves the field keys the catalogue reads to `extract database`. dxlib's
    table constructors give a paging list endpoint its search, order and
    filter whitelists. It cites them at the operation with a line, since the
    meta-model holds none. dxlib_module's role and privilege inserts and
    `RolePrivilege...Insert` calls give roles and their grants. They map by
    the rule of ADR-076, with the endpoints' privileges as one surface.
    `extract permissions` maps a permission table's names by the same rule.
    A grant of EVERYTHING is a `must` question in both. The environment read
    by a literal name and the files dxlib's `NewConfiguration` names, read
    as data, give settings under `configuration`. The reader finds a gate on
    a setting in the middlewares of an endpoint's chain. dxlib names them at
    the registration. It asks it in the words the permission table reader
    uses. `specarch merge` extends the rows of `docs/reading-code.md` to
    entities, roles and their grants. It joins a gate both readings ask by
    the check's name. `examples/notice-board` gains its notice table, its
    seeds, a configuration file and a session check a setting switches off.
15. Built. Go on `net/http` and the common routers (ADR-081). `extract go`
    follows the routers a module makes, is given or keeps in a field. It
    starts from each function no call names and goes through the calls that
    pass them. It binds the literal strings and the function values a call
    passes. So it follows a helper that takes a prefix and a function
    registering routes under it through both. It follows one that returns
    the group it makes through its value. It joins the literal prefixes of
    groups, routes, mounts, subrouters and `ServeMux` subtrees. It covers
    `http.ServeMux` patterns, chi, gin, echo and gorilla/mux. A module type
    with `ServeMux`'s `Handle` method is read as a `ServeMux`. So a route
    printer's recorder is one. A route registered with literal values,
    outside a loop or a condition, is an operation. Its name is as extract
    router names one. A literal value includes a package-level string
    constant of the module. It includes a package-level method list no
    statement of the module changes (ADR-143). A fallback handler and a
    catch-all route are each a must question blocking `gateways`. It counts
    them as a registration, in place of silence or a line (ADR-143).
    Fallbacks are gin's `NoRoute` and `NoMethod` and chi's `NotFound` and
    `MethodNotAllowed`. They are the gorilla/mux and echo fallback fields
    and a `ServeMux` `/` pattern with no method. A catch-all is a path
    ending in one. It is also a gorilla/mux variable whose pattern can match
    a slash, or its `PathPrefix` given a non-router handler. Handlers give
    the path parameters they read. They give the JSON body they decode into
    a module struct or an in-place struct type, by encoding/json's rules.
    They give go-playground/validator's and gin's tag rules that have a
    keyword, and the dependencies their client calls name by host. Flags are
    settings. The implementation file names the project's checks under
    `bindings.http.permissionChecks`, given to extract go with
    `--implementation`. A check's literal permission is the operation's,
    when it wraps a handler, is middleware or is called in it. The reader
    finds a gate on a setting in the check. The lending desk's server
    registers literal `ServeMux` patterns through `Server.Require`. Its
    printer hands the same function a recorder. `extract.sh` merges the Go
    reading with the route table. Each of the seven operations has both
    citations and no key differs. Responses a handler writes and models with
    a table name are left for a later step.
16. Built. The file-system routers that need no parser (ADR-084), in the
    pages reader. The folder's name tells the router. `app` and any other
    name mean the App Router, `server` means Nuxt's server. `pages` means
    Next.js's Pages Router or Nuxt's pages, as the nearest `package.json`
    names `next` or `nuxt`. When it names neither or both, `.vue` files
    decide and a must question asks. Pages come from files in `pages/`,
    `index` a folder's own route. `_app`, `_document`, the error pages,
    catch-all and optional segments are each a line. So is a Nuxt parent
    that wraps a nested route, and a second file on one route. Route files
    give paths: `route.ts` in `app/`, `pages/api/` and Nuxt's `server/api/`
    and `server/routes/`. A Nuxt file whose name ends in a method is that
    operation. Every other route file is a must question citing it and
    asking for its methods. These are a must question citing the file on
    every page's and operation's permission. They are `middleware.ts` or
    `proxy.ts` beside `app/` or `pages/`. They are also Nuxt's global route
    middleware and `server/middleware/`. Conformance cases read an App
    Router with middleware and a Pages Router with `proxy.ts`. They read
    Nuxt's pages and server, and a folder with a guessed framework. The
    lending desk's web folder gains `middleware.ts`.
17. Built. Swift (ADR-087): the code-facts dump format (`codeFacts: 1`),
    `specarch facts swift` and `readers/swift/` on SwiftSyntax 604.0.0,
    pinned exactly, Apache-2.0, its SBOM scan clean. `extract swift` reads a
    committed dump and refuses one that another SwiftSyntax version made. It
    writes SwiftUI screens with their titles, fields and navigate actions,
    and `TabView` tabs as menu entries. It writes SwiftData and Core Data
    models as entities and `Codable` types as schemas. It writes Vapor
    routes with the project's named permission check. It writes URLSession
    clients as dependencies. It writes the settings that `Info.plist`, its
    `.xcconfig` values and the code's reads give. `examples/reading-list` is
    an iPhone app and its Vapor server, each read from its dump; its
    `extract.sh` merges the two trees. A screen's call joins the operation
    it calls, by method and path. It waits for a question that can name a
    method and path.
18. Built. JavaScript and TypeScript (ADR-089, ADR-116):
    `specarch facts javascript` runs inside the binary on the TypeScript
    compiler's own Go source. That source is typescript-go 7.0.2 in
    `third_party/typescript-go`, pinned at its tag, Apache-2.0, its SBOM
    scan clean. It runs over the tracked files of a committed folder and
    nothing else. So it reads no `node_modules` and needs no Node.
    `extract javascript` reads a committed dump and refuses one that another
    compiler version made. It writes Express and Fastify routes with the
    permission the project's named check gives, through `use`, `register`
    and `route`. It takes a request body from a validation schema the
    handler applies or Fastify's JSON Schema. It also takes it from the
    declared `Request` or generic, or the handler's read fields. It writes
    zod, yup and joi object schemas and enums, and the types routes declare
    as schemas and enums. It writes React Router's routes as pages with
    their headings. It takes the fields react-hook-form and Formik bind, and
    their links as navigate actions. Text comes from the default locale's
    message catalogue. It writes fetch and axios calls as dependencies, and
    `process.env` and `import.meta.env` as settings. A JSDoc type is read as
    stated only under `checkJs`, and is otherwise a should question quoting
    the comment. `examples/room-booking` is one Express service in
    TypeScript and in plain JavaScript. Its `extract.sh` reads both and
    writes the questions only one asks, which are the ones types answer.
    These wait for later steps: a call to the system's own path and a
    project's client wrapper. So do a component library's inputs and ORM
    models.
19. Built. Next.js content on the JavaScript reader (ADR-090):
    `extract pages --facts` reads the App Router's and the Pages Router's
    files. It reads them through the dump of the folder that holds them,
    with the checks `--implementation` names. A route file's operations are
    the methods its code serves, exported by name or compared with
    `req.method`. Each has the permission of a check wrapping it, called in
    its branch or in middleware. Each also has the body a validation schema
    checks. A server action a page's form submits to is an operation at the
    page's route. It has a must question on that path. `middleware.ts`'s
    literal matcher limits its question to the routes it may cover. The
    question on a route's parameters names `generateStaticParams` with
    literal values. The reader reads `page.schema.ts` as the compiler does,
    its consts resolved. The lending desk's web folder is read through its
    dump.
20. Built. Vue and Nuxt (ADR-091, ADR-116): the JavaScript reader's Vue
    reader reads a component as Vue 3's `@vue/compiler-sfc` parses it. A
    `.vue` file's scripts keep their lines and its template's elements are
    facts. The implementation file names a UI library's components under
    `bindings.ui.components`, checked by both validators.
    `extract javascript` reads vue-router's routes as pages with their
    headings, `v-model` fields, mapped PrimeVue fields and columns. It takes
    the permission that the guards' check names. `extract pages --facts`
    reads Nuxt's pages with `definePageMeta`, their named and global
    middleware. It reads Nitro handlers with their checks, validated bodies
    and route parameters. `$fetch` and `useFetch` are clients.
21. Built. Dart and Flutter (ADR-092): `readers/dart/` is on the analyzer
    package 14.4.0, pinned exactly. It is BSD-3-Clause with a BSD and MIT
    tree, and its SBOM scan is clean. It works through `parseString` and
    resolves no package. `extract dart` reads a committed dump. It writes
    go_router's and MaterialApp's routes as pages with their AppBar titles.
    It writes the fields their forms save and their go, push and
    Navigator.push links. It writes StatefulShellRoute branches as menu
    entries, and json_serializable and freezed classes as schemas with their
    wire names and enums. It writes retrofit, dio and http calls as
    dependencies, and shelf_router and dart_frog routes with the project's
    named check. It writes the settings `fromEnvironment` and
    `Platform.environment` give.

22. Built. The handler of every operation, followed into the code and
    recorded with its source (ADR-144). `extract go` reads each handler it
    finds by syntax, statement by statement, into steps. A handler is a
    function literal, or a function of the same or another package of the
    module. Steps are inputs from the request, branches with then and
    otherwise, choices with cases, and loops with a body. They are database
    reads and writes with their table and transactions. A read or write is a
    dxlib table's method or a `database/sql` call with a literal statement.
    They are calls, external HTTP calls, responses with status and problem,
    returns, defers and go statements. They are also panics, breaks,
    continues, gotos and fallthroughs. A break leaves the innermost loop,
    switch or select, or the statement the label names. It follows a module
    function's call to three calls deep and at most forty functions a
    record. It follows a method when syntax gives the receiver's type. A
    function literal is a function of its own, one call deeper. The step's
    `reached` says whether it is called where written, passed to a call or
    defined for later. A call of the local name a literal is assigned to is
    a call of that literal. The definition itself runs nothing. A call not
    followed says why on its step. A label is a loop's or a choice's own
    only when it is on one. On a block or an if it is a goto's target alone.
    A case that falls through leads into the next case. The record goes
    under the operation's mapping in the implementation fragment
    `--implementation-out` writes, which go now takes as database does. It
    holds the commit, the depth and the functions. Each function has its
    name, file, lines, steps and source at the commit. Every step has its id
    and lines, so an editor can open its code from the chart. Given
    `--implementation`, the reader compares the file's records with the ones
    it reads. It prints the step lines added and removed for each changed
    handler. The validator warns `handler_source` when a record no longer
    matches the code at its lines. The technical specification draws each
    function as a Mermaid flowchart with the source under it. The reader
    checks a handler's code against the operation while it reads. Each fault
    is a should question with its certainty, certain or suspected. The
    faults are a declared parameter never read and a declared response never
    answered. They are also an undeclared status answered and a path with no
    response. They are also a dropped error, a write after the response and
    an unchecked write. They are also two writes with no transaction, and
    code never run. They are also a constant condition, a stub and a TODO
    note. They are also a panic saying the code is not built, and a response
    of fixed values. Cases: `extract-go-handlers`,
    `extract-go-handlers-changed`, `validate-handler-source` and
    `document-techspec-handler`. Left out: a nil or empty value used without
    a check, which needs types the reader does not have.

23. Built. Registers, `extract tables` (ADR-215, SA-113): the files are CSV,
    TSV and Excel, each a header row and a record per row. It reads them
    into one entity per register. It joins the files of one register, one
    per period or per source. The reader infers each column's type from
    every value of every file. The types are integer, decimal with precision
    and scale, date, date-time, boolean, email and UUID. They are also an
    enum of few distinct values, else text. A column with no blank is
    required, and the primary key question lists the candidate keys. These
    are questions citing the cells, as a spreadsheet program names them.
    They are values that read as two kinds and a column some files lack or
    leave blank. An enum value only some files hold is one too. A template
    (`--template`, the header row, with an instructions sheet) states the
    fields. The instructions alone (`--instructions`, a table of fields with
    allowed values) do too. The reader checks the filled files against them,
    each difference a must question. The CSV dialect (byte order mark, line
    ends, delimiter, quoting) is detected and named. `specarch check`
    compares a register file with its entity. `specarch generate register`
    writes an entity's template, CSV and workbook, which `extract tables`
    reads back. Cases `spec/tests/extract-tables-register`, `-mixed-column`,
    `-two-periods`, `-template`, `-instructions`, `-header-questions`,
    `-quote-not-closed`, `check-register` and `generate-register`. These are
    left out: a register whose header is not its first row. So is a column
    of a form the rules do not name (a duration, a time of day). So are
    instruction words in another language. The reader reads such a column as
    text, and a vocabulary file gives the words.

24. Built. Test scripts, `extract tests` (ADR-235, SA-131): Gherkin feature
    files and test sheets in CSV, TSV or Excel, complete or not. The reader
    turns them into inferred tests, each citing its line or its row's range.
    A Scenario or Example is a test, with the Background's Given steps
    before its own. And and But continue the step before. A Scenario Outline
    is a test per row of its Examples. The reader finds a sheet's columns by
    the header's words (ID, title, operation, precondition, test data,
    steps, expected result, type). A test is red when the script says
    negative or its expected result names a refusal or an error. Each test
    has a must question for its subject. It blocks the whole test, since the
    subject decides its keys, and it names the request the script names.
    Each given, step or expected result left out has a must question
    blocking that key. `merge` keeps whole a test that cites a source of its
    tree. It keeps the questions that block only such tests (ADR-235). Once
    the questions are decided and the answers written, the test joins the
    test package (`docs/test-generation.md`, The test package). The cases
    are `spec/tests/extract-tests-incomplete-scripts` and
    `merge-keeps-read-tests`. `TestExtractedTestJoinsPackage` follows a
    script from extract through merge, the decisions and the package to a
    passing run. These are left out: Gherkin in a language other than
    English, whose `# language:` header changes every keyword. A script in a
    test framework's code (a Postman collection, a JUnit class) is left out.
    It is code and no stakeholder reads it. A step definition's binding to
    code is left out, so the reader reads a step as its text.

A team that may not commit to the code may read an estate of many modules
from an umbrella repository. It asked for dumps committed outside the code's
repository, which `repository` gives (ADR-098). It asked for a workflow
table for definitions that are not BPMN (ADR-118). It asked for a gate by
caller kind in the permission table. It asked for vocabularies for documents
in another language. `docs/estate.md` is the design and the order of the
items.

## What goes wrong

Each of these was met in practice.

### The obvious source is wrong

In one system the authorisation library's adapter was a stub that granted
nothing, and the real permissions lived in database tables that seed scripts
filled. Extracting from the library's policy file would have produced a
confident, wrong model with every check passing against it. Trace the running
check to where it reads before extracting anything.

### Prose specifications lie quietly

A data-model document listed tables that no migration had ever created, and
nobody had noticed because nothing compared the two. Documentation is a list
of questions to put to the running system, never a source to copy from.

### Template files mislead

A service template ships with a sample OpenAPI file, and most services built
from it still carry it unchanged. It has a few example paths, none served,
next to the real routes the router serves. A tester handed that file tests
endpoints that do not exist and misses the ones that do. A placeholder spec
is worse than none, so the extractor flags one. It reports an OpenAPI file
with no path that the router serves as a placeholder. The route-table gate
refuses it.

### Moving every handler at once

A service may move every working handler onto a generated server interface
in one change. That puts a rewrite in front of the next release, and the
rewrite loses. New endpoints go spec first from the day the gate is on.
Existing handlers move service by service, each when it is next touched,
behind the route-table gate and its shrinking allowlist.

### Typing data changes into a live system

Someone ran by hand against production a new role and its permissions, a
backfill, or a correction, at some point. They are safer emitted from the
spec as a guarded script. It has preconditions that raise, a dry run by
default, postconditions that check exact counts and no effect on a second
run. That emitter reads the `guard` on an operation or a command.

## What extraction asked of the meta-model

Extracting real systems asked for four concepts, each one that only the
validator or an emitter can check. A keyword that no tool checks is a
defect.

- Trace, built: every named object carries `satisfies`, the requirements
  it meets, and every test `verifies`. Fields, parameters, responses,
  actions and worked examples trace through the object that holds them.
- Guard, built: a precondition and an exact record count on a data change,
  on an operation or a command. Its emitter is the guarded script above.
- Separation of duties, meta-model 0.2: sets of permissions that one holder
  must never have together. The validator checks that no role grants them
  (`docs/meta-model-0.2.md`, step 1).
- Workflows, meta-model 0.2: a request that finishes after people approve it
  (trigger, form, steps) is an object of its own. It is not an annotation on
  an endpoint (`docs/meta-model-0.2.md`, step 3).
