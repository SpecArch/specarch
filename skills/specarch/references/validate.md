# specarch validate

```
specarch validate <paths>...
```

Check specifications and implementation files.

Checks every specification found under the paths given. A folder that
holds `specarch.yaml` is one specification, read as a whole. That
includes the implementation files under its `implementation/` folder.
Nothing under it is searched further, so a test folder's data files
are never read as specifications. An implementation file outside any
specification is checked on its own against the specification its
`implements` names. A file given by name must be a root file or an
implementation file. A fragment of a tree is refused with the folder
to run on instead. The records in the `records/` folder beside a
specification's folder are checked with it.

Every specification is checked against the meta-model and against the
rules JSON Schema cannot express. It reports every problem in every
file, not only the first.

Every specification found is read before any is checked. Then a
reference into another specification can resolve when that
specification is given in the same run. Such a reference is
`<dependency>#/<pointer>`, through a dependency with `specification`
and `version`. It resolves in the specification whose `info.name` the
dependency names. Its element is checked as a local one is, and the
dependency's version against that specification's `info.version`. A
reference can name a specification that is not given, or an element
that a must question blocks there. That is not an error. It is counted
as unresolved, and `gaps` lists it (ADR-112).

An estate file, `specarch-estate.yaml`, is found under a folder or
named. It lists the modules' specifications by their `info.name`, with
the folder each is in and the version the estate holds. It brings each
module's specification into the run, read once however often it is
named. So every reference between them resolves. Each module is
checked against its entry, as `module` at the module. Its folder must
hold a specification whose `info.name` is the key and whose
`info.version` is the version listed. Its operations' and jobs'
`calls` must not come back to it through the other modules' `calls`
(ADR-113).

## Arguments

- `<paths>` (required; one or more): Folders and files. A folder is searched for specifications, for implementation files outside one, and for estate files.

## Reads

- `{paths}`: Root files, the files under their stage folders, and implementation files.
- `records/ beside each specification's folder`: The change, defect, release, incident, commissioning, approval and idea records of that specification.
- `the specification named in each standalone implementation file's `implements``: Read to resolve that file's references.
- `each estate's modules, at their location`: The specification of every module an estate lists, read with the estate.

## Standard output

One line per diagnostic, `file:line:column: severity: /yaml/path: rule: message [id]`, sorted by file, then line, column, path, rule, message and id.

## Standard error

A usage message on a usage error, the reason on an unreadable path, and a one-line count at the end, with the number of open questions and of unresolved references when there are any.

## Exit status

- 0: every input is valid.
- 1: at least one input has an error. Then: Settle each error it prints at the file, line and path given, then run it again.
- 2: usage error, a path could not be read, or a folder holds no specification, no implementation file and no estate. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
