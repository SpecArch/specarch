# specarch log test-run

```
specarch log test-run <folder> [--results <results>] [--environment <environment>] [--version <version>] [--build <build>] [--digest <digest>] [--at <at>] [--by <by>] [--open-defect <open-defect>]... [--severity <severity>] [--phase <phase>] [--dry-run]
```

Record one run of the tests, from a JUnit XML results file, as a test-run record beside the specification. Each result maps to its test.

Validates its input first and prints the errors of an invalid
specification. Then it works on what it could read (ADR-065). It reads
the JUnit XML file that `--results` names. The file must be under
`records/` beside the specification's folder, such as
`records/evidence/`. It holds a `testsuites` or a `testsuite` element
with `testcase` elements. The command writes one test-run record,
`records/test-runs/TR-<n>.yaml`. The number is the next one after the
largest that any test-run record carries. The record holds these
parts:

- the environment (`--environment`);
- the version (`--version`, a release record), the build (`--build`)
  and the specification's digest (`--digest`), when known;
- the instant (`--at`, with its offset);
- the role that ran it (`--by`);
- the results file as evidence, with its media type and SHA-256;
- one result per testcase, in the file's order. Each has the name as
  the file writes it and the outcome: passed, failed, error or
  skipped. The outcome comes from the testcase's failure, error or
  skipped child. A failure also has its message.

It reads nothing else from the file. Its timestamp has no offset, and
its hostname is no environment of the specification. Each of the
results file, the environment, the instant and the role can be
missing. Then it comes back as a line on standard output that says
what to ask. The command then writes nothing and exits 1. With
`--json`, the lines come under `log.missing` (ADR-220).

Each result names the test of the specification that it maps to. The
command cuts the testcase's name at the first `/` (a subtest). It
takes off a trailing argument list such as `()`. The cut name maps to
a test in three ways. It is the test's name. Or it is `Test` or `test`
followed by the name in Pascal case; specarch-gen-tests-go and
specarch-gen-tests-swift write such functions. Or it begins with the
name and a colon; this is the display name of the Swift and Dart
tests.

A testcase can run the worked examples of an algorithm or of a call
mapping, which no test names. Such a testcase names that element under
`element` instead. Its cut name is a function that the generators
write for them. That is `TestAlgorithm` or `testAlgorithm` and the
algorithm's name in Pascal case. Or it is `TestMapping` and the
operation and the call in Pascal case. Or it is `testMapping` with
them and `Sent` or `Kept`. Else its name is or begins with their
display name, and then a colon or a space. The display name is
`algorithm <name>`, or `mapping of <operation>'s call to <call>`. The
element is `#/algorithms/<name>`, or the path of the operation,
`#/paths/<path>`.

A testcase can map to neither, with a name that `specarch derive`
gives a chosen case that no test covers. A test package names such a
case so. Then the testcase names the element of that case's subject
under `element` (ADR-233). A testcase can map to no test and no
element, or to two of them. The record keeps it without either. The
command prints it as a line `unmapped: <name>: <why>` on standard
output, or under `log.unmapped` with `--json`. The validator warns
`test_unmapped` at it until its test or element is named (ADR-230).

`--open-defect <test>`, which can repeat, opens a defect for a test
that failed or errored in the run. It needs `--severity` and
`--phase`. The defect is `records/defects/DEF-<n>.yaml`, with status
reported. The run's role reported it on the date of the run's instant.
It violates the requirements that the test verifies. When the test
verifies none, it violates the element that the test is about. That is
the path of its operation, or the command, page, job, process, route,
gateway, workflow, flow, algorithm or entity that it names. It is the
element that the testruns document counts the test for. The defect
names the test. Its observed text comes from the first failure's
message, and its expected text from the test's then. For the
acceptance and production phases, its environment is the run's. For
acceptance, its build is the run's version, digest and build. Each
failed result of that test links the defect. A failure that no
`--open-defect` names opens nothing. A worked example's failure names
no test, so it opens none.

It refuses these, with exit 1 and nothing written:

- a results file that is not under `records/`, cannot be read, or is
  not JUnit XML;
- a results file that holds no testcase, or holds a testcase without
  a name;
- an environment, a version or a role that the specification and its
  records do not have;
- a digest not written as sha256: and 64 hexadecimal digits;
- an instant not written as RFC 3339 with its offset;
- an `--open-defect` for a test that is not one of the
  specification's, or that did not fail in the run;
- an `--open-defect` without `--severity` or `--phase`, or a
  severity or phase outside their values;
- an acceptance defect without `--version`;
- a test that verifies nothing and is about no element.

It prints on standard output the unmapped lines, then the record's
path and the path of each defect that it opened. With `--json`, it
gives the record under `log.record` and `log.id`, the unmapped
testcases under `log.unmapped` and the defects under `log.defects`.
With `--dry-run`, it prints the records that it would write, and it
writes nothing.

## Arguments

- `<folder>` (required): The folder holding the specification; the record goes into records/test-runs/ beside it.

## Options

- `--results <results>`: The JUnit XML file of the run, by its path under records/, such as records/evidence/TR-3-junit.xml; it becomes the record's evidence.
- `--environment <environment>`: The environment of the specification the tests ran in.
- `--version <version>`: The version of the build, a release record, planned or released, when the build is one.
- `--build <build>`: The build that was tested, such as a commit or an image tag with its digest.
- `--digest <digest>`: The digest of the specification the build was generated from, as sha256: and 64 hexadecimal digits, as the approval record keeps it.
- `--at <at>`: When the run started, an instant with its offset as RFC 3339 writes it, such as 2026-11-03T14:05:00+07:00.
- `--by <by>`: The role that ran the tests, a stakeholder of the specification.
- `--open-defect <open-defect>` (given once per value): A test that failed or errored in the run, by name, to open a defect for; repeatable.
- `--severity <severity>` (one of `critical`, `major`, `minor`, `cosmetic`): How badly the defects opened stop the system from meeting its requirements: critical, major, minor or cosmetic.
- `--phase <phase>` (one of `development`, `acceptance`, `production`): Where the defects opened were found: development, acceptance or production.
- `--dry-run`: Check everything and write nothing; print each record it would write.

## Reads

- `{folder}`: The specification and its tests, and the records beside it: the test-run and defect records for the next IDs, and the releases.
- `records/<results path>`: The JUnit XML file, for its testcases and its SHA-256.

## Writes

- `records/test-runs/TR-<n>.yaml`: The test-run record, under the next number; refused when a file of that name exists.
- `records/defects/DEF-<n>.yaml`: One defect for each --open-defect, under the next numbers; refused when a file of that name exists.

## Standard output

The errors of an invalid specification; then, when something is missing, one line per missing option saying what to ask; or one unmapped line per testcase that maps to no test, the path of the record written and the path of each defect opened.

## Standard error

A usage message on a usage error, the reason a refusal, and one line naming the record written with its counts.

## Exit status

- 0: the record is written. A testcase that maps to no test is printed and kept. It does not change the status.
- 1: nothing written. A required option is missing, or a value names what the specification and its records do not have. Or the results file is refused. Or log wrote the record while the specification has errors. Then: Read the lines on standard output and the reason on standard error: give each missing option, move the results file under records/, or correct the value named, and run it again.
- 2: usage error, or a file that could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
