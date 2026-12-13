# Sync gates

A specification that nothing checks against the code drifts within months,
and nobody reads a drifted spec. These checks run in CI on every change and
fail the build on any difference. Three comparisons cover most of it.
`specarch check <specification> <dump>...` runs gates 1 and 2, and compares
the grants as well. `generate --check` and `document --check` are gate 3
(ADR-124).

## 0. The spec validates

Every specification and every implementation file passes
`specarch validate` with no error. The other gates assume a valid
spec.

## 1. Spec against the route table

A test builds the real router, the same object that the service listens
with. It lists the router's registered method and path pairs, and compares
them with the `paths` in the spec. Reading the built router is more reliable
than parsing source files. It sees the routes that a framework adds by
itself and the ones mounted under a prefix.

The gate fails in both directions. A route that the router serves and the
spec does not name is an endpoint with no permission, which fail-closed
access forbids. An operation in the spec that the router does not serve is
unimplemented and has no 501 stub. The gate normalises path parameters
before comparison (`{id}` and `:id` are the same), and that is the only
normalisation. The route table's printer writes every parameter `{name}`.

`specarch check` reads the route table with the router reader and matches an
operation by its method and path. It gives these results:

- An operation that the router does not serve is `operation_not_served` at
  the operation.
- A route that the spec does not name is `route_not_specified` at its line
  in the route table.
- A permission that differs is `operation_permission_differs`.

With the permission table it also matches each grant by its role and
permission, each side widened through `implies`. The results are
`grant_not_in_code` and `grant_not_specified`. With a gateway table it
matches the gateway by its name and each forward by its value. The results
are `forward_not_served`, `forward_not_specified`, `forward_differs` for the
dependency each forward goes to, and `claim_differs` for the claim that the
gateway reads (ADR-142). With a register file (CSV, TSV or Excel) it matches
the entity of the file's or the sheet's name, and each column by its header.
The results are these, each at the cell (ADR-215): `register_not_specified`,
`register_column_not_specified`, `register_column_missing`,
`register_blank_required`, `register_value_not_in_enum`,
`register_value_not_of_type` and `register_value_beyond_header`.

## 2. Spec against the database

Apply every migration to a throwaway database and dump its catalogue. The
catalogue holds tables, columns, types, nullability, primary and foreign
keys, unique indexes and check constraints. Then compare it with the
entities in the spec. Derive the names on the database side with the rules
in `docs/conventions.md`. These are the same rules that the migration
emitter uses, so the two sides meet without a mapping table.

Compare only what you can derive exactly. These are exact:

- a column's type and nullability
- a key
- a unique index
- a check constraint's name
- a generated default that the type-rendering idiom names
- a plain index that the implementation file lists under the entity's
  mapping, its name and its columns in order (ADR-121)

The text of a check expression is not exact, since the database normalises
it, so that comparison is a report. So is an index that is not plain: one of
an expression, with a condition or an order, which no mapping holds.

`specarch check` reads the catalogue dump with the database reader. It
compares the dump with the tables that `specarch generate sql` writes for
PostgreSQL through the implementation file. It matches as follows:

- a table by its name
- a column by its table and name
- a type as PostgreSQL's `format_type` spells it (only the spelling is
  normalised)
- the nullability
- a generated default
- the primary key
- a foreign key and a unique constraint by their columns
- a check constraint by its name
- a listed index by its name and columns

It prints a warning for a check's text that differs and for an index that
the mapping does not list.

## 3. Generated output against the generator

Run every generator, then `git diff --exit-code`. A change in the working
tree means one of two things. Someone edited the committed output by hand,
or the spec changed without a regeneration. This is the `--check` form of
each emitter in `docs/generators.md`, run for all of them at once.

The tests emitted from worked examples run with the rest of the test suite
and need no gate of their own.

## What a gate may compare

People switch off a gate that reports noise, and then nothing is checked. So
each gate compares only what an extractor can produce exactly. Anything
fuzzier is a report: the build log prints it, and it is never a failure.
When a report keeps showing the same difference, make that comparison exact
(a meta-model keyword, a naming rule). Then promote it to the gate. Do not
loosen the gate.

## Turning a gate on for an existing service

A service older than its spec cannot pass gate 1 on day one. Turn the gate
on with an allowlist of the known differences, committed next to the test.
The allowlist may only shrink: a change that adds a line to it fails.

The allowlist of `specarch check` holds one id per line: the rule and the
subject of the difference, as check prints them between brackets. An example
is `column_not_in_database members.phone_number`. `#` starts a comment. A
line that allows nothing fails, so a settled difference leaves the list with
the change that settles it. `--since <revision>` fails a line that the
allowlist did not hold at that revision. CI gives the commit that the change
sits on as the revision. `examples/lending-desk/check-allowlist.txt` is one,
and each line says why it stays open. New endpoints go spec first from the
moment the gate is on. Existing handlers move onto the generated interface
when someone next touches the service, as `docs/extraction.md` describes.
