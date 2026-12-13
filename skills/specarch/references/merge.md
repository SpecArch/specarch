# specarch merge

```
specarch merge --out <out> [--vocabulary <vocabulary>]... [--dry-run] <trees>...
```

Merge the partial specifications the readers wrote into one.

Reads two or more partial specification trees and writes one
specification that holds every element of them. `specarch extract`
writes a tree, or a person writes it by hand from documents. The merge
follows `docs/from-sources.md`, section 3.2. It checks each tree on
its own first. It refuses a tree in these cases:

- the tree does not track origin;
- validate reports an error in it;
- it holds implementation files or records;
- it holds a test that is not read from a test script. A draft that
  specarch derive writes for that tree is allowed.

A test is such a draft when its name and values match the draft that
derive writes for the tree without its tests. The problem marks above
its entries do not count. The merge leaves the drafts out, since they
come from one tree alone. The derivation runs again into the merged
specification, as extract runs it (ADR-055).

A test read from a test script cites a source of its tree, as `extract
tests` writes it. The merge keeps such a test whole under
`tests/<name>/test.yaml`. When a test of an earlier tree has its name,
it gets `-2` and on after its name, and a line names each renamed
test. A question of its tree can block nothing but such tests. The
merge keeps that question as it is, with its pointers naming each test
by its name in the merged specification. It numbers it with the trees'
other questions (ADR-235). A line counts the tests kept.

Every question that the merge asks with options carries consequences:
what follows from each option, keyed by the option's text. They say
which side changes and what the specification writes. They say what
the documents and the code made from it follow. So the merged
specification does not trip the warning question_consequences. Whoever
puts the question explains every option from the same text (ADR-255).

- The same element in two trees becomes one element with the
  citations of both. The same element is an entry of a section by its
  name, or an operation by its path and method. A field is the same by
  its entity and name. The merge keeps a key that only one tree
  writes. It leaves out a key that the trees give different values,
  and a must question cites both and blocks it.
- The merge keeps a field's `type` instead, since nothing reads a
  field without one (ADR-122). Where the types differ only in whether
  null is allowed, it keeps their union. Else it keeps the first
  tree's type. It leaves out the other trees' keys that go with their
  types. These are a format, a width, a pattern, the values, a default
  or an example, the items and the properties. The question says what
  it kept and names each key that it left out. A line names the type
  kept.
- The merge joins a role's `permissions` grant by grant once every
  tree is in, on the permissions that the trees declare (ADR-127). A
  tree's list says nothing of a permission that the tree does not
  declare. So the merged list is the first tree's, then what each
  later tree adds, with every tree's citation. A line names the trees
  whose grants add up.
- One tree can grant a permission that another tree, which has the
  role, declares and does not grant. That is a disagreement. The merge
  leaves the list out. The must question names each such permission,
  with the trees that grant it and the trees that withhold it. It also
  blocks each permission that the lists name and that no merged role
  grants, itself or through a permission it implies. The merge
  compares a role that a printed tree and a parsed tree both give in
  the way described below instead.
- The merged specification always passes validate.
- The merge compares an entity's `required` field by field. A field
  that only one tree has keeps what that tree says. One tree can
  require a field and the other not. Then the merge leaves the field
  out of `required`, with a must question on that field that blocks
  the entity's `required`.
- At one position, one tree can refer to a named schema, entity or
  enum while another writes the shape in place. The merge settles this
  once every tree is in (ADR-117). It compares the named shape and the
  one written in place on what both say. That is the keys that say
  what a value is, `required` and `enum` as sets, the items, and each
  property both list. It follows a property that is a reference on one
  side. Where nothing that both say differs, it keeps the reference,
  and a line names the trees that refer and the trees that write.
  Where a key that both give differs, it leaves the key out, and the
  must question above names each difference. Where only the listed
  properties differ, it keeps the reference. A should question at the
  position then names the properties that each side lists and the
  other does not. The trees that refer answer a tree's question at
  that position. A question below it follows the reference to the
  named entry. Or it moves up to the position where the key is left
  out. An entity's field that the merge leaves out so also leaves the
  entity's `required` list.
- One tree can give a name to a schema and another tree to an entity
  or a view. Or one tree gives it to a view and another to an entity.
  The merge keeps the name in both entries, each as its trees give it
  (ADR-132). A schema, an entity and a view are one namespace, and the
  merge does not know whether the shape is the record. It asks one
  must question per such schema or view: is the name one element or
  two? One option makes it the entity or the view of its name, where
  what refers to the one refers to the other. Another option gives it
  another name. Its why names the trees that give the name each way.
  It cites both entries. It blocks the schema or the view, where the
  validator reports the error that the question holds while it is
  open. A line names the question.
- The merge writes out an entity's field that holds a schema in
  columns, as `specarch generate sql` writes it (ADR-077). It writes
  every part's column, and the check that an optional value is wholly
  absent or has its required parts. It compares them with the code
  side's fields. The field can match: every part's column is there
  with the type, width and nullability that its part gives it. Every
  check of the entity that names one of them is such a presence check.
  Every presence check that the field writes is there. Then the merge
  leaves out the columns, their place in `required` and those checks.
  The field is the code's too, and a line names them. A key that only
  the column gives goes into the part. The merge compares a part that
  refers to an enum or a schema on its nullability only.
- A tree's question on a column or a check that the merge reads back
  so goes out with a line. So does a question on a JSON column that it
  reads as a schema. The merge joins nothing when only some parts have
  a column, or when a column differs from its part. The same holds
  when another check names one, or a presence check is missing. The
  same holds when the field is held as json and has columns. Then a
  must question at the field names each difference. A field that one
  tree gives as a schema and another as an object is that schema with
  storage json.
- Sometimes no tree has a field that holds a schema. An entity's
  code-side fields can then be every part's column of a schema under
  one prefix. Then a should question at those fields asks whether they
  are one value, a field named after the prefix, or fields of their
  own.
- An element is stated when a tree states it. It is inferred only
  when every tree that has it infers it.
- A tree whose sources are all code is on the code side. Any other
  tree is on the documents side. Where the merge has both sides, it
  compares an element of a design section that only one side has with
  the other side. It does so when that side has elements in the same
  section, or, for a field, the same entity. When only the code has
  it, the merge writes it as inferred, with a why that starts
  "Undocumented, from code." and names where. A question asks the
  owner to confirm it. A field holds no origin of its own, so the
  merge writes it as the code has it, and only the question says so.
  When only the documents have it, the merge writes it as they state
  it. A question in `implementation/questions.yaml` then blocks
  `implementation`. It starts "Not built yet." and cites the documents
  and the code that was read. Either question is must when the element
  concerns security, or when a source it cites is marked
  `givenOutside`. A role, a permission, an operation, or an entity or
  field that is personal or a credential concerns security. Otherwise
  the question is should.
- A requirement of the documents side can have a statement that
  gives one number of days, such as "The loan period is 21 days.". The
  merge compares it with the check constraints of the code side that
  move a date by exactly one number of whole days (ADR-048). Exactly
  one such check can have every word of the statement's subject in its
  name. The subject is the words before is, are, shall, must, will or
  should, without the, a, an, of, each and every. Then the check
  satisfies the requirement. The words, the number words and the units
  of whole days, such as days and weeks, come from a vocabulary. It is
  the vocabulary of the language of the source that the requirement
  cites first (`docs/vocabularies.md`). The language is English when
  the source names none. The vocabulary is the one that SpecArch ships
  for it, or the one given with `--vocabulary`. For a language with
  none, the merge says so once and does not compare its requirements.
  When the numbers differ, it leaves the requirement's statement out,
  and one must question cites both and blocks it. The check keeps the
  expression that the code runs. No match, or more than one, changes
  nothing.
- A code source says how its reader read it (ADR-075). `reading:
  printed` is for a list that the running system printed, such as a
  route table or the document that dxlib emits. `reading: parsed` is
  for source that a parser read. A tree whose code sources all say the
  same reading has that reading.
- A printed tree and a parsed tree can both have operations. An
  operation that only the parsed tree declares keeps what it states. A
  must question that starts "Declared, not registered:" cites the line
  that declares it and names the printed trees. The running system
  does not list it: the code is never reached, or only under a
  setting, or the printer misses it. An operation that only the
  printed trees have keeps its citations. A could question that starts
  "Registered by code the reader does not follow:" cites them.
- The merge compares entities and roles the same way where a printed
  tree and a parsed tree both have them. An entity that only the
  source declares gets a must question that starts "Declared, not in
  the database:". One that only the catalogue holds gets a could
  question that starts "In the database, declared nowhere the reader
  follows:". A role that only a seed grants gets a must question that
  starts "Seeded, not granted:". One that only the permission table
  holds gets a could question that starts "Granted, seeded nowhere the
  reader follows:". A role that both give grants what the printed
  trees grant, since that is what the check reads. It has every tree's
  citation, and the merge asks no disagreement on its list. A grant
  that only a seed makes gets a must question that starts "Seeded, not
  granted:". It blocks the role's permissions and the permission. A
  grant that only the table holds gets a could question that starts
  "Granted, seeded nowhere the reader follows:".
- A tree whose roles grant permissions says how its roles go on the
  wire. It has info.roleNames when its reader found them in upper
  snake case. It has no info.roleNames when its reader found them as
  named. Two such trees can say different things. Then the merge
  leaves info.roleNames out and asks one must question that blocks
  roles. The question names each way and the trees that say it
  (ADR-112). A tree with no role that grants a permission says nothing
  of it. The merge takes info.wireNames from the tree that names it,
  as before. A tree whose reader saw no wire leaves it out, and it
  does not say that the names go as written.
- A check can let every request through while a setting is empty.
  Every reader asks about it in the same words: "The check <check>
  runs only when the setting <setting> is present." For a boolean
  setting it ends "is true.". A printed tree and a parsed tree can
  both ask about one check, by its name. Then the merge asks it once
  with every tree's citation, and it names both settings when they
  differ. A question that only the parsed tree asks, where a printed
  tree holds roles, is a must question. It adds that the permission
  table does not declare the gate. A question that only the printed
  tree asks, where a parsed tree holds operations, keeps its question.
  The merge adds a could question that starts "Declared, not found:",
  since the check's code is outside the middlewares that the parser
  reads.
- Every reader asks in the same words about a check skipped for one
  kind of caller: "The check <check> is skipped for every <kind>:"
  (ADR-114). The merge asks it once per check and kind, with every
  tree's citation. It blocks the permission of every operation that
  any tree says the check guards. It never leaves the question out as
  answered. A tree that gives an operation's permission does not say
  whether that kind of caller is meant to reach it.
- A parsed tree's must question can block one of its own operations,
  entities or roles and nothing else. It asks whether the running
  system registers, holds or grants that element. A printed tree that
  gives the element answers it. The merge leaves it out, with a line
  that names that tree. Printed trees can have elements of that
  section but not this one. Then the merge also leaves it out, and the
  question of the item above asks it with what they printed.
- Sources of the same key are one source when they are the same in
  everything but their clauses and their reading. Their clauses are
  joined. The merged source keeps a reading that every tree gives it.
  It says none when one tree read it printed and another parsed. Code
  sources that differ only in their edition are one repository read at
  different commits. The merged edition is the newest of them, and
  each other edition is an ancestor of it. Every path that a tree read
  must be unchanged from the commit it was read at up to the merged
  edition. The merge refuses sources of the same key that differ
  otherwise.
- Both sides can have operations. Then a documents-side source whose
  operations' paths the code side has none of is reported as a
  placeholder, with the number of its paths. An example is an OpenAPI
  file left from a template. The merge compares its operations as any
  other (ADR-049).
- Another tree can give every blocked key of a tree's question. Then
  the merge leaves the question out, since that tree answers it, and
  the element cites both. It keeps a question that blocks a stage, an
  element or a key that no tree gives (ADR-049). The asking tree can
  write an element only by name, as an empty mapping. Such an element
  is one that it does not give. So a tree that gives it with content
  answers the question (ADR-057). An example is a field that a page
  shows and whose type the database gives.
- A code reader asks a question at a fallback handler or a catch-all
  route; every block of that question is the section `gateways`. The
  merge leaves it out as answered when another tree declares a gateway
  for it. The tree that `specarch extract gateway` writes from a
  gateway table does so. That tree says what the handler forwards and
  by which claim. The line names the trees and the gateway (ADR-142,
  ADR-143).
- Each gateway answers one such question over the whole merge, never
  one of its own tree. One gateway table describes one gateway in
  front of one tree. First come the questions at a fallback handler in
  every tree. Then come those at a catch-all route, in every tree;
  such a route can also be a file server. Each pass goes over the
  trees in the order given, and in each tree in the order it asks
  them. So a catch-all question never takes a gateway from another
  tree's fallback question. A question with no gateway left for it
  stays open, with a line that says so. No gateway that has nothing to
  do with it answers it.
- One tree can write a map open, `additionalProperties: true`, with
  a question of that tree that blocks that key. Another tree can write
  the map with a value type. Then the merge takes the value type with
  no disagreement, in whichever order the trees come. The open map is
  unknown, not a claim. The merge leaves out the asking tree's
  question as answered, with a line that names the trees that give the
  type. A tree that writes the map open and asks nothing says that its
  values may be anything. Two value types are two claims. Either one
  is a disagreement, as `false` against `true` or a type is (ADR-126).
- A tree's question can name, under `names`, the operation that a
  key it blocks refers to. Examples are a workflow's trigger, a step's
  operation, and a page's source or submit. When another tree declares
  an operation of that name, the merge leaves the question out as
  joined. It writes the name at the key, where the design schema puts
  it. The line names the trees that declare it. A name that no tree
  declares keeps its question.
- A question kept before can block every blocked key of a tree's
  question, with the same priority. Then the merge leaves the later
  question out, since both ask the same thing (ADR-050). An example is
  a permission's description that the router and the permissions
  reader each ask for. The merge never leaves a could question out so.
  A could question holds nothing, and two at one entry are two things
  that a reader could not hold there.
- Where the code side has operations, the merge reports a permission
  that a role grants and no operation, command or page checks
  (ADR-050). The report names the roles that grant it. A grant that
  nothing checks is left from code that was removed. Or it guards
  something that the routes do not show.
- The merge numbers the questions of the trees again, Q-1 upward, in
  the order that the trees come. The merge's own questions follow.
  Every element keeps the file that its first tree wrote it in.
- The same trees in the same order give byte-identical output.

## Arguments

- `<trees>` (required; one or more): The partial specification trees to merge, each a folder holding specarch.yaml, in the order their questions are numbered.

## Options

- `--out <out>` (required): The folder the merged specification is written into; it becomes the specification's root folder.
- `--vocabulary <vocabulary>` (given once per value): A vocabulary file (docs/vocabularies.md) for a language that SpecArch ships none for. The merge uses it to compare the requirements of the sources in that language with the code's checks. Repeat it, one per language.
- `--dry-run`: Merge and write nothing; print each file of --out it would write, the derived tests and the problem marks included, as would write <path>.

## Reads

- `{trees}`: The partial specification trees.

## Writes

- `{out}/`: The merged specification. A `# specarch-problem:` line above its entry marks each problem that validate finds in it and each open question, as document problems marks a fragment (ADR-066). The marks of the trees read do not carry over.

## Standard output

One line per tree naming its title, its side, its reading where it
has one, and what it holds; one line per
source joined from several trees, naming the edition taken; one line
per role whose grants several trees add up, naming the trees; one line
counting the elements written and those found in more than one
tree; one line per position where a reference and a shape written
in place meet, saying whether the reference is kept or the key left
out; one line per source whose language has no vocabulary, saying
its requirements' days are not compared; one line per field read back from its columns, and one per
question that what was read back answers; one line per requirement joined to a check that gives the
same number of days; one line per question of a tree that another
tree answers or a question kept before it asks, and per parsed
tree's question on whether the running system registers an
operation, holds a table or grants a role that a printed tree
answers or the merge asks again; one line per gate question joined
or asked again, and per question on a bypassed check joined; one
line per
question whose name is joined to the operation another tree
declares; one line per
placeholder source; one line per permission granted and checked by
nothing; one line per
question the merge asked, naming what it blocks and why; and the
lines of the derivation, as extract prints them.

## Standard error

A usage message on a usage error, and the reason a tree could not be merged.

## Exit status

- 0: the merged specification was written.
- 1: merge could not merge a tree. It does not track origin, or validate reports an error in it. Or it holds implementation files, records or a test that is not the draft that derive writes for it. Or it declares a source that another tree declares differently. Or the paths of a source changed after the commit a tree read them at. Or a vocabulary is not one this build reads. Then: Read the reason on standard error and settle the tree it names, running specarch validate on it, then run it again.
- 2: usage error, fewer than two trees, two vocabularies of one language, or a folder or file that could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
