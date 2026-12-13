# specarch decide

```
specarch decide <question> <folder> --by <by> --answer <answer> [--source <source>] [--record <record>] [--date <date>] [--dry-run]
```

Answer an open question with a decision record and take the question out.

Validates its input first and prints the errors of an invalid
specification. Then it works on what could be read (ADR-065). Finds
the question by its ID in the merged `questions` section. It refuses
in these cases:

- there is no question of that ID; the refusal names the open ones;
- `--by` is not a stakeholder of the specification;
- `--source` names a source the root file does not declare;
- `--record` names a record that is not a communication record, or
  not an answer;
- `--record` names one that does not link the question, or one said
  by another role than `--by` (ADR-220). The role that answered a
  question decides the decision that answers it;
- the specification tracks origin and neither `--source` nor
  `--record` is given, since the answer must then be citable;
- `stages` does not list design, where decisions live (ADR-155).

`--source` and `--record` together are a usage error: a decision cites
the one or the other.

Writes the decision record as `design/decisions/<ID>.yaml`, a file of
its own, under the next ID. That ID is `ADR-` and the largest number
any decision carries plus one, at least three digits, `ADR-001` for
the first. The record is accepted, dated `--date` or today, and titled
with the question. Its context is the question with its options, what
it blocked and its Insight. Its decision is the answer. Its
consequences are the entries the question blocked, which are to be
written from the answer. `answers` is the question's ID and
`decidedBy` the stakeholder. With `--source` it is stated, citing that
source with the answer as what it says. With `--record` it is stated,
citing the communication record with the answer as what it says
(ADR-220). `specarch log` prints that command as the line to run after
recording an answer. The question can block a decision the
specification holds. Then the record rests on it: `restsOn` names each
such decision once, in the order of `blocks`. That holds on meta-model
1.0 and later, which have the key, and the consequences say so
(ADR-208).

Takes the question's entry out of the file that holds it by editing
the text, as the marks are written (ADR-066). It takes out the lines
from the entry's key to the last line of its value, with the problem
marks above it. When the entry was the only one, it takes out the
`questions` key with them. It removes a file left with nothing but
blank and comment lines. It refuses an entry not written in block
style, whose key does not start its line, with the line, to be taken
out by hand. It reads the edited text again before it writes it. It
refuses the edit when the text does not hold every other entry the
file held.

Prints one line per entry the question blocked, so that the agent
writes them. For a pointer, the line gives the file and line of the
deepest entry that exists, the pointer, and the keys missing there.
For a stage or a section, it gives its name. Each line ends with the
origin and decision the entry is to carry. For a pointer into a
decision it prints other things instead. It prints that the new record
rests on it. It also prints that the decision keeps its own origin, since no
decision is the origin of another (origin_decision). Or it prints that
the new record supersedes it, when the answer replaces it. It prints
the keys to write only when keys of it are missing. Before meta-model
1.0 it says to add `restsOn` after `specarch upgrade` (ADR-208). A
must question's covering ends with the question. So the keys it
covered are errors until they are written, and `validate` holds the
agent to it.

## Arguments

- `<question>` (required): The ID of the open question, such as Q-12.
- `<folder>` (required): The folder holding the specification.

## Options

- `--by <by>` (required): The stakeholder who decided, by key; a role, never a person. With --record, the role the record names as from.
- `--answer <answer>` (required): The answer, as the stakeholder gave it; the record's decision.
- `--source <source>`: The key of the source the answer rests on, declared in the root file. It is an interview for an answer given in words, and a document for material provided. One of --source and --record is required when the specification tracks origin.
- `--record <record>`: The communication record of the answer given, by ID. specarch log writes it with type answer and the question under its links. The decision cites it. Not with --source.
- `--date <date>`: The date of the decision, as YYYY-MM-DD. Today when not given.
- `--dry-run`: Check the question and the answer and write nothing. Print the blocked entries. Then print the decision record it would write and the question file it would edit or remove, as would write <path> and would remove <path>.

## Reads

- `{folder}`: The specification and its implementation files.

## Writes

- `design/decisions/<ID>.yaml`: The decision record, under the next ID; refused when a file of that name exists.
- `the file that holds the question`: Without the question's entry, and without the questions key when the entry was its only one. Removed when nothing but blank and comment lines is left.

## Standard output

The errors of an invalid specification, then one line per entry the question blocked, with the file and line, the pointer and the keys missing there.

## Standard error

A usage message on a usage error, the reason a refusal, and one line naming the record written, the file the question left and what to do next.

## Exit status

- 0: the record is written and the question taken out.
- 1: refused. The question, the stakeholder or the source is unknown. Or the record is not an answer record that links the question. Or the stakeholder did not say what the record holds. Or the specification tracks origin and gets no source and no record. Or design is not a stage, or decide cannot edit the entry as text. Or decide wrote the record while the specification has errors. Then: Read the refusal on standard error and correct the question, stakeholder, source or record it names, then run it again; when the record was written while the specification has errors, run specarch validate and settle them.
- 2: usage error, or a file that could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
