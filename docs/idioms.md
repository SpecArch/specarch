# Idioms: one way to do each recurring thing

An idiom is a named, versioned statement of how to do one recurring
implementation concern. Examples are how an endpoint validates and refuses,
how a list pages and filters, and how a system audits and soft-deletes a
row. Others are how a secret reaches a process and how a log masks a
personal value. SpecArch ships a set of them, versioned with SpecArch. An
implementation file uses the shipped set by default. It may override an
idiom, whole or part by part, in a file of its own. SpecArch records every
override, with its reason, and reports it. The validator, the documents and
the generators follow the idiom that results. This is the owner's decision
of 2026-10-08, and this document is its design. It says what an idiom is,
its file and where it lives. It says how an implementation file uses and
overrides one, and how a project learns that a newer template exists. It
says what the validator checks, and the first set, written from dxlib.

The reason for idioms is the second principle of `docs/principles.md`: keep
the changing apart from the fixed. A project's design changes with the
project. How a Go service pages a list does not. So write it once, let every
generator and agent read it, and change it on purpose. Without idioms, every
implementation file restates the same conventions in prose, each slightly
differently. A generator or an agent then has nothing to follow but that
prose. dxlib is the proof that the conventions are stable: a dozen of them
have carried every service that the owner built on it, unchanged.

## What an idiom is

An idiom belongs to the implementation side of the boundary in
`docs/conventions.md`. It never adds design: it cannot declare an entity, an
operation or a permission. It reads the design, through keywords it names,
and says how one stack carries what the design says. It has three parts:

1. **The contract**: statements that hold on every stack. The validator or a
   generator can check each where that is possible. Otherwise it is marked
   as guidance. A guidance statement is for the agent or person
   who writes the code. SpecArch enforces a checkable one.
2. **The renderings**: per stack, the libraries, the settings, the derived
   names and the code shape that carry the contract. A stack is a language,
   a dialect or a UI framework. Examples are `go`, `swift` and `dart`.
   Another is `sql` with one rendering per dialect. Another is
   `nextjs-carbon` for a web front end.
3. **The tests**: the design-test cases that the idiom implies for every
   element it applies to. They are derived the way `docs/test-generation.md`
   derives cases from the design.

The rule from `docs/extraction.md` applies to every idiom: a keyword that no
tool checks is a defect. A contract statement therefore says what checks it.
An idiom whose every statement is guidance is still an idiom. But the
document says so, so a reader knows that it is advice and not a gate.

## The file

An idiom is one YAML file, `<name>.specarch-idiom.yaml`, with root key
`specarchIdiom: "1.0.0"`. It has its own JSON Schema,
`schema/specarch-idiom-1.0.schema.json`, closed like the other two. The
validator checks an idiom on 0.1 against `specarch-idiom-0.1.schema.json`,
the same in shape.

    specarchIdiom: "1.0.0"
    name: paginated-list
    version: 1.0.0
    concern: list-operations
    stacks: [go, swift, dart]
    description: How an operation that lists an entity pages, searches, filters and sorts.
    reads: [listOf]
    why: |
      Every list endpoint of every service answers the same four questions:
      which page, how large, in what order, matching what. One shape means one
      client component and one test set.
    contract:
      page:
        statement: The operation takes a page index from zero and a page size, and answers the rows, the total row count and the total page count.
        check: document
      page-size-limit:
        statement: The page size has a maximum, and a request above it is refused with the problem type page-size-too-large.
        check: test
      sortable:
        statement: A sort field that is not in the operation's sortable list is refused, never ignored.
        check: test
      filterable:
        statement: A filter over a field that is not in the filterable list is refused, never ignored.
        check: test
      search:
        statement: Free-text search matches any of the searchable fields, case-insensitively.
        check: guidance
    parts:
      parameters:
        description: The parameter names and where they go.
        stack:
          go:
            names: { search: search_text, filters: filter_key_values, sort: order_by, pageSize: row_per_page, pageIndex: page_index }
            code: |
              The parameters are body fields of a POST, as the runtime reads them.
          swift:
            names: { search: q, filters: filter, sort: sort, pageSize: pageSize, pageIndex: page }
      envelope:
        description: The answer's shape.
        stack:
          go:
            code: |
              { "list": { "rows": [...], "total_rows": 0, "total_page": 0 } }
      filter-operators:
        description: The operators a filter value may carry.
        stack:
          go:
            names: { equal: eq, in: in, greater: gt, greaterOrEqual: gte, less: lt, lessOrEqual: lte, null: is_null, notNull: not_null }
    tests:
      - { case: page beyond last, scenario: golden, then: an empty row list with the true totals }
      - { case: page size above maximum, scenario: red, then: the problem type page-size-too-large }
      - { case: sort by a field not sortable, scenario: red }
      - { case: filter by a field not filterable, scenario: red }

The keys:

| Key | Holds |
|---|---|
| `name` | kebab-case; the key an implementation file and an override use |
| `version` | the idiom's own version, semantic; it moves when a contract statement, a part or a test changes |
| `concern` | one of a closed list: `type-rendering`, `request-validation`, `error-response`, `list-operations`, `authorization`, `pii-logging`, `audit-fields`, `soft-delete`, `identifiers`, `transactions`, `retries`, `idempotency`, `configuration`, `secrets`, `background-jobs`, `migrations`, `encryption`, `health`, `rate-limit`, `ui-components`, `design-tokens`, `technologies`, `other` |
| `stacks` | the stacks the idiom renders; `any` for one that is stack-neutral |
| `reads` | the design keywords it applies to; an idiom applies only to a specification that uses them, so an idiom for `listOf` is silent in a specification without one. One exception: `generate ui` hands its plug-ins the paginated-list idiom whether or not the design has a `listOf`, since the Next.js server routes page a list answered whole in its envelope and the screens page another module's list by its names; the file's exclusion or override still applies to it |
| `contract` | statements keyed by id, each with `statement`, and `check`: `schema` (a shape the implementation file or an override must carry), `name` (a derivation rule for names, as the conventions derive table names), `document` (something the generated document or code must contain, checked by the generator's `--check`), `test` (a derived test case), or `guidance` (no check) |
| `parts` | the renderings, keyed by part name, each with `description` and `stack`, under which each stack has `libraries` (name to version and licence, as the implementation file's), `settings`, `names`, `rows` (for a type rendering, below), `code`, `why` and `cites` |
| `tests` | the cases derived for every element the idiom applies to, in the shape of the derived cases of `docs/conventions.md` |
| `why`, `cites` | as everywhere else |
| `sources` | the sources the idiom's citations name, in the shape of a specification's `sources` |
| `technologies` | the technologies the idiom approves, keyed by a kebab-case name, each with `why` and `names`, the names implementation files write it under, a binding's `framework`; below, Approved technologies |

In a project's file, one more key:

| Key | Holds |
|---|---|
| `overrides` | `{ idiom, version, parts: [names] }` or `{ idiom, version, whole: true }`, with `staysBehind: true` when the project keeps an older version on purpose, and `why` at the top of the file; `version` is the shipped version the file was copied from |

A project's own idiom, for a concern SpecArch ships nothing for, is the same
file without `overrides`, under a name no shipped idiom has.

## Where idioms live

The shipped set is in this repository under
`idioms/<concern>/<name>.specarch-idiom.yaml`. It is embedded into the
`specarch` binary the way `schema/` is, so a project that installs one
SpecArch release has one idiom set. The set is versioned with SpecArch. A
release tag fixes both, and a project pins the tag, as it pins the schema.
There is no second version axis. A project does not pin one idiom at an
older version while it runs a newer SpecArch: it overrides it.

A project's overrides and its own idioms live beside its implementation
file, under `spec/implementation/<stack>/idioms/`, one file per idiom, named
after the idiom. The validator reads nothing else in that folder.

## How an implementation file uses them

By default, every shipped idiom whose `stacks` include the implementation
file's stack and whose `reads` keywords the specification uses applies. An
implementation file declares nothing to get them, which is the owner's rule
and the usual case. It declares only what deviates, under `idioms`:

    idioms:
      error-response:
        exclude: true
        why: The service answers in the error shape its existing clients parse; the problem catalogue is rendered into that shape by the project's own idiom legacy-error-response.
      type-rendering:
        override: idioms/type-rendering.specarch-idiom.yaml

`exclude` needs a `why`. `override` names the file in the project's idioms
folder, which carries `overrides` with the parts it replaces. A key under
`idioms` that names neither a shipped nor a project idiom is refused.

The defaults apply silently, so two things make them visible and no reader
gets a surprise. `specarch idioms <folders>` lists, per implementation file,
every idiom that applies. It gives its version, whether it is shipped,
overridden or the project's own, and which parts an override replaces. The
techspec's implementation chapter carries the same as an Idioms table, with
each override's `why` as an Insight.

## Stacks and type rows

An implementation file's stacks are:

- its language, from its file name (`<name>.go.specarch-implementation.yaml`
  is `go`)
- the `dialect` of each of its targets
- the `framework` of each target that draws screens

A dialect is `postgresql`, `sqlserver`, `oracle` or `mariadb`. A target
named `sql` or `scripts` without one is `postgresql`. A framework is, for
instance, `nextjs-carbon`. A target that names none has `plain-javascript`
on platform web and `swiftui` on platform iphone. A UI framework is to the
screens what a dialect is to SQL. It, not the language, decides the
components, so a TypeScript file on another framework does not inherit
Carbon's. An idiom applies to the file when it renders one of those stacks,
or `any`. The specification must also use one of the keywords under its
`reads`.
A keyword is a section (`entities`) or a key anywhere inside one (`listOf`
on an operation). An override may render only those stacks and `any`
(`idiom_stack`).

A part that renders types carries `rows` per stack. A row matches a field on
these:

- its JSON type (with `null` dropped from a type list; a `$ref` to an enum
  is an enum string, to an entity an object)
- its `format`
- `enum: true`
- `maxLengthAtMost`
- `precisionAtMost`
- for an array, `itemsType` and `itemsFormat`

SpecArch tries the rows in order, and the first that matches renders the
field. A row without a `format` matches only a format that no row of the
rendering names. So a decimal or a UUID never falls through to the row for
plain text. A generator fills words in braces in `render`, such as
`VARCHAR({maxLength})`, from the field. They are a function of the field,
never left in output, and so not a placeholder. The validator checks that
every entity field has a row for every stack of the file that the idiom
renders (`idiom_contract`). It reports a missing row at the stack's key in
the implementation file: `stack` for the language, the target's `dialect`
for a SQL dialect.

An idiom file declares the sources it cites under `sources`, in the shape of
a specification's, since it is read on its own.

## Lookup order

For one implementation file, one idiom and one part, the rendering used is
the first of:

1. the part in the project's override file, for the file's stack;
2. the part in the shipped idiom, for the file's stack;
3. the part in the shipped idiom under `any`, when the part has no rendering
   for the stack.

A part that the override does not name comes from the template, so an
override is as small as the difference. `whole: true` replaces every part.
An override may add contract statements and may not remove or weaken a
shipped one. The contract is what makes the idiom the same across projects.
A project that needs a different contract excludes the shipped idiom and
writes its own under another name, with the reason. A statement that the
override repeats must be identical in `statement` and `check`. The validator
refuses one that it changes (`idiom_contract`).

## Noticing a newer template

Every override file records the shipped version that it was copied from. On
every validation the validator compares that with the version it ships. When
the shipped one is newer, it warns, `idiom_version_behind`, and names both
versions and the parts that the override replaces.
`specarch idioms diff <name> <folders>` prints, for each part that the
override replaces and each stack it renders, the shipped rendering beside
the override's. The warning repeats until the project does one of two
things. It moves the override to the new version, by copying the changed
parts it wants and updating `version`. Or it sets `staysBehind: true` under
`overrides` and says why, which silences the warning and leaves the reason
in the Idioms table. An idiom whose shipped `version` changed, but whose
override replaced none of the changed parts, gets the same warning. The
contract or the tests may have moved.

## Approved technologies

A binding of an implementation file names the framework for one interface
kind. The design says whether it has anything of that kind
(`docs/conventions.md`, Design and implementation). The validator warns
about a binding that the design does not need, `technology_unjustified`. It
does not warn if a decision justifies the binding against a simpler
alternative, or an idiom approves it. The approval is the organisation's
baseline, decided once for every project, which is what an idiom is. It is a
small file of concern `technologies`, with no contract or parts. It sits in
the project's idioms folder beside the implementation file, or is a shipped
idiom that carries the key.

    specarchIdiom: "1.0.0"
    name: platform-messaging
    version: 1.0.0
    concern: technologies
    stacks: [go, typescript]
    description: The one message broker every service of the platform publishes on and reads from.
    why: One broker for the platform means one client library per stack and one place to look when a message is late.
    technologies:
      kafka:
        description: The platform's Kafka cluster, run by the platform team.
        why: Decided for the platform as a whole; a service that publishes an event uses it and needs no decision of its own.
        names: [github.com/segmentio/kafka-go, kafkajs]

Each technology has a kebab-case name, `why` the organisation chose it, and
`names`. These are the strings that implementation files write it under, as
a binding's `framework` names it. An idiom that renders one of the file's
stacks approves its technologies whatever the design reads. An approval is
about the stack, not the design, so an idiom of this concern needs no
`reads`. The validator does not warn about a binding on an approved name,
whatever the design has. An excluded idiom approves nothing, and neither
does an override. An override is not applied as an idiom of its own. So
`technologies` on a file with `overrides` is an error, `idiom_part_unknown`,
and the approval goes in an idiom of its own beside it (ADR-231). An idiom
that only approves technologies reads nothing of the design. So
`specarch idioms` and the technical specification's Idioms table do not list
it yet, although it silences the warning. Listing it is a follow-up.

## What the validator checks

| Rule | When |
|---|---|
| `idiom_unknown` | an `idioms` key or an `overrides.idiom` names no shipped or project idiom |
| `idiom_part_unknown` | an override names a part the idiom does not have, or carries `technologies` |
| `idiom_override_reason` | an override or an exclusion without `why` |
| `idiom_stack` | an override renders a stack that is not the implementation file's: its language, a target's dialect or a ui target's framework |
| `idiom_version_behind` | the override's `version` is older than the shipped one (warning) |
| `idiom_contract` | a contract statement with a `schema`, `name` or `document` check fails for an element the idiom applies to: a field type with no row in the type-rendering table for the target's dialect, a `listOf` without a page-size maximum, an entity marked `audited` whose generated table lacks the audit columns |
| `test_case_missing` | the cases under `tests` join the derived cases of the subject, with the same ranking |
| `technology_unjustified` | a binding whose kind the design has nothing of, with no idiom of the file's stacks approving its framework under `technologies` and no decision that satisfies a requirement and names a simpler alternative (warning, at the binding or at its `decidedIn`) |

The generators follow the resolved idiom when they write, and their
`--check` form, the fourth gate of `docs/sync-gates.md`, keeps the written
code on it.

## The first set, from dxlib

All fifteen ship, under `idioms/<concern>/`. Each row names the idiom, which
part of its contract a tool checks, and the Go rendering taken from dxlib.
The stack-neutral contract comes first, the Go rendering second. Swift and
Dart renderings come when the first project on each stack exists.
`docs/dxlib-lessons.md` gives the dxlib files that each is read from. The
`--check` of `specarch-gen-sql` makes a `document` check on a table's
columns. It does not write the identifiers' columns, since it renders a
design's own primary key as declared, and their row says so.

| Idiom | Contract, checked | Contract, guidance | Go rendering from dxlib |
|---|---|---|---|
| `type-rendering` | every field type has a row for every target of the implementation file (`schema`); the SQL emitted matches the rows, and a key or unique text column is at most 255 wide (`document`, checked by `specarch-gen-sql`); the `defaults` part names each dialect's literals and the expression of each `generatedDefault`, `identifier` and `currentTime` (ADR-121) | | the four-dialect table of `docs/dxlib-lessons.md`; Go: `int32`, `int64`, `decimal.Decimal` from `shopspring/decimal` for a decimal and for money, `string`, `bool`, `time.Time` for an instant and a date, `[]byte`, a pointer for a nullable scalar, a presence flag for a field that may be left out, a map for an object |
| `request-validation` | every constraint of the design is in the emitted document (`document`); every red case of a constraint is derived (`test`) | a refusal names the parameter's path; a field that may be left out and one that may be null are told apart, except on dxlib, which reads both as one case, not given, and the handler applies the specification's default or branch | the pre-processing of `api/api_endpoint_request.go`: required, type, bounds, format, enum, children, before the handler runs |
| `error-response` | every 4xx and 5xx response is `application/problem+json` with the catalogue's type (`document`) | a validation problem lists each failing parameter | dxlib's `{status, status_code, reason, reason_message}` rendered from the problem, under the stack `dxlib`, until the runtime answers with a problem document |
| `paginated-list` | the parameters and the envelope (`document`); page beyond last, size above maximum, sort and filter outside the lists (`test`) | search is case-insensitive over the searchable fields | stack-neutral, under `any`: `search`, `filter`, `sort`, `page`, `pageSize` and the envelope `items`, `totalItems`, `totalPages`; dxlib's own names (`search_text`, `filter_key_values`, `order_by`, `row_per_page`, `page_index`, the `list` envelope with `rows`, `total_rows`, `total_page`) are its rendering under the stack `dxlib`, which the dxlib dialect of the OpenAPI document uses |
| `authorization-check` | denied without the permission (`test`, already derived) | the check runs after authentication and before the handler; an unauthenticated caller gets 401, an authenticated one without the permission 403; fail closed | the session middleware of `dxlib_module/module/self` and the endpoint's `Privileges` |
| `pii-in-logs` | a `credential` field never appears in a response (`schema`, from `sensitivity`) | every personal field is masked by its rule in every log line, request dump and response dump; credential headers are masked whole | the mask rules of `utils/utils.go`: partial with front and back characters kept, email as two characters of each part, initials as the first letter of each word, location rounded to two decimals; `MaskForLog` on every dump |
| `audit-fields` | an audited entity's table carries the six columns (`document`, checked by `specarch-gen-sql`) | the library sets them; a caller's values are overwritten | `created_at`, `created_by_user_id`, `created_by_user_nameid`, `last_modified_at`, `last_modified_by_user_id`, `last_modified_by_user_nameid`, set in `tables/tables_table.go` |
| `soft-delete` | the column (`document`, checked by `specarch-gen-sql`); deleted rows are not listed and read as not found (`test`) | a hard delete is a separate, separately permitted operation | `is_deleted` boolean, false by default; the list filter adds `is_deleted = false` unless asked; `RequestSoftDelete` beside `RequestHardDelete` |
| `identifiers` | the column names (`document`, not yet written: a design's own primary key is rendered as declared) | an internal integer key that never leaves the service; a public opaque id of at most 255 characters that cannot be enumerated; an optional human name id, unique; an optional version tag | `id` as a 64-bit generated key; `uid` as hexadecimal microseconds plus a UUID, 255 wide; `nameid`; `utag` |
| `transactions` | | one transaction per mutating operation, the audit entry inside it, rolled back on any error | `DXDatabaseTx` through `TransactionBegin`, the `Tx` forms of insert, update and delete |
| `configuration-and-secrets` | no secret value in any file (`secret_value`, already a rule) | settings from a file and the environment; a secret read from a vault into locked memory and resolved only where it is used | `configuration` with `SensitiveDataKey`, `secure_memory`, `vault` |
| `background-jobs` | the derived cases `runs twice` and `dependency fails` (`test`) | a job runs once or repeats with a delay, stops on shutdown, retries a failed item a bounded number of times and then marks it dead | `task` with `once` or `always` and `after_delay_sec`; the drain loop of the notification module |
| `migrations` | new files only, destructive steps in their own file (`document`, checked by `specarch-gen-sql`) | the model is the source and the DDL is derived | `models.ModelDB` and `CreateDDL`, with the snapshot the ERP backend keeps |
| `encrypted-column` | an `atRest: encrypted` field renders through the idiom or fails (`document`, checked by `specarch-gen-sql`) | encryption in the engine with a session key from locked memory; a salted hash companion when the field must stay searchable | `EncryptionColumnDef` with `HashFieldName`, the per-dialect expressions of `databases/db/encryption_expression.go` |
| `health-endpoint` | | a public operation answers the service's name and version | `GET /ping` of `dxlib_module/module/oam` |

Three of these are guidance only, or nearly: `transactions`,
`configuration-and-secrets` beyond its one rule, and `health-endpoint`. You
cannot tell the operation that a health check answers from its design alone.
SpecArch keeps them, because an agent that writes a service needs the
sentence as much as a generator needs the table. The document marks them as
what they are.

## The screens: ui-components

`ui-components` says what draws each page kind and field type of a front
end. On the web, the stack is `nextjs-carbon` (Next.js's app router and
IBM's Carbon design system), which `docs/ui-nextjs-carbon.md` reads. Or it
is `vue-htm` (Vue's runtime-only build with htm and no build step), which
`docs/ui-vue-htm.md` reads. On the iPhone it is `swiftui`, which
`docs/ui-swiftui.md` reads. The idiom applies to a file with one of those
frameworks whose specification has `pages`. Its parts are one per thing
drawn:

- `application` (the packages that every screen imports, and where the
  components that read the schemas live)
- `list-page`, `form-page`, `view-page`, `task-page`
- a part per field type (`text-field`, `text-area-field`, `email-field`,
  `password-field`, `number-field`, `date-field`, `select-field`,
  `checkbox-field`, `lookup-field`)
- `value-field` and `value-list-field`, for a field that holds a value
  object or a list of them
- `confirm-dialog`, `notification`, `language-choice` and `menu`

Each names, under `names`, the component and the schema type it takes. It
also names the Carbon or SwiftUI components it is built on and the keys of
its schema.
`names` stays a flat map of strings, a key per role. The shipped renderings
draw with plain Carbon, with plain SwiftUI and, for `vue-htm`, with HTML
elements on Vue and htm alone. So an example builds with public packages
only, and the SwiftUI one with none. On `vue-htm` the `list-page` part names
the table component and its module (`table`, `tableModule`), the contract
its `code` states. So a project's virtual table replaces the shipped plain
table by an override of that part alone. A project that draws through a
library of its own overrides the parts it changes. It names its package
under `import`, its component, schema type and keys. It records that library
with SPDX's `LicenseRef-<name>` when its own organisation writes it. A name
that the override leaves out is the shipped part's, so an override is as
small as the keys that differ. Some projects have a schema shape that
`names` cannot say. Such a project installs its own
`specarch-gen-ui-typescript`, `specarch-gen-ui-vue-htm` or
`specarch-gen-ui-swiftui` ahead of the shipped one.

| Contract, checked | Contract, guidance |
|---|---|
| a page opens only to someone with its permission, and a menu entry shows only to someone with the permission of the page it opens (`test`); a page's schema file is data only, typed with `satisfies`; every text is a string key with an entry in every language; a field is checked by its property's JSON Schema keywords (`document`) | no form or state library in the generated code; a project's own stays inside its library |

## The theme: design-tokens

`design-tokens` says how the theme's design tokens become the tokens of a
stack's component library. The design holds values and names only. The `ui`
target's `settings.tokens` says which token plays which part (text,
background, accent, link, danger, border). The idiom names, per part, the
library's token that takes it, and the library's own themes over which the
colours are laid in each mode. It applies to a file whose framework it
renders and whose specification has a `theme`. In the shipped rendering for
`nextjs-carbon`, the part `themes` names Carbon's `white` and `g100` themes
and the Sass modules that hold them. The part `tokens` maps each Carbon
theme token to the part it takes, such as `text-primary` from text and
`interactive`, `focus` and `border-interactive` from accent. Carbon's
component tokens and its hover and active shades keep Carbon's values. The
rendering for `swiftui` names the light and dark modes and a `Color` of
`Theme.swift` per part. Each is the light or the dark mode's colour by the
environment's colour scheme. SwiftUI's own controls keep the system's
colours but for the accent, the app's tint. The plain JavaScript generator
writes the theme as CSS custom properties directly (ADR-040).

| Contract, checked | Contract, guidance |
|---|---|
| the light mode is the library's light theme with the parts' colours, the dark mode its dark theme with the dark mode's; only colours are laid over the themes, and a part no token takes is reported (`document`) | the library's tokens around the ones laid over keep the contrast the library gives them |

## Implementation items

In order; each changes the specification of `specarch` first, both validator
builds where it adds a rule, and the conformance cases.

Items 1 and 2 are built, and of item 3 the two verbs and the Idioms table.
Not yet built are each idiom's contract in the techspec's chapter 8, and the
cases under an idiom's `tests` that join the derived cases
(`test_case_missing`).

1. The idiom schema, `schema/specarch-idiom-1.0.schema.json`, and the file
   format above. The shipped folder `idioms/` embedded into the binary. The
   `idioms` section and the `idioms/` folder of an implementation file in
   the implementation schema and the layout rule.
2. The validator: resolution by the lookup order, the rules of the table
   above, `idiom_contract` for the `schema` and `name` checks.
3. `specarch idioms <folders>` and `specarch idioms diff <name>`, the Idioms
   table in the techspec's implementation chapter, and each idiom's contract
   in chapter 8.
4. The first two shipped idioms, `type-rendering` and `paginated-list`, with
   their Go and SQL renderings, since `specarch-gen-sql` and
   `specarch-gen-openapi` read them. `type-rendering` is built;
   `paginated-list` is built too, with its stack-neutral wire names
and envelope, which `specarch-gen-openapi` reads.
5. Built: the rest of the first set, with its Go renderings. Swift and Dart
   renderings come with the first project on each stack.
