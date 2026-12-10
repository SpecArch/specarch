# specarch mcp

```
specarch mcp
```

Serve every command as a tool of the Model Context Protocol, over standard input and output.

Runs a server of the Model Context Protocol (MCP), revision
2025-11-25, on the stdio transport. It reads JSON-RPC 2.0 messages
from standard input, one per line. It writes each answer on standard
output, one per line, and nothing else there. It runs until standard
input ends, then exits 0. An agent's client starts it in the folder
the paths are relative to (ADR-214).

It answers `initialize` with the revision the client asked for when it
is one of 2025-11-25, 2025-06-18, 2025-03-26 and 2024-11-05. Otherwise
it answers with 2025-11-25. The answer also holds the tools
capability, the server's name and version, and short instructions
naming the guide tool. It answers `ping`, `tools/list` and
`tools/call`. It takes the notifications and answers none. It answers
any other method with the JSON-RPC error -32601, `server/discover`
among them. So a client that tries the stateless 2026-07-28 revision
first falls back to `initialize`.

`tools/list` lists the tools `specarch capabilities --json` lists,
with this command's own entry left out. Each has its `name`, `title`,
`description`, `inputSchema` and `annotations`. They are the same
entries, made from the same command definitions, so the server can
offer no input the program does not take. The server finds the
plug-ins on PATH once, when it starts. It lists a plug-in installed
later after the client starts the server again.

`tools/call` runs the tool's command in this program, as `specarch
<command> <inputs> --json` would run. It answers with the JSON object
that run prints on standard output, as `structuredContent` and as
text. On exit status 2 it adds the error object of standard error as a
second text. Exit status 0 and 1 are results; 1 is a command that ran
and found what it reports. Exit status 2 sets `isError`. The inputs go
in the order of the command's synopsis. First come the arguments that
are not repeated. Then comes each option as `--<name> <value>` (a
boolean only when true, a list once per value). Then come the repeated
arguments. Some inputs get an answer with `isError` and the reason,
before anything runs. They are an input the tool does not take and a
required input left out. They are also a value of the wrong type and
an argument that starts with `-`. A tool that is not listed is the
JSON-RPC error -32602. A line that is not JSON is the error -32700. A
message that is not a JSON-RPC 2.0 request, a batch included, is the
error -32600.

## Reads

- `standard input`: The JSON-RPC 2.0 messages of the client, one per line.
- `PATH`: The folders searched for specarch-gen-* plug-ins, for tools/list and for a generate tool; each is run with --capabilities.
- `the paths of each call`: What the command called reads.

## Writes

- `the paths of each call`: What the command called writes; a command that writes is listed with destructiveHint, and takes --dry-run.

## Standard output

The JSON-RPC 2.0 answers, one per line, and nothing else.

## Standard error

A usage message on a usage error; otherwise nothing.

## Exit status

- 0: standard input ended.
- 2: usage error, --json given, or standard input or output that could not be read or written. Then: Run specarch mcp with no argument and without --json: it speaks JSON-RPC on standard output itself. Configure the agent's client to start it as a stdio server.
