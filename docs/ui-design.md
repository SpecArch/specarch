# What SpecArch needs to define a user interface

A system analyst who writes a SpecArch specification can define the data,
the operations, the permissions and the tests of an application. The analyst
can also define the pages it shows. A page is a list, a form or a view of
one entity, or a task that submits without loading a record. It has a route,
a permission and the operation it reads or submits. It has columns or
fields, filters and actions, and the menu that opens it. That is enough to
say what a screen holds. It is not enough to say:

- how a person moves through the application
- what a screen shows while it waits or when it fails
- how it looks
- how it changes on a small screen
- whether a person who cannot see it or cannot use a pointer can use it

Whoever builds the screen decides each of those today. Each is where screens
of one application drift apart.

This study sets out what an analyst should be able to write about a user
interface, in the design and stack-neutral. It also sets out what a
generator needs beside it in the implementation file. Its findings, in
short:

1. Keep the design about structure, behaviour and rules, never about
   geometry or a component library. Make a page say what it shows, in what
   order and groups. Make it say what a person can do, what it shows in each
   state and where each event leads. Pixels, breakpoints, components and
   animations belong to a stack.
2. Add five things to the design. Add the states of a page: loading, empty,
   failed, and the problem types of what it calls. Add its events and where
   each leads (a screen flow, after OMG's IFML). Add sections that group and
   order its fields. Add the conformance target and rules of accessibility
   (WCAG 2.2). Add what a page keeps on a compact screen.
3. Put the visual design in design tokens, as a design file of its own. Use
   the format of the W3C Design Tokens Community Group. Tokens are
   stack-neutral values that the analyst or a designer owns. An idiom says
   how each becomes a colour asset or a CSS variable.
4. Draw what is defined: a screen-flow diagram and a per-page structure in
   the techspec. So the owner reviews the interface without running it.
5. Build one UI generator first, SwiftUI, against a real hand-built screen,
   and the plain JavaScript web generator after it.

Decisions D1 to D9 at the end are the owner's, and the owner confirmed them.
D2 to D7 are built as ADR-034 to ADR-039, and D9, plain JavaScript for the
web, as ADR-040.

## The base it builds on

| Keyword | What it says | Checked |
|---|---|---|
| `pages` | `kind` (list, form, view, task, content, custom), `title`, `route`, `entity`, `permission`, `source` (the operation a list or view reads), `submit` (the operation a form or a task calls), `columns`, `fields`, `filters`, `actions` (each a `label`, `kind` operation or navigate, `target`, `permission`, `confirm`), `childRows` (a form's one-to-many relation edited as rows, with its `fields`, `maximum` and `lockLoadedRows`), `blocks` (a content page's headings, paragraphs, images and links, in reading order); a custom page names a screen the project builds by hand, with an optional `description` | targets exist, fields are the entity's, permissions exist and are fail-closed; a content page has blocks and nothing that loads, sends or shows a record; a custom page has nothing that describes a generated screen, and navigate actions only |
| `menus` | a tree of entries, each a `title` with a `page` or `items` | every page exists; an entry shows to who may open its page |
| `roles.<role>.home` | the page a holder of the role is shown after signing in and at the application's start (ADR-197) | a page without route parameters the role may open (`role_home`) |
| `signedIn` | the reserved permission every caller holds once signed in, for the pages every person has whatever their role (ADR-197) | no role grants it (`reserved_name`) |
| navigation | the gaps a walkthrough asks about: a page nothing leads to, a role that opens no menu entry, an entry no role opens, an operation action without a failure state on a page without states, a form with no `onSubmitted` | warnings (`navigation`, ADR-197) |
| design tests | a page is a test subject, with route parameters and an action as its input | the action and the parameters exist |
| techspec | a flowchart of pages, their navigate actions and the operations they call, and a table per page | |

The roadmap names two UI generators: SwiftUI for the iPhone and plain
JavaScript for the web. `docs/generators.md` sets the rule for them. An
emitter is written against one hand-built screen in a real project and must
reproduce it before it is accepted. D9 says which one comes first. Four are
built:

- plain JavaScript
- TypeScript on Next.js and Carbon (`docs/ui-nextjs-carbon.md`)
- SwiftUI (`docs/ui-swiftui.md`)
- the web with no build step on Vue's runtime-only build and htm
  (`docs/ui-vue-htm.md`)

The last three read the pages through one analysis.

## Where the standards and the platforms stand

Five sources settle most of what follows. Each was chosen because the
people who build interfaces already work to it, so a keyword that follows
it costs the reader nothing new.

**WCAG 2.2** (W3C Recommendation, October 2023). It is the conformance
target of nearly every accessibility law and procurement rule. It is written
as testable success criteria at levels A, AA and AAA. Laws ask for level AA.
Several criteria are about the design and not the build, and a specification
can check those:

- text contrast of at least 4.5:1, and 3:1 for large text and for the parts
  of a control (1.4.3, 1.4.11)
- a label for every input (3.3.2) and a name for every control (4.1.2)
- an error identified in text, and a suggestion when one is known (3.3.1,
  3.3.3)
- a consistent order of navigation on every page (3.2.3)
- a target of at least 24 by 24 CSS pixels (2.5.8, added in 2.2)
- no reliance on colour alone (1.4.1)
- a status message announced without moving focus (4.1.3)

The criteria are written so that a person or a tool can test them. So
"accessible" is a result and not an intention. SpecArch takes the level as a
target and checks what it can check from the design.

**IFML** (OMG Interaction Flow Modeling Language 1.0, 2015). A standard for
the front end's flow. It has view containers (screens) and view components
(lists, forms, details). It has the events that a person or the system
raises on them, and the navigation flows that each event follows, with their
parameters. People who had generated web front ends from models for fifteen
years (WebML) made it. It keeps what proved useful: events and flows, not
layout. Its own notation is a diagram language, which SpecArch does not
take. SpecArch takes the concepts, written as YAML on the page that raises
the event.

**Statecharts** (Harel, 1987, and W3C SCXML, 2015). A screen's states and
the events that move it between them. SpecArch already writes an entity's
states this way. A page's states are few and fixed (loading, content,
empty, failed), so SpecArch names them rather than letting each page
declare a machine.

**Design Tokens Format Module** (W3C Design Tokens Community Group, first
stable version 2025.10). A JSON format for the named values of a visual
design: colours, dimensions, font families and weights, typography, shadows
and durations. Each has a `$type` and a `$value`, and aliases to other
tokens. Design tools and token build tools read it. The build tools turn
tokens into CSS variables, iOS colour assets and Android resources. The
format gives one source of truth for values that a design tool and several
code bases all need. That is exactly SpecArch's split between design and
stack. SpecArch takes the format with its `$` keys, as it takes JSON
Schema's, because a reader who knows the format knows them.

**The platforms' own guidelines.** Apple's Human Interface Guidelines give
size classes compact and regular and a hit target of 44 by 44 points. They
give navigation by stack, split view or tab bar. Material Design 3 gives
window
size classes compact, medium and expanded at 600 and 840 density independent
pixels. It gives large and extra large above 1200 and 1600. Both say the
same thing that a design needs to know: what to keep and what to move when
the window is compact. Neither belongs in the design, since the number of
points and the kind of navigation are a stack's.

ISO 9241-110:2020 (the interaction principles) and ISO 9241-210:2019
(human-centred design) are the standards behind the five above. They ask
that a system be self-descriptive, conform to the user's expectations and
tolerate errors. The states and the error messages below are how a
specification says that for each page.

## What the analyst writes

### States

Every page that reads or submits something is in one of these states:
loading, content, empty and failed. Empty is a list with no records, or with
no records under the filters given. A failed page has failed with a problem
type that the operation answers. The catalogue under `errors` already names
them. So a page says what it shows in each:

    loans-list:
      kind: list
      ...
      states:
        empty: { message: No loans yet. A loan is made from a member's record. }
        filteredEmpty: { message: No loan matches these filters. }
        failed:
          loan-closed: { message: "This loan was already closed, so nothing changed." }
          default: { message: The loans cannot be shown or changed right now. Try again in a moment. }

Loading and submitting have no text to write, and a generator draws them the
stack's way. It also offers to retry a failed read and to clear filters.
Those are the same on every page, so neither is declared. The failed states
are per problem type of every operation that the page calls: the one it
reads or submits and those its actions run. A form's may name the `field` a
problem is about, so the message shows beside it (WCAG 3.3.1). The `state`
check looks for these:

- `failed` names every problem type, or `default` covers it
- a list has `empty`
- a list with filters has `filteredEmpty`
- a message is a full sentence

A page without `states` stays valid and shows what its stack shows. Once it
has them, they are complete. Derived tests gain a case per state: `empty`,
`filtered empty`, and a red `fails with <problem>` per problem type.

### Events and screen flows

A page raises events: its actions, a form's successful submission and a
selected row of a list. Each event leads somewhere. It goes to another page
with the parameters it carries, or it keeps the current page and shows a
message.
An action of kind navigate says where it leads by its target. A form says it
with `onSubmitted`, a list with `onSelect`, and an action of kind operation
with `then`:

    member-form:
      kind: form
      submit: createMember
      onSubmitted: { navigate: member-view, with: { memberId: id }, message: The member is registered. }
    members-list:
      kind: list
      onSelect: { navigate: member-view, with: { memberId: id } }

`with` maps the target's route parameters to fields of the page's entity,
the record submitted, selected or acted on. The `flow` check checks each. A
list's action of kind navigate takes `with` too, when the page it opens has
route parameters. It is then offered on each row, while its `when` holds,
and opens the page with its route filled from that row. An action whose page
takes no parameter is a button of the list's toolbar:

    loans-list:
      kind: list
      actions:
        - { label: Ask to waive the fee, kind: navigate, target: fee-waiver-form, when: 'status == "returned"', with: { loanId: id } }

A task page's answer may lead to the caller's home instead of a page that
the specification names, as a sign-in does. The reason is that only the
answer tells which role the person signs in as:

    sign-in:
      kind: task
      submit: signIn
      onSubmitted:
        "200": { navigate: callerHome, message: You are signed in. }

`callerHome` is the home of the first of the session's roles that has one
(`roles.<role>.home`). For a person with no role that has one, it is the
application's start. It takes a message and no `with`. It is a `flow` error
anywhere but a task page's answer, or when no role names a home (ADR-206).
`signIn`, the identity provider's sign-in, is the other reserved word of
`navigate` (ADR-182).

The page that the action opens decides where it is drawn. So `with` is
required exactly when that page's route takes a parameter. It is an error on
an action of any other kind of page (ADR-082). A message after an event is a
status message in a full sentence, announced without moving focus (WCAG
4.1.3).

A flow is a task a person does across pages, named once, so that the
documents can draw it and a test can walk it:

    flows:
      lend-a-copy:
        description: A librarian lends a copy to a member who is at the desk.
        actor: librarian
        steps:
          - { page: members-list, event: select }
          - { page: member-view, event: action, action: Lend a book }
          - { page: loan-form, event: submitted }
        satisfies: [LIB-7]

Each step must be reachable from the one before by an event that the page
declares. The actor must be allowed to open each page and take each action
on the way (`flow`). The techspec draws each flow as a Mermaid flowchart of
its steps, and its screen-flow diagram draws every event. A flow is a test
subject. Its golden case walks the steps, and like every subject it asks for
a red test, such as a refusal on the last step.

### Sections and order

A form or a view with more than a handful of fields groups them. A
section has a title and its fields, in the order a person reads them, and
the order is the focus order (WCAG 2.4.3):

    member-view:
      sections:
        - { title: Member, fields: [cardNumber, fullName, email, tier] }
        - { title: Membership, fields: [joinedOn, membershipEndsOn, outstandingFees] }

A page gives its fields once, as `fields` or as `sections`, never both. So
there is one way to say each page, and every existing page stays valid. A
page says nothing of columns, widths or positions. A section is a group, and
a stack decides how groups sit on a screen.

### Compact screens

What a page keeps when the window is compact is a design decision. A list of
loans on a phone shows the member and the due date and leaves the rest for
the view. The design says which columns stay, in order:

    loans-list:
      columns: [memberId, bookId, loanedAt, dueOn, status, lateFee]
      compactColumns: [memberId, dueOn, status]

The columns must be the page's own (`page`). What compact means in points
or pixels, and whether the columns become a stacked row, is the stack's.
SpecArch names one class, compact, because both platforms agree on it and
a design that names three classes would be negotiating with the stack.

### Page elements

A back-office form picks a member from a list instead of taking a hand-typed
identifier. A list offers Deactivate only on a row that is active. The
design says both, and the rest of a screen's elements, as maps keyed by the
field they are about, beside the page's fields. They are `pickers`,
`fieldConditions`, `checks` and `enteredTwice`, and `when` and `reason` on
an action (`docs/conventions.md`, Page elements). A field's condition is an
expression over the record, or a permission that the caller must hold
(`readOnlyUnless`, `hiddenUnless`). So a field's mode differs by role
without naming a role (ADR-197). Each picker goes through a relation that
the entity declares. Each condition is an expression in the subset that the
checks use. So a stack reads the same rule that the server applies. The
stack decides whether a picker is a combo box, a dialog or a search page.

### Accessibility

The design names the target once:

    accessibility: { standard: WCAG 2.2, level: AA }

With a target, the validator checks what the design decides (`accessibility`):

- every field shown on a page has a label: its `title`, JSON Schema's own
  keyword. A name made readable would be a guess, and a guess is not a
  label;
- every action has a label, and no two actions of a page share one, so a
  screen reader can tell them apart (4.1.2);
- a field a list filters by has a title too, since a filter is an input
  (3.3.2);
- on a content page, every image has its `alternativeText` (1.1.1). Every
  link has its `label`, which says where it leads (2.4.4). No heading skips
  a level below the one before it, and the page's title is level 1 (1.3.1);
- the contrast of every pair of colour tokens that the theme declares is at
  least what its use asks at the target's level. At AA it is 4.5:1 for text
  and 3:1 for large text and the parts of a control (1.4.3, 1.4.11). At AAA
  it is 7:1 and 4.5:1 for text (1.4.6). It holds in every mode, computed by
  WCAG's own formula for relative luminance on 8-bit sRGB values. A theme
  without a target, or with level A, at which WCAG asks no contrast, is held
  to AA. AA is the level that laws ask for.

The validator cannot tell whether a problem is about one field. So a failed
state names its `field` when the analyst knows it. A stack's drawing decides
whether colour alone tells a state (1.4.1), so this is the generator's
check.

The generator honours what the validator cannot check, and a commissioning
check verifies it. That covers a target size on the screen, the focus order
as built and the names that a component library gives. For each criterion,
the techspec says who covers it: the design, the generator or a person. So
the owner sees what is left to test by hand.

### The visual design: tokens

The theme is a design file of its own, `design/theme.yaml`, in the
format of the Design Tokens Community Group (Format Module 2025.10),
written as YAML:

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
      pairs:
        - { text: color.text, background: color.background, use: text }
        - { text: color.link, background: color.background, use: text }

A colour is the format's object: its colour space, its components and,
optionally, its `alpha` and its `hex`. SpecArch takes the srgb space
only, the one WCAG computes contrast in, and checks that a `hex`, when
given, is the colour the components give. A token may be an alias of
another, `{group.token}`, as the format allows. The types taken are
color, dimension, fontFamily, fontWeight, duration and number.

`modes` gives a token another value in a mode, and the tokens' own values
are the default. `pairs` names which colours are shown on which background
and for what `use`: text, large text, or the parts of a control. The
contrast check reads that. The design file holds values and names only. A
stack uses a token as that stack's generator writes it: CSS custom
properties for the web, a `Color` per part for SwiftUI. It goes through the
`design-tokens` idiom on Next.js and Carbon and on SwiftUI
(`docs/idioms.md`). A specification without a theme is valid. The stack's
own look applies, and the contrast check has nothing to read.

Left out on purpose are the format's composite types (typography, shadow,
border, transition, gradient, stroke style) and its cubic Bézier curves.
Motion, and illustrations and icons as files, are left out too. SpecArch
takes them when a real specification needs them.

## What a generator needs beside the design

The implementation file says how a stack builds the interface, so the
design never names a component:

| Concern | Where | Example |
|---|---|---|
| the component library, and the component per page kind and per field type | target settings, and the ui-components idiom | SwiftUI `List` and `Form`; a project's own `DataTable` |
| the navigation container | target settings | a `NavigationStack` with a tab bar on compact, a split view on regular |
| how a token becomes code | the stack's generator, through the design-tokens idiom where one renders the stack, and which token plays which part in target settings | Carbon's `text-primary` from the part text; CSS custom properties |
| the compact class in points or pixels | target settings, defaulting to the platform's | 600 density independent pixels |
| the event bus of the web | the generated code, per the roadmap | one module with every event name as a constant |
| strings and their translations | a strings file per stack, keyed by page and state | `Localizable.strings` |

Each is an idiom or a setting. So a project that renders its screens from
its own schema layer, as `docs/generators.md` asks, overrides the component
part and keeps the rest.

## The documents

The techspec's pages part has:

- the screen-flow diagram with every event: navigation, submission,
  selection, and the operations called;
- a Mermaid flowchart per flow, its steps and the event of each;
- per page, its sections in order, its states with their messages, and
  what it keeps on a compact screen;
- the theme's tokens with their values per mode, and each text pair's
  contrast ratio;
- the accessibility table: each WCAG 2.2 criterion the design decides,
  and whether it is satisfied, the generator's, or a person's to check.

A wireframe drawn as an image is left out. The structure table says the same
in words that an owner can review. A drawing invites a review of pixels that
the design does not fix.

## Which generator first

| | SwiftUI | Plain JavaScript web |
|---|---|---|
| a real hand-built screen to reproduce | several, in the owner's iPhone and Mac apps | none hand-built in plain JavaScript yet |
| what the generated screen depends on | the SDK only | nothing: ES modules, no build step |
| how it is checked | `swift build` and a preview, on the Mac that builds SpecArch's Swift validator | a browser test runner |
| reach | iPhone, iPad and Mac from one code base | every browser |

SwiftUI first. `docs/generators.md` accepts an emitter only once it
reproduces a hand-built screen, and SwiftUI is where such screens exist
today. It also covers the Mac and the phone at once. The web generator
follows, against the first web screen built by hand under the roadmap's
plain JavaScript rules. The owner picks (D9), and nothing is built before
that.

## Decisions for the owner

| | Decision | Owner |
|---|---|---|
| D1 | The design says structure, behaviour and rules; geometry, components and animation are a stack's | confirmed |
| D2 | A page's states are the named set loading, content, empty, filtered empty, submitting and failed, with failed per problem type; a page does not declare its own state machine; states are optional, and complete once given | confirmed |
| D3 | Events and flows after IFML: `onSubmitted`, `onSelect` and an action's `then`, each with `navigate`, `with` and `message`; `flows` as named tasks across pages, each a test subject | confirmed |
| D4 | A form or view gives its fields once, as `fields` or as titled `sections`, and the order is the focus order | confirmed |
| D5 | One screen class, compact, with `compactColumns`; the stack sets its size | confirmed |
| D6 | `accessibility: { standard: WCAG 2.2, level: AA }` in the design turns on the checks listed above; without it only the theme's contrast is checked, at AA | confirmed |
| D7 | The theme is `design/theme.yaml` in the Design Tokens Community Group format, `$type` and `$value` kept, srgb colours only, with `modes` and `pairs` as SpecArch's | confirmed |
| D8 | No wireframe images in the documents; the structure table and the diagrams instead | confirmed |
| D9 | The first UI generator: SwiftUI was recommended, against a hand-built screen of an existing app | plain JavaScript for the web, picked |

## Implementation items, in order

Items 1 to 5 are built. Item 6 is built for the web in plain JavaScript, the
owner's pick (D9). It came as list pages first (ADR-040), then views and the
navigation between pages (ADR-152), then forms and task pages (ADR-153).

1. Add the keywords of D2 to D7 to the schema, `docs/conventions.md` and the
   rule enum (`state`, `flow`, `accessibility`, `theme`). Do it spec first,
   with an ADR per decision.
2. The validator rules in Go and Swift, with a conformance case per rule,
   printing the same output.
3. The derived cases: per state, per problem type of a page, and per flow.
4. The techspec: the screen-flow diagram with every event, the flows, the
   page structure, the theme and the accessibility table.
5. Give the library lending example states on every page, a flow and
   sections on the member view. Give it compact columns on the loans list, a
   theme and the accessibility target.
6. After the owner's pick, the first UI generator, written against the
   hand-built screen it must reproduce.

A second web generator, TypeScript on Next.js and Carbon, with the
components as the `ui-components` idiom, is designed and planned in
`docs/ui-nextjs-carbon.md`.

## Left out

The owner's applications are referred to only as the place hand-built
SwiftUI screens exist; none is named, and nothing of them is in this
repository.
