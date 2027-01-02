# Bug history

Fixed bugs, one entry per bug, oldest first. Open bugs are in
`BUG_OUTSTANDING.md`; a bug moves here when the commit that fixes it, with
`Fixes BUG-NNN` in its message, is on `main`.

BUG-001 to BUG-021 were tracked as GitHub issues #1 to #21 before the
repository stopped using GitHub issues. Each keeps its old number as
"was #N", so a commit message that says `Fixes #N` names BUG-N. Numbers 014,
016 and 020 are not used: GitHub gave them to pull requests.

## BUG-001 — Expression errors in a specification tree name specarch.yaml instead of the file they are in

- Was: #1 (GitHub issue)
- Reported: 2026-10-07 by donnyhardyanto
- Closed: 2026-10-07, completed
- Labels: none
- Fixed by: cba15ae4
- Comments: 0

In a specification spread over stage folders, `specarch validate` reports an
expression error against the root file. The error is `expression_syntax`,
`expression_name` or `expression_type`. The line is that of the file the
expression is really in.

Example: a misspelt input in the formula of `spec/design/algorithms/late-fee.yaml` (line 11) of the library-lending example is reported as

    spec/specarch.yaml:11: error: /algorithms/lateFee/formula: expression_name: ...

It should name `spec/design/algorithms/late-fee.yaml:11`. Both builds (Go and Swift) do this: the expression checks write the diagnostic against the checker's own file instead of the file of the node.

## BUG-002 — permission_ungranted is hidden when the permission has no description

- Was: #2 (GitHub issue)
- Reported: 2026-10-08 by donnyhardyanto
- Closed: 2026-10-08, completed
- Labels: none
- Fixed by: 4260cd80
- Comments: 0

A declared permission that no role grants and that has no description gets no permission_ungranted error, in both validator builds.

The validator drops a diagnostic as an echo when a schema error sits at the
same path. The schema error "description is missing" sits at
/permissions/<name>, the same path as permission_ungranted. A must question
that blocks the description then covers the schema error, so nothing is
reported and validate exits 0.

A tree `specarch extract router` writes declares every permission a route
checks, with a must question asking what each allows. It has no roles, so
its ungranted permissions were never reported.

Expected: an ungranted permission is always reported, unless a must question blocks that permission itself.

## BUG-003 — derive writes one draft where a page and an operation share a name

- Was: #3 (GitHub issue)
- Reported: 2026-10-09 by donnyhardyanto
- Closed: 2026-10-09, completed
- Labels: none
- Fixed by: bf5b09b9
- Comments: 0

When a page is named after an operation (page `sign-in` and operation `signIn`), both subjects get the test name `sign-in`. `specarch derive` writes `tests/sign-in-succeeds` for the first and then reports the second as "kept, which exists", so the other subject's golden draft is never written. The validator suggests the same folder name for both.

Expected: two subjects never get the same suggested test name. A draft name
that still collides is an error naming both subjects, not a skip.

## BUG-004 — Go and Swift name a number with no fractional part differently in a schema message

- Was: #4 (GitHub issue)
- Reported: 2026-10-09 by donnyhardyanto
- Closed: 2026-10-09, completed
- Labels: none
- Fixed by: 6e1a618b
- Comments: 0

A number with no fractional part (1 or 1.0) where the schema expects another
type is named differently. The Go build says "a number" and the Swift build
"an integer". So the two validators print different output for the same
input. For example, `title: 1.0` gives "this is a number, but a string is
expected here" in Go. Swift says "this is an integer, but a string is
expected here". The two builds must print the same output.

## BUG-005 — document --check over spec and examples exits 2 at testplan

- Was: #5 (GitHub issue)
- Reported: 2026-10-09 by donnyhardyanto
- Closed: 2026-10-09, completed
- Labels: none
- Fixed by: 6e1a618b, 817bd304, a86e026b
- Comments: 0

The documents loop in CONTRIBUTING.md runs
`specarch document <target> --check spec examples` for each target.
examples/lending-desk configures only some documents, so testplan,
deployment and commissioning stop with exit 2 ("no output folder for
examples/lending-desk/spec") and the loop ends at testplan. A specification
that names no output folder for a target should be passed over with a
warning at its entry. CI should run that loop so it cannot break silently
again.

## BUG-006 — generate openapi drops the keywords written beside a $ref

- Was: #6 (GitHub issue)
- Reported: 2026-10-09 by donnyhardyanto
- Closed: 2026-10-09, completed
- Labels: none
- Fixed by: 85c30773
- Comments: 0

A field may carry keywords beside a `$ref`, as JSON Schema 2020-12 and
OpenAPI 3.1 allow, and the design schema accepts them. They are a
description, readOnly, a default, constraints and properties.
`specarch generate openapi` writes only the `$ref` and drops every other
keyword, in both the standard and the dxlib dialect, without a word. That
breaks the rule that a definition is never silently dropped
(docs/principles.md).

Expected: the standard dialect keeps every keyword beside the `$ref`. The
dxlib dialect keeps what it can carry: the description, unenforced
constraints under x-specarch-unenforced and SpecArch's extensions. It
reports an error at the field for what one dxlib parameter cannot hold,
rather than dropping it.

## BUG-007 — CI greps extract pages for a summary line it no longer prints, so the check job fails on every push to main

- Was: #7 (GitHub issue)
- Reported: 2026-10-12 by donnyhardyanto
- Closed: 2026-10-12, completed
- Labels: none
- Fixed by: 8f9a5558
- Comments: 0

The check job's step "The lending desk's app folder extracts the same twice,
and merged with the database the loans entity's question is answered" fails.
It has failed on every push to main since f5efe5ee, fifteen runs through
11346faf. f5efe5ee (2026-10-09) reads the Pages Router, Nuxt's pages and
server, route files and middleware.

Cause: that commit taught `extract pages` route files and put an operations count into its summary line, so on `examples/lending-desk/sources/web/app` it now prints

    wrote 3 pages, 0 operations, 1 entity, 1 permission and 9 questions: ...

while `.github/workflows/ci.yml` still greps for `wrote 3 pages, 1 entity, 1 permission`. The grep exits 1 and the step with it. `extract pages` and `validate` both exit 0; the seven `test_*_missing` lines the step prints before the failure are warnings, not errors, and are not the cause. The design tests under `spec/tests/extract-pages-*` pin the wording with the operations count, so the workflow is what is stale.

Because the step fails early, no step after it has run in CI since f5efe5ee.

## BUG-008 — extract go writes 0 operations when a router is passed to a method of a struct made by another package's constructor

- Was: #8 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: 1129244b
- Comments: 0

`extract go` follows a router through the calls that pass it
(docs/extraction.md step 15, ADR-081). It does so only when the callee is a
plain function or a method on a value whose type the reader knows. The
reader knows a value's type only when it is made as `T{}`, `&T{}` or
`new(T)`. A value a constructor returns has no type for the reader, so a
router handed to a method on it is not followed:

    // cmd/main.go
    r := gin.New()
    server := rest.NewServer()
    server.RegisterRoutes(r)

    // internal/api/rest/server.go
    func (s *Server) RegisterRoutes(r *gin.Engine) { r.GET("/items", s.List) }

Expected: the operation `GET /items`.

Got: the reader counts the registrations but writes 0 operations. Each route
becomes a must question. Its form is "registers GET /items on a router whose
place the reader does not know (server.go:N is given the router r, and the
reader found no call that passes it one whose path it knows)". The count
says this. The same happens when the call sits inside a closure, such as a
command's run function, and when the constructor returns `(*Server, error)`.

Fix: type a name from the result of the module function or method the call
names, in one-value and multi-value assignments. Then the method is found
and the router bound.

## BUG-009 — extract documents gives an all-caps file name a source key with a dash between every letter

- Was: #9 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: 1129244b
- Comments: 0

`specarch extract documents --out t ARCHITECTURE.md` gives the default source key `a-r-c-h-i-t-e-c-t-u-r-e`. The kebab-case conversion puts a dash before every capital letter, so a name written in capitals splits into its letters. Two such documents from different repositories then collide at `specarch merge`, which asks to declare the source `a-r-c-h-i-t-e-c-t-u-r-e` differently.

Expected: a run of capitals is one word: `ARCHITECTURE.md` gives `architecture`, `README.md` gives `readme`, `FSD-Login.md` gives `fsd-login`, and `HTTPServer` still gives `http-server`. The same default names an OpenAPI document's source key.

## BUG-010 — extract go leaves out a body decoded into an inline struct, and its question blocks a pointer the tree does not have, so validate refuses the tree

- Was: #10 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: ec72ef32
- Comments: 0

`extract go` writes a handler's request body from the struct it decodes into
(docs/extraction.md step 15). It does so only when the variable's type is a
named type of the module. A variable declared with a struct type in place is
not read:

    func (s *Server) Create(c *gin.Context) {
        var req struct {
            Name string `json:"name"`
        }
        if err := c.ShouldBindJSON(&req); err != nil { /* ... */ }
    }

registered as `r.POST("/items", s.Create)`. The same holds for `var body struct{...}`, and for `json.NewDecoder(r.Body).Decode(&req)`.

Expected: a request body
`{type: object, properties: {name: {type: string}}}`. A named struct's rules
read it: json tags, in-place nested struct types, pointers, slices and
validator tags.

Got: the operation has no `requestBody`. It has a should question "request
body: an expression is a type the reader does not find in the module's
files". Its `blocks` is
`#/paths/~1items/post/requestBody/content/application~1json/schema`.
`specarch validate` on the tree then reports
`question_block: ... points below a key that does not exist`, and
`specarch merge` refuses the tree, since each tree is checked on its own
before it is merged. Two such handlers keep a whole tree of a service out of
the merge.

The pointer is the second bug, and it is not only this shape's. A reader
asks its question at the place the element would have had, then leaves the
element out. A map as a struct's only field blocks
`.../schema/properties/extra` while the object has no `properties`. A
dropped property's own questions, an `int64`'s width or a slice's items,
block pointers below the dropped key.

Fix: write an in-place struct type through the same field loop as a named
struct. This is a rule of every tree a reader writes: anchor a question's
pointer at the deepest existing element. It adds at most one missing key
under it. Then the tree passes `validate` on its own. The conformance suite
runs `validate` on every extract case's output.

## BUG-011 — validate: a must question that blocks a written field or constraint by pointer does not cover the keys missing under it

- Was: #11 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: d2d2d612
- Comments: 0

A must question that blocks an element by its pointer covers the required keys missing at or under it (docs/conventions.md, Open questions). That holds for an element known only by name, an empty mapping, but not for one written out in part.

Repro on a copy of examples/lending-desk: write `Member.properties.fullName` as `{ minLength: 1, maxLength: 200 }` with no `type`, give `Book` `constraints: { book_title_rule: { message: "..." } }`, and add two must questions with `blocks: ['#/entities/Member/properties/fullName']` and `blocks: ['#/entities/Book/constraints/book_title_rule']`.

`specarch validate spec` reports `type is missing` and `$ref is missing` at
fullName and `kind`, `fields` and `expression` missing at the constraint, 5
errors; expected 0. The pointer is read as a key of the mapping before it,
so only the key its last token names is covered. The node it points to is
covered only when it is an empty mapping. Blocking a key such as
`.../fullName/type` leaves the oneOf partner `$ref is missing` and the keys
a `kind` makes required. Only blocking the whole entity clears everything,
which holds back far more than the question is about.

## BUG-012 — validate: the type-rendering idiom check reports a field a must question blocks

- Was: #12 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: d2d2d612
- Comments: 0

A must question may block a field. An example is `fullName` in the previous
issue with `blocks: ['#/entities/Member/properties/fullName']`.
`idiom_contract` still reports that type-rendering has no go and no
postgresql row for it. Expected: the idiom checks skip a field a must
question blocks, by its pointer, its entity's or one of its keys. The schema
check does the same, since its shape is not known yet.

## BUG-013 — validate: a citation's clause is not checked against the source's outline

- Was: #13 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: d2d2d612
- Comments: 0

`validate` refuses a `cites.source` not declared under `sources`, but
accepts any `clause`. That includes one naming no section of the source's
outline when the source lists its `clauses`. Those
  come from `extract outline`, `extract documents` or a code reader. A misspelt clause is found only
by hand, or by reading the gaps document's "cited outside the listed
clauses" line. Expected: a warning when a source lists clauses and a
citation names one neither listed nor part of a listed one, or names none.
3.3.1 is part of 3.3, and file.go:14 of file.go.

docs/from-sources.md, Not built yet, planned this rule once a real project
showed whether outlines stay complete. The readers' own trees cite clauses
their outlines leave out. Examples are a file set aside with a question and
an omitted OpenAPI section. So the outlines are completed with what the tree
cites.

## BUG-015 — merge writes both $ref and an inline schema at one position when an OpenAPI tree and a Go tree describe the same request body

- Was: #15 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: ea98a763
- Comments: 0

`specarch merge` joins two trees key by key. A key only one tree gives is
kept, and a key both give with different values is left out with a must
question (ADR-045). One case falls between the two rules: one tree refers to
a named schema and the other writes the shape in place.
`{$ref: '#/schemas/CreateThingRequest'}` and
`{type: object, properties: {...}, required: [code]}` share no key. So every
key is kept and the merged tree holds both forms.

Minimal input, with `specarch 0.6.2`:

- an OpenAPI document with `POST /v1/things` (operationId `createThing`) whose request body schema is `{$ref: '#/components/schemas/CreateThingRequest'}`, an object with `code` (required) and `name`;
- a gin module with `v1.POST("/things", createThing)`, whose handler does `c.ShouldBindJSON(&req)` into

      type createThingRequest struct {
          Code string `json:"code" binding:"required"`
          Name string `json:"name"`
      }

`extract openapi` and `extract go` each validate with 0 errors. `merge`, in either order, writes

    schema: {$ref: '#/schemas/CreateThingRequest', type: object, properties: {code: {type: string}, name: {type: string}}, required: [code]}

and `validate` reports `error: schema: this matches more than one allowed form; write only one of them (for a field, either $ref or type, not both)`. `gaps` then exits with a status above 1, so an extraction stops before the documents step. Every module whose service has an OpenAPI document and handlers with named request structs hits it once the Go tree is merged. The same class is open at every position merge joins two schema mappings: responses, parameters, array items and properties.

Expected: one form at the position. Where the named schema agrees with the
in-place shape, the reference is kept and the operation cites both trees.
Where a key both give differs, it is left out with a must question naming
the difference, as any disagreement is. Where the shapes agree but list
different properties, the reference is kept and a should question says what
each lists. A question the inline tree asked below the position follows the
reference to the named schema. Examples are an `int64`'s width and a map's
shape. So the merged tree validates with 0 errors.

## BUG-017 — merge writes a field with no type when two trees give it different types, and validate refuses the merged tree

- Was: #17 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: f3c205cf
- Comments: 0

Two trees, each valid on its own, give an entity's field different types: one `{type: boolean, default: false}` with the field required, the other `{type: [boolean, "null"]}` with it optional.

`specarch merge --out m a b` asks the must question "the trees disagree" on `#/entities/Thing/properties/flag/type` and writes `flag: {default: false}`, with no type. `specarch validate m` then reports `/entities/Thing/properties/flag: schema: $ref is missing; add it here`, and `gaps` and `document` stop.

Cause: a disputed key is left out (ADR-045), and its must question covers
the missing-key error for every other required key. But a field with neither
`$ref` nor `type` fails the schema's one-of, whose error names `$ref`, which
the question does not cover.

Expected: the field keeps a valid schema and the disagreement stays the must
question, and the merged tree validates. The schema is the union where types
differ only in allowing null, else the first tree's type. More generally,
merge's output always validates. Where leaving a key out would leave an
unreadable entry, one valid form is kept and the question says which. The
conformance suite should validate every merge result.

Found with 0.6.2.

## BUG-018 — extract go misses routes registered in a callback passed to a local helper closure

- Was: #18 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: f3c205cf
- Comments: 0

A gin service registers routes through a local helper that takes a prefix and a function:

    v1 := r.Group("/v1")
    v1.GET("/things", listThings)

    group := func(prefix string, reg func(g *gin.RouterGroup)) {
        g := v1.Group(prefix)
        reg(g)
    }
    group("/callbacks", func(g *gin.RouterGroup) {
        g.POST("/thing-create", createThing)
    })

`specarch extract go` counts 2 registrations and writes 1 operation. The
POST lands as a must question. The text is "registers POST /thing-create on
a router whose place the reader does not know (Group is given the prefix
prefix, which is not a literal)". Expected: both operations,
`GET /v1/things` and `POST /v1/callbacks/thing-create`.

Cause: the walk follows calls of the module's functions with the routers
they pass. It does not follow a call of a function literal in a local name.
It binds neither the literal strings nor the function values a call passes.
So the helper's prefix is not a literal to it, and the callback is never
walked with the group.

And as a rule, a counted registration the reader cannot place is never dropped silently: it becomes a question at the nearest element.

Found with 0.6.2.

## BUG-019 — derive names a draft from a requirement ID with a dot, and validate refuses the folder name

- Was: #19 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: f3c205cf
- Comments: 0

In 0.6.3, `specarch derive` names each acceptance-test draft from the
requirement's ID as written, lower-cased. An ID may hold a dot or an
underscore. So a requirement `AB-1.2` with a harm and one acceptance
criterion gives `tests/ab-1.2-acceptance-1/test.yaml`. `specarch validate`
then refuses the tree: the test name is not kebab-case.

Expected: derive makes the subject's name a valid test name,
`ab-1-2-acceptance-1`: every run of other characters is one hyphen. It keeps
the ID itself in the draft's keys and `verifies`. Where two IDs then give
the same name (`AB-1.2` and `AB-1_2`), it gives the later one a suffix and
asks about it. More generally, every command that writes a tree writes one
that passes validate, and the conformance suite checks it for every such
case.

## BUG-021 — validate: the Go build reports a type list that lacks null at each item, the Swift build once at the list

- Was: #21 (GitHub issue)
- Reported: 2026-10-14 by donnyhardyanto
- Closed: 2026-10-14, completed
- Labels: none
- Fixed by: da2f6238
- Comments: 0

A field whose type is a list without "null", such as
`type: [object, string]`, gets two extra errors from the Go build. The Swift
build does not print them:

```
/type/0: schema: this must be null
/type/1: schema: this must be null
```

The Go schema library keeps a failed `contains` as one cause per item, and the Go build reported every cause. The Swift build reports a failed `contains` once, at the list. Both builds must print the same output for the same input.

## BUG-022 — extract go: routes on a group a helper returns are not read

- Reported: 2026-10-18
- Fixed: 2026-10-19
- Fixed by: dda47fdd

A gin service registers routes in three ways: on a plain group and through
two local helpers. One helper takes a prefix and a callback (read since
0.6.4, BUG-018). The other takes a prefix and returns the group:

    returned := func(path string) *gin.RouterGroup {
        g := v1.Group(path)
        return g
    }
    {
        g := returned("/d")
        g.POST("/x", h)
        g.PUT("/:id/y", h)
    }

Expected 5 operations: 1 under the plain group, 2 under the callback helper's group and 2 under the returned group. `specarch extract go` writes 3: both routes on the returned group are missing, and no question or warning is raised for them.

Cause: the walk followed a call of a function value only as a statement,
never as a value. The value was held in a local name or bound to a
parameter. The router a call gives was a library's maker, a group or
subrouter, or what a module function returns. So `g := returned("/d")` gave
`g` no router, and the routes on `g` reached no registration, counted or
asked. Also, a literal's `return` set the return of the enclosing function.
So a function that declared such a helper and then returned its own group
could hand a caller the helper's group.

Found with 0.6.4.

## BUG-023 — extract database: a partition is read as a second table

- Reported: 2026-10-18, from reading a system whose database has partitioned tables
- Closed: 2026-10-19, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-023`; ADR-128

`tools/catalogue/catalogue.sql` listed every relation of relkind `r` or `p`
as a table and did not mark a partition. So a catalogue dump of a
partitioned table held the table and each partition as tables with the same
columns. Each partition had the primary key and indexes it takes from its
table under PostgreSQL's names. `extract database` wrote an entity for each
table and partition: `Events` and `EventsDefault` for `events` with a
default partition `events_default`. It asked its could question for each
generated default and index once per entity. `validate` reported no error,
so nothing blocked; `check` would have reported each partition as a table
the specification does not hold. The migration in
`spec/tests/extract-database-partitioned-table/service/migrations/001_init.sql`
repeats it against a dump made by the earlier query.

Expected: one entity for the table, the partitions folded into it and named at it, and one question for each default and each index.

## BUG-024 — a history entry names a private organisation

- Reported: 2026-10-19
- Closed: 2026-10-19, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-024`

The entry for the merge item in `history/2026-10-19.md`, added by commit ddde375c, called the handoff mailbox by the short name of a private organisation. The repository is public and holds generic material only, so no such name may appear in it.

Expected: the mailbox named generically, as every other history entry does
("The handoff mailbox folder was empty."). No other private name or path
anywhere in the tree.

The fix rewords the sentence in a normal commit. The old text stays in the history of commit ddde375c; rewriting published history is the owner's decision.

## BUG-025 — extract go: the parameters and responses an endpoint declares where it is registered are missed, leaving empty schemas silently

- Reported: 2026-10-19, from converting a Go service on dxlib to SpecArch
- Closed: 2026-10-19, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-025`; ADR-130

The service registers each endpoint with `NewEndPoint`, given the parameter
list (names, types, required flags, limits) and response possibilities. The
handler then reads its parameters through dxlib, not by name.
`specarch extract go` read only the names in a literal parameter list and
said the handler "reads no parameter by name". It wrote each operation with
no body, parameters or responses but the refusals the handler answers. The
OpenAPI document the running service dumped had no schemas either, since its
endpoints declared none, so `extract openapi` added nothing. Every operation
of such a service ended up with empty inputs and outputs, and nothing in
validate or the questions said so.

Expected: the declared parameters written as body fields or query
parameters, with types, required flags, bounds and enums. The declared
responses come with descriptions and bodies. What cannot be followed is a
question naming the operation and where to look. An operation left with a
body of any object or no success response is a validate warning.

## BUG-026 — validate (Go build): only one of two empty response keys is reported

- Reported: 2026-10-19, found while reviewing the response key checks
- Closed: 2026-10-19, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-026`

When two operations each have a response keyed by the empty string, the Go
build of `validate` reports only one schema error. `propertyNameObject` in
`internal/validate/schema.go` resolves both `propertyNames` errors'
locations to the same object. The schema library reuses the location slice
it reports, so the `seen[path|name]` check takes the second error for the
first and drops it. The Swift build reports both, so the two builds print
different output for the same input.

Expected: one schema error at each operation's empty key (`/paths/~1loans~1close/post/responses/` and `/paths/~1loans~1open/post/responses/`), from both builds.

To repeat: copy `spec/tests/validate-interface-response-key-empty/specarch.yaml`, add a second operation (`openLoan` on `/loans/open`, post) whose responses are `"": { description: Odd. }` and `"200": { description: Opened. }`, and run `specarch validate` on it. The Go build prints 1 error, at `closeLoan`; `swift run --package-path swift specarch validate` prints 2.

## BUG-027 — merge: a schema and an entity of one name are written side by side, and validate refuses the merged tree

- Reported: 2026-10-19, from merging a service's OpenAPI document with its database
- Closed: 2026-10-19, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-027`; ADR-132

An OpenAPI document declares a schema no operation creates, so
`extract openapi` writes it under schemas. The database holds a table of the
same name, which `extract database` writes under entities. Each tree passes
`validate` alone. `specarch merge` wrote `/schemas/Note` beside
`/entities/Note`, asked no question and reported no disagreement. `validate`
then refused the merged tree: "Note is the name of an entity too; a schema,
an entity and a view are one namespace". A merged tree is not edited by
hand, so the extraction stopped there. Seen with 0.6.4.

Expected: the merge keeps both entries and asks a must question at the
schema whether the name is one element or two, citing both. The merged tree
passes `validate` with the question open. The same for a view named like an
entity, and a schema like a view.

## BUG-028 — extract go: a route whose path is a package-level constant, or whose Match method list is a package-level list, is a question instead of an operation

- Reported: 2026-10-19, from reading a gateway service whose routes are registered through the module's own constants
- Design: `docs/gateway.md`, section 3; ADR-143
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-028`; ADR-143

A Go module registers its routes on a gin router with the paths and the
method list declared at package level. The fixture is this one file,
`main.go`, complete, as the only file of a module committed in its own
repository. Read it with `specarch extract go --out <folder> <repository>`.
The line numbers cited here and in BUG-029 are its:

    package main

    import (
    	"net/http"

    	"github.com/gin-gonic/gin"
    )

    const (
    	healthLivePath  = "/live"
    	healthReadyPath = "/ready"
    	metricsPath     = "/metrics"
    )

    var healthMethods = []string{http.MethodGet, http.MethodHead}

    func main() {
    	r := gin.New()
    	r.Match(healthMethods, healthLivePath, live)
    	r.Match([]string{"GET", "HEAD"}, healthReadyPath, ready)
    	r.Match([]string{"GET", "HEAD"}, "/started", started)
    	r.GET(metricsPath, metrics)
    	r.GET("/version", version)
    	r.NoRoute(proxy)
    	r.Run(":8080")
    }

    func live(c *gin.Context)    { c.Status(204) }
    func ready(c *gin.Context)   { c.Status(204) }
    func started(c *gin.Context) { c.Status(204) }
    func metrics(c *gin.Context) { c.String(200, "") }
    func version(c *gin.Context) { c.String(200, "") }

    // proxy forwards every request no route answers to the service the
    // token's audience names.
    func proxy(c *gin.Context) {
    	c.Status(502)
    }

Expected 5 operations. `specarch extract go` (0.7.0) writes 2, the two with
a literal path, and asks a must question for each of the other three. One is
"registers a route with Match on methods healthMethods, which is not a
literal list". The other is "registers a route whose path healthReadyPath
the reader does not read as a literal". They are at `main.go:19`,
`main.go:20` and `main.go:22`.

Cause: `stringValue` in `internal/extract/golang.go` reads a string literal,
literals joined by `+` and a call-bound name, never a package-level `const`.
`register` in `internal/extract/golang_routers.go` reads `Match`'s methods
only from a composite literal in the call, never from a package-level `var`.
Go gives a constant one value at compile time, and a list assigned once and
never changed is as plain to syntax. The fix is ADR-143's rule. A
package-level string constant is the literal it names. A package-level list
is a literal list when nothing in the package assigns to it, appends to it
or takes its address.

## BUG-029 — extract go: a fallback handler is dropped with no question and no line

- Reported: 2026-10-19, from reading a gateway service whose forwarding lives in gin's NoRoute handler
- Design: `docs/gateway.md`, section 3; ADR-143
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-029`; ADR-143

The same module registers `r.NoRoute(proxy)` (`main.go:24` of the fixture
listed in BUG-028). It is the handler every unmatched request is given to,
where the service forwards by the token's audience. `specarch extract go`
(0.7.0) writes nothing for it: no operation, question or line. The
registration is not counted ("routers: counted 5 registrations" for five
routes and the fallback). The same holds for gin's `NoMethod`, chi's
`NotFound` and `MethodNotAllowed`, gorilla/mux's `NotFoundHandler` and
`MethodNotAllowedHandler` and echo's `HTTPErrorHandler`, none of which
`internal/extract/golang_routers.go` names.

Expected: a must question citing the call, as ADR-075 asks for every
registration on a surface it reads and cannot write. It blocks the design
stage until the `gateways` section exists and `gateways` after, since the
validator refuses a `blocks` entry naming no section. The call is counted as
a registration. A route whose path ends in a catch-all (`/*path`) is the
other way to write the same handler. It prints a line today and takes the
same question.

## BUG-032 — validate (Swift build): an all-digit commit past 64 bits, written without quotes, passes as a string, and no check reads the fixture that holds one

- Reported: 2026-10-20, found by an outside schema check of this repository's own specifications
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-032`

`spec/tests/extract-go-handlers-changed/implementation/lockers.go.specarch-implementation.yaml`
gave two handler records `commit: 1111111111111111111111111111111111111111`
without quotes. YAML reads an all-digit plain scalar as a number, and the
implementation schema asks for a string matching `^[0-9a-f]{7,64}$`. So a
strict schema check refuses the value. Neither build of `validate` reported
it, for two reasons. No check reads the file. `spec.Find` stops at a folder
holding `specarch.yaml`, so `validate spec examples` never descends into
`spec/tests`. The case runs `extract go` alone, which takes `commit` as raw
text. When the Swift build is pointed at the file it accepts the value. Its
resolver tags the forty digits `!!int`, and `scalarValue` finds they fit
neither `Int64` nor `UInt64`. It returns them as a string, which matches the
pattern. The Go build reports it, since yaml.v3 reads an integer past
`uint64` as a float, a number. So the two builds printed different output
for the same input. A commit of seven digits was a number in both builds
already.

Expected: the two values quoted. Both builds report an all-digit unquoted
`commit` of any width as the schema type error at its line. The message is
"this is a number, but a string is expected here". A case shows it.

To repeat: run either build's `validate` on a copy of the file as it was. The Go build printed the type error at lines 40 and 322; `swift/.build/release/specarch validate` printed only the `implements` error of the copied file.

## BUG-040 — extract go: a registration's largest request is not read, so an upload loses its ceiling

- Reported: 2026-10-20, found by the extract leg of the dxlib round trip (item 1006)
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-040`

dxlib's `NewEndPoint` takes the request's largest content length as its
thirteenth argument, `requestMaxContentLength`, and refuses a request whose
declared Content-Length is above it. `specarch extract go` read every other
argument and never that one. So the vault's upload, registered with
1073741824, came out with no `limits.maxRequestBytes`. The regenerated
service streamed an upload of any size, since the generated `UploadStream`
was handed 0 for no limit. The dxlib dialect writes that limit as
`x-dxlib-max-content-length`, so the round trip lost it on the way in only.

Expected: an integer literal above 0 is the operation's
`limits.maxRequestBytes`. 0 is no limit and writes nothing. Any other
expression is a should question at `limits/maxRequestBytes`. `writeLimits`
in `internal/extract/golang_transport.go` does this, and the cases
extract-go-dxlib-envelope-stream and extract-go-dxlib-vault show the limit.

To repeat: run `specarch extract go` on `spec/tests/extract-go-dxlib-envelope-stream/testdata/service` as its `case.yaml` does, before the fix: `POST /attachments/upload` has no `limits`.

## BUG-034 — version: both builds name meta-model 0.2 for specifications though 0.3 is built

- Reported: 2026-10-20, found while accepting ADR-133 to ADR-139
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-034`

`specarch version` prints `specifications: meta-model 0.2, and 0.1 until 1.0` in both builds (`runVersion` in `cmd/specarch/main.go`, the `version` case in `swift/Sources/SpecArchKit/Command.swift`), and the case `spec/tests/version-prints-versions` expects that line. The validator reads meta-model 0.3 (`schema/specarch-design-0.3.schema.json`, `specarch: "0.3"` in SpecArch's own specification and the examples), and `specarch model` says `"metaModel":"0.3"`.

Expected: the line names 0.3 as the meta-model a specification is written
in. It names the older versions the validator still reads, in both builds
and the case.

To repeat: run `specarch version` with either build.

Fix: both builds build the two lines from their embedded schemas. They use
the specification schema's `specarch` enum and the implementation schema's
`specarchImplementation` value. The last version is current and earlier ones
are read until 1.0 with a warning. The Swift copy of the schemas is checked
against `schema/` by its own test. So one file sets the line for both
builds, and the case `version-prints-versions` pins it for both.

## BUG-041 — docs/roadmap.md: the meta-model 0.2 entries name the 0.3 schema files

- Reported: 2026-10-20, found while bringing the plain JavaScript screens level with meta-model 0.3
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-041`

`docs/roadmap.md` says what meta-model 0.2 was built with, and three places
there name the 0.3 schema files. The 0.6.0 release table row and the opening
line of section 5 say `schema/specarch-design-0.3.schema.json`. The fragment
schemas bullet in section 5's list of 0.2's work says
`schema/specarch-fragment-*-0.3.schema.json`. The move to meta-model 0.3
renamed every 0.2 schema reference to 0.3, and that also changed these,
which describe what 0.6.0 carried.

Expected: the three places name the 0.2 files, `schema/specarch-design-0.2.schema.json` and `schema/specarch-fragment-*-0.2.schema.json`. The 0.3 references elsewhere in `docs/` (`conventions.md`, `from-sources.md`, the generated documents' headers) describe the schema in use today and stay 0.3.

To repeat: `grep -n '0.3.schema' docs/roadmap.md`, and read the 0.6.0 row and section 5.

## BUG-042 — docs/roadmap.md: four statements do not match the code

- Reported: 2026-10-20, found in the roadmap audit, row by row against the code
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-042`

Four statements in `docs/roadmap.md` said less or more than the code does.
Section 1 said the Swift build has the `validate` and `version` verbs, but
it also has `model` (`swift/Sources/SpecArchKit/Command.swift`, ADR-138).
Section 5's diagram keywords rely on it. Section 1 said CI runs
`specarch validate spec examples` on every push, and
`.github/workflows/ci.yml` runs on a push to `main` and on a pull request.
Section 2 said CI runs `--check` on every document and code target the
examples use. The library lending example's `tests` target is left out, as
the CI step's comment says. It writes into the service's own tree, which the
example does not hold. Section 4 named ADR-155, ADR-156 and ADR-157 without
their status, though they are proposed, while every other proposed decision
in the roadmap says so.

Expected: the Swift build's three verbs, push to `main` and pull requests,
and the `tests` target named as left out of the regeneration gate. Also
"proposed" beside ADR-155 to ADR-157. Section 2 item 7 also says now what is
missing for a dead-letter item: what a person does with it. The operations
guide says only that it is kept apart.

To repeat: compare `docs/roadmap.md` sections 1, 2 and 4 with
`swift/Sources/SpecArchKit/Command.swift`. Compare them with the `on:` block
and the "Generated code and data are current" step of
`.github/workflows/ci.yml`. Also compare the `status:` of
`spec/design/decisions/ADR-155.yaml` to `ADR-157.yaml`.

## BUG-036 — generate ui (plain JavaScript): the screens use the design's field names on the wire whatever wireNames says

- Reported: 2026-10-20, found while writing forms and views for the plain JavaScript screens
- Closed: 2026-10-20, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-036`

`specarch-gen-ui` never reads `wireNames`, so the screens use the design's
names. A list reads `row.cardNumber`, a filter is sent as `cardNumber`, a
form sends `{ "fullName": ... }` and a view fills `data-field="fullName"`. A
specification whose `wireNames` is `snake_case` serves `card_number` and
`full_name`. So the screens show empty cells and send bodies the service
refuses, and nothing is reported. The Next.js generator maps every name
through `internal/wirename`.

Expected: every name the screens read or send is the wire name
`internal/wirename` gives. Until that is built, a specification with other
wire names is an error at the ui target saying so.

To repeat: in a copy of `spec/tests/generate-ui/project/specarch.yaml`, add
`wireNames: snake_case` to `info`. Rename the field `title` to `bookTitle`
(in the entity, its `required` and the page's columns). Then run
`specarch generate ui --unapproved`. `books-list.js` lists `"bookTitle"`
where the service sends `book_title`, and nothing is reported.

Fix: `specarch-gen-ui` maps every name its pages read or send through
`internal/wirename`, as other generators do, with the paginated-list idiom's
names too (ADR-062). Those are a list's columns, row key, path parameters,
`with`, `when`, reason and `filterable` filters. They are a view's places,
parts and conditions. They are a form's controls, sent fields, checks,
conditions, pickers, child rows, refusals and next page's parameters. A
query parameter keeps its own name, and a route's parameters theirs. The
case `generate-ui-wire-names` pins it.

## BUG-043 — document operations: a job tried again once reads "tried again up to 1 times"

- Reported: 2026-10-20, found while writing what a person does with an item a job keeps apart (ADR-166)
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-043`

The jobs table of the operations guide writes a job's retries as
`tried again up to N times`, from `retriesText` in
`internal/generate/operations.go`. It does so whatever N is, so
`retries: { limit: 1, then: ... }` reads "tried again up to 1 times".

Expected: "tried again up to 1 time" for a limit of 1, and "times" for any other.

To repeat: give a job `retries: { limit: 1, then: discard }` and run `specarch document operations`.

Fix: `retriesText` writes "time" when the limit is 1. The case `document-writes-operations` gives its job `countStock` a limit of 1 and pins it.

## BUG-038 — model: an operation's via and a role's through are not listed as references

- Reported: 2026-10-20, found while building the identity module
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-038`

`specarch model` lists every name a reference keyword gives as a reference
to the element it names (ADR-138). Its table of reference places
(`referencePlaces` in `internal/validate/model.go`, and the Swift build's)
has `callers` on an operation and command. It lacks `via` on an operation,
which names clients too. It also lacks a role's `through`, whose keys name
permissions and values name clients. So an editor reading the model draws no
link from a hop to the service its `via` names. It draws none from a
narrowed grant to its applications.

Expected: `paths/*/*/via` listed as references to clients, and `roles/*/through` keys as references to permissions and their items as references to clients, in both builds.

To repeat: run `specarch model spec/tests/validate-0-3-tokens-valid` and look at `references`: `/paths/~1invoices~1{invoiceId}/delete/via/0` (naming `middleware`) and `/roles/invoice-manager/through` (naming `invoices.delete` and `admin-web`) are absent.

Fix: the reference places table has `paths/*/*/via` and `roles/*/through/*`,
both naming clients. A key places table has `roles/*/through/*`, whose key
names a permission. A place's keyword is its last key not `*`. So all three
are listed with `via` or `through` as keyword, in both builds. A client or
permission of the identity module (`identity#/clients/<name>`) is a
reference into another specification and is left out, as `callers` leaves it
out. The case `model-lists-via-and-through` pins it.

## BUG-035 — document handover: a deployment with links and no infrastructure gets no links, ports or network diagram

- Reported: 2026-10-20, found while building the network diagram (ADR-137)
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-035`

ADR-137 says the handover document derives its network and ports paragraphs
from a deployment's `links` and `listens`. It does so whenever it has them,
and prints the infrastructure sentences after them. The handover writes them
only inside "What the hosts must provide". That section lists only
deployments with `infrastructure` (`internal/generate/handover.go`). So a
deployment with links and no `infrastructure` gets neither the paragraphs
nor its network diagram.

Expected: every deployment with links or listens has its links, ports and network diagram in the handover, with or without `infrastructure`.

To repeat: copy `examples/library-lending/spec`, delete the `infrastructure` block of the production deployment in `implementation/go/library-lending.go.specarch-implementation.yaml`, and run `specarch document handover --out out spec`. `out/handover.md` has no "allowed connections" sentence and no port 5671, where the example's own handover has both.

Fix: "What the hosts must provide" lists every deployment with
`infrastructure`, `links` or `listens` (`hostNeeds` in
`internal/generate/handover.go`). Each has its links, ports and network
diagram first and its infrastructure table when it has one. A deployment the
customer runs without `infrastructure` is still a `handover` error. The case
`document-handover-links-without-infrastructure` pins it.

## BUG-050 — generate ui (Next.js and SwiftUI): a query parameter's filter and the paginated-list idiom's names disagree with generate openapi under wireNames

- Reported: 2026-10-21, found while fixing BUG-036 for the plain JavaScript screens
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-050`

`specarch-gen-ui-typescript` and `specarch-gen-ui-swiftui` share
`internal/genscreens`. It maps the fields its pages read and send by
`info.wireNames`. In the standard dialect it disagrees with ADR-062 on two
names. A filter by a declared query parameter is sent under the field's wire
name. So a parameter `shelfName` is sent as `shelf_name`, while
`generate openapi` declares `shelfName`. The paginated-list idiom's names
are not mapped, so the screens ask for `pageSize` and read `totalItems`,
while `generate openapi` writes `page_size` and `total_items`. The service
ignores the filter and the paging, and nothing is reported.

Expected: a parameter keeps its own name, and the idiom's names go on the
wire by the rule. `generate openapi` and the plain JavaScript screens do the
same.

To repeat: give the ui target of `spec/tests/generate-ui-wire-names`
platform `web` on `nextjs-carbon` with a session. Run
`specarch generate ui --unapproved` and read `app/books/page.schema.ts`. The
filter's `query` is `"shelf_name"` and `wire.pageSize` is `"pageSize"`.

Fix: `ListNames` maps the idiom's names for any stack through
`internal/wirename`. It keeps the dxlib dialect's names as the idiom writes
them (ADR-164). A filter by a query parameter is sent under the parameter's
own name. The picker's page size and the Next.js server routes' paging read
the same names. The cases `generate-ui-typescript-wire-names` and
`generate-ui-swiftui-wire-names` pin it.

## BUG-044 — generate sql: a date-time field with generatedDefault currentTime gets the server's own text form on MariaDB

- Reported: 2026-10-21, found while writing the MariaDB scripts (ADR-167)
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-044`

On MariaDB the type-rendering idiom renders a date-time as `VARCHAR(35)`
holding UTC text with nine fractional digits,
`2006-01-02T15:04:05.000000000Z`. It is the one form whose byte order is
time order. Its `defaults` part names `CURRENT_TIMESTAMP` as `currentTime`.
So a date-time field with `generatedDefault: currentTime` becomes
`VARCHAR(35) DEFAULT CURRENT_TIMESTAMP`. MariaDB 11.4 fills it with
`2026-10-20 17:30:29`: no `T`, fraction or `Z`, in the server's time zone.
Such a value sorts apart from the values written in the idiom's form.

Expected: the default writes the idiom's form, for instance
`(DATE_FORMAT(UTC_TIMESTAMP(6), '%Y-%m-%dT%H:%i:%s.%f000Z'))`, as MariaDB
scripts write the audit instant. Or the idiom says why not and a reader is
warned.

To repeat: on MariaDB 11.4, `CREATE TABLE dt (id INT PRIMARY KEY, at VARCHAR(35) DEFAULT CURRENT_TIMESTAMP NOT NULL); INSERT INTO dt (id) VALUES (1); SELECT * FROM dt`.

Fix: the type-rendering idiom, version 1.4.1, names
`(DATE_FORMAT(UTC_TIMESTAMP(6), '%Y-%m-%dT%H:%i:%s.%f000Z'))` as
`currentTime` on MariaDB, with the reason. So `generate sql` writes that
default and the column fills `2026-10-20T21:07:05.301287000Z`, UTC whatever
the session's time zone. The case `generate-sql-generated-default-mariadb`
pins it, and a test of `internal/genscripts` keeps the scripts' audit
instant equal to the idiom's expression. Tried on MariaDB 11.4.4.

## BUG-051 — generate sql: a MariaDB snapshot of type-rendering 1.4.0 gets no migration to the new currentTime default

- Reported: 2026-10-21, found in the review of the BUG-044 fix
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-051`

The BUG-044 fix moved MariaDB's `currentTime` to
`(DATE_FORMAT(UTC_TIMESTAMP(6), '%Y-%m-%dT%H:%i:%s.%f000Z'))` in
type-rendering 1.4.1. The last migration's snapshot keeps a generated
default by its name. `diffField` in `internal/gensql/diff.go` compares
`generatedDefault` by that name. So a project whose snapshot was written at
1.4.0 got no migration and no problem on the next `generate sql`. The
snapshot was rewritten at 1.4.1. After that one run nothing on disk showed
that the column still filled `CURRENT_TIMESTAMP`.

Expected: the next expand migration sets the column's default to the new expression, or a problem at the field says it does not.

To repeat: take the project of `generate-sql-generated-default-mariadb` and
turn that case's expected `0001_expand.sql` and `snapshot.yaml` in its
output folder back to 1.4.0 (`DEFAULT CURRENT_TIMESTAMP`,
`typeRendering: 1.4.0`). Run `generate sql`: it wrote only `snapshot.yaml`.

Fix: when the snapshot is of a type-rendering version before 1.4.1 and the
dialect is MariaDB, each field still holding `generatedDefault: currentTime`
gets `ALTER TABLE ... ALTER COLUMN ... SET DEFAULT (DATE_FORMAT(...))`. It
goes in the next expand migration. A warning at the field, marked above the
statement, says rows written before keep the engine's own form, in the
session's time zone. A person writes a migration that converts them. The
case `generate-sql-generated-default-mariadb-upgrade` pins it; ADR-167 gives
the reason. Tried on MariaDB 11.4.4: a row inserted before the step kept
`2026-10-20 21:19:07`, one inserted after it filled
`2026-10-20T21:19:08.005756000Z`.

## BUG-046 — derive: a client named in callers by reference to the identity module gets no signature, version or deputy case

- Reported: 2026-10-21, found while building the through cases across the identity module (ADR-171)
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-046`

`callerCases` in `internal/validate/clients.go` (and its Swift twin)
resolves each client in `callers` with `d.client(name)`. It looks only at
the module's own clients. So a reference such as
`identity#/clients/reporting` gives nil and the client is skipped. Three
cases are then never derived for it, although the identity module in the
same run holds the client. They are "refused with a bad signature from
<client>" when its proof is `signedRequest`, the version case at the edge
and the deputy case. That is for a service's own token, since `hasService`
looks at the module's clients and `via` references, not `callers`.

Expected: a client named in `callers` by reference resolves through the
identity module in the same run, as the roles' `through` does since ADR-171.
It gets the same cases as the module's own client. Checked alone, the module
keeps a test of such a case as waiting.

To repeat: give an estate whose core names `identity#/clients/<name>` in an
operation's `callers`, with no `via` in the core. The identity module's
client is a service with `proof: { kind: signedRequest }`. `specarch derive`
on the estate lists no bad-signature and no service's-own-token case for
that operation. The same client declared in the core gets both.

Fix: `callerCases` resolves each entry of `callers` through the identity
module in the same run when it is a reference,
`<dependency>#/clients/<name>`. Such a client gets the bad-signature case
and the version case at the edge. When the identity module says it is a
service, `hasService` holds and the deputy's cases follow. Checked alone,
the module keeps a test of those cases as waiting for the identity module.
Both builds; ADR-171 says it. The cases `derive-caller-estate`,
`validate-caller-identity-cases` and `validate-caller-identity-case-waits`
give the core a list operation. Its `callers` names
`identity#/clients/reporting`, a service that signs each request and has an
admitted version range.

## BUG-047 — derive: the token cases put "a" before the token's name with no article check

- Reported: 2026-10-21, found while recording the derive-caller-estate golden
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-047`

`tokenCases` in `internal/validate/tokens.go` and `Tokens.swift` build the
given text as `"a " + name + " token ..."`. So a token named `access` reads
"a access token minted for another service, whose aud does not name this
one". The same pattern is used in the other token cases of both builds.

Expected: "an" before a name that starts with a vowel sound, in both builds, the same text from each.

To repeat: run `specarch derive` on `spec/tests/derive-caller-estate` as its `case.yaml` does. The golden `expected/core/tests/delete-invoice-refused-with-a-token-for-another-audience/test.yaml`, and the same test in `validate-caller-identity-cases` and `validate-caller-identity-case-waits`, record this until the fix; those three goldens move with it.

Fix: both builds' token cases put `indefinite(name)` before the token's
name. That is "an" before a vowel, "a" before a consonant and before a "u"
said as "you" ("a user token"). The three goldens now say "an access token
minted for another service".

## BUG-052 — approve: changes, releases and html documents are never current, so approve refuses them right after document writes them

- Reported: 2026-10-21, found while approving a specification with change records and an html site
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-052`

`approve` in `cmd/specarch/approve.go` made each compared document with
`l.state()` alone. `runDocument` in `cmd/specarch/document.go` also sets the
records' path, the problem marks and the html target's site parts. The
changes and releases documents link the records, and the site shows
problems, diagrams and screens. So each differed from what `document` had
just written. approve refused with "differs from what the specification says
now" however often `document` ran.

Expected: a document that `specarch document` has just written is current for `approve`.

To repeat: in `examples/library-lending`, run `specarch document changes spec`, then `specarch approve --by librarian -- spec`. It printed that `docs/changes.md`, `docs/releases.md` and `site/index.html` differ, and exited 1.

Fix: `loaded.documentInputs` in `cmd/specarch/document.go` gathers the
implementation files and state a document is made with. Both `document` and
`approve` use it, so they cannot drift apart. The Swift build has no approve
verb. The case `approve-after-document-records-and-site` approves changes,
releases and html documents `document` wrote. The design of `approve` says
each document is made as `document` makes it.

## BUG-053 — docs/roadmap.md: caller context lists BUG-046 as left to build after its fix

- Reported: 2026-10-21, found while writing the 0.7.3 row of the release table
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-053`

Section 5's caller context entry ends "Left to build: ... and BUG-046, the
cases of a client named in `callers` by reference to the identity module".
But the commit that fixed BUG-046 derives those cases, and BUG-046 is in
this file.

Expected: the entry says such a client gets the same cases as the module's
own (ADR-171). Its "Left to build" names only the `Txn-Token` header in the
swift, javascript and dart readers. It also names `through` on a pattern row
of the permission table.

To repeat: `grep -n 'BUG-046' docs/roadmap.md`.

## BUG-033 — validate: the two builds kebab-case an operationId with a run of capitals differently in the test names they suggest

- Reported: 2026-10-20, found while writing the stream fixture of item 0979
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-033`

For an operation `uploadJSON` with no golden test, the Go build's
`test_golden_missing` suggests `upload-j-s-o-n-succeeds`. The Swift build's
suggests `upload-json-succeeds`, and the `test_red_missing` suggestion
differs the same way. The conformance suite requires both builds to print
the same output, so a fixture with such a name cannot have one golden.
`kebab` in `internal/validate` splits before every capital, and its Swift
twin keeps a run of capitals as one word.

Expected: one rule in both builds. `docs/conventions.md` says a test is
named kebab-case after its subject. The derive command's design says a run
of other characters is one hyphen and nothing of a run of capitals. So the
design decides which is right and the other build follows.

To repeat: validate a specification with `operationId: uploadJSON` and no tests with both builds and compare the `test_golden_missing` lines.

Fix: the Go build's `kebab` in `internal/validate/derive.go` follows the
Swift build's rule. A capital starts a word after a small letter or digit.
In a run of capitals only the last starts one, when a small letter follows
it. `uploadJSON` now gives `upload-json-succeeds` in both builds. The design
of `derive` writes the rule down. The case `validate-test-name-capital-run`
holds `uploadJSON` and `listJSONUploads` with no tests.

## BUG-048 — model (Swift): a hexadecimal integer in the document is printed as text

- Reported: 2026-10-21, found while comparing the two builds' `specarch model` on every specification in `spec/tests` and `examples`
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-048`

YAML 1.2's core schema reads `0x1` as the integer 1. The Go build's `specarch model` prints it so in `document`; the Swift build prints the string `"0x1"`. The two builds print different bytes for the same specification, which the conformance suite does not see because no model case holds a hexadecimal number.

Expected: both builds print `1`, as YAML 1.2 reads it, or the same text from each with the reason written next to the choice.

To repeat: run `specarch model spec/tests/validate-theme` with each build and compare `/tokens/color/hexInt/$value/components/0`.

Fix: the Swift build reads a plain integer as yaml.v3 does (`parseInteger`
and `parseUnsigned` in `swift/Sources/SpecArchKit/Source.swift`). It drops
underscores, takes an optional sign, then `0x`, `0o` or `0b` in either case
or a bare leading `0` for the base. So `0x1` is 1 in both builds and `017`
is 15. The integer pattern also takes the capital prefixes, as yaml.v3 does.
ADR-174 says why both builds follow yaml.v3 rather than the core schema's
decimal reading of `017`. The case `model-integer-forms` prints hexadecimal,
octal and binary integers from both builds.

## BUG-031 — extract go: the "wrote ... questions" line leaves out the questions the handler walk asks

- Reported: 2026-10-19, found while landing the handler work (ADR-144) on the dxlib handler shapes fixture
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-031`

`specarch extract go` says
`wrote N operations on M paths, P permissions, R problems and K questions`
from `write()` in `internal/extract/golang.go` before the handler walk runs.
The walk then asks its findings against each operation (`findings()` in
`internal/extract/golang_findings.go`) as their own questions. Neither that
line nor the `handlers: followed ...` line counts them. On
`spec/tests/extract-go-dxlib-handler-shapes` the line says 49 questions and
`spec/design/questions.yaml` holds 53, Q-50 to Q-53 being findings. On
`spec/tests/extract-go-handlers` it says 29 and the file holds 40.

Expected: the count printed is the number of questions written, the handler findings included, or the `handlers:` line says how many findings it asked.

To repeat: run `specarch extract go` on either fixture as its `case.yaml` does and count the `Q-` entries in `spec/design/questions.yaml`.

Fix: the `handlers:` line of `extract go` ends its count with the handler
walk's questions,
`and asked N questions on what they do, not counted in the questions written above`.
They are numbered while `readHandlers` in
`internal/extract/golang_handlers.go` runs: its findings, faults and
transaction-token questions. On `extract-go-dxlib-handler-shapes` it says 4
beside the 49, and on `extract-go-handlers` 11 beside the 29, matching the
53 and 40 in `questions.yaml`. The 18 goldens that print the line record the
count; the design of `extract` says it.

## BUG-030 — derive: a question that blocks one method of a path holds up the drafts of every method of that path

- Reported: 2026-10-19, found while reviewing the handler records' golden
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-030`

A question's `blocks` may name an operation by pointer,
`#/paths/~1parcels/post`. `specarch derive` then holds up the draft tests of
every operation on that path, `GET /parcels` as well as `POST /parcels`. The
"not derived" line of each names the other's questions. `Block.Element()` in
`internal/spec/spec.go` keeps the first two tokens of the pointer,
`/paths/~1parcels`. `blockedBy` in `internal/validate/drafts.go` compares it
with the operation's pointer by prefix. So a block on one method matches
every method of the path.

Expected: a block on `#/paths/~1parcels/post` holds up the drafts of
`POST /parcels` alone. `GET /parcels` is held up only by the questions that
block it, or the path or stage as a whole.

To repeat: run `specarch extract go` on
`spec/tests/extract-go-handlers/testdata/service` as its `case.yaml` does.
The line for `listParcels` (`GET /parcels`) names the questions on
`POST /parcels`'s body widths and `storeParcel`'s dropped result and missing
transaction. The line for `storeParcel` names `listParcels`'s. The case's
golden records this until the fix.

Fix: a block holds up the subject `Block.Holds` names
(`internal/spec/spec.go`, and `holds` in the Swift build's `Spec.swift`).
That is its element, or for a pointer into an operation, the path and
method. `blockedBy` in `internal/validate/drafts.go` and `heldUp` in
`Tests.swift` compare with it. So a block on `#/paths/~1parcels/post` holds
up `POST /parcels` alone, and a block on the path every method. The case
`validate-question-holds-one-method` shows a 0.3 specification's GET
reported missing its tests (an error) while its POST is held up (a warning),
in both builds. The "not derived" lines of 20 extract and merge goldens name
only each operation's questions: `listParcels` Q-12 and Q-13 and
`storeParcel` its own six.

## BUG-045 — extract javascript: a use() on the application before a mount does not reach the mounted router's routes

- Reported: 2026-10-21, found while adding a mounted gate to extract-javascript-caller-checks
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-045`

Express runs the middleware an earlier `app.use(mw)` adds for every request
after it, the routes of a router mounted later with
`app.use('/admin', admin)` included. The reader adds only the middleware of
an earlier `use` on the registering router
(`spec/design/commands/extract.yaml`: "of an earlier `use` on the same
router"). So a permission check or gate added by `use` on the application or
a router above the mount is not read for the mounted routes.

Expected: an earlier `use` without a path, on the router a mount is made on,
is part of that mount's chain. It is cited where made, for every route under
the mount.

To repeat: run `specarch extract javascript` on `spec/tests/extract-javascript-caller-checks` as its `case.yaml` does. `app.use(requireAudience(...))` at `server/src/app.ts:9` guards 5 operations, and `POST /admin/invoices/{invoiceId}/restore`, whose router is mounted at line 16, is not among them. The case's golden records this until the fix.

Fix: `mountsOfRouter` in `internal/extract/javascript_routes.go` adds to
each mount's chain the middleware of every earlier `use` without a path on
the mounting router, in its file. It is cited at that `use`, before the
mount's own middleware. `earlierUses` is shared with the route's own earlier
uses. In `extract-javascript-caller-checks`, `requireAudience` from
`app.use` at `server/src/app.ts:9` guards 6 operations.
`POST /admin/invoices/{invoiceId}/restore` is among them. Its cite says
requireAudience and requireClient gate it. The design of `extract` says it.

## BUG-049 — document: a problem in an implementation file is never marked at the entry a document shows

- Reported: 2026-10-21, found while fixing BUG-035
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-049`

A document marks each problem by a Problem paragraph at its pointer's
element (ADR-065). But a `Mark`'s pointer leads only into the merged
specification and is empty for a problem in an implementation file
(`internal/generate/problems.go`). The handover, deployment guide and
technical specification show implementation files' deployments. Yet a
problem at one of them is counted under the summary and never marked at the
deployment. The handover of a customer-run deployment without
`infrastructure` says of its `handover` error "None of them is in what this
document covers". The error is at the deployment its "What the hosts must
provide" section describes.

Expected: a problem in an implementation file is marked at the file's entry
a document shows. The notice counts it as concerning the document.

To repeat: in a copy of
`spec/tests/document-handover-links-without-infrastructure`, run
`specarch document handover --out docs project`. `docs/handover.md` has the
notice "None of them is in what this document covers" and no Problem
paragraph at "Shop in Go: production".

Fix: a `Mark` of a problem in an implementation file keeps the file's path
and the pointer into it (`Implementation`, `InFile` in
`internal/generate/problems.go`). `loaded.marks` in
`cmd/specarch/document.go` sets them. Every document finds its
implementation files' elements by that file and pointer too (`newDoc`). So
the mark stands at the file's deepest shown entry and the notice counts it.
The handover marks a deployment under "What the hosts must provide". The
technical specification and deployment guide already passed their
deployments to the marking and now find them. Its problem line keeps the
empty pointer it printed before. The cases
`document-deployment-marks-implementation-problem` and
`document-techspec-marks-implementation-problem` use the project of
`document-handover-links-without-infrastructure`, whose handover now has the
Problem paragraph at "Shop in Go: production".

## BUG-054 — model (Swift): a float written with underscores is printed as text

- Reported: 2026-10-21, found while fixing BUG-048
- Closed: 2026-10-21, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-054`

yaml.v3 drops the underscores of a plain scalar that starts with a digit or
sign before reading a number. So `0_8` is 8 and `1_0.5` is 10.5 in the Go
build's `specarch model`. The Swift build matched its float pattern on the
text as written and printed the strings `"0_8"` and `"1_0.5"`. The two
builds print different bytes for the same specification, and no model case
held such a float.

Expected: both builds print 8 and 10.5, as yaml.v3 reads them.

To repeat: run `specarch model` with each build on a specification whose theme holds `$value: [0_8, 1_0.5]` and compare the two values.

Fix: the Swift build reads a plain float as yaml.v3 does (`isFloat` and the
`!!float` case of `scalarValue` in
`swift/Sources/SpecArchKit/Source.swift`). A scalar starting with a digit or
sign is matched with underscores dropped. One starting with a dot keeps Go's
ParseFloat reading, an underscore only between two digits, so `.5_0` is 0.5
and `._5` stays text. The value is read with the underscores dropped.
ADR-175 says why both builds follow yaml.v3 rather than the core schema,
which has no underscores in a float. The case `model-float-underscores`
prints these forms from both builds.

## BUG-055 — model and validate (Swift): a scalar under an explicit tag, a sign after 0b or 0o, and some timestamps are read unlike yaml.v3

- Reported: 2026-10-22, found while fixing BUG-054
- Closed: 2026-10-22, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-055`

The Swift build resolved a scalar by its own patterns, where the Go build
reads it through yaml.v3. So the two printed different bytes for the same
specification. A table of every scalar form yaml.v3 tells apart, run through
both builds' `model`, showed 35 values and 7 problems that differ. All come
from that one cause:

- `!!str 1`, `!!str 0x1F`, `!!str true`, `!!str ~` and
  `!<tag:yaml.org,2002:str> 5` were numbers, bools and nulls. The Swift
  build read a local tag such as `!custom 1` by its text;
- `!!bool` took any spelling, `yes`, `on`, `tRue`, `abc`, as false or true, where yaml.v3 takes only the core schema's six and leaves the rest text;
- `!!int _1` was 1 and `!!float 017` was 17 (yaml.v3: octal, 15).
  `!!float 0b101` and `!!float 0o17` were text (5 and 15). `!!float 0x1p3`
  was 8 (text), and `!!float 18446744073709551615` a number (text);
- `0b+1`, `0b-1` and `0o+7` were text, where yaml.v3 reads 1, -1 and 7;
- `2001-12-14T21:59:43` with no zone, `2001-12-14 21:59:43Z`, `2001-13-01`, `2001-02-30` and `!!str 2001-12-14` were reported as unquoted dates, where yaml.v3 reads them as text;
- a worked example of a double field read its number with `Double(text)`, so `017` was 17 and `1_000.5`, `!!float 0b101` and `.inf` were refused.

Expected: both builds read every scalar as yaml.v3 does and print the same bytes.

To repeat: run `specarch model project` with each build in `spec/tests/model-scalar-forms`, and `specarch validate .` in `spec/tests/validate-example-double-forms`, and compare.

Fix: the Swift build reads a scalar in one place, a port of yaml.v3
(`resolveScalar`, `resolveTag`, `isTimestamp` and `scalarValue` in
`swift/Sources/SpecArchKit/Source.swift`). The tag is as yaml.v3's parser
sets it and the text resolved as its resolve does. That is Go's ParseInt,
ParseUint and ParseFloat rules, and time.Parse of its four timestamp
layouts. A value under an explicit tag is taken only where the text fits
that tag. The Yams parser is given a resolver that leaves an untagged scalar
marked untagged, so its YAML 1.1 resolver never replaces the tag written. A
double example reads its number through the same port (`decodeFloat`).
ADR-176 says why; the cases `model-scalar-forms` (the table) and
`validate-example-double-forms` hold both builds to the same bytes in the
conformance suite.

## BUG-056 — validate and model: a YAML syntax error is worded by each build's parser, and some texts are read by one build and refused by the other

- Reported: 2026-10-22, found while fixing BUG-055
- Closed: 2026-10-22, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-056`

The problem line of a yaml_syntax error passed the parser's message through.
The builds use different parsers (yaml.v3, and libyaml through Yams), so the
same broken file printed different bytes:

- `enum: [!!null]` was "the [ that starts on this line is not closed" in Go
  and "did not find expected whitespace or line break" in Swift. Both were
  at the same line and column; `[a, !!str]` the same;
- The Swift build printed an alias with no anchor, a control character and
  an unknown parser error as Yams describes them. It put the offending line
  and a caret inside the problem line;
- the Swift build decoded a file with bytes that are not UTF-8 with replacement characters and reported nothing, where the Go build reports yaml_syntax;
- The Go build read `[!!str, a]` as the value a under the tag `!!str,`. The
  Swift build read it as an empty value and a, which the schema refused;
- `enums: {a: b, ? c ? d}`, `[a?b]` and `[?b]` were refused or read as a mapping by the Go build and read as plain values by the Swift build;
- an unclosed `[` or `{` on line 1 of a file was reported at line 2 in both builds.

Expected: both builds print the same bytes for a broken file. The error is
in the validator's own words with what to do, and the parser's message is
still shown.

To repeat: run `specarch validate .` with each build in `spec/tests/validate-yaml-syntax-classes`, `validate-yaml-not-utf8`, `validate-yaml-tag-in-flow` and `validate-yaml-question-in-flow`, and compare.

Fix: a table the same in both builds (`internal/source/syntax.go`,
`swift/Sources/SpecArchKit/Syntax.swift`, held equal by
`TestSwiftSyntaxTablesMatch`) gives every parser message a class and each
class a sentence. The parser's message is the problem's detail, printed on
standard error as
`<file>:<line>:<column>: yaml parser (<parser>): <message>`. Both builds
read each flow collection's text for two things. One is a tag that runs into
`,` `[` `]` `{` or `}`. The other is a `?` that is not a key's. They refuse
them as yaml_syntax at the collection's first line, after a parse or to
classify a refusal. The Swift build reads a byte that is not UTF-8 as
U+FFFE, which libyaml refuses. It reads a collection's flow style from the
text, since Yams keeps the style of a collection's end event. A flow
collection on line 1 is reported at line 1. ADR-177 says why. The four cases
hold both builds to the same bytes. `validate-yaml-syntax-entries` now says
"a value is missing" where it printed "did not find expected node content".

## BUG-057 — validate: list_of, limits and separation of duties read an integer written in another base or with underscores unlike the schema check

- Reported: 2026-10-22, found by a project that uses SpecArch, against 0.7.4
- Closed: 2026-10-22, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-057`

The schema check reads `0x64`, `0o144`, `0b1100100`, `1_00` and `0144` as
the integer 100 (ADR-174 to ADR-176). But later checks read the text again
with their own decimal conversion:

- `pageSize: { default: 20, maximum: 0x64 }` (or `0o144`, `0b1100100`, `1_00`) gave "list_of: the default page of 20 is above the maximum of 0"; `0144` was read as 144, not 100;
- A rate's `burst` in any of these forms was read as 0, "below the requests
  the rate allows". A `requests` so written was 0, so a burst below it was
  not reported;
- a separation-of-duties `cardinality` so written was skipped, so a cardinality above the number of permissions was not reported;
- The int64 bounds of unsafe_integer, a decimal's scale in expressions and a
  handler record's lines were read the same way in Go. Swift used `Int(...)`
  or `Decimal(string:)`, and its idiom rows read a field's maxLength and
  precision from text.

Expected: every check reads an integer as the schema check does.

To repeat: in a copy of `examples/library-lending/spec`, write `maximum: 0x64` in `design/paths/paths.yaml` line 15 and run `specarch validate`.

Fix: one reader per build, `source.Int` in Go and `intValue` in Swift, gives
a design's integer by its YAML tag. The schema check and model read it the
same way. Every check that compares or counts an integer reads it there. A
value that is no integer is left to the schema check instead of being read
as 0. ADR-178 says why. `validate-integer-forms` holds both builds to the
same bytes. `TestIntegerForms` holds every reader over the library lending
example to the decimal value's result.

## BUG-058 — validate and document: a derived case name keeps an integer as written, so tests that cover it by its value stop matching

- Reported: 2026-10-22, found by a project that uses SpecArch, against 0.7.4
- Closed: 2026-10-22, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-058`

With `maxLength: 2_00` on a query parameter the derived cases were "q longer
than 2_00 characters" and "q of 2_00 characters". So tests covering "q
longer than 200 characters" and "q of 200 characters" were reported as
test_case errors. The same held for minimum, maximum, minItems, maxItems,
page size maximum, maxRequestBytes, rate requests and a child row maximum.
The technical specification, manual and site printed the written text.

Expected: a case name and a document say the integer's value in decimal.

To repeat: in a copy of `examples/library-lending/spec`, write `maxLength: 2_00` in `design/paths/paths.yaml` line 12 and run `specarch validate`.

Fix: both builds' derived cases, and the documents, say the integer through
`source.IntText` (Go) and `intText` (Swift), its decimal value. A float
keeps its written text (ADR-178).

## BUG-059 — validate: a deployment's clients, which hold each client's client_id, are refused as a key of the specification

- Reported: 2026-10-24, found while adding the sign-in flow, against 0.7.5
- Closed: 2026-10-24, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-059`

An implementation file whose deployment gave
`clients: { desk-web: { clientId: desk-web-test } }`, as the schema and
ADR-106 describe, was refused in both builds. The error was
`design_key: clients belongs to the specification, not to one implementation`.
So no deployment could give a client's client_id.

Expected: `deployments.<environment>.clients` is read as the schema says; `clients` elsewhere in an implementation file is still a design key.

To repeat: add `deployments: { test: { description: Test., clients: { admin-web: { clientId: x } } } }` to an implementation file of a specification with a client admin-web and run `specarch validate`.

Fix: the boundary check of both builds passes `clients` directly under a deployment (ADR-106); spec/tests/generate-ui-typescript-sign-in-oidc gives one.

## BUG-060 — validate: a flow step with no event gives a second error with an empty message at 1:1

- Reported: 2026-10-24, found while adding content pages, against 0.7.5
- Closed: 2026-10-24, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-060`

A flow step with no `event` was reported twice. One report was
`schema: event is missing; add it here` at the step, as expected. The other
was
`specarch.yaml:1:1: error: /flows/<flow>/steps/<n>/event: flow: page <page> , so it does not raise `
with nothing after "raise". It pointed at the first line of the file, which
the step does not own. The flow check (`checkFlows`,
`internal/validate/ui.go` and `swift/Sources/SpecArchKit/UI.swift`) looked
the event up with no guard for a missing one. A diagnostic on a missing node
is placed at line 1. The same function had two more. A step with no `page`
gave ` is not a page of the specification` at 1:1 beside `page is missing`.
A step with `event: action` and no `action` gave
`has no action labelled , so it does not raise the action ` beside
`action is missing`. A misspelt event was already dropped as an echo of the
schema error at the same pointer. A missing key is reported at the step, so
nothing dropped these.

Expected: the schema error alone, at the step, in both builds.

To repeat: in a copy of `spec/tests/validate-flows/specarch.yaml`, take `event: submitted` off the first step of `register-a-member` and run `specarch validate`.

Fix: `checkFlows` in both builds skips the lookups of a step with no `page`
or `event`, or with `event: action` and no `action`. The schema reports
each. Case `validate-flow-step-missing-key` holds all three to the one
schema error each, at the step.

## BUG-061 — generate ui: server/settings.ts writes empty paging names when the specification has no listOf

- Reported: 2026-10-24, found in a module whose pages read another module's list, against 0.7.5
- Closed: 2026-10-25, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-061`

With `settings.server` in the ui target and no `listOf` anywhere,
specarch-gen-ui-typescript wrote `server/settings.ts` with
`wire: { page: "", pageSize: "", items: "", totalItems: "", totalPages: "" }`.
That is `internal/genuits/server.go`, the `wire` member, from `ListNames` in
`internal/genscreens/lists.go`. `tests/server.test.ts` built its paging
query from those names. The names come from the paginated-list idiom, which
`specarch generate` hands a plug-in only when the specification uses
`listOf` (`reads: [listOf]`). So a specification that lists nothing itself
gave the plug-in no idiom. The generator wrote the names empty and said
nothing. This shows in the golden
`spec/tests/generate-ui-typescript-estate-picker`, whose derived test only
failed. A specification with `settings.server.pages` and no `listOf` had a
route page by empty names. Its own `tests/server.test.ts` failed on the page
test, since the three envelope members collided on one empty key.

Expected: the names on the wire, as the idiom gives them and the wire-name rule maps them, in every `server/settings.ts`; nothing empty.

To repeat: in a copy of `spec/tests/generate-ui-typescript-paged-whole/project`, run `specarch generate ui --unapproved project` and read `web/server/settings.ts`.

Fix: `specarch generate` hands the ui target's plug-ins the paginated-list
idiom whether or not the design has a `listOf`. That is
`validate.IdiomUsesWith` and `pluginIdioms` in `cmd/specarch/generate.go`,
for implementation files and dependencies alike. The file's exclusion or
override still applies. The other writers of these names, the list page and
the picker in `internal/genscreens` and `internal/genui`, already refused
when they were missing and are unchanged. The case
`generate-ui-typescript-paged-whole` gives a specification with no `listOf`
and a server-paged route, and its generated test passes under node.


## BUG-062 — generate: a reference inside another module's element resolves through this specification's dependency names

- Reported: 2026-10-24, against 0.7.5. One module's schema typed another
  module's field. That schema types its own field by a third module.
- Closed: 2026-10-25, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-062`

`internal/xref` imported another module's schema, entity or enum and then
what that element names. But it looked a reference such as
`streets#/schemas/Street` inside the copy up among this specification's
dependency keys. The plug-in request carried only the modules this
specification names. Loans typed a field by
`customer-registry#/schemas/Address`, and the Address typed its street
through its dependency `streets` on `places`. `specarch generate openapi` on
loans exited 0 and wrote `$ref: '#/components/schemas/Street'`, a component
the document lacks, with no diagnostic. The same happened when `places` was
not in the run. Had loans named another module `streets`, the registry's
reference would have resolved into that module.

Expected: the reference means what the registry's own dependency says, and a module the run does not give is an error at the entry.

To repeat: in a copy of `spec/tests/generate-openapi-estate-reference-chain`, built before this fix, run `specarch generate openapi --unapproved --estate project/specarch-estate.yaml project/loans` and read the street in `project/openapi/openapi.yaml`.

Fix: ADR-185. Each dependency in the plug-in request carries its own
dependencies with the specification and version each names. The request
carries `modules`, the specifications of the run the dependencies reach, by
`info.name`. `internal/xref` resolves a reference inside a copy through the
dependencies of the module it came from. It reports a module the run does
not give as `reference` at the entry, naming the module chain. Cases
`generate-openapi-estate-reference-chain`, `-declared` and `-refused`, and
`generate-sql-estate-reference-chain`.

## BUG-063 — validate: a flow step with no event is also told its action is missing

- Reported: 2026-10-25, a side finding of an earlier item, against 0.7.5
- Closed: 2026-10-25, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-063`

A flow step with a page alone, `{ page: members-list }`, was reported twice by the schema at the step: `action is missing; add it here` beside `event is missing; add it here`. Only the second was true. The `flowStep` rule in `schema/specarch-design-0.3.schema.json` required `action` when its `if` held, and that `if` read only `properties.event.const: action`, which holds when `event` is absent.

Expected: `event is missing` alone, in both builds and in an editor that loads the schema.

To repeat: in a copy of `spec/tests/validate-flow-step-missing-key/specarch.yaml`, built before this fix, run `specarch validate .` and read the errors at `/flows/missing-keys/steps/3`.

Fix: the `if` also requires `event`, so `action` is required only of a step
whose event is `action`. The `else`, which refuses `action` beside another
event, holds only when `event` is there. So a step with no event and an
action is not told its action is not allowed either. No file is accepted or
refused that was not before, since `event` is required anyway.
`TestFlowStepAcceptsWhatItDid`
(`internal/validate/flow_step_schema_test.go`) checks the rule against the
old one for every combination of page, event, action and an `x-` key. The
fragment schema and the Swift embed follow; case
`validate-flow-step-missing-key` gives the bare step.

## BUG-064 — validate: the two builds read date() of an instant written with an offset other than Z on different days

- Reported: 2026-10-26, found while designing the state machines' time zone (ADR-193), against 1.2.0
- Closed: 2026-10-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-064`

`date()` of an instant in an expression is evaluated over an algorithm's
worked examples and a test's records. The Go build (`internal/expr/eval.go`)
took the date at the instant's written offset. The Swift build
(`swift/Sources/SpecArchKit/ExprEval.swift`) took it in UTC. So
`date(timestamp("2026-10-27T03:00:00+07:00"))` gave the 27th in one and the
26th in the other. That breaks the rule that both builds print the same
output. The Go build also printed such an instant with the offset it was
written with, where the Swift build printed it in `Z`. No file in the
repository held such a value.

Expected: one date in both builds, the one the specification means. That is
the instant's date in the specification's `timeZone`. Without one it is UTC,
which is then said at the call.

To repeat: in a pre-fix copy of `spec/tests/validate-time-zone-missing`, run
`specarch validate .` with the Go and Swift builds. Compare the lines at
`/algorithms/calendarDay`.

Fix: ADR-193's rule for `date()`, built. The design has the root key
`timeZone`, a name of the IANA Time Zone Database spelled as the database
spells it. That is `schema/specarch-design-1.0.schema.json`, `rootOnly` in
both builds. The rule `time_zone` makes a name the database lacks an error
at the key. A `date()` of an instant in a specification with none is a
warning at the call, since a 1.0 file may hold it. Both evaluators take the
zone and give the instant's date in it. The Go build keeps every instant in
UTC, so both print `2026-10-26T20:00:00Z` for one instant however it was
written. A name is read the same on every host. Its form is checked first.
Both builds refuse a name a host's database folder holds in another
spelling. They also refuse one a platform library knows beyond the database
(`PST`, `GMT+7`). The cases are `validate-time-zone`,
`validate-time-zone-missing` and `validate-time-zone-unknown`. The library
lending example declares `timeZone: UTC`, the zone for an example that names
no place, and keeps every reading it had.

## BUG-065 — decide: the line for a blocked decision suggests origin decided, which validate refuses

- Reported: 2026-10-29 by a user of 1.3.0
- Closed: 2026-10-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-065`

A must question whose `blocks` names a decision, `#/decisions/ADR-001`, was answered with `specarch decide`. It wrote ADR-002 and printed `mark it with origin: decided and decidedIn: ADR-002` for ADR-001, and the record's consequences said the same. Doing so made `specarch validate` fail with `origin_decision`: a decision is not decided by another decision.

Expected: decide's line for a blocked decision names a link validate accepts.

To repeat: in a copy of `spec/tests/decide-blocks-decision/project`, built before this fix, run `specarch decide Q-1 --by owner --answer "PostgreSQL holds the loans." --source owner-answer project`, follow the line it prints, and run `specarch validate project`.

Fix: ADR-208. decide writes `restsOn` with each blocked decision in the new
record. It prints that the blocked decision keeps its own origin. When the
answer replaces the decision, it prints that the new record supersedes it.
The consequences say the record rests on it. On a meta-model before 1.0,
which has no `restsOn`, it writes none and says to add it after
`specarch upgrade`. validate's rule is unchanged. Cases
`decide-blocks-decision`, `decide-blocks-decision-earlier` and
`validate-decision-rests-on-blocked`.

## BUG-066 — idioms: `--` before a folder is refused as an option

- Reported: 2026-11-01, found while building `specarch mcp` (ADR-214), against 1.4.0
- Closed: 2026-11-01, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-066`

`specarch idioms -- <folder>` exited 2 with
`specarch idioms has no option --`.
`specarch idioms diff -- <idiom> <folder>` exited with
`-- is not an idiom SpecArch ships`. Yet every command's conventions say
that the arguments after `--` are paths, even when they start with `-`.
Those are `specarch help conventions`, the agent guide and
`capabilities --json`. Every other command that takes a path took `--`.

Expected: `--` ends the options of both commands, and a folder after it is read as a folder.

To repeat: built before this fix, run `specarch idioms -- examples/library-lending` from the repository root.

Fix: both commands read their arguments through one function,
`pathsAfterDash` (`cmd/specarch/idioms.go`). It takes every argument after
`--` as given. It refuses one before it that starts with `-`, naming `--` as
the way to give such a path.

## BUG-067 — capabilities --json: document's target is a $ref no program can resolve

- Reported: 2026-11-01, found while building `specarch mcp` (ADR-214), against 1.4.0
- Closed: 2026-11-01, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-067`

The `document` tool of `specarch capabilities --json` gave its `target`
input the schema `{"$ref": "#/enums/DocumentTarget", "description": ""}`.
The reference, copied from the command's definition, points into SpecArch's
own specification, which the listing does not hold. So a client checking
inputs against the schema, as an MCP client does, could not resolve it, and
the input had no description.

Expected: every inputSchema of the listing stands alone, an enum's values written in it, and every input described.

To repeat: built before this fix, run `specarch capabilities --json` and read `tools[name=document].inputSchema.properties.target`.

Fix: the program embeds `spec/design/enums` beside the command definitions.
Reading them gives a schema that refers to a design enum that enum's type
and values in place of the reference (`internal/capability/command.go`). A
reference to an enum the folder lacks fails the read, so the tests fail. The
target argument of `spec/design/commands/document.yaml` has its description.
`TestMCPToolsAreTheListing` fails on any `$ref` left in a tool's schema.

## BUG-068 — conformance record run drops the expected hand-written document of five document cases

- Reported: 2026-11-03, found while recording the cases of item 1693, against 1.4.0
- Closed: 2026-11-03, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-068`

A run of the Go conformance suite with `SPECARCH_CONFORMANCE_RECORD=1`
deleted `expected/project/specarch.md` from `document-entity-diagram`,
`document-pages-flowchart`, `document-permissions-table`,
`document-sequence-diagram` and `document-state-diagram`, and `git status`
showed the five files gone. The record writes `expected/` afresh with the
files the run changed or added. In those five cases the hand-written
document's region already held the filled diagram or table. So the run
rewrote the file to the same bytes and the record left it out. The
comparison passed either way, so the five tests never showed the region
being filled, which is what their `then` says.

Expected: a record run of a passing suite leaves every case as committed.
Each of the five cases shows the run filling the region.

To repeat: before this fix, run `SPECARCH_CONFORMANCE_RECORD=1 go test ./cmd/specarch -run TestConformance` and `git status`.

Fix: the five hand-written documents hold `old text` between their markers,
as `document-marker-unclosed` does, so `expected/project/specarch.md` is
what the run writes and the record keeps it. `TestConformance` refuses an
`expected/` file equal to the case's input of the same name. It names the
file, why (a record run drops it) and the fix. So a record run of a passing
suite is a no-op by construction. Every expected file differs from its input
and is written again. Every other file equals its input and is left out. The
rule is in the Go implementation file's testing section.

## BUG-069 — Open Dependabot and CodeQL alerts on the public repository: test-fixture next and nuxt versions, and a vendored typescript-go conversion

- Reported: 2026-11-03 by the owner, from the repository's security tab, against 1.4.0
- Closed: 2026-11-03, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-069`

The repository showed 93 open Dependabot alerts (9 critical, 34 high, 41
medium, 9 low). Every one was for `next` or `nuxt` in three test-fixture
manifests that `specarch extract pages` reads and nothing installs or runs.
They are `spec/tests/extract-pages-next-api-facts/repo/web/package.json`
(`next` 16.0.0, 41 alerts) and
`spec/tests/extract-pages-next-pages-router/site/package.json` (`next`
15.5.4, 35 alerts). The third is
`spec/tests/extract-pages-nuxt-pages/site/package.json` (`nuxt` 4.1.2, 17
alerts). There was also one open CodeQL warning,
`go/incorrect-integer-conversion` (alert 6). It is in
`third_party/typescript-go/jsnum/jsnum.go`, the compiler copy
`tools/typescript-go/pull.sh` makes. None reaches the program, but a public
repository with that many open alerts reads as unsafe to anyone who looks.

Expected: no open alert, or only dismissed ones, each with its reason recorded.

To repeat: `gh api --paginate 'repos/SpecArch/specarch/dependabot/alerts?state=open&per_page=100'` and `gh api 'repos/SpecArch/specarch/code-scanning/alerts?state=open'`.

Fix: each fixture names the latest release of its framework's line: `next`
16.4.4, `next` 15.5.28 and `nuxt` 4.6.4. Each is at or above the highest
first-patched version the alerts name (16.4.1, 15.5.28 and 4.6.2), so every
alert's range is left. The cases keep testing what they did: the router is
read from the dependency's name, never its version. The fixture commit each
case's expected output names changed with the manifest. The `facts.json` of
`extract-pages-next-api-facts` names that commit too. So the three cases
were recorded again and the dump's commit set to the new one. Dependabot
closes its alerts by itself once the manifests on `main` are outside the
ranges. The CodeQL alert was dismissed as "won't fix". The copy is
upstream's `typescript/v7.0.2`, the only release upstream has. Upstream
`main` has the same `jsnum.go`. Nobody edits the copy by hand, so upstream
must fix the finding and a later pull takes the fix.

## BUG-070 — generate tests in Dart imports the library unused when every design test has a body written by hand

- Reported: 2026-11-04, found while analyzing the Dart tests an estate's module is given, against 1.4.0
- Closed: 2026-11-04, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-070`

`specarch-gen-tests-dart` wrote `import 'specarch_design.dart';` into
`specarch_design_test.dart` whatever its tests named. Some design tests
leave their body to be hand-written and store no record, as the reading
room's in `examples/estate` do. Then no line of the file names a value, a
check or `mappingHarness`. `dart analyze --fatal-infos` failed on the
generated file with
`warning - test/specarch_design_test.dart:8:8 - Unused import: 'specarch_design.dart'`.
A project cannot change a generated file, so its strict analyzer run failed
until it left the file out.

Expected: the generated test file has no unused import, and `dart analyze --fatal-infos` is clean on it for any specification.

To repeat: built before this fix, run `specarch generate tests --unapproved` on `spec/tests/generate-tests-dart-hand-written-bodies/project` and `dart analyze --fatal-infos` on the output beside a harness file.

Fix: `GenerateDart` (`internal/gentests/dart.go`) writes `main` first and
notes what each line names. That is `test` and `group` from the framework,
`newHarness` and the bodies from the harness file, and `Value`, the checks
and `mappingHarness` from the library. Each import is written only when its
code is named. So a file whose tests all have hand-written bodies imports
the framework and harness alone, and one whose tests all do not apply
imports nothing. ADR-041 says so. The conformance case
`generate-tests-dart-hand-written-bodies` shows the file.
`TestHandWrittenBodiesDartAnalyzes` analyzes it with infos fatal, and also
the file of a specification whose tests all do not apply.

## BUG-071 — `go test ./cmd/specarch` leaves a specarch-plugins-* folder of about 120 MB in the temporary folder after every run

- Reported: 2026-11-04, found on a self-hosted test runner whose disk filled, against 1.4.0
- Closed: 2026-11-04, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-071`

Every run of `go test ./cmd/specarch` left a `specarch-plugins-<n>` folder
in the temporary folder. That is `/tmp` on Linux and `$TMPDIR` on macOS. It
held every plug-in the run built, about 120 MB. Ten such folders, about 1.2
GB from one afternoon's runs, were among what filled a test runner's disk,
and later runs there failed with `no space left on device`. The tests built
the plug-ins once per run into a folder made with
`os.MkdirTemp("", "specarch-plugins-")` in `buildPlugin`
(`cmd/specarch/conformance_test.go`). Nothing removed it, after a passing
run, a failing one or a panic.

Expected: a run, passed, failed or panicked, leaves no `specarch-plugins-*` folder behind.

To repeat: before this fix, `ls -d "${TMPDIR:-/tmp}"/specarch-plugins-*`, then `go test ./cmd/specarch -count=1`, then the same `ls`: one folder more.

Fix: each top-level test that runs plug-ins makes its own plug-in folder
with `newPlugins` and passes it to its cases. Those tests are
`TestConformance`, `TestPluginsAnswerCapabilities`,
`TestDryRunWritesNothing`, `TestStep2ReferenceComparesEqual` and the child
run of `TestRecordRefusesExpectedEqualToInput`. `newPlugins` registers the
folder's removal with `t.Cleanup` on that test. Go runs the cleanups of a
panicking test and every test above it before the program stops. So a panic
in any case removes the folder too. A single folder for the whole run,
removed in `TestMain` after `m.Run`, was not taken: a panic never returns
from `m.Run`. The folder keeps the `specarch-plugins-` prefix rather than
taking `t.TempDir`'s name. So a sweep of the temporary folder still finds
one left by a run that timed out or was killed, the cases with no cleanups.
The price is that each such test builds the plug-ins it needs again, a
cached link of under a second each. `TestPluginFolderRemoved` runs the test
binary again as a child with its own `TMPDIR`. It does so once with a
passing case, once with a failing one and once with a panicking one. It
checks the child's folder is gone and no `specarch-plugins-*` folder is
left. With the cleanup taken out it fails on all three. The conformance
suite's description in the Go implementation file says so.

## BUG-073 — The state machine design and two of its decisions name 1.4.0 as their release, though nothing of them is built

- Reported: 2026-11-04, found while checking the release documents, against 1.5.0
- Closed: 2026-11-04, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-073`

`docs/state-machines.md` and the decision records ADR-192 (title and
context) and ADR-194 (why) said release 1.4.0 carries the state machines and
date-times. The places are its summary, section 7, step 7 of the build plan
in section 11, and section 12.5. They are designed and not yet built, apart
from the root `timeZone` and `date()` of an instant read in it. Neither
1.4.0 nor 1.5.0 carries them. The technical specification, generated from
the decisions, repeated the claim.

Expected: each says the state machines are designed, not built and assigned
to no release, with no version number. The owner names the release when the
work is planned.

To repeat: before this fix, `grep -n "1\.4\.0" docs/state-machines.md spec/design/decisions/ADR-192.yaml spec/design/decisions/ADR-194.yaml` printed seven lines.

Fix: each of the seven places says the step is a minor one with no release
assigned yet. The opening of `docs/state-machines.md` says the state
machines and date-times are designed and not built. The exception is what
step 5 of its build plan names as built. It also says the owner names their
release when the work is planned. The rule names stay frozen at the release
that carries the step. The design text itself is unchanged.
`scripts/regenerate.sh` regenerates `docs/techspec.md`. No other generated
document, the roadmap or the README made the claim. The roadmap's 1.3.0 row
already says designed and not yet built.

## BUG-074 — The refusal of a method call such as x.startsWith() advises a function that does not exist

- Reported: 2026-11-04 by the owner, against 1.5.0
- Closed: 2026-11-04, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-074`

A formula or check that called a function as a method, `code.startsWith("a/")`, was refused with `the method form x.startsWith() is not part of SpecArch expressions; write startsWith(x)`. Written as advised, `startsWith(code, "a/")` was refused with `startsWith is not a function of SpecArch expressions; the functions are int, uint, double, ...`. The first message named a function the subset does not have, so the author followed it and was refused again. The same happened for any name outside the subset, a macro included (`x.exists(y, y > 1)` advised `exists(x)`).

Expected: the advice `write f(x)` only when `f` is a subset function
(`name.size()`). For any other name, the message says the subset has no such
function and names the functions it has.

To repeat: before this fix, `specarch validate` on a specification whose formula is `code.startsWith("a/")`.

Fix: both validator builds (`internal/expr/parse.go`,
`swift/Sources/SpecArchKit/ExprParse.swift`) advise `f(x)` only when `f` is
a subset function. Any other method is refused with
`the method form x.startsWith() is not part of SpecArch expressions, and startsWith is not a function of them; the functions are int, uint, ...`.
That is the list the function form's refusal gives. A method given
arguments, `total.round(2)`, is advised `write round(x, ...)`, so the place
of its arguments is not lost. The design test
`validate-expression-method-form` covers the method and function forms of
`startsWith` and the method form of `size`. Unit tests in both builds check
the four messages, `x.exists()` included. `docs/conventions.md`
(Expressions) says when the advice is given. No string-prefix function is
added: the subset stays as it is.

## BUG-075 — specarch diff names no version problem when a specification keeps the version of a released one

- Reported: 2026-11-05, found while checking a release against the release checklist, against 1.6.0
- Closed: 2026-11-06, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-075`

When both folders carry the same `info.version`, `specarch diff` leaves the
version check out and checks only the coverage (`cmd/specarch/diff.go`, the
`oldText == newText` case). That skip is meant for one pre-release compared
with itself in an acceptance round (ADR-224). But it holds for any version,
released ones too. So `specarch diff` from the released 0.1.0 folder to a
tree still at `info.version: 0.1.0` names no version problem. A release
0.2.0 whose `info.version` never stepped then passes the release checklist's
version step. It ships under the previous release's number.

Expected: when the release record beside the old folder marks the old
version released, diff reports the unstepped version and exits 1. A version
not yet released, compared with itself, still has only its coverage checked.

To repeat: make a folder at `info.version: 1.0.0` with
`records/releases/1.0.0.yaml` at `status: released` beside it. Make a copy
that adds a value to a public enum and keeps the version.
`specarch diff old/spec new/spec` exits 0 with no `error: version:` line.

Fix: in the same-version case diff reads the records beside the old folder.
When that version's release record says `released`, it reports
`error: version:` and exits 1. It names the record and the next version the
change list needs, at least a patch step. The coverage is still checked. A
version whose record is planned, or that has none, compared with itself,
keeps only the coverage check, as ADR-224 means. A `withdrawn` release is
not counted as spent, since the validator reads it as one that never ships
(ADR-061). The old folder's records decide, not the new one's: a round that
ends by marking the release released has the approved commit still at
`planned`. The test `diff-same-version-released` covers the released case;
`diff-same-version` still passes unchanged as the pre-release case. The
design of `diff` and the consequences of ADR-224 say the skip holds only for
a version not yet released.

## BUG-076 — TestReadmeExamples fails when examples/ holds local build folders

- Reported: 2026-11-23, while running the landing check on a Mac, against 1.7.0 and main at 4cd3ba663
- Closed: 2026-11-25, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-076`

`go test ./cmd/specarch` failed twice in three runs with
`TempDir RemoveAll cleanup: unlinkat .../TestReadmeExamples*/002/.git: directory not empty`
(`cmd/specarch/readme_test.go:231`), exit 1. The test copies all of
`examples/` with `os.CopyFS` into a new git repository and commits them.
That includes ignored folders that exist only where the examples were built
(`web-nextjs/*/node_modules`, `.next`, `ios/.build`). That is 58,559 files
against 881 tracked here. A commit of that many objects starts
`git gc --auto` in the background, which is still writing `.git` when the
test removes its folder.

Expected: the test passes whatever build folders the checkout holds. It
already does on a clean checkout (the Linux runner) and on the third run
here.

To repeat: build the Next.js examples (`node_modules` present), then `go test -count=1 ./cmd/specarch -run TestReadmeExamples`.

Fix: both of the ways the report named. The test copies only the files of
`examples/` that `git ls-files` lists, with their permission bits. So a
checkout with built examples gives it the same tree as a clean one. Where no
git repository is around the source (a runner, which gets the tracked files
alone) it copies the folder as before. Its repository's git setup commands
run with `gc.auto` 0. So no `git gc --auto` keeps writing `.git` when the
folder is removed (`GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_0`,
`GIT_CONFIG_VALUE_0`). The owner chose this fix on 2026-11-25. The bug then
blocked the finish of the 1.8.2 release on a Mac whose runner was refusing
new jobs.

## BUG-077 — origin_missing asks a menu for an origin its schema refuses

- Reported: 2026-11-30 by a project that uses SpecArch, against 1.8.2
- Closed: 2026-11-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-077`

In a specification with `info.tracksOrigin: true`, `validate` and `gaps` warn `origin_missing` at every menu under `menus` and ask for `origin`. The design schema's `menuItem` had only `title`, `page` and `items`, so adding `origin` or `cites` gave `schema: origin is not a key this object can have`, and `x-origin` left the warning as it was.

Expected: a menu can say where it comes from, and the warning can be followed.

To repeat: on 1.8.2, validate a specification that tracks origin with a menu carrying `origin: stated` and `cites`.

Fix: `menuItem` in the 1.0 design schema takes `why`, `cites`, `origin` and
`decidedIn` at every depth. They are checked as on any element, and the
techspec writes them after the menu. The 0.3 schema stays as it is, so a
file on an earlier meta-model is not warned of its menus. The cases are
`validate-origin-menus`, `validate-origin-menus-refused`,
`validate-origin-menus-earlier-meta-model` and
`document-techspec-menu-origin`.

## BUG-078 — origin_missing reads a section that is one object as a map of elements

- Reported: 2026-11-30, found while fixing BUG-077, against 1.8.2; reported again on 2026-12-02 by a project that uses SpecArch, against 1.8.3
- Closed: 2026-12-02, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-078`

In a specification with `info.tracksOrigin: true`, `checkOriginTracked` (`internal/validate/questions.go`, `swift/Sources/SpecArchKit/Questions.swift`) took only `problem`, `release`, `rollback`, `handover`, `signoff`, `backup` and `restore` as one object. `caller`, `tenant`, `session`, `signIn`, `securityEvents`, `theme` and `accessibility` are one object too, and were read as maps of named elements:

- a mapping inside one was warned of, though its schema has no `origin`: `/theme/tokens: origin_missing: tokens carries no origin`, and `/caller/properties: origin_missing: properties carries no origin` even when `caller` itself had one. An `origin` under `properties` is read as a property of that name, and one on a property is refused, so nothing cleared the warning;
- a section whose values are all plain, such as `session` with its two timeouts, was never warned of, though its schema has `origin`.

`originCounts` (`internal/generate/questions.go`) and `namedElements` (`internal/generate/comparison.go`) had other lists, so the counts `gaps` prints and the comparison differed from the warnings.

Expected: each one-object section is warned of once, at the section, where
its schema has `origin`. Nothing inside it is warned, and the counts follow
the same list.

To repeat: on 1.8.3, validate a 1.0.0 specification with
`tracksOrigin: true`. Give it a `caller` with `properties` and `origin`, a
`theme` with `tokens` and a `session` with no `origin`. It warns at
`/caller/properties` and `/theme/tokens`, not at `/session`.

Fix: each build has one list of the one-element sections whose schema has
`origin` (`originSections`). They are `problem`, `caller`, `tenant`,
`securityEvents`, `session`, `signIn`, `release`, `rollback`, `handover`,
`signoff`, `backup` and `restore`. Each is warned of once, at the section.
`theme` and `accessibility` carry neither `why` nor `cites`, so by ADR-018
they have no origin and are not warned of. In the Go build the counts and
the comparison read the same list. The cases are
`validate-origin-single-sections`,
`validate-origin-single-sections-missing`, `gaps-origin-single-sections` and
`document-comparison-origin-single-sections`.

## BUG-079 — diff reads a section that is one object as a map of elements

- Reported: 2026-12-02, found while fixing BUG-078, against 1.8.3
- Closed: 2026-12-06, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-079`

`singleSections` in `internal/diff/diff.go` takes only `session`, `release`,
`rollback`, `handover`, `signoff`, `backup` and `restore` as one object.
`problem`, `caller`, `tenant`, `securityEvents`, `signIn`, `accessibility`
and `theme` are one object too. `specarch diff` lists each of their keys as
an element. A changed caller description is
`patch changed #/caller/description`, where a changed session timeout is
`patch changed #/session`. A change record then has to name the key, not the
section.

Expected: each section that is one object is one element in `diff`, listed at the section.

To repeat: run `specarch diff` on two copies of a specification that differ only in the description of `caller`.

Fix: `diff` takes the sections that are one object from the meta-model's
schema, the one place that defines them, through `spec.IsOneObject`
(`internal/spec/oneobject.go`). A section is one object when its definition
names properties of its own; a section of named elements takes each entry
through `additionalProperties`. A section added to the schema as one object
is one in `diff` with no list to update. A test fails when the lists kept by
name in the loader and origin rules no longer match the schema. The cases
are `diff-one-object-problem`, `diff-one-object-caller`,
`diff-one-object-tenant`, `diff-one-object-security-events`,
`diff-one-object-sign-in`, `diff-one-object-accessibility` and
`diff-one-object-theme`.

## BUG-080 — Open Dependabot alerts for next in the library lending web example and two extract pages fixtures

- Reported: 2026-12-07 by the owner, from the repository's security tab, against 1.8.3
- Closed: 2026-12-07, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-080`

GitHub showed 31 open Dependabot alerts (all medium) for `next`, from seven advisories (GHSA-7qx7-33qx-rqx2, GHSA-f3mh-rxg3-f5g2, GHSA-mfr8-8qww-v76h, GHSA-pc58-hwjq-p385, GHSA-rhh4-g77r-r9qj, GHSA-vc7v-qv4w-wrv8, GHSA-vvgp-ww4w-46vf), in five manifests:

- The alerts were in three files, with `next` 16.4.1 inside
  `>= 16.0.0, <= 16.4.4`. They are
  `examples/library-lending/web-nextjs/pnpm-lock.yaml` (alerts 125 to 131),
  `acme/package.json` (102, 105, 108, 111, 113, 115, 117) and
  `carbon/package.json` (101, 104, 107, 110, 112, 114, 116). The example is
  installed, type-checked, linted, tested and built by the `web-nextjs` job
  of `.github/workflows/ci.yml`; nothing deploys or serves it.
- `spec/tests/extract-pages-next-api-facts/repo/web/package.json` (alerts 103, 106, 109, 120 to 123): `next` 16.4.4. A fixture that `specarch extract pages` reads as text; it has no lock and nothing installs or runs it.
- `spec/tests/extract-pages-next-pages-router/site/package.json` (alerts 118, 119, 132): `next` 15.5.28, inside `<= 15.5.28`. A fixture of the same kind.

Expected: no open alert for `next`.

To repeat: `gh api 'repos/SpecArch/specarch/dependabot/alerts?state=open&per_page=100'`.

Fix: each place takes the first fixed version, the smallest step out of
every range. The example takes `next` 16.4.5 with `eslint-config-next`
16.4.5, since they move together. The api-facts fixture takes `next` 16.4.5
too, and the pages-router fixture `next` 15.5.29. The example's lock changed
only in `next`, `@next/*` and `eslint-config-next`. Both TypeScript
implementation files, the ui-components idiom (with the Swift build's
embedded copy) and `docs/ui-nextjs-carbon.md` name the version again. The
example's generated files carry the new specification digest. The two
fixture cases were recorded again: only the fixture commit they name
changed, and the `facts.json` of `extract-pages-next-api-facts` names the
new commit. The cases test the router, which is read from the dependency's
name, never its version. Dependabot closes the alerts by itself once `main`
holds the new versions. Alert 124 is for `minimatch` and stays open under
BUG-072.

## BUG-081 — A PDF has other bytes on an amd64 machine than on an arm64 machine

- Reported: 2026-12-26 from the failing check job of CI, against 1.9.0
- Closed: 2026-12-26, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-081`

`specarch document techspec --format pdf` wrote `190.33` for a coordinate on
an arm64 Mac and `190.32` on an amd64 Linux machine. The text was the same.
So the check job of CI failed on `main` from 2026-12-20 at the case
`document-diagrams-drawn-in-pdf`, and `--check` called a committed PDF not
current on the other machine.

Expected: the same bytes on each machine (ADR-248, point 9).

To repeat: build `specarch` with `GOARCH=arm64` and with `GOARCH=amd64`, and
compare the `techspec.pdf` of `examples/library-lending` from the two.

Cause: Go calculates `x*y + z` with one rounding on arm64 and with two on
amd64. `546.64 + 139.9*0.75` is a tie of the second decimal, and its last
bits put it on one side or on the other.

Fix: `num` in `internal/pdf/emit.go` rounds to six decimals first and then to
two, and a tie goes away from zero. The same difference could move a block
that fills a page exactly to the next page. So the page breaks in
`internal/pdf/layout.go` let a block go past the end of the page by a
millionth of a point. The tests are `internal/pdf/num_test.go`, which
calculates the coordinate in both ways on any machine, and
`internal/pdf/fit_test.go`.

## BUG-082 — validate loses the syntax error of an entry that is broken one level deeper

- Reported: 2026-12-26, found during the work on `specarch verify`, against 1.9.0
- Closed: 2026-12-26, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-082`

A line that starts no entry with a name, such as a key whose quote is not
closed, stands alone under its key:

    enums:
      Kind:
        "a: 1

`specarch validate` prints `more.yaml:2:8: error: /enums/Kind: schema: this
is empty (null), but an object is expected here`. It prints no `yaml_syntax`
line for line 3. So the author reads that the entry is empty, although it is
there and does not parse. The Go build and the Swift build do the same.

Expected: one `yaml_syntax` error at line 3, and no report that `Kind` is
empty (ADR-080).

To repeat: run the case `validate-yaml-syntax-unnamed-line`.

Cause: the name of such a line cannot be told, so its error was at the
pointer of the key above it. That key then had no value, and the schema check
called it empty at the same pointer. `withoutEchoes` drops an error at the
pointer of a schema error, so the syntax error was lost.

Fix: `withoutEchoes` keeps each `yaml_syntax` error, also at an entry of the
wrong type and inside a key the schema does not have. An entry in which
nothing could be read is held. A section in which nothing could be read is
left out, so it does not hide the same section of another file. When no
section of the file is left, each line that was not read keeps its own error.
A line `---` or `...` after the broken entry ends the document and is not read
as an entry, and a second document is an error at its marker.
The changes
are in `internal/validate/file.go` and `internal/source/readable.go`, and in
`Checker.swift` and `Readable.swift` of the Swift build.

## BUG-083 — The SVG writer can give a coordinate another value on amd64 than on arm64

- Reported: 2026-12-26, found during the work on BUG-081, against 1.9.0
- Closed: 2026-12-26, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-083`

`num` in `internal/diagram/svg.go` writes each number of the workflow SVG and
of the entity SVG of the html page. It rounded a number to two decimals in
one step, as the PDF writer did before BUG-081. So a coordinate on a tie of
the second decimal could get one value on an arm64 machine and another on an
amd64 machine. No committed file showed the difference.

Expected: the same bytes on each machine (ADR-261, point 7).

To repeat: calculate `21.9*0.75 + 220.6` with one rounding (`math.FMA`) and
with two. The exact value is the tie `237.025`. `num` gave `237.03` for the
first and `237.02` for the second.

Cause: Go calculates `x*y + z` with one rounding on arm64 and with two on
amd64, so the last bits put a tie on one side or on the other.

Fix: `num` rounds to six decimals first and then to two, and a tie goes away
from zero. The test is `internal/diagram/num_test.go`, which calculates each
coordinate in both ways on any machine.

## BUG-084 — The Go build and the Swift build give an empty value after `? a` another place

- Reported: 2026-12-26, found during the work on BUG-082, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-084`

A key can be written with a `?` and no colon after it:

    enums:
      ? Kind # a note

`specarch validate` reports that `/enums/Kind` is empty. The Go build gives
line 2, column 18, the end of the comment. The Swift build gives line 3,
column 1, after the end of the file. Neither is the place of the key.

Expected: both builds give the place of the key, line 2, column 5.

To repeat: run the case `validate-yaml-empty-value-of-question-key`.

Cause: after a key written with a `?` and no colon, the value is at the next
text for both parsers. They do not agree on where that text starts.

Fix: both builds put the empty value of a key written with a `?` at the key.
That of a key without a `?` stays after its colon. An empty value with an
anchor is at the anchor, and so is each alias of it, whichever of the keys has
a `?` (ADR-177). The changes are in
`internal/source/source.go` and in `Source.swift` of the Swift build.

## BUG-085 — The Go build and the Swift build give another line for a second YAML document

- Reported: 2026-12-26, found during the work on BUG-082, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-085`

A file that parses can hold a second document after a line `---`. For "a file
holds one YAML document; found a second", the Go build gives the line of the
`---`. The Swift build gives the first line of content after it. With a
`%YAML` directive before the `---`, the Go build gives the line of the
directive.

Expected: both builds give the line of the `---`, or the first line of
content when there is no `---` (ADR-080).

To repeat: run the case `validate-yaml-second-document-line`.

Cause: each build took the line from its parser, and the two parsers name
different lines for the start of a document.

Fix: both builds read the line from the text with one rule, which already
applied to a file that does not parse (ADR-080). The changes are in
`internal/source/readable.go` and `source.go`, and in `Readable.swift` and
`Source.swift` of the Swift build.

## BUG-086 — The Go build refuses a file that starts with `%YAML 1.2`

- Reported: 2026-12-26, found during the work on BUG-082, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-086`

The Go build reports "a % directive is not one YAML reads (%YAML 1.1 or 1.2,
...)" for a file that starts with `%YAML 1.2`, although 1.2 is in that list.
The Swift build reads the file.

Expected: both builds read the file.

To repeat: run the case `validate-yaml-version-directive`.

Cause: `yaml.v3` refuses each `%YAML` version other than 1.1. The Swift
build's parser takes 1.2.

Fix: when `yaml.v3` refuses a `%YAML 1.2` directive, the Go build reads that
directive as 1.1 and parses the file again (ADR-177). The file and the same
text inside a value stay as they are. The change is in
`internal/source/source.go`.

## BUG-087 — A source file with CR LF line ends always differs from its handler record

- Reported: 2026-12-26, found in a review of the Swift build, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-087`

A handler record holds the source of a function. `specarch validate` compares
it with the lines of the source file and warns `handler_source` when they
differ (ADR-144). When the lines of the source file end with a carriage return
and a line feed, as a checkout on Windows can write them, each record differs,
also when no code changed. A source that has only moved is reported as
changed. For a changed source, the warning names the first line of the
function and not the line that differs.

Expected: the same warnings as for the same file with a line feed only.

To repeat: run the case `validate-handler-source-crlf`.

Cause: the Go build kept the carriage return on each line of the source file.
The Swift build read the whole file as one line, because a carriage return and
a line feed are one `Character` in Swift, which is not equal to a line feed.
The record holds a line feed only, since YAML reads each line break in a block
as one.

Fix: both builds split the text at each line feed and drop the carriage return
at the end of a line, in one function: `Lines` in `internal/source/readable.go`
and `textLines` in `Readable.swift` of the Swift build (ADR-144).

## BUG-088 — A file with CR LF line ends that does not parse is not read entry by entry

- Reported: 2026-12-27, found during the work on BUG-087, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-088`

A file that does not parse is read entry by entry, so one broken line costs
one entry (ADR-080). When the lines of the file end with a carriage return and
a line feed, `specarch validate` reports one error for the whole file. It
reads none of the entries, so each reference to one of them is an error too.
The two builds can also name another line and another error. For the file of
the case, the Go build names line 8 and the Swift build names line 2.

Expected: the same errors as for the same file with a line feed only.

To repeat: run the case `validate-yaml-crlf`.

Cause: both builds kept the carriage return on each line. So a key with
nothing after its colon did not look like a key, and an empty line looked like
an entry.

Fix: the reader takes its lines from the function of BUG-087 (ADR-080). Unit
tests in both builds read eight texts with each kind of line end and compare
the errors, the entries kept and the values.

## BUG-089 — Some places still read a file with CR LF line ends in another way, most on Linux only

- Reported: 2026-12-27, found on Linux by the case of BUG-088, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-089`

The Swift build reads the lines of a file in five more places: for the column
of a problem, for a flow collection (two places), for a repeated key and for
the sentences of a text. On Linux, each of them reads a file with CR LF line
ends as one line. So a problem is at column 1 and not at its own column. For
the file of the case `validate-yaml-crlf`, the errors of lines 3, 4 and 8 are
at column 1.

In both builds and on each system, the carriage return stays on the line in
the reader of a flow collection. So a key's `?` that is alone on its line is
an error in a file with CR LF line ends, and the file is correct.

Expected: the same problems at the same places as for the same file with a
line feed only.

To repeat: run the case `validate-yaml-crlf-parses`, the case
`validate-yaml-crlf` with the Swift build on Linux, and the unit tests
`TestFlowOfCRLF` (Go) and `flowOfCRLF` (Swift).

Cause: `components(separatedBy:)` of Swift splits CR LF text at the line feed
on macOS. On Linux it does not, because a carriage return and a line feed are
one `Character`. The reader of a flow collection in the Go build split the
lines and kept the carriage return, which it did not read as a space.

Fix: each of these places takes its lines from the function of BUG-087
(ADR-080). The Go build does the same for the column of a problem and for a
flow collection.

## BUG-090 — A document for everyone names a reader whose role is an internal stakeholder

- Reported: 2026-12-26, found during the work on the section `risks`, against 1.8.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-090`

`specarch document questions --audience external` lists who read each element.
The list gives the person and the role of each reader, also when the role is a
stakeholder with `audience: internal`. The warning `verified_changed` gives
the same two names, in each document that shows the problems of the element.
At a risk, only the list does it.

Expected: a document for everyone names no internal stakeholder and no person
who read an element as one (ADR-119, ADR-262).

To repeat: run the cases `document-questions-internal-reader` and
`document-requirements-internal-reader`.

Cause: ADR-262 left out an internal element and did not think of an internal
role at the tick of another element. The filter of the problems knew only the
ticks of the risks (ADR-263).

Fix: the filter knows the ticks of every element. In the list, the tick of an
internal stakeholder is a row of "an internal reader", with no name and no
role. The Swift build has no `document` command, so nothing changes there. The
case `validate-verified-internal-reader` holds the warning of `validate` in
both builds.

## BUG-091 — The test of the PDF structure budget fails on a busy machine

- Reported: 2026-12-26, found in a run of the landing checks on a Linux machine, against 1.9.0 at 6c9234794
- Closed: 2026-12-27, completed
- Fixed by: 61e111484, and the commit on `main` whose message says `Fixes BUG-091`

`TestPDFStructBudgetWide/Div` failed with `the walk took 15.762420663s`
(`internal/extract/pdf_structure_test.go:226`), exit 1. Ten other parts of the
checks ran on the machine at the same time. Alone on the same machine, the
tests of the package passed in 9.367 seconds.

Expected: the test gives the same result on a busy machine and on an idle one.
It fails only when the walk goes past its budget.

To repeat: at 6c9234794, run `go test -count=1 ./internal/extract -run TestPDFStructBudgetWide` while other jobs use all the cores. The test fails when one walk takes more than 10 seconds, so the result depends on the machine.

Cause: the test measured the time of the walk and allowed 10 seconds. The time
depends on the load of the machine. The budget is a count of units of work, and
the walk kept to it.

Fix: the test counts the entries that are read at the file, and their cost in
the units of the budget. It measures no time. The count is a lower bound of
what the walk spends, and the comment of the test says so. The reader of the
PDF did not change.

## BUG-092 — A file that starts with a byte order mark is refused by the Swift build

- Reported: 2026-12-27, found during the work on BUG-084, against 1.9.0 at 322e30b78
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-092`

An editor can write a byte order mark (EF BB BF) at the start of a file. The
two builds read such a file in two ways:

- For the mark and then `enums: {A: 1}`, the Go build gave the place 1:12 and
  the Swift build 1:13.
- For the mark, `%YAML 1.1` and `---`, the Go build read the file and ended
  with exit 0. The Swift build ended with exit 1 and two `yaml_syntax` errors.
  `%YAML 1.2` gave the same.
- For the mark and more than one top-level key, the Swift build refused each
  key after the first.
- `upgrade` of the Go build wrote `specarch:1.0.0`, with the space and the
  quotes lost, in a marked file with its version on line 1.

Expected: a file with the mark has the same result as the file without it, in
both builds.

To repeat: run the cases `validate-yaml-byte-order-mark` and
`upgrade-byte-order-mark`.

Cause: yaml.v3 passes over the mark and does not count it. Yams gives the mark
to libyaml as a character of the text. The code that finds a byte from a line
and a column did not pass over the mark.

Fix: both builds take the mark off before they read the text, and pass over it
when they find a place in the file (ADR-177). `upgrade` keeps the mark.

## BUG-093 — The two builds report another error for a % directive with no --- after it

- Reported: 2026-12-27, found during the work on BUG-084, against 1.9.0 at 322e30b78
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-093`

For a file with a line `%YAML 1.1` and no line `---` after it, both builds
ended with exit 1. The Go build said `a colon stands where a key cannot start`.
The Swift build said `a % directive is not followed by ---; write --- on the
line after the directives`.

Expected: both builds report the missing `---`.

To repeat: run the case `validate-yaml-directive-without-start`.

Cause: libyaml reads one token at a time and stops at the text after the
directive. yaml.v3 reads ahead, and stopped at an error in that text first.

Fix: when a file does not parse, both builds read the text up to the first
content after each directive. If the `---` is missing there, that is the error
they report (ADR-177).

## BUG-094 — A handler record read from a source file with CR LF line ends keeps the carriage returns

- Reported: 2026-12-27, found during the work on BUG-087, against 1.9.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-094`

`specarch extract go --implementation-out` writes the source of each function
into its handler record (ADR-144). When the lines of the Go file end with a
carriage return and a line feed, each line of the source keeps its carriage
return. YAML cannot hold that in a block of lines. So the source is one long
quoted line with `\r\n` in it, and a person cannot read it. Spaces and tabs
at the end of a line stay too.

Expected: the same handler record as for the same file with a line feed only,
but for the commit.

To repeat: run the case `extract-go-handlers-crlf`.

Cause: the reader split the text of the file at each line feed and dropped
only spaces and tabs at the end of a line.

Fix: the reader takes the lines from the function of BUG-087, `Lines` in
`internal/source/readable.go`, as `validate` does (ADR-144). The Swift build
has no `extract` and writes no record. It already compares a record with the
lines of a CR LF file in the same way.

## BUG-095 — A document for everyone names an internal role at an open question and at a misspelled role

- Reported: 2026-12-27, found during the work on BUG-090, against 1.8.0
- Closed: 2026-12-27, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-095`

A document written with `--audience external` still named the role of an
internal stakeholder in two places:

- An open question for everyone, when `decidedBy` is an internal stakeholder.
  The questions document, each document that shows the question, the progress
  table and the html page gave the role.
- A tick or a `decidedBy` whose role is no stakeholder, such as an internal
  role with a typing error. The document gave the role as written, the name of
  the person who read the element, and the internal role as "did you mean".

Expected: a document for everyone names no internal stakeholder and no person
who read an element as one (ADR-119, ADR-262).

To repeat: run the cases `document-questions-internal-decider` and
`document-questions-unknown-role`.

Cause: the filter left out internal elements and the ticks of an internal role.
It did not read `decidedBy` of an open question. It did not think of a role that
the specification does not have.

Fix: one test in the filter says whether a role is left out: an internal
stakeholder, or no stakeholder of the specification. A tick of such a role is
a row of "an internal reader". An open question that such a role decides says
"an internal stakeholder". The problems at the role are left out. The Swift
build has no `document` command, so nothing changes there. The case
`validate-unknown-role` holds the lines of `validate` in both builds.

## BUG-096 — A document for everyone names an internal role at nine more keys and in the text of a problem

- Reported: 2026-12-27, found during the work on BUG-095, against 1.8.0
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-096`

A document written with `--audience external` still named the role of an
internal stakeholder at nine keys of an element for everyone: `participants` of
a source, `stakeholders` of the problem and of a need, `by` of
`stakeholdersComplete`, `ownedBy` of a requirement, `stakeholder` of a scenario,
`actor` of its step, `to` of `handover` and `decidedBy` of a decision. `ownedBy`
of a mapping in an implementation file gave it too.

With a typing error in the role at one of these keys, or at `acceptedBy` of a
risk, the problem gave the internal role as "did you mean". A problem at a role
in a record did the same. The problems `record_cited` and `change_answered` gave
the two roles on which a decision and a record disagree. The problem at the
session of an approval gave the approver and the roles that the session names.
The schema's problem at a role in the wrong form in a record gave the word. It
did so too when the specification declares the stakeholder in that same form.

Expected: a document for everyone names no internal stakeholder at a key of the
specification, and gives no problem whose text names one (ADR-119).

To repeat: run the cases `document-html-internal-role-keys`,
`document-html-misspelled-role-keys`,
`document-questions-decider-against-record`,
`document-html-record-role-problems` and
`document-questions-internal-role-wrong-form`.

Cause: the filter read the role only at a tick, at `decidedBy` of an open
question and at `acceptedBy` of a risk. It knew a problem by its place only, and
the text of a problem can give a role that stands at another place.

Fix: one list in the filter holds every key of a specification that holds a
stakeholder. The document says "an internal stakeholder" at each, once in a
list. A problem keeps the roles that its text gives, so the filter leaves it out
when one of them is left out. The lines of `specarch validate` do not change, so
the Swift build does not change.

## BUG-097 — generate sql: the check of an enum column accepts another case or a trailing space on MariaDB and SQL Server

- Reported: 2026-12-28, found while answering whether each generator refuses a word outside an enum
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-097`

The check of an enum column was `status IN ('open', 'returned')`. It compares
under the collation of the column, and the migration sets none. On MariaDB
the default collation ignores case and pads trailing spaces, so the check
accepted `OPEN` and `open `. SQL Server ignores trailing spaces in `=` and
`IN` under every collation, and its usual default collation ignores case.

Expected: the database accepts only the values of the enum, on each engine.

To repeat: `PODMAN=podman sh scripts/test-enum-checks.sh mariadb`.

Fix: the type-rendering idiom, version 1.4.2, gives MariaDB and SQL Server a
check under a binary collation, and SQL Server one that refuses a trailing
space too. A MariaDB or SQL Server project on an older snapshot gets the new
check in a contract migration. ADR-266 gives the reasons. The cases
`generate-sql-enum-check-mariadb-upgrade`,
`generate-sql-enum-check-sqlserver-upgrade` and
`generate-sql-enum-check-upgrade-refused` pin it.

## BUG-098 — generate sql: a mapping that names a schema, for an entity with no namespace, gives SQL that no engine reads

- Reported: 2026-12-28, found while fixing another bug
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-098`

A mapping `target: table lending.loans`, with no `namespace` at the entity,
gave constraint and index names with a dot, such as `pk_lending.loans`. The
command exited 0. `specarch extract database` writes such a mapping for a
table outside `public`.

Expected: the command refuses the mapping, or reads the schema as the
namespace.

To repeat: the conformance case
`generate-sql-schema-without-namespace-refused`.

Fix: `specarch generate sql` refuses the mapping at the entity, and says what
to write instead (ADR-265).

## BUG-099 — document --audience external gives the internal roles that the records and the approval name

- Reported: 2026-12-29, found while fixing BUG-096
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-099`

A document for everyone gave the internal role at each key of a record that
holds a stakeholder. Examples are `raisedBy` of a change request, `reportedBy`
of a defect, `present` of a session and `by` of a deploy. The sentence about
the approval gave the role of the approver. The roles were in the brd,
changes, communications, comparison, html, questions, releases, requirements,
techspec, testruns and timeline documents and in the books.

Expected: the document says an internal stakeholder at each of these keys, as
it does at the keys of the specification (ADR-119).

To repeat: the conformance case `document-timeline-internal-record-roles`.

Fix: `specarch document --audience external` reads each record with an
internal stakeholder in the place of each such role. The sentence about the
approval says the same. ADR-119 lists the keys. The cases
`document-*-internal-record-roles`, `document-timeline-misspelled-record-roles`
and `document-techspec-approval-session-roles`, and the test
`TestBooksGiveNoInternalApprover`, pin it.

## BUG-100 — document html --audience external gives a problem with no words at a question that an internal role decides

- Reported: 2026-12-29, found while fixing BUG-096
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-100`

The html page for everyone showed an error or a warning with an empty text when
it was exactly at an open question whose `decidedBy` is an internal
stakeholder. Examples are a question with no `kind` and a question that blocks
two stages. The text was empty at the question and in the list of the problems.
The fix of BUG-095 brought the fault in, and no release has it.

Expected: the problem has the words that `specarch validate` gives. They name
no internal role (ADR-119).

To repeat: the conformance case `document-html-internal-decider-problems`.

Fix: the page replaces the text only of the open question itself, which is the
one text there that gives the role. An error or a warning keeps its own text.
The same case pins it.

## BUG-101 — validate gives no problem for a decision whose decidedBy is no stakeholder

- Reported: 2026-12-29, found while fixing BUG-096
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-101`

`specarch validate` gave no problem for a decision whose `decidedBy` names a
role that is no stakeholder of the specification. Every other key that holds a
stakeholder gives one. A document for everyone says an internal stakeholder
in the place of such a role (ADR-119). So its author saw changed text and no
problem that says why.

Expected: the error `stakeholder` at `decidedBy`, with the nearest
stakeholder, in both builds.

To repeat: the conformance case `validate-decision-decided-by-unknown`.

Fix: both builds check `decidedBy` of each decision, whatever its status. The
same case pins it. The cases `document-html-misspelled-role-keys` and
`document-questions-misspelled-role-keys` pin that the document for everyone
does not give the new problem.

## BUG-102 — generate sql and seed: a SQL Server text loses a letter outside the code page of the database

- Reported: 2026-12-29, found while fixing BUG-097
- Closed: 2026-12-29, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-102`

The generated SQL wrote each text for SQL Server without the `N` prefix. SQL
Server reads such a text through the code page of the database. A letter that
the code page does not have becomes another letter. So the check of an enum
with the value `Ω` refused `Ω` and accepted the other letter. A default, a
check constraint, the condition of a filtered index and the rows of
`seed.sql` had the same fault.

Expected: the database holds and compares each letter as the design writes it.

To repeat, on an amd64 host whose user accepted the licence of SQL Server:
`ACCEPT_SQLSERVER_LICENCE=yes bash scripts/test-enum-checks.sh sqlserver`.

Fix: text with a letter outside ASCII has the `N` prefix on SQL Server. A
project on an older snapshot gets its checks, constraints and filtered indexes
with such text again in a contract migration. A default gets a warning.
ADR-267 gives the reasons. The cases `generate-sql-text-sqlserver` and
`generate-sql-text-sqlserver-upgrade` and the tests `TestQuote`,
`TestDifferUnicodeText`, `TestDifferUnicodeEscape` and `TestLiterals` pin it.

## BUG-103 — generate sql: an enum that loses its longest value gets a narrower column in the expand file

- Reported: 2026-12-29, found while fixing BUG-097
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-103`

The column of an enum is as wide as the longest value of the enum. When that
value went, the generator wrote the narrower column in the expand file. The
step fails while a row holds the old value, and the version that runs can
still write it. No message said that the step can lose data. Without
`destructive: true` the run stopped only because the check got fewer values.
With an override whose enum row has no check, nothing stopped it.

A field that also became nullable had the same fault a second time. MariaDB
and SQL Server write the type of the column again in that statement, and it
had the new width. A text field with a smaller `maxLength` had this fault too.

Expected: a narrower column is a contract step that needs `destructive: true`
(ADR-030).

To repeat: `go test ./cmd/specarch -run TestConformance/generate-sql-enum-narrower`
on the commit before the fix.

Fix: the generator compares the longest values where the row writes the width
of an enum. The statement that makes a column nullable keeps the width that
the column has until the contract file. The case `generate-sql-enum-narrower`
and the test `TestDifferEnumNarrower` pin it.

## BUG-104 — generate sql: an enum of integers, dates or another type with its own row has no check of its values

- Reported: 2026-12-29, found while fixing BUG-097
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-104`

The generator took the check of an enum from the type row of the field, and
only the row of a string enum has one. So an integer enum, and a string enum
with a format that has its own row (`date`, `uuid`, `decimal` and the like),
had a column that takes a value outside the list. No message said so. This was
the same on each dialect. On Oracle, `seed.sql` also gave a base64 value of
such an enum to the BLOB column as text, and the engine refused the row
(ORA-01465).

Expected: the database refuses a value outside the list, or a warning says
that it cannot.

To repeat: `bash scripts/test-enum-checks.sh postgresql` on the commit before
the fix.

Fix: the generator writes the check itself, with each value as a literal of
the column's type. Where a dialect cannot hold the check, a warning at the
field says why. A project on an older snapshot gets the check in a contract
migration. ADR-268 gives the reasons. The seven cases
`generate-sql-typed-enum-*`, the tests in `internal/gensql/enums_test.go` and
`TestTypedEnum` of the seed generator pin it.

## BUG-105 — extract database: the mapping names the schema of a table, and generate sql refuses it

- Reported: 2026-12-30, found while fixing BUG-098
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-105`

`specarch extract database --implementation-out` wrote the target of a table
outside `public` as `table lending.loans`, and no `namespace` at the entity.
`specarch generate sql` refuses such a mapping (ADR-265). So no migration
could be generated from the output for a database with more than one schema.

Expected: `generate sql` accepts the output of the reader.

To repeat: `go test ./cmd/specarch -run TestExtractedDatabaseGeneratesSQL` on
the commit before the fix.

Fix: the reader writes the schema as the `namespace` of the entity, and the
mapping names the table alone. A plain index with the derived name gets no
`name`. A schema whose name is not in snake_case cannot be a namespace. It
stays in the mapping, and one must question for each such schema asks for the
name. So `generate sql` accepts the output for `public` and for each schema in
snake_case. For another schema name it stops with exit status 1, until a
person writes the namespace at the entity and removes the schema from the
mapping. The owner accepted this on 2026-12-30. The cases
`extract-database-namespace` and `extract-database-schema-not-snake-case` and
the tests `TestExtractedDatabaseGeneratesSQL` and
`TestExtractedDatabaseSchemaNotSnakeCase` pin it.

## BUG-106 — extract go: an entity of a table outside public has no namespace

- Reported: 2026-12-30, found while fixing BUG-105
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-106`

`specarch extract go` read the schema of a table that `NewModelDBTable`
declares, and put it only into the name of the entity. It wrote no
`namespace`. `specarch extract database` writes the schema as the `namespace`
of the entity (ADR-265). So the two readers gave different entities for one
table.

Expected: `extract go` writes the `namespace` that `extract database` writes,
none for `public`, and the same result for a schema whose name is not in
snake_case.

To repeat: `go test ./cmd/specarch -run
TestConformance/extract-go-dxlib-tables-seeds` on the commit before the fix.

Fix: the reader writes the schema as the `namespace` of the entity, also when
it cannot read the fields of the table. A schema whose name is not in
snake_case cannot be a namespace. The entity then has none, and one must
question for each such schema asks for the name. The cases
`extract-go-dxlib-tables-seeds` and
`extract-go-dxlib-schema-not-snake-case` and the test
`TestExtractGoAndDatabaseAskOneNamespace` pin it.

## BUG-107 — extract database: an index on a table in a quoted schema gets a wrong reason

- Reported: 2026-12-30, found while fixing BUG-105
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-107`

`specarch extract database` did not write a plain index into the mapping when
the name of the table's schema needs quotes in SQL, such as `"Sales"`. The
line and the could question said that the index "has an expression, a condition,
an order, included columns or a method other than btree". It had none of them.
The pattern `indexDefinition` did not read a quoted name. PostgreSQL also
quotes some keywords, so an index on `"user"."order"` had the same fault. So had
an index with a quoted name or a quoted column.

Expected: the plain index stands under `indexes` of the mapping, as for any
other table. A reason that the reader gives is the real one.

To repeat: `go test ./cmd/specarch -run
TestConformance/extract-database-index-quoted-names` on the commit before the
fix.

Fix: `extract database` and `check` read a quoted name as the name without the
quotes. An index whose name the mapping must hold and that is not in
snake_case gets that reason. An index on a column that the reader left out
gets that reason. The case `extract-database-index-quoted-names` and the tests
`TestPlainIndexColumns` and `TestCheckReadsQuotedIndexNames` pin it.

## BUG-108 — check: the derived name of a plain index holds the schema that the mapping names

- Reported: 2026-12-30, found while fixing BUG-098
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-108`

An index under a mapping can have no name. Its name is then
`ix_<table>_<columns>`. When the entity had no `namespace` and its mapping
named the schema, as `table public.copies`, the schema went into the name too.
So `specarch check` looked for `ix_public.copies_branch_code` and reported
`index_not_in_database`. It also reported the real index as
`index_not_listed`.

Expected: `check` finds `ix_copies_branch_code`.

To repeat: `go test ./cmd/specarch -run TestConformance/check-catalogue` on
the commit before the fix.

Fix: the name is made of the table's own name, as point 2 of ADR-265 says. The
case `check-catalogue-mapped-schema` pins it, for `public` and for another
schema.

## BUG-109 — check: the derived name of a check constraint holds the schema that the mapping names

- Reported: 2026-12-30, found while fixing BUG-108
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-109`

A type row, an optional value kept in several columns or a soft delete gives a
check with a derived name, `ck_<table>_<column>`. When the entity had no
`namespace` and its mapping named the schema, as `table public.copies`, the
schema went into the name too. So `specarch check` looked for
`ck_public.copies_label` and reported `check_not_in_database`. It also
reported the real check as `check_not_specified`.

Expected: `check` finds `ck_copies_label`.

To repeat: `go test ./cmd/specarch -run TestConformance/check-catalogue` on
the commit before the fix.

Fix: the name is made of the table's own name, as point 2 of ADR-265 says. The
case `check-catalogue-mapped-schema` pins it for a list of values and for an
optional value. The test `TestMappedSchemaCheckNames` also pins it for the
soft delete.

## BUG-110 — document: an open question with no kind gives the text (must, )

- Reported: 2026-12-29, found while fixing BUG-100
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-110`

A document gives the priority and the kind of an open question in parentheses.
For a question with no `kind`, the html, questions, techspec and requirements
documents gave `(must, )`, with nothing after the comma. They did so with and
without `--audience external`. The missing key has its own error.

Expected: `(must)`.

To repeat: `go test ./cmd/specarch -run TestQuestionWithNoKind` on the commit
before the fix.

Fix: the parentheses hold only the keys that the question has, of priority,
kind and certainty. With none of them there are no parentheses. The message of
the question in the problems file is made the same way, because the html page
shows it. The cases `document-questions-question-no-kind`,
`document-techspec-question-no-kind`,
`document-requirements-question-no-kind` and
`document-html-internal-decider-problems` and the test
`TestQuestionWithNoKindGivesItsPriority` pin it.

## BUG-111 — gaps --next: a question with no kind gives the text (must, )

- Reported: 2026-12-30, found while fixing BUG-110
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-111`

`specarch gaps --next` gives the priority and the kind of the question in
parentheses. For a question with no `kind`, it wrote `(must, )`, with nothing
after the comma. For a question with a `certainty` too, it wrote
`(should, , suspected)`. The missing key has its own error.

Expected: only the keys that the question has, `(must)`.

To repeat: `go test ./cmd/specarch -run
TestConformance/gaps-next-question-no-kind` on the commit before the fix.

Fix: `gaps --next` makes the parentheses with the same function as the
documents and the problems file. With none of the three keys there are no
parentheses. The case `gaps-next-question-no-kind` and the test
`TestNextTextParentheses` pin it.

## BUG-112 — generate sql and seed: a MariaDB text loses its backslash

- Reported: 2026-12-30, found while fixing BUG-102
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-112`

The generated SQL wrote a backslash of a text once for MariaDB. MariaDB reads
it as an escape, so `front\desk` became `frontdesk`, and `back\new` got a line
feed. The check of the enum refused `front\desk` and accepted `frontdesk`. A
default and a check constraint had the same fault. The engine refused
`seed.sql` when a list of labels held a quote, because the text was not JSON.
It refused the whole migration when a text ended in a backslash.

Expected: the database holds and compares each text as the design writes it.

To repeat: `bash scripts/test-enum-checks.sh mariadb` on the commit before the
fix.

Fix: each backslash is written twice on MariaDB. A file with one takes the mode
`NO_BACKSLASH_ESCAPES` out of its session and gives the mode back. A project on
an older snapshot gets its checks and constraints with such a text again in a
contract migration, and its defaults again. ADR-269 gives the reasons. The
cases `generate-sql-text-mariadb` and `generate-sql-text-mariadb-upgrade` and
the tests `TestQuote`, `TestDifferBackslash`, `TestDifferBackslashDefaultLast`,
`TestDifferBackslashConstraint`, `TestConditionBackslash` and `TestLiterals`
pin it.

## BUG-113 — generate sql: an enum column on SQL Server is too narrow for a value with an emoji

- Reported: 2026-12-30, found while fixing BUG-102
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-113`

The width of an enum column was the number of characters of the longest value.
SQL Server counts byte-pairs, and a letter outside the basic plane, such as an
emoji, is two of them. So a value of two emoji did not fit in `NVARCHAR(2)`,
and the engine refused it with Msg 2628.

Expected: the column holds each value of the enum.

To repeat, on an amd64 host whose user accepted the licence of SQL Server:
`ACCEPT_SQLSERVER_LICENCE=yes bash scripts/test-enum-checks.sh sqlserver` on
the commit before the fix.

Fix: the width on SQL Server is the number of byte-pairs. A project on an older
snapshot gets the wider column in an expand migration, and a view over it is
made again. ADR-269 gives the reasons. The cases
`generate-sql-enum-width-sqlserver` and
`generate-sql-enum-width-sqlserver-upgrade` and the test `TestDifferEmojiWidth`
pin it.

## BUG-114 — generate sql: a MariaDB column loses its default when a migration writes its type again

- Reported: 2026-12-30, found in the review of the fix of BUG-112
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-114`

On MariaDB, a change of the type of a column, or of whether it can be NULL, was
`ALTER TABLE ... MODIFY` with the whole definition of the column. `alterType`
in `internal/gensql/diff.go` wrote the type and `NULL` or `NOT NULL`, and no
`DEFAULT`. MariaDB then dropped the default of the column. No warning said so,
and the snapshot still recorded the default, so no later migration set it. An
insert without the column was then refused, or stored NULL.

Two defaults that a migration sets itself in the expand file had the same
fault, because a `MODIFY` after them dropped them. One is the `currentTime`
default of a snapshot before type-rendering 1.4.1 (`diffField`). The other is
the default of a typed enum (`diffTypedEnum` in `internal/gensql/enums.go`),
when the contract file wrote the column again.

The default of an enum with a backslash waits for the contract file (ADR-269).
When the expand file wrote that column again, its `MODIFY` dropped the old
default. So the column had no default between the two files.

Expected: the column keeps its default after each migration file.

To repeat: in a MariaDB project with a first migration, take a field with a
`default` out of `required` and run `specarch generate sql` on the commit before
the fix. The next migration holds `MODIFY <column> <type> NULL` with no `DEFAULT`.

Fix: each `MODIFY` names the default of its column, in the form that
`CREATE TABLE` gives it. This includes a generated default and the literal of a
typed enum. A default with a backslash that an older generator wrote stays as
the table has it until the step that sets it again. ADR-269 gives the reasons.
The tests `TestDifferKeepsDefault`, `TestDifferBackslashDefaultLast` and
`TestDifferDateTimeDefault` and the case `generate-sql-default-mariadb-upgrade`
pin it. `scripts/test-enum-checks.sh mariadb` takes each default on the engine.

A table that lost a default before the fix does not get it back, because the
snapshot does not show the loss. A person sets it by hand:
`ALTER TABLE <table> ALTER COLUMN <column> SET DEFAULT <value>`.

## BUG-115 — generate sql: a column that gets wider and required is NOT NULL in the expand file

- Reported: 2026-12-30, found while fixing BUG-103
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-115`

On MariaDB and SQL Server, a change of the width of a column writes the type
and `NULL` or `NOT NULL` in one statement. When a field got a longer
`maxLength` and became required in one run, the expand file held `NOT NULL`
already. That step stops while a row holds NULL. An enum that got a longer
value and became required had the same fault. PostgreSQL and Oracle write the
two changes in two statements and were right.

Expected: the expand file makes the column wider and keeps it nullable. Only
the contract file has `NOT NULL`, as ADR-030 says.

To repeat: `go test ./internal/gensql -run TestDifferWiderAndRequired` on the
commit before the fix.

Fix: the step that makes the column wider keeps `NULL` when the column was
nullable. The tests `TestDifferWiderAndRequired` and
`TestDifferBackslashDefaultLast` pin it.

## BUG-116 — generate sql: a PostgreSQL list of enum values keeps its old width when the enum gets a longer value

- Reported: 2026-12-30, found while fixing BUG-103
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-116`

On PostgreSQL, a list of enum values is an array whose items are as wide as
the longest value of the enum. For `states`, a list of `LoanStatus` with the
values `open` and `lost`, the column is `VARCHAR(4)[]`. When the enum got the
value `returned`, no migration changed the column, and no message said so. The
database then refused the new value. The generator read the old width of the
list from the enum of today, so it saw no change.

Expected: the expand file makes the column `VARCHAR(8)[]`. A narrower list is
a contract step that needs `destructive: true` (ADR-030).

To repeat: `go test ./internal/gensql -run TestDifferEnumList` on the commit
before the fix.

Fix: the generator reads the old width of a list from the values that the
snapshot records, and compares the widths of the items. A view over a list of
lists of the enum is made again too, because PostgreSQL refuses to change a
column that a view reads. The test `TestDifferEnumList` pins it.

A project that generated its migration before the fix keeps the column too
narrow. Its snapshot holds the longer value already and not the width of the
column, so no later migration changes it. A person writes the step by hand:
`ALTER TABLE <table> ALTER COLUMN <column> TYPE VARCHAR(<longest>)[]`.

## BUG-117 — generate sql: Oracle refuses the table of a date-time with a default

- Reported: 2026-12-30, found while fixing BUG-104
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-117`

On Oracle, a date-time that is no enum and has a default got the default as a
text, `DEFAULT '2026-07-01T00:00:00Z'`. Oracle reads a text by the settings of
the session, so it refused `CREATE TABLE` with ORA-01843.

Expected: a literal of the column, `TIMESTAMP '2026-07-01 00:00:00 +00:00'`, as
an enum has it.

To repeat: `go test ./internal/gensql -run DateTimeDefault` on the commit before
the fix, or `scripts/test-enum-checks.sh oracle` there.

Fix: the default is a literal of its column (ADR-270). The next migration sets
it again in a table of an older generator. The tests `TestDateTimeDefault` and
`TestDifferDateTimeDefault` pin it.

## BUG-118 — generate sql: the default of a date-time on MariaDB has no nine digits of a second

- Reported: 2026-12-30, found while fixing BUG-104
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-118`

On MariaDB, an instant is UTC text with nine digits of a second. The default of
a date-time that is no enum was the text of the design, `2026-07-01T00:00:00Z`.
So a row that took the default sorted after an instant half a second later, and
was not equal to the same instant that a service writes.

Expected: `2026-07-01T00:00:00.000000000Z`, as each other value of the column.

To repeat: `go test ./internal/gensql -run DateTimeDefault` on the commit before
the fix, or `scripts/test-enum-checks.sh mariadb` there.

Fix: the default has the nine digits (ADR-270). The next migration sets it again
in a table of an older generator, with a warning, and a person corrects the rows
that took the older default. The tests `TestDateTimeDefault` and
`TestDifferDateTimeDefault` pin it.

## BUG-119 — validate: an enum value that is not of the type of its field gives no finding

- Reported: 2026-12-30, found while fixing BUG-104
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-119`

`specarch validate` did not compare an enum value with the type and the format
of its field. `enum: [1, 2147483648]` on an int32 and `enum: ["2026-02-30"]` on
a date passed. Only `generate sql` reported the value, and only for a field of
an entity.

Expected: an `enum_value` error at the value, in each place that lists values.

To repeat: `go test ./cmd/specarch -run TestConformance/validate-enum-value-type`
on the commit before the fix.

Fix: both validator builds check each value (ADR-268, point 7). The Go build and
`generate sql` share the check, in `internal/enumvalue`. The conformance case
`validate-enum-value-type` pins it.

## BUG-120 — generate sql: an encrypted enum of plain strings gets no check and no warning

- Reported: 2026-12-30, found while fixing BUG-104
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-120`

A field that is encrypted at rest holds the ciphertext, so the database cannot
check the values of its enum. An enum of integers or dates got a warning that
says so. An enum of plain strings, in the field or by reference, got no check
and no message.

Expected: the same warning at the field, on each dialect.

To repeat: `go test ./internal/gensql -run TestStringEnumEncrypted` on the
commit before the fix.

Fix: each encrypted enum gets the warning. The test `TestStringEnumEncrypted`
pins it.

## BUG-121 — generate sql: a string field that becomes an enum gets its check in the expand file

- Reported: 2026-12-30, found while fixing BUG-104
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-121`

When a plain string field got an enum, the expand file held the check of its
values. The version that runs can still write a value outside the list, so the
database refused it, and the step failed while a row held such a value. An
integer or a date that becomes an enum had its check in the contract file
already (ADR-268).

Expected: the check is a contract step that needs `destructive: true`
(ADR-030).

To repeat: `go test ./internal/gensql -run TestDifferStringEnumNew` on the
commit before the fix.

Fix: the check is in the contract file. The test `TestDifferStringEnumNew`
pins it.

## BUG-122 — generate sql: Oracle refuses the table of a date, a time or base64 with a default

- Reported: 2026-12-30, found while fixing BUG-117
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-122`

On Oracle, the default of a field that has no enum is the text of the design.
Oracle does not read that text as a value of the column, so it refuses the
table. A run on Oracle Database Free 23.9 gives:

| Field | Default in the migration | Oracle |
| --- | --- | --- |
| format `date` | `DATE DEFAULT '2026-07-01'` | ORA-01861 |
| format `time` | `INTERVAL DAY(0) TO SECOND(0) DEFAULT '09:00:00'` | ORA-01867 |
| format `byte` | `BLOB DEFAULT 'AQI='` | ORA-01465 |
| format `duration` | `INTERVAL DAY TO SECOND DEFAULT 'P7D'` | accepted, 7 days |

Expected: a literal of the column, as the default of an enum of the same type
has (ADR-268) and as the default of a date-time has (ADR-270).

To repeat: give a `date` field without an enum a default, run
`specarch generate sql` for Oracle, and run the expand file.

Fix: the default is a literal of its column (ADR-273). Oracle took two older
defaults: a date in a session with its format, and base64 that is also
hexadecimal digits, as other bytes. So the next migration sets each such default
again. The tests `TestOracleDefault` and `TestDifferOracleDefault` pin it, and
`scripts/test-enum-checks.sh oracle` runs it on the engine.

## BUG-127 — generate sql: a list with a width that did not change stops each later migration

- Reported: 2026-12-30, found while fixing BUG-112
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-127`

A field `labels: { type: array, items: { type: string, maxLength: 20 } }` had
its first migration. After any change of the same table, `specarch generate sql`
stopped with `the type of labels changed`, although the list did not change.
Items with a precision and a scale gave the same error. A number default with a
zero at its end, such as `1.50`, gave `the default of labels changed`.

The generator compared the field in the last snapshot with the field in the
specification. The snapshot is YAML, so its numbers have another type in the
program, and `1.50` is `1.5` there.

Expected: a field that did not change gets no step and stops no migration. A
real change of the items or of the default is still refused.

To repeat: `go test ./internal/gensql -run TestDifferUnchangedNumbers` on the
commit before the fix.

Fix: the generator compares the field in the last snapshot with the field in
the snapshot of now. The test `TestDifferUnchangedNumbers` pins it on each
dialect.

## BUG-128 — generate sql: a text of maxLength characters with an emoji does not fit its SQL Server column

- Reported: 2026-12-30, found while fixing BUG-113
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-128`

A text field with `maxLength: 20` had the column `NVARCHAR(20)` on SQL Server.
The number there counts byte-pairs, and an emoji is two of them. So the engine
refused a text of 11 emoji with Msg 2628, though the design allows 20.

Expected: a text of `maxLength` characters fits the column, or the generator
says why it cannot.

To repeat: `ACCEPT_SQLSERVER_LICENCE=yes bash scripts/test-enum-checks.sh
sqlserver` on the commit before the fix.

Fix: the type-rendering idiom, version 1.4.3, gives a text column two byte-pairs
for each character, and `NVARCHAR(MAX)` above 2000 characters. A project on an
older snapshot gets the wider columns in an expand migration. The foreign keys
and the filtered indexes over them are dropped before and added after. A longer
`maxLength` under such a key or index needed that too, and the engine refused it
before (Msg 5074). ADR-271 gives the reasons. The tests in
`internal/gensql/textwidth_test.go` and the cases
`generate-sql-text-width-sqlserver` and
`generate-sql-text-width-sqlserver-upgrade` pin it.

## BUG-131 — The layout of the Go implementation file leaves out packages that the code imports

- Reported: 2026-12-30, found while fixing BUG-111
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-131`

`internal/generate` imports 8 packages that had no entry under `layout` in
`spec/implementation/go/specarch.go.specarch-implementation.yaml`. So its
`dependsOn` could not name them, and the component diagram did not show them.
The other packages had the same fault. In all, 15 imported packages had no
entry. 8 entries also left out a package that had an entry, such as
`internal/expr` in `internal/genui`.

Expected: each package that the Go code imports has an entry, and `dependsOn`
names each package of the module that the entry imports.

To repeat: `go test -run TestLayoutMatchesImports ./cmd/specarch` on the commit
before the fix.

Fix: the 15 entries are added, and each `dependsOn` is written from the imports.
A package that imports no other package of the module has an empty list. The
test `TestLayoutMatchesImports` in `cmd/specarch/layout_test.go` compares the
layout with the imports, so a new import with no entry fails the tests.

## BUG-132 — The diagram tests count the documents of another worktree

- Reported: 2026-12-30, found by the check before a landing
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-132`

`eachBlock` in `internal/diagram/diagram_test.go` reads each Markdown file under
the repository. It also read the folder `.worktrees`, which holds a second
checkout of the repository with changes that are not on `main`. So the tests
counted each diagram twice, and the change of one branch stopped another:
`213 small jogs over every block, more than 83`.

Expected: the tests read the files of their own checkout only.

To repeat: `git worktree add .worktrees/other`, then
`go test ./internal/diagram`.

Fix: the walk skips the folder `.worktrees`. Git ignores that folder, and a
checkout in it runs the same tests on its own documents. The limits do not
change.

## BUG-133 — A diagram draws two edges that swap places on one line

- Reported: 2026-12-30, found while fixing BUG-131
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-133`

Between two ranks of a graph, one edge can go from a to b and another from b to
a. The router then drew a part of the two edges on one line, so a reader could
not tell them apart. The component diagram of `docs/techspec.md` had two such
pairs: `share a line` in `TestConnectorRules`. Three or more edges that take
each other's places in turn had the same fault.

The router gave each edge one track between two ranks. An edge that leaves where
another one arrives needs the track before it. Here each edge needs the track
before the other, so no order is correct.

Expected: no two edges share a line (`docs/diagram-style.md`, point 5, rule 3).

To repeat: `go test ./internal/diagram -run
'TestSwappedEdgesShareNoLine|TestConnectorRulesOnRandomGraphs'` on the commit
before the fix.

Fix: one of these edges changes track between the two ranks, at a place 12 units
clear of each other line. Its first part is before the other edges and its
second part is after them. A graph with no such edges keeps its drawing. The two
tests pin it, on two small graphs and on 1000 random ones.

## BUG-123 — extract go: generate sql repeats the namespace in the name of a table

- Reported: 2026-12-30, found while fixing BUG-106
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-123`

`specarch extract go` gives a dxlib table outside `public` an entity whose name
holds the schema, such as `DeskLoans` for `desk.loans`. It writes no mapping of
the table, with or without `--implementation-out`. So `specarch generate sql`
makes the name of the table from the name of the entity, and writes
`CREATE TABLE desk.desk_loans`. `specarch extract database` without
`--implementation-out` gives the same result. A merge with the mappings of
`extract database --implementation-out` gives the right name.

Expected: the output of `extract go` says that the table is `loans`.

To repeat: run `specarch extract go` on a module that declares the table
`desk.loans`, add an implementation file with an `sql` target, and run
`specarch generate sql --unapproved`.

Also, for a schema whose name is not in snake_case, `generate sql --unapproved`
on the output of `extract go` wrote a table with no schema and ended with exit
status 0. On the output of `extract database --implementation-out`, it stops
with exit status 1.

Fix: with `--implementation-out`, `extract go` writes the mapping of each table
that `NewModelDBTable` declares. One function gives the target to both readers.
A schema whose name is not in snake_case stays in the target, so
`specarch generate sql` stops for it. Without `--implementation-out`, each of
the two readers asks one should question at the entities whose tables would get
another name. The question gives the name of each such table, and
`specarch generate sql` stops with exit status 1 while it is open.

The steps above do not use `--implementation-out`. With `--unapproved` they
still write `desk.desk_loans`, and a table with no schema for a schema whose
name is not in snake_case, with exit status 0. The file is marked `Draft` and
names the open question. The owner accepted this for a draft (ADR-265). Without
`--unapproved`, the same steps stop with exit status 1. With
`--implementation-out` and its mappings in the implementation file, they write
`desk.loans`.

The cases `extract-go-dxlib-table-mappings`, `extract-go-dxlib-tables-seeds`
and `extract-go-dxlib-schema-not-snake-case` and four tests in
`cmd/specarch/extract_test.go` pin it.

## BUG-135 — generate sql writes nothing when an encrypted field becomes required

- Reported: 2026-12-30, found while fixing another bug of the SQL generator
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-135`

A text field with `atRest: encrypted` goes from optional to required. `specarch
generate sql` wrote no migration file and gave no message. Only `snapshot.yaml`
changed, so no later run wrote the step, and the column stayed nullable. A field
that goes from required to optional had the same fault: the column stayed `NOT
NULL`, and the engine refused a row without the value. With `lookup: hash`, the
hash column beside it had the fault too. All four dialects were affected.

The generator stopped at an encrypted field before it compared whether the
column can be NULL, because the type of the ciphertext does not follow the
width of the field.

Expected: a step for each of these changes, or a message at the field
(ADR-030).

To repeat: `go test ./internal/gensql -run TestDifferEncryptedNullable` on the
commit before the fix.

Fix: the contract file makes the column and its hash column `NOT NULL`, and the
expand file makes them nullable. Without `destructive: true`, the change to
required is an error of the `sql` target that names the column. SQL Server
refuses `NOT NULL` on a hash column that a unique constraint reads (Msg 5074),
so a warning at the field names each one to drop first and to add again. The
test pins this on each dialect.

A project that ran the older generator over such a change does not get the step,
since its snapshot has the new rule already. Write it by hand. For a required
field `note` of the table `books`, first fill each row that holds NULL. Then:

| Dialect | Statement |
|---|---|
| PostgreSQL | `ALTER TABLE books ALTER COLUMN note SET NOT NULL;` |
| SQL Server | `ALTER TABLE books ALTER COLUMN note VARBINARY(MAX) NOT NULL;` |
| Oracle | `ALTER TABLE books MODIFY (note NOT NULL);` |
| MariaDB | `ALTER TABLE books MODIFY note LONGBLOB NOT NULL;` |

Where the field has `lookup: hash`, do the same for `note_hash`, whose type is
`CHAR(64)`. On MariaDB, name the default of the column too, since a `MODIFY`
without it drops the default. For an optional field, write `DROP NOT NULL` on
PostgreSQL and `NULL` in place of `NOT NULL` on the others.

## BUG-125 — generate sql: a table or a namespace whose name is a keyword of SQL gets no quotes

- Reported: 2026-12-30, found while fixing BUG-107
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-125`

`specarch generate sql` wrote the name of a table and of its namespace
without quotes. For an entity `UserOrder` with the namespace `user` and the
table `order`, it wrote `CREATE TABLE user.order (` and
`CREATE INDEX ix_order_placed_on ON user.order (placed_on);`. PostgreSQL
refused this: `syntax error at or near "user"`. The generator gave no warning. A
mapping of `specarch extract database` can hold such a name, because a database
can have such a table.

The other names had the same fault: a column, a view, an index, a constraint and
the role of a policy. So had the other three dialects.

Expected: SQL that the database accepts, or a problem at the entity that names
the keyword.

To repeat: give an entity `namespace: user` and its mapping
`target: table order`, and run `specarch generate sql`. Then run the migration
on PostgreSQL.

Fix: a statement writes a name that the engine refuses bare in the quotes of the
dialect (ADR-274). MariaDB refuses the index or unique constraint `primary` in
quotes too, Oracle the column `rowid`, SQL Server the namespace `public` and
PostgreSQL the role `none`. Each is an error at its element.

The cases `generate-sql-keyword-names-<dialect>` and their upgrades pin it, with
the tests in `internal/gensql/names_test.go`. `scripts/test-sql-names.sh` applies
these migrations to each engine. It also tries each keyword of the engine.

## BUG-136 — extract go --implementation drops each import of a module's root package

- Reported: 2026-12-30, found by reading the code
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-136`

The root package of a Go module has the layout key `.`. `layoutKey` in
`internal/extract/golang_layout.go` got an empty text for that package, and an
empty text matches no key. So an entry that imports the root package got no
arrow to `.`, and no message said so. When the module is in a folder of the
repository, the files of the root package had the same fault: the output had no
entry `.` at all.

Expected: `dependsOn` names `.` for each entry that imports the root package,
and the entry `.` is in the output.

To repeat: `go test ./cmd/specarch -run
'^TestConformance$/^extract-go-layout-root-package(-in-folder)?$'` on the commit
before the fix.

Fix: the empty text is read as `.`. The key `.` holds the root package alone, so
a folder with no entry does not give its imports to it. The two cases in
`spec/tests/` pin it, one with the module at the root of the repository and one
with the module in a folder.

## BUG-134 — A diagram draws an edge through a node that no arrow touches

- Reported: 2026-12-30, found while fixing BUG-133
- Closed: 2026-12-30, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-134`

In a diagram that runs across, an edge could run through a node, and its label
could lie on the node. A reader could not follow the edge. Of 25,000 random
graphs, 8 had the fault. One is seed 2231 of `randomGraph` in
`internal/diagram/connect_test.go`: `n4->n2 runs through n0`. In each case, no
arrow touched the node.

The layout puts such nodes in a grid under the rest of the graph. There were two
causes:

- The grid started 24 units below the lowest node that an arrow touches. An edge
  that leads back runs outside the nodes, so its line could be lower. The label
  of a loop could be lower too.
- A cell of the grid had no room for the loops of its node. A loop, or its
  label, could meet the next node.

Expected: no edge runs through a node, and no label lies on one
(`docs/diagram-style.md`, point 5, rules 5 and 6).

To repeat: `go test ./internal/diagram -run TestEdgesClearOfUntouchedNodes` on
the commit before the fix.

Fix: the grid starts 24 units below the lowest node, line and label, and each
cell has room for the loops of its node. The test pins it, on the 8 random
graphs and on 4 small ones.

## BUG-129 — generate sql: a shorter maxLength of an indexed column fails on SQL Server

- Reported: 2026-12-30, found while fixing BUG-128
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-129`

A shorter `maxLength` makes the column narrower in the contract file, with
`ALTER TABLE ... ALTER COLUMN`. SQL Server refused this step while an index
read the column: `Msg 5074`, `The index 'ix_a2' is dependent on column
'code'`. A run on SQL Server 2022 showed this for a primary key, a unique
constraint, a plain index and a filtered index. A check and a default do not
stop the step. The generator gave no warning. An enum that lost its longest
value, and a decimal with fewer digits, had the same step.

Expected: a contract file that SQL Server accepts, or a problem at the field
that names what a person must drop first.

To repeat: give a SQL Server project a text field with `maxLength: 40` and a
unique constraint. Run `specarch generate sql`, change the `maxLength` to 30,
and run it again with `destructive: true`. Then run both migrations.

Fix: the contract file drops each unique constraint and plain index that reads
the column, changes the column, and adds each again (ADR-275). A primary key or a
foreign key over the column is an error at the field that names the key.

The case `generate-sql-read-column-sqlserver-upgrade` pins it, with the tests in
`internal/gensql/readers_test.go`. `scripts/test-column-changes.sh` applies the
migrations to SQL Server and compares the table with that of a first migration.

## BUG-142 — generate sql: a unique or indexed field that becomes required or optional fails on SQL Server

- Reported: 2026-12-31, found while fixing BUG-135
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-142`

Two changes of a field that is not encrypted gave a table that differs from the
design:

| Change | What the migration did | What SQL Server did |
|---|---|---|
| The field becomes required | `ALTER COLUMN ... NOT NULL` in the contract file | It refused the step while a unique constraint or an index read the column (Msg 5074) |
| A unique field becomes optional | It left the unique constraint | It refused the second row with NULL (Msg 2627) |

In the second case a later migration that dropped the constraint wrote
`DROP INDEX`, which the server refuses for a constraint (Msg 3723). The server
also refused a field that becomes optional while the condition of a unique
constraint read it. The generator gave no warning.

Expected: a migration that SQL Server accepts, and the constraints and indexes
that a first migration of the same design writes.

To repeat: give a SQL Server project an optional text field with a unique
constraint. Run `specarch generate sql`, make the field required, and run it
again with `destructive: true`. Then run both migrations.

Fix: the migration drops what reads the column first, and adds it again in the
form that a first migration gives it (ADR-275). The same tests as for BUG-129 pin
it.

A project that ran the older generator over a unique field that became optional
still has the unique constraint. `docs/generators.md` has a query that finds it
and the two statements that replace it.
## BUG-124 — extract database: the reason for an index leaves out three things that make it not plain

- Reported: 2026-12-30, found while fixing BUG-107
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-124`

`specarch extract database` gave one general reason for each index that is not
plain. It said that the index "has an expression, a condition, an order,
included columns or a method other than btree". An index with a collation, as
`(label COLLATE "C")`, an operator class, as `(label text_pattern_ops)`, or a
storage parameter, as `WITH (fillfactor='70')`, can have none of them.

Expected: the reason names what the index has.

To repeat: `go test ./cmd/specarch -run
TestConformance/extract-database-index-not-plain` on the commit before the fix.

Fix: the reader reads the parts of the definition, and the reason names each
thing that the index has, such as "this one has a collation and an order". The
new names are a collation, an operator class, a storage parameter and `NULLS
NOT DISTINCT`. When the reader cannot read the definition, the reason says so.
The case `extract-database-index-not-plain` and the test `TestNotPlainReason`
pin it.

## BUG-145 — document: the layout of a diagram with a subgraph can run for ever

- Reported: 2026-12-30, found while fixing BUG-134
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-145`

`specarch document` could run for ever on a normal diagram with a subgraph. It
gave no message and no output. The check of BUG-134 found this in 389 of 20,000
layouts of random graphs. One is seed 3 of `randomGraph` in
`internal/diagram/connect_test.go`, with `n1`, `n2`, `n4`, `n6` and `n8` in a
subgraph, drawn down.

The layout moves a subgraph past each frame before it, until it covers none. The
move is the limit of that frame less the start of the subgraph. After the move,
the start plus the move can be less than the limit, because of a rounding error.
The loop then found the same frame again and set the same move again.

Expected: the layout ends, and the frame of a subgraph holds only its own nodes.

To repeat: `go test ./internal/diagram -run TestLayoutWithSubgraphEnds` on the
commit before the fix. The test fails at its deadline of 30 seconds.

Fix: the loop makes a move only when it is larger than the one before. Each frame
gives one value, so the loop ends. A diagram whose layout ended before the fix
keeps its drawing. The test pins it, on 200 random graphs with a subgraph, down
and across.

## BUG-146 — The module builds with Go 1.27.3, which has five known vulnerabilities that the code reaches

- Reported: 2026-12-31, from the CI run of `main`
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-146`

The step Vulnerabilities of the CI job `check` failed on `main` from 2026-11-14.
The 19 steps after it did not run. `govulncheck ./...` found five
vulnerabilities of the Go standard library in go1.27.3:

| Vulnerability | Package | Fixed in |
|---|---|---|
| GO-2026-6859 | `net/http` | go1.27.4 |
| GO-2026-7038 | `encoding/json` | go1.27.5 |
| GO-2026-7049 | `net/http` | go1.27.5 |
| GO-2026-7051 | `net/http` | go1.27.5 |
| GO-2026-7052 | `net/http/internal/http2` | go1.27.5 |

CI takes its Go version from `go.mod`, which said `go 1.27.3`.

Expected: `govulncheck ./...` finds no vulnerability that the code reaches.

To repeat: `GOTOOLCHAIN=go1.27.3 govulncheck ./...` on the commit before the
fix. A newer Go on the computer hides the fault, because `go.mod` gives only the
minimum.

Fix: `go.mod` says `go 1.27.5`. A program that `go install` builds then uses
go1.27.5 or a later version.

## BUG-147 — Two steps of the CI job `check` compare with text that is older than the output

- Reported: 2026-12-31, found while fixing BUG-146
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-147`

Two steps of `.github/workflows/ci.yml` failed although the output of the program
is right:

| Step | What it expected | What the program writes |
|---|---|---|
| The estate example | `0 warnings` for `examples/estate/gateway` | One warning, `stakeholders_unconfirmed` |
| The notice board | `secret: true` at most two lines below `boardDatabasePassword` | The mark of `secret_unprotected` between them, so three lines below |

The estate step failed on `main` from 2026-11-03. From 2026-11-14, BUG-146
stopped the job before the two steps.

Why the output is right:

- The gateway lists no stakeholders. Then `validate` warns at line 1 of the root
  file (ADR-234, the case `validate-stakeholders-none`).
- The password is a secret setting with no `rotation`. Then `validate` warns at
  the `secret` of the setting (ADR-247, the case
  `validate-security-secret-unprotected`). The mark of a problem is a comment line
  above the entry (ADR-066).

Expected: each step passes on the right output and fails on another one.

To repeat: run the two steps on the commit before the fix.

Fix: the estate step expects exactly one warning and names its rule and its place.
The notice board step reads only the lines of that one setting, so a
`secret: true` of another setting does not pass.

## BUG-126 — gaps --next and document: a question with no decidedBy gives an empty name

- Reported: 2026-12-30, found while fixing BUG-111
- Closed: 2026-12-31, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-126`

`specarch gaps --next` names the person who decides in three lines. For a
question with no `decidedBy`, it wrote `- Decided by: ` with nothing after the
colon, `Put it to  alone` with no name, and the command
`specarch decide Q-1 --by ''`. That command cannot work. The `decide` array of
`--json` had the empty argument too.

The documents had the same fault. The questions document wrote `- Decided by: `
and `Decisions to take:  1.`. The techspec, requirements, brd and html
documents wrote `Decided by .`. The missing key has its own error.

Expected: each place says that no person is named. The command has a place for
the name, as it has `<answer>` for the answer.

To repeat: put the code of `internal/generate` from before the fix under the
tests of today, and run `go test ./internal/generate ./cmd/specarch -run
'NoDecider|TestConformance/.*no-decider'`.

Fix: a line that names the role says `no role named (decidedBy missing)`, as
the progress document does. A paragraph says `No role is named to answer it
(decidedBy missing).` The command has `--by "<stakeholder>"`. The last line of
`gaps --next` tells the reader to find the role and to write it under
`decidedBy` first. In the counts of the questions document, these questions
come last. Eight cases with `no-decider` in their names and the tests
`TestNextTextNoDecider` and `TestTakersNoDecider` pin it.

## BUG-072 — Open Dependabot alert for minimatch in the library lending example's web lock

- Reported: 2026-11-03 by the owner, from the repository's security tab (alert 100), against 1.5.0
- Closed: 2027-01-01, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-072`

Dependabot alert 124 (medium, GHSA-g3hv-75wg-m249, denial of service through
globparts amplification) was open for `minimatch` in
`examples/library-lending/web-nextjs/pnpm-lock.yaml`. GitHub withdrew the first
alert, 100, and showed the same advisory as alert 124. Alert 134
(GHSA-c859-jr93-m5j4) came later for the same package. The lock had two copies,
10.2.6 and 3.1.5. Each one is a lint-time tool of the example, and none is in
the built screens.

The entry waited for `eslint-plugin-react`, `eslint-plugin-import` and
`eslint-plugin-jsx-a11y` to take minimatch 11, because the advisory then covered
every version below 11.0.1. They still ask for `^3.1.2`. The two advisories now
start at 7.0.0 and at 7.4.0, so the copy 3.1.5 is not in them. Only 10.2.6 was,
and only `@typescript-eslint/typescript-estree` held it.

Expected: no open alert for `minimatch`.

To repeat: `gh api 'repos/SpecArch/specarch/dependabot/alerts?state=open&per_page=100'`,
or `osv-scanner scan source --lockfile pnpm-lock.yaml` in the example's folder.

Fix: the lock takes `typescript-eslint` 8.75.0 and `minimatch` 11.0.25.
`typescript-eslint` 8.73.0 was the first version that asks for minimatch 11.
minimatch 11.0.8 ends the two advisories, but six later ones cover it, and
11.0.25 is the first version outside all of them. The copy 3.1.5 stays for the
plug-ins, which cannot load minimatch 11. The accepted entry for
GHSA-g3hv-75wg-m249 is gone from `.dependency-allowlist.json`.

## BUG-148 — diagram: two loops on one node are drawn on the same line

- Reported: 2026-12-30, found while checking the connector rules on random graphs
- Closed: 2027-01-02, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-148`

A node with two arrows to itself gets both loops in one place. Both lines are
the same line, and both labels are in the same place, so a reader sees one
loop and cannot read the labels. The connector rules say
`open->open and open->open share a line`. The layout also keeps the room of one
loop only.

Expected: each loop of a node has its own line and its own label, and the
layout keeps room for all of them.

To repeat: draw this state diagram down or across.

    stateDiagram-v2
      [*] --> open
      open --> open : retry
      open --> open : timeout
      open --> closed : close

Fix: the loops of one node stand one round the other, each with its own two
ports, and the next loop stands 8 units further out. The node grows along the
ranks where its side is too short for the ports. The labels stand beyond
the outermost loop, one after the other along the ranks. The node keeps room
for each loop and for the row of labels. A node with one loop is drawn as
before. `TestLoopsOfOneNodeStandApart`, `TestLoopsOnRandomGraphs` and five
diagrams of `TestConnectorRulesUnderPressure` pin it.

## BUG-141 — extract swift: a dump with a call that has no plain name is refused whole

- Reported: 2026-12-31, found while removing the Swift build of the command
- Closed: 2027-01-02, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-141`

`specarch facts swift` writes a call whose callee is not a name or a member as
its text only, `{"text": ...}` (`callObject` in
`readers/swift/Sources/code-facts-swift/main.swift`). A call of a closure or of
the result of another call is one. `swCall` in `internal/extract/swift.go` has
no field `text`, and the dump is read with unknown fields refused. So `specarch
extract swift` reads nothing of the dump. It exits with 1 and prints
`is not a code-facts dump: json: unknown field "text"`.

Expected: the dump is read. A call that the reader cannot name is left out or
is a question, and the rest of the dump gives its result.

To repeat, on a Mac with Swift:

    specarch facts swift examples/library-lending/ios facts.json
    specarch extract swift --dry-run --out out facts.json

Fix: `swCall` has the field `text`. The dump is read, and the reader makes no
element from such a call. Where a question or a line names the call, it gives
the text of the call. The case `extract-swift-call-without-name` pins both. Its
dump is one that the reader of `specarch facts swift` wrote.

## BUG-149 — extract go: an import of a module package with no layout entry gives no message

- Reported: 2026-12-30, found while fixing BUG-136
- Closed: 2027-01-02, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-149`

`specarch extract go --implementation <file> --implementation-out <new file>`
writes under `dependsOn` the layout entries that the files of an entry import.
For an import of a package of the module that no layout entry holds, it wrote
no dependency and printed nothing. So the person did not see that the layout
has a gap, and the component diagram had one arrow too few.

Expected: one line names the package.

To repeat: give a module a package `internal/audit` that the command
`cmd/shelf` imports. Leave `internal/audit` out of the layout of the
implementation file, and run the command above.

Fix: the reader prints one line for each such package, after the line that
counts the entries. The line names the import path of the package, the entries
whose files import it, and the entry to add. No dependency is written for it,
as before. A package of another module whose path starts with the path of this
one gets no line. ADR-133 and `docs/conventions.md` say this. The case
`extract-go-layout-package-no-entry` and the test `TestGoLayoutOtherModules`
pin it.

## BUG-150 — extract go: a file outside the folder of the module gives its imports to a layout entry

- Reported: 2026-12-30, found while fixing BUG-136
- Closed: 2027-01-02, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-150`

When `go.mod` is in a folder of the repository, such as `service/`, and
`specarch extract go --implementation` reads a path above that folder, a Go
file outside the folder was matched with the layout keys as if it were in the
module. A file `main.go` at the root of the repository gave its imports to the
entry `.`. A file in `servicecmd/shelf/` gave its imports to the entry
`cmd/shelf`, because only the first letters of its folder are those of
`service`. So an entry got a dependency that its package does not have.

Expected: a file outside the folder of the module gives no dependency.

To repeat: put a module in `service/` and a file `main.go` at the root of the
repository that imports a package of the module. Give the layout the entry `.`
and run `specarch extract go --implementation <file> --implementation-out
<new file> .` at the root.

Fix: the reader leaves out each file whose folder is not the folder of the
module or a folder below it. ADR-133 and `docs/conventions.md` say this. The
case `extract-go-layout-file-outside-module` pins it.

## BUG-151 — document: a decidedBy of the wrong form is reported as missing

- Reported: 2026-12-31, found while fixing BUG-126
- Closed: 2027-01-02, completed
- Fixed by: the commit on `main` whose message says `Fixes BUG-151`

A question whose `decidedBy` is a list or a mapping, and not one role name,
printed `no role named (decidedBy missing)` in the questions and the progress
documents. The paragraph of an open question in the other documents said
`No role is named to answer it (decidedBy missing).` The key is there, so
`missing` is not exact. The schema error at the same entry gives the correct
reason.

Expected: the text names the wrong form.

To repeat: write `decidedBy: [clerk, owner]` at an open question, and run
`specarch document questions` and `specarch document progress`.

Fix: for a `decidedBy` that is a list or a mapping, the text is `no role named
(decidedBy is a list, not one role name)`, with `a mapping` for a mapping. The
paragraph says `No role is named to answer it (decidedBy is a list, not one
role name).` Such questions have their own row in the progress document and
their own count in the questions document, after the roles. A question with no
`decidedBy` keeps its text. The cases `document-questions-decided-by-wrong-form`,
`document-progress-decided-by-wrong-form` and
`document-techspec-question-decided-by-wrong-form` pin it. The last one has a
list and a mapping, and a second case gives it with `--language id`.
`specarch gaps --next`
still says `decidedBy missing` for such a question (BUG-152).
