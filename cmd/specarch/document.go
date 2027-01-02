package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/approval"
	"github.com/SpecArch/specarch/internal/disk"
	"github.com/SpecArch/specarch/internal/generate"
	"github.com/SpecArch/specarch/internal/problems"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/validate"
	"github.com/SpecArch/specarch/internal/verified"
)

// documentTargets are the document targets of the design; builtDocuments
// says which this program has.
var (
	documentTargets = generate.DocumentTargets
	builtDocuments  = generate.BuiltDocuments
)

// planned is one file a target wants on disk.
type planned struct {
	path    string
	content string
	// comparison is "object-literal" for a file a plug-in marks as one
	// object literal of data, which --check compares by value (ADR-093).
	comparison string
	// binary marks a file that is not text, which a plug-in answered in
	// base64; --check compares it byte for byte and reads no header in it.
	binary bool
}

// loaded is one validated specification with its implementation files
// parsed, and the diagnostics its open questions cover.
type loaded struct {
	spec    *spec.Spec
	impls   []generate.Implementation
	diags   []validate.Diagnostic // the errors and warnings validate keeps
	covered []validate.Diagnostic
	// unresolved are the references into other specifications the run
	// could not resolve.
	unresolved []validate.Reference
	// chains and grants are what the modules given with this one say of
	// it: the delegation chains that reach it and the identity module's
	// roles that reach its permissions.
	chains []validate.Chain
	grants []validate.RoleColumn
	// given are the specifications of the run, by name, which the derived
	// cases read the identity module from.
	given validate.Given
}

// marks are the errors and warnings of the specification as the documents
// in folder mark them: files named from there, and the pointer kept only
// for a problem in a fragment of the merged specification, which is any
// file in the specification's folder but an implementation file, so that
// a fragment that does not parse is one too.
func (l loaded) marks(folder string) []generate.Mark {
	implementations := map[string]bool{}
	for _, i := range l.spec.Implementations {
		implementations[filepath.Clean(i.Path)] = true
	}
	dir := filepath.Clean(l.spec.Dir) + string(filepath.Separator)
	var out []generate.Mark
	for _, d := range l.diags {
		m := generate.Mark{Severity: string(d.Severity), File: relSlash(folder, d.File), Line: d.Line, Column: d.Column, Rule: string(d.Rule), Message: d.Message, ID: d.ID, Roles: d.Roles}
		file := filepath.Clean(d.File)
		switch {
		case implementations[file]:
			m.Implementation, m.InFile = d.File, d.Path
		case strings.HasPrefix(file, dir):
			m.Pointer = d.Path
		}
		out = append(out, m)
	}
	return out
}

// state gathers what the documents need beyond the
// specification: the keys the open questions cover, where the approval
// of this version stands, and the derived cases the test plan lists as
// left out.
func (l loaded) state() *generate.State {
	st := &generate.State{Missing: map[string][]string{}}
	for _, d := range l.covered {
		if d.Rule == validate.RuleSchema && strings.HasSuffix(d.Message, " is missing; add it here") {
			st.Missing[d.Path] = append(st.Missing[d.Path], strings.TrimSuffix(d.Message, " is missing; add it here"))
		}
	}
	for _, p := range l.spec.Problems {
		if verified.Unread(p.Rule, p.Message) {
			st.Unread = append(st.Unread, p.Path)
		}
	}
	version := source.Str(source.Child(source.Child(l.spec.Root, "info"), "version"))
	st.Approved, st.Approval = approval.State(l.spec.Dir, version)
	if st.Approved {
		if rec, err := approval.Read(l.spec.Dir, version); err == nil && rec != nil {
			st.ApprovedOn = rec.Date
		}
	}
	for _, r := range l.spec.Records {
		if doc := source.Parse(r.Data); doc.Root != nil {
			st.Records = append(st.Records, doc.Root)
		}
	}
	st.StatePaths = validate.StatePaths(l.spec.Root)
	st.Places = l.namedPlaces()
	for _, r := range l.unresolved {
		st.References = append(st.References, generate.Reference{Path: r.Path, Text: r.Text, Specification: r.Specification, Version: r.Version, Waits: r.Waits})
	}
	for _, c := range l.chains {
		ch := generate.Chain{Operation: c.Operation}
		for _, h := range c.Hops {
			ch.Hops = append(ch.Hops, generate.Hop(h))
		}
		st.Chains = append(st.Chains, ch)
	}
	for _, g := range l.grants {
		st.Grants = append(st.Grants, generate.RoleColumn(g))
	}
	for _, c := range validate.LeftOutCases(l.spec.Root, l.given) {
		st.LeftOut = append(st.LeftOut, generate.LeftOut{Subject: c.Subject, Case: c.Case, Scenario: c.Scenario, Reason: c.Reason})
	}
	return st
}

// documentInputs gathers what generate.Document takes beside the
// specification to write target into folder: the implementation files,
// named from there, and the state with the records, the marks and, for
// the html target, the site's parts. document writes with it and approve
// compares with it, so the two cannot disagree on what a document says.
func (l loaded) documentInputs(target, folder string, stderr io.Writer) ([]generate.Implementation, *generate.State) {
	var impls []generate.Implementation
	for _, i := range l.impls {
		impls = append(impls, generate.Implementation{Node: i.Node, Rel: relSlash(folder, i.Path), Path: i.Path, Idioms: i.Idioms})
	}
	// The drawings over their budget are warned only where the documents
	// draw them, not by validate or generate (docs/diagram-style.md,
	// point 6).
	l.diags = append(slices.Clip(l.diags), budgetDiags(l.spec, l.impls, l.chains, l.covered)...)
	st := l.state()
	st.RecordsRel = relSlash(folder, l.spec.RecordsDir)
	st.Marks = l.marks(folder)
	if target == "html" {
		st.Site = siteParts(l, folder, stderr)
	}
	return impls, st
}

// namedPlaces finds, for each question that names what the source gives,
// the file and line of the element whose key it leaves out, from the
// specification's root.
func (l loaded) namedPlaces() map[string]string {
	places := map[string]string{}
	for _, q := range source.Pairs(source.Child(l.spec.Root, "questions")) {
		blocks := source.Items(source.Child(q.Value, "blocks"))
		if source.Child(q.Value, "names") == nil || len(blocks) != 1 {
			continue
		}
		b, ok := spec.ParseBlock(blocks[0].Value)
		if !ok || b.Key() == "" {
			continue
		}
		// The element is the key's parent; its key node, or its item in a
		// list, is where it starts.
		var at *yaml.Node
		n := l.spec.Root
		for _, t := range b.Tokens[:len(b.Tokens)-1] {
			parent := source.Deref(n)
			n = source.Child(parent, t)
			if parent != nil && parent.Kind == yaml.MappingNode {
				at = source.Key(parent, t)
			} else {
				at = n
			}
		}
		if at == nil || n == nil {
			continue
		}
		file, err := filepath.Rel(l.spec.Dir, l.spec.Files[at])
		if err != nil || l.spec.Files[at] == "" {
			continue
		}
		places[blocks[0].Value] = fmt.Sprintf("%s:%d", filepath.ToSlash(file), at.Line)
	}
	return places
}

// runDocument implements the document command and its checkStatus
// algorithm: 2 for a usage or read error, 1 for invalid input, a marker
// error or, with --check, a difference, 0 otherwise.
func runDocument(args []string, stdout, stderr io.Writer) int {
	everyone, args, msg := audienceArg(args)
	language := generate.DefaultLanguage
	if msg == "" {
		language, args, msg = languageArg(args)
	}
	var given []string
	if msg == "" {
		given, args, msg = formatArg(args)
	}
	var only []string
	if msg == "" {
		only, args, msg = bookArg(args)
	}
	if msg != "" {
		fmt.Fprintf(stderr, "%s\n\n%s", msg, usage)
		return 2
	}
	page, args, msg := pageArgs(args)
	if msg != "" {
		fmt.Fprintf(stderr, "%s\n\n%s", msg, usage)
		return 2
	}
	if firstPositional(args) == "pdf" {
		fmt.Fprintf(stderr, "specarch document has no target pdf: the books are specarch document books (pdf by default, --format docx for Word), and any document as PDF is specarch document <target> --format pdf\n\n%s", usage)
		return 2
	}
	target, out, check, paths, set, msg := parseTargetArgs("document", documentTargets, []string{"dry-run"}, args)
	if msg == "" && given != nil {
		given, msg = formatsFor(target, given)
	}
	if msg == "" && only != nil && target != "books" {
		msg = fmt.Sprintf("specarch document %s takes no --book: --book names the books that specarch document books writes, which are %s", target, strings.Join(generate.BookNames(), ", "))
	}
	if msg == "" {
		msg = page.misfit(target, out, check || set["dry-run"], everyone)
	}
	if msg == "" && language != generate.DefaultLanguage && out == "" && !page.open {
		msg = fmt.Sprintf("specarch document --language %s needs --out: the folder the implementation files name holds the documents in English, which approve compares, and a document in another language is written beside them, not over them", language)
	}
	if msg == "" && everyone && target == "problems" {
		msg = "specarch document problems has no --audience: the problems file and the marks are for the people who fix the specification, so they hold every element"
	}
	if msg == "" && everyone && out == "" {
		msg = "specarch document --audience external needs --out: the folder the implementation files name holds the documents with every element, and a document for everyone is written beside them, not over them"
	}
	if msg != "" {
		fmt.Fprintf(stderr, "%s\n\n%s", msg, usage)
		return 2
	}
	if !builtDocuments[target] {
		var built []string
		for _, t := range documentTargets {
			if builtDocuments[t] {
				built = append(built, t)
			}
		}
		fmt.Fprintf(stderr, "specarch document: this build has no %s documentor; it has %s\n", target, strings.Join(built, ", "))
		return 2
	}
	release, err := generate.UseLanguage(language)
	if err != nil {
		fmt.Fprintf(stderr, "specarch document: %v\n", err)
		return 2
	}
	defer release()
	w := disk.For(set["dry-run"], stdout)
	if target == "problems" {
		return runProblems(paths, out, check, w, stdout, stderr)
	}
	specs, estates, invalid, status := readInputs(paths, "document", stdout, stderr, nil)
	if status != 0 {
		return status
	}
	if page.open {
		return serveHTML(specs, page, language, stdout, stderr)
	}
	var plan []planned
	if target == "techspec" {
		for _, ce := range estates {
			p, over, ok := estatePlan(ce, specs, out)
			if ok {
				fmt.Fprintln(stdout, over.String())
			}
			plan = append(plan, p)
			if d, ok := estateMarkdownOnly(ce, p.path, given); ok {
				fmt.Fprintln(stdout, d.String())
			}
		}
	}
	failed := false
	skipped, noHandovers, noBooks := 0, 0, 0
	for _, l := range specs {
		if out == "" && !namesOutput(l, target) {
			fmt.Fprintln(stdout, noOutputFolder(l, target, "document").String())
			skipped++
			continue
		}
		if target == "handover" && source.Child(l.spec.Root, "handover") == nil {
			fmt.Fprintln(stdout, noHandover(l).String())
			skipped++
			noHandovers++
			continue
		}
		folder, status := outputFolder(l, target, out, stderr)
		if status != 0 {
			return status
		}
		if msg := overConfigured(l, target, folder, everyone, language); msg != "" {
			fmt.Fprintf(stderr, "%s\n\n%s", msg, usage)
			return 2
		}
		formats, msg := l.formats(target, given)
		if msg != "" {
			fmt.Fprintln(stderr, msg)
			return 2
		}
		impls, st := l.documentInputs(target, folder, stderr)
		root := l.spec.Root
		if everyone {
			root = l.forEveryone(root, impls, st)
		}
		files, err := l.documentFiles(target, formats, only, root, folder, impls, st, page.template, stdout, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "specarch document %s: %v\n", target, err)
			return 2
		}
		if target == "books" && len(files) == 0 {
			// The lines on standard output name each book and its reason.
			skipped++
			noBooks++
			continue
		}
		plan = append(plan, files...)
		// A document for everyone or in another language writes no region
		// of specarch.md, which is written in English for every element,
		// and nor does a run that writes no Markdown.
		if target != "techspec" || everyone || language != generate.DefaultLanguage || !slices.Contains(formats, "md") && formats != nil {
			continue
		}

		companion := filepath.Join(l.spec.Dir, generate.CompanionName)
		if text, err := os.ReadFile(companion); err == nil {
			rewritten, errs := generate.RewriteMarkers(string(text), l.spec.Root, impls)
			for _, e := range errs {
				fmt.Fprintf(stdout, "%s:%d: error: %s\n", companion, e.Line, e.Message)
				failed = true
			}
			plan = append(plan, planned{path: companion, content: rewritten})
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(stderr, "specarch: cannot read %s: %v\n", companion, err)
			return 2
		}
	}
	if failed {
		fmt.Fprintln(stderr, "specarch document: the markers have errors, so nothing was written")
		return 1
	}
	if skipped == len(specs) && len(plan) == 0 {
		switch {
		case noBooks == len(specs):
			fmt.Fprintf(stderr, "specarch: no book is written: no specification given holds data for a book that --book names (%s), as the notes say; write the part that a note names, or name another book\n", strings.Join(only, ", "))
		case noBooks > 0:
			fmt.Fprintln(stderr, "specarch: every specification given was passed over for books, with no output folder or no data for a book that --book names, as the warnings and the notes say; nothing was written")
		case noHandovers == len(specs):
			fmt.Fprintln(stderr, "specarch: no specification given has a handover, so there is no handover document to write; add runBy: customer to the environment the customer runs, and a handover saying what they receive")
		case noHandovers > 0:
			fmt.Fprintf(stderr, "specarch: every specification given was passed over for %s, with no output folder or no handover, as the warnings say; nothing was written\n", target)
		default:
			fmt.Fprintf(stderr, "specarch: no output folder for %s in any specification given; give --out, or an implementation file whose targets name %s and its output\n", target, target)
		}
		return 2
	}
	if check {
		status = checkPlan("document", plan, stdout, stderr)
	} else {
		if target == "html" && !w.Dry() {
			if status = checkDrawn(plan, stderr); status != 0 {
				return status
			}
		}
		status = writePlan("document", plan, w, stderr)
	}
	if status == 0 && invalid {
		fmt.Fprintln(stderr, "specarch document: the input has errors; they are marked in the documents and listed in the problems file")
		return 1
	}
	return status
}

// documentFiles are the files a document target writes into folder in
// each of formats: the Markdown document, the same document as a book in
// docx or pdf, the books of the books target (ADR-248, ADR-249), or the
// page of the html target (ADR-276).
// An error names the target's file, the format and what the writer said.
// For the books target, only names the books to write, nil for each book,
// and notes gets one line for each book that is not written, because the
// specification holds no data for it (ADR-278).
func (l loaded) documentFiles(target string, formats []string, only []string, root *yaml.Node, folder string, impls []generate.Implementation, st *generate.State, template string, notes, stderr io.Writer) ([]planned, error) {
	relRoot := relSlash(folder, l.spec.RootFile)
	if target == "html" {
		text, err := l.page(root, relRoot, impls, st, template, stderr)
		if err != nil {
			return nil, fmt.Errorf("cannot make the page %s: %v", filepath.Join(folder, generate.DocumentName(target)), err)
		}
		return []planned{{path: filepath.Join(folder, generate.DocumentName(target)), content: text}}, nil
	}
	var out []planned
	for i, format := range formats {
		switch {
		case target == "books":
			books, left, err := generate.Books(format, only, root, relRoot, impls, st)
			if err != nil {
				return nil, fmt.Errorf("cannot write the %s books into %s: %v", format, folder, err)
			}
			if i == 0 {
				for _, b := range left {
					fmt.Fprintf(notes, "%s: note: document books does not write %s: %s\n", l.spec.RootFile, b.Name, b.Reason)
				}
			}
			for _, b := range books {
				out = append(out, planned{path: filepath.Join(folder, b.Name), content: string(b.Data), binary: true})
			}
		case format == "md":
			text, _ := generate.Document(target, root, relRoot, impls, st)
			out = append(out, planned{path: filepath.Join(folder, generate.DocumentName(target)), content: text})
		default:
			f, err := generate.DocumentBook(target, format, root, relRoot, impls, st)
			if err != nil {
				return nil, fmt.Errorf("cannot write %s as %s into %s: %v", target, format, folder, err)
			}
			out = append(out, planned{path: filepath.Join(folder, f.Name), content: string(f.Data), binary: true})
		}
	}
	return out, nil
}

// formatArg takes --format out of the arguments: one format, several
// separated by commas, or all (ADR-249). nil means it was not given.
func formatArg(args []string) (formats []string, rest []string, msg string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		value, ok := "", false
		switch {
		case a == "--":
			return formats, append(rest, args[i:]...), ""
		case a == "--format":
			if i+1 >= len(args) {
				return nil, nil, "--format needs a value: md, docx, pdf, several of them separated by commas, or all"
			}
			value, ok = args[i+1], true
			i++
		case strings.HasPrefix(a, "--format="):
			value, ok = strings.TrimPrefix(a, "--format="), true
		}
		if !ok {
			rest = append(rest, a)
			continue
		}
		if formats != nil {
			return nil, nil, "--format is given twice; name every format in one, separated by commas, such as --format md,pdf"
		}
		formats = []string{}
		for _, v := range strings.Split(value, ",") {
			if v != "all" && !slices.Contains(spec.DocumentFormats, v) {
				return nil, nil, fmt.Sprintf("--format has no value %q: the formats are md, docx and pdf, several of them separated by commas, or all for every format the target writes", v)
			}
			if v == "all" && value != "all" {
				return nil, nil, fmt.Sprintf("--format %s names all beside other formats; give all alone, or the formats separated by commas", value)
			}
			if slices.Contains(formats, v) {
				return nil, nil, fmt.Sprintf("--format %s names %s twice", value, v)
			}
			formats = append(formats, v)
		}
	}
	return formats, rest, ""
}

// bookArg takes --book out of the arguments: the books that the books
// target writes, one or several separated by commas (ADR-278). nil means
// it was not given, and the target then writes each book.
func bookArg(args []string) (books []string, rest []string, msg string) {
	names := generate.BookNames()
	for i := 0; i < len(args); i++ {
		a := args[i]
		value, ok := "", false
		switch {
		case a == "--":
			return books, append(rest, args[i:]...), ""
		case a == "--book":
			if i+1 >= len(args) {
				return nil, nil, "--book needs a value: one book of specarch document books, or several separated by commas; the books are " + strings.Join(names, ", ")
			}
			value, ok = args[i+1], true
			i++
		case strings.HasPrefix(a, "--book="):
			value, ok = strings.TrimPrefix(a, "--book="), true
		}
		if !ok {
			rest = append(rest, a)
			continue
		}
		if books != nil {
			return nil, nil, "--book is given twice; name every book in one, separated by commas, such as --book user-manual,operations-guide"
		}
		books = []string{}
		for _, v := range strings.Split(value, ",") {
			if !slices.Contains(names, v) {
				return nil, nil, fmt.Sprintf("--book has no value %q: the books are %s, one or several of them separated by commas", v, strings.Join(names, ", "))
			}
			if slices.Contains(books, v) {
				return nil, nil, fmt.Sprintf("--book %s names %s twice", value, v)
			}
			books = append(books, v)
		}
	}
	return books, rest, ""
}

// formatsFor checks the formats given with --format against those the
// target writes, and returns them in the target's order, all as every one.
func formatsFor(target string, given []string) ([]string, string) {
	has := spec.FormatsOf(target)
	if has == nil {
		return nil, fmt.Sprintf("specarch document %s takes no --format: it writes %s only; --format is for the documents written as md, docx or pdf and for books", target, spec.OwnFiles(target))
	}
	if len(given) == 1 && given[0] == "all" {
		return has, ""
	}
	var out []string
	for _, f := range has {
		if slices.Contains(given, f) {
			out = append(out, f)
		}
	}
	for _, f := range given {
		if !slices.Contains(has, f) {
			if target == "books" && f == "md" {
				return nil, "specarch document books has no format md: a book is made from the Markdown documents, which each document target writes as <target>.md; its formats are pdf and docx"
			}
			return nil, fmt.Sprintf("specarch document %s has no format %s; its formats are %s", target, f, strings.Join(has, ", "))
		}
	}
	return out, ""
}

// formats are the formats target is written in for this specification:
// those given with --format, else those the implementation files name
// under targets (they must agree), else the target's first. A value the
// target does not write is an error of the specification (document_format)
// and is passed over here, so the documents are still written.
func (l loaded) formats(target string, given []string) ([]string, string) {
	has := spec.FormatsOf(target)
	if has == nil {
		return nil, "" // html and problems write their own files only
	}
	if given != nil {
		return given, ""
	}
	var named []string
	from := ""
	for _, i := range l.impls {
		node := source.Child(source.Child(source.Child(i.Node, "targets"), target), "formats")
		if node == nil {
			continue
		}
		var these []string
		for _, f := range has {
			for _, item := range source.Items(node) {
				if item.Value == f && !slices.Contains(these, f) {
					these = append(these, f)
				}
			}
		}
		if from != "" && !slices.Equal(these, named) {
			return nil, fmt.Sprintf("specarch: the implementation files of %s name different formats for %s (%s in %s, %s in %s); name the same formats in both, or give --format", l.spec.Dir, target, strings.Join(named, ", "), from, strings.Join(these, ", "), i.Path)
		}
		named, from = these, i.Path
	}
	if len(named) > 0 {
		return named, ""
	}
	return has[:1], ""
}

// overConfigured refuses a document for everyone or in another language
// written to the folder the implementation files name for the target:
// that folder holds the documents in English with every element, which
// approve compares, and the other document would be written over them.
func overConfigured(l loaded, target, folder string, everyone bool, language string) string {
	if !everyone && language == generate.DefaultLanguage || !namesOutput(l, target) {
		return ""
	}
	configured, status := outputFolder(l, target, "", io.Discard)
	if status != 0 {
		return ""
	}
	given, err1 := filepath.Abs(folder)
	named, err2 := filepath.Abs(configured)
	if err1 != nil || err2 != nil || given != named {
		return ""
	}
	what := "--audience external"
	if language != generate.DefaultLanguage {
		what = "--language " + language
	}
	return fmt.Sprintf("specarch document %s --out %s: %s is the folder the implementation files of %s name for %s, which holds the documents in English with every element that approve compares; give --out another folder, so the document is written beside them, not over them", what, folder, configured, l.spec.Dir, target)
}

// languageArg takes --language out of the arguments: the language the
// documents are written in, English when it is not given (ADR-241).
func languageArg(args []string) (language string, rest []string, msg string) {
	language = generate.DefaultLanguage
	for i := 0; i < len(args); i++ {
		a := args[i]
		value, ok := "", false
		switch {
		case a == "--":
			return language, append(rest, args[i:]...), ""
		case a == "--language":
			if i+1 >= len(args) {
				return "", nil, "--language needs a value: " + strings.Join(generate.Languages(), " or ")
			}
			value, ok = args[i+1], true
			i++
		case strings.HasPrefix(a, "--language="):
			value, ok = strings.TrimPrefix(a, "--language="), true
		}
		if !ok {
			rest = append(rest, a)
			continue
		}
		if !slices.Contains(generate.Languages(), value) {
			return "", nil, fmt.Sprintf("--language has no value %q: the documents are written in %s; a tag for another language needs a catalog of its texts in SpecArch (docs/languages.md)", value, strings.Join(generate.Languages(), " or "))
		}
		language = value
	}
	return language, rest, ""
}

// audienceArg takes --audience out of the arguments: everyone is true for
// --audience external, the one audience a document is written for apart
// from the people who build the system (ADR-119).
func audienceArg(args []string) (everyone bool, rest []string, msg string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		value, ok := "", false
		switch {
		case a == "--":
			return everyone, append(rest, args[i:]...), ""
		case a == "--audience":
			if i+1 >= len(args) {
				return false, nil, "--audience needs a value: external"
			}
			value, ok = args[i+1], true
			i++
		case strings.HasPrefix(a, "--audience="):
			value, ok = strings.TrimPrefix(a, "--audience="), true
		}
		if !ok {
			rest = append(rest, a)
			continue
		}
		if value != "external" {
			return false, nil, fmt.Sprintf("--audience has no value %q: external is the one value, for a document for everyone; without --audience a document holds every element and marks the internal ones", value)
		}
		everyone = true
	}
	return everyone, rest, ""
}

// forEveryone is the specification a document for everyone reads, with
// the implementation files, the records and the state cut to it: the
// approval, the marks, the references that wait, the keys a question
// covers, the state machines' paths and the derived cases left out, none of
// them about an element left out.
func (l loaded) forEveryone(root *yaml.Node, impls []generate.Implementation, st *generate.State) *yaml.Node {
	root, w := generate.ForEveryone(root)
	st.Withheld = w
	// The implementation files come before the marks: a problem at a role
	// left out in one is known only once the file is read.
	for i := range impls {
		impls[i].Node = w.ForEveryoneImplementation(impls[i].Path, impls[i].Node)
	}
	for i, r := range st.Records {
		st.Records[i] = w.ForEveryoneRecord(r)
	}
	_, st.Approval = approval.StateSaying(l.spec.Dir, source.Str(source.Child(source.Child(root, "info"), "version")), func(role string) string {
		if w.CoversRole(role) {
			return generate.InternalStakeholder
		}
		return role
	})
	var marks []generate.Mark
	covered := map[string]bool{} // by ID
	for _, m := range st.Marks {
		if w.CoversMark(m) {
			covered[m.ID] = true
			continue
		}
		marks = append(marks, m)
	}
	st.Marks = marks
	var refs []generate.Reference
	for _, r := range st.References {
		if !w.Covers(r.Path) {
			refs = append(refs, r)
		}
	}
	st.References = refs
	for ptr := range st.Missing {
		if w.Covers(ptr) {
			delete(st.Missing, ptr)
		}
	}
	if st.Site != nil {
		var listed []generate.Listed
		for _, p := range st.Site.Problems {
			if covered[p.ID] || w.CoversProblem(p.Pointer) {
				continue
			}
			// Only the open question gives the role that decides it. An
			// error or a warning at the question keeps its own words.
			if p.Severity == string(problems.Question) && w.Deciders[p.Pointer] {
				p.Message, p.Line = p.UnnamedMessage, p.UnnamedLine
			}
			listed = append(listed, p)
		}
		st.Site.Problems = listed
	}
	st.StatePaths = validate.StatePaths(root)
	st.LeftOut = nil
	for _, c := range validate.LeftOutCases(root, l.given) {
		st.LeftOut = append(st.LeftOut, generate.LeftOut{Subject: c.Subject, Case: c.Case, Scenario: c.Scenario, Reason: c.Reason})
	}
	return root
}

// loadSpecs reads and validates every specification under paths. An
// invalid one prints its errors; nothing is produced then.
func loadSpecs(paths []string, verb string, stdout, stderr io.Writer) ([]loaded, int) {
	specs, invalid, status := readSpecs(paths, verb, stdout, stderr)
	if status != 0 {
		return nil, status
	}
	if invalid {
		fmt.Fprintf(stderr, "specarch %s: the input has errors, so nothing was produced\n", verb)
		return nil, 1
	}
	return specs, 0
}

// readSpecs reads and validates every specification under paths, and keeps
// an invalid one too, with its errors printed, for the commands that work
// on what can be read (ADR-065). invalid says whether one had errors.
func readSpecs(paths []string, verb string, stdout, stderr io.Writer) (specs []loaded, invalid bool, status int) {
	return readSpecsSettling(paths, verb, stdout, stderr, nil)
}

// readSpecsSettling is readSpecs for a command that settles some errors
// itself: an error settles says yes to is neither printed nor counted.
func readSpecsSettling(paths []string, verb string, stdout, stderr io.Writer, settles func(validate.Diagnostic) bool) (specs []loaded, invalid bool, status int) {
	specs, _, invalid, status = readInputs(paths, verb, stdout, stderr, settles)
	return specs, invalid, status
}

// checkedEstate is an estate given to a command, with what its check found.
type checkedEstate struct {
	estate *validate.Estate
	diags  []validate.Diagnostic
}

// readInputs is readSpecsSettling that also returns the estates given,
// checked; an estate's errors are printed and count as the input's, since
// no document of a module holds them.
func readInputs(paths []string, verb string, stdout, stderr io.Writer, settles func(validate.Diagnostic) bool) (specs []loaded, estates []checkedEstate, invalid bool, status int) {
	inputs, ioError := collect(paths, stderr)
	if ioError {
		return nil, nil, false, 2
	}
	var all []*spec.Spec
	byFolder := map[string]*spec.Spec{}
	for _, in := range inputs {
		if in.estate != nil {
			continue
		}
		if in.root == "" {
			name := in.implementation
			if name == "" {
				name = in.other
			}
			fmt.Fprintf(stderr, "specarch %s: %s is not a specification; name the folder that holds %s\n", verb, name, spec.RootFile)
			return nil, nil, false, 2
		}
		s := spec.Load(in.root)
		all = append(all, s)
		byFolder[filepath.Clean(in.root)] = s
	}
	for _, in := range inputs {
		if in.estate == nil {
			continue
		}
		ce := checkedEstate{estate: in.estate, diags: validate.CheckEstate(in.estate, byFolder)}
		for _, d := range ce.diags {
			printDiagnostic(stdout, stderr, d)
			invalid = invalid || d.Severity == validate.Error
		}
		estates = append(estates, ce)
	}
	given := validate.NewGiven(all)
	for _, s := range all {
		diags, covered := validate.CheckSpecCovered(s, given)
		for _, d := range diags {
			if d.Severity == validate.Error && (settles == nil || !settles(d)) {
				printDiagnostic(stdout, stderr, d)
				invalid = true
			}
		}
		l := loaded{spec: s, diags: diags, covered: covered, unresolved: validate.References(s, given), chains: validate.Chains(s, given), grants: validate.ReferencedGrants(s, given), given: given}
		for _, impl := range s.Implementations {
			doc := source.Parse(impl.Data)
			if doc.Root == nil {
				continue
			}
			l.impls = append(l.impls, generate.Implementation{Node: doc.Root, Path: impl.Path, Idioms: idiomUses(impl.Path, doc.Root, s)})
		}
		specs = append(specs, l)
	}
	if len(specs) == 0 {
		fmt.Fprintf(stderr, "specarch %s: no specification given; name a folder that holds %s\n", verb, spec.RootFile)
		return nil, nil, false, 2
	}
	return specs, estates, invalid, 0
}

// namesOutput says whether an implementation file of the specification
// names an output folder for the target under targets.
func namesOutput(l loaded, target string) bool {
	for _, i := range l.impls {
		if source.Str(source.Child(source.Child(source.Child(i.Node, "targets"), target), "output")) != "" {
			return true
		}
	}
	return false
}

// noOutputFolder is the warning for a specification that names no output
// folder for the target (ADR-073), at the targets of the first
// implementation file that has them, or at that file, or at the root file
// when there is none, placed and given its id as validate's are.
func noOutputFolder(l loaded, target, kind string) validate.Diagnostic {
	d := validate.Diagnostic{File: l.spec.RootFile, Line: 1, Severity: validate.Warning, Path: "/", Rule: validate.RuleOutputFolder,
		Message: fmt.Sprintf("no implementation file names an output folder for %s under targets, so this specification has no %s %s; name one, or give --out", target, target, kind)}
	if len(l.impls) > 0 {
		d.File = l.impls[0].Path
	}
	for _, i := range l.impls {
		if k := source.Key(i.Node, "targets"); k != nil {
			d.File, d.Line, d.Path = i.Path, k.Line, "/targets"
			break
		}
	}
	ds := []validate.Diagnostic{d}
	validate.SpecPlacer(l.spec).Place(ds)
	return ds[0]
}

// noHandover is the warning for a specification that has no handover, so
// that it has no handover document (ADR-129): at the environments of the
// root file, or at the root file, placed and given its id as validate's are.
func noHandover(l loaded) validate.Diagnostic {
	d := validate.Diagnostic{File: l.spec.RootFile, Line: 1, Severity: validate.Warning, Path: "/", Rule: validate.RuleHandover,
		Message: "the specification has no handover, so it has no handover document; add runBy: customer to the environment the customer runs, and a handover saying what they receive"}
	if k := source.Key(l.spec.Root, "environments"); k != nil {
		d.Line, d.Path = k.Line, "/environments"
		if f := l.spec.Files[k]; f != "" {
			d.File = f
		}
	}
	ds := []validate.Diagnostic{d}
	validate.SpecPlacer(l.spec).Place(ds)
	return ds[0]
}

// outputFolder is --out, or the folder the implementation files name for
// the target under targets; they must agree. document and generate pass
// over a specification that names none before it gets here (ADR-073,
// ADR-086); generate still stops with exit 2 at a plug-in whose
// implementation files name none while another plug-in's do.
func outputFolder(l loaded, target, out string, stderr io.Writer) (string, int) {
	if out != "" {
		return filepath.Clean(out), 0
	}
	folder := ""
	for _, i := range l.impls {
		o := source.Str(source.Child(source.Child(source.Child(i.Node, "targets"), target), "output"))
		if o == "" {
			continue
		}
		f := filepath.Clean(filepath.Join(filepath.Dir(i.Path), filepath.FromSlash(o)))
		if folder != "" && f != folder {
			fmt.Fprintf(stderr, "specarch: the implementation files of %s name different output folders for %s (%s and %s); give --out\n", l.spec.Dir, target, folder, f)
			return "", 2
		}
		folder = f
	}
	if folder == "" {
		fmt.Fprintf(stderr, "specarch: no output folder for %s; give --out, or an implementation file whose targets name %s and its output\n", l.spec.Dir, target)
		return "", 2
	}
	return folder, 0
}

// writePlan writes every planned file that differs from the disk, or on a
// dry run lists it.
func writePlan(verb string, plan []planned, w *disk.Writer, stderr io.Writer) int {
	written := 0
	for _, p := range plan {
		if old, err := os.ReadFile(p.path); err == nil && bytes.Equal(old, []byte(p.content)) {
			continue
		}
		if err := w.WriteFile(p.path, []byte(p.content), 0o644); err != nil {
			fmt.Fprintf(stderr, "specarch: cannot write %s: %v\n", p.path, err)
			return 2
		}
		written++
	}
	if w.Dry() {
		fmt.Fprintf(stderr, "specarch %s: %s to write, %s already current; nothing written (--dry-run)\n", verb, plural(written, "file"), plural(len(plan)-written, "file"))
		return 0
	}
	fmt.Fprintf(stderr, "specarch %s: %s written, %s already current\n", verb, plural(written, "file"), plural(len(plan)-written, "file"))
	return 0
}

// checkPlan compares the plan with the disk, writing nothing.
func checkPlan(verb string, plan []planned, stdout, stderr io.Writer) int {
	differs, matched := 0, 0
	for _, p := range plan {
		old, err := os.ReadFile(p.path)
		switch {
		case os.IsNotExist(err):
			fmt.Fprintf(stdout, "%s: missing; run specarch %s without --check\n", p.path, verb)
			differs++
		case err != nil:
			fmt.Fprintf(stderr, "specarch: cannot read %s: %v\n", p.path, err)
			return 2
		case !bytes.Equal(old, []byte(p.content)):
			if verb == "generate" {
				if compareGenerated(p, old, stdout) {
					matched++ // built by hand, and it matches
					continue
				}
			} else {
				fmt.Fprintf(stdout, "%s: differs from what %s writes; run specarch %s without --check\n", p.path, verb, verb)
			}
			differs++
		}
	}
	handBuilt := ""
	if matched > 0 {
		handBuilt = fmt.Sprintf(", and %d built by hand match", matched)
	}
	fmt.Fprintf(stderr, "specarch %s --check: %s checked, %s differ%s\n", verb, plural(len(plan), "file"), plural(differs, "file"), handBuilt)
	if differs > 0 {
		return 1
	}
	return 0
}

func relSlash(from, to string) string {
	absFrom, err1 := filepath.Abs(from)
	absTo, err2 := filepath.Abs(to)
	if err1 != nil || err2 != nil {
		return filepath.ToSlash(to)
	}
	rel, err := filepath.Rel(absFrom, absTo)
	if err != nil {
		return filepath.ToSlash(to)
	}
	return filepath.ToSlash(rel)
}

// parseTargetArgs reads: <target> [--out <folder>] [--check] <path>...
// With known given, the target must be one of them. flags names the verb's
// other boolean options; set says which were given.
func parseTargetArgs(verb string, known, flags []string, args []string) (target, out string, check bool, paths []string, set map[string]bool, msg string) {
	set = map[string]bool{}
	if len(args) == 0 {
		return "", "", false, nil, set, fmt.Sprintf("specarch %s needs a target and at least one folder", verb)
	}
	target = args[0]
	if strings.HasPrefix(target, "-") && len(target) > 1 && target != "--" {
		return "", "", false, nil, set, fmt.Sprintf("specarch %s takes its target first, before the option %s: specarch %s <target> [options] <folder>...", verb, target, verb)
	}
	if known != nil {
		found := false
		for _, t := range known {
			if t == target {
				found = true
			}
		}
		if !found {
			return "", "", false, nil, set, fmt.Sprintf("specarch %s has no target %q; the targets are %s", verb, target, strings.Join(known, ", "))
		}
	}
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--":
			paths = append(paths, rest[i+1:]...)
			i = len(rest)
		case a == "--check":
			check = true
		case a == "--out":
			if i+1 >= len(rest) {
				return "", "", false, nil, set, "--out needs a folder"
			}
			out = rest[i+1]
			i++
		case strings.HasPrefix(a, "--out="):
			out = strings.TrimPrefix(a, "--out=")
		case strings.HasPrefix(a, "--") && contains(flags, a[2:]):
			set[a[2:]] = true
		case strings.HasPrefix(a, "-") && len(a) > 1:
			options := []string{"--out", "--check"}
			for _, f := range flags {
				options = append(options, "--"+f)
			}
			return "", "", false, nil, set, fmt.Sprintf("specarch %s has no option %s; its options are %s and %s", verb, a, strings.Join(options[:len(options)-1], ", "), options[len(options)-1])
		default:
			paths = append(paths, a)
		}
	}
	if len(paths) == 0 {
		return "", "", false, nil, set, fmt.Sprintf("specarch %s needs at least one folder", verb)
	}
	if check && set["dry-run"] {
		return "", "", false, nil, set, fmt.Sprintf("specarch %s takes --check or --dry-run, not both: --check compares the files on disk and exits 1 when one differs, --dry-run lists what it would write", verb)
	}
	return target, out, check, paths, set, ""
}

// firstPositional is the first argument that is neither an option nor
// the folder of --out: the target a reader meant, wherever the options
// stand.
func firstPositional(args []string) string {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--":
			return ""
		case a == "--out":
			i++
		case strings.HasPrefix(a, "-") && len(a) > 1:
		default:
			return a
		}
	}
	return ""
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// idiomUses resolves the idioms an implementation file uses, for the
// documents.
func idiomUses(path string, root *yaml.Node, s *spec.Spec) []generate.IdiomUse {
	var out []generate.IdiomUse
	for _, u := range validate.IdiomUses(path, root, s) {
		out = append(out, generate.IdiomUse{Name: u.Name, Version: u.Version, As: u.As, From: u.From, Why: u.Why, Parts: u.Parts})
	}
	return out
}

// estateMarkdownOnly is the warning, at the estate file, that its module
// map is written as Markdown only when --format names docx or pdf
// (ADR-249): an estate has no front matter for a book.
func estateMarkdownOnly(ce checkedEstate, path string, given []string) (validate.Diagnostic, bool) {
	var others []string
	for _, f := range given {
		if f != "md" {
			others = append(others, f)
		}
	}
	if len(others) == 0 {
		return validate.Diagnostic{}, false
	}
	d := validate.Diagnostic{File: ce.estate.Path, Line: 1, Column: 1, Severity: validate.Warning, Path: "/", Rule: validate.RuleDocumentFormat,
		Message: fmt.Sprintf("the estate's module map is written as Markdown only, %s, not as %s: an estate has no implementation file, approval or release record to give a book its front matter, and its rows link to each module's specarch.yaml; each module's techspec is written in the formats asked",
			filepath.ToSlash(path), strings.Join(others, " or "))}
	ds := []validate.Diagnostic{d}
	(&validate.Placer{Dir: filepath.Dir(ce.estate.Path)}).Place(ds)
	return ds[0], true
}

// estatePlan is the module map of an estate, written to --out or to the
// folder docs beside the estate file, since an estate has no
// implementation file to name one (ADR-113).
func estatePlan(ce checkedEstate, specs []loaded, out string) (p planned, over validate.Diagnostic, ok bool) {
	folder := filepath.Join(filepath.Dir(ce.estate.Path), "docs")
	if out != "" {
		folder = filepath.Clean(out)
	}
	byFolder := map[string]*spec.Spec{}
	for _, l := range specs {
		byFolder[filepath.Clean(l.spec.Dir)] = l.spec
	}
	var modules []generate.EstateModule
	for _, m := range ce.estate.Modules {
		em := generate.EstateModule{Key: m.Key, Version: m.Version, Location: m.LocationText(), About: m.Description()}
		if s := byFolder[m.Location]; s != nil && m.Location != "" {
			em.RelRoot = relSlash(folder, s.RootFile)
			em.Root = s.Root
		}
		modules = append(modules, em)
	}
	var marks []generate.Mark
	for _, d := range ce.diags {
		marks = append(marks, generate.Mark{Severity: string(d.Severity), File: relSlash(folder, d.File), Line: d.Line, Column: d.Column, Rule: string(d.Rule), Message: d.Message, ID: d.ID, Pointer: d.Path})
	}
	text := generate.Estate(ce.estate.Root, relSlash(folder, ce.estate.Path), modules, marks)
	if over, ok = estateBudget(ce.estate, modules); ok {
		marks = append(marks, generate.Mark{Severity: string(over.Severity), File: relSlash(folder, over.File), Line: over.Line, Column: over.Column, Rule: string(over.Rule), Message: over.Message, ID: over.ID, Pointer: over.Path})
		text = generate.Estate(ce.estate.Root, relSlash(folder, ce.estate.Path), modules, marks)
	}
	return planned{path: filepath.Join(folder, generate.EstateName), content: text}, over, ok
}

// budgetDiags are the warnings for the drawings of the specification's
// documents that go over the complexity budget of the diagram style
// (docs/diagram-style.md, point 6), one per element whose drawings go
// over: at the element in the file that defines it, or in the
// implementation file for a drawing of an implementation's element,
// placed and given its id as validate's are. The validator makes none:
// the drawings are what the documents draw.
func budgetDiags(s *spec.Spec, impls []generate.Implementation, chains []validate.Chain, covered []validate.Diagnostic) []validate.Diagnostic {
	if s.Root == nil {
		return nil
	}
	st := &generate.State{Missing: map[string][]string{}}
	for _, d := range covered {
		if d.Rule == validate.RuleSchema && strings.HasSuffix(d.Message, " is missing; add it here") {
			st.Missing[d.Path] = append(st.Missing[d.Path], strings.TrimSuffix(d.Message, " is missing; add it here"))
		}
	}
	for _, c := range chains {
		ch := generate.Chain{Operation: c.Operation}
		for _, h := range c.Hops {
			ch.Hops = append(ch.Hops, generate.Hop(h))
		}
		st.Chains = append(st.Chains, ch)
	}
	for _, r := range s.Records {
		if doc := source.Parse(r.Data); doc.Root != nil {
			st.Records = append(st.Records, doc.Root)
		}
	}
	nodes := map[string]*yaml.Node{}
	for _, i := range impls {
		nodes[i.Path] = i.Node
	}
	var ds []validate.Diagnostic
	for _, o := range generate.DiagramBudget(s.Root, impls, st) {
		d := validate.Diagnostic{File: s.RootFile, Line: 1, Severity: validate.Warning, Path: o.Pointer, Rule: validate.RuleDiagramBudget, Message: o.Message}
		root := s.Root
		if o.Implementation != "" {
			d.File, root = o.Implementation, nodes[o.Implementation]
		}
		if start, value, _ := validate.Locate(root, validate.Tokens(o.Pointer)); start != nil {
			d.Line = start.Line
			if o.Implementation == "" {
				file := s.Files[value]
				if file == "" {
					file = s.Files[start]
				}
				if file != "" {
					d.File = file
				}
			}
		}
		if d.Line < 1 {
			d.Line = 1
		}
		ds = append(ds, d)
	}
	validate.SpecPlacer(s).Place(ds)
	return ds
}

// estateBudget is the warning for an estate whose map of references
// between modules goes over the complexity budget, at the estate's
// modules, placed as the estate's own problems are; ok is false when the
// map is within it or not drawn. It counts the map that generate.Estate
// draws, not the written document, so the count holds in every language.
func estateBudget(e *validate.Estate, modules []generate.EstateModule) (d validate.Diagnostic, ok bool) {
	text := generate.EstateMap(modules)
	if text == "" {
		return d, false
	}
	over := generate.Over(text, false)
	if over == "" {
		return d, false
	}
	d = validate.Diagnostic{File: e.Path, Line: 1, Severity: validate.Warning, Path: "/", Rule: validate.RuleDiagramBudget,
		Message: fmt.Sprintf("the map of references between modules has %s%s", over, generate.BudgetAdvice)}
	if k := source.Key(e.Root, "modules"); k != nil {
		d.Line, d.Path = k.Line, "/modules"
	}
	ds := []validate.Diagnostic{d}
	(&validate.Placer{Dir: filepath.Dir(e.Path)}).Place(ds)
	return ds[0], true
}
