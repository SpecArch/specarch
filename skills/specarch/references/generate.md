# specarch generate

```
specarch generate <target> [--out <out>] [--check] [--estate <estate>]... [--environment <environment>] [--unapproved] [--dry-run] [--as-is] [--package <package>] <paths>...
```

Write code or data from a specification.

Validates its input first and writes nothing from an invalid
specification. A specification can have implementation files that name
no output folder for the target. Without `--out`, it passes over such
a specification, with a warning of rule output_folder at their
targets, as document does (ADR-073). It exits 2 when it passes over
every specification given. Then it refuses, with status 1, while a
must or should question blocks a section that the target reads. These
are the sections that the implementation file names under
`targets.<target>.reads`, or every section when it names none. Then it
refuses, with status 1, when `records/approvals/<version>.yaml` is
missing. It also refuses when that record's digest is not the digest
of the specification's files now. `--unapproved` lets the run through
both refusals and makes the output a draft. Every file says that it is
one. It names the questions that block what the target reads, and the
approval's state. A draft exits 0 (ADR-066, ADR-086). Then it writes
the target into the folder that it owns, and nothing outside it.

With `--check` it writes nothing: it makes the output in memory and
compares it with what is on disk. A generated file is one whose text
has the line that starts the generated header. It compares such a file
byte for byte. A file with no such line is a file that a person built
by hand. It matches when it equals what the target writes without the
header, the draft notice and the problem marks. A line of its own
names a match, and the match does not count as differing. The plug-in
can mark a file as an object literal. When such a file differs, the
command reads both sides in the subset of TypeScript that is also
JSON5 (ADR-093). It compares them by value: the imports, the exported
constant's name, the type it satisfies and the literal. A hand-built
one with equal values matches. For any other, it prints each differing
value below the file's line. It gives the value's path in the literal,
the value on disk and the one generated. Any other file built by hand
that differs names its first differing line, both ways. A file on disk
outside the subset is not comparable. The command names it with its
line and what it found there, and it counts as differing.

A plug-in found on PATH produces a target that this program does not
build in. The command finds the plug-in for each implementation file
that names the target under `targets`, or every implementation file
when none does. The plug-in is `specarch-gen-<target>-<stack>` when
there is one, and `specarch-gen-<target>` otherwise. The stack is
first the target's `framework` in lower case, given under
`targets.<target>.framework`. When the target names a platform and no
framework, it is the platform's default: plain-javascript on web,
swiftui on iphone. Then the stack is the file's `stack.language.name`
in lower case, with a dash for a space. When it finds no plug-in, the
status is 2. A framework is a stack of the file, as a dialect is. So
one language can have a plug-in per framework. Files that find the
same plug-in and name the same output folder run it together. A file
that names no folder joins the others of its plug-in. Each run writes
into the folder that its files name. So it refuses `--out` when the
files reach more than one plug-in or folder.

The program runs each plug-in once per specification, with a request
on its standard input, as JSON. The request holds these fields:

- `specarch`: the meta-model version.
- `digest`: the specification's digest, as the approval record keeps
  it. Every generated file names it in its header beside the version,
  so a remark from acceptance can name the build (ADR-083).
- `environment` and `trace`: the environment given with
  `--environment`, and whether its entry says that the build shows the
  trace (ADR-222).
- `target`, and `root`: the root file's path.
- `specification`: the merged, validated specification as plain
  values. Each workflow is its to-be with no asIs, or its as-is with
  `--as-is`.
- `implementations`: each implementation file as `file`, `content`,
  the target's `settings` from it, and `idioms`. `idioms` holds the
  idioms that it uses. Each has its `name`, its `version`, and how it
  applies (`as`: shipped, overridden, project or excluded). Each also
  has the `content` of the idiom that applies and the project's
  `override`.
- The ui target's request carries the paginated-list idiom whether
  or not the design has a `listOf`. Its server routes page a list
  answered whole in the idiom's envelope. Its screens page another
  module's list by the idiom's names. So no name stays empty for a
  design that lists nothing itself. The file's exclusion or override
  of the idiom applies to it as to any other.
- `output`: the folder that the files are for.
- `existing`: the text files already in that folder, by their path
  in it. So a plug-in that adds files, such as a migration beside a
  snapshot, knows what is there without reading the disk.
- `draft`: the notice that every file of a draft carries, from
  "Draft:" to "this file is not the approved output". It is empty for
  the approved output.
- `problems`: the specification's warnings and open questions, in
  the order of its problems file. Each has its `id`, `severity`,
  `rule` and `message`. Each has the `pointer` into the merged
  specification that it is marked at. The pointer is empty for a
  problem outside it, such as in an implementation file. A question
  also has what it `blocks`. So the output marks each one at the entry
  it shows for it (docs/diagnostics.md).
- `check`: true when the run only compares. So a plug-in that
  refuses to write over a file built by hand answers its files for the
  comparison.
- `dependencies`: for the targets that read another module (openapi,
  sql, seed, go-dxlib and ui). It holds the specifications of the run
  that the specification's dependencies name, keyed by the dependency.
  Each has the module's `specification` and `version` (its info.name
  and info.version) and its `content` as plain values. Each has the
  `apiDialect` that it is served in. Each has the `idioms` of the
  implementation file that serves its API, or the shipped ones when it
  has none. So a list that it answers uses its own names for paging.
  Each has its own `dependencies` that name a specification, by their
  key there, each with its `specification` and `version`.
- `modules`: for the same targets, the specifications of the run
  that a dependency reaches through its own dependencies, at any
  depth. This specification's dependencies do not name them. Their
  info.name is their key. Each has its `specification`, `version`,
  `content` and `dependencies` (ADR-185).

The plug-in answers on its standard output, as JSON, and exits 0. Its
answer holds `files` and `diagnostics`. Each file has a `path`
relative to the output folder and its `content`. A file that is one
object literal of data also has `comparison: object-literal`, and
`--check` compares it by value. Each diagnostic has the validator's
fields: file, line, severity, path, rule and message. It has a column
when the plug-in knows one. The program places each diagnostic at its
entry. A diagnostic at the root file has a path that leads to an entry
of the merged specification. The program puts it at the fragment, line
and column that the entry came from. It derives a column not given as
validate derives it, and it makes the id as validate makes it. It
prints the diagnostics in validate's line. It refuses a path outside
the output folder. It writes or checks the files itself.

When the plug-in answers with diagnostics, the program runs it once
more with them added to `problems`. Each has its id and `target:
true`, so the files also mark the target's own problems. The program
writes what that run answers. A plug-in that cannot express an entry
answers the rest of its output with that entry marked. An error makes
the run exit 1 after it writes or checks the files. A plug-in that can
write nothing answers no file (ADR-086). A plug-in that exits with
another status, or answers with something else, fails the run with
status 2. The program passes its standard error through.

A reference into another specification through a dependency is
`<dependency>#/<pointer>`. The command reads it where the run gives
that specification (ADR-184). The run can give it in the same folders,
or through an estate given as a folder or a file, or with `--estate`.
The run reads the estate's modules and checks them with the estate. It
does not generate them; the folders name those that it generates.
Before the plug-in runs, the command refuses a reference that the run
does not give, as reference at its entry. It exits with status 1 and
writes nothing. Such a reference is a value typed by another
specification's element: for sql and seed, a field of an entity or a
view. For ui, it is also a list page or a picker that reads another
specification's list. Every other target refuses those whatever the
run gives. tests reads the specifications given, for the integration
tests below. It does not refuse a relation to another specification's
entity: its via field is this specification's.

Each target writes such a reference as follows, given the
specification:

- openapi writes the element that gives a field its type inline,
  where the field is, with every element that it names there. It marks
  each one `x-specarch-ref` with the module's name and the pointer,
  and it writes no component for it. The dxlib dialect's reader takes
  a $ref into the components only. So the dxlib dialect writes it as a
  component, marked.
- sql takes the columns of a field typed by another module's schema
  or entity from that element, as from its own. It takes the check of
  a field typed by another module's enum from that enum.
- seed draws the rows of such a column as for one of its own.
- go-dxlib writes a field typed by another module's schema or entity
  as a value object of it. A comment names the module and the pointer.
- ui draws such a field as its own. It writes a list page or a
  picker that reads another module's list with that module's entity,
  wire names and paging names. It calls the list at the address that
  the target's settings give the dependency. On Next.js, the call goes
  under the server routes, after the module's name. That route
  forwards it, with the session's token, to the address that the
  environment variable `settings.server.services.<dependency>` names.
  In plain JavaScript, the call goes to the URL or the path of the
  screens' own origin that `settings.services.<dependency>` gives.

Some cases are errors at the entry, and each names the module and the
pointer:

- a value typed by another module's view;
- an element whose name the specification already gives, in a
  section that the generators write under one name;
- a schema that holds itself through the other module;
- a call to another module in the dxlib dialect;
- a call with no address in the settings;
- on SwiftUI, which calls one service, any call to another module.

The rest is written with them marked. A reference inside an element
imported from another module resolves through that module's own
dependencies. So a specification declares a module only where it names
the module itself. A module there that the run does not give is an
error at the entry that led to it (ADR-185). The error names the
module chain and the dependency that names the module, with its
version.

Given the specifications of the modules that its dependencies name,
tests writes integration tests beside the design tests (ADR-226). It
writes one per operation of another module that the specification
calls. The call is through a calls entry of an operation, a job or a
gateway, or the source of a list page or a picker. The test names
every place that calls the operation. It names the calling and the
called module with their versions, and the dependency. It names the
method and path and the caller's time limit. Each test runs the golden
path. The golden path uses the operation's permission and the input of
the called module's golden design test of the operation. The harness
fills every required value that the input does not give. It checks the
success status and every field that the answer requires. Each test
also runs the red paths that the operation implies:

- denied without its permission;
- each required query, header or body field left out;
- each other answer that it declares;
- the module failing;
- the module not answering within the time limit.

Each red path checks the status that the operation declares for it:
403 for denied, and 400 or 422 for a missing field. When the operation
declares none, it checks for a refusal. The tests of the calls into
one module go into one file named after the module. The harness that
they share goes into the file of the design tests. So a change in one
module's contract changes that module's file only. A comment in the
design tests' file names a call into a module that the run does not
give, with its place and the module.

An element's mapping in the implementation file can name a stakeholder
under `ownedBy`. Then that stakeholder owns the element (ADR-046). A
plug-in that builds code or data writes nothing for it, or for
anything under its pointer. An element that refers to it still refers
to it. The tests target checks and does not build, so it keeps the
element. The gate does not look at the mark. So a question that blocks
an owned element still holds the target up.

`generate tests --package <environment>` writes a test package in
place of a stack's tests (ADR-233). It is built in and runs through no
plug-in, since it belongs to no stack. It takes one specification,
`--out` and the key of one of its environments. It refuses with status
2 in these cases: another target, no `--out`, or several
specifications. It also refuses `--estate` or `--environment`, and an
environment that the specification does not have; it names the ones it
has.

It writes one file, `specarch-test-package.yaml`. The file starts with
the generated header and, for a draft, the draft notice, as comment
lines. Then it holds these parts:

- the format version;
- the specification's title, version, meta-model, digest and draft
  notice;
- the environment;
- the servers that answer requests in it, by deployment, name and
  address. Such a server belongs to a deployment of an implementation
  file whose `environment` is that one. It is of kind service or of no
  kind, it is no dependency, and it has an http or https address;
- the cases.

Each test of the specification is a case, named after it, with its
element `#/tests/<name>`. Each chosen case that no test covers is a
case too. The package drafts it as `specarch derive` drafts it, and
names it as derive names it. It marks it derived, with the element of
its subject. A case carries its subject, scenario, covers, given, when
and then. It also carries either the reason why it cannot run from
outside, or its request. The request holds these parts:

- the method, and the path with the path parameters of its input
  written in;
- the query parameters as the query, and the header and cookie
  parameters as headers;
- the other fields as the JSON body when the operation takes one.
  When the operation takes none, they are named as not sent;
- each property at every depth, named as `info.wireNames` puts it on
  the wire. A parameter keeps its name (ADR-062);
- the caller's role, and the fixture's records as JSON;
- the status and the body fields expected, with the fields to
  compare as numbers;
- the state and messages expected, named as not checked.

A case cannot run from outside in these cases:

- its test does not apply;
- it gives no request. A derived case whose call derive does not
  draft says so;
- it leaves a path parameter of its path without a value. Its answer
  would be the server's for a path that it does not serve;
- it is about a command or a page;
- it travels in a handshake, or it streams a file;
- it gives the caller's properties, or it expects only what is left
  behind;
- it covers a denied case with no caller. A request with none is
  refused as not signed in;
- it calls an API served in the dxlib dialect, whose envelope a
  package does not write.

No credential, and no address other than the deployment's, goes into
the package.

An open must or should question that blocks nothing but tests holds
back those tests alone. The package leaves each one out of the cases
and lists it under `held` with the questions. It also names it on
standard error. The test joins the package once the questions are
answered. The test plan lists as left out the derived cases of rank
other that no test covers. The package lists them under `leftOut` with
their subject, case and reason, and does not run them. Every other
open question, and the approval, gate the package as they gate every
target. `--unapproved` makes it a draft. It prints one line per test
held back, and then the counts. The counts are the cases, how many are
derived, how many run, and how many are skipped with a reason. They
are also how many tests are held back and how many derived cases are
left out.

## Arguments

- `<target>` (required): A code or data target, built in or offered by a plug-in; kebab-case.
- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Options

- `--out <out>`: The folder the target owns. Without it, the folder the implementation files' `targets` name for the target, relative to each implementation file; they must agree.
- `--check`: Make the output in memory and fail when the files on disk differ. Writes nothing.
- `--estate <estate>` (given once per value): An estate file whose modules the run reads beside the folders given. So it writes a reference into one of them and does not refuse it. It checks the modules with the estate, and it generates none unless a folder names it. Repeat it, one per estate.
- `--environment <environment>`: The key of the environment that the build is for. That environment's entry can say `trace: true`. Then the output shows the trace to its testers (ADR-222). The web UI carries the pointer into the specification of each page, section, field, column and action, in `data-specarch-element` attributes. It loads an overlay. The overlay shows the pointer under the focus, the build's version and digest, and a remark to copy as the start of a change request. The Go server sends `Specarch-Element` on every answer. A key that is not an environment of a specification given is refused with status 2. Without it, nothing shows the trace, and the implementation file's output folder holds that untraced output. So it refuses a build for an environment that shows the trace with status 2, unless `--out` names its folder. The two cannot share one folder under `--check`. The refusal names the environment and the folder that it would write into.
- `--unapproved`: Write a draft from a specification that is not approved yet. No approval record covers its files as they are, or an open must or should question blocks what the target reads. The refusal is the default. With this, every file says that it is a draft and why.
- `--dry-run`: Run the plug-in and write nothing; print each file it would write, as would write <path>. Not with --check.
- `--as-is`: Give the plug-in each workflow's as-is in the workflow's place. This is for a build of the process that the business runs today, while it moves to the to-be. Without it, every plug-in gets each workflow's to-be, with no asIs. A workflow that keeps no as-is is the same either way (ADR-236).
- `--package <package>`: With the tests target and --out: write a test package for this environment of the specification, in place of a stack's tests (ADR-233). Every test, and every derived case that no test covers, becomes a request to its servers. Not with --estate, --environment or --as-is.

## Reads

- `{paths}`: The specifications and their implementation files.
- `records/approvals/<version>.yaml`: The approval of the specification's version, beside its folder.
- `{estate}`: The estate whose modules the run reads, with `--estate`, and each module's specification and implementation files.
- `{out}`: The current output, with `--check`.
- `specarch-gen-{target} on PATH`: The plug-in for a target that is not built in.

## Writes

- `{out}/`: The files the target produces, as the plug-in answers them. Nothing is written with `--check`.

## Standard output

The diagnostics of an invalid specification, the output_folder
warning of each specification passed over, and the diagnostics the
plug-in answers with, one line each. With `--check`, one line per
file that differs, is missing or is not comparable, each differing
value of an object literal on an indented line below it, and for
any other file built by hand its first differing line, and one line
per file built by hand that matches.

## Standard error

A usage message on a usage error, the reason a plug-in was not found or failed (its path and exit status, or the start of an answer that is not JSON), each file the plug-in is not given because it cannot be read and why, one line per step when a run takes more than one plug-in or output folder (N of M), the plug-in's own standard error, and a one-line count at the end.

## Exit status

- 0: written, a draft included, or with `--check` the output is current.
- 1: a specification has an error, or an open question blocks what the target reads. Or the specification is not approved and `--unapproved` was not given. Or the plug-in reported an error (generate writes or checks what it answered). Or with `--check` the output differs. Then: Settle the errors, answer the questions that block the target, or approve the specification with specarch approve; with --check, run it once without --check to write the current output.
- 2: usage error. Or the target has no generator (not built in and no plug-in on PATH). Or the plug-in failed or answered badly. Or no specification given names an output folder. Or a build for an environment that shows the trace has no `--out`. Or a file could not be read or written. Then: Put the plug-in specarch-gen-<target> on PATH, name an output folder for the target in an implementation file, give --out for a build that shows the trace, or correct the command line, and run it again.
