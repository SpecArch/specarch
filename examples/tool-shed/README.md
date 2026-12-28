# Tool shed

A small example of two things in a specification: principles (ADR-264) and
the namespace of an entity (ADR-265). Neighbours share the tools of one shed,
and the caretaker must know who has each tool.

- `spec/specarch.yaml` is the whole specification. Its section `principles`
  has two principles. Each rule says how the design follows it, what it means
  for the code and what checks it. The entity `Neighbour` stands in the
  namespace `membership`, and `Tool` and `Loan` stand in `lending`.
- `spec/tool-shed.go.specarch-implementation.yaml` names the tables and the
  two outputs.
- `docs/techspec.md` shows the principles as one table in chapter 1. The
  entity diagram in chapter 5 gives each table with its namespace.
- `migrations/0001_expand.sql` creates the two namespaces and then the tables.

To write the outputs again, run, from the root of the repository,

    specarch document techspec examples/tool-shed
    specarch generate sql --unapproved examples/tool-shed

Take `check` out of a rule and run `specarch validate examples/tool-shed`: it
reports the rule.
