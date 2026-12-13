# A fourth UI generator: the web with no build step, on Vue and htm

Three generators write the screens of a specification. They are plain
JavaScript with no framework (`docs/ui-design.md`), TypeScript on Next.js
and Carbon (`docs/ui-nextjs-carbon.md`) and SwiftUI for the iPhone
(`docs/ui-swiftui.md`). A browser application in production was built
another way, and mirrored its specification by hand. This document is the
design of the generator that writes for that way, and what it settled. In
short:

1. A generator, `specarch-gen-ui-vue-htm`, for a `ui` target of platform
   web. Its framework is `vue-htm`, in an implementation file whose language
   is JavaScript. It writes into the target's output folder:
   - the application's menus, pages and actions as plain data files
   - one data file per page in one fixed shape
   - the shell and the components once
   - one `api.call`, the strings, the theme, a vendor manifest and the
     derived tests

   Nothing is compiled: the browser loads the files as written.
2. The `ui-components` idiom's rendering for `vue-htm` draws each page, with
   the same parts and keys as `nextjs-carbon` and `swiftui`. The shipped
   rendering draws with HTML elements on Vue's runtime-only build and htm
   alone. The `list-page` part names the table that the list page draws its
   rows through. So a project's own table replaces it by an override of that
   part.
3. The pages are read once, by `internal/genscreens`, which the TypeScript
   and SwiftUI generators read them through (ADR-147). The three accept
   and refuse the same design, and differ only in what they write.
4. The vendored libraries are the project's. The implementation file
   declares each file under `libraries.<name>.files` with its subresource
   integrity. `index.html` loads it with that integrity. The generator
   checks the hash against the file in the output folder and never fetches
   anything.

The decisions are ADR-218; the requirement is SA-115; the cases are
`spec/tests/generate-ui-vue-htm` and the ones beside it.

## The stack as the project built it

The application had no Node.js, no package manager and no build step.
Its reasons hold for any project that wants the browser to run what is
in the repository, byte for byte:

- **ES2020 modules loaded as written.** A file in the repository is the
  file the browser runs; a review reads what ships. There is no bundle to
  diff, no source map, no transform between the commit and the browser.
- **Vue 3's runtime-only build.** The full build compiles templates in
  the browser with `new Function`, which a content security policy
  without `unsafe-eval` refuses. The runtime-only build has no compiler,
  so the components are written as render functions, and nothing is
  evaluated at run time.
- **htm for the markup.** A render function written as `h()` calls is hard
  to read. htm's tagged templates read as HTML and compile to `h()` calls by
  parsing the template string. There is no `eval` and no compiler step, so
  the markup stays readable under the same policy.
- **A strict content security policy.** Neither `unsafe-eval` nor
  `unsafe-inline`: no inline script, no inline style, no event attribute
  in the document. The design declares the policy on its application
  route (ADR-216); the screens are what loads under it.
- **Every third-party library a pinned file committed beside the code**,
  loaded with its integrity. So the browser refuses a changed file (W3C
  Subresource Integrity) and the review sees the bytes.
- **A component library's virtual table for the lists**, since the lists
  held thousands of rows.
- **The application's menus, pages and actions as plain JavaScript data
  files** that the pages read. A page named its operation and its
  permission, the menu named its pages, and a table of actions said how to
  call each operation. These mirrored the specification's pages, menus and
  operations, and the team made every change twice.

The last point is what the generator removes. The data files, the pages and
the manifest follow the specification. `generate --check` fails a commit
that changed one without the other.

## How the generator fits

**One implementation file per deliverable.** The browser application is its
own deliverable, so it has its own implementation file,
`<name>.javascript.specarch-implementation.yaml`. In it, `stack.language` is
JavaScript and a `ui` target has platform web and framework `vue-htm`.
`specarch generate ui` finds `specarch-gen-ui-vue-htm` by the framework,
before a plug-in named for the language. It runs it once per output folder.
Its mappings carry `ownedBy` for what the application does not build.

**The output is a folder that a server hands out as it is.** The target's
`output` is that folder. The generator writes `index.html`, `app.js`,
`api.js`, `transport.js`, `strings.js`, `theme.css`, `config/`, `pages/`,
`screens/`, `tests/` and `vendor/manifest.js`. It refuses to write over a
file in the folder that it did not write. The project writes what is its
own:

- the vendored files under `vendor/` (or any path `files` names)
- a custom page's screen under `custom/`
- a form's hooks under `hooks/`
- a table of its own when it overrides the idiom

The generator never writes a `package.json`, a lock file or a configuration,
since the stack has none.

**The data files.** `config/menus.js` holds the menu: each group with its
title key and its entries. Each entry has the title key, route and
permission of the page it opens. `config/pages.js` holds the pages by name:
kind, title key, route with its `{parameters}`, permission and the data
file. `config/actions.js` holds every operation that the pages call, by
operationId. It gives its method and path in the standard dialect, the
permission it needs and how it travels. That is the handshake whose envelope
it needs, and the stream and its media type. In the dxlib dialect it also
gives each path parameter's name in the body. `config/application.js` holds
these:

- the title
- where the service is and its dialect with the handshakes
- how the screens read the session (the session's operation and the
  properties of its answer)
- the sign-in route and each role's home
- how to write a route in the address bar
- the languages

These are the files that the project kept by hand. They are data, not loader
functions, because data is what `generate --check` compares and what a test
imports under node.

**One data file per page, in one shape.** `pages/<page>.js` is
`export const page = { name, kind, route, permission, schema, routes }` for
every kind: task, list, form, view, content and custom. `schema` is the page
as the `ui-components` idiom names it for `vue-htm`, with the same keys as
the TypeScript schema. But each call is reduced to its operation's name. The
method, path, handshake, wire names and stream of a call move to
`config/actions.js`. So a call is said once, and `api.call` reads it by
name.
`routes` are the routes of the pages that the page's events and actions lead
to. SpecArch compares the file by value (ADR-093), as a TypeScript schema
is. A project may write it by hand with its keys in another order, its own
quotes and its own comment. It passes `--check` as long as the data is the
same (`generate-ui-vue-htm-hand-built`).

**One api.call.** `api.js` exports `api`. Its `call(action, payload)` sends
the action's operation as the service's dialect serves it, through
`transport.js`. The plain JavaScript screens call through that module too
(ADR-164). In the dxlib dialect every call is a POST at `/<operationId>`
with its parameters in one body. That is the action-style pipeline that the
project had, with dxlib's envelope sealed for an operation that names a
handshake. In the standard dialect the call uses the operation's method at
its path. `upload` streams a file and `save` keeps a download. `body` and
`property` read an answer. `pathOf`, `streamOf` and `mediaTypeOf` give what
a page needs of an action. It needs them to fill a path from a record, save
a download or accept a file. The pages are the same in either dialect, and
the transport decides.

**The shell and the components.** `app.js` at the root imports the pages'
data once and mounts the shell from `screens/app.js`. The shell holds the
title, the language choice, the menu and the notice that an event left. It
also holds the page that the route opens, drawn by the component of its kind
behind the guard. The components under `screens/` are written once, on Vue's
runtime build and htm alone, through `screens/vue.js`. That module takes the
globals `Vue` and `htm` that `index.html` loaded and binds `html` to `h`.
The router (`screens/router.js`) writes a route as a path under the design's
application route when it declares one. The server answers the document at
every page route. Otherwise it writes a fragment after `#`, so a
folder served as it is still works. In the first case `index.html` names its
files from the application route through `base`. The screens read the
session once through `api.call`. The project writes a form's hooks and a
custom page's screen as modules, imported when their page opens. So that
page alone says that a module is missing or fails, and the application is
never blank. A build step would have caught that, and this stack cannot.

**The table.** The `list-page` part names `table` and `tableModule`.
`screens/table.js` re-exports that component from that module as `Table`,
and the list page draws its rows through it. The shipped table, `DataTable`,
is a plain HTML table. The contract is written at the part:

- props `columns`, `rows`, `sort`, `rowKey`, `label` and `actionsLabel`.
  Each column has its field, its title as text, whether it sorts and whether
  it stays on a compact screen
- the event `sort`
- the slots `cell` and `actions`

A project wraps its component library's virtual table in a module that
honours the contract. It overrides the part with its name and module
(`generate-ui-vue-htm-table-override`). Nothing else changes, and the
generator never names a component library.

**The vendored files.** `libraries.<name>.files` in the implementation file
maps each file that a library ships to its subresource integrity. The file's
key is its path under the output folder. The integrity is `sha256-`,
`sha384-` or `sha512-` and the digest in base64. `settings.vendor` names the
libraries that `index.html` loads, in order, `vue` and `htm` among them,
each with files. The files live on the library because the library already
carries the version and the licence that a manifest row needs. The generator
refuses these:

- an integrity not in that form or of another length
- an integrity that differs from the file in the output folder, naming both
  hashes
- a library that `settings.vendor` names without files
- `vue` or `htm` missing from it

A file not in the output folder yet is a warning that names it. The
generator never fetches anything: the project pins what it ships.
`vendor/manifest.js` lists every vendored file with the library's name,
version and licence, the file, its integrity and whether `index.html` loads
it. So a review and a CI step read what ships from one place.

**Strings, theme, tests.** `strings.js` holds every text in the
specification's language and in each translation that
`settings.translations` names. Each comes from `strings.<language>.json` in
the output folder, with the same checks as the other generators. The browser
keeps the chosen language under a key in local storage.
`screens/language.js` reads it, and the document's `lang` follows it.
`theme.css` is the plain JavaScript generator's. It holds the tokens as
custom properties, the dark mode under `prefers-color-scheme` and the rules
that every screen shares. `screens/screens.css` adds the screens' own rules
by class, and no style sits in the markup. Each list, form and view that
needs a permission gets `tests/<page>.test.js`, and the menu gets
`tests/menu.test.js`. They run under `node:test` on the data files and
`screens/access.js` alone, so they need no browser, no Vue and no htm.

**What has no form here.** The generator refuses `settings.server`, the
TypeScript generator's server routes: these screens are files, and the
service answers directly. A list that the server pages whole
(`settings.server.pages`) is a server's. So the generator refuses a list
page whose operation does not page, as the TypeScript generator does without
that setting. The case owns that page to another stakeholder. The plain
JavaScript generator's event bus has no place: a page's events are
navigation through the router.

## The example

`examples/library-lending/web-vue/` is the library lending example's screens
on this stack.
`spec/implementation/javascript/library-lending.javascript.specarch-implementation.yaml`
generates them. It uses Vue 3.5.43 (MIT) and htm 3.1.1 (Apache-2.0),
committed under `vendor/` with their licences beside them and their hashes
in the implementation file. The project's own files beside the generated
ones are the loan form's hook under `hooks/` and the Indonesian texts. CI
does these checks:

- runs the derived tests with `node --test`
- parses every generated file
- checks each vendored file against the manifest's integrity
- runs `web-vue/smoke`

`web-vue/smoke` mounts the generated application on the vendored Vue and htm
over a stand-in for the browser with the service stubbed. It opens each page
kind. These are the list with its sort, a row action's confirmation and
reason, and the view with a value's parts. It also opens a form that refuses
an empty required field and then sends, and the loan form's hook. Also a
task page, the guard's refusal, a route with no page and the language
choice. The screens
that the generator is for are a private project's, outside this repository.
Nothing of it is here.

## Left out

These are left out on purpose:

- the project's own identity provider, session storage and server, which are
  its own
- a component library, which the project brings through the idiom
- a mode other than dark, which the web has no media query for, as in the
  plain JavaScript generator
- the handshake and streams beyond what `transport.js` already carries

The real screens were not copied: the example and the conformance cases
check the generator.
