# specarch log

```
specarch log <folder> [--direction <direction>] [--from <from>] [--to <to>] [--at <at>] [--channel <channel>] [--type <type>] [--words <words>] [--form <form>] [--reply <reply>] [--person <person>] [--recorded-by <recorded-by>] [--session <session>] [--source <source>] [--evidence <evidence>]... [--question <question>]... [--decision <decision>]... [--element <element>]... [--change <change>]... [--defect <defect>]... [--idea <idea>]... [--dry-run]
```

Record one communication with a stakeholder, from what the analyst reports in chat, as a record beside the specification.

Validates its input first and prints the errors of an invalid
specification. Then it works on what it could read (ADR-065). It
writes one communication record,
`records/communications/COM-<n>.yaml`, beside the specification's
folder. The number is the next one after the largest that any
communication record carries. It writes the record from the options
alone:

- who said it and to whom (`--from`, `--to`, roles);
- when (`--at`, an instant with its offset);
- how (`--channel`);
- what it is (`--type`);
- the words (`--words`), with `--form` saying whether they are
  verbatim or a summary;
- who wrote it down (`--recorded-by`);
- what it touches (`--question`, `--decision`, `--element`,
  `--change`, `--defect`, `--idea`, each repeatable).

The command guesses nothing. Each of who, when, how, what and what was
said can be missing. Then it comes back as a line on standard output,
one per missing option. The line says what to ask the analyst, and the
option to give it with. The command then writes nothing and exits 1.
With `--json`, the same lines come under `log.missing` (ADR-220). Each
has its option, the question to put and the choices that the
specification offers.

It refuses these, with exit 1 and nothing written:

- a role that is not a stakeholder;
- an instant not written as RFC 3339 with its offset;
- a channel, type, form or direction outside their values;
- a question that is neither open nor answered by a decision;
- a decision, element, change, defect, idea, session or source that
  the specification and its records do not have;
- an answer (`--type answer`) that names no question;
- a reply on a record that is not a question;
- an evidence file that is not under `records/`.

It reads each evidence file and writes its SHA-256 and media type into
the record. The media type comes from the file's extension, or from
what follows `=` in `--evidence <path>=<media type>`. The validator
later refuses a record whose file no longer matches (`evidence`).

It prints on standard output the record's path. For an answer, it also
prints the `specarch decide` line that records it as the decision,
citing the record with `--record`. With `--dry-run`, it prints the
record that it would write, and it writes nothing.

## Arguments

- `<folder>` (required): The folder holding the specification; the record goes into records/communications/ beside it.

## Options

- `--direction <direction>` (one of `in`, `out`): in when the stakeholder said it to the project, out when the project said it to the stakeholder.
- `--from <from>`: Who said it, by role; a stakeholder of the specification, never a person.
- `--to <to>`: Who it was said to, by role.
- `--at <at>`: When it was said: an instant with its offset, as RFC 3339 writes it, such as 2026-10-31T10:15:00+07:00. When the analyst gave a time alone, the command asks for the date and the offset.
- `--channel <channel>` (one of `meeting`, `chat`, `email`, `call`, `document`): How it was said: meeting, chat, email, call or document.
- `--type <type>` (one of `answer`, `question`, `request`, `information`, `objection`): What it is: answer (to a question of the specification), question (the stakeholder asked), request, information or objection.
- `--words <words>`: What was said, as given or summarised.
- `--form <form>` (one of `verbatim`, `summary`): verbatim when --words holds the words as they were said or written, summary when it is a summary of them.
- `--reply <reply>`: What was said back, for a question the stakeholder asked; in the same form as the words.
- `--person <person>`: A label for the person on the stakeholder's side when the role alone does not say who; left out of the documents for everyone.
- `--recorded-by <recorded-by>`: The role that writes it down, usually the analyst's.
- `--session <session>`: The session or test session record it was said in, by ID.
- `--source <source>`: The declared source it belongs to, by key: the interview it was part of.
- `--evidence <evidence>` (given once per value): A file under records/ that shows it, by its path, with the media type after = when the extension does not say it; repeatable.
- `--question <question>` (given once per value): A question of the specification it is about, open or answered, by ID; repeatable, and required for an answer.
- `--decision <decision>` (given once per value): A decision it is about, by ID; repeatable.
- `--element <element>` (given once per value): A requirement ID or a #/ pointer it is about; repeatable.
- `--change <change>` (given once per value): A change request it is about, by ID; repeatable.
- `--defect <defect>` (given once per value): A defect it is about, by ID; repeatable.
- `--idea <idea>` (given once per value): An idea it is about, by ID; repeatable.
- `--dry-run`: Check everything and write nothing; print the record it would write as would write <path>.

## Reads

- `{folder}`: The specification, and the records beside it: the communication records for the next ID, the sessions and the records the links name.
- `records/<evidence path>`: Each evidence file, to take its SHA-256.

## Writes

- `records/communications/COM-<n>.yaml`: The communication record, under the next number; refused when a file of that name exists.

## Standard output

The errors of an invalid specification; then, when something is missing, one line per missing option saying what to ask; or the path written and, for an answer, the decide line to run next.

## Standard error

A usage message on a usage error, the reason a refusal, and one line naming the record written.

## Exit status

- 0: the record is written.
- 1: nothing written. A required option is missing, or a value names what the specification does not have. Or log wrote the record while the specification has errors. Then: Read the lines on standard output: ask the analyst each question they put, and run the command again with the option each names; a refusal on standard error names the value to correct.
- 2: usage error, or a file that could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
