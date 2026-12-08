package capability

// The facts below are printed by capabilities --json, guide and guide
// --agent alike, and AGENTS.md repeats the agent guide, so each is said
// once, here.

// Workflow is the order of work, one step each.
var Workflow = []string{
	"Pin the program: record the module version and checksum `go version -m` prints for the installed specarch in the repository's agent instructions, and check them at the start of each session; `specarch capabilities --json` names the version, the formats and the plug-ins this install has.",
	"A new specification: `specarch init <folder>` writes the smallest one that validates, and `--profile lean` makes a missing test a warning for a small tool or an internal daemon; `specarch help start` shows a first entity and operation, what lean relaxes and how to tighten it.",
	"Specification first: change the specification (specarch.yaml, its stage folders, the implementation files) before the code made from it, never a generated file; a generated file's first lines say which command made it.",
	"After every edit run `specarch validate <folder>`: exit 0 is valid, 1 lists the errors one per line, 2 is a usage or read error.",
	"A case across the design, such as a member returning a book late and paying the fee: write it as a scenario under scenarios, keyed SC-n, with its stakeholder, topic and ordered steps, each step naming the operation, requirements, entity or tests it exercises and a branch naming its condition under when; validate checks every name it gives and warns of a must requirement no scenario names, the requirements and techspec documents show the scenarios by topic with a sequence diagram, and a test names the scenarios it proves under proves.",
	"Write the text of a specification in Simplified Technical English, the default writing standard: up to 20 words in a sentence of an instruction (a step's action or check) and 25 in a description; one idea in each sentence; the active voice and the simple present; the imperative for an instruction; the articles written; one word for one thing, the same word each time; no idioms or figures of speech; a list or a table for steps and choices; technical names exactly as the code writes them. `specarch validate` warns once at each text under writing_standard: a long sentence, a passive with \"by\" and an idiom from its list; a person judges the rest. Text in double quotes is a mention and is not read for the passive or an idiom. `info.writingStandard: bits` checks Indonesian text by Bahasa Indonesia Teknik Sederhana instead (standards/bahasa-indonesia-teknik-sederhana), and `[ste, bits]` checks each text by the standard of its language. `info.writingStandard: none` turns the check off; \"The writing standard\" in docs/conventions.md has the rules.",
	"A sprint follows one flow: the business requirements (intent, stakeholders, needs), the requirements, the technical specification (design and decisions), the code (implementation files and generate), the tests, and the deployment (deployment, commissioning, operation); each phase hands the next what it reads, and a change request from acceptance starts the next sprint at the phase it concerns. docs/sdlc.md names the files and commands of each phase.",
	"Run `specarch gaps <folder>` for the open questions and what each holds up; then ask: `specarch gaps --next <folder>` gives the one question to put next, put it to the stakeholder it names with two to five options, each explained with its consequences, and one recommended, record the answer with `specarch decide`, and run `gaps --next` again; `specarch help asking` is the procedure.",
	"What a stakeholder said in a meeting, a chat, an email or a call: `specarch log <folder>` with who, when, how, what and the words as options writes the communication record beside the specification, prints a line per missing option saying what to ask the analyst, and guesses nothing; for an answer it prints the `specarch decide --record` line; `specarch help asking` has the procedure.",
	"Write what people read with `specarch document <target> --out <folder> <folder>` (techspec, requirements, problems, questions, manual and the others); once the owner has read them, they record the approval with `specarch approve`.",
	"Write code with `specarch generate <target> <folder>`; it refuses an unapproved specification unless `--unapproved` makes the output a draft. `--dry-run` lists what it would write; `--check` fails when the files on disk differ, so run it before each commit and in CI.",
	"For a system that exists already: `specarch extract <source>` once per surface (documents, database, router, code), `specarch merge` the trees, then validate and gaps; `specarch check` compares the specification with the code's own tables later.",
	"When a release moves the formats: `specarch upgrade --dry-run <folder>` lists the changes and the steps left to the author, `specarch upgrade <folder>` makes them.",
}

// ReadingProblems is how to read a problem line and the problems file.
var ReadingProblems = []string{
	"A problem line is file:line:column: severity: path: rule: message [id], the same in validate's output, in problems.txt and in --json as fields.",
	"The severity is error (the specification is invalid: generate and approve refuse it, document writes with the error marked and exits 1), warning (valid, but something is missing or doubtful), question (an open question; must and should questions block what they name) or note.",
	"The path is the YAML path of the entry in the merged specification; the rule names the check, the same word in every release; the id is stable across runs, so a problem can be tracked.",
	"problems.txt, which `specarch document problems` writes beside problems.sarif, starts with the counts, then lists every problem, one line each, with the file paths relative to it; each one is also marked above its entry in the YAML files, on a `# specarch-problem:` comment line, and in the documents written.",
	"Fix an error at the file and line it names, then validate again; do not silence a warning by deleting the entry it is at.",
}

// AskTheOwner is when an agent stops and asks.
var AskTheOwner = []string{
	"Every open must or should question, and any choice between two sources that disagree (a document and the code): the agent records the question, never picks an answer; it asks one at a time, as `specarch gaps --next` ranks them, with an answer it recommends, the owner answers and `specarch decide` records it.",
	"Explain before you ask, and never ask by an option's ID alone, such as \"is A-1 ok?\" or \"Q-3: option 2?\": in the message the person reads, not in a file or a link, say (1) what the question is about and why it must be decided now, what it blocks; (2) what each option is, its ID with its meaning in the system's own terms; (3) what each option leads to: what changes, what it costs, what it makes easier or harder later, what is hard to undo, and who is affected; (4) the option you recommend and why; then ask for the choice, one question at a time. An ID is never used before the same message has explained it. `specarch gaps --next` prints the question's why and each option's consequences when the question has them under consequences, and says what to explain when it does not; write them there, once, so every asker tells the same thing. Good, from a library lending desk: \"Q-1 decides the loan period, and blocks requirement LEND-4: the manual says 21 days, the service lends for 14. 1. 21 days: the service and its check on the loans table change to 21; members keep books a week longer, reminders and late fees start a week later, and loans already out keep their 14-day due dates. 2. 14 days: the manual changes, nothing in the service does; members who read the manual lose the week they were told about. I recommend 2: it is what members have lived with, and it changes no code. Which do you choose?\"",
	"Approving a specification: `specarch approve --by <stakeholder>` records a person's approval, so only that person's word runs it.",
	"Generating a draft with --unapproved for anything that will be used, and overwriting a file built by hand.",
	"Any error the agent cannot settle from the specification and its sources, a refusal it does not understand, and anything a remedy does not cover.",
}

// Limits are what the program does not promise.
var Limits = []string{
	"No promise of complete generation: a plug-in writes what its target covers from the specification, marks each problem at its entry, and names what it does not write; the rest is written by hand.",
	"Hand-written islands: keep code written by hand in files a target does not write, since generate writes every file its plug-in answers (sqlc and scripts never write over a file they did not write); `generate --check` reads a file without the generated header as built by hand and says whether it matches the output but for the header; an element an implementation file marks ownedBy a stakeholder is generated nowhere.",
	"A specification is never complete: an incomplete one is still read, and every gap is a problem or a question rather than a refusal to read.",
	"The program never runs or deploys the code it generates; a plug-in is found on PATH, answers on standard output and never touches the disk, and specarch writes its files.",
	"Prompts: none. Every command runs without asking anything, so no --yes exists; a step that needs a person is a command the person runs (decide, approve).",
}

// Conventions hold for every command.
var Conventions = []string{
	"--json, on any command but mcp, whose standard output is JSON-RPC and which refuses it, given anywhere before -- but as the value of an option that takes one, prints one JSON object on standard output (key specarchOutput; model and capabilities print their own, specarchModel and specarchCapabilities, on exit 0) and, on exit 2, one error object on standard error (key specarchError, a stable code), and nothing else on either.",
	"Without --json, results go to standard output and counts and reasons to standard error, as plain text with no colour or terminal codes, whether or not the output is a terminal; NO_COLOR is honoured by having no colour.",
	"--dry-run, on every command that writes, lists each file it would write or remove on standard output and writes nothing.",
	"Exit status: 0 done, 1 the command ran and found what it reports (errors, differences, open questions), 2 a usage or read error or a failed plug-in; each command's own exit codes and remedies are in its tool entry.",
	"Arguments after -- are paths, even when they start with -.",
	"For an agent's client: `specarch mcp` serves every command as a tool of the Model Context Protocol over standard input and output, the tools `capabilities --json` lists, each call run with --json; `specarch skill --out <folder>` writes `<folder>/specarch`, an Agent Skills folder holding this guide and each command's reference, to write again after an upgrade.",
}

// ErrorCodes are the codes of the error object --json prints on standard
// error.
var ErrorCodes = []ErrorCodeMeaning{
	{"usage", "The command line is wrong: an unknown command or option, or a missing argument; the message says which."},
	{"read", "A path given or needed could not be read."},
	{"write", "A file could not be written."},
	{"plugin", "A generator plug-in was not found on PATH, failed, or answered something that is not specarch's JSON."},
	{"failed", "Any other failure of exit status 2; the message and detail say what happened."},
}

// Outputs describe the two objects --json prints.
var Outputs = map[string]any{
	"standardOutput": map[string]any{
		"specarchOutput": "the version of this object, 1.0.0",
		"command":        "the command run, such as validate or idioms diff",
		"exitStatus":     "the exit status",
		"meaning":        "what the exit status means for this command",
		"remedy":         "what to do about it, when the command names a remedy",
		"diagnostics":    "the problem lines, each as file, line, column, severity, path, rule, message and id",
		"lines":          "every other line the command printed on standard output",
		"messages":       "the lines the command printed on standard error: counts, progress and reasons",
		"exceptions":     "model and capabilities, which print one JSON object of their own, print it as it is on exit 0: specarchModel and specarchCapabilities",
	},
	"standardError": map[string]any{
		"specarchError": "the version of this object, 1.0.0",
		"command":       "the command run",
		"exitStatus":    "2",
		"code":          "a stable code, one of errorCodes",
		"message":       "the first line the command printed on standard error",
		"detail":        "the lines after it",
		"remedy":        "what to do about it",
	},
}
