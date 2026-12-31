# Outstanding bugs

Open bugs, one entry per bug, each as `BUG-NNN — <title>` with what was
seen, what was expected and how to repeat it. The next free number is
BUG-147. When the fix is on `main`, with `Fixes BUG-NNN` in its commit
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

## BUG-126 — gaps --next and document: a question with no decidedBy gives an empty name

- Reported: 2026-12-30, found while fixing BUG-111

`specarch gaps --next` names the person who decides in three lines. For a
question with no `decidedBy`, it writes `- Decided by: ` with nothing after the
colon, `Put it to  alone` with no name, and the command
`specarch decide Q-1 --by ''`. `NextText` and `NextOf` in
`internal/generate/next.go` make this text.

The documents have the same fault. The questions document writes
`- Decided by: `. The techspec, requirements and html documents write
`Decided by .`. This text comes from `internal/generate/questions.go` and
`internal/generate/site.go`. The missing key has its own error.

Expected: each place says that no person is named. The progress document has
such a text already, `no role named (decidedBy missing)`. The command has a
place for the name, as it has `<answer>` for the answer.

To repeat: take `decidedBy` out of `Q-1` in
`spec/tests/gaps-next-question-no-kind/project/specarch.yaml` and run
`specarch gaps --next` and `specarch document techspec` on that folder.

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

## BUG-141 — extract swift: a dump with a call that has no plain name is refused whole

- Reported: 2026-12-31, found while removing the Swift build of the command

`specarch facts swift` writes a call whose callee is not a name or a member as
its text only, `{"text": ...}` (`callObject` in
`readers/swift/Sources/code-facts-swift/main.swift`). A call of a closure or of
the result of another call is one. `swCall` in `internal/extract/swift.go` has
no field `text`, and the dump is read with unknown fields refused. So `specarch
extract swift` reads nothing of the dump. It exits with 1 and prints
`is not a code-facts dump: json: unknown field "text"`.

Expected: the dump is read. A call that the reader cannot name is left out or
is a question, and the rest of the dump gives its result.

To repeat, on a Mac with Swift:

    specarch facts swift examples/library-lending/ios facts.json
    specarch extract swift --dry-run --out out facts.json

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
