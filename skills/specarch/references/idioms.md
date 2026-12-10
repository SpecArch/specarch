# specarch idioms

```
specarch idioms <paths>...
```

List the idioms each implementation file uses, and how.

Validates its input first and prints nothing but the errors from a
specification that has them. Then it prints, for every implementation
file of every specification, its path and one line per idiom. It lists
every shipped idiom and every one of the project's own that applies to
the file. An idiom applies by the file's stacks and by the keywords
the specification uses. A line gives the idiom's version and how it
applies. It is shipped, overridden, the project's own, or excluded.
For an override, the line says by which file, copied from which
version, and replacing which parts. An override's or an exclusion's
reason follows.

## Arguments

- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Reads

- `{paths}`: The specifications, their implementation files, and the idioms folder beside each.

## Standard output

The errors of an invalid specification, one line each; otherwise each implementation file's path and its idioms, one per line.

## Standard error

A usage message on a usage error, and the reason on an unreadable path.

## Exit status

- 0: the idioms were listed.
- 2: usage error, a path that could not be read, or a specification with errors. Then: Run specarch validate and settle its errors, or correct the path it names, then run it again.
