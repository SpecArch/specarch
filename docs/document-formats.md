# Document formats: Markdown, Word and PDF

Every document that `specarch document` writes as Markdown can also come out
as Word (`.docx`) or PDF (`.pdf`). The books of a project's life cycle come
out as PDF or Word (ADR-248, ADR-249, ADR-278). SpecArch makes
the Word and PDF forms from the Markdown. So they never say anything that
the Markdown does not. A specification with gaps still gets every format,
with every gap shown where it is.

```sh
specarch document requirements --out docs spec                 # requirements.md
specarch document requirements --format docx --out docs spec   # requirements.docx
specarch document requirements --format md,pdf --out docs spec # .md and .pdf
specarch document requirements --format all --out docs spec    # .md, .docx and .pdf
specarch document books --out docs/books spec                  # the books as PDF
specarch document books --format docx --out docs/books spec    # the books as Word
specarch document books --book user-manual --out docs/books spec  # one book
specarch document requirements --format all --check --out docs spec
```

## Choosing the formats

| Target | Formats | Without `--format` |
|---|---|---|
| every Markdown document (`intent`, `techspec`, `requirements`, `testplan`, `traceability`, `brd`, ...) | `md`, `docx`, `pdf` | `md` |
| `books` | `pdf`, `docx` | `pdf` |
| `html`, `problems` | their own files only | `index.html`; `problems.txt` and `problems.sarif` |

`--format` takes one format, several separated by commas, or `all`, every
format the target writes. They are written in the order md, docx, pdf,
each as `<target>.<format>` in the target's folder. `--format` for
`html` or `problems`, or `md` for `books`, is a usage error (exit 2).

Without `--format`, the formats come from the target's entry under
`targets` in the implementation file, beside its output folder:

```yaml
targets:
  requirements:
    output: ../../docs
    formats: [md, pdf]
  books:
    output: ../../docs/books
    formats: [pdf, docx]
```

Without `--out` the folder comes from `output` there, as for every document.
The implementation files that name a folder or formats for one target must
agree. Without `formats`, SpecArch writes a document as Markdown and the
books as PDF. These cases are errors at that entry (`document_format`):

- a format that the target does not write
- `formats` on `html`, `problems` or a target that is not a document's

SpecArch still reads the file, and writes the formats of the list that the
target has. `specarch approve` compares every file of the formats that the
entry lists.

The module map that `techspec` writes over an estate file, `estate.md`, is
Markdown only. An estate has no implementation file, approval or release
records to give a book its front matter. Also, the map's rows link to each
module's `specarch.yaml`, which only the Markdown can follow. With
`--format docx` or `pdf`, SpecArch still writes `estate.md`. A warning
(`document_format`) at the estate file says so. It writes each module's
techspec in the formats asked.

## What each format holds

The Markdown is the source form. The Word and PDF forms of a document are
a book of that document alone, rendered from its Markdown:

1. **Front matter**: the document's title and the specification's title,
   version, date and status. Also its owners, the root file and meta-model
   it was made from, and what the book contains. Also the change history,
   one row per release record, newest first.
2. **Contents**: every heading to the third level, each a link, and last
   the Problems and gaps list.
3. **The document**, starting on a new page.
4. **Problems and gaps**: every mark of the book, grouped by document (the
   front matter's under Front matter). Each links to its mark, and each
   mark's label links back.

The three carry the same text, ids, links, tables and marks. The Word and
the PDF writer read one model of the Markdown (`internal/mdbook`). So their
anchors, their id links and the marks they list are the same.

| | md | pdf | docx |
|---|---|---|---|
| Front matter, contents, Problems and gaps list | no: the marks are at their entries, and `document problems` lists them | yes | yes |
| Page numbers in the contents | no pages | yes | added by Word when the reader updates the field (Update Field) |
| Problems and gaps list | | each entry gives its page | each number links to its mark |
| Headings | Markdown headings | tagged H1 to H6, bookmarks | Word's heading 1 to heading 6, so the navigation pane finds them |
| Fonts | | the Go fonts, embedded as subsets | Calibri, and Courier New for code, named, not embedded |
| Mermaid diagrams | the source, drawn by a Markdown viewer | drawn, each a tagged figure | the source, labelled |
| Same bytes for the same input | yes | yes | yes |

The `html` document draws every Mermaid diagram as the pdf does. It also has
each workflow as BPMN 2.0, in the tab Others.

## Diagrams in the pdf

The pdf draws every Mermaid diagram that the Markdown carries (ADR-250):

- the entity diagram
- each entity's states
- each operation's and command's sequence
- the pages
- each workflow
- the context
- the components of an implementation
- each deployment and its network

SpecArch lays them out itself from the Mermaid that the documents write. So
the pdf needs no browser and is the same bytes on every run:

- a flowchart or a state diagram as layers along its arrows, across or down,
  whichever shows it larger on the page. Each label sits beside its arrow, and a
  subgraph is a titled frame around its nodes;
- an entity diagram as a table per entity with its attributes, and a line
  per relation with its cardinality at each end as text: `1`, `0..1`,
  `1..*` or `0..*`;
- a sequence diagram as a box per participant with its lifeline, and the
  messages and notes in order down the page.

SpecArch scales down a diagram wider than the column or taller than a page
to fit. Its text stays text, so it zooms and a search finds it. Each is a
Figure of the tagged pdf with a description: the kind of diagram and what it
draws. The picture is SpecArch's own layout, not Mermaid's. It has the same
nodes, arrows and labels, placed differently.

The documents never write a Mermaid block that the pdf cannot read. If there
is one, the pdf prints its source under a label that names the line and why.

## The books

`specarch document books` writes eight books, in the order of the life
cycle. Each is made from the Markdown that the other document targets
write for the same specification:

| File | Book | Made from | Written |
|---|---|---|---|
| `business-requirements` | business requirements document | `brd` | always |
| `requirements-specification` | requirements specification | `requirements`, then `traceability` | always |
| `technical-specification` | technical specification | `techspec` | always |
| `test-document` | test document | `testplan`, then `testruns` and `traceability` | always |
| `installation-and-release` | installation and release | `deployment`, then `commissioning`, `handover` and `releases` | with a deployment stage, a commissioning stage, a deployment in an implementation file, or a release record |
| `operations-guide` | operations guide | `operations` | with monitors, jobs, processes, channels, dependencies, a backup, a restore, or a deployment in an implementation file |
| `user-manual` | user manual | `manual` | with a role that a person holds, or menus, flows, pages or commands |
| `project-records` | project records | `progress`, then `changes`, `communications`, `timeline`, `questions` and `comparison` | with a record beside the specification, a question, an element with an origin, or a source that lists its clauses |

The first four books are always written. Each of the others is written
when the specification holds data for one of its chapters at least. A book
with no data is not written, because an empty book says nothing. The
command then prints one note line on standard output for that book:

```
spec/specarch.yaml: note: document books does not write user-manual: <the reason, and the first part to write>
```

The note is not an error, and it does not change the exit code. The html page names
the same books, with the same reasons, in the tab Others. The command does
not delete the file of a book that an earlier run wrote.

The technical specification holds the `techspec` document only. Its front
matter has the table "Parts in other books". The table names the book that
holds the deployment guide and the book that holds the operations guide.
If that book is not written, the row says why. The installation and
release book leaves the handover document out when the specification has
no handover, and its front matter says so.

`--book <name>[,<name>...]` writes only the books that it names, such as
`--book user-manual,operations-guide`. A name that is not a book is a usage
error (exit 2), and the message lists the books. If no named book has
data, nothing is written and the exit code is 2.

Each is `.pdf`, or `.docx` with `--format docx`. The business requirements
document (`specarch document brd` writes it as `brd.md` too) follows the
business requirements specification of ISO/IEC/IEEE 29148. It holds these:

- the purpose
- the intent (problem, goals, out of scope, quality goals)
- the stakeholders
- the business needs with the goals each serves
- each requirement at business level (statement, priority, status, the needs
  it refines and the goals those serve)
- the constraints
- the assumptions
- the glossary

It leaves how a requirement is designed and verified to the requirements
specification. The test document's coverage matrix is the traceability
matrix. It shows each requirement with what verifies it, and the gaps, such
as a requirement that no test verifies.

The books have names of their own, so a folder holds `brd.pdf` (the brd
document) and `business-requirements.pdf` (the book) side by side.

## Dates and the same bytes

The date in the front matter is the approval's when the version is approved
(`specarch approve`). Otherwise it is the date of the release record of that
version (`records/releases/`). With neither, the front matter says that the
version is not dated, and marks that as a gap. SpecArch takes nothing from
the clock. It writes a docx's parts in a fixed order, each dated 1980-01-01,
with no revision or random ids. A pdf holds no creation date. So the same
specification writes the same bytes in every format, and `--check` and
`approve` compare each file byte for byte. The files are compressed with the
Go standard library's deflate, whose output can change with a Go release.
`--check` then reports the files once.

## Gaps and problems

A book marks what the Markdown documents mark, in a shaded box with a bar
on its left at the entry it concerns:

- **Problem**: an error or warning of the validator, a requirement no test
  verifies among them;
- **Open question** and **Draft**: an open question and the documents it
  holds up;
- **Open change request**: a change request open on the element;
- **Stakeholders unconfirmed**: the stakeholder list is not confirmed
  complete;
- **Gap**: what the front matter cannot fill, such as the date.

An invalid specification gets every format and every book, and the run
exits 1.

## Links

- Each heading is a bookmark and a link target.
- A link between the documents of one book goes to the heading it names.
- An element's id links to the heading that is that id, or else to the first
  table row that it starts. An id is a key of the specification that holds a
  digit or a hyphen, such as `REQ-12` or `NEED-3`. In a docx its bookmark
  takes its name, such as `id_REQ_12`.
- A link to a web address is a link. The book prints the target in brackets
  for a link to a file or heading outside it.

## Print and accessibility

- A4 pages with 20 mm margins; the header names the book and the
  specification's version, the footer the page and the number of pages.
- A table that crosses a page repeats its header row.
- The pdf is tagged. The structure tree holds the headings, paragraphs,
  lists, tables, links and the table of contents in reading order. The file
  names its language, and the header and footer are artifacts. Its text is
  real text with a Unicode map. The pdf writes a character that none of its
  fonts has as its code point, such as `[U+2318]`.
- The docx names its language in its styles and core properties. It writes a
  character that XML cannot hold as its code point the same way.

There is one layout per format, the one above: no theme or template
option.
