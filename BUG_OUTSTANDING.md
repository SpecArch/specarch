# Outstanding bugs

Open bugs, one entry per bug, each as `BUG-NNN — <title>` with what was
seen, what was expected and how to repeat it. The next free number is
BUG-158. When the fix is on `main`, with `Fixes BUG-NNN` in its commit
message, the entry moves to `BUG_HISTORY.md` with the fixing commit.

## BUG-130 — generate sql: two texts that differ only in their emoji are equal on SQL Server

- Reported: 2026-12-30, found while fixing BUG-128

The default collation of SQL Server, `SQL_Latin1_General_CP1_CI_AS`, gives a
character outside the basic plane no weight. So it compares two different emoji
as equal. A unique constraint then refuses the second one: `Msg 2627`,
`Violation of UNIQUE KEY constraint`. A foreign key accepts a text of 19 emoji
for a key of 20. The generated table names no collation, and the generator gives
no warning.

Expected: a unique constraint accepts two different texts, or a problem at the
constraint says that the collation of the database decides.

To repeat: make a table on SQL Server 2022 with a unique `NVARCHAR(40)` column.
Insert the emoji U+1F600, and then the emoji U+1F4D7.

## BUG-137 — generate sql: Oracle refuses the table of a duration in weeks, in months or of 100 days with a default

- Reported: 2026-12-30, found while fixing BUG-122

On Oracle, the default of a duration that has no enum is the text of the design
in a column `INTERVAL DAY TO SECOND`. A run on Oracle Database Free 23.9 gives:

| Default | Oracle |
| --- | --- |
| `P7D`, `PT36H`, `P99D`, `PT0.5S`, `P1DT2H` | accepted, the right value |
| `P1W` | ORA-01867 |
| `P1M` | ORA-01867 |
| `P100D` | ORA-01873 |

Expected: `P1W` is a literal of the column, seven days, as an enum has it
(ADR-268). A default that the column cannot hold is an error at the field.

To repeat: give a `duration` field without an enum the default `P1W`, run
`specarch generate sql` for Oracle, and run the expand file.

## BUG-138 — generate sql: an Oracle session with a decimal comma refuses the default of a decimal

- Reported: 2026-12-30, found while fixing BUG-122

On Oracle, the default of a `decimal` field that has no enum is a text,
`NUMBER(5,2) DEFAULT '1.50'`. Oracle reads the text by the settings of the
session. In a session with `NLS_NUMERIC_CHARACTERS = ',.'` it gives ORA-01722.

Expected: a number, `DEFAULT 1.5`, as an enum has it (ADR-268).

To repeat: run `ALTER SESSION SET NLS_NUMERIC_CHARACTERS = ',.'` on Oracle, then
a table with that default and an insert that takes it.

## BUG-139 — generate sql: the default of base64 is wrong on PostgreSQL and MariaDB, and SQL Server refuses it

- Reported: 2026-12-30, found while fixing BUG-122

The default of a `byte` field that has no enum is the base64 text of the design.
The engines do not decode it. A run on each engine with the default `AQI=`, which
is the bytes 01 02, gives:

| Engine | Column | Result |
| --- | --- | --- |
| PostgreSQL 17.6 | `BYTEA` | the row holds 41 51 49 3D, the letters of the text |
| MariaDB 11.4.5 | `LONGBLOB` | the row holds 41 51 49 3D |
| SQL Server 2022 | `VARBINARY(MAX)` | the table is refused, Msg 257 |

Expected: a literal of the column, as an enum has it (ADR-268) and as Oracle has
it (ADR-273). A table of an older generator gets the default again.

To repeat: give a `byte` field without an enum a default, run
`specarch generate sql` for the engine, run the expand file, and insert a row
that takes the default.

## BUG-140 — The seed data, sqlc, scripts, deploy and dxlib outputs write a keyword name without quotes

- Reported: 2026-12-31, found while fixing BUG-125

`specarch generate sql` writes a name such as `order` in the quotes of the
dialect (ADR-274). The other generators that write SQL do not. Their
statements name the same table as `order`, and the engine refuses them with a
syntax error. The cause is read from the code:

| Target | What has no quotes |
|---|---|
| `seed` | the table and the columns of each `INSERT` |
| `sqlc` | the table and the columns of each query |
| `scripts` | the table and the columns of each script |
| `deploy` | the role in `CREATE ROLE` |
| the dxlib tables | the name of the table and of the view |

Expected: SQL that the engine accepts, as `generate sql` writes it.

To repeat: give an entity the mapping `target: table order` and a seed row, and
run `specarch generate seed`. Then run the output on PostgreSQL after the
migration.

## BUG-143 — generate sql: more digits of an indexed decimal fail on SQL Server

- Reported: 2026-12-31, found while fixing BUG-129

More digits in the `precision` of a decimal field make the column wider in the
expand file, with `ALTER TABLE ... ALTER COLUMN`. SQL Server refuses this step
while a unique constraint, a plain index or a filtered index reads the column:
`Msg 5074`. A run on SQL Server 2022 shows it from `DECIMAL(5,2)` to
`DECIMAL(9,2)`. It accepts the step for a wider text under a unique constraint
or a plain index. The generator gives no warning.

Expected: the expand file drops what reads the column first and adds it again,
as it does for a wider text under a filtered index (ADR-271).

To repeat: give a SQL Server project a `decimal` field with `precision: 5` and a
unique constraint. Run `specarch generate sql`, change the `precision` to 9, and
run it again. Then run both migrations.

## BUG-144 — generate sql: a unique encrypted field that becomes optional takes one NULL on SQL Server

- Reported: 2026-12-31, found while fixing BUG-129

An encrypted field with `lookup: hash` and a unique constraint goes from
required to optional. The expand file makes the column and its hash column
nullable, and leaves the unique constraint. A unique constraint of SQL Server
takes one row with NULL, so the server refuses the second one: `Msg 2627`. A
first migration writes a filtered index there. The generator gives no warning.
The cause is read from the code. A field that is not encrypted had the same
fault (BUG-142).

Expected: the filtered index of a first migration, or a warning at the field, as
for such a field that becomes required (BUG-135).

To repeat: give a SQL Server project a required text field with
`atRest: encrypted`, `lookup: hash` and a unique constraint. Run
`specarch generate sql`, make the field optional, and run it again.

## BUG-152 — gaps --next: a decidedBy of the wrong form is reported as missing

- Reported: 2027-01-02, found while fixing BUG-151

For an open question whose `decidedBy` is a list or a mapping, and not one
role name, `specarch gaps --next` prints `- Decided by: no role named
(decidedBy missing)`. The key is there, so `missing` is not exact. The
documents name the wrong form (BUG-151). The cause is read from the code:
`internal/generate/next.go` keeps only the text of `decidedBy`, which is empty
for a list.

Expected: the line names the wrong form, as the documents do.

To repeat: write `decidedBy: [clerk, owner]` at the open question that
`specarch gaps --next` gives, and run it.

## BUG-154 — extract go: a go.mod in a folder below can be read as the one of the module

- Reported: 2027-01-03, found while fixing BUG-149

`specarch extract go` takes the module path and the folder of the module from
the first `go.mod` of the files it reads, in the order of their paths
(`parse` in `internal/extract/golang.go`). The path `client/go.mod` comes
before `go.mod`. So when a module has another module in the folder `client`,
the reader takes `client` for the module, and it reads the rest as files
outside the module. The cause is read from the code, not run.

Expected: the module is the one whose folder is nearest to the root of the
path read.

To repeat: give a repository the files `go.mod` and `client/go.mod`, and run
`specarch extract go --implementation <file> --implementation-out <new file> .`
at its root, with a layout that names packages of the root module.

## BUG-155 — extract go: of several blank imports in one file, only the last is read

- Reported: 2027-01-03, found while fixing BUG-149

The Go reader keeps the imports of a file by the name that each gives
(`parse` in `internal/extract/golang.go`). Each import with the name `_` has
the same name, so the last one replaces the others. An import with the name
`.` has the same fault. So `dependsOn` can miss a package that a file imports
only for its effect. The cause is read from the code, not run.

Expected: each import of the file is read.

To repeat: give a file of a layout entry two imports with the name `_`, of two
packages that the layout names, and run `specarch extract go --implementation
<file> --implementation-out <new file>`.

## BUG-157 — diagram: the label of a loop lies over the border of its subgraph

- Reported: 2027-01-03, found in the review of the fix of BUG-148

A node at an end of a subgraph has an arrow to itself with a label. When the
label is much longer than the node along the ranks, its mask lies over the
border of the frame of the subgraph. A part of the label is then outside the
frame. The cause is read from the code.

The layout makes the frame from the boxes of the linked nodes, with 8 units on
each side. It adds the room of the loops across the ranks (`loop` in
`internal/diagram/layout.go`), but not the room of the label along them
(`loopMain`). The mask is centred on the node. So it passes the border when it
is more than 16 units longer than the node and the node is the first or the last
one of the frame. This is easy to reach across, where the width of the label
counts. Down, the height of the label counts, so it needs many lines, and the
title gives 16 more units above. A subgraph whose nodes no arrow touches is
right, because its grid uses the room of the label.

With the fix of BUG-148, the labels of several loops of one node stand in a row,
so two short labels are enough. The review drew the diagram below with two
loops on `a`, `retry` and `timeout`, and the code of that fix. The frame was
from x 20 to x 184, and the mask of the first label from x 4 to x 40.

Expected: the frame of a subgraph holds the loops of its nodes and their labels,
down and across, and no mask lies over its border.

To repeat: draw this diagram across.

    flowchart LR
      subgraph one [One]
        a
        b
      end
      a --> b
      a -->|retry the request after a pause| a
      b --> c
