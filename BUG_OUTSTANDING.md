# Outstanding bugs

Open bugs, one entry per bug, each as `BUG-NNN — <title>` with what was
seen, what was expected and how to repeat it. The next free number is
BUG-126. When the fix is on `main`, with `Fixes BUG-NNN` in its commit
message, the entry moves to `BUG_HISTORY.md` with the fixing commit.

## BUG-072 — Open Dependabot alert for minimatch in the library lending example's web lock

- Reported: 2026-11-03 by the owner, from the repository's security tab (alert 100), against 1.5.0
- Waiting on: eslint-plugin-react, eslint-plugin-import and eslint-plugin-jsx-a11y taking minimatch 11

Dependabot alert 124 (medium, GHSA-g3hv-75wg-m249, denial of service through
globparts amplification) is open for `minimatch` in
`examples/library-lending/web-nextjs/pnpm-lock.yaml`. The advisory covers
every version below 11.0.1. So both copies in the lock are in it: 10.2.6 and
3.1.5. `@typescript-eslint/typescript-estree` holds 10.2.6. `eslint`,
`@eslint/eslintrc`, `@eslint/config-array`, `eslint-plugin-import`,
`eslint-plugin-react` and `eslint-plugin-jsx-a11y` hold 3.1.5. Every one is
a lint-time tool of the example. None is in the built screens.

Expected: no open alert.

To repeat: `gh api 'repos/SpecArch/specarch/dependabot/alerts?state=open'`. GitHub withdrew alert 100 (`HTTP 410`) and shows the same advisory as alert 124.

Why it stays open: no released version of three plug-ins takes minimatch 11.
These are `eslint-plugin-react` (7.37.5), `eslint-plugin-import` (2.32.0)
and `eslint-plugin-jsx-a11y` (6.10.2). Each asks for `^3.1.2`. minimatch 11
has no default export, and those plug-ins call the package itself as a
function. So a pnpm override to 11.0.4 breaks any of their rules that has a
glob option. `react/no-danger` with `customComponentNames` failed with
`TypeError: minimatch is not a function`
(`eslint-plugin-react/lib/rules/no-danger.js:83`). On 2026-11-04, the owner
chose to leave minimatch as it is until those three plug-ins take minimatch 11.
Then move the lock to it and close this entry.

## BUG-109 — check: the derived name of a check constraint holds the schema that the mapping names

- Reported: 2026-12-30, found while fixing BUG-108

A type row or a soft delete gives a column a check with a derived name,
`ck_<table>_<column>`. When the entity has no `namespace` and its mapping
names the schema, as `table public.copies`, the name holds the schema too. So
`specarch check` looks for `ck_public.copies_label` and reports
`check_not_in_database`. It also reports the real check as
`check_not_specified`. The names are made in `internal/gensql/gensql.go`
(`fieldColumn` and the soft delete in `table`) and in
`internal/gensql/valueobjects.go`.

Expected: the name is made of the table's own name, `ck_copies_label`, as
point 2 of ADR-265 says.

To repeat: in `spec/tests/check-catalogue-mapped-schema`, give the field
`label` an `enum` and run the case. The error names `ck_public.copies_label`.

## BUG-111 — gaps --next: a question with no kind gives the text (must, )

- Reported: 2026-12-30, found while fixing BUG-110

`specarch gaps --next` writes the priority and the kind of the question in
parentheses. For a question with no `kind`, it writes `(must, )`, with nothing
after the comma. For a question with a `certainty` too, it writes
`(must, , suspected)`. `NextText` in `internal/generate/next.go` makes this
text itself. The documents do not have this fault.

Expected: only the keys that the question has, `(must)`.

To repeat: `specarch gaps --next
spec/tests/document-questions-question-no-kind/project`. The first line of the
question ends with `Q-1 (must, )`.

## BUG-114 — generate sql: a MariaDB column loses its default when a migration writes its type again

- Reported: 2026-12-30, found in the review of the fix of BUG-112

On MariaDB, a change of the type of a column, or of whether it can be NULL, is
`ALTER TABLE ... MODIFY` with the whole definition of the column. `alterType`
in `internal/gensql/diff.go` writes the type and `NULL` or `NOT NULL`, and no
`DEFAULT`. MariaDB then drops the default of the column. No warning says so,
and the snapshot still records the default, so no later migration sets it. An
insert without the column is then refused, or stores NULL.

Two defaults that a migration sets itself in the expand file have the same
fault, because a `MODIFY` after them drops them. One is the `currentTime`
default of a snapshot before type-rendering 1.4.1 (`diffField`). The other is
the default of a typed enum (`diffTypedEnum` in `internal/gensql/enums.go`),
when the contract file writes the column again.

The default of an enum with a backslash waits for the contract file (ADR-269).
When the expand file writes that column again, its `MODIFY` drops the old
default. So the column has no default between the two files.

Expected: the column keeps its default after each migration file.

To repeat: in a MariaDB project with a first migration, take a field with a
`default` out of `required` and run `specarch generate sql`. The next
migration holds `MODIFY <column> <type> NULL` with no `DEFAULT`.

## BUG-122 — generate sql: Oracle refuses the table of a date, a time or base64 with a default

- Reported: 2026-12-30, found while fixing BUG-117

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

## BUG-123 — extract go: generate sql repeats the namespace in the name of a table

- Reported: 2026-12-30, found while fixing BUG-106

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

## BUG-124 — extract database: the reason for an index leaves out three things that make it not plain

- Reported: 2026-12-30, found while fixing BUG-107

`specarch extract database` says that an index which is not plain "has an
expression, a condition, an order, included columns or a method other than
btree". Such an index can have none of them. An index with a collation, as
`(label COLLATE "C")`, an operator class, as `(label text_pattern_ops)`, or a
storage parameter, as `WITH (fillfactor='70')`, is not plain either, and gets
the same reason. The text is in `table` in
`internal/extract/database.go`.

Expected: the reason names what the index has.

To repeat: dump a database with
`CREATE INDEX notes_by_label ON notes (label text_pattern_ops);` and run
`specarch extract database` on the dump.

## BUG-125 — generate sql: a table or a namespace whose name is a keyword of SQL gets no quotes

- Reported: 2026-12-30, found while fixing BUG-107

`specarch generate sql` writes the name of a table and of its namespace
without quotes. For an entity `UserOrder` with the namespace `user` and the
table `order`, it writes `CREATE TABLE user.order (` and
`CREATE INDEX ix_order_placed_on ON user.order (placed_on);`. PostgreSQL
refuses this: `syntax error at or near "user"`. The generator gives no
warning. A mapping of `specarch extract database` can hold such a name,
because a database can have such a table.

Expected: SQL that the database accepts, or a problem at the entity that names
the keyword.

To repeat: give an entity `namespace: user` and its mapping
`target: table order`, and run `specarch generate sql`. Then run the migration
on PostgreSQL.
