# specarch log signoff

```
specarch log signoff <folder> [--gate <gate>] [--by <by>] [--date <date>] [--note <note>] [--dry-run]
```

Record the sign-off of one gate of the simplified waterfall as a gate-signoff record, with the digest of each locked file.

Validates its input first and prints the errors of an invalid
specification. Then it works on what it could read (ADR-065).

Writes one gate-signoff record, `records/gate-signoffs/GS-<n>.yaml`.
The number is the next after the largest that a gate-signoff record
carries. The record holds the gate (`--gate`), the role that signed
it (`--by`), the date (`--date`) and a note (`--note`), when given.

The record also holds the stages of the gate and one entry for each
YAML file in their folders. Each entry has the path, relative to the
specification's folder, and a digest. The digest is the SHA-256 of
the file without its problem marks, as the approval digest is. The
validator compares the digests with the files later (scope_lock,
ADR-260).

The command guesses nothing. For each missing gate, role or date,
it prints one line on standard output with the question to ask and
the choices. It then writes nothing and exits 1. With `--json`, the
lines are under `log.missing` (ADR-220).

It refuses a wrong gate, a role that is not a stakeholder and a date
not written as 2026-11-02. It then writes nothing and exits 1.

When a file or a folder of the gate's stages cannot be read, it
prints one line with the path and the error text. It then writes
nothing and exits 2.

When the mode of the specification is not waterfall, it writes the
record. It also prints a warning on standard error. The validator then warns
mode_bleed or delivery_mode_missing. With `--dry-run` it prints the
record and writes nothing.

## Arguments

- `<folder>` (required): The folder holding the specification; the record goes into records/gate-signoffs/ beside it.

## Options

- `--gate <gate>`: The gate that is signed off: specification-and-scope, design-and-contract, build-and-quality or acceptance-and-handover.
- `--by <by>`: The role that signed the gate off, a stakeholder of the specification. It is the owner, or the client's named person as a role, never a person's name.
- `--date <date>`: The date of the sign-off, such as 2026-11-02.
- `--note <note>`: A short note on the sign-off, such as the meeting where the client signed it.
- `--dry-run`: Check everything and write nothing; print the record it would write.

## Reads

- `{folder}`: The specification, its stakeholders and its mode, the YAML files of the gate's stages, and the gate-signoff records for the next ID.

## Writes

- `records/gate-signoffs/GS-<n>.yaml`: The gate-signoff record, under the next number; refused when a file of that name exists.

## Standard output

The errors of an invalid specification; then, when something is missing, one line per missing option with the question to ask; or the path of the record written.

## Standard error

A usage message on a usage error, the reason for a refusal, the path and the error text of a stage that could not be read, one line that names the record written with its count of files, and a warning when the mode is not waterfall.

## Exit status

- 0: the record is written.
- 1: nothing written, since a required option is missing or a value is refused; or written, while the specification has errors. Then: Read the lines on standard output and the reason on standard error. Give each missing option or correct the value, and run it again.
- 2: usage error, or a file that could not be read or written. Then: Read the usage message or the reason on standard error, correct the command line or the path, and run it again.
