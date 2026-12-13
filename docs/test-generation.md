# Tests from the specification: the golden path and the red paths that matter

A specification already says what its tests must show. Every subject (an
operation, a command, a page, a constraint, a transition) has a path that
succeeds and paths that are refused. The validator derives the refused ones
from what the design declares. These are the limits, formats, permissions,
relations, states and responses. This document is the design of the step
after that. The step writes those derived cases as tests and chooses which
red paths to write when there are too many. It says in the specification why
each was chosen and what was left out. It also turns the tests into runnable
code on each stack. The first implementation item is built. It holds harm,
mistakes, the rank of each derived case and the narrowed warning. It also
holds the left-out section of the test plan and the Harm column. The second
is built too. It holds the success case of every subject, the acceptance
case per criterion and the paths of a state machine. It also holds the
decision-table cases of a check constraint. So is the third: `fixture`,
`input` and `expect` on a test, checked against the design. And the fourth:
`specarch derive`, which writes the drafts. The fifth: the Go test plug-in.
The sixth: the concepts the waiting red paths needed, dependencies with a
time limit, an idempotency key, validity, sessions and guards, with their
derived cases. And the seventh: the Swift and Dart test plug-ins, Dart
serving Flutter. And the eighth: the drafts carry the call that the design
fixes. `--fill` adds the call to tests that have none. The test plan counts
the bodies still written by hand. And the ninth: the test package that runs
every path in a customer's environment, and test scripts read into the
specification. The items are listed at the end.

The standards are ISO/IEC/IEEE 29119-4:2021 for the techniques and their
coverage measures. ISO/IEC/IEEE 29119-1:2022 says why a test set is a sample
chosen by risk and not every combination. See 4.1.6 (exhaustive testing and
sampling), and 4.2.2 and 4.2.3 (risks and requirements as the basis of a
test strategy).

## What exists

- Design tests are in `tests/<name>/test.yaml`, one subject each, golden or
  red, system or acceptance. Each has `given`, `when` and `then` in plain
  words. `covers` names the derived cases that the test covers. `verifies`
  names the requirements that it shows met (`docs/conventions.md`, Tests).
- Derived cases: the validator lists, per subject, the cases that the rest
  of the specification implies. These are a missing required field, and a
  value just outside each limit and exactly on it. They are also a value in
  the wrong form, not one of the values of the enum, or not a valid format.
  Next are a denial without the permission (or when not signed in, for
  `signedIn`), not found and duplicate. Last are a channel that fails, each
  4xx or 5xx response, each non-zero exit code, a constraint violated and a
  move from the wrong state. The validator warns for every one that no test
  covers, with a test to copy.
- Worked examples: each algorithm's examples are checked against its
  formula, and the plan for the tests target is one unit test per example.
- Documents: the test plan lists every test under its subject; the
  traceability matrix shows which requirement each test verifies.

The derivation is already equivalence partitioning (29119-4, 5.2.1: one case
per partition that a limit or an enum creates). It is boundary value
analysis (5.2.3: just outside and exactly on each limit) and syntax testing
(5.2.4: a pattern or a format broken). It is also the invalid half of state
transition testing (5.2.8: a move from a state that the transition does not
leave). Some things are missing. These are the writing of the tests, the
choice among the red cases and the golden path of a flow. They are also
structured data that a generator can run, and the generator itself.

## What the specification says, so that tests can be derived

### Preconditions, inputs and the expected outcome

`given`, `when` and `then` stay: they are what a reader checks and what
the test plan prints. A test may add three structured keys beside them,
in the design's own vocabulary, for the generator:

| Key | Holds |
|---|---|
| `fixture` | the state before: records that exist, as entity name to a list of records with their fields; and `caller`, the role making the call, or `public` |
| `input` | what the call carries: for an operation, its parameters and body fields by name; for a command, its `arguments` and `options`; for a page, its route parameters and the action taken; for a files route, `file`, the path of the file under the prefix |
| `expect` | the outcome: for an operation, the `status` and the fields of the `body` that matter; for a command, the `exit` status and lines of `standardOutput`; for a constraint or transition, the `state` after, as entity name to records; and `emits`, the messages published, or `emitsNothing` |

A value has the type that the design gives the field. You write it as worked
examples write theirs (`docs/conventions.md`, Expressions). A decimal and an
int64 carried as text are quoted strings. A date is a quoted date and a
timestamp is a quoted RFC 3339 instant. The validator checks the keys
against the design. The entity and fields of a fixture exist and the values
have their types. The names of an input are the parameters and body fields
of the operation, or the arguments and options of the command. An expected
status is one of the responses of the operation. An expected exit is one of
the exit codes of the command. An expected message is one that the subject
emits. The same checker that evaluates worked examples evaluates the fixture
against the entity's check constraints, so a fixture that could not exist is
refused.

A test folder may still hold data files in the form that the generated test
code wants. They hold what the structure cannot say: a large document, a
binary payload or a screenshot to compare. A generator reads the structured
keys for what they cover and the files for the rest, never both for the same
thing. A test with `input` has no `input/` folder, and a test with `expect`
has no `expected/` folder (`test_data`, a new rule). So there is one way to
say each thing.

Written out, for an operation, a command and a constraint:

    fixture:
      caller: librarian
      Member: [{ id: "6f1c...", tier: standard }]
    input: { memberId: "6f1c...", bookId: "9b2e..." }
    expect:
      status: 201
      body: { status: open }
      emits: [loan.lifecycle/LoanCreated]

    input: { arguments: { paths: spec }, options: { check: true } }
    expect: { exit: 0, standardOutput: ["specarch: 1 input checked: 0 errors"] }

    expect: { state: { Loan: [{ status: returned }] }, emitsNothing: true }

`caller` is a role of the specification or `public`. A record names only the
fields that matter. The check constraints are evaluated on the fields that
it gives. A constraint that names a left-out field is not evaluated. A
command's `arguments` are its arguments by name, a list of values for a
repeatable one, and its `options` its options by name. A page's input is its
route parameters and `action`, the label of one of its actions. The input of
a files route is `file` alone, which is what follows the prefix. The prefix
itself is a folder that the route answers with 404. The other routes take no
input. `status` and `exit` are whole numbers; `body` holds fields of the
entity the response with that status returns, when it returns one. `emits`
and `emitsNothing` are not both given. Every one of these checks reports as
`test_data`.

### Error definitions

The error definitions are the ones that the design already has, and you add
no second list. These are the 4xx and 5xx responses of an operation with
their descriptions, and the non-zero exit codes of a command with their
meanings. They are also the `message` of a constraint and the refusal of a
transition from the wrong state. A derived red case names the one it
expects; a generated test asserts it.

### Criticality

A requirement may say what is at stake when it is not met:

    requirements:
      LIB-3:
        statement: A member shall have at most three open loans.
        harm: [money]

`harm` is a list from a fixed set: `data-loss`, `money`, `security`,
`safety`, `privacy`, `availability`. A requirement is critical when its
`harm` names any of them. `priority: must` is a release decision (a release
without it is not acceptable). It does not make a requirement critical. A
must requirement about the colour of a button has no harm, and a could
requirement about a backup can lose data. Privacy and availability are the
two values beyond the ones that the requirement asked for. A regulation and
an operations team ask about them in the same breath as the others. They are
a decision made here, for review.

A subject inherits the harm of the requirements that its own `satisfies`
names (a constraint or a transition does not take that of its entity). Every
derived case of a critical subject, golden or red, is critical. The
traceability matrices show the harm in a Harm column once a requirement
names one.

### How often users get a field wrong

Most red cases are user mistakes, and some mistakes are made every day while
others almost never happen. The default comes from a fixed table of case
kinds, below. The table is the error guessing of 29119-4 (5.4.1), written
down once rather than guessed afresh per project. A field may say otherwise:

    fullName: { type: string, maxLength: 200, mistakes: rare }
    email: { type: string, format: email, mistakes: frequent }

`mistakes` is `frequent` or `rare`, and moves every case about that field to
that frequency. There is no override at the subject level. The cases of a
subject are about its fields, and a frequency that is not about a field is
not a user mistake.

| Case kind | Default frequency | Why |
|---|---|---|
| missing required field | frequent | the commonest mistake a client or a form makes |
| not matching its pattern, not a valid format | frequent | typos |
| not one of its values | frequent | a stale client, a misspelt value |
| shorter than, longer than, below minimum, above maximum | occasional | happens, but a form usually stops it |
| at minimum, at maximum, of N characters (golden) | occasional | the boundary that shows the limit is right |
| denied without the permission | frequent | every role meets the screen it may not use |
| denied when not signed in (`signedIn`) | frequent | a link opened before signing in, a session ended |
| not found | frequent | a stale link, a deleted record |
| duplicate | occasional | a double submit, a re-import |
| dependency fails, dependency times out | rare | but critical by nature, see below |
| repeated with the same key | frequent | a client retries every lost answer |
| key reused for another request | occasional | a client bug |
| expired, not yet valid | occasional | a record used past its validity |
| denied with expired session | frequent | every user meets it after a pause |
| shows only the rows of a role, a record outside the rows is not found, a change outside the rows is refused, a job acts only on the rows | frequent | a caller reaching for another's records, by mistake or on purpose |
| refused for every caller, refused for a signed-in person | frequent | a closed route, or a machine route a person calls by mistake |
| refused for every caller not listed, refused through a client not listed, refused at a version outside the admitted range | occasional | a client or an application the specification does not admit there |
| denied with expired token | frequent | every user meets it after a pause |
| a check fails on a token, refused with a token for another audience | occasional | a token minted elsewhere, or for another service |
| refused when the actor is the subject, refused with a caller not listed in via, the confused deputy's token forms | rare | an attack rather than a mistake |
| refused with a bad signature, refused for a service's own token | rare | an attack rather than a mistake; chosen through the harm of the requirements the route satisfies |
| forwarded to a dependency (golden), refused with no token, refused with a bad signature, at a gateway | frequent | every request through a gateway carries a token, and the gateway is the one place it is checked before the service (ADR-141) |
| refused with an unknown claim value, at a gateway | occasional | a token minted for a service the table does not hold |
| refused with a claim naming two forwarded services | rare | a token minted for two services at once |
| guard precondition fails | occasional | a stale screen |
| concurrent write | rare | but critical by nature, see below |
| response 4xx or 5xx not covered above | occasional | |
| from wrong state | frequent | a retried request after the state moved on |
| violates a check constraint | occasional | |
| usage error, exit N | frequent | a command is typed by hand |

Some cases stop a dependency (`dependency fails`, `dependency times out`) or
need two writers at once (`concurrent write`). Such a case is treated as
critical for any harm of the subject, because nobody exercises it by hand.

## Which red cases are written

Every derived case has a rank:

| Rank | When |
|---|---|
| critical | the subject is critical, or the case is one nobody exercises by hand: a failing or slow dependency, two writers on one record |
| frequent | the case's frequency is frequent, by the table or by `mistakes` |
| other | everything else |

The cases written by default are the critical and the frequent ones. The
others are left out and listed, not forgotten. The test plan gains a section
"Derived cases left out". It has one row per case with its subject and its
scenario. The row gives the reason in words ("occasional case, and operation
createItem satisfies no requirement with a harm"). The reason is computed
from the
specification, so writing a test for a case removes its row. Every row has
rank other, so the table names the scenario in its place. The validator's
`test_case_missing` warning then names only the chosen cases that no test
covers; the left-out ones are the test plan's to show. The owner adds a
left-out case by writing its test, as today.

The test itself holds the reason that each written case was chosen. A
derived test carries `origin: inferred` and a `why`. The `why` says the
derivation and the rank ("Derived from the maximum of copiesOwned; frequent:
a boundary users meet on every edit"). The specification therefore records
both halves
of what the requirement asked: why each red case is there, and what was left
out and why.

This is the sampling that 29119-1 asks for (4.1.6). You cannot run every
combination, so you choose the sample by risk (4.2.2, 4.2.3). You read the
risk from the specification, not from the memory of a tester.

## The golden paths

A golden test per subject exists today as a derived requirement (every
subject needs one) without a derived body. Three golden paths are
derivable:

- Per subject, the golden test is one of these. It is the success response
  of an operation (its 2xx response), or the exit 0 of a command. It is also
  the page opened by a caller who may. The fixture of an operation satisfies
  every constraint of the entity
  that it touches. Its caller holds the permission. `expect` comes from the
  design. `fixture` and `input` come from the fields of the entity with a
  value inside every limit.
- Per requirement: one acceptance test per `acceptance` criterion of a
  requirement, with `level: acceptance`, `verifies` naming the requirement,
  and the criterion as its `then`. This is requirements-based testing
  (29119-4, 5.2.12). Its coverage measure (6.2.12) is the share of
  acceptance criteria that have a test. The traceability matrix already
  shows it as the verified-by column.
- Per flow: an entity with a state field is a state machine. The scenario
  testing of 29119-4 (5.2.9) gives one golden test per path from the initial
  state to each terminal state. The initial state is the `from` that no
  transition reaches. A terminal state is a `to` that no transition leaves.
  The trigger of each step is a `when`. For the library example that is open
  to returned, open to overdue to returned, open to lost and open to overdue
  to lost. State transition coverage (6.2.8) at 0-switch is every valid
  transition exercised once, which these paths reach. It is also every
  invalid move from a state, which `from wrong state` already covers. A
  process whose steps are not transitions of one entity waits for
  `workflows`, step 3 of `docs/meta-model-0.2.md`.

A check constraint with `&&` or `||` is a decision table (29119-4, 5.2.6).
It has one red case per way that the expression can be false. Each clause of
an `&&` is false alone, and every disjunct of an `||` is false at once. The
case names the false clauses in the text of the expression itself, such as
`violates copies_in_range: copies >= 0 is false`. It does not use prose such
as "copies below zero". The Go and the Swift build would have to write that
prose the same way from two parsers. The source text is already the same in
both. A constraint false in only one way, such as
`returnedAt == null || returnedAt >= loanedAt`, keeps the plain
`violates <constraint>`. Decision table coverage (6.2.6) is each rule
exercised once.

A test names these subjects as `requirement: LIB-3`, its cases
`acceptance 1` and on, and `entity: Loan` alone, its cases the paths such
as `open to overdue to returned`. The paths take the transitions in
document order and never visit a state twice, so both builds list them
alike.

## The red paths and the concepts they rest on

The requirement's examples of red paths, each with the concept of the
meta-model it is derived from (`docs/conventions.md` has each concept):

| Red path | Derived from |
|---|---|
| invalid, empty or misspelt input | the limits, patterns, enums and formats of the fields |
| permission denied | the permission |
| missing record | a path parameter, or a body field that is the `via` of a relation (`not found`) |
| duplicate, double submit, back and retry | a unique constraint (`duplicate`), a transition (`from wrong state`), and an `idempotencyKey` on the operation (`repeated with the same <key>`, `<key> reused for another request`) |
| limits | the boundary cases |
| dependency down | a channel the operation `emits` on, or a dependency it `calls` (`dependency fails`) |
| timeout | the dependency's `timeout` (`dependency times out`) |
| expired data | `validity` on the entity a body field names (`expired`, `not yet valid`) |
| session expiry | the `session` (`denied with expired session`, for every permission other than public) |
| callers | the route's `callers`, `nobody` and the clients (`refused for every caller`, `refused for a signed-in person`, `refused for every caller not listed`, `refused with a bad signature from <client>`, `refused with <client> at a version outside its admitted range`, `refused for a service's own token`; a client named by reference to the identity module given in the same run gets the same cases, ADR-171) and a role's `through` (`refused through a client not listed for <role>`), or a role of the identity module given in the same run whose `through` names the permission by reference (`refused through a client not listed for <role> of <identity module>`, ADR-171) |
| tokens | the token an operation accepts (`denied with expired <token>`, `<check> fails on <token>`, `refused when the actor is the subject`, `refused with a token for another audience`), its `via` (`refused with a caller not listed in via`) and, once a service exists, the deputy's token forms (`refused for a person's token requested by a service with no actor`, `refused with a req_wl that is not an edge`, `refused with a txn differing from the one received`, `refused with a scope no edge of its chain checked`); each ends with its security event once `securityEvents` is declared, here or in the identity module given in the same run, and with the event's identifier `<trustDomain>/events/<rule>` once a trust domain is (ADR-171) |
| rows | a role's `rows` rule over the entity an operation reads or writes, where the role holds the operation's permission (`shows only the rows of <role>` for a list, `a record outside the rows of <role> is not found` for a read by key, `a change outside the rows of <role> is refused` for a write), and over an entity a job acting as the role reads or writes (`acts only on the rows of <role> in <entity>`) |
| concurrency | the `guard` on the operation or command (`concurrent write`, and `guard precondition fails`) |
| gateways | a gateway's token, claim and forwards (`forwarded to <dependency>`, golden, per forward; `refused with no token`, `refused with a bad signature`, `denied with expired <token>`, `refused with an unknown <claim>`, and `refused with a <claim> naming two forwarded services` for `aud` or a claim whose type is an array) and every dependency it forwards to or calls (`dependency fails`, `dependency times out`) |

Each concept was chosen for what a test can set up from outside. That is a
dependency that fails or stalls, a key sent twice or a record past its date.
It is also a session past its limit, or a record changed under a writer.
What a test
cannot set up from outside is not derived, such as the postcondition of a
guard. The `recordsChanged` of the guard is for the emitted script that
checks it after the change.

## The verb that writes the tests

`specarch derive <folder>...` writes a test folder `tests/<name>/test.yaml`
for every chosen derived case that no test covers. It holds the subject, the
scenario, the level, `covers`, and `given`, `when` and `then` as the
derivation words them. It holds `verifies` from the `satisfies` of the
subject, and `origin: inferred` with the `why` above. It also holds
`fixture`, `input` and `expect` where the derivation can fill them. For a
missing field, that is the input without it. For a boundary, it is the value
on or past it. For a wrong state, it is a fixture in another state. For a
success, it is the response and a fixture inside every limit. The name is
the one the validator suggests. A draft is not written when another draft or
a test of another subject takes its name. derive names both on standard
error and exits 1. Writing one of the two would leave the other unwritten
with nothing said.

The verb goes from the specification to more specification, a direction that
ADR-013 does not have. `derive` names it, and it is one verb because the
derivation is one. What it writes is a draft that the author completes, not
a generated output. It has no header and no `--check`. It never overwrites a
test folder that exists, so an edited test stays as the author left it. It
skips a subject that a must or should question blocks and names it on
standard error. A test of a half-defined element would be a placeholder.
Writing tests changes the specification's files, so it voids an approval, as
any edit does. Exit 0 means that it wrote or had nothing to write. Exit 1
means that the specification has errors. Exit 2 means a usage or read error,
or a specification that keeps its tests in its root file. Each derived test
needs a folder of its own.

The design fixes the structured data that derive fills (ADR-213). So the
`tests` target writes the body of the test rather than leaving it for you to
write by hand. For the case of an operation, it drafts the whole call when
the operation declares the status that the case answers. These are the
success status, 403 for a denied case and 404 for a not-found case. They are
also 401 for one denied when not signed in, and 400, or 422 when there is no 400.
The last two serve a missing field, a value of the wrong form, or a value on
or past a limit. The call has a `caller` that holds the permission (for a
denied case the first role by name that does not). It has a value inside
every limit of each required parameter and body field. The value comes from
the `example`, `default`, first `examples` item or first value of the enum,
or from its type. A `uuid` comes from the name of the field. The field that
the case is about is left out, or set to the value on or past its limit, or
of the wrong form. The call also has a record, by its one-field primary key,
of each entity that a relation or a path parameter names. That relation is
the one of a body field, and `memberId` names `Member` keyed by `id`. The
record that a not-found case looks for is left out. derive never writes a
value that `test_data` would refuse, such as a malformed date or a value not
of an enum. So such a case keeps the status and the caller alone. So does a
call with a required object, list or patterned field. So do the cases whose
set-up the data cannot say (`response <status>`,
`repeated with the same <key>`, `denied with expired session`). A command's
success and exit cases carry their `exit`.

`specarch derive --fill` adds the same data to the existing tests that have
none of `fixture`, `input` and `expect`, no `input/` or `expected/` folder
and no `notApplicable`. It adds the data of the case that the test covers,
or of the success when a golden test covers none. A test of several cases is
filled when the data of one case holds what the others give, as
`not found memberId` holds `response 404`. Some tests are named with the
reason and left as they are. These are tests whose cases draft different
data, such as four missing fields. They are also tests with a case that
drafts nothing, or keeps its status alone while the data of another differs.
One call shows one case, and the data of the others would leave that case
unchecked. The reason names why such a case keeps its status alone. It can
be a value that its field does not take, or a value that derive does not
make. It can be a required field that derive can make no value for. It can
be that no record has the name of the field. A field names a record only in
two ways. One is as the `via` of a relation. The other is as a path
parameter named after an entity and its key, as `memberId` names `Member`.
It can be that no role holds the
permission. derive takes a role that the `given` or `when` of the test names
as the caller. The role must hold the permission as the drafted one does, or
must lack it in the same way. The lines go at the end of the file and
nothing else in it changes. The
author reads them against the words of the test, which the data cannot read.
The idea comes from the tasks step of Spec Kit. It turns every item of a
specification into something that runs, rather than text to turn into code.

When an implementation file declares the `tests` target, the test plan says
how many of the tests that apply that target writes with their bodies. It
counts them by kind of subject, so the bodies still owed are a number, not a
surprise when the suite is first run.

## From the tests to code

The code is a generator target, `tests`, a plug-in per stack as
`docs/generators.md` describes, Go first. `specarch generate tests` runs
`specarch-gen-tests-go` for an implementation file whose language is Go. The
reason is that `specarch` looks up a plug-in named for the stack of the file
first. It reads the tests and the worked examples, and the
`testing` and `mappings` of the implementation file. `testing` holds the
framework and how the suites run. `mappings` says which type, table, handler
or function each design element is on this stack. It writes one test per
design test and one per worked example into the folder that the target owns:

- `fixture` becomes the setup. It inserts records through the mapping of the
  entity (a table, a repository, a constructor). It signs in the caller as
  the role. `input` becomes the call through the mapping of the operation.
  That is an HTTP request to the handler under test, a command run with its
  arguments or a page opened. It is also a route requested with GET at its
  path. Last is a files route at the prefix followed by `input.file`. A
  files route test
  that names no file gets a body to write by hand, and it says so. `expect`
  becomes the assertions, each named by the key that it checks. `given`,
  `when` and `then` go in as comments, so the generated test reads as the
  specification does.
- A test without structured keys becomes a test with the three marked steps
  and a body that the implementation fills in, as `docs/generators.md` says
  today. The generated file names it as needing a body. The suite of the
  implementation file that runs it fails until you write one.
- A worked example becomes a unit test. The test calls the mapped function
  of the algorithm with the inputs. It asserts the expected value in its
  exact type, decimals as decimals.
- A test marked `notApplicable` becomes no test; its reason goes in the
  file's header. A test of a subject that an open question blocks is not
  generated; the gate of `docs/refinement.md` already refuses the target.

What is stack-specific stays in the implementation file. That is the
framework and its assertion style, and how a caller signs in (a header, a
token, a session). It is also how records are inserted and where the
generated files go. The
Swift and Dart plug-ins are `specarch-gen-tests-swift` for Swift Testing and
`specarch-gen-tests-dart` for `package:test` or `flutter_test`. They read
the specification into the same tests as the Go one and differ only there
and in the language. The language of a Flutter app is Dart.
`docs/generators.md` has what each writes and what the project writes beside
it, ADR-041 the reasons.

Given the estate, the same target writes an integration test per call into
another module, from the side of the caller. It holds the request and the
answer that the design of the called module declares. It holds the
permission that it needs, the fields that it requires and the other answers
that it declares. It also holds its failure and the time limit of the
caller. There is one file per module called (ADR-226, `docs/generators.md`,
Integration tests across an estate).

## The test package

The tests above run inside the project, through its harness. A customer
accepts a delivered system in the environment of the customer. The people
who accept it have neither the code nor the harness. They are asked which
paths of the specification work there: the golden paths, the red paths and
the ones that no test covers yet. The test package is those paths as data,
made for one environment and run from outside (ADR-233):

    specarch generate tests --package acceptance --out package spec
    specarch run --callers callers.yaml --setup ./put-records --results records/evidence/TR-4-junit.xml package
    specarch log test-run --results records/evidence/TR-4-junit.xml --environment acceptance --at 2026-11-04T10:00:00+07:00 --by customer-it spec

`generate tests --package <environment>` writes one file,
`specarch-test-package.yaml`, built into `specarch`, since a package belongs
to no stack. Its cases are every test of the specification and every chosen
derived case that no test covers. `specarch derive` drafts these cases and
derive names them, so the paths that no test covers run too. A case is a
request. It has the method, the path with its path parameters written in,
the query, the header and cookie parameters and the JSON body. It has the
role
of the caller, the records that the fixture needs, and the status and body
fields that its answer must show. `info.wireNames` names the properties of a
body on the wire. A case can also be the reason that it cannot run from
outside. That is: the specification gives no request, or the case is a
command or a page, the envelope of a handshake or a streamed file. The
reason can also be a caller with properties of its own, or an outcome that
only the state shows. It can be a denied case without a drafted caller. Last
is an API
served in the dxlib dialect, because the package does not write its
envelope. What a request from outside cannot see, the state after and the
messages emitted, is named as not checked. The servers are those of the
environment's deployments that answer requests, from the implementation
files. A test that an open must or should question holds up is left out and
listed with its questions. It joins the package when they are answered.
Every other open question and the approval gate the package as they gate
every target. The derived cases of rank other are listed under `leftOut`
with why, as the test plan lists them, and are not run. The package runs the
sample chosen by risk, not every case. The results carry no time, timestamp
or host name, although the JUnit schema of Ant asks for it.
`log test-run --at` records the instant with its offset. The progress lines
show the durations (ADR-233).

`specarch run` reads the package, never the specification, so it runs where
the specification is not. A role signs in with the headers that a callers
file gives it. A case that needs records runs a setup program first, with
the records as JSON on its standard input. Neither goes into the package or
the results. A case without what it needs is skipped with that reason. The
results are JUnit XML, one testcase per case. `log test-run` maps each back
to its test, or for a derived case to the element of its subject, so the
testruns document counts it there.

| Stack-neutral, in the package | Given when it runs, never in the package |
|---|---|
| the requests, the expected statuses and body fields, the records a case needs, the roles | the address, when not the deployment's; the headers that sign each role in; the program that puts records in place |

`specarch extract tests` reads a script that the team already had, with a
question for each part that the script leaves out (`docs/extraction.md`,
step 24). Such a test is held back the same way until its questions are
decided. Then it runs with the rest.

## Traceability

Nothing new is needed. A derived test carries `verifies` from the
`satisfies` of its subject. So the traceability matrix shows the tests of
each requirement, and the test plan shows each test under its subject with
its `covers`. The two additions are the harm column in the matrix and the
"Derived cases left out" section in the plan.

## Partial specifications

`derive` and the `tests` target read every design section. So a must or
should question that blocks an element holds up the tests of the subjects of
that element. `derive` skips them and says so. `generate tests` refuses as
every target does. `specarch gaps` shows the `tests` target as waiting on
those questions. A subject whose elements carry `origin: inferred` gets its
tests like any other. The tests then show the inference to the reviewer,
which is one reason to write them early.

## Stack-neutral and stack-specific

| In the specification | In the implementation file |
|---|---|
| `harm` on requirements, `mistakes` on fields | |
| tests with `fixture`, `input`, `expect` in the design's vocabulary | the framework, the assertion style, how a caller is signed in, how records are inserted |
| the derived cases, their ranks and the reasons | which design element maps to which type, table, handler or function |
| | the output folder of the `tests` target and the plug-in's tool |

## Implementation items

In order; each changes the specification of `specarch` first, both
validator builds where it adds a rule, and the conformance cases.

1. Built. `harm` is on requirements, `mistakes` is on fields, and each
   derived case has a rank and the "chosen" rule. `test_case_missing` warns
   for chosen cases only. The test plan gains "Derived cases left out", and
   the traceability matrix gains the harm column. Both builds; the
   conformance case `validate-derived-cases-listed` changes with it.
2. Built. The golden derivations are the success case per subject with its
   expected outcome. They are also the acceptance test per criterion (a
   `requirement` subject). Last are the paths of a state machine (an
   `entity` subject alone). Also the decision-table cases of a check
   constraint. Both builds,
   with cases; the test plan draws each state machine with its paths.
3. Built. `fixture`, `input` and `expect` are on a test. The rule
   `test_data` checks them against the design, including a fixture evaluated
   against the constraints of the entity. Both builds.
4. Built. `specarch derive`. Go only, like the other verbs that write.
5. Built. The `tests` target for Go is `specarch-gen-tests-go`. It maps
   fixture, input and expect through the implementation file and a harness
   that the project writes. Worked examples become unit tests. A
   hand-written test of a real project must serve as the acceptance test
   that `docs/generators.md` asks of every emitter. Until then, the tests of
   the library lending example are compiled beside a harness that does
   nothing.
6. Built. These are the concepts that the waiting red paths needed. An
   operation has `dependencies` with a `timeout`, `calls` and
   `idempotencyKey`. They are also `validity` on an entity,
   `session`, and `guard` on an operation or a command. Each has its rule
   and its derived cases. Both builds, with cases; the techspec shows each.
7. Built. The `tests` target for Swift and Dart is
   `specarch-gen-tests-swift` for Swift Testing and
   `specarch-gen-tests-dart` for `package:test` or `flutter_test`. It uses
   the tests of the Go plug-in through a harness of the same shape. No
   project on either stack has a hand-written test to serve as the
   acceptance test yet. So, as for Go, the tests of the library lending
   example are built beside an idle harness. Swift builds them and Dart
   analyzes them. The first real project on each stack repeats the check
   against its own test.
8. Built. Draft data comes where the design fixes it, with `specarch derive --fill`.
   The test plan counts the tests that get a
generated body (ADR-213). derive
   drafts no call for a page yet. The `tests`
   target writes the body of a page test that gives its input or expect. The
   `tests` target still makes no call for some subjects. These are a
   constraint, a transition, a workflow, a job, a flow and a requirement.
   Giving it one is the next item,
   since it changes the harness that each plug-in asks the project for.
9. Built. These are the test package and its run (ADR-233, SA-128). The
   commands are `generate tests --package <environment>`, `specarch run` and
   `log test-run`. The last maps a derived case to the element of its
   subject.
   `extract tests` and merge read a test script that the team already had
   (ADR-235, SA-131). It joins the package when its questions are decided.
   Cases `spec/tests/generate-tests-package`,
   `run-package-skips`, `run-package-no-answer`, `run-package-servers`,
   `run-usage-error` and `log-test-run-maps-derived-cases`;
   `TestTestPackageRuns` runs a package against a fixture service. Left out:
   a run of a command, a page or a handshake from outside. Also left out is
   the state after, which only the suite of the project checks.
