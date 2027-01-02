# The style of the diagrams SpecArch draws

SpecArch draws every diagram that its documents carry. The pdf of a
document draws each Mermaid block (ADR-250). The html page has
the same drawings as SVG, and `specarch-gen-bpmn` draws each workflow as an SVG.
This file is the design that gives all of them one style. The style is the one of
diagram-design, an open style guide for technical diagrams. It has role
colours in a light and a dark skin, and type roles. It also has node kinds
with tags, rounded orthogonal connectors with masked labels, a legend, a
4px grid and a complexity budget. The decision record is ADR-261. The
build items at the end follow from it.

The three tests of `docs/diagrams.md` apply here too. The compiler test
(`docs/principles.md`): a diagram that breaks the style is still drawn,
and every problem is in the one problems file, at its entry. The
acceptance test (`docs/acceptance.md`): a picture is fast to show and
easy to read in a review. The source test (ADR-248, ADR-249, ADR-250): the
pdf draws only what its Markdown says. So the Mermaid text carries
everything the style needs, and a Markdown viewer still draws it.

## Where each point stands

| Point | What the style needs | Decision | Status |
|---|---|---|---|
| 1. colour roles, light and dark | eleven role colours in two skins | one table of roles in `internal/diagram`; the pdf uses the light skin on the white page; the SVGs use both skins | built in `internal/diagram`, the pdf and both SVGs |
| 2. type roles | a serif title, a sans name, a mono sublabel, tag and edge label | the Go fonts for sans and mono; the serif title on the SVG pages; in the pdf the document's heading is the title | built in the pdf and both SVGs |
| 3. node kinds and the tag | seven treatments and a tag chip | a kind per node from the specification's own keys; a tag word per kind | built |
| 4. the kind in the Mermaid text | the pdf reads the kind from the Markdown | `classDef` and `class` lines in flowcharts; a `%% class` comment in a sequence | built |
| 5. connectors | rounded orthogonal routes, masked labels, spread ports, hops | a new edge router in `layout.go` after the ranks are placed | built in the pdf and the entity SVG, with the text cardinality the owner chose |
| 6. legend, grid, budget | a legend of the kinds used, a 4px grid, about 9 nodes and 12 arrows | a legend strip under each drawing; the grid in layout units; the budget as a document-time finding | built, with an arrow sample per kind used |
| 7. kinds with no upstream guide | a treatment for each diagram SpecArch draws that the guide does not cover | a rule per kind, and a rule per element for the two SVGs, below | built for each kind in the pdf and for both SVGs |
| 8. the notice | the MIT notice of the style, and of a font when one is embedded | `NOTICE` and `third_party/diagram-design/` | done |

## Standards first

- **diagram-design** (https://github.com/cathrynlavery/diagram-design,
  read at commit 95425dd, MIT licence, copyright (c) 2025 Cathryn Lavery).
  Its `references/style-guide.md` is the one source of the colours, the
  type roles, the strokes and the node treatments. `primitives-core.md`
  gives the six connector rules, the node box, the masked arrow label, the
  legend strip and the accessible figure. `layout-budget.md` gives the 4px
  grid and the budgets. The type guides used here are `type-flowchart.md`,
  `type-state.md`, `type-er.md`, `type-sequence.md`,
  `type-architecture.md`, `type-deployment.md` and
  `type-requirement-traceability.md`. `import-mermaid.md` says how a
  Mermaid diagram maps to the style. The guide writes SVG for a web page.
  SpecArch takes its values and rules, not its files.
- **diagram-design-lib 0.1.0**, an MIT TypeScript port of the guide for
  three kinds (architecture, sequence, flowchart). It was read for the
  exact values (`tokens.ts`), the primitives (`primitives.ts`) and the
  router (`route.ts`). Nothing of its code, examples or sample text is
  copied. It loads its fonts from a web font service. SpecArch does not,
  because the pdf embeds its fonts.
- **WCAG 2.x contrast**. The guide holds every role to 4.5:1 for text and
  3:1 for a line or a border, against the surface it is on, in both skins.
  A translucent colour is composited before it is measured. SpecArch keeps
  this contract and measures it in a test.
- **Mermaid** `classDef` and `class` (flowchart and state diagram). A
  class names a style that a viewer applies to the nodes it lists. A
  sequence diagram has no class.
- **SIL Open Font License 1.1** (OSI-approved). Instrument Serif is under
  it, with no reserved font name. A subset may be embedded.
- **PDF/UA** tagging, as ADR-250 decision 3 uses it today: each picture is
  a Figure with its description, and its labels are real text.

## 1. Colour roles and the two skins

The guide names each colour by its role, never by its value. SpecArch
takes the eleven roles with the guide's values:

| Role | Light | Dark | What it colours |
|---|---|---|---|
| `paper` | `#f5f5f5` (SVG), the white page (pdf) | `#2d3142` | the ground, the mask behind a label |
| `paper-2` | `#ececec` | `#393e53` | a note, a secondary fill |
| `ink` | `#2d3142` | `#f5f5f5` | a name, the stroke of a plain node |
| `ink-strong` | `#111111` | `#111111` | text on an accent fill |
| `muted` | `#4f5d75` | `#bfc0c0` | a default arrow, a secondary text |
| `soft` | `#5a6580` | `#949eb2` | a sublabel, an arrow label, a zone label |
| `rule` | `ink` at 0.12 | `ink` at 0.12 | a hairline |
| `rule-solid` | `#bfc0c0` | `rgba(191,192,192,0.25)` | a baseline, the legend's rule |
| `accent` | `#bf4520` | `#f08a59` | the focal node, at most two per drawing |
| `accent-tint` | `accent` at 0.08 | `accent` at 0.10 | the fill of the focal node |
| `link` | `#2e5aa8` | `#739fdf` | a call to another system |
| `card` | `#ffffff` | `#393e53` | the fill of a `backend` node |

The guide writes the `backend` fill as white in the light skin and as
`paper-2` in the dark skin. SpecArch gives that fill a role of its own,
`card`, so that one table gives each treatment in both skins.

The colours that `internal/diagram/draw.go` uses today map to the roles:

| `draw.go` today | Role |
|---|---|
| `ink` | `ink` |
| `soft` | `soft` |
| `line` | `muted` |
| `nodeFill`, `nodeEdge` | the treatment of the node's kind (point 3); a plain node is `backend`: white fill, `ink` stroke |
| `headFill` | `paper-2` (the header of an entity, the box of a participant) |
| `white` | `paper` (the mask) |
| `group`, `groupEdg` | a zone: `ink` at 0.02 fill, `ink` at 0.20 stroke, dashed 4,4 |
| `noteFill`, `noteEdge` | a note: `paper-2` fill, `rule` stroke (point 7) |

**One table, three writers.** The roles go in one Go table,
`internal/diagram/style.go`, with both skins. `internal/diagram` (the pdf),
`internal/genbpmn/write.go` (the workflow SVG) and the entity SVG of
`internal/generate/site.go` all read it. The BPMN SVG writes both skins,
the dark one under `prefers-color-scheme: dark`, as it does today. The
site writes the roles as its CSS variables for its light and dark theme.
So a `Path` and a `Text` carry a role and an opacity, not a colour value.
The writer reads the value from the skin that it draws.

**The pdf is light.** A pdf has one layout and no theme
(`docs/document-formats.md`). It is printed and filed on white paper. So
the pdf uses the light skin, and its paper is the page. The drawing gets
no background rectangle: the guide's default is a diagram on the page with
no container, and a grey rectangle on a white page reads as a frame.
The pdf writer has no alpha. So a translucent role (`rule`, `accent-tint`,
a fill at an opacity) is composited over the paper when it is drawn. Every
light text role is darker against white than against `#f5f5f5`. So each
ratio of the contract only grows (`accent` 4.71:1 on `#f5f5f5`, about
5.1:1 on white).

**The contract as a test.** A test composites every role over its skin's
paper, and over the white page for the pdf. It fails when a text role
falls under 4.5:1 or a line role under 3:1. The guide checks the same
with its own script. A second test reads each SVG as it is written, in
the light and the dark skin. It composites what is drawn under each text
and measures the text on it. It measures each opaque line and mark on
every ground a text of the drawing stands on.

**Text in a box.** The fill of a box is `card`. In the dark skin, `soft`
on `card` is 3.92:1 and `accent` on `card` is 4.27:1, under 4.5:1. So a
text inside a box is `ink` or `muted` (5.79:1 on the dark `card`), never
`soft` or `accent`. `soft` keeps its jobs on the paper and in a zone.

**Decorative lines.** A zone's frame, a tag chip's border and the
legend's hairline are translucent strokes. They separate areas and carry
no meaning of their own, so the 3:1 contract of a line does not apply to
them. Every line that carries meaning is opaque: a flow, an edge, an
outline, an arrowhead, a sign in an event.

**The ground of an SVG.** A workflow SVG stands alone, so it draws a
`paper` rectangle under everything. The site's entity SVG takes `paper` as
its background. A viewer's own page colour then never changes a ratio.

## 2. Type roles

| Role | The guide | SpecArch | Size in layout units |
|---|---|---|---|
| `title` | Instrument Serif 400 | Instrument Serif by name, SVG pages only (below) | 28 |
| `node-name` | Geist 600 | Go Medium | 12 |
| `sublabel` | Geist Mono 400 | Go Mono | 9 |
| `eyebrow` (tag, legend, zone) | Geist Mono 500, uppercase, tracked 0.18em | Go Mono, uppercase, tracked 0.18em | 7 to 8 |
| `arrow-label` | Geist Mono 400, uppercase, tracked 0.06em | Go Mono, tracked 0.06em, case kept | 8 |
| `callout` | Instrument Serif Italic | not used (below) | 14 |

**Fonts.** The pdf embeds the Go fonts today (Regular, Bold, Italic, Bold
Italic, Mono), and the body text of every book is set in them. The guide
wants three families: serif, sans and mono. It says the contrast between
them carries meaning. SpecArch keeps the Go fonts for the sans and the mono
roles. They are embedded, licensed and measured already, and a diagram then
matches the text around it. Go Mono advances 0.6em per character, which
is the width budget of the guide (0.60em to 0.62em). Go Medium comes from
the same module (`golang.org/x/image/font/gofont/gomedium`, same licence)
and stands for the guide's weight 600.

**The title and the serif.** The guide's `title` is the page's H1, above
the SVG, not inside it. In a pdf the document's own heading above the
figure is that title, in the book's face. So the pdf draws no title inside
a figure, and it needs no serif font. The html page does the same. A BPMN
SVG that stands alone sets its title in the `title` role, with the font stack
`'Instrument Serif', serif`. It ships no font file: a viewer without
Instrument Serif gets its own serif, as the guide's `system` font source
does. The guide keeps the `callout` role for an editorial aside, at most
two per drawing. No diagram that SpecArch draws has one: a sequence note is
not an aside (point 7). When a callout comes, the pdf embeds Instrument
Serif Italic (SIL OFL 1.1, with no reserved font name), with its licence in
`third_party/fonts/` and a paragraph in `NOTICE`.

**The type of a text.** `Text` gets a role in place of `Bold`, and
`Measure` takes the role. The pdf writer picks the face from the role.

**Case.** The guide sets an arrow label and an eyebrow in upper case and
keeps an arrow label to 14 characters. SpecArch sets its own fixed words
in upper case: a tag, `LEGEND`, a combined-fragment operator. Every text
that comes from the specification keeps its case and its length. Such a
text is an operation id, an event, a guard, a field or a zone's name. Upper
case would change an id, so an id copied from the pdf would not match the
code. A cut would drop text, which the compiler principle forbids. A long
label wraps, as it does today. The owner chose this on 2026-12-20.

**Sizes.** The layout works in the guide's units, the CSS pixel. One unit
is 0.75 pt, the CSS ratio of a pixel to a point. A 12-unit name is 9 pt
before the fit scale of ADR-250 decision 2.

## 3. Node kinds and the tag

The guide has seven treatments:

| Treatment | Fill | Stroke | Used for |
|---|---|---|---|
| `focal` | `accent-tint` | `accent` | the system this specification describes; at most two per drawing |
| `backend` | `card` | `ink` | a service, a package, a page, a step, a state, an entity, a proxy, a module of the estate, an operation in a delegation chain |
| `store` | `ink` at 0.05 | `muted` | a database, a message broker, a file store, a channel |
| `external` | `ink` at 0.03 | `ink` at 0.30 | another system: a dependency of kind `system`, a client of kind `service`, a library, a module outside the estate |
| `input` | `muted` at 0.10 | `soft` | a person: a role's holder, `anyone` for a public entry; the client side of a sequence |
| `optional` | `ink` at 0.02 | `ink` at 0.20, dashed 4,3 | nothing yet (point 7) |
| `security` | `accent` at 0.05 | `accent` at 0.50, dashed 4,4 | an identity provider, the sign-in step of the pages flowchart |

**The tag.** A node of the context, component, deployment, network,
estate, delegation chain and entity diagrams carries a tag chip in its
top-left corner. So do the sign-in node of the pages flowchart, the
dependencies of a workflow and a step of the workflow SVG (point 7). The
chip is a rectangle with a 2-unit radius, 12 units high, 8 units in and 6
down. Its stroke and its word follow the guide's table of tags:

| Treatment | Stroke of the chip | Colour of the word |
|---|---|---|
| `focal` | `accent` at 0.50 | `accent` |
| `backend` | `ink` at 0.40 | `ink` |
| `store` | `muted` at 0.50 | `muted` |
| `external` | `ink` at 0.22 | `soft` |
| `input` | `soft` at 0.40 | `soft` |
| `optional` | `ink` at 0.22 | `soft` |
| `security` | `accent` at 0.50 | `accent` |

The word is in the `eyebrow` role at 7 units, tracked 0.08em.
The word comes from the kind keyword. A kind keyword is a value of the
specification, the same in every language, so the tag is not translated.

**The class.** Each kind has one class word, which the Mermaid text
carries (point 4). One table in `internal/diagram` gives the treatment and
the tag of each class. So the drawing needs the class only: two kinds with
one treatment, such as a database and a message broker, keep their own
tags.

| Where the kind comes from | Kind | Class | Treatment | Tag |
|---|---|---|---|---|
| the root `info.title` in the context diagram | the system | `focal` | `focal` | `SYSTEM` |
| a role's holder (ADR-135); the person at the edge of a delegation chain | person | `person` | `input` | `PERSON` |
| the caller's program in a sequence: `Client`, `Browser` | client | `client` | `input` | none: a participant carries no tag |
| a client of kind `service`; a service that `via` names | another system | `external` | `external` | `EXT` |
| `dependencies.<name>.kind` (`dependencyShape`) | `system` | `external` | `external` | `EXT` |
| | `database` | `database` | `store` | `DB` |
| | `messageBroker` | `messageBroker` | `store` | `QUEUE` |
| | `fileStore` | `fileStore` | `store` | `FILES` |
| | `identityProvider` | `identityProvider` | `security` | `IDP` |
| `signIn.provider`, the sign-in node of the pages flowchart | `identityProvider` | `identityProvider` | `security` | `IDP` |
| a channel of the context diagram that no dependency carries | channel | `channel` | `store` | `CHANNEL` |
| `servers[].kind` (`serverShape`) | `service` | `service` | `backend` | `SVC` |
| | `proxy` | `proxy` | `backend` | `PROXY` |
| | a server that is a dependency | the dependency's class | the dependency's | the dependency's tag |
| a layout entry of the component diagram | package | `package` | `backend` | `PKG` |
| a library of the component diagram | library | `library` | `external` | `LIB` |
| a module of the estate's module map | module | `module` | `backend` | `MODULE` |
| a module outside the estate | another system | `external` | `external` | `EXT` |
| an operation in a delegation chain | operation | `operation` | `backend` | `OPERATION` |
| an entity of the entity diagram | entity | none: every node is one | `backend` | `ENTITY` |

States, the steps of a flowchart and the participants of a sequence carry
no tag. There, the shape or the row says the kind, as the guide's state,
flowchart and sequence guides do. A participant still has a treatment, so
it has a class:

| Participant of a sequence | Class | Treatment |
|---|---|---|
| the system, in an operation, a command, a scenario and the sign-in | `focal` | `focal` |
| the gateway, in a forwarded request | `focal` | `focal` |
| `Client` of an operation or a gateway; `Browser` of the sign-in | `client` | `input` |
| `User` of a command; an actor of a scenario | `person` | `input` |
| a channel that an operation emits on | `channel` | `store` |
| `Files` of a command | `fileStore` | `store` |
| a dependency that an operation calls | the class of its kind | by its kind |
| the provider of the sign-in, or of a gateway's keys | `identityProvider` | `security` |
| the service that a gateway forwards to | `external` | `external` |

**Shapes.** ADR-134 and ADR-136 draw each kind in its own shape: a
cylinder for a database, a double box for a broker, a slanted box for a
file store, a hexagon for an identity provider and a box with a bar for a
proxy. The guide draws a box with the treatment and the tag. Its
`import-mermaid.md` turns a Mermaid cylinder into a flat box with a store
treatment. The drawing follows the guide. The Markdown keeps the shapes,
so a viewer that does not read the classes still shows the kind.

## 4. How the Mermaid text carries the kind

The pdf draws only from the Markdown (ADR-250). So the kind must be in
the Mermaid text, in a form that every Mermaid viewer still draws:

- **A flowchart** (context, component, deployment, network, estate,
  delegation chain) carries one `classDef` per class it uses and one
  `class` line per class that lists its nodes, in the order of the nodes.
  Examples: `classDef focal stroke:#bf4520,stroke-width:2px` and
  `class system focal`. The class name is the class word of point 3.
- **A `classDef` carries no fill and no text colour.** A Markdown viewer
  in a dark theme draws its own dark fill and light text. A light fill
  from SpecArch would put light text on a light box there. A class carries
  a stroke only: `focal` the accent (3.7:1 against a dark viewer's
  background, `#0d1117`), `identityProvider` a dash
  (`stroke-dasharray:4 3`, with a space, since a comma ends a style). The
  other classes carry `stroke-width:1px`, which changes nothing in a viewer
  and names the class.
- **A step of the pages, flow, workflow and handler flowcharts carries no
  class.** The guide's flowchart says the shape carries the type, not the
  colour. Their shapes already do. Two kinds of node there are not steps,
  and they carry a class: the sign-in node of the pages flowchart
  (`identityProvider`), and each dependency that a workflow calls (the
  class of its kind).
- **A node with a class is a box** with the treatment and the tag of its
  class. A node with no class keeps its Mermaid shape and has the
  `backend` treatment.
- **A state diagram and an entity diagram carry no class.** Mermaid
  refuses a class on `[*]`, and every node there is of one kind.
- **A sequence diagram** has no class in Mermaid. Its kinds go in a
  comment line, `%% class <participant> <class>`, after the participants.
  A viewer skips a comment. The pdf reads it.

**The parser.** `internal/diagram/parse.go` refuses `classDef`, `class`
and `style` today. It learns `classDef` and `class`, and the `%% class`
comment in a sequence. A class name that is not a class of point 3 draws
the node as `backend`, and the test over the generated blocks fails on
it. `style` stays refused: no generator writes it.

## 5. Connectors

The guide's six connector rules apply to every graph that `layout.go`
lays out (flowchart, state, entity):

1. **Rounded orthogonal routes.** An edge leaves its source through the
   side that faces the next rank: the right side across, the bottom side
   down. It runs into the channel between two ranks, turns, runs along
   the channel, turns again and enters its target through the facing
   side. Each turn is a quarter arc with an 8-unit radius (6 where there
   is no room). Two cubic curves draw the arc, since `Path` has `C`.
   Ends on one line are joined by a straight line. No edge is diagonal.
   An edge that spans several ranks runs through its points (the dummy
   vertices) in the same way. Where a node is too narrow for a port to
   meet the line beside it (a box of one short word), a turn takes half of
   the short piece, and its radius is less than 6.
2. **Masked labels with a gap.** A label sits on a `paper` mask rectangle
   with a 2-unit radius. The mask is 6 units clear of the line: above a
   horizontal segment, beside a vertical one. The label goes beside the
   piece of its edge in the rank after the source. The layout keeps room
   for it there: the label's point in that rank is as wide as the mask and
   its gap, so the mask is clear of each node and line of the rank. The
   longest segment is not used, because the room for a mask on it is not
   known before the tracks are placed.
3. **No shared stroke.** Each edge gets its own track in a channel, 12
   units from the next. An edge that leaves where another one arrives runs
   on the track before it. Where edges take each other's places (one goes
   from a to b, another from b to a), no order of the tracks obeys this.
   One of these edges then changes track in the channel. It does so 12
   units clear of each other line: between its two ends where there is
   room, else beside them.
4. **Spread ports.** The k-th of N edges on one side of a node sits at
   `L * k / (N + 1)` along it, at least 8 units from a corner. Ports are
   ordered by where each edge meets the rank beside the node, so the
   tracks do not cross in the channel next to it. An edge that turns again
   after that rank, past a label's point, can still cross its neighbour
   there when the order of the ranks puts their far ends the other way
   round. One port alone on a straight side meets its line where it
   comes from, so the edge runs straight. A round or a pointed side (a
   circle, a diamond, a cylinder's end) has no corner: it takes one port at
   its middle and several over its middle half, where the outline is near
   the side's line. A port that stands less than 12 units from the line
   it meets moves onto that line, if it keeps its order, 12 units from the
   next port and 8 from a corner. The points of an edge between its ports
   move onto one line where they stand a few units apart. So the edge
   draws no small jog where the nodes leave room.
5. **No edge behind a node.** A track that would pass through a node is
   moved round it. The nodes that no arrow touches stand in a grid under
   the rest of the graph. The grid starts 24 units below the lowest node,
   line and label, rounded up to the 4px grid of point 6. It keeps room in
   each cell for the loops of its node.
6. **No mask on a node.** No mask touches a node or a line. The router
   does not move a label: the room the layout keeps for it (rule 2, and
   for a loop's label the room beside its node) holds it clear.

**Hops.** Where two edges still cross, the less important one gets an
8-unit half circle over the other. A dashed edge is less important than a
solid one. Between two solid edges, the later one in the source hops.

**Arrows.** A head is the guide's 8 by 6 triangle, filled in the stroke's
colour. An edge is `muted`, or `link` in two cases. In a diagram with no
zones, it is `link` when it reaches an `external`, `store` or `security`
node. In a diagram with zones (a Mermaid `subgraph`), it is `link` when it
joins two zones, or a zone and a node outside every zone. Both cases are
in the Mermaid text. A dashed edge (Mermaid `-.->`) uses the dash 5,4. The drawing
paints the zones first, then the edges, then the masks, then the nodes.

**What changes in `layout.go`.** The ranks, the order and the positions
of the Sugiyama method stay. `smooth`, which draws a curve through the
points, makes way for an orthogonal router. The router runs after the
positions are set. It gives each edge its ports, its tracks in each channel
and its hops. The gap between two ranks grows to hold the tracks of its
channel. `spreadPorts` in `connect.go` spreads the ends of each side, as
rule 4 says. `Path` gets a dash
pattern in place of `Dash bool`, since the guide uses 4,3, 4,4 and 5,4.

**A state diagram.** The guide's state example draws a forward transition
straight and a transition back as one curve. SpecArch draws a back edge
(an arrow the cycle breaking turned) as a rounded orthogonal route round
the outside of the ranks. A self-transition is a loop beside its state:
right of it when the ranks run down, under it when they run across. Its
label is beyond the loop. The layout keeps room for the loop and its
label after the node across the ranks, and along the ranks the node's
rank is at least as long as the label's mask, so the mask is clear of the
channels on both sides. A state with several self-transitions has one
loop for each, one round the other, and the first one of the source is
the innermost. Each loop has its own two ports, 6 units from the ports of
the next loop, and the next loop stands 8 units further out. The state is
long enough along the ranks for the ports of each loop. The labels stand beyond the outermost loop, in the
order of the source along the ranks, 4 units apart. The layout keeps room
for each loop and for the whole row of labels. The guide puts the loop
above the state, but above a state is the channel where the arrows into
the state run, so a loop there would cross them.

**An entity diagram.** The guide writes the cardinality as text at each
end, in the `arrow-label` role, 10 to 12 units from the box: `1`, `N`,
`0..1`, `1..*`. The drawing takes this
text, with the exact meaning of the four Mermaid cardinalities: `||` is
`1`, `|o` is `0..1`, `}|` is `1..*`, `}o` is `0..*`. The Markdown keeps
Mermaid's symbols. The owner chose the text on 2026-12-20. The text is
beside the line, 10 units from the box. The channel next to an entity is
wide enough that the text is clear of the first track. A side of an
entity with several ends is long enough for one pitch per end: the text,
4 units from its line, and 6 clear of the next line.

**A sequence diagram.** `sequence.go` lays it out, not the router. Each
message is one straight horizontal line on a row of its own. So it needs
no turn, no port and no track. A lifeline is not an edge, so a message
crosses it with no hop.

- A call is solid with a filled head. It is `muted`, or `link` when it
  reaches an `external`, `store` or `security` participant.
- A return (Mermaid `-->>`) is `muted`, dashed 5,4, with a filled head.
- A message to oneself is a loop with rounded turns, and its label is at
  the right of the loop.
- A label is on a mask, 6 units above its line. It sits in the first gap
  between two lifelines that holds it.
- A lifeline is `ink` at 0.20, dashed 3,3.

The guide draws the main success response in the accent. SpecArch draws
it as any return: the Mermaid text does not say which answer is the main
one, and the accent then marks only the focal participant.

## 6. Legend, grid and budget

**The legend.** A strip under the drawing, after a hairline in `ink` at
0.10. It starts with `LEGEND` in the `eyebrow` role, then one sample per
treatment and one per arrow kind that the drawing uses, in the order of
point 3, each with its kind word. A drawing that uses only `backend`
nodes and plain arrows has no legend. The arrow kinds are `ARROW`,
`DASHED` and `LINK`, and `CALL` and `RETURN` in a sequence. The legend is
part of the Figure, and the Figure's description names the kinds.

**The 4px grid.** Every node origin, width, height, gap and padding is a
multiple of 4 layout units: before the fit scale, not after it. A node's
width rounds up to the next multiple of 4 after its text is measured.
Text baselines, radii and stroke widths are off the grid, as the guide
allows.

**The budget.** The guide allows about 9 nodes and 12 arrows per diagram.
It adds limits per kind: 5 lifelines in a sequence, 8 entities, and 3
zones, 6 nodes and 8 paths in a deployment. Over the budget it splits a
diagram into an overview and its details. SpecArch does not split: the
diagram is the specification's content, and a split is a reader's choice.
It reports the overage. `specarch document` writes one finding per
element whose drawings go over their budget, `diagram_budget`, a warning
in the problems file at the element the diagram draws:

| Diagram | Element of the finding |
|---|---|
| the context diagram | the root |
| the entity diagram; a state diagram | `entities`; its entity |
| a sequence | its operation, command, scenario or gateway, or `signIn` |
| the pages flowchart; a flow; a workflow | `pages`; the flow; the workflow |
| a handler flowchart | the `handler` record of its mapping, in the implementation file |
| the delegation chain | `tokens`, whose section draws it |
| the component diagram | `layout` of its implementation file |
| the deployment or network diagram | the deployment, in its implementation file |
| the estate's module map | `modules` of the estate file |

An estate has no problems file of its own, so `specarch document` prints
the finding of the module map with the estate's other problems. A diagram
that is drawn in several documents gets one finding. The finding names the counts
and the limit. The drawing is still drawn in full. It is not a validator
rule, so `specarch validate` does not report it. The owner chose this on
2026-12-20. The counts in the examples: two drawings are over, the
context diagram (10 nodes) and the pages flowchart (25 nodes, 26 arrows)
of library-lending. No sequence, entity diagram or state diagram is
over. SpecArch's own technical specification has one more, its component
diagram. The finding names each count with its limit, for example
`the pages flowchart has 25 nodes (budget 9) and 26 arrows (budget 12)`.

## 7. Kinds with no upstream guide

| What SpecArch draws | Closest guide | Rule |
|---|---|---|
| the context diagram | architecture | the system `focal`, people `input`, other systems `external`, dependencies by kind; edges to other systems `link` |
| the component diagram | dependency | one `PKG` node per layout entry, `backend`; the libraries a zone of `LIB` nodes, `external`; edges `muted` |
| the network diagram | deployment | zones as the deployment's zones; a link that crosses a zone `link`, one inside a zone `muted` |
| the estate's module map | architecture | each module of the estate `backend` with tag `MODULE`; a module outside the estate `external` with tag `EXT` |
| the delegation chain, across the modules given (`chainsDiagram`) | architecture | the person at the edge `input` with tag `PERSON`; each hop, a module and its operation, `backend` with tag `OPERATION`; edges `muted`, each with the token and the caller's proof as its label |
| the delegation chain of one specification (`callChain`) | architecture | each service that `via` names `external` with tag `EXT`; each operation it calls `backend` with tag `OPERATION`; edges `muted`, each with the token as its label |
| the pages flowchart and a flow | flowchart | pages as steps; the sign-in node `security` with tag `IDP` |
| a workflow (Mermaid) | flowchart, swimlane | the shapes it writes today (a box, a diamond, a flag, a subroutine box) carry the type of a step, as the guide's flowchart says; each dependency a box by its kind, with its tag; the edge to a dependency and the undo edge dashed 5,4 |
| a handler flowchart | flowchart | the guide as it is |
| a sequence note | none | a `paper-2` box with a `rule` hairline and a 4-unit radius, its text in the `node-name` face at weight 400; not a callout, since the guide keeps callouts to two per drawing and a scenario has a note per step |
| the permissions matrix | none | a table, not a diagram; it stays a table |
| the BPMN SVG | swimlane | the lanes as zones, the roles and colours of point 1; BPMN's own shapes kept, since the file is BPMN |
| the traceability matrix | requirement traceability | already a table with a row per requirement; the guide's columns are the same facts; no change |
| `optional` | all | no key of the specification marks a node optional today; the treatment waits for one |

**The delegation chain.** A hop is `backend`, not `focal`. A chain holds
several operations of one module, and the guide allows two `focal` nodes
per drawing. A hop in another module is `backend` too: its specification
is given with this one, as a module of the estate is. A service that `via`
names is `external`, because the drawing has only its name. No edge is
`link`, since every edge ends at an operation.

**The two SVGs.** Points 1 to 6 describe the pdf. The workflow SVG and the
site's entity SVG follow the same points, element by element:

| Element | The workflow SVG (`genbpmn`) | The entity SVG (`site.go`) |
|---|---|---|
| role colours | both skins in its own style sheet; a lane is a zone | both skins as the site's CSS variables |
| type roles | its title in the `title` role above the lanes; a step's name in `node-name`; its operation or its approvers in `sublabel`; a branch in `arrow-label` | the title "Entity relationship diagram" in the `title` role above the drawing; an entity's name in `node-name`; its fields in `sublabel` |
| node kinds and tags | each step `backend`, with its step kind as the tag: `OPERATION`, `APPROVAL`, `TASK`, `WAIT` or `UNDO` | each entity `backend`, with the tag `ENTITY` |
| connectors | the flows are orthogonal already; each turn gets the 8-unit arc, each label its mask, each crossing its hop; flows that end on one side get spread ports, 24 units apart for two and 12 for more, and a track each; a flow into another row turns 8 units clear of the texts under its source | the router of point 5 |
| legend | the rule of point 6; the dashed line from a step to its undo brings a legend | the rule of point 6; all nodes are of one kind, so there is none |
| 4px grid | each measure of its `layout.go` is a multiple of 4: an event 40 units, a gateway 48, a task 80 high, the gap between shapes 64, the gap between two lines of flows 24, and a lane's inset 12 | the layout of `internal/diagram` is on the grid |
| budget | no finding of its own: the technical specification draws the same workflow, and its finding is at the workflow | no finding of its own: the technical specification draws the same diagram, and its finding is at the entities |

- **The entity SVG is the pdf's drawing.** The site takes the drawing of
  `internal/diagram` for the same erDiagram and writes it as SVG. So one router serves both, and one test holds both.
  The `Drawing` gains the bounds of each node, so each box keeps its link
  to its entity. The drawing shows every field. It has no mark for an optional field, because the erDiagram has
  none. The entity's entry, where the box links to, says which fields are
  required.
- **The workflow SVG keeps BPMN's shapes.** An event is a circle, a
  gateway is a diamond, and BPMN's marker in it says its kind. So these
  carry no tag. A step has a tag, since BPMN draws every step as the same
  box. A flow leaves a gateway at a corner of its diamond, as BPMN draws
  it, so the 8-unit distance from a corner does not apply there. The
  `.bpmn` file takes the same positions and the plain waypoints, because
  BPMN DI has no arc and no hop.
- **The faces of an SVG.** An SVG ships no font file. The sans roles use
  `system-ui, sans-serif`, and the mono roles use
  `ui-monospace, monospace`. The layout measures the text in the Go fonts,
  so each text of the entity SVG has a `textLength`. It keeps a wider face
  inside its box.
- **A sublabel in a step.** A step's operation or its approvers is in the
  `sublabel` face, in `muted`, since the step's box is `card` (point 1).
  An event's or a decision's text stands on the lane, in `soft` or
  `ink`.

## 8. The notice

`NOTICE` has a paragraph that says the diagrams follow diagram-design,
MIT, copyright (c) 2025 Cathryn Lavery. Its MIT text is kept in
`third_party/diagram-design/LICENSE`. `third_party/diagram-design/UPSTREAM`
names the commit read and credits diagram-design-lib 0.1.0 as a reference,
MIT. No code of either is copied. A font embedded later (point 2) gets its
own paragraph and its licence in `third_party/fonts/`.

## Left out

- The dotted paper and the framed container: the guide makes both opt-in.
- A dark pdf: a pdf has one layout (`docs/document-formats.md`).
- Activation bars and combined fragments (`alt`, `opt`, `loop`) in a
  sequence: no generator writes them, and the parser refuses them.
- The guide's series palette and terminal skin: they are for charts and
  terminal cards, which SpecArch does not draw.
- A split of a diagram over its budget (point 6).
- Geist and Geist Mono: the Go fonts already hold the sans and mono roles
  (point 2).
- The accent on the main success response of a sequence (point 5).
- Upper case and the 14-character cut on texts from the specification
  (point 2).

## Building

Each item changes `spec/` first, with its design tests, the validator where a rule is added, the goldens it moves and a history entry.

1. **The style table and the fonts.** Add `internal/diagram/style.go` with
   both skins, the contrast test, Go Medium, `Text` with a role and
   `Measure` by role. Move `draw.go` to the roles. Done when the contrast test passes and every
   pdf golden moves only in colour and face.
2. **The kinds in the Mermaid and the parser.** Add the class lines to the
   context, component, deployment, network, estate and delegation chain
   generators, to the sign-in node of the pages flowchart and to the
   dependencies of a workflow. Add the `%% class` comment to the sequences. Teach `parse.go` both. Draw the
   treatments and the tags. Done when the test over every generated block
   draws each class, and the library-lending techspec shows the system
   focal and its dependencies by kind.
3. **The router.** Add the orthogonal router, the masked labels, the spread
   ports, the hops and the dash patterns in `layout.go`. Done when a test
   over every generated block finds no diagonal segment, no shared track,
   no mask on a node and no port nearer than 8 units to a corner.
4. **The legend, the grid and the budget.** Add the legend strip, the grid
   rounding and the `diagram_budget` finding of `specarch document`. Done
   when a drawing over its budget has the warning at its element, and the
   examples' counts above are reproduced.
5. **The SVG writers.** Move `genbpmn` to the style, as point 7 says. Draw
   the site's entity SVG from `internal/diagram`. Done when both SVGs pass
   the contrast test in light and dark, when the connector test of item 3
   passes on both (the gateways' corners apart), and when each entity box
   still links to its entity.
6. **Downstream.** An editor that copies `internal/diagram` takes the new
   files after item 3. This repository only names the files to copy.

## The owner's decision points

The owner decided all seven points on 2026-12-20, each as recommended. No
point is open.

1. **The pdf's title** (point 2): the document's heading above the figure
   is the title (recommended, as the guide's page H1 is), or each figure
   draws its own title in Instrument Serif. The second embeds a new font
   and repeats the heading. Decided by the owner: the heading is the title.
2. **The sequence's kind as a comment** (point 4): `%% class` comments
   (recommended), or no kind in a sequence. A comment is read only by
   SpecArch. No kind leaves the participants of a sequence plain. Decided
   by the owner: the `%% class` comments.
3. **The budget finding** (point 6): a document-time warning in the
   problems file (recommended), or a validator rule with a
   case in `spec/tests/`. The rule costs more and runs on every validate.
   The document-time warning runs only where a diagram is drawn. Decided
   by the owner: the document-time warning `diagram_budget`, not a
   validator rule.
4. **Text cardinality** (point 5): the guide's text (recommended), or the
   crow's feet. Decided by the owner: the text.
5. **The pdf's paper** (point 1): the white page as the paper
   (recommended), or the guide's `#f5f5f5` behind each figure. Decided by
   the owner: the white page.
6. **The case of a label** (point 2): a text from the specification keeps
   its case and its length (recommended), or every edge label is in upper
   case and cut to 14 characters, as the guide says. The guide's form
   changes ids, so a copied id does not match the code, and a cut drops
   text that the compiler principle keeps. Decided by the owner: the case
   and the full text are kept.
7. **A dark pdf** (point 1): the pdf stays light (recommended), since it
   has one layout and no theme (`docs/document-formats.md`, "There is one
   layout per format") and is printed on white paper. The other choice is
   a dark variant of each pdf. It doubles every pdf golden and needs a
   theme option that the formats do not have. Decided by the owner: the
   pdf stays light.
