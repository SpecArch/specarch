# specarch model

```
specarch model <paths>...
```

Print the specifications as one JSON document, for a program.

Reads the specifications, implementation files and estates found under
the paths given, as validate finds them. It prints one JSON document
in RFC 8785's canonical form, then a newline. In that form, the names
of object members, as UTF-16 code units, set their order. There is no
whitespace, and every number is as ECMAScript prints a double. It is
how an editor or another program reads a specification as specarch
reads it, without a loader of its own. Both builds print the same
bytes.

The document holds `specarchModel`, the version of its shape, `1.0.0`.
It holds `program`, the program version. It holds `specifications`,
one per root file, sorted by it. It holds `implementations`, the
implementation files outside any specification. It holds `estates`,
each estate file with its modules.

A specification has its `root` file. It has its `name` and `version`
from `info` and its `metaModel` from `specarch`, each null when the
file gives none. It has the merged `document` as plain values, what
the schema validates. It has `positions`, which maps the JSON pointer
of every node to the `file`, `line` and `column` where it starts. The
pointer of the whole document is `/`, as the problems file writes it.
A node starts at its key in a mapping, or at the item in a list. It
has `references`, every reference that resolves to an element of the
specification, in document order. Each reference has `from`, the
pointer of the entry that refers. It has `to`, the pointer of the
element, and `through`, the keyword that made it. The specification
has `problems`, the problems found while reading it. Examples are a
folder that is not a stage, a section in the wrong stage or a file
that does not parse. They are in the problems file's form (`file`,
`line`, `column`, `severity`, `path`, `rule`, `message`, `id`). Last,
it has `implementations`, each implementation file inside it.

These keywords make the references. `$ref` makes one when it is a
pointer into the specification. `satisfies`, `verifies` and
`decidedIn` make one wherever they stand. The keywords that name an
element by its name make one where the meta-model puts them. A
relation's `target`, a guard's or a list's `entity` and a page's
`entity` name an entity or a view. A job's or a command's `reads` and
`writes`, a workflow's `subject` and a test's `entity` name an entity
or a view too. `permission` on an operation, a command, a page, a
page's action and a workflow's step names a permission. A role's
`permissions` name a permission too. A job's `role`, an approval's
`approvers`, a client's `roles` and a signer's `role` name a role.
`emits` on an operation, a job and a workflow names a channel's
message, and so does a job trigger's `consumes`. `calls` names a
dependency. A menu's or a flow step's `page` and a test's `page` name
a page. A workflow's `trigger`, a workflow step's `operation` and a
test's `operation` name an operation by its operationId. An
operation's `via` names a client. A role's `through` names a
permission by each key and a client by each item, with `through` as
the keyword of both. `callers`, `token`, `handshake` and `middlewares`
name the element of their section. A test's `command`, `job`,
`process`, `route`, `workflow`, `flow` and `requirement` name the
element of their section too. A process's `jobs` names a job, its
`configuration` a setting under configuration and its `monitors` a
monitor. A reference that does not resolve is a problem of validate
and is not listed. A reference into another specification is not
listed either.

An implementation file has its `file`, its `stack`, its `document` and
its `positions`. It has its `references`: the design pointers under
`implements` and a mapping's `design` that resolve in the
specification it is in. It has its `problems`, what of its YAML does
not parse. An estate's module has its `name`, and its `location` and
`version` as the estate writes them. It has `specification`, the root
file of the specification read for it, or null.

The validator's errors and warnings are not in the document: the
problems file and its SARIF form are their one list. A specification
that does not validate is printed all the same, with every problem
found while reading it.

## Arguments

- `<paths>` (required; one or more): Folders and files, as validate takes them.

## Reads

- `{paths}`: Root files, the files under their stage folders, implementation files and estates.
- `each estate's modules, at their location`: The specification of every module an estate lists, read with the estate.

## Standard output

One JSON document in RFC 8785's canonical form, then a newline.

## Standard error

A usage message on a usage error, and the reason on a path that could not be read.

## Exit status

- 0: printed.
- 2: usage error, a path could not be read, or a folder holds no specification, no implementation file and no estate. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
