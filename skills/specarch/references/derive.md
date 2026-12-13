# specarch derive

```
specarch derive [--fill] [--dry-run] <paths>...
```

Write a draft test for every derived case that no test covers. With --fill, add the fixture, input and expect that the design fixes to each test that has none.

Validates its input first and writes nothing from an invalid
specification. In a 0.2 file, it runs to settle the errors for a test
it would write (`test_case_missing`, `test_golden_missing`). So those
errors do not stop it; any other error does.

Then it writes the success test for every subject without a golden
test. It writes a test for every chosen derived case that no test
covers. Each test is a folder `tests/<name>/test.yaml`, named as the
validator suggests. It holds the subject, the scenario, the level,
`covers`, `given`, `when` and `then` as the derivation words them. It
holds `verifies` from what the subject satisfies, `origin: inferred`,
and a `why` that says why it chose the case. It holds the `fixture`,
`input` and `expect` that the design fixes. So the tests target writes
a test that runs, and the author does not write its body by hand
(ADR-213).

For an operation, the design fixes the call when the operation
declares the status that the case answers. That status is the success
status, 403 for a denied case, or 404 for a not-found case. It is 401
for a case denied when not signed in. For a missing field, or a value
of the wrong form or outside a limit, it is 400. It is 422 when the
operation has no 400. The call then holds these parts:

- a `caller` that holds the permission, or for a denied case the
  first role by name that does not hold it;
- for each required parameter and body field, a value inside every
  limit. The value is its `example`, its `default`, its first
  `examples` item, or its enum's first value. Else derive makes one
  from its type and limits, and for a `uuid` it makes a UUID from the
  field's name;
- the field that the case is about, left out, or set to the value on
  or past its limit, or of the wrong form;
- a record, by its one-field primary key, of each entity that a body
  field's relation names. A path parameter's name also names one
  (`memberId` for `Member` keyed by `id`). Derive writes no record of
  the entity that a not-found case looks for.

It does not write a value that `test_data` would refuse, such as a
malformed date or a value not of an enum. It does not write the call
when it can make no value for a required field. Such a field is an
object, a list or a field with a `pattern`. Such a case keeps the
status and the caller alone. So do `response <status>`, `repeated with
the same <key>` and `denied with expired session`, because the data
cannot say their set-up. A command's success and `exit <code>` cases
carry their exit.

The cases read the identity module when the same run gives it, in an
estate or among the folders given (ADR-171). They read the through of
its roles that names a permission of the specification. They read the
security events and the trust domain that it declares. So each
refusal's `then` names its event and the event's identifier under the
trust domain.

A test takes the name of its subject, then its case:
`create-loan-succeeds`. First derive makes the subject's name a valid
test name: kebab-case with a letter first. A capital starts a word
after a small letter or a digit. In a run of capitals, only the last
one starts a word, when a small letter follows it. So operation
`uploadJSON` gives `upload-json`, and `listJSONUploads` gives
`list-json-uploads`. Validate's suggested test names do the same in
both builds. Then come small letters and digits, and every run of
other characters becomes one hyphen. So requirement `AB-1.2` gives
`ab-1-2-acceptance-1`. A name that starts with no letter takes its
subject key in front. The draft keeps the subject's own name in its
keys and `verifies`.

Two subjects of one key can have different names that give the same
valid name, as `AB-1.2` and `AB-1_2` do. Then each one after the first
in document order takes a suffix, `-2`, `-3`, until its name is free.
Derive asks about it on standard error with `question:`, and it names
the subject that gave the name first. The draft's `why` says it too.
Subjects of different kinds can give the same name: page `sign-in` and
operation `signIn` both give `sign-in`. Then each of them takes its
subject key in front: `page-sign-in-succeeds` and
`operation-sign-in-succeeds`. A draft whose name is still taken is not
written. Another draft can take it, or a test of another subject in
the folder of that name. Derive names the draft, the subject that took
the name and the reason on standard error. It writes the other drafts
and exits 1. It leaves out a draft that a question holds up, as
before.

What it writes is a draft that the author completes, not a generated
output. It has no header and no `--check`, and it never overwrites an
existing test folder. It leaves out a subject that a must or should
question holds up, and it names it on standard error. A test of a
half-defined element would be a placeholder. A question holds up a
subject when it blocks its stage, its section, the element or a part
of it. A block on an operation's method, or a part of one, holds up
that operation alone. A block on the path holds up every method of it.
It refuses a specification that keeps its tests in the root file,
because each derived test needs a folder of its own. Writing tests
changes the specification, so an approval of it no longer holds.

With `--fill`, it also adds that data to each test that has none of
`fixture`, `input` and `expect`. Such a test also has no `input/` or
`expected/` folder and no `notApplicable`. The data is that of the
case it covers, or that of the success when a golden test covers none.
It fills a test of several cases when one case's data holds what the
others give, as `not found memberId` holds `response 404`. It leaves a
test as it is in three conditions and names it on standard error with
the reason:

- its cases draft different data;
- one of its cases drafts nothing;
- one case keeps its status alone and another case's data differs.
  The data of the others would leave that case unchecked.

The reason names why such a case keeps its status alone. The value it
is about is not one that its field takes. Or derive makes no such
value, such as a text not matching a pattern or a list's number of
items. Or derive can make no value for a required field. Or derive
finds no record that the field names. Or no role holds the permission.
Only the same data holds a case that keeps its status alone. So
`missing code` and `code not matching its pattern`, which both keep
400 alone, fill one test. The lines go at the end of the test's file,
and nothing else in it changes. The author reads them against the
test's `given`, `when` and `then`, which the data cannot read. It
prints each test that it fills as it prints a draft.

## Arguments

- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Options

- `--fill`: Also add the fixture, input and expect the design fixes to each test that has none of them.
- `--dry-run`: Write nothing; print each draft test it would write, as would write <path>.

## Reads

- `{paths}`: The specifications.

## Writes

- `tests/<name>/test.yaml under each specification's folder`: One draft test per derived case that no test covers. A `# specarch-problem:` line above its entry marks each problem in it (ADR-066). With --fill, the fixture, input and expect go at the end of each test that had none. No other file changes.

## Standard output

The errors of an invalid specification, one line each; otherwise the path of each test written or filled, one per line.

## Standard error

A usage message on a usage error, the reason on an unreadable path, each test left out, kept, not written or not filled with the reason, a question for each test whose name took a suffix, and the count written and filled.

## Exit status

- 0: the tests were written, or there was nothing to write.
- 1: a specification has errors other than the missing tests that derive writes. Or another draft, or a test of another subject, takes a draft's name. Then: Run specarch validate and settle the errors it prints, or rename the draft it names, then run it again.
- 2: usage error, a path that could not be read or written, or a specification that keeps its tests in the root file. Then: Read the reason on standard error; move tests kept in the root file into the tests stage's folder, or correct the command line or the path it names, and run it again.
