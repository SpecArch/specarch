# specarch upgrade

```
specarch upgrade [--dry-run] [--to <to>] <paths>...
```

Move a specification and its files to the newest version of each format, or list what moving them changes.

Reads each specification given as validate does, with every file it is
read from. These are the root file, the stage files and the tests, and
the implementation files and the idioms beside them. They are the
records beside the specification and an estate file named or found.
They include an implementation file outside any specification with the
idioms beside it, named or found as validate finds it. In each file it
rewrites only what the move to 1.0.0 names, and nothing else.

It rewrites the version line of its format to "1.0.0" when it is a
string naming an earlier version. The version lines are `specarch`,
`specarchImplementation`, `specarchIdiom`, `specarchRecord` and
`specarchEstate`. The value's quoting stays. It rewrites the first
line's editor hint, `# yaml-language-server: $schema=`, to the 1.0
schema of its kind. That is a release URL of SpecArch's repository at
the program's release tag, or a relative path at the same folder. It
renames at the key each key that 1.0.0 renamed: a role's `rows` to
`rowPolicies` and the handover's `source` to `sourceDelivery`. It
renames an element's `x-verified` to `verified` when it is a tick, and
changes no field of it (ADR-262). The
hint and the renamed keys move only in a file read as 1.0 after the
move. A stage file or a test takes its root file's version line. Such
a file is one the move rewrites, or one already on 1.0. It can also be
one this program does not read, whose file it reads as 1.0.0. A file
left on an earlier version keeps them, since the earlier schema
refuses the new keys. It edits the text at the line and column the
parser gives. So comments, order, quoting and blank lines stay byte
for byte as they were.

It changes `x-risks` in the root file to `risks` (ADR-263). `risk`
becomes `statement`, `can-happen` becomes `effect`, and `state` becomes
`status`. `decisions` becomes `from`. `against-it` becomes
`mitigations`, and `watch` becomes a list. Each of the two gets one
entry, and the entry holds the text as its `statement`.
`if-it-happens` becomes `scenario`. A text that counts its steps from
"1. " becomes one entry for each step. Another text becomes one entry.
`x-verified` becomes `verified` and keeps its digest, so validate says
that the risk changed after the tick. Other `x-` keys stay.
The risks stay in the root file when `stages` does not list
`requirements`. When `stages` lists it, the block moves to the new file
`requirements/risks/risks.yaml`, with the comments inside the block. A
comment above the block stays in the root file. This is the only file
that it makes. It changes all of the block or nothing of it.

What it cannot do mechanically it does not do. It lists each as a step
left to the author, one problem line each in validate's form. One such
step is every error the specification would have on 1.0.0 that it does
not have on its own version. Examples are a field, property or input
named `caller` in a 0.1 or 0.2 file. A test a 0.1 file lacks, which
specarch derive writes, is one too. Another is a role or a handover
that gives both spellings of a renamed key. Another is an element's
`x-verified` that is not a tick, or that is beside a `verified`, as
`schema` at the key. Another is an `x-risks` that it cannot change
whole, as `schema` at each cause. The causes are a key it does not
know, a missing or a wrong value, and a comment inside a text. They are
also a `risks` or a target file that is there already, and a question
that blocks a risk under `x-risks`. Another is a version line
the move leaves off 1.0.0, as `meta_model_version` at the line. That
is one missing, or one that is not a string, such as an unquoted 0.3
the parser reads as a number. It is also a string that is neither an
earlier version nor on 1.0, such as "0.4" or "1.0". The last is a file
the parser cannot read, at the parser's position. So exit 0 means
every version line read is on 1.0. Problems the specification has
apart from the move are validate's, and are neither printed nor
counted. An incomplete specification upgrades cleanly and keeps them.

With --dry-run it writes nothing and prints every change it would
make, `<file>:<line>:<column>: <old> -> <new>`. Then it prints every
step left to the author, in file and line order. Without it, it writes
the changes and prints the same lines. A tree already on 1.0.0 with no
deprecated key prints nothing and exits 0, so a second run changes
nothing. Each module of an estate is upgraded as its own
specification. A module on 0.3 references one on 1.0.0 as it
references one on 0.3. A new version line, hint or key changes the
specification, so an approval of it no longer holds. The rename of
`x-verified` alone keeps the approval.

## Arguments

- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them, root files, implementation files and estate files.

## Options

- `--dry-run`: Write nothing; print every change and every step left to the author.
- `--to <to>`: The version to move to; the newest, 1.0.0, is the default and the only one this program writes, so another is a usage error.

## Reads

- `{paths}`: The specifications, their implementation files, idioms and records, and the estates named.

## Writes

- `every file of each specification read, the implementation files, idioms and records beside it, and an estate named`: The version lines, the editor hints, the renamed keys and the risks, edited in place; nothing with --dry-run.
- `requirements/risks/risks.yaml of a specification whose stages list requirements`: The risks that x-risks held in the root file. It is written only when it is not there; nothing with --dry-run.

## Standard output

Each change, `<file>:<line>:<column>: <old> -> <new>`, with ` in <file>` when the text moves to another file, then each step left to the author as a problem line, in file and line order.

## Standard error

A usage message on a usage error, the reason on an unreadable path or a file that cannot be written, and the count of changes and steps.

## Exit status

- 0: every change the move names was made, or with --dry-run can be made, and no step is left to the author.
- 1: a step is left to the author. Then: Settle each step it prints: rename what is named caller, run specarch derive for the missing tests, keep one spelling of a renamed key, write an x-verified as a tick with by, name, at and text or take it out, correct the x-risks at each cause named, write the version line as the quoted version the file is written in, or correct the file the parser cannot read; then run it again.
- 2: usage error, a path that could not be read or written, or a version --to names that this program does not write. Then: Read the reason on standard error; correct the command line or the path it names, and run it again.
