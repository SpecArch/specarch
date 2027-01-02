---
name: specarch
description: "Write, check and generate from SpecArch specifications with the specarch command: validate a specification and read its problems, list the open questions and ask them one at a time, record decisions and approvals, write documents and code, and capture a system that exists from its code and documents. Use when a repository holds specarch.yaml, specarch-estate.yaml or *.specarch-implementation.yaml files, or when asked to write, review, check or generate from a specification with SpecArch."
---

<!-- Written by specarch skill 1.11.0 from its command definitions; write it again with specarch skill --out <folder> after an upgrade. -->

# SpecArch 1.11.0 for agents

SpecArch is a compiler for specifications: it reads a specification written
in YAML, lists every problem in it, and writes documents and code from it.
`specarch capabilities --json` holds every fact below as JSON; `specarch
help situations` says which feature to use in which situation, one entry per
situation.

## Formats

- meta-model (version key specarch): writes 1.0.0; reads 1.0.0 and any later
  1.0 patch, 0.3, 0.2, 0.1, an earlier one with a warning naming specarch
  upgrade.
- implementation file (version key specarchImplementation): writes 1.0.0;
  reads 1.0.0 and any later 1.0 patch, 0.1, an earlier one with a warning
  naming specarch upgrade.
- record (version key specarchRecord): writes 1.0.0; reads 1.0.0 and any
  later 1.0 patch, 0.1, an earlier one with a warning naming specarch
  upgrade.
- idiom (version key specarchIdiom): writes 1.0.0; reads 1.0.0 and any later
  1.0 patch, 0.1, an earlier one with a warning naming specarch upgrade.
- estate (version key specarchEstate): writes 1.0.0; reads 1.0.0 and any
  later 1.0 patch, 0.1, an earlier one with a warning naming specarch
  upgrade.
- vocabulary (version key specarchVocabulary): writes 1.0.0; reads 1.0.0 and
  any later 1.0 patch, 0.1.

## Workflow

1. Pin the program: record the module version and checksum in the
   repository's agent instructions. `go version -m` prints them for the
   installed specarch. Check them at the start of each session. `specarch
   capabilities --json` names the version, formats and plug-ins of this
   install.
2. A new specification: `specarch init <folder>` writes the smallest one
   that validates. `--profile lean` makes a missing test a warning for a
   small tool or internal daemon. `specarch help start` shows a first entity
   and operation, what lean relaxes and how to tighten it.
3. Specification first: change the specification before the code made from
   it, never a generated file. That means specarch.yaml, its stage folders
   and the implementation files. A generated file's first lines say which
   command made it.
4. After every edit run `specarch validate <folder>`. Exit 0 is valid, 1
   lists the errors one per line, 2 is a usage or read error.
5. Write a case across the design as a scenario under scenarios, keyed SC-n.
   An example is a member who returns a book late and pays the fee. Give its
   stakeholder, topic and ordered steps. Each step names the operation,
   requirements, entity or tests it exercises. A branch names its condition
   under when. validate checks every name and warns of a must requirement no
   scenario names. The requirements and techspec documents show the
   scenarios by topic with a sequence diagram. A test names the scenarios it
   proves under proves.
6. Write each idea that the design and the code follow as a principle under
   principles. Give its name, its statement and its rules in order. Each
   rule says how the design follows it, what it means for the code, and
   which program, test or review checks it. validate reports a rule that
   lacks one of these. The techspec shows the principles as one table, and
   `specarch plan --brief` gives the rules to the person who writes the
   code.
7. Write each thing that can go wrong as a risk under risks, keyed RISK-n.
   Give its statement, effect and status, what is done against it under
   mitigations, how it is watched, and the steps to take when it happens
   under scenario. validate warns of a risk with a gap. `specarch document
   risks` writes the list that people read at each release. The mark !
   stands at a risk that no person has read and promised to act on. Only
   that person's word runs `specarch verify`, which takes the mark away.
8. Write the text of a specification in Simplified Technical English, the
   default writing standard. Use up to 20 words in a sentence of an
   instruction and 25 in a description. An instruction is a step's action or
   check. Put one idea in each sentence. Use the active voice, the simple
   present and the imperative for an instruction. Write the articles. Use
   one word for one thing, the same word each time. Do not use idioms or
   figures of speech. Use a list or table for steps and choices. Write
   technical names exactly as the code does. `specarch validate` warns once
   at each text under writing_standard. It finds a long sentence, a passive
   with "by" and an idiom from its list. A person judges the rest. Text in
   double quotes is a mention, not read for the passive or an idiom.
   `info.writingStandard: bits` checks Indonesian text by Bahasa Indonesia
   Teknik Sederhana instead (standards/bahasa-indonesia-teknik-sederhana).
   `[ste, bits]` checks each text by the standard of its language.
   `info.writingStandard: none` turns the check off. "The writing standard"
   in docs/conventions.md has the rules.
9. A sprint follows one flow of phases, and each hands the next what it
   reads. The phases are the business requirements (intent, stakeholders,
   needs), the requirements and the technical specification (design and
   decisions). Then come the code (implementation files and generate), the
   tests and the deployment (deployment, commissioning, operation). A change
   request from acceptance starts the next sprint at the phase it concerns.
   docs/sdlc.md names each phase's files and commands.
10. Run `specarch gaps <folder>` for the open questions and what each holds
    up. Then ask: `specarch gaps --next <folder>` gives the one question to
    put next. Put it to the stakeholder it names with two to five options.
    Explain each with its consequences and recommend one. Record the answer
    with `specarch decide`, and run `gaps --next` again. `specarch help
    asking` is the procedure.
11. Record what a stakeholder said in a meeting, chat, email or call with
    `specarch log <folder>`. Give who, when, how, what and the words as
    options. It writes the communication record beside the specification. It
    prints a line per missing option, saying what to ask the analyst. It
    guesses nothing. For an answer it prints the `specarch decide --record`
    line. `specarch help asking` has the procedure.
12. Write what people read with `specarch document <target> --out <folder>
    <folder>`. The targets are techspec, requirements, problems, questions,
    manual and others. Once the owner has read them, they record the
    approval with `specarch approve`.
13. Write code with `specarch generate <target> <folder>`. It refuses an
    unapproved specification unless `--unapproved` makes the output a draft.
    `--dry-run` lists what it would write. `--check` fails when the files on
    disk differ, so run it before each commit and in CI.
14. For an existing system, run `specarch extract <source>` once per surface
    (documents, database, router, code). Then `specarch merge` the trees,
    and validate and gaps. `specarch check` compares the specification with
    the code's own tables later.
15. When a release moves the formats, `specarch upgrade --dry-run <folder>`
    lists the changes and the steps left to the author. `specarch upgrade
    <folder>` makes them.

## Reading problems

- A problem line is file:line:column: severity: path: rule: message [id]. It
  is the same in validate's output, in problems.txt and in --json as fields.
- The severity is error, warning, question or note. An error means the
  specification is invalid: generate and approve refuse it, and document
  writes it marked and exits 1. A warning is valid but something is missing
  or doubtful. A question is open; must and should questions block what they
  name.
- The path is the YAML path of the entry in the merged specification. The
  rule names the check, the same word in every release. The id is stable
  across runs, so you can track a problem.
- `specarch document problems` writes problems.txt beside problems.sarif.
  problems.txt starts with the counts, then lists every problem, one line
  each, with file paths relative to it. Each is also marked above its entry
  in the YAML files, on a `# specarch-problem:` comment line, and in the
  written documents.
- Fix an error at the file and line it names, then validate again. Do not
  silence a warning by deleting the entry it is at.

## Ask the owner

- Stop for every open must or should question, and any choice between two
  disagreeing sources, such as a document and the code. The agent records
  the question and never picks an answer. It asks one at a time, as
  `specarch gaps --next` ranks them, with a recommended answer. The owner
  answers and `specarch decide` records it.
- Explain before you ask, and never ask by an option's ID alone, such as "is
  A-1 ok?" or "Q-3: option 2?". In the message the person reads, not in a
  file or link, say these. (1) What the question is about, why it must be
  decided now and what it blocks. (2) What each option is, its ID with its
  meaning in the system's own terms. (3) What each option leads to: what
  changes, costs, makes easier or harder later, is hard to undo and who is
  affected. (4) The option you recommend and why. Then ask for the choice,
  one question at a time. Never use an ID before the same message has
  explained it. `specarch gaps --next` prints the question's why and each
  option's consequences when the question has them under consequences. It
  says what to explain when it does not. Write them there once, so every
  asker tells the same thing. Good, from a library lending desk: "Q-1
  decides the loan period, and blocks requirement LEND-4: the manual says 21
  days, the service lends for 14. 1. 21 days: the service and its check on
  the loans table change to 21; members keep books a week longer, reminders
  and late fees start a week later, and loans already out keep their 14-day
  due dates. 2. 14 days: the manual changes, nothing in the service does;
  members who read the manual lose the week they were told about. I
  recommend 2: it is what members have lived with, and it changes no code.
  Which do you choose?"
- Approving a specification: `specarch approve --by <stakeholder>` records a
  person's approval, so only that person's word runs it. The same holds for
  `specarch verify --by <stakeholder> --name <person>`, which records that
  the person read an element and found it right.
- Generating a draft with --unapproved for anything that will be used, and
  overwriting a file built by hand.
- Any error the agent cannot settle from the specification and its sources,
  a refusal it does not understand, and anything a remedy does not cover.

## Limits

- No promise of complete generation. A plug-in writes what its target
  covers, marks each problem at its entry and names what it does not write.
  You write the rest by hand.
- Hand-written islands: keep hand-written code in files a target does not
  write, since generate writes every file its plug-in answers. sqlc and
  scripts never write over a file they did not write. `generate --check`
  reads a file without the generated header as hand-built. It says whether
  it matches the output but for the header. An element an implementation
  file marks ownedBy a stakeholder is generated nowhere.
- A specification is never complete. An incomplete one is still read, and
  every gap is a problem or a question rather than a refusal to read.
- The program never runs or deploys the code it generates. A plug-in is
  found on PATH, answers on standard output and never touches the disk.
  specarch writes its files.
- Prompts: none. Every command runs without asking anything, so no --yes
  exists. A step that needs a person is a command the person runs (decide,
  approve).

## Conventions

- Give --json on any command but mcp, anywhere before -- but as the value of
  an option that takes one. mcp refuses it, since its standard output is
  JSON-RPC. The command prints one JSON object on standard output (key
  specarchOutput). On exit 2 it prints one error object on standard error
  (key specarchError, a stable code). model and capabilities print their
  own, specarchModel and specarchCapabilities, on exit 0. Nothing else is on
  either stream.
- Without --json, results go to standard output and counts and reasons to
  standard error. It is plain text with no colour or terminal codes, whether
  or not the output is a terminal. The program has no colour, so it honours
  NO_COLOR.
- --dry-run, on every command that writes, lists each file it would write or
  remove on standard output and writes nothing.
- Exit status: 0 done, 1 the command ran and found what it reports, 2 a
  usage or read error or a failed plug-in. It reports errors, differences or
  open questions. Each command's own exit codes and remedies are in its tool
  entry.
- Arguments after -- are paths, even when they start with -.
- For an agent's client, `specarch mcp` serves every command as a Model
  Context Protocol tool over standard input and output. The tools are those
  `capabilities --json` lists, each call run with --json. `specarch skill
  --out <folder>` writes `<folder>/specarch`, an Agent Skills folder. It
  holds this guide and each command's reference, to write again after an
  upgrade.

Error codes of --json:

- usage: The command line is wrong: an unknown command or option, or a
  missing argument; the message says which.
- read: A path given or needed could not be read.
- write: A file could not be written.
- plugin: A generator plug-in was not found on PATH, failed, or answered
  something that is not specarch's JSON.
- failed: Any other failure of exit status 2; the message and detail say
  what happened.

## Commands

- `specarch approve --by <by> [--session <session>] [--date <date>] [--dry-run] <paths>...`
  Record that the documents were read and the specification is approved.
  exit 0: the approval was recorded. A warning goes to standard error when
  no role has confirmed that the stakeholder list is complete
  (stakeholdersComplete). Another goes there when no session is named.
  exit 1: refused. The specification has errors or open questions, or an
  open risk of high impact that info.refusesOpenHighRisks refuses, or the
  stakeholder is unknown or was never heard. Or the session is not a record
  that lists the stakeholder. Or no document is configured, or a document is
  not current.
  exit 2: usage error, or a file that could not be read or written.
- `specarch capabilities [--json]`
  List what this program and the plug-ins on PATH can do; with --json as a
  tool listing a program reads.
  exit 0: printed.
  exit 2: usage error.
- `specarch check <specification> [--allowlist <allowlist>] [--since <since>] <dumps>...`
  Compare a specification with the dumps of the running code, for a CI gate.
  exit 0: every difference is a report or one that the allowlist names.
  Every line of the allowlist names a difference and was there at --since.
  exit 1: a difference that the allowlist does not name. Or a line of the
  allowlist names none, repeats one or was added since --since. Or validate
  reports an error in the specification.
  exit 2: usage error. Or check could not read a dump, the specification or
  the allowlist. Or a dump has no format that check reads, or its reader
  refuses it. Or a catalogue dump has no implementation file to compare it
  through. Or that file has tables that check cannot write for PostgreSQL.
  Or git does not know a revision.
- `specarch compare <folder> [--test-run <test-run>]... [--results <results>]... [--scan <scan>]... [--measurements <measurements>]... [--out <out>] [--dry-run] <implementations>...`
  Compare alternative implementation files of one specification in one
  table, from their test results, scan findings and measurements.
  exit 0: the table is written or printed, its gaps marked in their cells
  and listed.
  exit 1: nothing written. An implementation file, an option's name or a
  test-run record is not the specification's, or an input file is refused.
  Or compare wrote the table while the specification has errors.
  exit 2: usage error, or a folder or file that could not be read or
  written.
- `specarch decide <question> <folder> --by <by> --answer <answer> [--source <source>] [--record <record>] [--date <date>] [--dry-run]`
  Answer an open question with a decision record and take the question out.
  exit 0: the record is written and the question taken out.
  exit 1: refused. The question, the stakeholder or the source is unknown.
  Or the record is not an answer record that links the question. Or the
  stakeholder did not say what the record holds. Or the specification tracks
  origin and gets no source and no record. Or design is not a stage, or
  decide cannot edit the entry as text. Or decide wrote the record while the
  specification has errors.
  exit 2: usage error, or a file that could not be read or written.
- `specarch decision rests <decision> <folder>`
  Print the decisions that rest on a decision, nearest first.
  exit 0: the decisions are printed.
  exit 1: refused, the decision is not one of the specification's; or
  printed, while the specification has errors.
  exit 2: usage error, or a folder that could not be read.
- `specarch decision why <decision> <folder>`
  Print the chain of decisions a decision rests on, earliest first.
  exit 0: the chain is printed.
  exit 1: refused, the decision is not one of the specification's; or
  printed, while the specification has errors.
  exit 2: usage error, or a folder that could not be read.
- `specarch derive [--fill] [--dry-run] <paths>...`
  Write a draft test for every derived case that no test covers. With
  --fill, add the fixture, input and expect that the design fixes to each
  test that has none.
  exit 0: the tests were written, or there was nothing to write.
  exit 1: a specification has errors other than the missing tests that
  derive writes. Or another draft, or a test of another subject, takes a
  draft's name.
  exit 2: usage error, a path that could not be read or written, or a
  specification that keeps its tests in the root file.
- `specarch diff <old> <new>`
  Compare two versions of a specification and check the release between
  them.
  exit 0: every check passes.
  exit 1: a check fails, there is no release record for the new version, or
  a specification has errors.
  exit 2: usage error, or a path that could not be read.
- `specarch document <target> [--out <out>] [--check] [--audience <audience>] [--language <language>] [--format <format>] [--book <book>] [--open] [--template <template>] [--port <port>] [--by <by>] [--name <name>] [--dry-run] <paths>...`
  Write a document from a specification.
  exit 0: written, or with `--check` the output is current.
  exit 1: a specification has an error (after document writes its files, or
  with `--check` compares them). Or a marker is wrong, or with `--check` the
  output differs.
  exit 2: usage error. Or this build does not offer the target. Or --format
  has a value other than md, docx, pdf or all. Or the target does not write
  the format. Or --book names a value that is no book, comes two times, or
  comes for a target other than books. Or no book that --book names has data
  in a specification given. Or for html or problems, the implementation
  files of one name different formats for the target. Or --audience has a
  value other than external. Or --audience comes without --out or for the
  problems target. Or --language has a value other than en or id. Or a
  language other than en comes without --out. Or --audience external or such
  a language has an --out that the implementation files name for the target.
  Or no specification given names an output folder (or, for the handover
  target, holds a handover). Or for html, python3 is missing or the page
  could not be made. Or --open, --template, --port, --by or --name comes
  with another target. Or --open comes with an option that it does not take,
  or with more than one specification. Or --by is no stakeholder of the
  specification. Or the implementation files of one name different output
  folders. Or a file could not be read or written.
- `specarch extract <source> --out <out> [--implementation <implementation>] [--facts <facts>] [--routes <routes>] [--language <language>] [--vocabulary <vocabulary>] [--given-outside] [--entity <entity>] [--template <template>] [--instructions <instructions>] [--implementation-out <implementation-out>] [--table] [--source-key <source-key>] [--dry-run] <paths>...`
  Write a specification from existing code or documents.
  exit 0: the specification was written.
  exit 1: the surface could not be read as the source expects. A dump does
  not parse or is stale. Or a dump's repository is no gitlink of the
  repository that holds it, or is not checked out. Or that repository pins a
  commit that its history does not hold. Or the checkout under the path is
  not the pinned commit's. Or another parser version made a code-facts dump.
  Or the files of a code-facts dump are not the tracked files that the
  reader reads in its folder. Or, for pages, the folder of the dump does not
  hold the router's folder. Or a route table lists a method and path pair
  twice. Or a permission table lists a grant, a rule or a gate twice. Or it
  holds a gate with no check, with both a setting and a kind of caller or
  neither. Or a gate is skipped for a kind other than client. Or a table
  names a matcher the reader does not know, or holds a rule without one of
  its four keys. Or a vocabulary does not parse, lacks a key or holds one it
  does not have. Or it gives a number, a duration or a language tag in
  another form. Or it lists one word twice in a list or in two lists of one
  group. Or the route table from --routes is from another repository than
  the permission table. Or it is from a commit on another line of history
  than that table's commit. Or a router root gives one route twice or holds
  no page. Or a path has changes not committed or untracked files, is a
  shallow clone, or is outside a git repository. Or a document is not
  Markdown, PDF, Word, PowerPoint, Excel or an email message by its
  extension. Or it does not parse as its format, or is a PDF encrypted with
  a password. Or a data file given to tables is not CSV, TSV or Excel by its
  extension, or is not UTF-8. Or it has lone CR line ends, two delimiters
  that fit equally or a quote not closed. Or it does not parse as a
  workbook, holds no row or has a header row with no cell with a value. Or a
  register gives no entity name. Or a template or instructions have no such
  table or have two tables of fields. Or a template has two register sheets,
  or a run of several registers gets a template or instructions. Or a file
  is not an OpenAPI 3.0 or 3.1 document, or not BPMN 2.0 XML with a process.
  Or a workflow table does not parse, is stale, lacks a key of the format or
  holds another. Or it names a step kind other than approval, operation or
  other. Or it lists a workflow twice, or gives a workflow, a step or a form
  field no name. Or a gateway table does not parse, is stale, lacks a key of
  the format or holds another. Or it gives a row no value or a value twice,
  or names a gateway or a claim that is no name. Or a file given to systemd
  is not a unit ending in .service or .timer. Or an implementation file does
  not parse as YAML.
  exit 2: usage error. Or this build does not offer the source. Or a source
  other than go, swift, javascript, dart or pages gets --implementation. Or
  a source other than pages gets --facts, or a source other than permissions
  gets --routes. Or a source other than documents gets --given-outside. Or a
  source other than documents or tables gets --language or --vocabulary. Or
  a source other than tables gets --entity, --template or --instructions. Or
  --entity is no PascalCase name, or tables gets --source-key with more than
  one file. Or tables gets two files of one name, or a source other than
  workflows gets --table. Or a source other than database, go or gateway
  gets --implementation-out. Or --implementation-out names a file that
  exists or whose name does not end in .yaml. Or a language is not a BCP 47
  tag. Or a language that SpecArch ships no vocabulary for comes without
  --vocabulary. Or --language is not the vocabulary's own, or there is more
  than one permission table. Or a path could not be read or written.
- `specarch facts <language> <folder> <dump> [--dry-run]`
  Write the code-facts dump extract reads of a committed folder.
  exit 0: the dump was written.
  exit 1: facts could not read the folder as committed code. It is in no git
  repository, or it has changes not committed or files not tracked. Or no
  commit has changed it. Or the dump file is in a repository that does not
  hold the code's. Or the reader's toolchain failed to build or to run it.
  exit 2: usage error. Or this build does not read the language, or the
  folder does not exist. Or the folder of the dump file does not exist, or
  facts could not write the file. Or a submodule folder has a quote or a
  backslash.
- `specarch gaps [--next] <paths>...`
  List the open questions and what they hold up.
  exit 0: no must or should question is open and no specification has an
  error.
  exit 1: at least one must or should question is open, or a specification
  or an estate has an error.
  exit 2: usage error, or a path that could not be read.
- `specarch generate <target> [--out <out>] [--check] [--estate <estate>]... [--environment <environment>] [--unapproved] [--dry-run] [--as-is] [--package <package>] <paths>...`
  Write code or data from a specification.
  exit 0: written, a draft included, or with `--check` the output is
  current.
  exit 1: a specification has an error, or an open question blocks what the
  target reads. Or the specification is not approved and `--unapproved` was
  not given. Or the plug-in reported an error (generate writes or checks
  what it answered). Or with `--check` the output differs.
  exit 2: usage error. Or the target has no generator (not built in and no
  plug-in on PATH). Or the plug-in failed or answered badly. Or no
  specification given names an output folder. Or a build for an environment
  that shows the trace has no `--out`. Or a file could not be read or
  written.
- `specarch guide [--agent]`
  Print the order of work, for a person or, with --agent, for an agent.
  exit 0: printed.
  exit 2: usage error.
- `specarch help [<topic>...]`
  Explain an area of SpecArch or one command, from the text built into the
  program.
  exit 0: printed.
  exit 2: no such topic.
- `specarch idioms <paths>...`
  List the idioms each implementation file uses, and how.
  exit 0: the idioms were listed.
  exit 2: usage error, a path that could not be read, or a specification
  with errors.
- `specarch idioms diff <idiom> <paths>...`
  Print a shipped idiom's parts beside each override's.
  exit 0: the overrides were printed, or there was none.
  exit 2: usage error, an idiom this program does not ship, a path that
  could not be read, or a specification with errors.
- `specarch init <folder> [--title <title>] [--profile <profile>] [--problem <problem>] [--goal <goal>]... [--out-of-scope <out-of-scope>]... [--dry-run]`
  Write the smallest specification that validates into a new folder.
  exit 0: the specification was written, or with --dry-run would be.
  exit 2: usage error, a folder that already holds specarch.yaml, or a path
  that could not be written.
- `specarch log <folder> [--direction <direction>] [--from <from>] [--to <to>] [--at <at>] [--channel <channel>] [--type <type>] [--words <words>] [--form <form>] [--reply <reply>] [--person <person>] [--recorded-by <recorded-by>] [--session <session>] [--source <source>] [--evidence <evidence>]... [--question <question>]... [--decision <decision>]... [--element <element>]... [--change <change>]... [--defect <defect>]... [--idea <idea>]... [--dry-run]`
  Record one communication with a stakeholder, from what the analyst reports
  in chat, as a record beside the specification.
  exit 0: the record is written.
  exit 1: nothing written. A required option is missing, or a value names
  what the specification does not have. Or log wrote the record while the
  specification has errors.
  exit 2: usage error, or a file that could not be read or written.
- `specarch log signoff <folder> [--gate <gate>] [--by <by>] [--date <date>] [--note <note>] [--dry-run]`
  Record the sign-off of one gate of the simplified waterfall as a
  gate-signoff record, with the digest of each locked file.
  exit 0: the record is written.
  exit 1: nothing written, since a required option is missing or a value is
  refused; or written, while the specification has errors.
  exit 2: usage error, or a file that could not be read or written.
- `specarch log test-run <folder> [--results <results>] [--environment <environment>] [--version <version>] [--build <build>] [--digest <digest>] [--at <at>] [--by <by>] [--open-defect <open-defect>]... [--severity <severity>] [--phase <phase>] [--dry-run]`
  Record one run of the tests, from a JUnit XML results file, as a test-run
  record beside the specification. Each result maps to its test.
  exit 0: the record is written. A testcase that maps to no test is printed
  and kept. It does not change the status.
  exit 1: nothing written. A required option is missing, or a value names
  what the specification and its records do not have. Or the results file is
  refused. Or log wrote the record while the specification has errors.
  exit 2: usage error, or a file that could not be read or written.
- `specarch mcp`
  Serve every command as a tool of the Model Context Protocol, over standard
  input and output.
  exit 0: standard input ended.
  exit 2: usage error, --json given, or standard input or output that could
  not be read or written.
- `specarch merge --out <out> [--vocabulary <vocabulary>]... [--dry-run] <trees>...`
  Merge the partial specifications the readers wrote into one.
  exit 0: the merged specification was written.
  exit 1: merge could not merge a tree. It does not track origin, or
  validate reports an error in it. Or it holds implementation files, records
  or a test that is not the draft that derive writes for it. Or it declares
  a source that another tree declares differently. Or the paths of a source
  changed after the commit a tree read them at. Or a vocabulary is not one
  this build reads.
  exit 2: usage error, fewer than two trees, two vocabularies of one
  language, or a folder or file that could not be read or written.
- `specarch model <paths>...`
  Print the specifications as one JSON document, for a program.
  exit 0: printed.
  exit 2: usage error, a path could not be read, or a folder holds no
  specification, no implementation file and no estate.
- `specarch plan <folder> [--release <release>] [--next] [--brief <brief>] [--export <export>] [--import <import>] [--dry-run]`
  Propose, order and brief the work packages, and round-trip them with a
  tracker.
  exit 0: done; for --next, a package can start.
  exit 1: refused (a release with no record, a package with no record), no
  package can start for --next, or the specification has errors.
  exit 2: usage error, a folder or tracker file that could not be read, or a
  record that could not be written.
- `specarch run <package> [--results <results>] [--base-url <base-url>] [--server <server>] [--callers <callers>] [--setup <setup>] [--dry-run]`
  Run a test package against its environment and write the results as JUnit
  XML.
  exit 0: the results are written and no case failed or errored; a skipped
  case does not change the status.
  exit 1: the results are written and a case failed or errored.
  exit 2: usage error. Or run could not read or find a package, callers file
  or setup program. Or no server is chosen, or run could not write a results
  file.
- `specarch skill --out <out> [--check] [--dry-run]`
  Write an agent skill for SpecArch, in the Agent Skills format, from the
  program's own command definitions.
  exit 0: written, or with --check the skill on disk is current.
  exit 1: with --check, a file differs, is missing or is not the skill's.
  exit 2: usage error, a folder specarch under --out that this command did
  not write, or a file that could not be read or written.
- `specarch try <name> <folder> [--example <example>] [--inputs <inputs>] [--file <file>]`
  Evaluate an algorithm, or the mappings of an operation's calls, on their
  worked examples and print each step.
  exit 0: every evaluation is computed and every example evaluated holds.
  exit 1: refused. The algorithm, the operation or the example is not the
  specification's. Or a name is both an algorithm's and an operation's. Or
  an operation gets --inputs or --file. Or the formula does not check, or
  try cannot read the table. Or no inputs reach a rule, or an example fails,
  or try cannot compute or read it. Or the specification has errors.
  exit 2: usage error, or a folder or file that could not be read.
- `specarch upgrade [--dry-run] [--to <to>] <paths>...`
  Move a specification and its files to the newest version of each format,
  or list what moving them changes.
  exit 0: every change the move names was made, or with --dry-run can be
  made, and no step is left to the author.
  exit 1: a step is left to the author.
  exit 2: usage error, a path that could not be read or written, or a
  version --to names that this program does not write.
- `specarch validate <paths>...`
  Check specifications and implementation files.
  exit 0: every input is valid.
  exit 1: at least one input has an error.
  exit 2: usage error, a path could not be read, or a folder holds no
  specification, no implementation file and no estate.
- `specarch verify [--by <by>] [--name <name>] [--at <at>] [--element <element>]... [--undo] [--dry-run] <paths>...`
  Record in each element who verified it and when, or remove that record.
  exit 0: every element named has the tick, or with --undo no longer has it.
  exit 1: an element was not written, a file or an entry of the
  specification could not be read, --element names no element of the
  specification, or the specification is on a meta-model before 1.0.0.
  exit 2: usage error, a path that could not be read, or a file that could
  not be written.
- `specarch version`
  Print the program version and the meta-model versions it reads.
  exit 0: printed.

## References

Each command's reference, with its arguments, options, files and every exit
status with its remedy; read one when the command is needed. The plug-ins
this machine has are listed by `specarch capabilities --json`, and `specarch
mcp` offers every command as a tool to a client of the Model Context
Protocol.

- [approve](references/approve.md): Record that the documents were read and the specification is approved.
- [capabilities](references/capabilities.md): List what this program and the plug-ins on PATH can do; with --json as a tool listing a program reads.
- [check](references/check.md): Compare a specification with the dumps of the running code, for a CI gate.
- [compare](references/compare.md): Compare alternative implementation files of one specification in one table, from their test results, scan findings and measurements.
- [decide](references/decide.md): Answer an open question with a decision record and take the question out.
- [decision rests](references/decision-rests.md): Print the decisions that rest on a decision, nearest first.
- [decision why](references/decision-why.md): Print the chain of decisions a decision rests on, earliest first.
- [derive](references/derive.md): Write a draft test for every derived case that no test covers. With --fill, add the fixture, input and expect that the design fixes to each test that has none.
- [diff](references/diff.md): Compare two versions of a specification and check the release between them.
- [document](references/document.md): Write a document from a specification.
- [extract](references/extract.md): Write a specification from existing code or documents.
- [facts](references/facts.md): Write the code-facts dump extract reads of a committed folder.
- [gaps](references/gaps.md): List the open questions and what they hold up.
- [generate](references/generate.md): Write code or data from a specification.
- [guide](references/guide.md): Print the order of work, for a person or, with --agent, for an agent.
- [help](references/help.md): Explain an area of SpecArch or one command, from the text built into the program.
- [idioms](references/idioms.md): List the idioms each implementation file uses, and how.
- [idioms diff](references/idioms-diff.md): Print a shipped idiom's parts beside each override's.
- [init](references/init.md): Write the smallest specification that validates into a new folder.
- [log](references/log.md): Record one communication with a stakeholder, from what the analyst reports in chat, as a record beside the specification.
- [log signoff](references/log-signoff.md): Record the sign-off of one gate of the simplified waterfall as a gate-signoff record, with the digest of each locked file.
- [log test-run](references/log-test-run.md): Record one run of the tests, from a JUnit XML results file, as a test-run record beside the specification. Each result maps to its test.
- [mcp](references/mcp.md): Serve every command as a tool of the Model Context Protocol, over standard input and output.
- [merge](references/merge.md): Merge the partial specifications the readers wrote into one.
- [model](references/model.md): Print the specifications as one JSON document, for a program.
- [plan](references/plan.md): Propose, order and brief the work packages, and round-trip them with a tracker.
- [run](references/run.md): Run a test package against its environment and write the results as JUnit XML.
- [skill](references/skill.md): Write an agent skill for SpecArch, in the Agent Skills format, from the program's own command definitions.
- [try](references/try.md): Evaluate an algorithm, or the mappings of an operation's calls, on their worked examples and print each step.
- [upgrade](references/upgrade.md): Move a specification and its files to the newest version of each format, or list what moving them changes.
- [validate](references/validate.md): Check specifications and implementation files.
- [verify](references/verify.md): Record in each element who verified it and when, or remove that record.
- [version](references/version.md): Print the program version and the meta-model versions it reads.
