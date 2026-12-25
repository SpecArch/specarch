# specarch diff

```
specarch diff <old> <new>
```

Compare two versions of a specification and check the release between them.

Validates both specifications first and prints the errors of one that
has them. A specification with errors is compared as far as it can be
read, and the command then exits 1 (ADR-065). Then it lists every
element added, changed or removed between them, one line each in
pointer order. It does not compare ticks, the `verified` or
`x-verified` of an element (ADR-262). A line is `<impact> <added|changed|removed> <pointer>`.
For a changed element of the public interface, the change that decided
the impact follows. The impact follows Semantic Versioning. An element
inside the system is patch whatever happens to it. On the public
interface an addition is minor and a removal major. A change is the
largest of its changes, and a change that cannot be shown safe counts
as major. After the change list come the transitions of each workflow
of the new version that keeps its as-is under asIs. There is one line
per part the move from the as-is to the to-be reaches, as `transition
<pointer>: <part>: <items>`. Semicolons join the items. The parts are
workflow, steps, approvers and performers, operations, pages and
tests, the same list the changes document writes (ADR-236).

Then it checks the release of the new version, read from the records
beside the new folder. Its version must step from the old one by at
least the largest impact (version). A change request or defect it
includes must name every element in the list (covered). Both folders
can carry the same `info.version`, as the approved commit and the
working tree do inside one pre-release during a round of acceptance.
Then the version check is left out, and only the coverage is checked,
against the release record of that version (ADR-224). That holds only
for a version not yet released. A release record beside the old folder
can mark that exact version released. Then the version check fails,
naming the record and the version to step to, since a released version
is never given to another release. It fails with no element changed as
well. A release of only defect fixes changes no element, and this
check is the only one that catches it keeping the shipped version. A
released tree compared with itself fails it too, and is not a step of
a release. A version that is not a semantic version fails the version
check, naming the version and the folder. Then the release is not
checked further. Each failed check is one line starting `error:`. The
release can include an ID kept in a tracker, so the records cannot be
shown to name an element. Such an element is a line starting
`warning:`.

## Arguments

- `<old>` (required): The folder of the earlier specification. It is normally the previous release's tag checked out on its own. For a second approval, it is the approval record's commit checked out on its own.
- `<new>` (required): The folder of the later specification, normally the working tree.

## Reads

- `{old}`: The earlier specification.
- `{new}`: The later specification.
- `records/ beside {new}`: The release record of the new version and the change and defect records it includes.
- `records/ beside {old}`: The release record of the old version, read only when both folders carry the same info.version, to tell whether that version has shipped.

## Standard output

The errors of an invalid specification, one line each, then the change list, then the transition lines of each workflow that keeps an as-is, then one line per failed check.

## Standard error

A usage message on a usage error, and the reason on an unreadable path.

## Exit status

- 0: every check passes.
- 1: a check fails, there is no release record for the new version, or a specification has errors. Then: Read the checks it prints as failing; write the release record for the new version or settle the change a check names, then run it again.
- 2: usage error, or a path that could not be read. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
