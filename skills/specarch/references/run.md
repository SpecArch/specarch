# specarch run

```
specarch run <package> [--results <results>] [--base-url <base-url>] [--server <server>] [--callers <callers>] [--setup <setup>] [--dry-run]
```

Run a test package against its environment and write the results as JUnit XML.

Reads a test package: the folder `specarch generate tests --package`
wrote, or its file `specarch-test-package.yaml`. It refuses with exit
2 a file that is not one, or one of another format version. It reads
nothing of the specification, so the package runs where the
specification is not (ADR-233).

The requests go to `--base-url`, or to the server of the package that
`--server` names, or to the package's one server. With several servers
and neither option, it refuses with exit 2, naming each server with
its deployment and address. A `--server` that names none is refused
the same way. Each case runs in the package's order.

- The package can mark a case skipped. The reasons are no request
  the specification gives, a command, a page, a handshake or a
  streamed file. They are also a caller with properties of its own, or
  an outcome only the state shows. Such a case is reported skipped
  with the package's reason.
- A case whose caller is a role signs in with the headers the file
  `--callers` gives that role. The file is a YAML mapping of role to
  header name and value, such as `librarian: { Authorization: Bearer
  <token> }`. A role the file does not give, or no file, leaves the
  case skipped, naming the role and the option. The headers are never
  written anywhere.
- A case that needs records runs the program `--setup` names first.
  Its one argument is the case's name. Its standard input is a JSON
  object with the case, the caller and the records, as entity name to
  a list of records. Exit 0 means the records are in place. A program
  that exits otherwise errors the case, with its exit status and
  standard error. Without `--setup` such a case is skipped, naming the
  records and the option.
- The request is the case's method and path, with its headers. When
  it has one, the request holds its JSON body and `Content-Type:
  application/json`. It always holds `Accept: application/json`. No
  answer errors the case with what the client said. An answer whose
  status is not the one expected fails the case, naming both and the
  start of the body. A body that lacks a field expected, or holds
  another value, fails it, naming the field and both values. Numbers
  compare by value. A field the case marks numeric compares by value
  when both sides are text. Otherwise the case passes. The case's
  output names as not checked the state after and the messages
  emitted, which a request from outside does not see.

Writes the results to `--results` as JUnit XML. There is one
`testsuite`, named after the specification, its version and the
environment. Its properties are the environment, the server, the
version and the digest. There is one `testcase` per case, named as the
case is. So `specarch log test-run` maps each back to its test or, for
a derived case, to its subject's element. A failure, an error or a
skip carries its message, and a case's output carries its request and
the answer. The file holds no time, timestamp or host name, although
Ant's JUnit schema asks for them. The run's instant is `log test-run
--at`, with its offset. The host is no environment of the
specification. The duration of each case is in its progress line. So
the file changes only with the outcomes and the answers.

Prints one line per case on standard error as it ends: step N of M,
with its outcome, its duration and its reason. Prints one line per
failed or errored case on standard output. Then it prints the tests
the package holds back and the counts, with how to record the run.
With `--dry-run` it makes no request, runs no setup program and writes
nothing. For each case, it prints the request it would make with the
role and the setup it needs. Or it prints that it would skip the case
and why. Then it prints the results file it would write, and exits 0.

## Arguments

- `<package>` (required): The test package, its folder or its file specarch-test-package.yaml.

## Options

- `--results <results>`: The file the JUnit XML results are written to; a folder it names is made.
- `--base-url <base-url>`: The address the requests go to, such as https://staging.library.example, in place of the package's servers.
- `--server <server>`: The server of the package the requests go to, by its name in the deployment.
- `--callers <callers>`: A YAML file of the headers that sign each role in, such as librarian: { Authorization: Bearer <token> }; kept out of the package and the results.
- `--setup <setup>`: A program that puts a case's records in place. It runs before each case that needs records, with the case's name as its argument and the records as JSON on its standard input.
- `--dry-run`: Make no request, run no setup program and write nothing. Print what the run would do with each case: would request <method> <address>, or would skip and why. Print the results file it would write.

## Reads

- `{package}`: The test package.
- `{callers}`: The headers that sign each role in, with --callers.

## Writes

- `{results}`: The results, as JUnit XML.

## Standard output

One line per case that failed or errored, with the case's name and why; with --dry-run, one line per case saying what the run would do, and the results file it would write.

## Standard error

A usage message on a usage error, the reason a refusal, one progress line per case, the tests the package holds back, and the counts.

## Exit status

- 0: the results are written and no case failed or errored; a skipped case does not change the status.
- 1: the results are written and a case failed or errored. Then: Read the failed and errored lines, and each case's output in the results file: settle each failure with the people who own the system or its specification, and record the run with specarch log test-run.
- 2: usage error, a package, callers file or setup program that could not be read or found, no server chosen, or a results file that could not be written. Then: Read the usage message or the reason on standard error, correct the command line, the server or the path it names, and run it again.
