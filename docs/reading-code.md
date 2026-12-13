# Reading source code

This file says what `specarch extract` reads from the source code of a
system, per language and per framework. It says what `extract` leaves to a
printer that the running system writes. It also says how a tree read from
source merges with the trees of the other readers. ADR-075 holds the rules
that every such reader shares. ADR-076 holds the dxlib services. The build
steps are in `docs/extraction.md`, Building extract, from step 12.

## Summary

- A surface that the running system can print stays with its printer. That
  is the routes that it registers, the grants that its check reads and the
  tables after every migration. A reader reads source for what nothing
  prints. That
  is where a thing is declared and what a handler reads and answers. It is
  the screens and how one leads to the next. It is the client calls, the
  settings read and the models declared in code.
- Each language has its own parser. Go uses `go/parser` inside
  `specarch`. Swift uses SwiftSyntax. JavaScript and TypeScript use the
  TypeScript compiler. Vue uses `@vue/compiler-sfc`. Dart uses the analyzer
  package. Each of these runs in a small program under `readers/` that
  writes a committed code-facts dump.
- A reader writes a fact only where the syntax says it as a literal or
  through an idiom of a library it knows. Anything else on a surface it
  reads is a question at that file and line, never a value.
- Every element cites `path:line` at the commit read. A parsed tree and a
  printed tree of one surface merge into one element with two citations.
  Where they differ, or only one has the element, a question says so.
- The order is: the emitted document of dxlib services, then Go source, then
  the file-system routers, then Swift. Go source means dxlib first, then
  `net/http` and the common routers. The file-system routers need no parser
  (Next.js `pages/` and route files, Nuxt `pages/` and `server/`). Then come
  JavaScript and TypeScript with the content of Next.js files, then Vue and
  Nuxt, then Dart.

## The shared rules

These are ADR-075, restated for a reader of this document.

**Printed first, parsed beside it.** ADR-044 and ADR-050 chose a printer
over a reader of Go for routes and grants. A parser sees one way to write a
registration and misses the loop, the library and the setting. That holds. A
parsed reader adds the citations and the facts that a printer cannot give.
Where a project has no printer yet, each of its routes and grants gets a
must question. The question asks if the running system has them.

**The language's own parser.** It accepts what the compiler accepts and
nothing else. We weighed tree-sitter. Its grammars follow each language at
their own pace. Its Go bindings need cgo, which ends the single static
binary and its cross builds. It gives no types. A program under
`readers/<language>/` runs the parser in the toolchain of that language. A
project in that language already has that toolchain.

**The code-facts dump.** The program writes a JSON object in a format that
SpecArch defines. It holds `codeFacts: 1`, the language, the name and
version of the parser, the folder read and the commit that last changed it.
It also holds every fact as its kind, file, line, column and literal values,
sorted by file, line and column. `tools/code-facts/dump-<language>.sh` runs
the program in a committed folder. It refuses changes that are not
committed, and it adds the version, the path and the commit. You commit the
dump beside the code, or in a repository that holds the code's repository as
a submodule. In that case the dump also names the folder of that submodule
as `repository`. The dump is read at the commit that the gitlink pins
(ADR-098). It is stale after that folder changes. `specarch` refuses it when
another parser version made it than the release pins. `specarch extract`
turns facts into elements, so the rules of extract live in one place, in Go.
Go itself needs no dump, because the parser of the standard library runs
inside `specarch`.

**Tracked files only.** A module cache, `node_modules`, a pub cache or a
Swift package checkout is in no commit, so it is not read. A type, a
constant or a function declared there is not known, and what it would give
is a question.

**Literal or known idiom, else a question.** Each reader has a table of the
idioms of the libraries that it knows. These are the calls that register a
route, a page, a permission check or a model. A reader writes a fact when
the syntax
gives it as a literal through one of them. On a surface that it reads,
anything else is a question at that file and line. That covers a computed
path, method, permission or destination. It covers a registration in a loop
or behind a condition. It covers a call through a helper that the table does
not know, a spread and a dynamic import. The question is `must` when it
concerns a route, a permission or a role. It is also `must` for a gate on a
setting, the key of an entity, or a personal or credential field. It is
`should` otherwise. A file can import a library that the reader knows and
give nothing on a surface that the reader reads. Such a file prints a line,
so it shows in the coverage.

**Citations.** Every element is `origin: stated`. It cites `path:line` under
the code source, whose outline lists the files read. The clause of a
citation falls under the file that it starts with. So `specarch gaps` still
counts per file, and the problems file puts each note on its line.

**How it was read.** A code source carries `reading: printed` for a dump
the running system made and `reading: parsed` for a parsed reader.

## How a parsed tree merges

`specarch merge` already joins an element that two trees give into one
element with both citations. It leaves out a key that the trees give
different values. It writes a `must` question that cites both. Between a
printed and a parsed tree of one surface it adds:

| The printed tree | The parsed tree | What is written |
|---|---|---|
| has it | has it | one element, both citations; a key they disagree on left out with a `must` question |
| does not have it | has it | a `must` question: declared at `path:line`, not in the running system; the code is never reached, or only under a setting |
| has it | does not have it | a `could` question citing the dump: registered by code the reader does not follow |
| answers the parsed tree's question whether the running system has it | asks it | the question left out |

A parsed reader asks as a `must` question if the running system has an
element. That question blocks that element alone, which is how the merge
knows it. The rows compare operations, entities and roles. A role that both
trees give grants what the printed tree grants, since the check reads that.
A grant that only one side makes takes the row that it falls in:

| The permission table | The seeds | What is written |
|---|---|---|
| grants it | grant it | the grant, with both citations |
| does not grant it | grant it | a `must` question blocking the role's permissions and the permission: the seed did not run, or something removed the grant |
| grants it | do not grant it | a `could` question: granted by a seed the reader does not follow, or by hand |

Every reader asks a gate on a setting in the same words. So the merge joins
the gate of a printed and a parsed tree on one check into one question with
both citations. The other surfaces join these rows in the steps of their
readers. One tree can read a source as printed and another as parsed. The
merged source then has no `reading`, since it was read both ways.

Against a documents tree a parsed tree is the code side, as every code
tree is (`docs/from-sources.md`, 3.2).

Per reader, what it meets in the trees that exist:

- **Routes** come from Go, Express, Fastify, Vapor, Nitro, `shelf_router` or
  Next.js route files. They meet the route table, the document of dxlib and
  an OpenAPI document by method and path. A parsed route adds `path:line`
  and the handler. A permission read from a known check is compared.
- **Grants** from seed calls meet the permission table by role and
  permission. A seed in code that the running tables do not hold is the
  `must` question of the table above. The reason is that the seed did not
  run or something removed it.
- **Gates on a setting** are checks that let everything through while a
  setting is empty. A gate found in source meets the gate that the
  permission table declares, by the name of the check: one question, two
  citations. A gate found in source and not declared is a `must` question
  that says the printer does not declare it. A gate declared and not found
  is a `could` question.
- **Models** declared in code meet the catalogue by table and column where
  the code names its table. The catalogue is the source of the data model.
  The struct adds its wire names and the validation that it declares. A
  struct that names no table is a schema, not an entity.
- **Screens** from SwiftUI, Flutter, Vue or React meet the pages reader by
  route where they have one. The method and path of a client call join the
  `source` or `submit` of a page to an operation. The names of a page schema
  do this now (ADR-057). The question carries the method and path under
  `names`. Merge writes the operation after a tree declares it. A call to a
  path that no tree declares stays a `must` question. A call to another
  system names a dependency.
- **Settings** read in code meet the configuration files read as data by
  name; the file gives the value and the code says it is read.

## Go

Read inside `specarch` with `go/parser`, `go/ast` and `go/token` from the
standard library, with no dependency and nothing to scan. Syntax only:
`go/types` needs the module cache and `go list`, so a name declared outside
the module's tracked files is not known. Names declared inside the module
are resolved through `go.mod`'s module path and the import paths, by syntax.

### Go on dxlib

dxlib-based services come first among the Go readers (ADR-076).

| Surface | Source | Why |
|---|---|---|
| endpoints: method, URI, parameters and their dxlib types, content type, responses, rate-limit group, content-length ceiling | the OpenAPI document dxlib emits (`OpenAPIAsJSON`), read by `extract openapi` | it runs the service's Define hooks, so a loop, a module or a setting is already resolved; its dialect is the one SpecArch's dxlib generator writes |
| an endpoint's privileges | the same document, `x-dxlib-privileges` | one lower-case dotted name is the permission; a name in dxlib_module's capitals (`ORDER.CREATE`, `GLOBAL.SET_MAINTENANCE_MODE`, `EVERYTHING`) maps by the fixed rule below, inferred; none, more than one, `public`, a name the rule cannot map, two names that give one permission and a value that is not a list of names are each a `must` question, since dxlib lets any one through and an operation has one permission |
| where an endpoint is registered, its handler, its middleware chain | source: `NewEndPoint`, `NewWSEndPoint`, `RegisterHandler` calls; the chain as a literal, a name assigned one once, a module function that returns one or a helper that returns its variadic parameter, each middleware declared once under `middlewares` by its function's name, with its doc comment and the refusals its body answers (ADR-131) | the document names the chain (`x-dxlib-middlewares`) and not where the endpoint is registered or which handler runs; only the chain's code says whether a caller must sign in, so the document's reading asks what each middleware does and the source's answers it in the merge |
| parameters, content type and responses an endpoint declares | source: the parameter list, content type and response possibilities `NewEndPoint` is given, as a literal, a pointer to one, a name assigned one once, or a module function that only returns one; recognised by their keys (`NameId` and `Type`, `StatusCode`), whatever package declares them (ADR-130) | the document holds them only once the service's dumper runs; a handler that reads its parameters through dxlib names none of them; what the reader cannot follow is a `must` question, and a body left as any object or responses with no success are validate warnings |
| a body and responses the registration does not declare | source: the struct the handler decodes `RequestBodyAsBytes` into with `json.Unmarshal`, its json tags and omitempty, and the checks of its fields in the handler's body itself that refuse, a check nested under another condition or in a loop over a field a `should` question; each `WriteResponseAsJSON` call's literal map under its status (ADR-140) | a service that passes nil for its parameters and responses says them only in the handler; the declaration wins where there is one, and a handler that names other fields is a `must` question that the two sources disagree; a status, body, key or value the code computes is a `must` question |
| parameters a handler reads | source: `GetParameterValueAs...` calls on the request | only the body says which are read; a getter on a name the endpoint does not declare is a `must` question, since it fails at run time |
| problems a handler answers | source: dxlib's refusal and problem calls with a literal status and reason | known only when a request runs; each literal status becomes a response, its reason the problem type's last segment |
| what a handler does | source: the handler's body, followed into the functions of the module it calls to three calls deep, recorded under the operation's mapping as steps with their source at the commit read (ADR-144): inputs, branches, choices, loops, dxlib table reads and writes, transactions, calls, external calls, responses and returns; written with `--implementation-out`, compared with `--implementation`, drawn as a flowchart in the technical specification | only the body says which tables an operation touches and which path ends where; a call not followed says why, and the code is checked against the registration as it is read, each fault a `should` question with its certainty |
| validation | declared types' bounds from the document; a handler's own check from source | a check in the body is code; one the reader recognises (a length, a range, an empty test) is stated, any other a `should` question at its line |
| tables and fields | the catalogue dump after every migration (step 2); `NewModelDBTable` from source adds the table, its columns' names, their types by dxlib's data types, nullability and the key, named as the catalogue reader names them so the two meet | the catalogue is what the database holds, and its other keys (references, uniques, defaults) are left to it; a service that builds its DDL from the model can emit it instead, see the dxlib changes below |
| list endpoints' search, filter and order whitelists | source: the last three arguments of `NewDXTableSimple` and dxlib's other table constructors, at the endpoint whose handler is that table's `RequestSearchPagingList` | nothing at run time lists them; the meta-model holds no whitelist on an operation, so they are cited at it with a line, and one that is not a literal list is a `should` question |
| type registry | the dxlib rows of the type-rendering idiom (`idioms/type-rendering/`) | dxlib's type names are a fixed table, read by name; an unknown name is a line |
| roles, privileges and grants | a permission table from dxlib_module's tables (ADR-050), its names mapped by the rule below; seed calls from source, inserts into the `Role` and `Privilege` tables with a literal `nameid` and `RolePrivilege...Insert` with a role id the same function assigns from a role insert, add `path:line` and descriptions | the tables are what the check reads; a seed that did not run is not a grant |
| the privilege EVERYTHING | the permission table | a `must` question, never expanded |
| gates on a setting | declared by the permission printer; found in source in the middlewares an endpoint's chain names: an early `return nil` while a setting read from the environment is empty or false | the printer declares, the parser finds candidates, and the merge compares; dxlib names a chain at the registration, so no implementation file names the check |
| configuration | the files dxlib's `NewConfiguration` names, read as data, with its defaults and sensitive keys; the environment read by a literal name (`os.Getenv`, dxlib's `GetEnvDefaultValue...`), from source | the file holds the value and wins over the code's default, as dxlib merges them; the code says which keys matter and which are secret; what each is for is a `must` question |
| idempotency | none | dxlib declares no idempotency on an endpoint, so nothing is written and the question of `docs/test-generation.md` stays open |
| an endpoint's largest request | source: `NewEndPoint`'s `requestMaxContentLength`, its thirteenth argument | an integer literal above 0 is `limits.maxRequestBytes`, the bound dxlib holds a declared Content-Length to; 0 is no limit and writes nothing; any other expression is a `should` question |
| WebSocket endpoints | the document's extension | printed as a line and a `could` question; the meta-model has no socket |
| an endpoint's transport: the envelope it travels in, the file it streams | source: the endpoint type `NewEndPoint` is given, by its constant's name (ADR-145, ADR-146) | `EndPointTypeHTTPEndToEndEncryptionV2` is the handshake `preKey`, X25519, Ed25519 and AES-256-CBC inferred from the type, established by the registration that declares exactly `a0`, `a1` and `a2`, else a `must` question, with a `should` question on its lifetime and uses; `EndPointTypeHTTPUploadStream` with an octet-stream content type is `stream: {direction: upload}`, with any other a `must` question; `EndPointTypeHTTPDownloadStream` is `stream: {direction: download}` with a 200 of `application/octet-stream`, a declared data template a `should` question; `EndPointTypeHTTPDownloadStreamV2` is both; V1 is a line and a `could` question, written plain; V3 and V4 are the handshake `session` when the module sets that type's hooks to functions that open and seal dxlib's datablock (ADR-163), with a `could` question naming the implementation setting, else `must` questions on the operation's handshake, as is a type that is not one of dxlib's constants |

**The privilege rule.** A privilege can be named in the form of
dxlib_module. That is words in capitals and digits, joined by underscores,
in segments joined by dots. Such a privilege is the permission of that name
in lower case, with every underscore a dot. So `GLOBAL.SET_MAINTENANCE_MODE`
is `global.set.maintenance.mode`, and `EVERYTHING` is `everything`. The
permission is declared `origin: inferred`. The rule is its `why`, and it
cites the operation, grant or seed that names it. `extract openapi`,
`extract permissions` and `extract go` apply it, the last one for its
endpoints and its seeds alike. Some names make no permission name (a segment
that starts with a digit after an underscore), or make `public`. Two names
of one surface can give one permission (`REPORT_RUN`, `REPORT.RUN`). Both
cases are `must` questions, since dxlib checks them as different privileges.
The Go reader takes the names of its endpoints and its seeds as one surface.
A grant of `EVERYTHING`, in the permission table or a seed, stays a `must`
question on the permissions of the role. It is never expanded. A role
granted it holds every permission, which no list of grants can say
(ADR-076).

**The printed document.** A document with every operation in the dialect of
dxlib is what the running service printed. So `extract openapi` writes its
source as a code source with `reading: printed`. The merge compares the tree
of the Go reader with it as it compares a route table. A service on `DXApp`
of dxlib writes the document of each API under
`DXLIB_OPENAPI_DUMP=<folder>`. Any other service runs a small program of its
own that defines the API and prints `OpenAPIAsJSON` (dxlib `api/OPENAPI.md`,
section 6). `examples/notice-board/sources/testdata/cmd/openapi` is such a
program.

Changes in dxlib and dxlib_module that would help, for their own queues:

1. **dxlib: emit the model as a catalogue.** A service builds its DDL from
   `NewModelDBTable`. Write its declared tables in the format of the
   catalogue dump, with no database. The format is
   `tools/catalogue/catalogue.sql` in this repository.
2. **dxlib_module: print the permission table.** Write a function that reads
   the role, privilege and grant tables that the check reads. It writes the
   permission table of SpecArch (ADR-050). It declares by name the gates
   that the middleware of the module has on a setting.
3. **dxlib: declare idempotency on an endpoint**, if the owner wants it
   checked. Add an endpoint field and an `x-dxlib-` key for the header that
   carries the key. This is optional, and nothing in SpecArch waits on it.

### Go on `net/http` and the common routers

| Surface | Source | Why |
|---|---|---|
| routes | the route table (ADR-044) first; source for `path:line` and the handler | the printer sees every registration |
| routes from source | `http.ServeMux` patterns (`"GET /loans/{id}"`), chi (`r.Get`, `r.Route`, `r.Mount`), gin and echo (`GET`, `Group`), gorilla/mux (`HandleFunc(...).Methods(...)`) with literal paths and methods, a package-level string constant of the module among them and a package-level method list no statement of the module changes (ADR-143), on a router the module makes, is given or keeps in a field, or a value of a type of the module with `ServeMux`'s `Handle` method | each library's registration idiom; a group or mount with a literal prefix is joined, any other prefix is a `must` question; a constant is as fixed as the literal it names, and a list is read only where syntax shows nothing changes it |
| fallback handlers and catch-alls | gin's `NoRoute` and `NoMethod`, chi's `NotFound` and `MethodNotAllowed`, gorilla/mux's `NotFoundHandler` and `MethodNotAllowedHandler`, echo's `HTTPErrorHandler`, on a router a name holds or a struct of the module keeps in a field, a `ServeMux` pattern of `/` with no method, a route whose path ends in `*name`, `{name...}`, chi's `*` or a gorilla/mux variable whose pattern can match a slash (`{rest:.*}`), and gorilla/mux's `PathPrefix` given a handler that is no router (ADR-143) | a `must` question blocking `gateways`, counted as a registration: a fallback is where a gateway lives and where a plain 404 lives too, and syntax cannot tell which; a path parameter holds one segment, so no operation is written for a catch-all |
| path parameters | `r.PathValue`, `chi.URLParam`, `c.Param` with a literal name | compared with the path's own parameters; a name the path lacks is a `must` question |
| request bodies | `json.NewDecoder(...).Decode(&v)` and `Bind`, into a struct declared in the module | the struct's fields and `json` tags give the schema; a struct outside the module is a question |
| validation | struct tags of a validator the reader knows (`validate:"required,max=50"`) | each rule with a meta-model keyword is written; any other a `could` question |
| permission checks | a call to a function the implementation file names as the project's check (`bindings.http.permissionChecks`: its package, its name and the argument that carries the permission), with a literal permission, wrapping a handler, as a route's or a group's middleware, or in the handler | a check behind a helper is not found by syntax; the project names its helper once (ADR-081) |
| gates on a setting | inside that named check: an early return that lets the request through, guarded by a test that a configuration value is empty or false | a candidate, compared with the printer's declaration |
| a check skipped for one kind of caller | declared on the named check (`bypassedFor: client`), and by the permission printer as a gate | a test of the caller's token is written the project's way and has no shape syntax finds; one `must` question at every operation the check guards (ADR-114) |
| a check that admits only a client, or verifies a request's signature | named under `bindings.http.clientChecks` or `signatureChecks` | which clients call, and with which proof, is in a key or a token read at run time; one `must` question per check blocking the `callers` of every operation it guards (ADR-154) |
| a check of the clients, the application, the immediate caller or the audience, and a security event writer | named under `bindings.http.clientChecks` with `clientArgument`, `applicationChecks`, `callerChecks`, `audienceChecks` (each with the argument that carries the names) and `eventWriters` | literal clients and services are written as the operation's `callers` and `via`, with one `must` question per check for their declarations; strings after the named argument are a `must` question and written nowhere; two literal checks of one kind on a route give the names both list, with a `must` question where they differ; names from a setting, an application's `through` and an audience are `must` questions, since the reader writes no role or token; an event writer is named and nothing is written, since every event is derived (ADR-159) |
| a handler reading the `Txn-Token` header | `r.Header.Get("Txn-Token")` in the handler | the operation accepts a transaction token; one `must` question for the token and its `via` (ADR-159) |
| a token minted with golang-jwt | the keys of the `MapClaims` literal `NewWithClaims` is given | the format, lifetime, signature and checks are design; one `must` question at the tokens listing the claims (ADR-154) |
| models | the catalogue; structs with a table name (GORM's `TableName`, sqlc's generated structs) add wire names | the database holds the data model |
| API clients | `http.NewRequest` and `http.Get` with a literal method and URL | an operation of another system; a computed URL is a `should` question |
| configuration | `os.Getenv`, `flag.String` and the like with a literal name | each a setting by name; its meaning a `should` question, a name with secret, token, key or password in it a `must` one on whether it is a secret |
| what a handler does | the handler's body, as for dxlib (ADR-144): `r.PathValue`, `r.URL.Query().Get`, `r.Header.Get`, `r.Cookie`, `r.FormValue` and a decoded body as inputs (gin's `c.Param`, `c.Query`, `c.GetHeader` and `ShouldBind`, and echo's `c.Param`, `c.QueryParam`, `c.Request().Header.Get` and `c.Bind` the same), `database/sql` calls with a literal statement as table reads and writes, `w.WriteHeader`, `http.Error`, an encoder on the writer and gin's or echo's `c.JSON` and the like as responses; a function literal passed to a call (a sort, a transaction helper, an `http.HandlerFunc`) is a function of its own, with its own returns, and one assigned to a local runs at the calls of that name, not where it is defined | the same record for every framework, so a reader of the specification sees one kind of chart |

## File-system routers that need no parser

The pages reader (step 9) reads Next.js's `app/` folders without a parser,
since the folders are the router. Four more routers are folders too, and
come before the JavaScript reader because they need nothing but git:

- Next.js `pages/`: one page per file. `[name]` is a parameter and `index`
  is the route of the folder itself. `_app`, `_document` and the error pages
  are left out with a line. Files under `pages/api/` are operations. Each
  method is a `must` question until the JavaScript reader reads the handler.
- Next.js `app/` route files (`route.ts` and the like): one path per file.
  Its methods are a `must` question until the JavaScript reader reads the
  exported `GET`, `POST` and the rest.
- Next.js `middleware.ts` beside `app/` or `pages/` has the name `proxy.ts`
  from Next.js 16. Its presence is a `must` question on every page and
  operation that it may cover. It stays so until the JavaScript reader reads
  its `matcher` and checks.
- Nuxt `pages/`, `server/api/` and `server/routes/`: `[id].vue` is a
  parameter. `[...slug].vue` is a catch-all, printed as a line (as the pages
  reader does). `index.vue` is the route of the folder itself. `loans.vue`
  beside a `loans/` folder with an index page is the parent of a nested
  route, and it prints a line. `server/api/loans/[id].get.ts` is an
  operation whose method is in the file name. A file with no method is a
  `must` question, as for Next.js. Global route middleware
  (`middleware/*.global.ts`) and `server/middleware/` are asked as for
  `middleware.ts`.
- A folder named `pages` belongs to Next.js or Nuxt, as the nearest
  `package.json` names `next` or `nuxt`. When it does not say, the reader
  reads `.vue` files as Nuxt files and asks.

## Swift

SwiftSyntax reads Swift in `readers/swift/`. It is under Apache-2.0, and it
is the parser that the tools of the Swift toolchain use. `readers/swift/` is
a Swift package that pins swift-syntax exactly, with `Package.resolved`
committed (ADR-087). SwiftSyntax has no type checker. The alternative,
`swiftc -dump-ast`, needs a full build and prints no stable format. So a
type that the source does not write is a question. `specarch facts swift`
writes the reader, which the binary carries, into the cache of the user. It
builds the reader there once and runs it on the tracked Swift files of a
committed folder (ADR-116). The facts that it writes are syntax: imports,
types, properties, enum cases and functions. They also hold the calls that
its idiom table names, with their literal arguments and closures.
`specarch extract swift` turns them into elements. Property lists,
`.xcconfig` files and Core Data models are read as data, in Go, at the
commit of the dump.

| Surface | Source | Why |
|---|---|---|
| screens | source: a `View` that `WindowGroup` shows, a `TabView` tab, or `NavigationLink`, `navigationDestination`, `sheet`, `fullScreenCover` or `popover` opens is a page; any other view is a part of one and no element | the navigation calls are what make a view a screen; a screen has no route of its own, so its route is asked with its kind |
| navigation | source: a literal destination is a `navigate` action of the screen it is in, its label the link's literal title; a `TabView` tab is a menu entry | a destination chosen at run time is a `should` question; a flow needs a task and an actor the code does not give |
| a screen's fields | source: `TextField`, `SecureField`, `TextEditor`, `Toggle`, `Picker`, `DatePicker`, `Stepper` and `Slider` bound to `$model.property` | fields by name; the entity where the bindings, or a `@Query`, name one SwiftData model |
| models | `.xcdatamodeld` read as data for Core Data; source for SwiftData `@Model` classes (entities), `Codable` types (schemas) and `Codable` enums of strings | the Core Data model is a file of data; `CodingKeys` give wire names; a word-wide `Int`, a `Float`, a `Decimal` and a relation's key are questions |
| server routes (Vapor) | the route table where the project prints one; source: `app.get("loans", ":id", use:)`, `grouped` and `group` with literal segments, and a `RouteCollection` under its `register(collection:)` | as for Go |
| permission checks | source: a middleware a group is given, made by a check the implementation file names | an iPhone app checks nothing for the server, so a screen's permission is asked |
| client, signature, application, caller and audience checks, and event writers | a middleware a group is given, made by a gate the implementation file names | as for Go (ADR-169) |
| a handler reading the `Txn-Token` header | `req.headers.first(name: "Txn-Token")` or `req.headers["Txn-Token"]` in the handler function, in any case | as for Go, in its words (ADR-173) |
| API clients | source: `URLRequest` with a literal `httpMethod`, and URLSession's `data`, `download` and `upload` given a URL from literal parts | a part interpolated from one value becomes `{name}` with a `should` question naming it; each names a dependency by host |
| configuration | `Info.plist` and `.xcconfig` read as data; `Bundle.main.object(forInfoDictionaryKey:)`, `infoDictionary[...]`, `ProcessInfo`'s environment and Vapor's `Environment.get` from source | the files hold the values; the bundle's own keys and the entitlements are not settings the app reads |

## JavaScript and TypeScript

One reader, inside the specarch binary (`internal/facts`), runs the
TypeScript compiler. The compiler parses JavaScript, JSX, TypeScript and
TSX, ES modules and CommonJS (ADR-089, ADR-116). The compiler is the Go
source of TypeScript 7 itself, typescript-go (Apache-2.0). It is copied into
`third_party/typescript-go` at a pinned tag, since upstream keeps it under
`internal/` with no public Go API. The reader needs no Node and no package.
It builds a program over the tracked files of the project only, with no
`node_modules`. So the checker resolves the types of the project and the
types that come with TypeScript. A type from a package is a question. We
chose the TypeScript compiler over tree-sitter for that type checker. Every
TypeScript tool also uses this parser. `specarch facts javascript` runs it
on a committed folder. Its file system refuses to read any file that it was
not given. So the names of a package are known only by the import that names
them, and the idiom table keys on that import. The facts are syntax with
what the checker resolves. That is the import and declaration of a name, and
types as the source states them, from TypeScript or from JSDoc.

| Surface | Source | Why |
|---|---|---|
| back-end routes | Express (`app.get`, `router.post`, `app.use('/prefix', router)`), Fastify (`fastify.get`, `route({method, url})`, `register` with a literal `prefix`), with literal paths | the registration idioms; `:id` becomes `{id}`, a regular expression path is a line |
| request and response bodies | the declared types of a handler's request and reply (`Request<Params, Res, Body>`, Fastify's generic) and a validation schema the reader knows (zod, yup, joi, Fastify's JSON Schema) | a schema of a validator is stated in both languages |
| permission checks | middleware the implementation file names, called with a literal permission | as for Go |
| client, signature, application, caller and audience checks, and event writers | middleware the implementation file names, called or named without a call, and a call in the handler | as for Go (ADR-169) |
| a handler reading the `Txn-Token` header | `req.headers['txn-token']` on the handler's first parameter, in any case | as for Go, in its words (ADR-173) |
| models | the catalogue; zod, yup and joi object schemas a module-level variable holds, and the types a route declares; ORM declarations (Prisma's `schema.prisma` read as data, TypeORM and Sequelize decorators and `define` calls) add names in a later step | the database holds the data model; a validation schema is checked at run time, so it is stated in both languages |
| React screens | the file-system routers above; React Router's `createBrowserRouter` and `<Route path>` with literal paths, the component a route shows a page with that route and its heading the title; plain pages whose files an implementation file names, once it has a key for them | the router is what makes a component a screen |
| a screen's fields | form controls bound to a model property by a known form library (react-hook-form `register('name')`, Formik's `Field`, `getFieldProps` and `useField`); component library inputs an implementation file maps, once it has a key for them | fields by name, in the order of the source |
| API clients | `fetch`, axios and the instances `axios.create` makes, with a literal method and URL, or a template literal whose parts are literals, consts and one value per segment; the project's client wrapper once the implementation file has a key for it | another host is a dependency; a path of the system's own is a should question until a question can carry a method and a path, which the merge then joins to the operation |
| configuration | `process.env.NAME` and `import.meta.env.NAME` | as for Go |
| strings | next-intl, i18next and the like: `t('loans.title')` with a literal key, the catalogue `messages/<locale>.json` read as data | a page's title from the default locale; a computed key is a `should` question; other locales a line, since the meta-model holds one language |

**What plain JavaScript loses without types.** The parser reads the same
syntax, and the facts it cannot give become questions at the entry:

- the shape of a request or response body when no validation schema states
  it. The properties that a handler reads (`req.body.title`) are fields
  known only by name. Their types are a `must` question;
- every field's type and nullability in a model or a form with no schema;
- a union of literal strings that TypeScript would read as an enum;
- the props of a component, so only the name of a field is known when a page
  passes it to a component library;
- what an API client function returns;
- which exported function is a handler where the file name does not say;
- the target of a `require` or a dynamic `import()` with a computed
  argument, and an export assigned at run time (`module.exports[name]`).
  Each is a question at its line.

JSDoc types are read as stated only where the `jsconfig.json` or
`tsconfig.json` of the project has `checkJs` on. Only then does the compiler
check them against the code. Otherwise each is a `should` question that
quotes the comment. `number` of TypeScript has no width either. So a width
is a question in both languages, as it is for an OpenAPI number with no
format.

### Next.js, read with the JavaScript reader

When the folders of the earlier step are read, the JavaScript reader reads
their content. `extract pages` is given the dump of the folder that holds
the router with `--facts` (ADR-090). So one tree holds the routes that the
folders give and what the code says of them:

- route handlers' and API routes' exported methods, each an operation;
- server actions (`'use server'` functions and files) called from a form.
  Each is an operation with the name of the function, at the route of the
  page that shows the form, method POST. It has a `must` question on the
  path, since a server action has none of its own and Next.js posts it to
  that page;
- the `matcher` of `middleware.ts` with literal patterns, and the checks in
  it through a function that the implementation file names. Anything else is
  a `must` question on every route that it may cover;
- `generateStaticParams` with literal values. The question on the parameters
  of a route file names them. On a page they are printed as a line, because
  the page holds no values of parameters;
- `page.schema.ts` beyond the JSON5 subset the pages reader holds now, its
  imported constants resolved where they are in the files read.

## Vue and Nuxt

The own Vue reader of the JavaScript reader splits Vue single-file
components (ADR-091, ADR-116). It reads a component as `@vue/compiler-sfc`
of Vue 3 parses it. That covers its top-level blocks and its template as
HTML with the directives, interpolations and entities of Vue. Every position
is in UTF-16 code units. The TypeScript compiler reads their script blocks
as a file that keeps every line and column of the `.vue` file. The dump
names the Vue reader and its version. `specarch extract` refuses a dump that
another version split. We left tree-sitter-vue for the same reasons as
tree-sitter. `extract javascript` reads plain Vue with vue-router.
`extract pages --facts` reads the folders of Nuxt, as it reads those of
Next.js. You name the components of a UI library that bind a field or name a
column once in the implementation file, under `bindings.ui.components`.

| Surface | Source | Why |
|---|---|---|
| pages | Nuxt `pages/` (the folder step), layouts by name from `definePageMeta({ layout })`; vue-router's `routes` array with literal paths | the router |
| guards | Nuxt route middleware (`middleware/` and `definePageMeta({ middleware })`), vue-router's `beforeEach` and `beforeEnter` through a check the implementation file names | a page's permission; any other guard a `must` question on the page |
| page metadata | `definePageMeta` with literal values: title, layout and middleware; a permission where a key of the project's own names it, once the implementation file has one | a key the implementation file does not map is a line |
| operations | Nuxt `server/api/` and `server/routes/` files (the folder step), their handlers' `readBody`, `getQuery` and `getRouterParam` with literal names, `readValidatedBody` with a schema the reader knows | as for Express |
| a screen's fields | `v-model="form.title"` on inputs and on the components of a library the implementation file maps, such as PrimeVue's `InputText`, `Dropdown`, `Calendar` and `DataTable` columns (`<Column field="title">`) | fields by name; a list's columns from the table's columns |
| API clients | `$fetch`, `useFetch` and axios with a literal method and path | joined to operations by the merge |

## Dart and Flutter

The analyzer package 14.4.0 reads Dart in `readers/dart/`. It is under
BSD-3-Clause, and it is the parser of the tools of the Dart SDK itself.
`readers/dart/` is a Dart package with `pubspec.lock` committed, and it pins
the package exactly. It uses `parseString`, which gives syntax without
resolving packages. A resolved unit needs `pub get` and the pub cache, which
is no commit (ADR-092). `specarch facts dart` writes the reader, which the
binary carries, into the cache of the user. It runs
`dart pub get --enforce-lockfile` there once and runs the reader on the
tracked Dart files of a committed folder (ADR-116). `specarch extract dart`
reads the dump. A file that a code generator wrote (`.g.dart`,
`.freezed.dart`) is listed and not read.

| Surface | Source | Why |
|---|---|---|
| screens and navigation | go_router's `GoRoute(path:, name:, builder:)` with a literal path, nested routes joined, `ShellRoute` and `StatefulShellRoute` as menus; `Navigator.push` with a `MaterialPageRoute` whose builder returns a literal widget | a `redirect` callback is a guard: a `must` question on the routes it covers, since it is code |
| a screen's fields | `TextFormField` and the other `FormField`s with a controller or `onSaved` naming a model property | a `validator` the reader recognises (an empty test, a length) is stated, any other a `should` question |
| models | `@JsonSerializable` and `freezed` classes, `@JsonKey(name:)` giving wire names | the code generator's input, not its output, since the output is generated and says so |
| API clients | retrofit's `@GET('/loans/{id}')` annotations; dio and `http` calls with a literal path or one interpolated value per segment | as for JavaScript |
| server routes | `shelf_router`'s `router.get('/loans/<id>', ...)`; dart_frog's `routes/` folders, read as a file-system router | as for Go |
| client, signature, application, caller and audience checks, and event writers | a gate the implementation file names wrapping the handler, nested wrappers followed, called in it, or called in a dart_frog `_middleware.dart` above it | as for Go (ADR-169) |
| a handler reading the `Txn-Token` header | `request.headers['txn-token']` in a shelf handler, or `context.request.headers['txn-token']` in a dart_frog `onRequest`, for the methods whose branch reads it, in any case | as for Go, in its words (ADR-173) |
| configuration | `String.fromEnvironment('NAME')` and the other `fromEnvironment` constructors, and `Platform.environment['NAME']`; flavour files read as data in a later step | as for Go |

## Why this order

1. **The emitted document of dxlib** first. Most of the Go services of the
   owner are on dxlib and the document exists. Reading `x-dxlib-privileges`
   is a change to a reader that is built.
2. **Go source** next, dxlib first. The first project that needs extract is
   a Go service. The parser is in the standard library. The reader runs
   inside `specarch` with no new toolchain, dump format or scan.
3. **The file-system routers that need no parser**. They extend the pages
   reader with git alone. The front end of the first project is Next.js.
4. **Swift** before JavaScript, as the owner ordered. The current work on
   phone and Mac applications needs it. It brings the code-facts format and
   the first program under `readers/`.
5. **JavaScript and TypeScript**, then **Next.js content** on it. The
   content of route files, server actions and middleware needs the
   JavaScript reader. So it cannot come earlier.
6. **Vue and Nuxt** after Next.js. They add a second parser on top of the
   JavaScript reader, and the pages reader already reads a Next.js tree.
7. **Dart and Flutter** last, as the owner ordered.

Moving 5 ahead of 4 would serve a Next.js front end sooner; the order
above keeps the owner's.
