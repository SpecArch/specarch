package generate

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/docx"
	"github.com/SpecArch/specarch/internal/mdbook"
	"github.com/SpecArch/specarch/internal/pdf"
	"github.com/SpecArch/specarch/internal/semver"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

// The books target (ADR-248) and the docx and pdf form of every Markdown
// document (ADR-249): each a book made from the Markdown the document
// targets write for the same specification, state, audience and language,
// with front matter of its own, written by internal/pdf or internal/docx
// from the one model internal/mdbook reads.

// bookDef is one book: the base name of its file, its title, and the
// documents it is made of, in order, with what each is called in the
// front matter.
type bookDef struct {
	name     string
	title    string
	targets  []string
	contains []string
	// elsewhere are the documents that a reader can look for in this book
	// and that stand in another book (ADR-278).
	elsewhere []string
	// data says whether the specification holds data for one chapter of
	// the book at least; nil for a book that is always written. reason is
	// why the book is not written without such data, with the first key
	// to fill, in English: tr gives it in the active language.
	data   func(root *yaml.Node, impls []Implementation, state *State) bool
	reason string
	// absent are the reasons why a document of the book is not in it, and
	// parts the rows of the table of the parts in other books; bookPlan
	// fills both for one specification.
	absent []string
	parts  []bookPart
}

// bookPart is a document that stands in another book: what it is called,
// the book, and why that book is not written, "" when it is written.
type bookPart struct {
	title, book, reason string
}

// The reasons a book is not written, each with the first key to fill.
const (
	noInstallationData = "the specification has no deployment stage and no commissioning stage, no implementation file has a deployment, and no release is recorded beside the specification; write the first environment under environments"
	noOperationsData   = "the specification has no monitors, jobs, processes, channels or dependencies, no backup and no restore, and no implementation file has a deployment; write the first monitor under monitors"
	noManualData       = "the specification has no role that a person holds, and no menus, flows, pages or commands; write the first page under pages, or the first command under commands"
	noRecordsData      = "no record stands beside the specification, the specification has no question, no element has an origin and no source lists its clauses; specarch log writes the first record"
	// noHandoverPart is why a book does not hold the handover document.
	noHandoverPart = "The handover document is not in this book: the specification has no handover. Add runBy: customer to the environment that the customer runs, and a handover that says what the customer receives."
)

// bookDefs are the books of the books target, in the order of the life
// cycle (ADR-248, ADR-278). The first four are always written. Each of the
// others is written when the specification holds data for it.
func bookDefs() []bookDef {
	defs := []bookDef{
		{name: "business-requirements", title: tr("business requirements document"), targets: []string{"brd"}},
		{name: "requirements-specification", title: tr("requirements specification"), targets: []string{"requirements", "traceability"}},
		{name: "technical-specification", title: tr("technical specification"), targets: []string{"techspec"}, elsewhere: []string{"deployment", "operations"}},
		{name: "test-document", title: tr("test document"), targets: []string{"testplan", "testruns", "traceability"}},
		{name: "installation-and-release", title: tr("installation and release"), targets: []string{"deployment", "commissioning", "handover", "releases"}, reason: noInstallationData,
			data: func(root *yaml.Node, impls []Implementation, state *State) bool {
				return stated(root, spec.SectionsOf("deployment")...) || stated(root, spec.SectionsOf("commissioning")...) || hasDeployment(impls) || len(recordsOf(state, "release")) > 0
			}},
		{name: "operations-guide", title: tr("operations guide"), targets: []string{"operations"}, reason: noOperationsData,
			data: func(root *yaml.Node, impls []Implementation, state *State) bool {
				return stated(root, spec.SectionsOf("operation")...) || stated(root, "jobs", "processes", "channels", "dependencies") || hasDeployment(impls)
			}},
		{name: "user-manual", title: tr("user manual"), targets: []string{"manual"}, reason: noManualData,
			data: func(root *yaml.Node, impls []Implementation, state *State) bool {
				return len(peopleRoles(root)) > 0 || stated(root, "menus", "flows", "pages", "commands")
			}},
		{name: "project-records", title: tr("project records"), targets: []string{"progress", "changes", "communications", "timeline", "questions", "comparison"}, reason: noRecordsData,
			data: func(root *yaml.Node, impls []Implementation, state *State) bool {
				return len(state.Records) > 0 || stated(root, spec.QuestionsSection) || readFromDocuments(root)
			}},
	}
	return defs
}

// readFromDocuments says whether the specification was read from old
// documents, which the comparison document shows: an element has an
// origin, or a source lists its clauses.
func readFromDocuments(root *yaml.Node) bool {
	for _, p := range pairs(root, "sources") {
		if len(items(p.Value, "clauses")) > 0 {
			return true
		}
	}
	for _, e := range namedElements(root) {
		if str(e.node, "origin") != "" {
			return true
		}
	}
	return false
}

// stated says whether the specification states one of the sections: the
// key is there, and it is not an empty mapping, an empty list or null.
func stated(root *yaml.Node, keys ...string) bool {
	for _, k := range keys {
		n := source.Deref(get(root, k))
		if n == nil || n.Kind == yaml.ScalarNode && n.Tag == "!!null" {
			continue
		}
		if (n.Kind == yaml.MappingNode || n.Kind == yaml.SequenceNode) && len(n.Content) == 0 {
			continue
		}
		return true
	}
	return false
}

// hasDeployment says whether an implementation file has a deployment.
func hasDeployment(impls []Implementation) bool {
	for _, i := range impls {
		if len(pairs(i.Node, "deployments")) > 0 {
			return true
		}
	}
	return false
}

// BookNames are the base names of the files the books target can write,
// in order; each is written as <name>.pdf or <name>.docx, and is a tab of
// the html target. A book that is not among the first four is written
// only for a specification that holds data for it.
func BookNames() []string {
	var out []string
	for _, def := range bookDefs() {
		out = append(out, def.name)
	}
	return out
}

// BookLeft is a book that is not written for a specification, with the
// reason and the first key to fill, in English.
type BookLeft struct {
	Name   string
	Reason string
}

// bookPlan gives the books that are written for a specification, each
// with the documents that it holds, and the books that are not written.
// only names the books to take, nil for each book; a name that is no book
// is passed over.
func bookPlan(only []string, root *yaml.Node, impls []Implementation, state *State) (written []bookDef, left []BookLeft) {
	defs := bookDefs()
	noData := map[string]string{}
	for _, def := range defs {
		if def.data != nil && !def.data(root, impls, state) {
			noData[def.name] = def.reason
		}
	}
	for _, def := range defs {
		if only != nil && !slices.Contains(only, def.name) {
			continue
		}
		if reason, ok := noData[def.name]; ok {
			left = append(left, BookLeft{Name: def.name, Reason: reason})
			continue
		}
		var targets []string
		for _, t := range def.targets {
			// A specification with no handover has no handover document
			// (ADR-129), in a book as alone.
			if t == "handover" && get(root, "handover") == nil {
				def.absent = append(def.absent, noHandoverPart)
				continue
			}
			targets = append(targets, t)
			def.contains = append(def.contains, documentTitle(t))
		}
		def.targets = targets
		for _, t := range def.elsewhere {
			for _, other := range defs {
				if other.name != def.name && slices.Contains(other.targets, t) {
					def.parts = append(def.parts, bookPart{title: documentTitle(t), book: other.name, reason: noData[other.name]})
					break
				}
			}
		}
		written = append(written, def)
	}
	return written, left
}

// File is one file a target writes.
type File struct {
	Name string
	Data []byte
}

// Books writes the books of the books target in format, pdf or docx: each
// book, or the books that only names. It also gives the books that it did
// not write, because the specification holds no data for them.
func Books(format string, only []string, root *yaml.Node, relRoot string, impls []Implementation, state *State) ([]File, []BookLeft, error) {
	if state == nil {
		state = &State{}
	}
	info := get(root, "info")
	written, left := bookPlan(only, root, impls, state)
	var out []File
	for _, def := range written {
		var parts []mdbook.Part
		for _, t := range def.targets {
			text, _ := Document(t, root, relRoot, impls, state)
			parts = append(parts, mdbook.Part{Name: t, Markdown: text})
		}
		title := fmt.Sprintf("%s: %s", str(info, "title"), def.title)
		data, err := writeBook(format, root, relRoot, state, title, def, parts)
		if err != nil {
			return nil, nil, fmt.Errorf("%s.%s: %v", def.name, format, err)
		}
		out = append(out, File{Name: def.name + "." + format, Data: data})
	}
	return out, left, nil
}

// DocumentBook writes the Markdown document of target as a book of its own
// in format, pdf or docx: the front matter, the table of contents, the
// document and its problems and gaps, the same text the Markdown holds.
func DocumentBook(target, format string, root *yaml.Node, relRoot string, impls []Implementation, state *State) (File, error) {
	if state == nil {
		state = &State{}
	}
	text, _ := Document(target, root, relRoot, impls, state)
	title := firstHeading(text)
	if title == "" {
		title = target
	}
	what := strings.TrimPrefix(title, str(get(root, "info"), "title")+": ")
	def := bookDef{name: target, title: what, targets: []string{target}, contains: []string{what}}
	name := target + "." + format
	data, err := writeBook(format, root, relRoot, state, title, def, []mdbook.Part{{Name: target, Markdown: text}})
	if err != nil {
		return File{}, fmt.Errorf("%s: %v", name, err)
	}
	return File{Name: name, Data: data}, nil
}

// firstHeading is the text of the first heading of a Markdown document.
func firstHeading(text string) string {
	for _, b := range mdbook.Parse(text) {
		if b.Kind == mdbook.HeadingBlock {
			return mdbook.PlainText(b.Text)
		}
	}
	return ""
}

// writeBook writes one book in format with the writer of that format.
func writeBook(format string, root *yaml.Node, relRoot string, state *State, title string, def bookDef, parts []mdbook.Part) ([]byte, error) {
	header := fmt.Sprintf(tr("%s, version %s"), title, str(get(root, "info"), "version"))
	front := frontMatter(root, relRoot, state, title, def, format)
	ids := elementIDs(root)
	intro := tr("%d problems and gaps are marked in this book, each at its entry; each number links to the mark, and the mark's label links back here.")
	switch format {
	case "pdf":
		return pdf.Write(pdf.Options{
			Title: title, Header: header, Lang: activeLanguage(), FrontMatter: front, Parts: parts, IDs: ids, Slug: slug, IsMark: isMark,
			Texts: pdf.Texts{
				Contents:      tr("Contents"),
				FrontMatter:   tr("Front matter"),
				Problems:      tr("Problems and gaps"),
				ProblemsIntro: intro,
				NoProblems:    tr("No problem or gap is marked in this book."),
				OnPage:        tr("page %d"),
				PageOf:        tr("Page %d of %d"),
				Mermaid:       tr("Mermaid diagram, printed as its source, since it could not be drawn: %s."),
				Figures: pdf.Figures{
					Flowchart: tr("Flowchart of %s."),
					State:     tr("State diagram of %s."),
					Entity:    tr("Entity diagram of %s."),
					Sequence:  tr("Sequence diagram between %s."),
					Legend:    tr("Legend: %s."),
				},
			},
		})
	case "docx":
		return docx.Write(docx.Options{
			Title: title, Header: header, Lang: activeLanguage(), FrontMatter: front, Parts: parts, IDs: ids, Slug: slug, IsMark: isMark,
			Texts: docx.Texts{
				Contents:      tr("Contents"),
				FrontMatter:   tr("Front matter"),
				Problems:      tr("Problems and gaps"),
				ProblemsIntro: intro,
				NoProblems:    tr("No problem or gap is marked in this book."),
				PageOf:        tr("Page %d of %d"),
				Mermaid:       tr("Mermaid diagram, printed as its source: a Word document does not draw it; the pdf of this document draws it, and the html document draws the entity diagram and the workflows."),
			},
		})
	}
	return nil, fmt.Errorf("no writer for the format %s; the formats of a book are pdf and docx", format)
}

// markLeads are the bold leads of the paragraphs that mark a problem or a
// gap, as the documents write them in the active language, cut before
// the first value.
func markLeads() []string {
	var out []string
	for _, f := range []string{
		"**Problem%s:** %s: %s: %s [%s]",
		"**Open question %s%s:** %s %s",
		"**Open change request %s%s%s:** %s %s",
		"**Draft:** %s concerns this document (%s); see the open questions document, or run specarch gaps.",
		"**Gap:** %s",
		StakeholdersBanner,
	} {
		lead := strings.TrimPrefix(tr(f), "**")
		if i := strings.IndexAny(lead, "%*"); i >= 0 {
			lead = lead[:i]
		}
		out = append(out, strings.TrimRight(lead, " :"))
	}
	return out
}

// questionLead is what the mark of an open question starts with, in the
// active language.
func questionLead() string {
	lead, _, _ := strings.Cut(strings.TrimPrefix(openQuestion(), "**"), "%")
	return strings.TrimSpace(lead)
}

// isMark says whether a paragraph whose bold lead is lead marks a problem
// or a gap. A Problem paragraph ends with its id in brackets, which tells
// it from the Problems notice that starts a document with the same word
// in some languages.
func isMark(lead, text string) bool {
	leads := markLeads()
	for i, l := range leads {
		if !strings.HasPrefix(lead, l) {
			continue
		}
		if i == 0 && !strings.HasSuffix(strings.TrimSpace(text), "]") {
			return false
		}
		return true
	}
	return false
}

// elementIDs are the keys of the specification's named sections that hold
// a digit or a hyphen, so that an ordinary word is never one; such a key
// in a book links to the heading or table row that describes it.
func elementIDs(root *yaml.Node) map[string]bool {
	out := map[string]bool{}
	for key := range spec.Sections {
		for _, p := range pairs(root, key) {
			k := p.Key.Value
			if strings.IndexFunc(k, func(r rune) bool { return unicode.IsDigit(r) || r == '-' }) >= 0 {
				out[k] = true
			}
		}
	}
	return out
}

// frontMatter is the Markdown of a book's front matter: what the book is,
// the specification's version, date and status, its owners, what it was
// made from, and the change history from the release records.
func frontMatter(root *yaml.Node, relRoot string, state *State, title string, def bookDef, format string) string {
	d := &doc{}
	info := get(root, "info")
	version := str(info, "version")
	d.line("# %s", title)
	d.blank()
	date, dated := bookDate(version, state)
	status := state.Approval
	if status == "" {
		status = tr("not approved")
	}
	if ids := holding(questionsOf(root), bookReads(def)); len(ids) > 0 {
		status += "; " + fmt.Sprintf(tr("a draft: %s concern it (%s)"), countText(len(ids), tr("open question"), tr("open questions")), strings.Join(ids, ", "))
	}
	d.line(tr("| Item | Value |"))
	d.line("|---|---|")
	d.line(tr("| Document | %s |"), cell(def.title))
	d.line(tr("| Specification | %s |"), cell(str(info, "title")))
	d.line(tr("| Version | %s |"), cell(version))
	d.line(tr("| Date | %s |"), cell(date))
	d.line(tr("| Status | %s |"), cell(status))
	if owners := strs(info, "owners"); len(owners) > 0 {
		d.line(tr("| Owners | %s |"), cell(strings.Join(owners, ", ")))
	}
	d.line(tr("| Made from | %s, meta-model %s |"), cell(relRoot), cell(str(root, "specarch")))
	d.line(tr("| Contains | %s |"), cell(strings.Join(def.contains, "; ")))
	d.blank()
	if !dated {
		d.para(fmt.Sprintf(tr("**Gap:** version %s is not dated: it is not approved, and no release record of it gives a date. Approve it with specarch approve, or record its release under records/releases/ with its date, and the book takes that date."), version))
	}
	if format == "pdf" {
		d.para(tr("*Set in the Go fonts, copyright 2016 Bigelow & Holmes Inc., under the BSD 3-Clause licence of the Go project, embedded as subsets.*"))
	}
	for _, why := range def.absent {
		d.para(tr(why))
	}
	if len(def.parts) > 0 {
		d.heading(2, tr("Parts in other books"))
		d.para(tr("A reader who looks for one of these parts in this book finds it in the book that its row names."))
		d.line(tr("| Part | Book |"))
		d.line("|---|---|")
		for _, p := range def.parts {
			book := p.book
			if p.reason != "" {
				book = fmt.Sprintf(tr("%s, which is not written: %s"), p.book, tr(p.reason))
			}
			d.line("| %s | %s |", cell(p.title), cell(book))
		}
		d.blank()
	}
	d.heading(2, tr("Change history"))
	releases := recordsOf(state, "release")
	sort.SliceStable(releases, func(i, j int) bool {
		a, _ := semver.Parse(str(releases[i], "version"))
		b, _ := semver.Parse(str(releases[j], "version"))
		return semver.Compare(a, b) > 0
	})
	if len(releases) == 0 {
		d.para(fmt.Sprintf(tr("No release is recorded beside the specification, so version %s is the only version this book knows. A release record under records/releases/ adds a row here."), version))
		return d.String()
	}
	d.para(tr("The releases recorded beside the specification, newest first, with the change requests and defects each includes."))
	d.line(tr("| Release | Specification version | Status | Date | Includes |"))
	d.line("|---|---|---|---|---|")
	for _, r := range releases {
		d.line("| %s | %s | %s | %s | %s |", cell(str(r, "version")), cell(str(r, "specificationVersion")), cell(str(r, "status")), cell(str(r, "date")), cell(strings.Join(strs(r, "includes"), ", ")))
	}
	d.blank()
	return d.String()
}

// bookDate is the date of a version: the approval's when it is approved,
// else the date of a release record of that version.
func bookDate(version string, state *State) (string, bool) {
	if state.Approved && state.ApprovedOn != "" {
		return state.ApprovedOn, true
	}
	for _, r := range recordsOf(state, "release") {
		v := str(r, "specificationVersion")
		if v == "" {
			v = str(r, "version")
		}
		if v == version && str(r, "date") != "" {
			return str(r, "date"), true
		}
	}
	return tr("not dated"), false
}

// bookReads are the sections the documents of a book read.
func bookReads(def bookDef) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range def.targets {
		for _, s := range documentReads[t] {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// documentTitle is what a document target is called in a book's front
// matter.
func documentTitle(target string) string {
	switch target {
	case "brd":
		return tr("business requirements document")
	case "requirements":
		return tr("requirements specification")
	case "traceability":
		return tr("traceability matrix")
	case "techspec":
		return tr("technical specification")
	case "deployment":
		return tr("deployment guide")
	case "operations":
		return tr("operations guide")
	case "testplan":
		return tr("test plan")
	case "testruns":
		return tr("test runs and failure trend")
	case "commissioning":
		return tr("commissioning procedure")
	case "handover":
		return tr("handover document")
	case "releases":
		return tr("release notes")
	case "manual":
		return tr("user manual")
	case "progress":
		return tr("progress report")
	case "changes":
		return tr("change and defect register")
	case "communications":
		return tr("communication history")
	case "timeline":
		return tr("timeline")
	case "questions":
		return tr("open questions")
	case "comparison":
		return tr("comparison with the old documents")
	}
	return target
}
