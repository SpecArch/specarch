# specarch verify

```
specarch verify [--by <by>] [--name <name>] [--at <at>] [--element <element>]... [--undo] [--dry-run] <paths>...
```

Record in each element who verified it and when, or remove that record.

Writes a tick, the keyword `verified`, into each element of the
specifications given, or into each element that `--element` names. A
tick is one line: the role (`--by`), the person (`--name`), the date
and time (`--at`), and the digest of the element (ADR-262). It is the
element's first key. Nothing else in the file changes, comments and
order included.

An element has one tick per role. With the tick of a second role,
`verified` becomes a list. A role that verifies an element again
replaces its own tick. A tick with the same role, the same name and
the digest of the element now stays as it is, with its time. So a
second run changes nothing.

`--undo` removes ticks. Without `--by` it removes the ticks of every
role. With `--by` it removes that role's ticks, and with `--name`
only those of that person. It removes no `x-verified`. When a file
had no tick before, verify and then `--undo` leave it byte for byte
as it was.

It verifies a specification with errors too, since a person can read
one element while another is wrong. It writes a tick of a role that
is not a stakeholder and warns on standard error, as validate then
does. It does not write into an element that it cannot change by one
line. That is an element in a file that the parser cannot read whole.
It is also an element written as an alias, or one with an anchor that
another place reads. An element with an `x-verified` is one too, since
`specarch upgrade` moves that first. It names each such element and
writes the others. For what the parser cannot read, it gives the file
and the line to correct. The same reason is given when `--element`
names an entry that is there but that the parser cannot read. An entry
that is empty is named as empty. So the author corrects the file, and
not the pointer.
A specification on a meta-model before 1.0.0 has no `verified`, so
verify refuses it and names `specarch upgrade`.

## Arguments

- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Options

- `--by <by>`: The role that verified, a stakeholder by key. Required without --undo.
- `--name <name>`: The name of the person who verified. Required without --undo.
- `--at <at>`: The date and time of the verification with its time zone, as 2026-12-25T23:50:00+07:00. Now when not given.
- `--element <element>` (given once per value): An element by its #/ pointer, such as #/decisions/ADR-7 or #/info; repeatable. Every element when not given.
- `--undo`: Remove ticks and write none.
- `--dry-run`: Write nothing; print each file it would write, as would write <path>.

## Reads

- `{paths}`: The specifications.

## Writes

- `the root file, the stage files and the test files of each specification`: The ticks of the elements, in place; nothing with --dry-run, and no other file.

## Standard output

With --dry-run, each file it would write, one line each.

## Standard error

A usage message on a usage error, each element it did not write and why, a warning when the role is not a stakeholder, and the count of elements per specification.

## Exit status

- 0: every element named has the tick, or with --undo no longer has it.
- 1: an element was not written, a file or an entry of the specification could not be read, --element names no element of the specification, or the specification is on a meta-model before 1.0.0. Then: Correct the element or the pointer that standard error names, or run specarch upgrade, and run it again. The elements already written stay as they are.
- 2: usage error, a path that could not be read, or a file that could not be written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
