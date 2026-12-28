package capability

// The facts below are printed by capabilities --json, guide and guide
// --agent alike, and AGENTS.md repeats the agent guide, so each is said
// once, here.

// Workflow is the order of work, one step each.
var Workflow = []string{
	"Pin the program: record the module version and checksum in the repository's agent instructions. `go version -m` prints them for the installed specarch. Check them at the start of each session. `specarch capabilities --json` names the version, formats and plug-ins of this install.",
	"A new specification: `specarch init <folder>` writes the smallest one that validates. `--profile lean` makes a missing test a warning for a small tool or internal daemon. `specarch help start` shows a first entity and operation, what lean relaxes and how to tighten it.",
	"Specification first: change the specification before the code made from it, never a generated file. That means specarch.yaml, its stage folders and the implementation files. A generated file's first lines say which command made it.",
	"After every edit run `specarch validate <folder>`. Exit 0 is valid, 1 lists the errors one per line, 2 is a usage or read error.",
	"Write a case across the design as a scenario under scenarios, keyed SC-n. An example is a member who returns a book late and pays the fee. Give its stakeholder, topic and ordered steps. Each step names the operation, requirements, entity or tests it exercises. A branch names its condition under when. validate checks every name and warns of a must requirement no scenario names. The requirements and techspec documents show the scenarios by topic with a sequence diagram. A test names the scenarios it proves under proves.",
	"Write each idea that the design and the code follow as a principle under principles. Give its name, its statement and its rules in order. Each rule says how the design follows it, what it means for the code, and which program, test or review checks it. validate reports a rule that lacks one of these. The techspec shows the principles as one table, and `specarch plan --brief` gives the rules to the person who writes the code.",
	"Write each thing that can go wrong as a risk under risks, keyed RISK-n. Give its statement, effect and status, what is done against it under mitigations, how it is watched, and the steps to take when it happens under scenario. validate warns of a risk with a gap. `specarch document risks` writes the list that people read at each release. The mark ! stands at a risk that no person has read and promised to act on. Only that person's word runs `specarch verify`, which takes the mark away.",
	"Write the text of a specification in Simplified Technical English, the default writing standard. Use up to 20 words in a sentence of an instruction and 25 in a description. An instruction is a step's action or check. Put one idea in each sentence. Use the active voice, the simple present and the imperative for an instruction. Write the articles. Use one word for one thing, the same word each time. Do not use idioms or figures of speech. Use a list or table for steps and choices. Write technical names exactly as the code does. `specarch validate` warns once at each text under writing_standard. It finds a long sentence, a passive with \"by\" and an idiom from its list. A person judges the rest. Text in double quotes is a mention, not read for the passive or an idiom. `info.writingStandard: bits` checks Indonesian text by Bahasa Indonesia Teknik Sederhana instead (standards/bahasa-indonesia-teknik-sederhana). `[ste, bits]` checks each text by the standard of its language. `info.writingStandard: none` turns the check off. \"The writing standard\" in docs/conventions.md has the rules.",
	"A sprint follows one flow of phases, and each hands the next what it reads. The phases are the business requirements (intent, stakeholders, needs), the requirements and the technical specification (design and decisions). Then come the code (implementation files and generate), the tests and the deployment (deployment, commissioning, operation). A change request from acceptance starts the next sprint at the phase it concerns. docs/sdlc.md names each phase's files and commands.",
	"Run `specarch gaps <folder>` for the open questions and what each holds up. Then ask: `specarch gaps --next <folder>` gives the one question to put next. Put it to the stakeholder it names with two to five options. Explain each with its consequences and recommend one. Record the answer with `specarch decide`, and run `gaps --next` again. `specarch help asking` is the procedure.",
	"Record what a stakeholder said in a meeting, chat, email or call with `specarch log <folder>`. Give who, when, how, what and the words as options. It writes the communication record beside the specification. It prints a line per missing option, saying what to ask the analyst. It guesses nothing. For an answer it prints the `specarch decide --record` line. `specarch help asking` has the procedure.",
	"Write what people read with `specarch document <target> --out <folder> <folder>`. The targets are techspec, requirements, problems, questions, manual and others. Once the owner has read them, they record the approval with `specarch approve`.",
	"Write code with `specarch generate <target> <folder>`. It refuses an unapproved specification unless `--unapproved` makes the output a draft. `--dry-run` lists what it would write. `--check` fails when the files on disk differ, so run it before each commit and in CI.",
	"For an existing system, run `specarch extract <source>` once per surface (documents, database, router, code). Then `specarch merge` the trees, and validate and gaps. `specarch check` compares the specification with the code's own tables later.",
	"When a release moves the formats, `specarch upgrade --dry-run <folder>` lists the changes and the steps left to the author. `specarch upgrade <folder>` makes them.",
}

// ReadingProblems is how to read a problem line and the problems file.
var ReadingProblems = []string{
	"A problem line is file:line:column: severity: path: rule: message [id]. It is the same in validate's output, in problems.txt and in --json as fields.",
	"The severity is error, warning, question or note. An error means the specification is invalid: generate and approve refuse it, and document writes it marked and exits 1. A warning is valid but something is missing or doubtful. A question is open; must and should questions block what they name.",
	"The path is the YAML path of the entry in the merged specification. The rule names the check, the same word in every release. The id is stable across runs, so you can track a problem.",
	"`specarch document problems` writes problems.txt beside problems.sarif. problems.txt starts with the counts, then lists every problem, one line each, with file paths relative to it. Each is also marked above its entry in the YAML files, on a `# specarch-problem:` comment line, and in the written documents.",
	"Fix an error at the file and line it names, then validate again. Do not silence a warning by deleting the entry it is at.",
}

// AskTheOwner is when an agent stops and asks.
var AskTheOwner = []string{
	"Stop for every open must or should question, and any choice between two disagreeing sources, such as a document and the code. The agent records the question and never picks an answer. It asks one at a time, as `specarch gaps --next` ranks them, with a recommended answer. The owner answers and `specarch decide` records it.",
	"Explain before you ask, and never ask by an option's ID alone, such as \"is A-1 ok?\" or \"Q-3: option 2?\". In the message the person reads, not in a file or link, say these. (1) What the question is about, why it must be decided now and what it blocks. (2) What each option is, its ID with its meaning in the system's own terms. (3) What each option leads to: what changes, costs, makes easier or harder later, is hard to undo and who is affected. (4) The option you recommend and why. Then ask for the choice, one question at a time. Never use an ID before the same message has explained it. `specarch gaps --next` prints the question's why and each option's consequences when the question has them under consequences. It says what to explain when it does not. Write them there once, so every asker tells the same thing. Good, from a library lending desk: \"Q-1 decides the loan period, and blocks requirement LEND-4: the manual says 21 days, the service lends for 14. 1. 21 days: the service and its check on the loans table change to 21; members keep books a week longer, reminders and late fees start a week later, and loans already out keep their 14-day due dates. 2. 14 days: the manual changes, nothing in the service does; members who read the manual lose the week they were told about. I recommend 2: it is what members have lived with, and it changes no code. Which do you choose?\"",
	"Approving a specification: `specarch approve --by <stakeholder>` records a person's approval, so only that person's word runs it. The same holds for `specarch verify --by <stakeholder> --name <person>`, which records that the person read an element and found it right.",
	"Generating a draft with --unapproved for anything that will be used, and overwriting a file built by hand.",
	"Any error the agent cannot settle from the specification and its sources, a refusal it does not understand, and anything a remedy does not cover.",
}

// Limits are what the program does not promise.
var Limits = []string{
	"No promise of complete generation. A plug-in writes what its target covers, marks each problem at its entry and names what it does not write. You write the rest by hand.",
	"Hand-written islands: keep hand-written code in files a target does not write, since generate writes every file its plug-in answers. sqlc and scripts never write over a file they did not write. `generate --check` reads a file without the generated header as hand-built. It says whether it matches the output but for the header. An element an implementation file marks ownedBy a stakeholder is generated nowhere.",
	"A specification is never complete. An incomplete one is still read, and every gap is a problem or a question rather than a refusal to read.",
	"The program never runs or deploys the code it generates. A plug-in is found on PATH, answers on standard output and never touches the disk. specarch writes its files.",
	"Prompts: none. Every command runs without asking anything, so no --yes exists. A step that needs a person is a command the person runs (decide, approve).",
}

// Conventions hold for every command.
var Conventions = []string{
	"Give --json on any command but mcp, anywhere before -- but as the value of an option that takes one. mcp refuses it, since its standard output is JSON-RPC. The command prints one JSON object on standard output (key specarchOutput). On exit 2 it prints one error object on standard error (key specarchError, a stable code). model and capabilities print their own, specarchModel and specarchCapabilities, on exit 0. Nothing else is on either stream.",
	"Without --json, results go to standard output and counts and reasons to standard error. It is plain text with no colour or terminal codes, whether or not the output is a terminal. The program has no colour, so it honours NO_COLOR.",
	"--dry-run, on every command that writes, lists each file it would write or remove on standard output and writes nothing.",
	"Exit status: 0 done, 1 the command ran and found what it reports, 2 a usage or read error or a failed plug-in. It reports errors, differences or open questions. Each command's own exit codes and remedies are in its tool entry.",
	"Arguments after -- are paths, even when they start with -.",
	"For an agent's client, `specarch mcp` serves every command as a Model Context Protocol tool over standard input and output. The tools are those `capabilities --json` lists, each call run with --json. `specarch skill --out <folder>` writes `<folder>/specarch`, an Agent Skills folder. It holds this guide and each command's reference, to write again after an upgrade.",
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
