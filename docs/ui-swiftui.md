# A third UI generator: SwiftUI for the iPhone

The roadmap names SwiftUI the default for the iPhone, and the owner builds
their own apps there. This document is the design of the generator that
writes the same screens as the Next.js and Carbon one, for SwiftUI. It also
gives the plan that builds it. In short:

1. A generator, `specarch-gen-ui-swiftui`, for a `ui` target of platform
   iphone. Its framework is `swiftui` (the platform's default), in an
   implementation file whose language is Swift. It writes into a Swift
   package for which the project writes the `Package.swift`. Per page it
   writes a schema file that holds data only and a thin view. Per package it
   writes the components, the routes, the application, the strings, the
   theme and the derived tests. The two web generators stay as they are.
2. The `ui-components` idiom's rendering for `swiftui` draws each page, with
   the same parts and keys as `nextjs-carbon`. The shipped rendering draws
   with plain SwiftUI, so the example builds with no dependency. A project
   renders through its own components by overriding it, as with any idiom
   today.
3. The pages are read once, by `internal/genscreens`, which the
   TypeScript generator reads them through too (ADR-147). The two
   generators accept and refuse the same design, and differ only in what
   they write.
4. SpecArch finds the plug-in by the target's framework before the file's
   language. The order is `specarch-gen-ui-swiftui`, then
   `specarch-gen-ui-swift`, then `specarch-gen-ui`.

The decisions were taken as the build made them (ADR-147), with the
review where the owner reads them; each step below says what it settled.

## Where SpecArch stands

`docs/ui-nextjs-carbon.md` built the design keywords that a screen needs and
the generator that writes them for the web. These are task pages, lists,
forms, views, child rows, reasons, approvals and value objects. Also the
menu and the guard from one decision, strings in every language, and the
theme through the `design-tokens` idiom. Also the comparison with screens
built by hand. The plain JavaScript generator writes list pages. Nothing
wrote for the iPhone.

## How the generator fits

**One implementation file per deliverable.** The iPhone app is its own
deliverable, so it has its own implementation file,
`<name>.swift.specarch-implementation.yaml`. In it, `stack.language` is
Swift and a `ui` target has platform iphone. You may leave out `framework`,
since the platform's default is `swiftui`. `specarch generate ui` finds
`specarch-gen-ui-swiftui` for it and runs it once per output folder. Its
mappings carry `ownedBy` for what the app does not build.

**The output is a Swift package.** The target's `output` is the package
folder. The project writes its `Package.swift` and the app around it. The
`Package.swift` is a library product of the generated module, with platforms
iOS 17 and macOS 14. So the package builds and tests on a Mac with no
simulator. The app is the `App`, its `NavigationStack`, its tint and the
place where it sets the service's URL. The generator writes under
`Sources/<module>/` and `Tests/<module>Tests/`, the module being
`settings.module` or `Screens`. It never writes `Package.swift` and never
adds a dependency. It refuses to write over a file in the package that it
did not write.

**Per page, two files.** `Pages/<Page>Schema.swift` holds the page as data:

- one `let` of the part's schema type, whose labels are the names of the
  `ui-components` idiom for `swiftui`
- nested values written as `.init`, so the literal names no type that a
  project's override would have to supply
- dictionaries (a route's parameters, the fields a picker fills) as Swift
  dictionaries
- rules as `Rule` literals, the same operator-first arrays that the web
  evaluates

The compiler checks the literal against the component's type, which is
Swift's `satisfies`. `Pages/<Page>View.swift` is the view. It reads the
route's parameters and hands the schema and its texts to the component
behind the guard. It gives the component the routes that its events lead to.
A form whose fields take hooks reads each from a static member of
`<Page>Hooks` named as the field. The project writes that type beside the
page, so a missing hook fails the build, as a missing `page.hooks.ts` fails
`tsc`. A custom page's view draws `<Page>Screen` inside the guard. The
project writes that view in the screens module beside `Pages/` (the page's
schema is internal to it). Its `init` is
`init(schema: CustomPageSchema, parameters: [String: String], routes: [String: Routes.Make])`,
so a missing screen fails the build (ADR-183).

**Navigation.** Pages are an enum, `Route`, one case per page written, with
the route's parameters as associated values. `Routes.swift` gives the view
that each case opens. The app's `NavigationStack` follows it through
`navigationDestination`. An event to a page pushes its case. The router
keeps the page that asked for sign-in, not a query. So there is nothing that
a person could forge and no open redirect to check. The router carries a
message across a navigation, and the `Notice` shows it on arrival. The web's
event bus and Next.js's `returnTo` have no place here.

**Per package.** `Application.swift` holds these:

- where the screens call the service (a base URL that the app sets at
  launch)
- how the screens read the session (`settings.session`, the same keys as on
  the web)
- the page that signs in
- the menu, which shows each entry only to someone who holds the permission
  of the page it opens

The guard and the menu ask one function, as on the web. `Strings.swift`
holds every text that the pages and the components show, by key, in the
target's language and in each translation that `settings.translations`
names. Each comes from `strings.<language>.json` in the output folder, as on
the web, with the same checks. The app keeps the chosen language under a key
in its defaults. `Theme.swift` lays the theme's colours over SwiftUI's
through the `design-tokens` idiom. It gives a `Color` per part, the light
mode's value or the dark mode's by the environment's colour scheme. The
components under `Screens/` are written once, on SwiftUI and Foundation
alone.

**Derived tests.** Each list, form and view that needs a permission gets
`Tests/<module>Tests/<Page>Tests.swift`, and the menu gets
`MenuTests.swift`. They use Swift Testing, as `specarch-gen-tests-swift`
writes them. The tests check these things:

- The page refuses someone signed in without its permission.
- The page sends someone signed out to sign in.
- The page opens to someone who holds the permission.
- The menu shows no entry without its page's permission.

**What has no SwiftUI form.** `swiftui` refuses `settings.server`, the
server routes that forward the browser's calls, because an app calls the
service directly. The comparison of a schema built by hand as data (ADR-093)
reads the subset of TypeScript that is JSON5 and is TypeScript's. A Swift
file is compared byte for byte. One built by hand is compared without the
header, as every generated file is.

**The reference screens.** As ADR-040 and ADR-067 did, a person writes the
example's sign-in and second-factor screens by hand first. They go in the
Swift package, in a commit of their own. The generator reproduces them but
for the header. The
real screens that the generator is for are the owner's own apps, which are
private. Each repeats the check against its own screen through its override,
outside this repository.

## Building the generator

Each step was a commit of its own. The specification came first. Then the
conformance cases, `docs/`, the history and both validator builds became
current. The validator itself did not change, since the framework and the
idiom's stacks are strings that it reads already. All six are built.

1. **Built: The analysis shared, and the plug-in found by its framework.**
   `internal/genscreens` reads the pages for both generators, with the
   TypeScript goldens unchanged; `specarch generate` tries
   `specarch-gen-<target>-<framework>` first (`generate-framework-plugin`).
2. **Built: The design.** ADR-147, this document and SA-78. Also the
   `swiftui` renderings of `ui-components` and `design-tokens`. Also the
   idioms listing for a Swift file with an iphone `ui` target
   (`idioms-lists-ui-framework`).
3. **Built: The reference screens by hand.** `examples/library-lending/ios/`
   is a Swift package with its `Package.swift` and the app. It holds the
   sign-in and second-factor screens written by hand on plain SwiftUI. CI
   builds and tests it on the macOS job.
4. **Built: Task pages.** `specarch-gen-ui-swiftui` writes the task pages,
   the components, the routes, the application and the strings. Generated
   over the reference, the two screens differ only by the header
   (`generate-ui-swiftui`).
5. **Built: Lists, forms and views.** Also the guard, the menu, the derived
   tests, child rows, reasons, approvals, lookups and value objects. They
   refuse the same things as the web (`generate-ui-swiftui-refused`).
6. **Built: Translations and the theme.** `Strings.swift` in every language
   and `Theme.swift`, which came with the task pages. Also the roadmap, the
   README, the generated documents and the history.

## Left out

The owner's iPhone apps, whose screens the generator is for, are not in this
repository. The example's screens are the reference. These are left out on
purpose:

- an app's own session storage (a keychain, a token kept across launches),
  which is the app's
- the handshake in the screens, a roadmap item for every UI target
- Mac and iPad layouts beyond what SwiftUI gives the same views
- content pages, which `specarch-gen-ui-swiftui` refuses by name and writes
  nothing for, since an app's copy screens are the app's own (ADR-181)
