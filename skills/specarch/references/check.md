# specarch check

```
specarch check <specification> [--allowlist <allowlist>] [--since <since>] <dumps>...
```

Compare a specification with the dumps of the running code, for a CI gate.

Reads one specification and the dumps of its code. It reads each dump
with the reader that `specarch extract` uses for it, after the same
checks of the commit it names. It prints every difference between the
two as a problem at its entry. These are the gates of
`docs/sync-gates.md` in one verb (ADR-124). The specification must
pass validate. It refuses a specification with errors, as generate
refuses it.

The key that names its format tells the kind of a dump. `routeTable`
names a route table, and `permissionTable` a permission table.
`catalogue` names a catalogue dump, and `gatewayTable` a gateway
table. Its extension tells a register file: `.csv`, `.tsv`, `.tab` or
`.xlsx`. The merge's own matching compares each one:

- A route table: it matches an operation by its method and path. An
  operation of the specification that the router does not serve is
  `operation_not_served` at the operation. A route that the
  specification does not name is `route_not_specified` at the route in
  the dump. The route table writes a path parameter as `{name}`,
  whatever the router's own syntax. No other normalisation occurs, so
  `{id}` and `{loanId}` are two paths. Where both have the operation,
  a permission that differs is `operation_permission_differs`. This
  includes one of them naming no permission. An operation whose
  permission is `public` checks none, as the route table prints a
  route open to everyone. Under `bindings.http.listRoutes`, POST also
  serves each list that GET serves, at its twin's path, with its
  permission. It does not compare an operation that another
  stakeholder owns.
- A permission table: it matches a grant by its role and permission.
  The permissions that each side's grants imply widen those grants,
  through the specification's `implies`. It reads a role's and a
  permission's name as the permissions reader reads them. A role is in
  capitals under `info.roleNames`, and a privilege follows ADR-076. A
  grant of `public` is no grant, as the reader has it. A grant of the
  specification that the table does not hold is `grant_not_in_code` at
  the role. A grant of the table that the specification does not hold
  is `grant_not_specified` at the grant in the dump. It does not
  compare the table's gates: the caller context designs what a caller
  of each kind may do.
- A catalogue dump: it matches a table by its name and a column by
  its table and name. The specification's tables and columns are the
  ones that `specarch generate sql` writes for PostgreSQL through the
  implementation file. They include every entity except the ones
  another stakeholder owns. Some differences are exact, so they are
  failures. A table or a column that only one side has is
  `table_not_in_database`, `table_not_specified`,
  `column_not_in_database` or `column_not_specified`. A column's type
  differs as `column_type_differs`. It compares the type as PostgreSQL
  spells it, so `VARCHAR(10)` is `character varying(10)`, and
  `character(10)` differs from it. Its nullability differs as
  `column_nullability_differs`. Whether the database draws its value
  from an expression differs as `column_generated_default_differs`;
  the type-rendering idiom names that expression for a generated
  default. The primary key's columns in order differ as
  `primary_key_differs`. It matches a foreign key by its columns, with
  the table and the columns it refers to and its action on delete
  (`foreign_key_not_in_database`, `foreign_key_not_specified`,
  `foreign_key_differs`). It matches a unique constraint by its
  columns (`unique_not_in_database`, `unique_not_specified`). It
  matches a check constraint by its name (`check_not_in_database`,
  `check_not_specified`). It matches a plain index that the mapping
  lists by its name, with its columns in order
  (`index_not_in_database`, `index_differs`). Other differences are
  reports: it prints them as warnings, never as failures. This follows
  the gates' rule that a gate compares only what it can derive
  exactly. One report is the text of a check that both sides name,
  where it differs, since the database rewrites it
  (`check_expression_differs`). The other is an index that the mapping
  does not list, plain or not (`index_not_listed`). It does not
  compare a partition, as a table that the specification does not hold
  or by its own constraints and indexes. Its rows are its table's, and
  it compares that table. An index of a partitioned table is a plain
  index like any other; the catalogue prints it with `ON ONLY`
  (ADR-128).
- A gateway table: it matches the specification's gateway of the
  table's name, in camelCase as `specarch extract gateway` writes it.
  It matches a forward by its value (ADR-142). A forward of the
  specification that the table does not hold is `forward_not_served`
  at the forward. A row of the table that the specification does not
  hold is `forward_not_specified` at the row in the dump. Every row is
  so when the specification declares no gateway of that name. A
  forward whose value the table holds and whose dependency differs
  from the row's is `forward_differs` at the forward. A claim that
  differs is `claim_differs` at the gateway's claim. The row's
  dependency is its name, as `specarch extract gateway` writes it. A
  row with no name gives one made from its value, which is a guess. So
  a forward that differs on it is a report, a warning that never
  fails, as the extract asks a could question for that name.
- A register file: it matches the entity that the sheet names in
  PascalCase. For a CSV or TSV file, the file's name names it, as
  `specarch extract tables` names it (ADR-215). It reads the file as
  that reader reads it, without a commit, since a data file names
  none. A register whose entity the specification does not declare is
  `register_not_specified` at the file's first cell. It matches a
  column to a field by its header in camelCase or by a field's title.
  A column that no field has is `register_column_not_specified` at its
  header cell. A field that the file has no column for is
  `register_column_missing` at the field. That is a report when the
  field is not required. The next findings are each at the cell. In a
  CSV or TSV file the cell is its line and column, and in a workbook
  its row and column. A blank in a required field's column is
  `register_blank_required`. A value outside the field's enum, its own
  or the one it refers to, is `register_value_not_in_enum`. A value
  that does not read as the field's type is
  `register_value_not_of_type`. The types are an integer, a number, a
  boolean, a decimal, a date, a date-time, an email address and a
  UUID. An `int32` integer has 32 bits. A value in a row beyond the
  header's columns, which no field takes, is
  `register_value_beyond_header`. An id names the entity, the field
  and the cell (`Loan.status C5`), so it stays the same while the row
  stays.

It prints each problem in validate's form: the file, line and column
of the entry, the severity, the pointer, the rule and the message.
Each problem ends with its id in brackets. The id is the rule and what
the difference is about, from the matching (`POST
/loans/{loanId}/renew`, `members.phone_number`, `desk-staff
loans.read`). So an id stays the same when the entry moves to another
file. A difference in the dump only is at the dump file's line of the
entry. A difference about the specification's entry is at that entry.

The allowlist names the differences that a team knows of and has not
settled yet. It holds one id per line, as check prints it between the
brackets. It skips a line that starts with `#` and an empty line. It
counts a difference that the allowlist names and does not print it. A
line can be about a format of dump that the run compares. When no
failing difference matches it, the line is `allowlist_stale` at that
line. This includes a line that names a report, since a report never
fails. A line that repeats one above it is also `allowlist_stale`, and
so is a line whose rule is none of check's. A line about a format that
the run does not compare belongs to another run, and it skips that
line. So one allowlist serves a gate per dump. With `--since`, it
reads from git the allowlist as the given commit holds it. A line that
the commit's allowlist did not hold is `allowlist_added` at that line,
so the list only shrinks. When the commit holds no allowlist, the gate
is being turned on. A line says so, and no line is `allowlist_added`.

## Arguments

- `<specification>` (required): The specification folder, with the implementation file the catalogue is compared through.
- `<dumps>` (required; one or more): The dumps to compare it with. Each is a route table, a permission table, a catalogue dump or a gateway table, committed beside the code it came from. Or it is a register file (CSV, TSV or Excel), compared with the entity of its name.

## Options

- `--allowlist <allowlist>`: The file of the differences the team knows of, one id per line.
- `--since <since>`: A git revision, such as the commit a change is made on top of; the allowlist may hold no line the revision's allowlist did not. Only with --allowlist.

## Reads

- `{specification}`: The specification and its implementation files.
- `{dumps}`: The dumps, read with their readers at the commit each names.
- `{allowlist}`: The allowlist, and with --since the allowlist as that revision holds it.

## Standard output

One line counting the dumps compared, the differences that fail, the
ones the allowlist names, the reports and the allowlist's lines that
fail; a line when --since names a commit that holds no allowlist;
then one problem line per difference, report and allowlist line, in
the order of their files, lines and ids.

## Standard error

A usage message on a usage error, and the reason a dump, the specification or the allowlist could not be read.

## Exit status

- 0: every difference is a report or one that the allowlist names. Every line of the allowlist names a difference and was there at --since.
- 1: a difference that the allowlist does not name. Or a line of the allowlist names none, repeats one or was added since --since. Or validate reports an error in the specification. Then: Change the specification or the code until the difference is gone, or name a difference that is meant in the allowlist, then run it again.
- 2: usage error. Or check could not read a dump, the specification or the allowlist. Or a dump has no format that check reads, or its reader refuses it. Or a catalogue dump has no implementation file to compare it through. Or that file has tables that check cannot write for PostgreSQL. Or git does not know a revision. Then: Read the reason on standard error; remake a dump that cannot be read with specarch facts, or correct the command line or the path it names, and run it again.
