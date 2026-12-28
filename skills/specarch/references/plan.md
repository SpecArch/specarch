# specarch plan

```
specarch plan <folder> [--release <release>] [--next] [--brief <brief>] [--export <export>] [--import <import>] [--dry-run]
```

Propose, order and brief the work packages, and round-trip them with a tracker.

Validates its input first and prints the errors of an invalid
specification. Then it works on what could be read (ADR-065), and
exits 1 then. Reads the work-package records beside the specification
as validate does (ADR-245, ADR-246).

With no mode it proposes packages. It goes per release, earliest
first. For each release it takes the accepted requirements of that
release that no package not withdrawn holds. The releases are each
planned release, or the one `--release` names. That one must have a
record, and it then also takes the accepted requirements that name no
release. Requirements that a common design element meets go into one
group; a decision does not count as such an element. Groups that need
each other through the reference graph are merged. The rest are
ordered so a group comes after the package that builds what its
elements need. Each is written as a record with status proposed under
the next free WP number. The record holds its release, a title, its
requirements, after and why. It prints the requirements it left out
and why. Then it prints one line per package proposed: its ID,
requirements, after and title. A release with nothing to plan says so.

With `--next` it prints the first package by ID that is planned or
ready and can start. Its after packages must each be done or
withdrawn. Its readiness check must find nothing; that check is the
reasons work_package_not_ready names, and work_package_order. It
prints its title, release, status, assignee, requirements and after,
and the brief command. When none can start it prints each candidate
with what it waits on.

With `--brief <package>` it prints one page in Markdown. The page says
whether the package can start and why not. It gives its requirements
with their acceptance criteria. It gives the design elements that meet
them; a decision that satisfies one explains it and is not listed. It
gives the tests that verify them and the goals the needs of its
requirements serve. It gives the out-of-scope entries that rule out
one of those needs, and the others by ID. It gives the quality goals
in rank order. It gives what it changes in operation: the settings,
migrations, jobs, processes and monitors it builds or reaches. When
the specification has principles, it gives each rule, what it means
for the code and what checks it (ADR-264). A principle with no rules
has one line, which says so.

With `--export csv` or `--export json` it prints every package for a
tracker. The fields are id, title, release, status, assignedTo,
estimatedHours, spentHours, after and requirements. A CSV is quoted as
RFC 4180 quotes, with LF line breaks. In a CSV, a list of IDs is in
one cell, separated by a comma and a space. A JSON list is an array.
Hours are written as the number in plain decimal form (a record's .5
as 0.5). A JSON export that cannot be encoded exits 2 naming the
cause.

With `--import <file>` it reads a .csv or .json file as the export
writes it. A byte order mark before a CSV's header is not part of its
first column's name. It writes into each record what the tracker owns
and the file changes: status, assignedTo and effort. An empty cell
takes the key out. The record's other keys and comments stay, and a
comment on a key it changes stays too. Hours are in plain decimal
form. It prints one line per record written with each change. It
warns, one line each with the file and row first, in these cases:

- a title, release, after or requirements the file changes, naming
  both values; the record keeps its own;
- a status that is not a work package's;
- hours that are not a positive finite number (NaN and infinity are
  none);
- a row with no ID, a repeated ID or an ID with no record;
- a column it does not read.

## Arguments

- `<folder>` (required): The folder holding the specification.

## Options

- `--release <release>`: The release to propose packages for, one with a record; its accepted requirements and those naming no release are planned.
- `--next`: Print the first planned or ready package that can start now, or what each waits on.
- `--brief <brief>`: Print one package's brief, by its ID, for whoever takes it.
- `--export <export>` (one of `csv`, `json`): Print every package for a tracker, as csv or json.
- `--import <import>`: Read a tracker file, .csv or .json as the export writes it, and write back the status, assignee and effort it changes.
- `--dry-run`: Propose or import as usual and write nothing; list each record it would write as would write <path>.

## Reads

- `{folder}`: The specification and its implementation files, and the records beside it: work packages, releases and test runs.
- `{import}`: The tracker file, for --import.

## Writes

- `records/work-packages/WP-<n>.yaml`: Each package proposed, under the next numbers. A file of that name already there is refused. With --import, each record whose status, assignee or effort the file changes.

## Standard output

The errors of an invalid specification; then the requirements left out and one line per package proposed, or the next package or what each waits on, or the brief, or the export, or one line per record the import writes and one per warning.

## Standard error

A usage message on a usage error, the reason a refusal, and one line saying how many records were written.

## Exit status

- 0: done; for --next, a package can start.
- 1: refused (a release with no record, a package with no record), no package can start for --next, or the specification has errors. Then: Read what standard output or standard error names: record the release, give the ID of a package it lists, settle what each package waits on, or run specarch validate and settle the errors.
- 2: usage error, a folder or tracker file that could not be read, or a record that could not be written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
