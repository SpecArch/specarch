# specarch extract

```
specarch extract <source> --out <out> [--implementation <implementation>] [--facts <facts>] [--routes <routes>] [--language <language>] [--vocabulary <vocabulary>] [--given-outside] [--entity <entity>] [--template <template>] [--instructions <instructions>] [--implementation-out <implementation-out>] [--table] [--source-key <source-key>] [--dry-run] <paths>...
```

Write a specification from existing code or documents.

Reads one surface of an existing system and writes the as-built
specification of it into a folder. It follows the method in
`docs/extraction.md`. The source names the surface. The result is a
partial specification tree. The next steps merge it with the trees of
the other surfaces (`specarch merge`), check it by regenerating and
comparing, and review it by hand. The readers are built one at a time,
in the steps of docs/extraction.md, Building extract. A source that
this build does not read gets status 2. Every source that a tree
declares lists as clauses what the tree cites of it. A clause that
only a question cites, such as a file that the reader set aside, has a
title that says it was set aside. So the outline that the validator
and `specarch gaps` check against is complete.

The sources this build reads:

- `outline`: the files under the paths, each a clause of one code
  source, and no elements. It records a surface that no reader reads
  yet. An example is workflow definitions in a format of a project's
  own, before its printer of the workflow table exists. So `specarch
  gaps` lists every file as producing nothing, and it loses no file.

- `database`: a PostgreSQL catalogue dump.
  `tools/catalogue/dump-catalogue.sh` writes it with the query
  `tools/catalogue/catalogue.sql`, against a database with every
  migration applied. Each table becomes an entity of the same name in
  PascalCase. The schema of the table becomes the namespace of the
  entity, and the schema `public` gives none (ADR-265). A schema whose
  name is not in snake_case cannot be a namespace. One must question
  for each such schema asks for the name, and it blocks the namespace
  of each of its entities. `specarch generate sql` accepts the output
  for `public` and for each schema in snake_case. For another schema
  name it stops with exit status 1. A person must first write the
  namespace at the entity and remove the schema from the mapping.
  Each column becomes a field in camelCase.
  The field has its type, nullability and default, and the primary
  key. Foreign keys become relations, and the unique and check
  constraints stay. A check
  that the expression subset can say is written as its expression. A
  json or jsonb column is a field of type object. A should question at
  the field asks which schema it holds, since the catalogue does not
  say its shape (ADR-077). A default that the database computes can be
  written as generatedDefault. This holds where the catalogue's
  expression is the one that the type-rendering idiom names for
  PostgreSQL, on a field of the format it fits. Any other expression
  is a could question. A plain index is a btree of plain columns with
  nothing else, and it is physical design. The catalogue prints some
  names in double quotes, such as `"Sales".orders`. The reader takes
  such a name without the quotes. With
  `--implementation-out`, the reader writes it under the entity's
  mapping in an implementation fragment, which holds every table's
  mapping (ADR-121). Without it, and for any other index, it is a
  could question. An index of a column that the reader left out is one
  too. So is an index that the mapping must name, when its name is not
  in snake_case. The question gives the reason. For an index that is
  not plain, the reason names each thing that the index has:

  - a method other than btree
  - an expression
  - a collation
  - an operator class
  - an order
  - included columns
  - `NULLS NOT DISTINCT`
  - a storage parameter
  - a condition

  When the reader cannot read the definition of the index, the reason
  says so.

  The mapping also holds the name of the table. Without the mapping,
  `specarch generate sql` makes the name from the entity, such as
  `desk.desk_loans` for the table `desk.loans`. So a run without
  `--implementation-out` asks one should question at the entities
  whose tables get another name. For each of these tables, it gives
  the name in the source and the name that the table would get. It
  also gives the option to use. `specarch generate sql` stops with
  exit status 1 while the question is open. With `--unapproved` it
  writes a draft with the other names, and the draft names the
  question. A run with the option does not ask it. A person who writes
  the mappings by hand also answers the question with a decision
  record.
  Without a mapping, the draft also has a table with no schema when
  its schema cannot be a namespace. The must question about the
  namespace then says so.

  A partition reads as the table that it is a partition of. The reader
  follows partitionOf to the table that is no partition. The partition
  gets no entity, and the table's entity cites it. One could question
  at the entity lists the partitions with their bounds, since the
  meta-model cannot hold partitioning, which is physical design
  (ADR-128). The reader reads once, at the table, what a partition
  takes from its table: its inherited constraints and indexes. A
  constraint or an index that a partition has of its own is a could
  question that cites the partition's entry. So is a column of the
  partition that differs from the table's. A foreign key that
  references a partition is a relation to its table, with a could
  question that says so. An index of a partitioned table is a plain
  index like any other; the catalogue prints it with `ON ONLY`.

- `router`: a route table. `tools/routes/dump-routes.sh` writes it
  around the project's own route printer. The printer builds the
  router as the server does, and it prints every route that it
  registered. It prints the route's method and its path, with each
  parameter written `{name}`. It prints the one permission that the
  route checks, or null, and its handler. Each route becomes an
  operation under its path, named after its handler, with the path's
  parameters and the permission it checks. A handler can serve a GET
  on a path and a POST on that path with one literal segment added.
  That handler serves a list two ways (ADR-121). So the two operations
  take its name, and the POST's name has Post added. Each operation
  cites both routes. One must question asks what the two do, and no
  could question asks about their names. Every permission that a route
  checks is declared, and a must question asks which role grants it. A
  route that checks no permission is a must question, and the reader
  never writes it as public.

- `documents`: one document, as one document source under
  `--source-key`. The default key is the file's name in kebab-case,
  without its extension. The reader that its extension names reads it
  (ADR-212). The readers are Markdown (`.md`, `.markdown`), PDF
  (`.pdf`), Word (`.docx`), PowerPoint (`.pptx`), Excel (`.xlsx`) and
  an email message (`.eml`). They use no conversion, no other program
  and no network. Every reader gives the clauses, paragraphs and
  tables that the rules below read.

  In Markdown, every ATX heading is a clause. So is every paragraph
  that starts with a section number such as `3.1`. The number is the
  clause's name and the heading its title. A heading with clauses
  under it is listed only when it holds text of its own.

  A sentence can make a commitment. It uses shall, must, will or
  should, or a number followed by what it counts. Or it gives a time
  of day, once or twice, or within, before, after, until or no later
  than. Such a sentence becomes a stated requirement that cites its
  clause. Its number follows the order read, under the source key in
  capitals. It is must, or should for should, and accepted, and its
  kind is a must question. A commitment whose subject is only it,
  they, this or the like is a must question, never a guess.

  A table can have Field as its first column, and Type, Required,
  Sensitivity, Description or Values as its others. It gives the
  fields of an entity named after its section's heading in PascalCase.
  Each field is in camelCase. Its type is set when it is text, string,
  date, date-time, timestamp, boolean, yes/no, email or integer
  (int32). A decimal is a string, with a must question for its
  precision and scale. The allowed values of a Values cell become its
  enum. The sensitivity comes from its column. Or it comes from the
  one sentence that names the field and calls it personal or a
  credential. The primary key is a must question. A sensitivity that
  the document does not give is a should question. A field of any
  other type prints a line. So does any other table; the `tables`
  source reads a register. So does fenced code. The reader skips a
  leading column headed with the row-number word (`#` or `No.`) in
  every table.

  The words named here are the English vocabulary's
  (`docs/vocabularies.md`). `--language` names a language that
  SpecArch ships a vocabulary for, and `--vocabulary` names a
  project's file. The reader then reads by its words and writes
  `language` on the source. With neither, it reads English and writes
  no `language`. `--given-outside` writes `givenOutside: true` on the
  source. The edition is the commit that last changed the file.

  In Word, a heading is a paragraph that its style or its own setting
  gives an outline level. Its number is as the document's numbering
  counts it, so the clause is 2.1 or Annex A as the reader sees it. A
  numbered paragraph whose number is a section number such as 2.1.3 is
  a clause. The Title style, or else the package's title, is the
  source's title. A picture, tracked changes and a footnote each print
  a line that names the paragraph. The reader does not read a text
  box's own text, and it prints a line for it. It reads the
  paragraph's text around it.

  In a PDF, a line set larger than the body text is a heading. So is a
  line in bold that starts with a section number. The text before the
  first heading is in the clause of its page (page 1). A line on three
  pages or more is a running header, and a page with no text is a
  scanned page. Each prints a line. The reader reads a table that a
  tagged PDF's structure tree marks as its rows and cells. It reads
  any other table as its lines.

  In PowerPoint, each slide is the clause slide 3, with its title as
  the clause's title. Its notes are slide 3 notes. A picture or a
  chart prints a line.

  In Excel, each sheet is a heading. Each rectangle of touching cells
  of two rows and two columns or more is a table in the clause of its
  range (`Register!A1:D3`). Its first row is the header. Each cell of
  text is a paragraph in the clause of its cell (`Register!B2`),
  listed only when cited. A chart sheet prints a line.

  In an email message, a line names From, To, Date and Subject and the
  source's description. The plain body, or else the HTML body, is the
  clause body. Every attachment is a clause of its name. An attachment
  can be in one of these formats, by its name's extension or else its
  media type. The reader reads it, with its clauses after its name
  (`lending-rules.docx: 2.1.1`), three messages deep at most. A
  forwarded message with no file name takes its subject as its name
  (`message "Loan limits": body`). A second attachment of the same
  name gets a number (`message "Loan limits" 2`). Quoted lines, the
  signature and any other attachment each print a line. Every line
  names its place and is a could question.

- `tables`: one or more data files, each a register (ADR-215). A
  file is CSV (`.csv`), TSV (`.tsv`, `.tab`) or Excel (`.xlsx`,
  through the workbook reader of `documents`). A register is a header
  row and a record per row, as a records repository keeps one. Each
  file is a document source under its key: its name in kebab-case
  without the extension. `--source-key` names a single file's key. The
  tree cites the file as a spreadsheet program shows it. Its table's
  range and each column that a question cites are clauses (`A1:F13`,
  `C1:C13`; in a workbook `Loans!A1:F13`). A cell is `C17` or
  `Loans!C17`.

  A worksheet's table is its first rectangle of touching cells, and
  its first row is the header. A worksheet whose first cell is the
  vocabulary's Field word is a table of fields: the instructions.
  Every other worksheet with a table is a register. A chart sheet, a
  sheet with no cell, a hidden sheet and the cells outside a sheet's
  table each print a line. The sheet names a register in PascalCase;
  for a CSV or TSV file, the file's name does. `--entity` names the
  one register that every file given belongs to. A template's sheet
  names it when no `--entity` is given. The files of one register, one
  per period or per source, give one entity. It has the union of their
  columns and cites each file's table.

  A column is a field named by its header in camelCase, with the
  header as written as its title. The reader infers its type from
  every value of every file. The entity's `why` says the type column
  by column. Whole numbers are `integer` of format `int32` when every
  value fits, else a string of format `int64`. Numbers with a decimal
  point, alone or with whole numbers, are a string of format
  `decimal`. It has the precision and scale of the widest value.
  `YYYY-MM-DD` is a date and an ISO 8601 date-time is a date-time. A
  workbook cell under a date format is the same. `true` and `false` in
  any case are `boolean`, and so are a workbook's boolean cells. A
  value with one @ and a dot after it is `email`. One in the form of a
  UUID is `uuid`. A text column can have at most ten distinct values,
  fewer than half as many as its values. Then it is an `enum` of them,
  sorted, with a should question that asks whether the list is closed.
  Any other column is a string. A number with a leading zero is text,
  a code.

  Some columns are a string with a must question at their `type`,
  since nothing reads a field without a type (ADR-122). One is a
  column whose values do not all read as one kind (mixed). Another is
  a column whose dates read as day-month or as month-day. The last is
  a column with no value. The question cites the cells of the rarer
  kinds, five at most. A column with no blank in any file is required.
  Some files can fill a column that others leave blank. Then it stays
  out of `required`, with a should question that names them. Some
  files can lack a column. The reader keeps it, with a must question
  that names the files that have it and those that lack it. A value of
  an inferred enum that only some files hold stays in the enum, with a
  should question. The primary key is a must question. It lists the
  candidates: the required columns whose values are all distinct
  across the files.

  A header can be empty, or give a name that another column of the
  table has. Then the reader leaves its column out, with a must
  question. A row with more values than the header has columns is a
  must question at the entity. The reader reads a shorter row with
  blanks.

  With `--template` or `--instructions`, the fields are stated. A
  template is a file that holds the header row alone, or a workbook
  with that sheet and the instructions sheet beside it. Instructions
  are a table of fields: Field, Type, Required, Sensitivity,
  Description and Values. A `|`, `;`, `,` or a line break separates
  the allowed values. Each row names a column by its header. The
  fields cite the template and the instructions. Each has the
  description, the sensitivity, whether it is required and the allowed
  values that the instructions give. Each has the type that their word
  gives. The words are `text`, `date`, `date-time`, `boolean`,
  `email`, `uuid` and `integer`, which is `int32`. `64-bit integer` is
  a string of format `int64`. `decimal` takes its precision and scale
  from the values, else a must question. The reader infers a type that
  the instructions do not give, as above.

  The allowed values are values of the field's type: `1`, not `"1"`,
  under `integer`, and `true` under `boolean`. A value that does not
  read as the type leaves the `enum` out, with a must question at it.
  Then the reader checks the filled files against them. Each of these
  is a must question that cites the cells, five at most. A column that
  the template lacks is one. A template or instructions column that
  the file lacks is another. So are a blank in a required column, a
  value outside the allowed values, and a value that does not read as
  the stated type. A template and instructions apply to one register.
  So a run of several registers takes neither.

  The reader reads a CSV or TSV file as RFC 4180 writes it. The file
  is in UTF-8, with or without a byte order mark, with LF or CRLF line
  ends. The reader detects the delimiter. It is a tab for `.tsv` and
  `.tab`. Else it is one of comma, semicolon, tab and bar. It is the
  one that the most records hold as many times as the header record,
  outside quotes. Then it is the most frequent one. A line names the
  dialect read. An empty line is no record and holds no cell, but it
  counts as a row. So every cell is cited as a spreadsheet program
  shows the file. A quoted field that holds line breaks is one cell of
  one row.

  The reader refuses these: a file that is not UTF-8, and one with
  lone CR line ends. It refuses two delimiters that fit equally, and a
  quote not closed. It refuses a workbook that does not parse, and a
  CSV or TSV file whose header row holds no cell with a value. A
  worksheet whose table's first row holds none prints a line, and the
  reader does not read it. A table of fields found in a data workbook
  counts as the instructions, as if given with `--instructions`. The
  reader refuses two such tables, two register sheets in a template,
  and a template or instructions with no such table. The edition is
  the newest commit that last changed the files, which must be in one
  repository. `--language` and `--vocabulary` name the words as for
  documents.

- `openapi`: one OpenAPI 3.0 or 3.1 document, in YAML or JSON, as
  one document source under `--source-key`. The default key is as for
  documents. Its clauses are the JSON pointers of its operations and
  component schemas. Each operation under get, post, put, patch or
  delete becomes an operation under its path, citing its pointer. It
  keeps its operationId, summary, description, parameters, request
  body and responses. A path's own parameters stay on the path.

  The reader writes a schema in the field subset. OpenAPI 3.0's
  `nullable` becomes a type that allows null, and its `example`
  becomes an `examples` list. Its boolean `exclusiveMinimum` and
  `exclusiveMaximum` take the number form. A schema with properties
  and no type is an object, and one with items is an array, as JSON
  Schema reads those keywords. The reader keeps additionalProperties
  on an object (ADR-125). A schema of the values becomes a field, and
  `{}` becomes true. Values with no field that the meta-model holds
  become true, with a line.

  Take a component schema of type object with at least one property
  that the meta-model can hold. It becomes an entity when an
  operation's 201 response answers it. It also becomes an entity when
  a path with a parameter answers it as it is. Its primary key is a must question, and
  a reference to it is a reference to the entity. Any other such
  schema becomes a schema under `schemas`, with no question about a
  key (ADR-063, ADR-077). A reference to it is a reference to the
  schema, inside an entity too. There it has storage json, and a line
  where the design would refuse it in columns. A schema of type string
  with an enum of snake_case values becomes an enum. The reader writes
  in place a reference to any other component schema. It also writes
  in place a map: an object that names no properties and allows other
  members. A field holds a map, and an entity or a schema does not.

  In some documents the property names are snake_case: one has an
  underscore, and none has a capital. Such a document gives
  info.wireNames snake_case. The reader writes each property by its
  camelCase name and prints one line.

  What the meta-model cannot hold prints a line, and the reader leaves
  it out:

  - the methods head, options and trace;
  - a cookie parameter, or one given by content;
  - a response code range, and response headers and links;
  - callbacks, servers, tags and external documents;
  - a reference outside the document;
  - allOf, oneOf, anyOf, not and discriminator;
  - additionalProperties on an entity or a schema, and on a type
    that is not an object;
  - a property name that is snake_case in a document whose other
    names are camelCase. So is one that would not go back on the wire
    unchanged under info.wireNames;
  - an operationId that is not camelCase. The reader then names the
    operation by its method and path.

  Every operation outside dxlib's dialect has its permission as a must
  question that names the security the document gives. A security
  scheme is not a permission. An integer or number with no width is
  also a must question. So is a missing summary or a missing responses
  key.

  The reader reads an operation that carries `x-dxlib-endpoint-type`
  in dxlib's dialect (ADR-076). Its `x-dxlib-privileges` can list one
  name. When that name is lower-case words joined by dots and not
  `public`, it is the permission. The reader declares every such
  permission, citing the first operation that checks it. Its
  description and the role that grants it are must questions.

  A name can be in dxlib_module's form: words in capitals and digits
  joined by underscores, in segments joined by dots (`ORDER.CREATE`,
  `GLOBAL.SET_MAINTENANCE_MODE`, `EVERYTHING`). The fixed rule of
  ADR-076 maps it: the name in lower case, with every underscore a
  dot. The reader declares that permission as inferred, with the rule
  as its why, citing the operation.

  These are each a must question on the operation's permission, and
  the reader never writes the permission as public:

  - no name, or more than one name;
  - a name of another form;
  - a name that the rule makes into no permission name;
  - two names that give one permission;
  - `public`;
  - a value that is not a list of names.

  A name listed twice counts once. The question on an
  operation with no privilege names its middlewares when
  `x-dxlib-middlewares` lists them.

  `x-dxlib-middlewares` lists functions by the names that the Go
  runtime gives them. These are the operation's middlewares in order,
  each by its function's name in kebab-case (ADR-131). The operation
  has none when the key is absent, since dxlib leaves it out for an
  empty chain. The reader declares each one under middlewares, citing
  the first operation that runs it. One must question asks what each
  one checks or does. The Go reader's tree answers it in the merge. A
  closure is a must question on the operation's middlewares; the
  runtime names a closure after the function that makes it. So is a
  value that is not a list. An operation without
  `x-dxlib-endpoint-type` is a must question on its middlewares, in a
  document whose dxlib operations run middlewares.

  A document in which every operation is in dxlib's dialect is what
  the running service printed (ADR-076). So its source is a code
  source with `reading: printed`. Its clauses are the operations' and
  component schemas' pointers, as for any document. The security that
  such an operation is given prints a line, since it is not its
  permission. Its other `x-dxlib-` keys print a line as any extension
  does. So does `x-dxlib-privileges` on an operation without
  `x-dxlib-endpoint-type`. The edition is the commit that last changed
  the file.

- `permissions`: a permission table.
  `tools/permissions/dump-permissions.sh` writes it around the
  project's own permission printer. The printer reads the grants where
  the running check reads them. An example is the tables that the seed
  scripts fill, and not a policy file that the check never loads. It
  prints every role and permission that it grants. It prints every
  check that runs only when a setting is present, by the check's name
  and the setting's. Each role becomes a role that grants its
  permissions in the order of their names, citing the permission
  table. The reader declares every permission granted.

  The rule of ADR-076 maps a privilege in dxlib_module's capitals to a
  permission, as extract openapi maps it. The reader declares the
  permission as inferred. A grant of EVERYTHING, which the reader
  never expands, is a must question that blocks the role's
  permissions. So are a name that the rule does not map, and two names
  that give one permission. The reader writes the role with the grants
  that it can read.

  A table can name no role in kebab-case and at least one in upper
  snake case. Then it writes its roles on the wire as info.roleNames
  upper_snake says (ADR-099). The tree says so, and the reader reads
  each such role by its kebab-case name, citing the table's own. Some
  roles print a line that says why, and the reader leaves them out.
  One is a role whose name is not kebab-case and that the rule does
  not read. That is an upper snake name beside kebab-case ones, or one
  that would not go back on the wire unchanged. Another is a grant of
  public, which is open to everyone and which no role grants. The
  reader also leaves out a role left with nothing to grant or ask
  about.

  Each check that runs only when a setting is present prints a line.
  It is a must question that blocks the roles and cites the table.
  While the setting is empty, the check lets every request through and
  nothing says so. Extract go asks it in the same words, so that merge
  joins the two.

  A gate can name `bypassedFor` in place of the setting (ADR-114).
  That is the kind of caller that the check lets through, whatever its
  roles grant. An example is a check that returns early for a
  machine-to-machine token. The one kind is client: a caller on its
  own account, not a person's. Each such check prints a line. It is
  one must question that asks whether every client is meant to reach
  each operation that the check guards. A check skipped for a kind of
  caller fails open for that kind. The question cites the table's
  gate. With `--routes`, it blocks the permission of each operation
  that the check guards. These are every route that names a permission
  other than public, and every route where the check reads rules. A
  line counts them. Without `--routes`, it blocks the roles. The
  reader refuses a gate with no check, and a gate with both a setting
  and a kind of caller, or with neither. It also refuses a gate with a
  kind other than client. The refusal names the gate.

  A check can read a policy of path patterns, and not named grants.
  The printer prints such a check as the table's rules (ADR-100). Each
  rule is a role, a pattern, the methods and the path matcher that
  reads the pattern. The methods are a list, or `*` for every one. The
  matcher is `colon`, where a segment `:name` is one segment, or
  `brace`, where a segment `{name}` is. In both, `*` as the last
  segment is the rest of the path.

  The rules give one inferred permission per distinct pair of pattern
  and method. The fixed rule names it: the words of the pattern's
  literal segments in lower case, joined by dots. Then comes `all` for
  every method, or the method in lower case (`/v1/*` with `*` is
  `v1.all`). Pairs that would share a name also take the words of
  their parameters. A pair whose name still meets another's prints a
  line, and the reader leaves it out. So does a pair with a word that
  does not start with a letter. The reader also leaves out a rule
  whose pattern has `*` other than as its last segment. A permission
  implies each one that its pattern and methods cover, with none
  between them. Each role gets the permissions of its rows. A could
  question offers to rename the inferred names.

  A rule can name `through`, the one client that its row holds
  through, as a grant can (ADR-170). The reader writes the role's
  permission under its through and declares the client. The questions
  are the same as a grant's through gives. The reader refuses a
  through that is not kebab-case, and it names the rule.

  Given the route table too, with `--routes`, the reader reads the
  routes as extract router reads them. It writes them in the same
  tree, under one code source read at the later of the two tables'
  commits. Each route that checks no permission takes the matching
  permission that every other matching one implies. A route that two
  permissions reach, with neither implying the other, is a must
  question on its permission. So is a route that no rule reaches. A
  permission that no route reaches prints a line and is a could
  question.

- `pages`: one folder that is a file-system router's root. The
  reader reads it from its tracked files with no parser (ADR-057,
  ADR-084). The folder's name tells the router. `server` is Nuxt's
  server (Nitro). `pages` is the Pages Router of Next.js or the pages
  of Nuxt. The nearest tracked `package.json` at or above the folder
  that holds it tells which: it names `next` or `nuxt` among its
  dependencies. Any other name, such as `app`, is the App Router of
  Next.js. That package can name neither or both, or there can be
  none. Then the reader reads a `pages` folder with `.vue` files as
  Nuxt's, and any other as Next.js's. A must question that cites the
  package asks which it is. A line names the router and why.

  In every router, a page takes its name from its route in kebab-case.
  A parameter is `by-` and its name, and the root's own page is
  `root`. The page cites its file.

  In the App Router, every folder that holds a page file is one page.
  The page files are `page.tsx`, `page.ts`, `page.jsx` and `page.js`.
  Its route is the folders from the root down. A folder named in
  parentheses is a route group and adds nothing to the route. A folder
  named `[name]` is the route parameter `{name}`. The reader refuses
  two folders that give one route, as the router refuses them. What
  the meta-model cannot hold prints a line, and the reader leaves it
  out. That is a catch-all segment `[...name]` or `[[...name]]`, an
  optional parameter `[[name]]`, a parallel route `@name`, and an
  intercepting route `(.)name`. It is also a page in a private folder
  `_name`, and a parameter whose name is not an identifier. It is also
  any other page file such as `page.mdx`, and a route handler on a
  page's route.

  In the Pages Router, every file with the extension `.tsx`, `.ts`,
  `.jsx` or `.js` is one page. `index` is its folder's own route.
  `_app` and `_document`, which wrap every page, print a line. So do
  the error pages `_error`, `404` and `500`, and a file with any other
  extension.

  In Nuxt's pages, every file with the extension `.vue`, `.tsx`,
  `.ts`, `.jsx`, `.js` or `.mjs` is one page. `index` is its folder's
  own route, and a folder in parentheses is a group. A file beside a
  folder of the same name can hold an index page. That file wraps that
  folder's pages, a nested route, and prints a line. In both, a second
  file on one route prints a line, and the reader leaves it out.

  A route file serves operations. In the App Router it is `route.ts`
  and the like. In the Pages Router it is every file under
  `pages/api`. In Nuxt's server it is every file with the extension
  `.ts`, `.js` or `.mjs` under `server/api` or `server/routes`. Those
  under `server/api` serve under `/api`, and those under
  `server/routes` at the root. Its path follows the same rules as a
  page's route.

  A file whose name ends in a method, `index.get.ts` or
  `[loanId].delete.ts`, is that operation. Its name is its method and
  path, as extract router names one, and it has its path parameters.
  These are must questions: what it does and answers, its parameters'
  values and its permission. The reader never writes it as public.
  HEAD, OPTIONS, CONNECT and TRACE print a line. The handlers that any
  other route file exports decide its methods, so the reader writes no
  operation for it. A must question that cites the file blocks the
  paths. It asks for its methods and, for each one, what it does,
  answers and checks. The question stays until the JavaScript reader
  reads them.

  The router runs middleware, which the reader finds by its place.
  Such middleware is a must question that cites its file. It is on
  every page's permission and every operation's. It is also on the
  paths when the reader asks for a route file's methods. The
  middleware files are these: `middleware.ts`, `middleware.js`,
  `proxy.ts` or `proxy.js` beside an App Router or Pages Router
  folder. Nuxt's global route middleware is `middleware/*.global.ts`
  (or `.js`, `.mjs`) beside a Nuxt pages folder, and it covers its
  pages. Every file under `server/middleware` covers the server's
  operations. A second route file for one method and path prints a
  line, and the reader leaves it out. The reader reads the files
  beside the folder at the same commit, which names them all.

  A page's folder can hold its schema file: the schema that its
  component library renders from. Then the page takes its content from
  it. The file's name is `page.schema.ts`. Or it is what the
  implementation file given with `--implementation` names under
  `bindings.ui.schemaFile`, with or without `--facts` (ADR-115). A
  line names it. A name can fail to be a TypeScript or JavaScript file
  name. Or it can be one that the router serves itself: `page`,
  `route`, `layout`, `loading`, `error`, `not-found`, `template` or
  `default`. Such a name prints a line, and a must question that
  blocks the pages asks for the name. Meanwhile the reader reads
  `page.schema.ts`.

  The schema file holds imports, comments and one exported object
  literal. `satisfies` and a type can follow it. The file is in the
  subset of TypeScript that is also JSON5. That is keys as names or
  quoted, strings, numbers, true, false, null, arrays and objects, and
  trailing commas. The reader reads its keys `kind`, `title`,
  `entity`, `permission`, `columns`, `compactColumns`, `fields`,
  `sections` and `filters` as the page keywords of the same name.
  `source` and `submit` name an operation that the router's tree or
  the interface document's tree declares, not this one. So the reader
  leaves the key out, and a must question carries the name under
  `names`. `specarch merge` writes it once a tree declares that
  operation. Every other key prints a line. So does a value that is
  not a literal, and a file outside the subset. The reader asks for
  what they would have given.

  The reader writes an entity that a schema names by name, of type
  object. Every field that a page shows is a field known only by name,
  citing the schemas. Its primary key and each field's type are a must
  question. Each page cites its page file and its schema. Some parts
  are a must question where no schema gives or names them. These are
  its kind, its title, its entity, and the operations it reads or
  submits. The permission that it checks is a must question too, and
  the reader never writes it as public. The reader declares every
  permission that a schema names. Its description and the role that
  grants it are must questions.

  With `--facts`, the reader also reads the App Router's and the Pages
  Router's files for what their code says. This needs a code-facts
  dump that specarch facts javascript made of a committed folder that
  holds the router's folder. The dump must not be stale (ADR-090).
  `--implementation` names the project's checks as for javascript.

  A route file's operations are the methods that its code serves. In
  the App Router, these are each function or const that it exports by
  a method's name. It can export it directly, as the handler that a
  call wraps, or by an export specifier. In the Pages Router, these
  are each method that its default export compares `req.method` with,
  or switches on with a literal case. What follows a comparison, and a
  default branch, are a must question that asks for the other methods
  that it serves. A route file whose code names no method keeps its
  question, citing its handler. Each operation cites its file and its
  export.

  An operation's permission is the one literal permission that a check
  names. The check wraps the handler, or the handler calls it in the
  branch of its method. Or a middleware calls it, when the
  middleware's matcher surely selects the route. None, several, and
  one that is not a literal are must questions. The handler can
  validate a body: it gives `request.json()` or `req.body` to a zod,
  yup or joi schema of a module-level variable. That body is the
  request body, written as a schema as javascript writes one.

  A server action is a function with `'use server'` in its body, or
  exported by a file that starts with it. A form of a page file can
  give it as its `action`. Then it is an operation at the page's
  route, method POST, named after the function. It has a must question
  on its path, since Next.js posts an action to the page that shows
  it. A second one on one page, and a form outside a page file, are
  must questions.

  A middleware file's `config.matcher` of literal patterns says which
  routes it covers (`/loans/:path*`, `:name+`, `(.*)` at the end). Its
  function can call a named check with one literal permission. That is
  the permission of every page and operation that it surely covers
  that has none. Anything else is the must question on the pages and
  operations that it may cover. It asks each one's permission in the
  place of its own question.

  The reader reads a page schema as the compiler reads it. The file
  exports its object by default or by a const. A name that a const of
  the files read gives, imported or its own, reads as that const's
  value. A value that is no literal or const prints a line, as before.
  A page's `generateStaticParams` that returns literal values prints a
  line, since a page holds no values of its route's parameters. A
  route file's `generateStaticParams` is named in the question on its
  parameters' values. One built at run time is a should question.

  With `--facts`, the reader also reads Nuxt's folders for their code
  (ADR-091). A page's `definePageMeta` gives its literal title. Its
  layout, and every key that no implementation file maps, print a
  line. The middleware that it names is a file `middleware/<name>`
  beside the pages folder whose default export calls a named check.
  Global route middleware whose code calls one counts too. They give
  the page its permission when they name one literal permission
  between them. Otherwise they give a must question, which names each
  one that the reader cannot read. Its template gives its fields and
  columns as javascript reads a Vue template. Its title comes from its
  one heading where definePageMeta gives none.

  A Nitro route file's operation cites its default export: the
  function that `defineEventHandler` gets. Its permission comes from a
  named check that it calls. Its body comes from `readValidatedBody`,
  or from a validation schema of `readBody`. A parameter that
  `getRouterParam` reads and that its path lacks is a must question.
  Server middleware that calls a named check gives every operation its
  permission. Otherwise it asks on each operation that no check gives
  one.

- `workflows`: one BPMN 2.0 XML file, which the reader reads with
  the standard library. It writes the processes as `workflows` in the
  sequential subset of ADR-054. It writes one workflow per process,
  named after the process in kebab-case and in the order of the names.
  The process's documentation is the description. Its one start event
  gives the trigger: the operation that its message event's
  `operationRef` names, through the file's interface.

  A user task is an approval step. Its roles are the resources or
  expressions of its potential owners, in kebab-case. An interrupting
  timer with a duration on it is the deadline. It is `refuse` when the
  timer's flow ends the request, and `escalate` when it reaches a
  later user task. The reader reads a reference as the child element
  that the BPMN 2.0 schema writes. That is `operationRef` in a message
  event definition, and `resourceRef` in a potential owner. Or it
  reads it as the attribute of that name that some tools write.

  An exclusive gateway can come right after a user task, with one flow
  to an end event. It has no condition in the language
  `urn:specarch:expression`. Such a gateway is that approval's
  refusal. When both its flows end the request, the approval is the
  last step, and the gateway's default flow is the refusal. Some user
  tasks have no such gateway after them, and no approval escalates to
  them. Such a user task is a task step, and its performers are its
  potential owners. A line says so, unless generate bpmn wrote the
  file.

  Any other exclusive gateway is a decision step (ADR-198). It has a
  branch per flow. The flow's `conditionExpression` is the `when` when
  it is written in `urn:specarch:expression`, and a question
  otherwise. The default flow is `otherwise`. Its target is a later
  step or an end. The end event's name tells whether the end is
  refused or failed. The path goes on at the branches' steps, in the
  order of the file.

  A receive task or a message catch event is a wait for the message
  that it names. The reader asks for it by name, as for an operation.
  A timer catch event is a wait `after` its duration, or `at` its
  date, in that language. An error boundary event on a service task is
  its `onFailure`, to a later step or `end: failed`. A compensation
  boundary event can be associated with a service task marked
  `isForCompensation`. It gives `compensatedBy`, which the reader asks
  for by name. A service task is an operation step. Its operation is
  the one that its `operationRef` names. Each step takes the name of
  its task in camelCase.

  The file does not declare an operation that it names. So the reader
  leaves out the trigger and a step's operation, and a must question
  carries the name under `names`. `specarch merge` writes it once a
  tree declares that operation. BPMN has no subject, no approval
  permission or description, and no role grants or description. So
  each of them is a must question. The reader declares each potential
  owner as a role by name, citing the task.

  What the subset does not hold prints a line with its file and line,
  and the reader leaves it out:

  - another definition, such as a signal;
  - an element outside BPMN's semantic model, such as diagram
    layout;
  - lanes, and a performer;
  - a timer that does not interrupt, or that gives a date or a
    cycle;
  - a duration in weeks, months or years;
  - a task off the path from the start event.

  The path can meet an element that the subset does not hold, such as
  a parallel gateway, a loop or a second start event. That also ends
  the steps there, with a must question on the workflow. Each line
  names the file's line, and the lines come in the file's order.

  With `--table`, the one file is a workflow table, for workflow
  definitions in a format of the project's own (ADR-118).
  `tools/workflows/dump-workflows.sh` writes it around the project's
  own printer. The printer loads the definitions as the engine does.
  It prints the version of the format, the folder that the engine
  loads them from, and the commit that last changed it. It prints
  every workflow as its name, the file that defines it or null, and
  its description or null. It prints its trigger: the operation's name
  or null, and the form's fields, each a name and the engine's type.
  It prints its steps in order. A step is an approval with its
  approvers, deadline, onDeadline and escalateTo. Or it is an
  operation step with its operation, or a step of another kind with a
  description. Last come the messages that it emits when it ends.

  Every key is written, null where the format allows it. The reader
  refuses these: a table with another key or without one, and a step
  of a kind other than approval, operation or other. It refuses a
  workflow with no name or listed twice, and a step or a form field
  with no name. The reader writes each workflow as the BPMN reader
  writes a process, with the same questions at the same keys. So
  `specarch merge` joins the two readings of one workflow. The
  workflow's name is in kebab-case, a step's in camelCase, and an
  approver's in kebab-case. The reader leaves out the trigger's
  operation and each operation step's operation. A must question
  carries the name under `names`. These are must questions: the
  subject, each approval's permission, and each role's grants and
  description. An escalation is the later approval step that it names.
  The workflow cites its file. It cites the folder when the file is
  null, not under the folder, or not in the repository.

  What the subset does not hold prints a line that names the clause
  cited. The reader asks for it or leaves it out, in the order of the
  workflows and their steps:

  - a name that another workflow or an earlier step takes;
  - an operation name that an operationId cannot take;
  - a duration in weeks, months or years, or of zero;
  - an onDeadline that is neither refuse nor escalate;
  - an escalation to no later approval, and an escalateTo on a step
    that does not escalate;
  - a step of another kind, which ends the steps there with a must
    question on the workflow;
  - the form's fields, which are the request body of the trigger's
    operation that another tree declares;
  - the messages emitted, which name channels that the table does
    not declare.

- `gateway`: one gateway table (ADR-142).
  `tools/gateways/dump-gateway.sh` writes it around the project's own
  printer. The printer loads the gateway's table of services as the
  gateway does. It prints the version of the format, the folder that
  the table loads from, and the commit that last changed it. It prints
  the gateway's name, the claim that it reads, and the environment
  that the addresses were resolved in, or null. It prints one row per
  forward. Each row has the claim's value and the project's name for
  the service, or null. It has the setting that its address comes
  from, or null, and the address as resolved, or null.

  Every key is written, null where the format allows it. The reader
  refuses these: a table with another key or without one, a row with
  no value, and a value written twice. It also refuses a gateway's
  name that gives no camelCase name, and a claim that is no claim's
  name. The reader writes the gateway as stated, named in camelCase,
  citing the table and each row. It has its claim and a forward per
  row. Its description and its token are must questions. The token's
  question asks which token it verifies, with its format, algorithm
  and claims, since the table shows a lookup and not a verifier. Its
  refusals are a should question.

  Each row's dependency takes the row's name in camelCase. Else it
  takes the host's first label for a URI value, and the value itself
  otherwise. A could question offers to rename it. It is of kind
  system. Its protocol is the address's scheme, or a should question
  when the row gives no address. Its description and timeout are a
  must question. Two rows that name one dependency are a must question
  at the gateway's forwards. The table does not say whether one
  service answers both audiences.

  The reader writes a row's setting under configuration, by the
  camelCase rule that the Go reader uses for an environment variable.
  It is no secret. Its schema is a string of format uri, and its
  description is the service whose address it holds. A should question
  asks to confirm that it is no secret. The question is must when its
  name says that it may hold a credential. With `--implementation-out`
  and an environment, the fragment holds that deployment. It has a
  server per service with an address, named in kebab-case, with its
  url and the dependency that it is. It has the value of each setting.
  With no environment, the reader does not write it, and a line says
  so.

- `systemd`: one or more systemd unit files in one repository, each
  a `.service` or a `.timer` (ADR-211). The reader reads them as
  systemd.syntax(7) writes them. Each service unit is a process, named
  after its file in camelCase. Its time is the timer that starts it:
  its `Unit=`, or the timer of the same name. The reader writes only
  what a unit states, each part citing its line:

  - `Description=` is the description;
  - `runs` is scheduled with a timer, onDemand for a `Type=oneshot`
    with none, and always otherwise;
  - `Restart=` (no, always, on-failure) is `restart.when`, and
    `RestartSec=` is its delay;
  - `StartLimitBurst=` with `StartLimitIntervalSec=` is its limit;
  - `KillSignal=` and `TimeoutStopSec=` are the stop signal and its
    `within`;
  - an `ExecReload=` that sends SIGHUP to `$MAINPID` is the signal
    SIGHUP;
  - `WatchdogSec=` is the health;
  - a timer's `OnUnitActiveSec=` is its `every`;
  - each variable that `Environment=` sets is a setting under
    configuration, in camelCase, never its value. A must question asks
    what it is, whether it is a secret, and its type.

  The reader reads a time span in days, hours, minutes and seconds.
  What the unit leaves to the host is a question:

  - a restart with no limit is a must question, since the defaults
    of system.conf decide;
  - a daemon with no `Restart=` is should;
  - the exit statuses that `RestartPreventExitStatus=` and
    `SuccessExitStatus=` name are must, for exitCodes and
    exceptExitCodes;
  - an `OnCalendar=` is must, for schedule, and the question names
    it. It is a calendar expression in the host's time zone, and not
    cron;
  - an `EnvironmentFile=` is should, and the question names it. The
    reader never reads it.

  Every other key prints a line with its file and line and is a could
  question. The keys that say how a host runs the program belong to an
  implementation file's deployment. These are `ExecStart=`, `User=`,
  `WorkingDirectory=` and the ordering keys. The reader refuses a file
  whose name does not end in `.service` or `.timer`.

- `go`: the tracked Go files under the paths, in one repository. The
  standard library's parser reads each one by its syntax alone
  (ADR-075). They are one code source with `reading: parsed`, whose
  clauses are the files read. The reader leaves out a test file, as
  the go command leaves it out of `./...`. It also leaves out a file
  in a folder below a path read, when the folder is named `testdata`
  or `vendor`. The same holds when the folder's name starts with a dot
  or an underscore. A file that does not parse is a must question, and
  the reader reads the rest. The module path in `go.mod` resolves a
  handler in another package of the module.

  The reader reads a file that imports dxlib's `api` package in
  dxlib's way (ADR-076). Each `NewEndPoint` call is an operation under
  its path when three things hold. Its URI is a string literal, or
  literals joined by `+`. Its method is one literal, or a `net/http`
  constant. It is outside a loop and a condition of its function. The
  operation's name is what dxlib names it from its URI, with its
  method when the URI has several. When that is not camelCase, the
  name is its method and path, as extract openapi names it, with a
  line. Its title is the summary and its description the description.
  The URI's parameters are its path parameters. The reader reads its
  privileges as extract openapi reads `x-dxlib-privileges`, with the
  mapping.

  The operation cites its registration's `path:line`, which says its
  handler, its middlewares and its privileges. It cites its handler's
  first line, which says the parameters that the handler reads and the
  refusals that it answers. The reader reads the handler where it is a
  function literal or a function of the same package. It also reads a
  function of another package of the module, named through its import.
  Any other handler is a should question.

  The reader also reads what the call declares (ADR-130): its
  parameter list, its content type and its response possibilities.
  Each is a literal, or a pointer to one, or a name assigned one once.
  Or it is a call to a function of the module whose one statement
  returns one. A parameter is a composite literal with `NameId` and
  `Type`, whatever package declares its type. A response is one with
  `StatusCode`. The reader writes each parameter's type in JSON
  Schema, as dxlib's emitter writes it. It has its description,
  bounds, enum, children, items and map values. The whole goes through
  extract openapi's field writer. So the operation reads as the
  document that dxlib emits reads. The names are snake_case on the
  wire, with info.wireNames, when the declared names are.

  A POST or PUT whose content type is JSON, a form or multipart takes
  the parameters as the fields of its body. One of an octet stream or
  plain text takes that body. With no content type, it takes none.
  dxlib reads the parameters of an upload stream from the X-Var
  header. The reader writes them as stream.parameters (ADR-162). The
  parameters of any other such endpoint print a line. A GET or DELETE
  takes them as query parameters, as dxlib reads them. dxlib refuses
  any other method with 422 before the handler. So the reader does not
  write its parameters, and a must question on the operation asks for
  them.

  The reader writes a declared response under its status, with its
  description and the object that its data template gives. The problem
  that the handler answers at that status goes beside it. Its headers
  print a line. A list, a parameter or a response that the reader
  cannot follow is a must question that names the call and why. The
  reader writes a parameter that it cannot read inside a list by its
  name alone, with a must question on it.

  A body that declares no parameter is any object, with a must
  question on its fields, unless its handler gives them (ADR-140). The
  registration can declare no parameter for a JSON body. The handler
  can decode it with `json.Unmarshal` of the request's
  `RequestBodyAsBytes`, or a `json.NewDecoder` over it. It decodes it
  into a variable whose type it declares. Then the reader writes the
  body from that type, by encoding/json's rules, with the field writer
  of a router's handler body. Its fields without omitempty or omitzero
  are required.

  A check of the variable's field in the handler's body itself can
  write a limit. Its block must refuse through the request by a
  statement of its own. Such a check can be an `if` that compares the
  field with `""` or `nil`, or its length or its value with a literal.
  It can be a chain of `!=` against strings other than `""`. It can be
  an `else if` of its chain when each branch before it refuses. It can
  be a `switch` on it whose default refuses. The check writes
  required, minLength and maxLength, minItems and maxItems, the bounds
  or an enum. Any other check of a field that refuses is a should
  question at its line, `!= ""` among them. So is a refusing check
  nested under another condition, a case, a loop or a closure. That
  holds when the nesting names a field, or sits under a condition or
  in a loop over a field that names one. The question names where it
  sits. A refusal assigned or declared from a problem call and then
  returned refuses as a returned one does.

  Some decodes are the must question on the fields, and it says which.
  One is a decode into a list, or into a map that names no field.
  Another is a decode of `Request.Body`, which dxlib has already read
  to its end. Another is a decode into a variable of no declared type.
  A body decoded twice is a should question.

  Each `WriteResponseAsJSON(status, header, body)` call on the request
  is a response under its status, when the reader reads the
  registration's responses. A literal map's keys are its properties,
  all required. Each has the type that its value gives. That value is
  a literal, a nested literal map, or a list of literal maps with one
  set of keys. Or it is a composite literal's type, a name that the
  handler declares with its type, or a field of one. The reader does
  not write dxlib's own status, status_code, reason and reason_message
  keys, as its emitter leaves them out of a data template. Each one
  left out prints a line. An answer of those keys alone is no body of
  its own.

  A status that is not a literal is a must question. So are a body
  that is not a literal map, and a key that is not a literal. So are a
  value of a type that the handler does not declare, and one status
  answered with bodies of other fields. A header prints a line. The
  registration can declare a body or a response too. Then the reader
  writes the declaration. A handler that names other fields than it is
  a must question that says the two sources disagree.

  The reader follows the middleware chain as it follows the parameter
  list (ADR-131). It also follows it through a call to a function of
  the module whose one statement returns its variadic parameter, such
  as `mw(a, b)`. The operation lists its middlewares in order, by
  their functions' names in kebab-case. The list is empty when the
  chain is nil. The reader declares each middleware once under
  middlewares, with its function's doc comment as its description.
  Each refusal that its body answers through its request reads as a
  handler's refusals read. A refusal has its status and problem, and
  the problem is declared under errors. The middleware cites the
  function and the first registration that runs it.

  A chain not followed is a must question on the operation's
  middlewares, and the reader writes none for the operation. So is a
  chain with an expression that names no function. A middleware that
  the chain runs twice is listed twice. A middleware can be no
  function of the module found by syntax, such as one outside the
  module or one that a call makes. The reader declares it by name,
  with a must question on what it checks and refuses. One with no doc
  comment is a must question on its description. A refusal whose
  status or reason is not a literal is a should question. Two
  functions that give one name are a must question.

  In the handler, each `GetParameterValue...` call on the request with
  a literal name is a parameter read. A name that the endpoint's
  literal parameter list does not declare is a must question, since
  dxlib fails it at run time. A name that is not a literal is a should
  question. Some calls with a literal status from 400 to 599, or a
  `net/http` constant, are a response of that status. They are
  `WriteResponseAndNewErrorf`, `WriteResponseAsErrorMessageNotLogged`,
  `WriteResponseAndLogAsError` and `WriteResponseAsError`. The call's
  literal reason, in kebab-case, names the problem that it answers.
  The reader declares it under `errors` with that status, citing the
  call. Its title and condition are a must question. A reason that is
  not a literal is a must question on the response's problem. So are
  an empty reason and a call with no reason. So are two reasons at one
  status, and one reason at two statuses. A status that is not a
  literal is a should question.

  Some registrations are each a must question, and no operation. One
  is a registration in a loop or behind a condition. Another is one
  whose URI or method is not a literal. Another is one with another
  number of arguments than dxlib's. The last is the same method and
  URI a second time. A WebSocket endpoint prints a line:
  `NewWSEndPoint`, or `NewEndPoint` with `EndPointTypeWS`. So does a
  `RegisterHandler` call, whose operation the document that the
  service loads declares. So does a method that the meta-model does
  not hold.

  The endpoint type decides the operation's transport (ADR-145,
  ADR-146):

  - `EndPointTypeHTTPEndToEndEncryptionV2` names the handshake
    `preKey` on the operation. The reader declares it once under
    `handshakes`, as inferred, with X25519, Ed25519 and AES-256-CBC,
    which the type fixes. The registration that declares exactly the
    parameters `a0`, `a1` and `a2` establishes it. It is a must
    question when none or two do. Its lifetime and uses are a should
    question.
  - `EndPointTypeHTTPUploadStream` with an octet-stream content type
    is `stream: {direction: upload}`. With another content type, it is
    a must question on the stream and the body.
  - `EndPointTypeHTTPDownloadStream` is `stream: {direction:
    download}`, with a 200 response of `application/octet-stream` and
    a binary string. A data template declared for it is a should
    question.
  - `EndPointTypeHTTPDownloadStreamV2` is both the handshake and the
    download.
  - dxlib refuses the V1 type as not implemented. It prints a line,
    and the reader writes it plain.
  - The V3 and V4 types travel in the handshake `session` when the
    module sets that type's unpack and pack hooks. The hooks must be
    functions of the module that open and seal dxlib's datablock,
    followed three calls deep. The reader declares it like `preKey`,
    citing the hooks. A could question says that the type is the
    implementation file's setting `targets.openapi.settings.envelopes`
    (ADR-163). With any other hooks, or none, the V3 and V4 types are
    must questions on the operation's handshake. The questions name
    what the reader found.
  - A type that is not one of dxlib's constants is a must question
    on the operation's handshake, and on its stream too.

  Each operation carries a must question on whether the running system
  registers it. A printed tree answers it in the merge. Each also
  carries one on its success response and what each response means.
  When the operation declares a success, the question is on the
  descriptions alone. An operation with no privilege, with several, or
  with one that does not map gets the questions of extract openapi. A
  file that imports dxlib's `api` package and gives nothing read
  prints a line.

  The reader follows every operation's handler into the code and
  records it (ADR-144), for dxlib's endpoints and the routers' routes
  alike. The handler can be a function literal, a function of the same
  package, or one of another package of the module. Then the reader
  reads its body statement by statement into steps. Each step is one
  kind of thing that the code does, in plain words, with its lines.
  The kinds of steps are these:

  - an input read from the request;
  - a branch with its then and otherwise, a choice with its cases,
    and a loop with its body;
  - a database read or write with its table: a dxlib table's
    methods, or database/sql's calls with a literal statement;
  - a transaction begun, committed or rolled back;
  - a call, and an external call over HTTP;
  - a response with its status, and the problem that a refusal
    names;
  - a return, a defer, a go statement and a panic;
  - a break of the innermost loop, switch or select, or of the
    statement that its label names;
  - a continue, a goto or a fallthrough.

  The reader follows a call of a function of the module to three calls
  deep, and at most forty functions a record. It follows a method when
  syntax gives the receiver's type. It follows a function literal as a
  function of its own, one call deeper. The literal has the name of
  the function that it is written in. It records whether the literal
  is called where it is written, passed to a call or defined for later
  (`reached`). A call of a local name that a literal was assigned to
  is a call of that literal. The definition itself runs nothing. The
  reader records each function reached once, with its name, file,
  lines, steps and source, as it was at the commit.

  A call not followed says why on its step. The reasons are a function
  value, an interface's method, or a method of a value whose type
  syntax does not give. They are also a function outside the module,
  or a fourth call deep. Any other call into the standard library is
  no step. A method of a value of a type outside the module is none
  either. One line counts the handlers followed, the functions, and
  the calls not followed. With --implementation-out, each operation's
  mapping goes into the implementation fragment. Its target is the
  handler, and the record goes under handler. A handler not followed
  gets its mapping with the target and why.

  Given --implementation, the reader compares the file's handler
  records with the ones that it read. One line counts the handlers
  unchanged, changed, and not recorded. It also counts the handlers
  recorded for an operation that the source does not register. Each
  changed handler lists, per function, its lines now and before, and
  the step lines added and removed, marked + and -.

  While the reader reads a handler, it checks the handler's code
  against the operation. Each fault is a should question on the
  operation, with its certainty: certain or suspected. The faults are
  these:

  - a parameter that the registration declares and that no followed
    function reads;
  - a declared response that no followed function writes and no
    middleware of the chain answers. dxlib's own 400 and 422 on a
    declared parameter do not count;
  - a status answered that the registration does not declare;
  - a path that returns, or reaches the end, with no response
    written. A returned error in a dxlib handler counts as answered;
  - a result dropped with the blank identifier, when it is a module
    function's error, or the last of several results of any call;
  - a call statement that drops a module function's error;
  - a table written after the response in the same block;
  - a handler that writes a table, runs no middleware and checks no
    permission, while other operations do;
  - two writes with no transaction begun;
  - code after a return or a panic in its block, and a constant
    condition;
  - a handler that does nothing, a TODO, FIXME, XXX or HACK note,
    and a panic that says the code is not built;
  - a response of fixed values from a function that reads nothing.

  A fault in a function that several handlers reach is one question,
  which names every operation that reaches it. A suspicion says so
  where the request was given to a call not followed.

  The reader reads a file that imports dxlib's `databases/models`
  package for entities. A `NewModelDBTable` call can have a literal
  name and a schema that is a `NewModelDBSchema` call with a literal
  name. The schema call is written there, or assigned once to the name
  that the call passes. The call is outside a loop and a condition.
  Such a call is an entity, named as extract database names the table,
  so the two trees give one entity. The schema becomes the namespace
  of the entity, and the schema `public` gives none (ADR-265). A
  schema whose name is not in snake_case cannot be a namespace. One
  must question for each such schema asks for the name, and it blocks
  the namespace of each of its entities. With `--implementation-out`,
  the reader writes the mapping of each table into the fragment, also
  when it follows no handler. The mapping has the target that extract
  database writes for the same table, and cites the declaration.
  Without the option, the reader asks the should question that extract
  database asks about the names of tables. The fields of the table are a
  literal map of `ModelDBField`. Each column is a property named in
  camelCase. Its type is the column type that dxlib's data type makes
  on PostgreSQL, written as extract database writes that type.
  `DataTypeMapStringString` differs: it is an object whose
  additionalProperties is a string, which the jsonb column alone does
  not say. A property is nullable unless `IsNotNull` or `IsPrimaryKey`
  says otherwise. It is read-only for a serial type or
  `IsAutoIncrement`. The `IsPrimaryKey` columns are the primary key.

  The reader leaves a field's other keys to the catalogue, such as
  `References`, `IsUnique` and `DefaultValue`. A line per table names
  them. A data type that the meta-model has no type for prints a line.
  So do a type not named as one of dxlib's, and what extract database
  prints a line for. A field that a function builds is a should
  question. So is a column named by something other than a literal. A
  call in a loop or behind a condition is a must question. So is a
  call whose schema or name the reader does not read, and one whose
  fields are not a literal map. So is a table with no key. Each entity
  carries a must question: does the database hold it? A catalogue tree
  answers it in the merge.

  The reader reads a file that imports dxlib's `tables` package for
  tables. `NewDXTableSimple`, `NewDXRawTableSimple`,
  `NewDXTableAuditOnlySimple`, `NewDXTableWithEncryption`,
  `NewDXTable` and `NewDXTableWithView` give the table assigned to a
  name or a field. Their last three arguments are its paging list's
  search, order and filter whitelists. An endpoint can have that
  table's `RequestSearchPagingList` or `RequestSearchPagingDownload`
  as its handler. It cites the constructor's line in place of a
  handler's, which says the table and its whitelists. It prints a
  line, since the meta-model holds no whitelist on an operation.
  Whitelists that are not literal lists are a should question.

  The reader reads a file that imports a package of dxlib_module for
  seeds. An insert into its `Role` or `Privilege` table with a literal
  `nameid` seeds a role or a privilege. The insert methods are
  `InsertReturningId`, `TxInsert` and the other insert methods of a
  dxlib table. The literal `description` beside it goes with it. A
  `RolePrivilege...Insert` call grants its last argument, a literal
  privilege, to its role id. The id must be a name that the same
  function assigns once from a role insert. The reader writes each
  role that a seed grants something, with the permissions that it
  grants. The role cites its insert and every grant. The rule of
  ADR-076 maps the grants over every privilege name of the source, the
  endpoints' and the seeds'. The reader declares each permission with
  the seeded privilege's description.

  A grant of EVERYTHING is a must question on the role's permissions,
  as extract permissions asks it. So are a name that the rule does not
  map, and two names that give one permission. A seed in a loop or
  behind a condition is a must question too. So are a role id that the
  reader does not trace, and a privilege that is not a literal. The
  reader reads roles that the seeds name in upper snake case as
  extract permissions reads them, under info.roleNames upper_snake. A
  role whose name is not kebab-case, and that the rule does not read,
  prints a line. Each role carries a must question: does the running
  system grant it what the seeds grant? A permission table answers it
  in the merge. A role with no literal description has a must question
  on it.

  The reader reads a setting where the code reads the environment by a
  literal name. The calls are `os.Getenv`, `os.LookupEnv`, and dxlib's
  `GetEnvDefaultValue`, `GetEnvDefaultValueAsInt` and
  `GetEnvDefaultValueAsBool`. It also reads a setting where dxlib's
  `NewConfiguration` names, with literals, a tracked JSON or YAML file
  of the paths read. The reader reads that file as data. Each leaf is
  a setting named after the configuration and the key's path, with the
  call's literal defaults and its sensitive keys.

  The reader writes each setting under `configuration`, in the
  deployment stage, by its name in camelCase. `DESK_API_KEY` is
  `deskApiKey`, and `storage.page_size` is `storagePageSize`. Its type
  is what its getter or its value gives. Its default is what its
  literal or the file gives. The file's default wins over the code's,
  as dxlib merges them. It writes `secret: true` where the
  configuration names the key sensitive. What each setting is for, and
  whether it is a secret, are a must question. A setting's name can
  say secret, token, key, password or credential. Whether it is a
  secret is then a must question, and the reader does not write its
  default. These are must questions too: two names that give one
  camelCase name, two types, and the width of a whole number. A name
  that is not a literal is a should question. So are a file that is
  not tracked, more than one file of that name, and a file that does
  not parse.

  The reader finds a gate on a setting in each middleware that an
  endpoint's literal chain names. It finds the middleware by syntax,
  as it finds a handler. The gate is an `if` among the function's own
  statements whose only statement returns `nil`, so it lets the
  request through. Its condition is that a setting is empty, or that a
  boolean setting is false. The code reads the setting from the
  environment by a literal name, directly or through a name that the
  function assigns once. Each gate prints a line. It is the must
  question that extract permissions asks on a gate, in the same words.
  For a boolean setting, it says true and false in place of present
  and empty. It cites the line, and it names the check by the
  function's name. The endpoint names dxlib's middlewares, so no
  implementation file names them.

  The reader reads routes on net/http's `ServeMux`, chi, gin, echo and
  gorilla/mux (ADR-081). A router is one of these:

  - a value that one of their calls makes: `http.NewServeMux`,
    `chi.NewRouter`, `gin.New`, `echo.New`, `mux.NewRouter`;
  - a parameter or struct field of one of their router types;
  - net/http's default mux;
  - a value of a type of the module that has `ServeMux`'s `Handle`
    or `HandleFunc` method. The reader reads it as a `ServeMux`.

  The walk starts at each function that no call in the module names or
  passes as a value. It does these things:

  - It follows every call of the module's functions that it finds by
    syntax. It binds what the call passes to the parameters, as far as
    syntax shows it. That is a router, a literal string, a function
    literal or a function of the module.
  - It follows a call of a function literal held in a local name, or
    bound to a parameter, the same way. It does so in the scope that
    the literal is written in. This holds even where a function that
    it was passed to calls it. A loop or a condition that the function
    calls it behind still holds.
  - A name declared in a block, a router, a string or a literal,
    holds to the end of that block. So it follows through both a
    helper that takes a prefix and a function that registers routes
    under it.
  - It takes the router that such a call returns, of a literal or of
    a function of the module, as the call's value. A literal's return
    never stands for the return of the function that it is written in.
    So it also follows a helper that takes a prefix and returns the
    group under it.
  - It walks a literal declared in a block that no call walked, at
    the end of that block, the last declared first.
  - It counts a registration, and writes it or asks about it, once
    for each call, router and arguments. Whether it is behind a loop
    or a condition also counts. This holds however often the walk
    reaches it.
  - It walks a literal that no call names, or that a call never
    calls, once, with nothing bound.
  - Then it walks each function not reached, and each literal
    reached with nothing bound. It gives them routers whose place is
    not known.

  Some calls join their literal prefix to the routes under them: a
  group, a `Route`, a `Mount`, and a subrouter under `PathPrefix`. So
  does a `ServeMux` pattern that ends in a slash and hands a router
  its subtree, through `StripPrefix` or not. A joined path has no
  slash at the end. One registration reached through two callers gives
  one route.

  Each route that a call registers is an operation when three things
  hold. The call has a literal method and path. It is outside a loop
  and a condition of its function. It is under a prefix that the
  reader knows. These calls register routes:

  - a `ServeMux` pattern `METHOD /path`;
  - chi's `Get` and the other method calls, and `Method`;
  - gin's and echo's `GET` and the others, and `Handle`, `Add` and
    `Match` with a literal list;
  - gorilla/mux's `HandleFunc`, `Handle`, `Path` and `HandlerFunc`
    with `Methods`.

  A path, a method or a prefix can be written as a package-level
  constant of a string type. It is the literal that the constant
  names. A constant of the same package counts by its name, where no
  parameter or statement of the function declares that name. A
  constant of another package of the module counts through its import.
  So does one of literals and constants joined by `+`. A method list
  written as a package-level var is a literal list when two things
  hold (ADR-143). Its value is a composite literal of string literals,
  string constants or `net/http` method constants. No statement of the
  module assigns to the name, declares it again, appends to it or
  takes its address. This holds in its own package and in another
  through the import. For any other list, the question says what
  stopped the reader: the second assignment and its line, or the value
  that is not a list.

  A route's parameters are written `{name}`, `:name` or
  `{name:pattern}`. The reader writes them as `{name}`, and a pattern
  gets a line. The route takes its name as extract router names a
  route, after its handler. It cites its registration and its
  handler's first line. These are must questions:

  - a route for every method;
  - a path, a method or a prefix that is neither a literal nor a
    constant that the reader reads;
  - a router given from code not followed;
  - a handler handed a subtree that is not a router;
  - a registration in a loop or behind a condition;
  - the same method and path twice.

  A host in a pattern prints a line. So do a route matched by more
  than its method and path, and a method that the meta-model does not
  hold.

  A fallback handler is a must question that cites the call or the
  assignment. The fallback handlers are gin's `NoRoute` and
  `NoMethod`, and chi's `NotFound` and `MethodNotAllowed`. They are
  gorilla/mux's `NotFoundHandler` and `MethodNotAllowedHandler`
  fields, and echo's `HTTPErrorHandler` field. They count on a router
  that a name holds, or that a struct of the module keeps in a field.
  A `ServeMux` pattern of `/` alone, with no method, given a handler
  that is no router, counts too. The question names the handler and
  the requests that it takes. It asks what the handler answers or
  forwards, and by which claim of the token it picks the service. It
  counts as a registration. In a loop or behind a condition, it is the
  question that every registration there asks.

  A route whose path ends in a rest wildcard or a catch-all is the
  same must question. A gorilla/mux variable whose pattern can match a
  slash (`{rest:.*}`) counts among them. The question names its prefix
  and its methods, every method for `Any` and `Handle`. gorilla/mux's
  `PathPrefix` given a handler that is no router is its other
  catch-all. It is the same must question, which names the prefix and
  its `Methods`. Both block gateways, which the gateway table answers
  in the merge (ADR-142). A gateway lives at a fallback, and so does a
  plain 404, and syntax cannot tell which (ADR-143).

  A `ServeMux` pattern of `/` with no method, or gorilla/mux's
  `PathPrefix`, can hand every request to a router of the module. That
  mounts that router under no prefix. The same holds for
  `http.StripPrefix`'s prefix when it wraps the router, since both
  hand the whole path on. `Methods` or another matcher on such a
  `PathPrefix` is a line, since the meta-model holds no match on the
  mount. A gorilla/mux chain that names no path or no handler that the
  reader reads is a must question. A file that imports chi, gin, echo
  or gorilla/mux and gives nothing read prints a line. Each operation
  carries a must question: does the running system register it? A
  route table answers it in the merge. Each also carries one on what
  it does and answers.

  The reader reads a handler that it finds by syntax: a function, a
  method of a value whose type it knows, or a function literal. It
  reads the path parameters that the handler reads with a literal
  name. The calls are `PathValue`, `chi.URLParam`, gin's and echo's
  `Param`, and gorilla/mux's `Vars`. Each one that its path does not
  have is a must question. A computed name is a should question.

  It also reads the body that the handler decodes into a variable. The
  calls are `json.NewDecoder(request.Body).Decode`, gin's
  `ShouldBindJSON`, `BindJSON`, `ShouldBind` and `Bind`, and echo's
  `Bind`. The variable's type is a struct that the module declares, or
  a struct type written in place at the variable. The reader writes it
  as the request body's object, by encoding/json's rules. The name is
  the `json` tag's name, and `-` is left out. A pointer is nullable
  and a slice is an array. `time.Time` is a date-time. A struct of the
  module and a struct type written in place are both an object in
  place. It writes `info.wireNames: snake_case` when the tagged names
  are snake_case.

  A field with no json tag goes on the wire by its Go name, which is
  neither camelCase nor snake_case. It prints a line. A map is an
  object whose additionalProperties is its values' schema, whatever
  its key, since encoding/json writes every key as text. A map of an
  interface's values is additionalProperties true, with a should
  question that blocks the values (ADR-125). An interface, an embedded
  struct and a type outside the module are should questions. The width
  of an `int` or a 64-bit integer is a must question. The tags of
  go-playground/validator give limits: `validate`, which the reader
  reads when the module imports it. So do the tags of gin: `binding`.
  They give `required`, lengths, items, bounds and `oneof` as an enum.
  They give the formats `email`, `uuid`, `uri`, `hostname`, `ipv4` and
  `ipv6`. They give validator's own patterns for `alpha`, `alphanum`
  and `numeric`. Any other rule prints a line.

  The reader reads a permission through the checks that the
  implementation file given with `--implementation` names under
  `bindings.http.permissionChecks`. A check is a Go package named by
  its import path. Where the reader reads no `go.mod`, its folder from
  the repository's root names the package. A call of one, with a
  literal permission in the named argument, can be in four places. It
  can wrap a handler, with its last argument the handler that it runs.
  It can be among a route's or a group's middleware. It can be applied
  with `Use` or `With`. It can be made in the handler. One permission
  is the operation's. The reader declares it, citing the check that
  reads it first. These are must questions: none, several, one that is
  not a literal, and a check named in part. With no implementation
  file, each operation's permission is a must question.

  The reader finds a gate on a setting in each named check, in its own
  statements or those of the function that it returns. The gate is an
  `if` that runs the handler that it is given, calls `ServeHTTP` or
  `Next`, or returns `nil`, `true` or that handler. It does so while a
  setting is empty or false. The reader asks it as above. A check that
  the implementation file names with `bypassedFor: client` lets a
  client through, whatever its roles grant (ADR-114). Syntax does not
  show this, since the project writes the test of the caller's token
  in its own way. The check prints a line. It is the must question
  that extract permissions asks on a bypassed gate, in the same words.
  It names the check by its function's name, or by the method's alone
  for Type.Method. It blocks the permission of each operation that
  calls it, and cites the first call. Another kind is a must question
  that names the item. The reader then reads the check as one that
  skips no caller.

  Some gates read no permission. `bindings.http.clientChecks` names a
  check that admits only a client. `bindings.http.signatureChecks`
  names a check that verifies a request's signature. Each entry gives
  the check's package and function. The reader finds them as it finds
  a permission check, and also as middleware named without a call. A
  function named as two kinds of check is a must question, and the
  reader reads it as the first kind. Each gate prints a line that
  counts the operations it guards. It is one must question per check,
  which blocks the callers of each of them. For a client check, it
  asks which clients call them and whether people do, since callers
  names its clients one by one (ADR-110). For a signature check, it
  asks which client signs, with which algorithm, and over which parts
  of the request: the client's proof. The reader writes no callers and
  no client, and it reads the permission as before.

  A call of golang-jwt's `NewWithClaims` mints a token (ADR-154). One
  must question blocks the tokens. It lists the keys of the
  `MapClaims` literal that the call gets. Or it lists those of the one
  that the same function assigns to the name it gets. It asks which
  token it is. The question names claims that are not such a literal
  as not read. A handler can read the Txn-Token header, in any case,
  in its body or in a function that it calls. It reads it through
  net/http's `Header.Get` or `Values`, or a router's `GetHeader`. Such
  a handler is one must question at its operation, which blocks its
  token and via (ADR-111, ADR-159). The question asks for the
  transaction token that it accepts, and the services that call it on
  a person's behalf.

  A call of net/http's `Get`, `Head`, `Post`, `PostForm`, `NewRequest`
  or `NewRequestWithContext` can have a literal method and an absolute
  URL. It declares a dependency named after the URL's host in
  camelCase, citing the call. Its description and time limit are a
  must question. A call made in a handler's own body goes under the
  operation's `calls`. A call made elsewhere is a should question on
  the operations that call it. A URL or a method that is not a literal
  is a should question. So is a URL with no host. The flag package can
  declare a flag by a literal name. The calls are `String`, `Bool`,
  `Int`, `Int64`, `Uint`, `Uint64`, `Float64` and their `Var` forms.
  Such a flag is a setting, as an environment variable read is, and
  its default is the flag's.

- `swift`: one code-facts dump of Swift source (ADR-087). `specarch
  facts swift` writes it. It runs the Swift reader `readers/swift` on
  the tracked Swift files under a committed folder. The reader parses
  each file with SwiftSyntax, the parser that the Swift toolchain's
  own tools use. It writes facts, not elements. Each fact has its
  file, line and column. The facts are these:

  - its imports;
  - its type declarations, with what they inherit and their
    attributes;
  - their stored and computed properties;
  - enum cases with raw values, and functions with their parameters;
  - the calls of the names that its idiom table lists, with their
    literal arguments and closures;
  - assignments to `httpMethod` and to a JSON coder's strategies;
  - reads of `infoDictionary` and `environment` by key;
  - reads of a value named `headers` by a subscript or by `first`
    (ADR-173).

  The dump names the format (`codeFacts: 1`), the language, and the
  parser's name and version. It names the folder and the commit that
  last changed it. The reader refuses it in three cases. Another
  SwiftSyntax version than the one that this release pins made it. It
  lists a file that is not tracked under the folder, or it leaves out
  one that is. It is stale. The source is one code source with
  `reading: parsed`. Its clauses are the Swift files and the files
  read as data. Every element cites `path:line`. SwiftSyntax has no
  type checker, so a type that the source does not write is a
  question. A call whose callee is no name and no member, such as a
  call of a closure, is in the dump as its text alone. The reader
  reads it as that text and makes no element from it.

  A SwiftUI view is a type that conforms to `View` in a file that
  imports SwiftUI. It is a page when a navigation call opens it, and
  the call makes one view of the files read and nothing else. Such a
  call is the view that `WindowGroup` shows, or a tab of a `TabView`.
  It can also be the destination of a `NavigationLink`,
  `navigationDestination`, `sheet`, `fullScreenCover` or `popover`.
  Any other view is a part of a page and no element. A destination
  chosen at run time is a should question at the call. So is a view
  outside the files read.

  A page takes the name of its view in kebab-case, without the suffix
  `View` or `Screen`. It cites its declaration and the call that opens
  it. Its title is its one literal `navigationTitle`. Each way in
  which a page opens another is one of its actions, of kind
  `navigate`. Its target is that page. Its label is the link's literal
  title or `Text` label. The actions are in the order of the source. A
  label that the source gives as no literal is a must question. A
  `NavigationLink` with a value opens what the screen's
  `navigationDestination` gives. The reader counts it and does not
  write it.

  A page's fields are the properties that a `TextField`,
  `SecureField`, `TextEditor`, `Toggle`, `Picker`, `DatePicker`,
  `Stepper` or `Slider` is bound to. `$book.title` is the field
  `title`. They are in the order of the source. Its entity is the
  SwiftData model that those bindings are properties of, when they are
  all of one. With no binding, it is the one model that the view
  queries with `@Query`. A binding to a property of a property prints
  a line. One must question asks each page's kind and route. It also
  asks its title, entity, source, submit and columns, where the source
  does not give them. Its permission is another must question, and the
  reader never writes it as public. An app's screen checks nothing for
  the server. Each tab of a `TabView` is a menu entry for its page.
  Its title is the tab item's literal `Label` or `Text`, or the
  `Tab`'s title. A tab whose title is no literal is a must question.

  A class with `@Model` in a file read is a SwiftData model. The
  reader writes it as an entity of its name. A struct or class that
  conforms to `Codable`, `Decodable`, `Encodable` or Vapor's `Content`
  is a schema. An enum of `String` that conforms to one of them is an
  enum. Its values are its raw values. Each is a snake_case word, or
  it prints a line. A type declared inside another prints a line.

  Each stored property is a field by its name. It is `required` unless
  its type is optional. The types map as follows:

  - `String`, `Bool`, `UUID`, `URL` and `Date` (a date-time) are
    their JSON types;
  - the integers of a width below 64 bits have their bounds;
  - `Double` is a double;
  - `Data` is a byte string on the wire and a binary one stored;
  - an array of one of these is an array;
  - a dictionary keyed by `String` or an integer is an object whose
    additionalProperties is its values' field, as `JSONEncoder` writes
    it;
  - a model of the files read is a reference to it.

  An `Int`, `UInt`, `Int64` or `UInt64`, a `Float` and a `Decimal` are
  must questions on their format or type. The meta-model's types do
  not hold the width of a word, a 32-bit float, or a decimal's
  precision and scale. A `CGFloat` is a double with a should question.
  A `Date` of a schema is a should question, unless the files read set
  an ISO 8601 date strategy. A type that the files read do not declare
  as a model is a must question.

  A property of an entity that holds another model is a relation to
  it. Its kind and its key are a must question, since SwiftData keeps
  a relation by the model. These print a line or the reader counts
  them: a schema held by an entity, a static or computed property, and
  `@Transient`. So do a dictionary keyed by another type or of `Any`,
  and a set. An entity's primary key is a must question. It names the
  properties that `@Attribute(.unique)` marks. A schema's `CodingKeys`
  give its wire names. A key that is the property's snake_case form
  gives `info.wireNames: snake_case`. So does a JSON coder's
  `convertToSnakeCase` or `convertFromSnakeCase` strategy. Any other
  key prints a line. A property that its `CodingKeys` leave out prints
  a line.

  The reader reads a Core Data model as data. That is the `contents`
  of the current version of an `.xcdatamodeld`, which
  `.xccurrentversion` names. Each entity is an entity. Each attribute
  is a field by the type that its `attributeType` names. It is
  nullable when optional, and it has its default. Each relationship is
  a relation whose kind and key are a must question. The primary key
  is a must question, which names the uniqueness constraints. A
  transient attribute prints a line. An attribute type with no field
  type is a must question.

  The reader reads routes in a file that imports Vapor. A builder is
  one of these:

  - a parameter of type `Application`, at the root;
  - a `RoutesBuilder` given to a `RouteCollection`'s `boot`. It is
    under every path where a `register(collection:)` call of the files
    read registers that collection;
  - the value that `grouped` makes from a builder, or the parameter
    of the closure that `group` gets. It is under the literal segments
    that it adds, with the middleware values that it gets.

  A call of `get`, `post`, `put`, `patch`, `delete` or `on` with a
  handler (`use:` or a closure) on a builder is an operation. Its
  segments must be literal, and it must be outside a loop and a
  condition. `:name` is the parameter `{name}`, and `*` and `**` print
  a line. The operation takes the name of its handler, as extract
  router names a route. It cites its registration and its handler. It
  carries the must questions that extract go asks of a parsed route.
  They ask what it does and answers, its parameters' values, and
  whether the running system registers it. A builder that the reader
  does not follow is a must question. So are a segment that is not a
  literal, and a registration in a loop or behind a condition. So is
  one method and path registered twice. The handler's
  `req.parameters.get` with a name that its path lacks is a must
  question. Its `req.content.decode` of a model of the files read is
  the request body.

  The reader reads a permission through the checks that the
  implementation file given with `--implementation` names, as for go.
  A group can have a middleware value made by the check's function,
  whose named argument is a literal permission name. That is the
  permission of the routes under the group. The reader declares it,
  citing them. Swift imports modules, not files, so the reader matches
  the check by its function's name. None, several and one that is not
  a literal are must questions. The implementation file can name gates
  under `clientChecks`, `signatureChecks`, `applicationChecks`,
  `callerChecks`, `audienceChecks` and `eventWriters`. These are
  middleware of a group too, matched the same way. Their names are a
  string or an array literal. The reader never reads a gate as a
  permission check. It writes and asks each one as extract go does
  (ADR-154, ADR-159, ADR-169). A handler function can read the
  Txn-Token header, in any case, in its own body. It reads it by
  `req.headers.first(name:)` or `req.headers[...]`. Such a handler is
  the must question that extract go asks at its operation, in its
  words (ADR-173).

  The reader reads calls to another system from `URLRequest(url:)`.
  Its method is the literal that its `httpMethod` gets in the same
  function, or GET, Foundation's default. It also reads them from
  URLSession's `data`, `dataTask`, `download` and `upload` methods
  given a URL. A `URL(string:)` call with a literal gives one. So does
  a name of the same function, or a property of the same type. A
  string that interpolates one name into a whole path segment is the
  parameter `{name}`, with a should question that names it. Each call
  declares a dependency named after the host in camelCase, as extract
  go names one. Its description and time limit are a must question. A
  URL that is not built from literal parts is a should question. So
  are a URL with no host and a method that is not a literal.

  The reader reads a setting where the code reads Info.plist or the
  environment by a literal key. For Info.plist the calls are
  `Bundle.main.object(forInfoDictionaryKey:)` or
  `infoDictionary[...]`. For the environment they are
  `ProcessInfo.processInfo.environment[...]` and Vapor's
  `Environment.get`. It also reads every tracked `Info.plist` under
  the folder as data, and their own keys are settings too. A value
  `$(NAME)` takes the one value that the folder's `.xcconfig` files
  give `NAME`. Several values are a should question. The reader writes
  each setting under `configuration` as extract go writes one, with
  the type and the default that Info.plist gives. It asks the same
  must questions: what it is for, and whether it is a secret. It also
  asks its type when nothing read gives it, and an integer's width. A
  setting that an Info.plist sets and that no code reads by a literal
  name is a should question. Some keys print a line per file. They are
  the keys that the system reads to describe the bundle (`CF`, `NS`,
  `UI`, `LS` and the like). They are also an entitlements file's keys,
  and the build settings that Info.plist does not take. A property
  list that is not XML prints a line.

  A file that imports SwiftUI, SwiftData or Vapor and gives nothing
  read prints a line. So does each file with syntax that SwiftSyntax
  could not read, which is also a should question.

- `javascript`: one code-facts dump of JavaScript and TypeScript
  source (ADR-089, ADR-116). `specarch facts javascript` writes it. It
  runs the JavaScript reader inside the binary on the tracked files
  under a committed folder. These are the `.ts`, `.tsx`, `.mts`,
  `.cts`, `.js`, `.jsx`, `.mjs` and `.cjs` files, and the folder's
  `tsconfig.json` and `jsconfig.json` files. The reader builds one
  program of them with the TypeScript compiler 7.0.2, whose own Go
  source is copied into third_party/typescript-go. The program covers
  those files and the library that TypeScript ships, and nothing else.
  So the reader reads no `node_modules` and no package's types. It
  writes facts, not elements. Each fact has its file, line and column.
  A name has the declaration among the files read that the compiler's
  checker resolves it to. The facts are these:

  - imports, with the file that each one resolves to;
  - each configuration file's `checkJs`;
  - interfaces, type aliases, classes, enums and JSDoc `@typedef`s,
    with their members' types as the source states them;
  - functions with their parameters' types, and whether each type
    comes from TypeScript's syntax or a JSDoc comment;
  - variables;
  - the calls whose name the idiom table lists, or whose callee an
    import names;
  - JSX elements of the libraries that it knows, and of a heading, a
    form, its controls and a link;
  - reads of `process.env`, `import.meta.env` and a handler's
    request.

  The reader refuses the dump in three cases. Another compiler version
  made it. It lists a file that is not tracked under the folder, or
  leaves out one that is. It is stale. The source is one code source
  with `reading: parsed`. Every element cites `path:line`.

  The reader reads routes on Express and Fastify. An application is
  the value that `express()` or Fastify's factory gives, at the root.
  An Express router (`Router()`, `express.Router()`) is under every
  `use` of the files read that gets it. It is after the literal prefix
  that `use` gives, with the middleware between. A function that
  `register` gets is a Fastify plugin. Its first parameter is an
  instance under the literal `prefix` of its options. `route('/path')`
  adds its path.

  A call of `get`, `post`, `put`, `patch`, `delete`, `options`, `head`
  or `all` on one of these is an operation. It needs a literal path
  and a handler, and it must be outside a loop and a condition.
  Fastify's `route` with a literal method and url is an operation too.
  `:name` is the parameter `{name}`. A wildcard, an optional
  parameter, a pattern and `all` print a line. The operation takes its
  handler's name, as extract router names a route, or else its method
  and path. It cites its registration, every mount above it, and its
  handler. It carries the must questions that extract go asks of a
  parsed route. A router that the reader does not follow, such as one
  that a function gets, is a must question. So is a path that is not a
  literal. So are a registration in a loop or behind a condition, and
  one method and path registered twice. So is a parameter that the
  handler reads and that its path lacks.

  The reader reads the permission through the checks that the
  implementation file given with `--implementation` names. It matches
  them by the function's name and its module. The `package` is a
  package's name as an import names it. Or it is the path of the file
  that declares the check, from the folder read, without its
  extension. A check's call with a literal permission is the
  operation's in these places:

  - as middleware of the route, or of a mount above it;
  - as middleware of an earlier `use` without a path on the same
    router;
  - before a mount above it, as such middleware on the router that
    the mount is made on;
  - in Fastify's `onRequest`, `preValidation` or `preHandler`;
  - called in the handler.

  None, several and one that is not a literal are must questions. The
  implementation file can name gates under `clientChecks`,
  `signatureChecks`, `applicationChecks`, `callerChecks`,
  `audienceChecks` and `eventWriters`. The reader finds them in the
  same places, called, or as middleware named without a call. Their
  names are a string, a const or an array literal. A gate passed on a
  mount or an earlier `use` is cited where it is made. The reader
  never reads a gate as a permission check. It writes and asks each
  one as extract go does (ADR-154, ADR-159, ADR-169). A handler can
  read the Txn-Token header, in any case, from the headers of its
  first parameter in its own body (`req.headers['txn-token']`). Such a
  handler is the must question that extract go asks at its operation,
  in its words (ADR-173).

  A request body is the first of these that the reader finds:

  - the validation schema that the handler applies to its body:
    `parse`, `safeParse`, `validate`, `validateSync` or `cast` of
    `req.body`;
  - the JSON Schema of Fastify's `schema.body`, a literal object or
    a variable that holds one;
  - the type that the handler declares: Express's `Request`'s third
    type argument, or Fastify's generic `Body`. It must be a type of
    the files read, or a validation schema's inferred type;
  - with none of these, the fields that the handler reads of
    `req.body`. The reader writes them as a schema named after the
    operation. It knows the schema's fields by name only. Their types,
    and which are required, are a must question.

  A body used whole is a must question. The handler can declare a
  reply type: `Request`'s second type argument, or `Response`'s or
  Fastify's `Reply`. The reader writes it as a schema and names it in
  the question on the responses, since the type does not give their
  status codes.

  A module-level variable that holds an object schema of zod, yup or
  joi is a schema. One that holds an enum of strings is an enum. Each
  takes the name of the variable without `Schema`. Each property's
  chain gives its type, format, bounds, enum and default. It also
  gives whether the property is required, by each library's own rule.
  zod's properties are required unless optional. yup's and joi's are
  required only when marked required. zod's record() keyed by string()
  is a map: an object whose additionalProperties is the values' field.
  A record of any() or unknown() is additionalProperties true, with a
  should question on the values. A nested object, a union, a record
  keyed otherwise and the like print a line. A refinement, a pattern,
  a coercion and a call that the reader does not know are should
  questions.

  A declared type is a schema with each member a field by its type.
  The types map as follows:

  - `string` and `boolean` are their types, and a `Date` is a
    date-time;
  - a union of string literals is an enum, and `T[]` is an array;
  - a type of the files read is a reference;
  - `null` in a union is nullable, and an optional member or
    `undefined` is not required;
  - `number` is a number. One must question asks the width of every
    number that the reader writes;
  - a type from a package and `any` are must questions;
  - a record or a map prints a line.

  The reader reads a JSDoc type in a JavaScript file as stated only
  where the nearest `tsconfig.json` or `jsconfig.json` turns `checkJs`
  on. Only then does the compiler check the code against it.
  Otherwise, a should question quotes the handler's comment, and the
  body falls to the fields read.

  Screens are React Router's. They are the routes that
  `createBrowserRouter`, `createHashRouter`, `createMemoryRouter` or
  `useRoutes` gets as a literal list. They are also `<Route>`
  elements, where a child's path joins its parent's. A route with a
  path can show a component of the files read, as `element` or
  `Component`. It is a page named after the component in kebab-case,
  without `Page`, `Screen`, `View` or `Route`. When the component
  shows several routes, the name also has its route. The route is the
  page's route. A layout route is no page.

  A page's title is its one heading. It is a literal, or `t()` with a
  literal key that the default locale's catalogue holds. Its fields
  are the names that react-hook-form's `register`, and Formik's
  `Field`, `getFieldProps` and `useField`, bind, in the order of the
  source. Some links are a navigate action. One is each `Link` or
  `NavLink` with a literal `to`, or a template whose values fill whole
  segments, that a route read matches. Another is each `navigate()` of
  `useNavigate`. The action's label is the link's text in the default
  locale. One must question asks its kind, its title where none is
  known, and its entity, source, submit and columns. Its permission is
  another question, and a label that is not known is one more.

  These are must questions: a component outside the files read, a
  route declared twice, and one in a loop or behind a condition. A
  lazy route is a should question. So are a field named by a value
  that is not a literal, and a link to a path that no route serves.
  Message catalogues are `messages/<locale>.json`,
  `locales/<locale>.json` and `locales/<locale>/<namespace>.json`
  under the folder. The reader reads them as data, with nested keys
  joined by dots. The default locale is the one that a literal `lng`,
  `fallbackLng` or `defaultLocale` names, or the only one. Several
  with none named are a should question. Each catalogue of another
  locale prints a line, since the meta-model holds one language.

  Calls to another system are `fetch`, with a literal method in its
  options or GET, and axios and its methods. They are also the methods
  of an instance that `axios.create` makes with its `baseURL`. The
  call gets a URL that is a literal, or a const of the files read. Or
  it is a template whose values are such consts, or fill one whole
  path segment each. Such a segment is the parameter `{name}`, with a
  should question that names it. Each call declares a dependency named
  after the host in camelCase, as extract go names one. Its
  description and time limit are a must question. A URL that is not
  built from such parts is a should question. So are a method that is
  not a literal, and a URL with no host. A path of this system's own
  joins its operation only once a question can carry a method and a
  path.

  The reader reads a setting where the code reads `process.env` or
  `import.meta.env` by a literal name, by a member or by
  destructuring. Its type is a number or an integer when it is given
  to `Number`, `parseFloat` or `parseInt`. It is a boolean when it is
  compared with `'true'` or `'false'`. Else it is the type of a
  literal default that `??` or `||` gives it, and that literal is its
  default. The reader writes it under `configuration` with the
  questions that extract go asks of a setting. A number's width is a
  must question. A read by a computed name is a should question. So
  are a `require` or dynamic `import()` of a computed module, and an
  export under a computed name. A file that imports a library that the
  reader knows and gives nothing read prints a line. So does each file
  with syntax that the compiler could not read, which is also a should
  question.

  The reader also reads Vue single-file components (`.vue`) (ADR-091).
  It splits each one as Vue 3's `@vue/compiler-sfc` does, with its own
  Vue reader. It gives the compiler the `<script>` and `<script
  setup>` blocks as one file in which every other character is a
  space. So every fact keeps the `.vue` file's own line and column. It
  resolves an import of a `.vue` file to that script. It writes each
  element of the template that is a component, a heading, a form, a
  control or a link. Each one has its attributes, its directives'
  expressions by their syntax, its literal text, and the component
  that it is in. The dump then names the template parser and its
  version. The reader refuses the dump when another reader, or another
  version of it, split the files. It also refuses it when it lists a
  `.vue` file and names no parser.

  vue-router's `createRouter` gets routes in a literal list. A route
  is a page when its component is a `.vue` file that the dump read,
  imported or loaded by `import()`. The page takes the name of the
  file in kebab-case, without `Page`, `Screen` or `View`. It has its
  route. Its title is its template's one heading, and its fields and
  columns are as below. The permission is the one literal permission
  that the checks named in the implementation file give. They give it
  through `beforeEach` and the route's `beforeEnter`. None or several
  are a must question.

  A template's fields are what `v-model` binds on an `input`, `select`
  or `textarea`. They are also what it binds on a component that the
  implementation file maps under `bindings.ui.components`. The mapping
  gives `package`, `component`, and `binds`: a field or a column. It
  gives `nameProperty` when a property names the field in place of
  `v-model`. The reader matches a mapped component by its tag, and by
  the module when its file imports it. It matches one used with no
  import by its name, since the framework or a global registration
  gives it. A column component's name property names a column. A
  component that no mapping names and that `v-model` binds is a should
  question. So is a name property given by a value. `$fetch` and
  `useFetch` are clients, as `fetch` is.

- `dart`: one code-facts dump of Dart source (ADR-092). `specarch
  facts dart` writes it. It runs the Dart reader `readers/dart` on the
  tracked Dart files under a committed folder. The reader parses each
  file with the analyzer package 14.4.0, pinned exactly, with
  `pubspec.lock` committed. It uses `parseString`, which gives syntax
  without resolving a package, so it reads no pub cache. It writes
  facts, not elements. The facts are these:

  - imports;
  - classes with their annotations, fields, constructors and methods
    with their parameters;
  - enums;
  - calls and instance creations, with their arguments written as
    values;
  - comparisons of a request's method, and the branch that a call is
    in;
  - reads of `Platform.environment`, and of a value named `headers`
    by an index (ADR-173).

  The reader refuses the dump in three cases. Another analyzer version
  made it. Its files are not the folder's tracked Dart files. It is
  stale. The source is one code source with `reading: parsed`. A file
  that a code generator wrote (`.g.dart`, `.freezed.dart`) prints a
  line. The reader does not read it, since it reads its input.

  go_router's `GoRouter(routes:)` gives pages. Each `GoRoute` with a
  literal path is one, with nested paths joined. Its `builder` or
  `pageBuilder` must return one widget of the files read. The page
  takes the name of the widget in kebab-case, without `Screen`, `Page`
  or `View`. The reader reads a `ShellRoute`'s routes through it. Each
  branch of a `StatefulShellRoute` is a menu entry for its first page,
  and its title is a must question. `MaterialApp`'s `home` and literal
  `routes` are pages too. `Navigator.push` can open a widget with a
  `MaterialPageRoute` and no route. That widget is a page, and the
  reader asks for its route.

  A page's title is its `AppBar`'s literal `Text`, read in the widget
  and its `State`. Its fields are what a `TextFormField` or another
  form field saves in `onSaved` (`(v) => draft.title = v`), or names
  with `name:`. A field with only a controller is a should question.
  So is a validator that the reader does not read. An empty test or a
  length check prints a line, since a page's field holds no rule. Each
  `go`, `push` and `Navigator.push` that opens a page read is a
  navigate action, and its label is a must question. A `redirect`, on
  the router or a route, is code. The question on the permission of
  every page that it covers names it. These are must questions: a path
  that is not a literal, a widget outside the files read, and a route
  declared twice. A wildcard and a parameter with a pattern print a
  line.

  A class with `@JsonSerializable` is a schema of its instance fields.
  One with `@freezed` is a schema of its factory's parameters. Each is
  a field by its Dart type: `String`, `bool`, `double`, `DateTime` as
  a date-time, `Uri` or `List<T>`. A model or an enum of the files
  read is a type too. It is nullable for `T?`. It is required unless
  it is nullable or has a default. Its default is what `@Default` or a
  field's initial value gives. One must question asks an `int`'s
  width, with every other number's. A `num`, `dynamic` and a type
  outside the files read are must questions. A `Map` keyed by `String`
  or `int` is an object whose additionalProperties is its values'
  field. A map of `dynamic` or `Object` values, or with no type
  arguments, is additionalProperties true, with a should question on
  the values. A map keyed otherwise, and a set, print a line.

  `FieldRename.snake` gives `info.wireNames: snake_case`. So does a
  `@JsonKey(name:)` that is the field's snake_case form. Any other
  name prints a line. A field that `@JsonKey` leaves out of JSON
  prints a line. An enum that a model holds is an enum. Its values are
  the `@JsonValue` strings, or its names. Each is a snake_case word,
  or it prints a line.

  Server routes are shelf_router's `get`, `post`, `put`, `patch`,
  `delete`, `head`, `options` and `all` on a `Router` that a variable
  holds. They count through a cascade or not, and under every `mount`
  of the files read. They need a literal path, and `<name>` is the
  parameter `{name}`. Server routes are also dart_frog's `routes/`
  folder, which the reader reads as a file-system router. Each file's
  `onRequest` serves the methods that it compares the request's method
  with: `HttpMethod.get` and the like. What a default branch serves is
  a must question. The reader asks for the methods of a file that
  compares none.

  A route takes the name of its handler, or of its method and path. It
  carries the must questions that extract go asks of a parsed route.
  Its permission is the one literal permission that a check gives. The
  implementation file names the check. The check wraps its handler, or
  the handler calls it in the branch of its method. Or a dart_frog
  `_middleware.dart` above it calls it. None, several and one that is
  not a literal are must questions. The question names a middleware
  that calls no check.

  The implementation file can name gates under `clientChecks`,
  `signatureChecks`, `applicationChecks`, `callerChecks`,
  `audienceChecks` and `eventWriters`. The reader finds them in the
  same places. It follows wrappers nested one in another to the
  handler. Their names are a string or a list literal. The reader
  never reads a gate as a permission check. It writes and asks each
  one as extract go does (ADR-154, ADR-159, ADR-169). A handler can
  read the Txn-Token header, in any case, by `request.headers[...]`.
  It can do so in a shelf handler's own body. Or it can do so in a
  dart_frog `onRequest`, in the branch of the method or outside every
  branch. Such a handler is the must question that extract go asks at
  its operation, in its words (ADR-173).

  Calls to another system are retrofit's `@GET` and the like under a
  `@RestApi` with its `baseUrl`. They are also dio's and http's `get`,
  `post`, `put`, `patch` and `delete` given a URL. The URL is a
  literal, `Uri.parse` of one, `Uri.https`, or an interpolation of one
  value per segment. Each call declares a dependency named after the
  host. A URL with no host, or built from other parts, is a should
  question. The reader reads a setting where `String`, `int` or
  `bool.fromEnvironment` or `Platform.environment` names it by a
  literal. It has its type and its `defaultValue`. The reader writes
  it as extract javascript writes one.

- `tests`: existing test scripts and test sheets, complete or not
  (ADR-235). These are Gherkin feature files (`.feature`), and test
  sheets in CSV, TSV or Excel. They are one or more files in one
  repository. Each is a document source under its file's name. The
  tree cites a feature file by line, and a sheet by the row's range.

  Each Scenario or Example of a feature file is a test. Its Given
  steps are its given, after the Background's; a Rule's own come after
  the Feature's. Its When steps are its when, and its Then steps are
  its then. And and But continue the step before. A doc string or a
  table row joins its step. A Scenario Outline is one test per row of
  its Examples blocks. The reader reads each block under its own
  header row, and writes the row's values in for the placeholders. A
  placeholder can have no column in the row, or a blank one. Then the
  step keeps its text, and it is a must question on that key. A blank
  cell can be an empty value on purpose, or one left out.

  Each row of a sheet that holds any text is a test. The reader finds
  its columns by the header row's words:

  - an ID and a title: its name;
  - the operation or endpoint that it exercises;
  - a precondition: its given;
  - test data, written into its given;
  - steps: its when;
  - an expected result: its then;
  - a type: positive or negative.

  A table whose header names none of a title, steps, an expected
  result, a precondition or test data gets a line. The reader does not
  read it. A test takes the name of its title in kebab-case. When an
  earlier test took that name, the test takes the first free one of
  `-2`, `-3` and on. Its level is `system`. Its scenario is `red` when
  the script says negative, or the expected result names a refusal or
  an error. Otherwise it is `golden`. It is `origin: inferred`. Its
  `why` says where it was read, and why it has that level and that
  scenario. It cites its line or row, with the test as the script
  writes it.

  A script names its subject in its own words. So each test has a must
  question for its subject, which blocks the whole test. The question
  names the request that the script names (such as `POST /notes`),
  when it names one. There is one must question for each part that the
  script leaves out, and each one blocks that key. The parts are the
  given (no precondition or test data), the step and the expected
  result. Each part that an Outline's placeholder leaves unfilled also
  gets one. A test never gets a part that the script does not say.

Every reader follows these rules:

- The tree's root tracks origin. The code readers declare one code
  source for the repository read, under `--source-key` (default
  `code`). Its `edition` is the full hash of the commit read. Its
  `url` is the repository's folder relative to `--out`. Clauses are
  paths from the repository's root. Its `reading` says how the reader
  read it (ADR-075). It is `printed` for router, database and
  permissions, which read a list that the running system printed. It
  is `parsed` for go, swift, javascript and dart, which read the
  source itself.
- Every element is `origin: stated` and cites where it was read. A
  test that `tests` reads is `origin: inferred`, since the reader
  infers its scenario and level from the script, and it cites it too.
  What the surface does not say is a question, never a value. Examples
  are a constraint's message, which no catalogue holds, and a check
  that the expression subset cannot say. Others are an operation's
  summary and responses, a path parameter's values, and a permission's
  description, which no route table holds. Another is a role's
  description, which no permission table holds. A tree with a question
  also declares the stakeholder `system-owner`, inferred, for the
  question to name.
- A question's pointer resolves in the tree that the reader writes.
  The reader asks at the place that an element would have had, and it
  can then leave the element out. So as the tree is written, the
  reader cuts each pointer to the deepest element that the tree has.
  At most one missing key stays under it: the one that the question is
  about. When the element itself is not written, the reader cuts the
  pointer to its section. Two blocks of one question cut to one
  pointer are one. The tree that `merge` writes follows the same rule.
  A tree that a reader writes passes `validate` on its own, with no
  error, since `merge` checks each tree before it merges it.
- What a reader cannot hold prints a line, and it is also a could
  question in the tree (ADR-065). So it is a problem like any other,
  and it reaches the problems file. It is a decision for
  `system-owner`, and its question is the line's text. It blocks the
  element that it is about. When no such element is written, it blocks
  the section that the element would be in. It cites where the source
  says it: as `path:line` when the reader knows the line, a BPMN
  file's element, or a page schema's key. So the problems file places
  its note on that line of the source. Otherwise it cites the clause
  that the reader cites its elements by. That is a table, a route, a
  role, a section of a document, an operation or a component schema. A
  must question of the reader can already ask for it ("asked for
  instead"). Then the reader writes no could question, since both
  would ask one thing. The could questions are numbered after the
  reader's own, in the order of the lines.
- The commit read is the newest of the commits that last changed
  each path read. So a commit elsewhere leaves the output as it was.
  Git runs in the repository that holds the path, or a submodule's own
  when the path is in one. The reader reads only tracked files. It
  refuses a path with changes not committed, or with files that are
  neither tracked nor ignored. It also refuses a shallow clone.
- A dump made from code names the commit and the path that it was
  made from, and it is itself committed. That commit is its edition.
  The reader refuses as stale a dump whose commit is not the last
  change to that path.
- A dump can be committed outside the code's repository (ADR-098).
  It then names, as `repository`, the folder of the code's repository,
  from the root of the repository that holds the dump. That folder
  must be a gitlink there. The commit that the gitlink records is the
  reference. The path is then from the code's repository's root. The
  dump is stale unless its commit is the last change to the path at
  the reference. The refusal names the dump's commit, that last change
  and the reference. The code's checkout must be a full clone with
  nothing uncommitted under the path, and it must hold the reference's
  files there. The reader refuses a folder that is no gitlink, one not
  checked out, and a reference that the code's history does not hold.
  The edition and the `url` are the code's repository's. So the output
  equals that of the dump committed beside the code, byte for byte.
  The reader reads a dump without `repository` as one committed beside
  the code. Every dump script writes it by itself when the dump file
  is in another repository than the code's.
- The same sources at the same commit give byte-identical output.
  Objects are in the order of their names. Nothing depends on the
  date, the clock, the working folder or the user's git configuration.
- The reader reports a file whose text says that it is generated
  from another source and must not be edited. So the other source is
  read too.
- The tree says `specarch: "0.2"`, and it carries the tests that
  `specarch derive` writes for it. A draft goes under
  `tests/<name>/test.yaml` when no open must or should question holds
  up its subject and its name is free. `tests` is listed among the
  stages when one is written. A draft comes from what the reader read
  and nothing else. So its given, when and then are the derivation's
  words, for a reviewer to complete. A subject that a question holds
  up gets none. The validator warns for it until the question is
  answered (ADR-055).

## Arguments

- `<source>` (required): The surface to read: `outline`, `database`, `router`, `documents`, `tables`, `openapi`, `permissions`, `pages`, `workflows`, `gateway`, `systemd`, `go`, `swift`, `javascript`, `dart` or `tests`.
- `<paths>` (required; one or more): What to read it from. For outline, files or folders in one repository. For database, one catalogue dump. For router, one route table. For documents, one Markdown, PDF, Word (.docx), PowerPoint (.pptx), Excel (.xlsx) or email (.eml) file. For tables, one or more CSV (.csv), TSV (.tsv, .tab) or Excel (.xlsx) files of one register. They can be of several registers when no template or instructions are given. For openapi, one OpenAPI document. For permissions, one permission table. For pages, one file-system router's root folder, such as app, pages or server. For workflows, one BPMN 2.0 XML file, or with --table one workflow table. For gateway, one gateway table. For systemd, one or more .service and .timer unit files in one repository. For go, files or folders of Go source in one repository. For swift, javascript and dart, one code-facts dump. For tests, one or more Gherkin feature files (.feature) and test sheets in CSV (.csv), TSV (.tsv, .tab) or Excel (.xlsx), in one repository.

## Options

- `--out <out>` (required): The folder the specification is written into; it becomes the specification's root folder.
- `--implementation <implementation>`: For go, swift, javascript and dart, and for pages with --facts: an implementation file. Its `bindings.http.permissionChecks` name the project's permission checks, through which the reader reads routes' permissions. Its `clientChecks`, `signatureChecks`, `applicationChecks`, `callerChecks`, `audienceChecks` and `eventWriters` name its gates. For pages, with or without --facts, its `bindings.ui.schemaFile` names the file that holds a page's schema.
- `--facts <facts>`: For pages: a code-facts dump of JavaScript and TypeScript. specarch facts javascript makes it of a folder that holds the router's folder. The reader reads the Next.js files' code through it.
- `--routes <routes>`: For permissions, a route table of the same repository, made by tools/routes/dump-routes.sh, whose routes are written with the permission the permission table's rules give each.
- `--language <language>`: For documents and tables: the language of the document or the registers, as a BCP 47 tag. The reader reads the vocabulary that SpecArch ships for it. With --vocabulary, the file's language must be this one.
- `--vocabulary <vocabulary>`: For documents and tables: a vocabulary file (docs/vocabularies.md). The reader reads the document, or the registers' instructions, by its words. Use it for a language that SpecArch ships none for, or for a project's own words.
- `--given-outside`: For documents, marks the source givenOutside, a document the system's owners gave to parties outside, so that merge gives its promises their priority.
- `--entity <entity>`: For tables, the entity every file given is a register of, in PascalCase, in place of the name each file's sheet or file name gives.
- `--template <template>`: For tables: the register's template. It is a CSV, TSV or Excel file that holds the header row alone. Or it is a workbook that holds that sheet and, beside it, the instructions as a table of fields. Its columns are the fields, stated. Its sheet names the register when --entity is not given.
- `--instructions <instructions>`: For tables: the register's instructions. It is a CSV, TSV or Excel file that holds a table of fields (Field, Type, Required, Sensitivity, Description and Values). Its rows state each column's type, whether it is required, its sensitivity, its description and its allowed values.
- `--implementation-out <implementation-out>`: For database, go and gateway: a new YAML file into which the reader writes what it knows of the implementation. It is an implementation fragment, not a whole implementation file. For gateway, it holds the deployment of the environment that the table's addresses were resolved in. It has a server per forwarded service and the value of each setting (ADR-142). For database, it holds each entity's table as its target and its plain indexes, each citing the catalogue (ADR-121). The target names the table alone, since the entity names its schema as its namespace (ADR-265). It names the schema too only where that name is not in snake_case. For such a target, generate sql stops with exit status 1 until a person answers the question about the namespace. For go, it holds the table of each entity as extract database writes it, without its indexes, citing the declaration. It also holds each operation's handler as its target. Under handler, it holds the record of what the handler does, function by function, with its steps and its source at the commit read (ADR-144). The mappings go into an implementation file of the specification under mappings.
- `--table`: For workflows: read the file as a workflow table (ADR-118), in place of BPMN 2.0 XML. tools/workflows/dump-workflows.sh wrote it around the project's printer, for definitions in a format of the project's own.
- `--source-key <source-key>`: The key of the source in the written tree. When it is not given, it is code for the code readers, and the file's name in kebab-case for documents and openapi.
- `--dry-run`: Read the source and write nothing. Print each file of --out and the implementation fragment that it would write, as would write <path>. The derived tests and the problem marks are included.

## Reads

- `{paths}`: The surface being read.

## Writes

- `{implementation-out}`: For database and go with --implementation-out: the implementation fragment. Its first lines are a comment that names the dump or the paths, the commit read, and the source that its mappings cite.
- `{out}/`: The as-built specification tree, with the draft tests that derive writes for it under tests/. A `# specarch-problem:` line above its entry marks each problem that validate finds in it and each open question, as document problems marks a fragment (ADR-066).

## Standard output

One line naming the commit read and the paths it was the last change
to; one line per count, saying what was counted and how; one line per
object the specification could not hold, naming it, saying why and
naming the question that asks about it; for documents and tables with a
vocabulary named, one line naming its language and file; for tables, one line per CSV or TSV
file naming the dialect read (the encoding, the line ends, the
delimiter and whether fields are quoted), one per workbook naming
its sheets, one per template and per table of fields naming its
range, and one per entity naming its fields, rows, files and
candidate keys; one line naming a dialect
the reader reads, or a document read as what the running system
printed; one line per file that imports a library the reader knows
and gives nothing it reads; one line per gate on a setting, naming
the check and the setting, and per check skipped for a kind of
caller, naming the check and the kind, with, given the routes, one
counting the operations it guards; for permissions with rules, one line
counting the permissions and implications the rules give, one per
set of patterns whose names meet, and with --routes one naming the
route table's commit and one per rule no route reaches; for
database with --implementation-out, one line counting the mappings
and indexes written into the fragment; for go, one line counting the
handlers followed, the functions reached, the calls not followed
and the questions the handler walk asked, which the line counting
what was written leaves out since it comes before the walk,
with --implementation-out one counting the handler records written
and one counting the mappings of tables written,
with --implementation and a layout in that file, one counting the
layout entries read and their dependencies within the module, and
one per package of the module that files of an entry import and
that no entry holds, naming the package, the entries that import it
and the entry to add,
and with --implementation one counting the handlers unchanged,
changed, not recorded and recorded for an operation the source does
not register, then per changed handler its functions' lines and
step lines added and removed and per record of a gone operation one
line (ADR-144); for go, swift, javascript, dart and
pages with --facts, one line naming the checks the implementation file
names; for pages given an implementation file that names a page's
schema file, one line naming it; for pages with --facts, one line naming the dump, one per
middleware file saying what it covers and checks, and one counting
the server actions; one line per file that says it is
generated from another source; and the derivation's lines: one
counting the draft tests written, one per subject whose drafts an
open question holds up, naming the questions, and one per draft not
written because its name is taken.

## Standard error

A usage message on a usage error, and the reason a source could not be read.

## Exit status

- 0: the specification was written.
- 1: the surface could not be read as the source expects. A dump does not parse or is stale. Or a dump's repository is no gitlink of the repository that holds it, or is not checked out. Or that repository pins a commit that its history does not hold. Or the checkout under the path is not the pinned commit's. Or another parser version made a code-facts dump. Or the files of a code-facts dump are not the tracked files that the reader reads in its folder. Or, for pages, the folder of the dump does not hold the router's folder. Or a route table lists a method and path pair twice. Or a permission table lists a grant, a rule or a gate twice. Or it holds a gate with no check, with both a setting and a kind of caller or neither. Or a gate is skipped for a kind other than client. Or a table names a matcher the reader does not know, or holds a rule without one of its four keys. Or a vocabulary does not parse, lacks a key or holds one it does not have. Or it gives a number, a duration or a language tag in another form. Or it lists one word twice in a list or in two lists of one group. Or the route table from --routes is from another repository than the permission table. Or it is from a commit on another line of history than that table's commit. Or a router root gives one route twice or holds no page. Or a path has changes not committed or untracked files, is a shallow clone, or is outside a git repository. Or a document is not Markdown, PDF, Word, PowerPoint, Excel or an email message by its extension. Or it does not parse as its format, or is a PDF encrypted with a password. Or a data file given to tables is not CSV, TSV or Excel by its extension, or is not UTF-8. Or it has lone CR line ends, two delimiters that fit equally or a quote not closed. Or it does not parse as a workbook, holds no row or has a header row with no cell with a value. Or a register gives no entity name. Or a template or instructions have no such table or have two tables of fields. Or a template has two register sheets, or a run of several registers gets a template or instructions. Or a file is not an OpenAPI 3.0 or 3.1 document, or not BPMN 2.0 XML with a process. Or a workflow table does not parse, is stale, lacks a key of the format or holds another. Or it names a step kind other than approval, operation or other. Or it lists a workflow twice, or gives a workflow, a step or a form field no name. Or a gateway table does not parse, is stale, lacks a key of the format or holds another. Or it gives a row no value or a value twice, or names a gateway or a claim that is no name. Or a file given to systemd is not a unit ending in .service or .timer. Or an implementation file does not parse as YAML. Then: Read the reason on standard error; commit or remove the changes, remake a stale dump with specarch facts, or correct the source it names, then run it again.
- 2: usage error. Or this build does not offer the source. Or a source other than go, swift, javascript, dart or pages gets --implementation. Or a source other than pages gets --facts, or a source other than permissions gets --routes. Or a source other than documents gets --given-outside. Or a source other than documents or tables gets --language or --vocabulary. Or a source other than tables gets --entity, --template or --instructions. Or --entity is no PascalCase name, or tables gets --source-key with more than one file. Or tables gets two files of one name, or a source other than workflows gets --table. Or a source other than database, go or gateway gets --implementation-out. Or --implementation-out names a file that exists or whose name does not end in .yaml. Or a language is not a BCP 47 tag. Or a language that SpecArch ships no vocabulary for comes without --vocabulary. Or --language is not the vocabulary's own, or there is more than one permission table. Or a path could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
