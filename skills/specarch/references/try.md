# specarch try

```
specarch try <name> <folder> [--example <example>] [--inputs <inputs>] [--file <file>]
```

Evaluate an algorithm, or the mappings of an operation's calls, on their worked examples and print each step.

Validates its input first and prints the errors of an invalid
specification. Then it works on what could be read (ADR-065). The
example_mismatch and example_error lines of the examples evaluated are
not printed, since their evaluations say the same with their steps. An
example not evaluated, with --example or --inputs, keeps its line.
Finds the algorithm by its name in the merged `algorithms` section. It
refuses when there is none of that name, and names the ones there are.
It refuses when the algorithm has no formula or table. It refuses when
the formula does not parse or check, or the table cannot be read; the
validator's lines above say why. It refuses when the algorithm has no
worked example and `--inputs` is not given.

With `--file`, the algorithm of that name is read from the file, in
place of the specification's. The file is a design fragment holding
`algorithms`. Each key the file gives takes the place of the
specification's key of that name, and the others are kept. So a
proposed formula is tried on the examples the specification holds. An
algorithm only the file holds is tried as the file gives it. The
specification is validated with the file's algorithm in it, so a
problem of the proposal is a line at the file. The specification's own
files are not changed.

Evaluates the formula on each worked example, or on the one named by
`--example`. Or it evaluates it once on `--inputs`, a YAML mapping
written as an example's `inputs` is. Each value is read as the
validator reads an example's (ADR-004). The evaluator is the
validator's, and it reads the specification's `timeZone` for date() of
an instant (ADR-193).

Prints a summary line first. It gives the algorithm's name and how
many evaluations pass, fail, cannot be computed and cannot be read.
Then for each evaluation it prints a line with its number and name, or
`given inputs`, and its outcome. Indented lines follow. They give the
inputs in the order the algorithm declares them. They give one line
per operation and call of the formula, in the order they were
computed. Each such line gives the sub-expression, written in the
subset's own form, and the value it gave (ADR-195). Last comes the
result with the expected value. A literal or a name is not a step. The
operand of && or || not read and the branch of ?: not taken are not
printed. A value is written as a worked example writes it, so it can
be copied into one. A decimal is in quotes at the scale the type check
gives the sub-expression. When its scale is not fixed, it has up to 20
places. A date, an instant and a duration are in quotes, the duration
in ISO 8601 (ADR-195). The result is written at the output's type. The
formula's type may not fit the output, such as a decimal of no fixed
scale for an output of scale 2. Then the evaluation fails, and its
result is written at the formula's own type, so the value compared
shows. The line after it says why. An evaluation that cannot be
computed ends with the reason, after the steps computed before it. One
whose inputs cannot be read says which and why.

An algorithm given as a decision table (ADR-199) is evaluated on each
rule's example first, `rule N`. Then it is evaluated on each worked
example. `--example` and `--inputs` leave the rules out. The summary
counts the rules and the examples. Each step is a rule tested, in
order, with its conditions as written and whether it matches. Under
hit policy first, the steps go up to the rule that matches. Under
unique, they cover every rule. An evaluation that no rule matches
cannot be computed and says which. Under unique, an evaluation that
more than one rule matches cannot be computed either. A rule no inputs
reach cannot be computed; the rules before it match all it matches.

The name may instead be an operation's operationId. Then the worked
examples of the mappings of its calls are evaluated, or the one
--example names (ADR-207). A name that is both an algorithm's and an
operation's is refused, naming both. An operation whose calls have no
mapping example is refused. So is one whose examples are all on calls
through another specification's paths, which are read and not
evaluated. --inputs and --file read an algorithm, so they are refused
with an operation. An algorithm not found is refused, naming the
algorithms there are. When there are any, the refusal also names the
operations whose calls have mapping examples.

For each call whose mapping has examples it prints a summary line. The
line gives the operation and the call as the derived cases name it
(the dependency and the operation called). It gives how many examples
pass, fail, cannot be computed and cannot be read. Then it prints each
example's line and indented lines. They give its inputs in the order
send reads them. For each field sent, they give the steps of its
expression and a line with the value sent beside the expected one. The
outcome follows when it does not hold, or the reason it cannot be
computed. Then they give the answer in the order receive reads it, and
the same for each field kept. An example whose values cannot be read
says which and why. The example_mismatch and example_error lines of
the examples evaluated are not printed.

## Arguments

- `<name>` (required): The name of the algorithm, as the algorithms section has it, such as lateFee. Or the operationId of an operation whose calls have mapping examples, such as returnLoan.
- `<folder>` (required): The folder holding the specification.

## Options

- `--example <example>`: Evaluate only the worked example of this name.
- `--inputs <inputs>`: Evaluate once on these inputs, a YAML mapping written as an example's inputs are, such as '{ daysLate: 7, dailyRate: "0.50", replacementCost: "25.00" }'; not with --example.
- `--file <file>`: A design fragment holding algorithms, whose algorithm of this name is read in place of the specification's, key by key.

## Reads

- `{folder}`: The specification and its implementation files.
- `{file}`: The proposed algorithm, with --file.

## Standard output

The errors of an invalid specification, then the summary line and, for each evaluation, its line, its inputs, its steps and its result; with --json the Go build adds the evaluations as data under try, or an operation's under tryOperation.

## Standard error

A usage message on a usage error, and the reason a refusal.

## Exit status

- 0: every evaluation is computed and every example evaluated holds.
- 1: refused, the algorithm, the operation or the example is not the specification's, a name is both an algorithm's and an operation's, --inputs or --file is given with an operation, or the formula does not check or the table cannot be read; or a rule no inputs reach, or an example fails, cannot be computed or cannot be read; or the specification has errors. Then: Read the refusal on standard error or the failing evaluation's lines, and correct the formula, the example or the command line, or run specarch validate and settle the errors.
- 2: usage error, or a folder or file that could not be read. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
