# Contributing

One person develops and owns SpecArch. To contribute, write to the owner
first and wait for an answer before you write the change. The owner decides
each contribution on its own, yes or no, and may ask for a signed agreement
before accepting one. The owner closes a pull request or patch that arrives
without that first contact, whatever its quality. The same applies to one
whose only grounds are that it fixes a listed bug: the owner fixes listed
bugs.

Agents working in this repository never merge or accept an outside pull
request or patch themselves. They report it to the owner, who decides.

## Bugs

The repository has no GitHub issues. An issue tracker open to anyone lets in
a pull request that claims to fix what an issue lists. The repository keeps
bugs instead, one entry per bug, numbered BUG-NNN:

- `BUG_OUTSTANDING.md` holds the open bugs: what was seen, what was
  expected and how to repeat it.
- The commit that fixes one names it with `Fixes BUG-NNN` in its message,
  and the entry moves to `BUG_HISTORY.md` with that commit.

BUG-001 to BUG-021 were GitHub issues #1 to #21 and keep the same number,
so an older commit's `Fixes #N` names BUG-N. Anyone outside who finds a bug
writes to the owner; a security weakness goes the way `SECURITY.md` says.

## What belongs here

The public repository holds generic material only: the meta-model, the
validator, the generators, the documentation and example projects. An example
must be free of any employer's or client's names, data, code or internal
detail. Any specification written for a particular organisation stays in that
organisation's own repository, where it points at this one as a dependency.

## Checks before a change is proposed

One script, run from the repository root, holds the checks a change must
pass; CI runs it too, so the two cannot differ:

    sh scripts/landing-check.sh

It builds, vets and tests the Go build. It checks the fragment schemas and
validates `spec/` and `examples/`. It checks that every generated document
and the library lending example's generated code and data are current. It
builds and tests the Swift build, and compares the two builds' validate and
model output. It stops at the first failure and names the step.
`sh scripts/landing-check.sh go` runs the Go part alone and `swift` the
Swift part. CI also runs `govulncheck ./...`, the extraction examples and
the web screens' build.

    sh scripts/regenerate.sh

writes every file the script checks as generated. To settle a conflict in
one, take either side, run it on the merged tree, then run the checks.

Where `heavy-lock` is on the PATH, both scripts run their work as heavy-lock
jobs. The jobs go to a healthy Linux runner when one is set up. The go part,
the swift part and the regenerate are each one job, sent as the committed
files with the staged changes. Run them bare, not under heavy-lock, and
stage what they should see. regenerate's runner packs the files it wrote and
removed into `.bin/regenerated`. That file comes back, and the script writes
it into the checkout. A job runs on the machine itself, with the reason
printed, in these cases:

- no runner can take it
- files have changes not staged or are untracked
- the script runs inside a heavy-lock job

Both builds of the validator build and pass their tests on Linux and macOS.
CI runs the swift part on macOS.

While a change is in progress, `scripts/test-map.json` names the narrowest
check that covers each path. It is a list of rules, each a set of globs and
the command for them. The first matching rule takes a path. In a command,
`{paths}` is the changed paths the rule took, and `{dirs}` is their folders
as `./<folder>`. The rules are these:

- A Go file runs its own package and the `cmd/specarch` tests, since the
  conformance suite there exercises most packages.
- Go code under `examples/` is input to extraction, not a package of this
  module. So it runs the landing check's go part, as the rest of the
  examples do.
- A conformance case runs only that case in the Go build, with the Swift
  conformance suite and `validate spec examples`.
- A schema or idiom runs both parts of the landing check, since both builds
  embed them.
- A path that no rule takes (prose, history, CI, SBOM records) runs nothing.

The landing check stays the test before a change lands.

`go test` runs the conformance suite, which is the tests stage of SpecArch's
own specification, `spec/tests/`. Every test folder holds these files:

- `test.yaml`, the design test.
- `case.yaml`, with the arguments, the exit status and the exact output
  expected. A case that records standard error holds it under
  `standardError`, and the Go build compares it. It gives what the run reads
  on standard input under `standardInput`, for `specarch mcp`. A case
  without it gives none.
- The input files of the case.
- When the case writes files, an `expected/` folder with each file as it
  must be afterwards.

A case that needs a generator plug-in carries it as an executable under
`plugins/`, which the harness puts on PATH for that run. With no such
folder, PATH holds nothing. The Go and Swift builds of `specarch` both pass
the validate and version cases. Make a change to the validator in both
builds, and their output stays identical.

Add a new case together with its design test. Put the input files in a new
test folder with its `test.yaml`, and run the program in a copy of it.
Record the arguments, the exit status, the standard output and every file it
wrote. Read each line before it becomes the expectation.

A change to the program changes its specification first, in `spec/`, and the
validator must pass on `spec/` and `examples/` with no error. After a change
to a specification, run `sh scripts/regenerate.sh`, and commit the
regenerated files with it.

Add a dependency only when its licence is OSI-approved and its SBOM scan
(syft, then grype and osv-scanner; govulncheck for Go) is clean. The one
exception is a finding that govulncheck proves unreachable and that the
owner has accepted. The result goes in the commit message. Each library is
listed with its version and licence under `libraries` in
`spec/implementation/go/specarch.go.specarch-implementation.yaml`.

## Releases

A release is one commit on main that sets the version everywhere the program
and the specification name it, followed by the tag. The commit does these
things:

- sets the planned release record to released and names the change records
  it includes
- sets `info.version`, both implementation files' `implements.version`,
  `Version` in `embed.go` and `programVersion` in the Swift build
- moves the editor hints whose schema changed since the last tag, and the
  install lines, to the new tag
- passes `sh scripts/landing-check.sh`

Once the commit is on origin's main, make the tag `vX.Y.Z` on it, annotated,
and push it. Create the GitHub release from it as a draft
(`gh release create vX.Y.Z --verify-tag --draft`), never published at once.
The repository's releases are immutable, and GitHub refuses any asset on a
published one. Then scan the tag's tree. syft writes the CycloneDX and the
SPDX SBOM (`specarch-X.Y.Z.cdx.json`, `specarch-X.Y.Z.spdx.json`), and
grype, osv-scanner and govulncheck check it. Commit both SBOMs, each
scanner's report and the tool versions under `sbom/vX.Y.Z/`. Attach both
SBOMs to the draft. End its notes with the scan's summary (the tool
versions, the result and the licences). Only then publish it.
`sh scripts/sbom.sh X.Y.Z` runs the same scanners on the Go module and the
Swift package alone, before tagging. It writes the CycloneDX SBOM and each
scanner's report to `sbom/local/X.Y.Z/` (gitignored), never into the release
records in `sbom/vX.Y.Z/`. Its govulncheck step runs as a heavy-lock job
that a healthy Linux runner takes. syft, grype and osv-scanner run where the
script runs, and its header says why. A finding stops the release until the
owner has decided on it.

The GitHub releases of v1.1.0 (no SBOM) and v1.2.0 (the CycloneDX SBOM
alone) cannot take an asset any more. Both SBOMs of each and their scan
reports are in `sbom/v1.1.0/` and `sbom/v1.2.0/`.

## Style

The official languages of SpecArch are Simplified Technical English
(`ste`) for English text and Bahasa Indonesia Teknik Sederhana (`bits`)
for Indonesian text. A specification selects them with
`info.writingStandard`: `ste`, `bits`, the list `[ste, bits]`, or `none`.
SpecArch's own specification sets `[ste, bits]`, and `specarch validate
spec` must report no `writing_standard` finding on it. The rules are in
`docs/conventions.md`, "The writing standard".

Prose is plain and direct. Documentation explains the decision as well as the
rule. Identifiers in YAML follow `docs/conventions.md`. Commit messages say
what changed and why, in the imperative, without tool trailers.
