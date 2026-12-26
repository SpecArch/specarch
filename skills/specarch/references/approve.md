# specarch approve

```
specarch approve --by <by> [--session <session>] [--date <date>] [--dry-run] <paths>...
```

Record that the documents were read and the specification is approved.

Validates its input first and approves nothing with errors. Then it
refuses in these cases, so that what was read is what is approved. It
refuses while a must or should question is open. It refuses while an
open risk has a high impact, when `info.refusesOpenHighRisks` is true
(ADR-263). It refuses when
`--by` is not a stakeholder of the specification. It refuses when
`--by` was never heard, whether or not anything relies on it (the rule
unheard; ADR-239). Never heard means that no communication record
names it as from or to, and no session or test session lists it under
present. It also means that no interview lists it among its
participants and no decision names it under decidedBy. It refuses when
`--session` names no session, test session or communication record, or
one held under two of those kinds (record_ref). It refuses when
`--session` names one that does not list `--by` (approval_session). It
refuses when no document target is configured. It refuses when any
configured document on disk is not what the specification generates
now. Each document is made as `document` makes it. That includes the
records beside the specification, the problem marks and, for the html
site, its problems, diagrams and screens. So a document that
`document` has just written is current. The questions, problems and
comparison targets are the refinement's own documents and are not
among them (ADR-157).

Otherwise it writes `records/approvals/<version>.yaml` beside the
specification's folder. The record holds the record kind, the version,
who approved, the date and the session given with `--session`. It
holds the documents that were current and the digest of the
specification's files. The digest is the SHA-256 of every `.yaml` file
under its folder, in byte order of their relative paths. Each file
goes in as its path, a zero byte, its bytes without its problem marks
and without its ticks, and a zero byte. The record also holds the commit the folder is at,
when the folder is inside a git repository and every file under it is
committed. So `diff` between that commit and the working tree later
shows the approver only what changed (ADR-224). A folder with changes
not committed gets no commit, with a line on standard error saying so.
Without `--session` it warns on standard error that the approval names
no session, and still writes the record. A later change to any of
those files voids the approval, and `generate` says so. A problem
mark, a line that starts with `# specarch-problem:` (ADR-066), is not
a change. A tick, the `verified` or `x-verified` of an element, is not
a change either (ADR-262).

## Arguments

- `<paths>` (required; one or more): Folders holding specifications, searched as validate searches them.

## Options

- `--by <by>` (required): The stakeholder who read the documents and approves, by key; a role, never a person.
- `--session <session>`: The session, test session or communication record in which the role read the documents, by ID. It must list the role under present, or as from or to of a communication.
- `--date <date>`: The date of the approval, as YYYY-MM-DD. Today when not given.
- `--dry-run`: Check everything and write nothing; print the approval record it would write, as would write <path>.

## Reads

- `{paths}`: The specifications and their implementation files.
- `<output>/<target>.md`: Every configured document, compared with what the specification generates now.
- `records/`: The records beside the specification: the communications, sessions and test sessions that show the role was heard, and the one --session names.

## Writes

- `records/approvals/<version>.yaml`: The approval record, beside the specification's folder, with the session --session names. When the folder is committed in a git repository, it also holds the commit the folder is at. It replaces an earlier approval of the same version.

## Standard output

The errors of an invalid specification, and one line per configured document that is missing or differs.

## Standard error

A usage message on a usage error, the reason a refusal, one line when the folder has changes not committed and so no commit is recorded, one warning when no role has confirmed that the stakeholder list is complete (stakeholdersComplete), one warning when no session is named (--session), and one line naming the record written.

## Exit status

- 0: the approval was recorded. A warning goes to standard error when no role has confirmed that the stakeholder list is complete (stakeholdersComplete). Another goes there when no session is named.
- 1: refused. The specification has errors or open questions, or an open risk of high impact that info.refusesOpenHighRisks refuses, or the stakeholder is unknown or was never heard. Or the session is not a record that lists the stakeholder. Or no document is configured, or a document is not current. Then: Run specarch gaps and specarch validate on the same paths and settle what they print; for an open risk of high impact, do what it plans and set its status, or name who accepts it; for a role never heard, record the session in which it read the documents under records/sessions/ with the role under present, or what it said with specarch log; run specarch document for each document not current, then approve again with --session naming that record.
- 2: usage error, or a file that could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path it names, and run it again.
