# specarch capabilities

```
specarch capabilities [--json]
```

List what this program and the plug-ins on PATH can do; with --json as a tool listing a program reads.

Without --json it prints a listing for a person. It holds the program
version, and the module and revision it was built from. It holds the
formats it writes and reads, and each command's synopsis and summary.
It holds the document targets and extract sources, and the plug-ins
found on PATH with what each writes and does not write. It ends with
the limits.

With --json it prints one JSON object, `specarchCapabilities` "1.0.0".
It holds `program`, `version` and `build`. It holds `formats`, each
SpecArch file kind with the version it writes and the versions it
reads. It holds `conventions`, `workflow`, `readingProblems`,
`askTheOwner` and `limits`, the facts the agent guide prints. It holds
`tools` and `plugins`. It holds `documentTargets`, `extractSources`
and `helpTopics`. It holds `outputs`, the shape of the objects --json
prints. It holds `errorCodes`, the stable codes of the error object.

`tools` is an MCP-compatible tool listing. It has one entry per
command, and one per target a plug-in found writes (generate with the
target fixed). Each entry has `name`, `title`, `description`,
`inputSchema` and `annotations`. `inputSchema` is a JSON Schema (draft
2020-12) object whose properties are the command's arguments and
options under their names. `annotations` holds readOnlyHint,
destructiveHint, idempotentHint and openWorldHint. Then each entry has
this program's own keys. `command` is the words to run. `positional`
is the inputs given as arguments in order; every other input is the
option of its name. The keys `usage`, `reads`, `writes`,
`standardOutput`, `standardError` and `exitCodes` follow, each with
its meaning and remedy. A thin wrapper can offer each entry as a tool
and run `command` with the inputs and --json.

Every command entry is made from the command's definition in this
specification, built into the program. So the listing names exactly
the commands and options the program takes. Each plug-in found on PATH
is the first of each name in PATH order, as generate runs it. The
program runs each one with --capabilities, its standard input empty,
for at most five seconds. One that gives no answer in its shape is
listed with the reason and still generates.

## Options

- `--json`: Print the listing as one JSON object, in place of the text for a person.

## Reads

- `PATH`: The folders searched for specarch-gen-* plug-ins; each is run with --capabilities.

## Standard output

The text listing, or with --json one JSON object, specarchCapabilities.

## Standard error

A usage message on a usage error.

## Exit status

- 0: printed.
- 2: usage error. Then: Run specarch capabilities with no argument or with --json only.
