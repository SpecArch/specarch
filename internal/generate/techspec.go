package generate

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/validate"
	"github.com/SpecArch/specarch/internal/wirename"
)

// CompanionName is the hand-written explanation beside a specification's
// root file, whose marked regions the techspec target rewrites.
const CompanionName = "specarch.md"

// Implementation is one implementation file of the specification, parsed.
// Rel is its path as seen from the output folder; Path as given.
type Implementation struct {
	Node   *yaml.Node
	Rel    string
	Path   string
	Idioms []IdiomUse // the idioms the file uses, as the validator resolves them
}

// IdiomUse is one idiom as an implementation file uses it: shipped,
// overridden (with the parts the project replaces and the version it
// copied), the project's own, or excluded, with the reason.
type IdiomUse struct {
	Name, Version, As, From, Why string
	Parts                        []string
}

// Techspec writes the technical specification of one specification: its
// merged document and its implementation files. relRoot is the root file's
// path as seen from the output folder; it goes into the header.
func Techspec(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("techspec", root, relRoot, impls, state)
	info := get(root, "info")
	d.line(tr("# %s: technical specification"), str(info, "title"))
	d.blank()
	d.para(fmt.Sprintf(tr("Version %s of the specification: %s. The chapters follow arc42, and a chapter with nothing in the specification is left out."), str(info, "version"), contents(root)))
	d.draftNotice("techspec")

	introduction(d, root)
	constraints(d, root)
	context(d, root)
	buildingBlocks(d, root, impls)
	runtime(d, root, impls)
	deployment(d, root, impls)
	crossCutting(d, root, state)
	decisions(d, tr("9. Architecture decisions"), root)
	qualityTests(d, root)
	risks(d, root)
	glossary(d, root)
	requirements(d, root, impls)
	d.sourcesIndex(tr("Sources"))
	return d.String()
}

// doc is one document being written. sources is the specification's
// registry of sources; cited collects the ones its Notes name.
type doc struct {
	strings.Builder
	sources                 *yaml.Node
	decisions               *yaml.Node
	cited                   map[string]bool
	sections                int                   // the sections numbered so far, for documents numbered as they go
	questions               []question            // the open questions, for Open paragraphs and draft notices
	changes                 []openChange          // the open change requests, shown at the elements they name
	pointerOf               map[*yaml.Node]string // every mapping's pointer, to find the questions about it
	budget                  *budgetRecord         // the drawings, while DiagramBudget counts them
	marks                   []Mark                // the errors and warnings, for Problem paragraphs
	placing                 *placing              // where the marks stand, while the document is written twice
	withheld                *Withheld             // for a document for everyone, what it left out
	unconfirmedStakeholders bool                  // no stakeholdersComplete and no must question on the list, so every document carries the banner
	slugs                   map[string]int        // the headings written so far by anchor, to make the next one unique
	tables                  map[string]string     // the table of each entity in a namespace
	anchors                 map[string]string     // section/name -> the anchor of the heading that describes the element
}

// section starts the next numbered section of a document whose sections
// are numbered in the order they appear, so a section left out leaves no
// gap.
func (d *doc) section(title string) {
	d.sections++
	d.heading(2, fmt.Sprintf("%d. %s", d.sections, title))
}

// newDoc starts a document of a target with its generated-from header: the
// root file and each implementation file, with their versions, and the
// meta-model.
func newDoc(target string, root *yaml.Node, relRoot string, impls []Implementation, state *State) *doc {
	d := &doc{sources: get(root, "sources"), decisions: get(root, "decisions"), questions: questionsOf(root), pointerOf: pointers(root), tables: tableNames(root, impls), unconfirmedStakeholders: validate.StakeholdersUnconfirmed(root)}
	if state != nil {
		d.marks, d.placing, d.withheld = state.Marks, state.placing, state.Withheld
		d.budget = state.budget
		d.changes = openChangesOf(state)
	}
	// The elements of the implementation files are found by their file
	// too, so a problem in one is marked where the document shows it.
	for _, i := range impls {
		for n, ptr := range pointers(i.Node) {
			d.pointerOf[n] = implementationKey(i.Path, ptr)
		}
	}
	from := fmt.Sprintf("%s, version %s", relRoot, str(get(root, "info"), "version"))
	for _, i := range impls {
		from += fmt.Sprintf(", and %s, version %s", i.Rel, str(get(i.Node, "info"), "version"))
	}
	d.line("<!-- Generated by specarch document %s from %s; meta-model %s. Do not edit this file: change the YAML and generate again. -->", target, from, str(root, "specarch"))
	d.blank()
	return d
}

func (d *doc) line(format string, args ...any) { fmt.Fprintf(d, format+"\n", args...) }
func (d *doc) blank()                          { d.WriteString("\n") }

// StakeholdersBanner is the short banner every generated document and the
// overview carry while the stakeholder list is not confirmed complete
// (ADR-234): a role with an interest in the system may still be missing,
// and the reader should know before relying on what the document shows.
// It is held by the must question that holds the validator's warning,
// as validate.StakeholdersUnconfirmed says, so one gap gets one mark.
const StakeholdersBanner = "**Stakeholders unconfirmed:** nobody has confirmed that the stakeholder list is complete, so a role with an interest in the system may be missing from what this document shows; a stakeholder confirms it with stakeholdersComplete (by and date, and source when a declared source records it) in the specification."

// stakeholdersNotice writes the banner while the list is unconfirmed.
func (d *doc) stakeholdersNotice() {
	if d.unconfirmedStakeholders {
		d.para(tr(StakeholdersBanner))
	}
}

func (d *doc) para(s string) {
	if s = strings.TrimSpace(s); s != "" {
		d.WriteString(s + "\n\n")
	}
}

// heading writes a heading and returns its anchor, as GitHub makes it: a
// heading whose slug an earlier one has gets -1, -2 and so on after it.
func (d *doc) heading(level int, s string) string {
	d.line("%s %s", strings.Repeat("#", level), s)
	d.blank()
	if d.slugs == nil {
		d.slugs = map[string]int{}
	}
	anchor := slug(s)
	if n := d.slugs[anchor]; n > 0 {
		d.slugs[anchor] = n + 1
		anchor = fmt.Sprintf("%s-%d", anchor, n)
	} else {
		d.slugs[anchor] = 1
	}
	return anchor
}

// headed records the anchor of the heading that describes an element of a
// section, for links to it.
func (d *doc) headed(section, name, anchor string) {
	if d.anchors == nil {
		d.anchors = map[string]string{}
	}
	d.anchors[section+"/"+name] = anchor
}
func (d *doc) block(s string) {
	if s != "" {
		d.WriteString(s)
		d.blank()
	}
}

// contents counts what the design holds, for the summary line.
func contents(root *yaml.Node) string {
	var parts []string
	count := func(n int, one, many string) {
		switch {
		case n == 1:
			parts = append(parts, "1 "+one)
		case n > 1:
			parts = append(parts, fmt.Sprintf("%d %s", n, many))
		}
	}
	count(len(pairs(root, "requirements")), tr("requirement"), tr("requirements"))
	count(len(pairs(root, "entities")), tr("entity"), tr("entities"))
	count(len(pairs(root, "views")), tr("view"), tr("views"))
	count(len(pairs(root, "schemas")), tr("schema"), tr("schemas"))
	count(len(operations(root)), tr("HTTP operation"), tr("HTTP operations"))
	count(len(pairs(root, "commands")), tr("command"), tr("commands"))
	count(len(pairs(root, "channels")), tr("channel"), tr("channels"))
	count(len(pairs(root, "dependencies")), tr("dependency"), tr("dependencies"))
	count(len(pairs(root, "pages")), tr("page"), tr("pages"))
	count(len(pairs(root, "flows")), tr("flow"), tr("flows"))
	count(len(pairs(root, "workflows")), tr("workflow"), tr("workflows"))
	count(len(pairs(root, "algorithms")), tr("algorithm"), tr("algorithms"))
	count(len(pairs(root, "tests")), tr("test"), tr("tests"))
	count(len(pairs(root, "decisions")), tr("decision"), tr("decisions"))
	count(len(pairs(root, "environments")), tr("environment"), tr("environments"))
	count(len(pairs(root, "checks")), tr("commissioning check"), tr("commissioning checks"))
	if len(parts) == 0 {
		return tr("no objects yet")
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + tr(" and ") + parts[len(parts)-1]
}

func introduction(d *doc, root *yaml.Node) {
	info := get(root, "info")
	d.heading(2, tr("1. Introduction and goals"))
	d.para(str(info, "description"))
	if owners := strs(info, "owners"); len(owners) > 0 {
		d.para(tr("Owners: ") + strings.Join(owners, ", ") + ".")
	}
	// The intent opens the chapter, as section 1 of arc42 does: the
	// problem and goals, the boundary and the quality goals, before the
	// stakeholders; a part not stated is left out (ADR-244).
	intentParts(d, root, 3, false)
	d.principles(root)
	if sh := pairs(root, "stakeholders"); len(sh) > 0 {
		d.heading(3, tr("Stakeholders"))
		d.line(tr("| Stakeholder | Who they are | Concerns |"))
		d.line("|---|---|---|")
		for _, s := range sh {
			d.line("| %s | %s | %s |", s.Key.Value, cell(str(s.Value, "description")), cell(joinSentences(strs(s.Value, "concerns"))))
		}
		d.blank()
		d.explainRows(pairRows(root, "stakeholders"))
	}
}

// constraints is chapter 2: the constraints and assumptions of the
// requirements stage.
func constraints(d *doc, root *yaml.Node) {
	cons := pairs(root, "constraints")
	assume := pairs(root, "assumptions")
	if len(cons)+len(assume) == 0 {
		return
	}
	d.heading(2, tr("2. Constraints"))
	if len(cons) > 0 {
		d.line(tr("| Constraint | Kind | Statement |"))
		d.line("|---|---|---|")
		for _, c := range cons {
			d.line("| %s | %s | %s |", c.Key.Value, str(c.Value, "kind"), cell(str(c.Value, "statement")))
		}
		d.blank()
		d.explainRows(pairRows(root, "constraints"))
	}
	if len(assume) > 0 {
		d.heading(3, tr("Assumptions"))
		d.line(tr("| Assumption | Statement |"))
		d.line("|---|---|")
		for _, a := range assume {
			d.line("| %s | %s |", a.Key.Value, cell(str(a.Value, "statement")))
		}
		d.blank()
		d.explainRows(pairRows(root, "assumptions"))
	}
}

func context(d *doc, root *yaml.Node) {
	ops := operations(root)
	cmds := pairs(root, "commands")
	chans := pairs(root, "channels")
	deps := pairs(root, "dependencies")
	if len(ops)+len(cmds)+len(chans)+len(deps) == 0 {
		return
	}
	d.heading(2, tr("3. Context"))
	d.para(tr("The interfaces the system offers, as its clients see them."))
	if usesContextKeys(root) {
		// Drawn once a dependency has a kind or a protocol or a channel
		// names its carrier, so a specification without the keys renders
		// as before (ADR-134).
		d.para(tr("Who uses the system and what it reaches: a person per role, a system per calling service with the roles it holds, and the dependencies by kind with their protocol, each edge naming the operations and jobs that call it or the channel it carries."))
		d.diagram(root, "the context diagram", false, contextDiagram(root))
	}
	if str(source.Child(root, "info"), "wireNames") == wirename.SnakeCase {
		d.para(tr("Every property goes on the wire in snake_case (info.wireNames): a field this specification names dueOn is due_on in a body, a parameter's schema and a message. A parameter's own name is written as it is on the wire."))
	}
	if len(ops) > 0 {
		d.heading(3, tr("HTTP operations"))
		chains := false
		for _, o := range ops {
			chains = chains || get(o.node, "middlewares") != nil
		}
		if chains {
			// The middlewares each runs, once any operation names them
			// (ADR-131).
			d.line(tr("| Method and path | Operation | Summary | Permission | Middlewares, in order |"))
			d.line("|---|---|---|---|---|")
		} else {
			d.line(tr("| Method and path | Operation | Summary | Permission |"))
			d.line("|---|---|---|---|")
		}
		for _, o := range ops {
			if !chains {
				d.line("| %s %s | %s | %s | %s |", strings.ToUpper(o.method), cell(o.path), o.id, cell(str(o.node, "summary")), str(o.node, "permission"))
				continue
			}
			d.line("| %s %s | %s | %s | %s | %s |", strings.ToUpper(o.method), cell(o.path), o.id, cell(str(o.node, "summary")), str(o.node, "permission"), cell(chainText(o.node)))
		}
		d.blank()
	}
	if len(cmds) > 0 {
		d.heading(3, tr("Commands"))
		d.line(tr("| Command | Summary | Permission | Exit statuses |"))
		d.line("|---|---|---|---|")
		for _, c := range cmds {
			var codes []string
			for _, e := range pairs(c.Value, "exitCodes") {
				codes = append(codes, e.Key.Value+": "+e.Value.Value)
			}
			d.line("| %s | %s | %s | %s |", c.Key.Value, cell(str(c.Value, "summary")), str(c.Value, "permission"), cell(strings.Join(codes, "; ")))
		}
		d.blank()
	}
	if len(chans) > 0 {
		d.heading(3, tr("Channels"))
		d.line(tr("| Channel | Message | Summary |"))
		d.line("|---|---|---|")
		var rows []row
		for _, ch := range chans {
			rows = append(rows, row{ch.Key.Value, ch.Value})
			for _, m := range pairs(ch.Value, "messages") {
				d.line("| %s | %s | %s |", ch.Key.Value, m.Key.Value, cell(str(m.Value, "summary")))
				rows = append(rows, row{ch.Key.Value + "/" + m.Key.Value, m.Value})
			}
		}
		d.blank()
		d.explainRows(rows)
	}
	if len(deps) > 0 {
		d.heading(3, tr("Dependencies"))
		d.para(tr("External systems the operations call. A call that fails, or that does not answer within its time limit, is given up, and the operation answers as its failure response says."))
		d.line(tr("| Dependency | Time limit per call | Called by | Description |"))
		d.line("|---|---|---|---|")
		for _, dep := range deps {
			var callers []string
			for _, o := range ops {
				for _, c := range calls(o.node) {
					if calledDependency(c) == dep.Key.Value && !contains(callers, o.id) {
						callers = append(callers, o.id)
					}
				}
			}
			for _, g := range pairs(root, "gateways") {
				if contains(gatewayDependencies(g.Value), dep.Key.Value) {
					callers = append(callers, tr("gateway ")+g.Key.Value)
				}
			}
			description := str(dep.Value, "description")
			if contract := dependencyContract(dep.Value); contract != "" {
				description += " " + contract
			}
			if sp := str(dep.Value, "specification"); sp != "" {
				description = fmt.Sprintf(tr("Specified on its own as %s; the references were written against version %s. %s"), sp, str(dep.Value, "version"), description)
			}
			d.line("| %s | %s | %s | %s |", dep.Key.Value, str(dep.Value, "timeout"), cell(strings.Join(callers, ", ")), cell(description))
		}
		d.blank()
		d.explainRows(rowsOf(deps))
	}
}

func buildingBlocks(d *doc, root *yaml.Node, impls []Implementation) {
	entities := pairs(root, "entities")
	enums := pairs(root, "enums")
	views := pairs(root, "views")
	schemas := pairs(root, "schemas")
	// An implementation whose layout says what depends on what is drawn
	// as its components; one without dependsOn renders as before
	// (ADR-133).
	var components []Implementation
	for _, i := range impls {
		if usesDependsOn(i.Node) {
			components = append(components, i)
		}
	}
	if len(entities)+len(enums)+len(views)+len(schemas)+len(components) == 0 {
		return
	}
	d.heading(2, tr("5. Building blocks"))
	d.diagram(get(root, "entities"), "the entity diagram", false, entityDiagram(root, d.tables))
	for _, e := range entities {
		d.headed("entities", e.Key.Value, d.heading(3, e.Key.Value))
		d.para(str(e.Value, "description"))
		d.explain(e.Value)
		required := map[string]bool{}
		for _, r := range strs(e.Value, "required") {
			required[r] = true
		}
		d.line(tr("| Field | Type | Required | Limits | Description |"))
		d.line("|---|---|---|---|---|")
		for _, f := range pairs(e.Value, "properties") {
			req := ""
			if required[f.Key.Value] {
				req = tr("yes")
			}
			d.line("| %s | %s | %s | %s | %s |", f.Key.Value, cell(typeText(f.Value)), cell(req), cell(limits(f.Value)), cell(str(f.Value, "description")))
		}
		d.blank()
		d.para(tr("Primary key: ") + strings.Join(strs(e.Value, "primaryKey"), ", ") + ".")
		if t := d.tables[e.Key.Value]; t != "" {
			d.para(fmt.Sprintf(tr("Table: `%s`, in the namespace `%s`."), t, str(e.Value, "namespace")))
		}
		if v := get(e.Value, "validity"); v != nil {
			if from := str(v, "from"); from != "" {
				d.para(fmt.Sprintf(tr("Validity: a record is current from its %s until its %s; outside that it is refused where it is used."), from, str(v, "until")))
			} else {
				d.para(fmt.Sprintf(tr("Validity: a record is current until its %s; after that it is refused where it is used."), str(v, "until")))
			}
		}
		if str(e.Value, "audited") == "true" {
			d.para(tr("Audited: every record also carries createdAt, createdBy, lastModifiedAt and lastModifiedBy, set by the system and never by a caller (the audit-fields idiom)."))
		}
		if str(e.Value, "deletion") == "soft" {
			d.para(tr("Deletion is soft: a deleted record keeps a deleted flag set by the system, is not listed, and reads as not found (the soft-delete idiom)."))
		}
		if rels := pairs(e.Value, "relations"); len(rels) > 0 {
			d.line(tr("| Relation | Kind | Target | Via | On delete |"))
			d.line("|---|---|---|---|---|")
			for _, r := range rels {
				onDelete := str(r.Value, "onDelete")
				if onDelete == "" {
					onDelete = "restrict"
				}
				d.line("| %s | %s | %s | %s | %s |", r.Key.Value, str(r.Value, "kind"), cell(referenceText(root, str(r.Value, "target"))), str(r.Value, "via"), onDelete)
			}
			d.blank()
			d.explainRows(pairRows(e.Value, "relations"))
		}
		if cons := pairs(e.Value, "constraints"); len(cons) > 0 {
			d.line(tr("| Constraint | Rule | Message |"))
			d.line("|---|---|---|")
			for _, c := range cons {
				rule := tr("check `") + str(c.Value, "expression") + "`"
				if str(c.Value, "kind") == "unique" {
					rule = tr("unique: ") + strings.Join(strs(c.Value, "fields"), ", ")
				}
				d.line("| %s | %s | %s |", c.Key.Value, cell(rule), cell(str(c.Value, "message")))
			}
			d.blank()
			d.explainRows(pairRows(e.Value, "constraints"))
		}
	}
	if len(views) > 0 {
		d.heading(3, tr("Views"))
		d.para(tr("A view is a read model: one row per record of the entity it reads from, with every field of that entity and the fields below. It is never written. A path is null when a relation on it has no record; a count leaves out softly deleted records, and so do rows."))
		for _, v := range views {
			from := str(v.Value, "from")
			d.headed("views", v.Key.Value, d.heading(4, v.Key.Value))
			d.para(str(v.Value, "description"))
			d.explain(v.Value)
			d.line(tr("| Field | Type | Read from | Description |"))
			d.line("|---|---|---|---|")
			for _, p := range pairs(v.Value, "properties") {
				typ, source := tr("integer, 64-bit"), tr("count of ")+from+"."+str(p.Value, "count")
				if rows := str(p.Value, "rows"); rows != "" {
					typ, source = tr("list of ")+viewRowsTarget(root, from, rows), tr("rows of ")+from+"."+rows
				}
				if path := str(p.Value, "path"); path != "" {
					typ, source = "", from+"."+path
					if f, optional := viewPathField(root, from, path); f != nil {
						typ = typeText(f)
						if optional && !strings.HasSuffix(typ, " or null") {
							typ += tr(" or null")
						}
					}
				}
				d.line("| %s | %s | %s | %s |", p.Key.Value, cell(typ), cell(source), cell(str(p.Value, "description")))
			}
			d.blank()
			d.para(tr("Reads from: ") + from + ".")
		}
	}
	if len(schemas) > 0 {
		d.heading(3, tr("Schemas"))
		d.para(tr("A schema is data passed around but not stored: it has no key and no table, and a request body, a response, a message or another schema carries it."))
		for _, v := range schemas {
			d.headed("schemas", v.Key.Value, d.heading(4, v.Key.Value))
			d.para(str(v.Value, "description"))
			d.explain(v.Value)
			required := map[string]bool{}
			for _, r := range strs(v.Value, "required") {
				required[r] = true
			}
			d.line(tr("| Field | Type | Required | Limits | Description |"))
			d.line("|---|---|---|---|---|")
			for _, f := range pairs(v.Value, "properties") {
				req := ""
				if required[f.Key.Value] {
					req = tr("yes")
				}
				d.line("| %s | %s | %s | %s | %s |", f.Key.Value, cell(typeText(f.Value)), cell(req), cell(limits(f.Value)), cell(str(f.Value, "description")))
			}
			d.blank()
		}
	}
	if len(enums) > 0 {
		anchor := d.heading(3, tr("Enums"))
		for _, e := range enums {
			d.headed("enums", e.Key.Value, anchor)
		}
		d.line(tr("| Enum | Value | Meaning |"))
		d.line("|---|---|---|")
		for _, e := range enums {
			descs := get(e.Value, "valueDescriptions")
			for _, v := range strs(e.Value, "enum") {
				d.line("| %s | %s | %s |", e.Key.Value, v, cell(str(descs, v)))
			}
		}
		d.blank()
		d.explainRows(pairRows(root, "enums"))
	}
	for _, i := range components {
		d.heading(3, tr("Components: ")+str(get(i.Node, "info"), "title"))
		d.para(fmt.Sprintf(tr("The packages of %s and which calls which, from its layout's dependsOn, with the libraries it uses apart."), i.Rel))
		d.diagram(get(i.Node, "layout"), "the component diagram", false, componentsDiagram(i.Node))
	}
}

func runtime(d *doc, root *yaml.Node, impls []Implementation) {
	var states []string
	for _, e := range pairs(root, "entities") {
		if str(e.Value, "stateField") != "" && len(items(e.Value, "transitions")) > 0 {
			states = append(states, e.Key.Value)
		}
	}
	ops := operations(root)
	cmds := pairs(root, "commands")
	jobs := pairs(root, "jobs")
	workflows := pairs(root, "workflows")
	gateways := pairs(root, "gateways")
	procs := pairs(root, "processes")
	scenarios := pairs(root, "scenarios")
	if len(states)+len(ops)+len(cmds)+len(jobs)+len(procs)+len(workflows)+len(gateways)+len(pairs(root, "routes"))+len(scenarios) == 0 {
		return
	}
	d.heading(2, tr("6. Runtime view"))
	for _, e := range states {
		d.heading(3, tr("States of ")+e)
		diagram, _ := stateDiagram(root, e)
		d.diagram(get(get(root, "entities"), e), "the state diagram", false, diagram)
		var rows []row
		for _, t := range items(get(get(root, "entities"), e), "transitions") {
			rows = append(rows, row{fmt.Sprintf(tr("%s to %s"), str(t, "from"), str(t, "to")), t})
		}
		d.explainRows(rows)
	}
	if errs := pairs(root, "errors"); len(errs) > 0 {
		d.heading(3, tr("Problem types"))
		d.para(tr("Every refusal is an RFC 9457 problem document of one of these types; each operation below names the ones it answers with."))
		d.line(tr("| Problem type | Status | Title | When |"))
		d.line("|---|---|---|---|")
		for _, e := range errs {
			d.line("| %s | %s | %s | %s |", e.Key.Value, str(e.Value, "status"), cell(str(e.Value, "title")), cell(str(e.Value, "condition")))
		}
		d.blank()
		d.explainRows(rowsOf(errs))
	}
	handshakesSection(d, root)
	signInSection(d, root)
	explained := map[*yaml.Node]bool{}
	for _, o := range ops {
		d.heading(3, fmt.Sprintf("%s (%s %s)", o.id, strings.ToUpper(o.method), o.path))
		d.para(str(o.node, "description"))
		d.explain(o.node)
		told := map[string]bool{}
		operationTransport(d, root, o.node)
		operationRequest(d, root, o, explained, told)
		operationDetails(d, root, o.node)
		operationResponses(d, root, o, told)
		d.openOperation(o, told)
		d.diagram(o.node, "the sequence diagram", false, operationSequence(root, o))
		handlerLogic(d, o, impls)
	}
	if routes := pairs(root, "routes"); len(routes) > 0 {
		d.heading(3, tr("Fixed routes"))
		d.para(tr("The routes the server answers beside its operations, GET and HEAD alone (ADR-216): the application's document, served at its path and at every page route under it with its content security policy and a nonce made for each response; the files of a folder, never a listing; the health of the service, 200 while healthy and 503 with the reason. Each is closed unless its permission is held, and Caching is its Cache-Control header: a stored response is public when the route is public and private otherwise."))
		d.line(tr("| Route | Path | Serves | Permission | Caching |"))
		d.line("|---|---|---|---|---|")
		for _, r := range routes {
			d.line("| %s | %s | %s | %s | %s |", r.Key.Value, str(r.Value, "path"), str(r.Value, "serves"), str(r.Value, "permission"), cachingText(str(r.Value, "permission"), get(r.Value, "caching")))
		}
		d.blank()
		for _, r := range routes {
			if policy := policyText(get(r.Value, "contentSecurityPolicy")); policy != "" {
				d.para(fmt.Sprintf(tr("Route %s answers with Content-Security-Policy: %s; nonce stands for the value made for each response."), r.Key.Value, policy))
			}
		}
		d.explainRows(rowsOf(routes))
	}
	for _, j := range jobs {
		d.heading(3, tr("Job ")+j.Key.Value)
		d.para(str(j.Value, "description"))
		d.explain(j.Value)
		jobDetails(d, root, j.Value)
	}
	for _, p := range procs {
		d.heading(3, tr("Process ")+p.Key.Value)
		d.para(str(p.Value, "description"))
		d.explain(p.Value)
		d.para(processText(p.Value))
	}
	for _, g := range gateways {
		gatewaySection(d, root, g.Key.Value, g.Value)
	}
	for _, w := range workflows {
		d.heading(3, tr("Workflow ")+w.Key.Value)
		d.para(str(w.Value, "description"))
		d.explain(w.Value)
		workflowDetails(d, root, w.Key.Value, w.Value)
		d.diagram(w.Value, "the workflow flowchart", false, workflowFlowchart(d, root, w.Key.Value, w.Value))
	}
	for _, c := range cmds {
		d.heading(3, tr("Command ")+c.Key.Value)
		d.para(str(c.Value, "description"))
		d.explain(c.Value)
		commandDetails(d, c.Value)
		guardText(d, c.Value)
		d.diagram(c.Value, "the sequence diagram", false, commandSequence(root, c.Key.Value, c.Value))
	}
	if len(scenarios) > 0 {
		d.heading(3, tr("Scenarios"))
		d.para(tr("The runtime scenarios: each case as a sequence across the operations above, the requirements and the entity changes, grouped by topic (ADR-251); a step with a condition is an alternative or failure branch."))
		d.scenarios(root, 4)
	}
}

// chainText is the middlewares an operation runs, in order: none for an
// empty list, not stated when it has no list.
func chainText(op *yaml.Node) string {
	if get(op, "middlewares") == nil {
		return tr("not stated")
	}
	names := strs(op, "middlewares")
	if len(names) == 0 {
		return tr("none")
	}
	return strings.Join(names, tr(", then "))
}

// operationDetails writes the middlewares an operation runs, what it
// calls, how it lists, its limits, how a repeat is told from a new
// request, and its guard; its refusals are in its responses.
func operationDetails(d *doc, root *yaml.Node, op *yaml.Node) {
	if get(op, "middlewares") != nil {
		names := strs(op, "middlewares")
		if len(names) == 0 {
			d.para(tr("Runs no middleware before its handler."))
		} else {
			var parts []string
			for _, n := range names {
				var refuses []string
				for _, r := range items(get(get(root, "middlewares"), n), "refusals") {
					refuses = append(refuses, strings.TrimSpace(str(r, "status")+" "+str(r, "problem")))
				}
				if len(refuses) > 0 {
					n += tr(" (refuses with ") + joinAnd(refuses) + ")"
				}
				parts = append(parts, n)
			}
			d.para(tr("Runs before its handler, in this order: ") + strings.Join(parts, tr(", then ")) + ".")
		}
	}
	if calls := calls(op); len(calls) > 0 {
		var parts []string
		for _, c := range calls {
			parts = append(parts, callText(root, c))
		}
		d.para(tr("Calls ") + strings.Join(parts, ", ") + ".")
		for _, item := range items(op, "calls") {
			if text := contractText(item); text != "" {
				d.para(text)
			}
			mappingExamples(d, item)
		}
	}
	if l := get(op, "listOf"); l != nil {
		text := tr("Lists ") + str(l, "entity") + tr(" a page at a time")
		size := get(l, "pageSize")
		if def := num(size, "default"); def != "" {
			text += ", " + def + tr(" records by default")
		}
		text += tr(", at most ") + num(size, "maximum") + tr(" a page.")
		for _, k := range [][2]string{{"searchable", tr("A search matches")}, {"filterable", tr("A filter may name")}, {"sortable", tr("It may be sorted by")}} {
			if fs := strs(l, k[0]); len(fs) > 0 {
				text += " " + k[1] + " " + joinAnd(fs) + "."
			}
		}
		d.para(text + tr(" A request outside these is refused, not ignored (the paginated-list idiom)."))
	}
	if l := get(op, "limits"); l != nil {
		var parts []string
		if n := num(l, "maxRequestBytes"); n != "" {
			parts = append(parts, tr("a request body of at most ")+n+tr(" bytes"))
		}
		if r := get(l, "rate"); r != nil {
			rate := num(r, "requests") + tr(" requests per ") + str(r, "per")
			if b := num(r, "burst"); b != "" {
				rate += tr(", with bursts of up to ") + b
			}
			parts = append(parts, rate)
		}
		d.para(tr("Limits: ") + strings.Join(parts, "; ") + ".")
	}
	if key := str(op, "idempotencyKey"); key != "" {
		d.para(fmt.Sprintf(tr("Idempotent by the %s header: a request repeated with the same key is answered as the first was and has no second effect; a different request with a key already used is refused."), key))
	}
	guardText(d, op)
}

// guardText writes a guard: what the change writes, what must hold, and
// how many records it touches.
func guardText(d *doc, n *yaml.Node) {
	g := get(n, "guard")
	if g == nil {
		return
	}
	text := fmt.Sprintf(tr("Guard: the change writes %s %s %s"), str(g, "recordsChanged"), str(g, "entity"), map[bool]string{true: "record", false: "records"}[str(g, "recordsChanged") == "1"])
	if pre := str(g, "precondition"); pre != "" {
		text += tr(", and `") + pre + tr("` must hold on each as it is at the moment of the change")
	}
	d.para(text + tr("; a change that finds otherwise is refused and changes nothing, so a second writer on the same record is refused rather than overwriting the first."))
}

func commandDetails(d *doc, c *yaml.Node) {
	args := items(c, "arguments")
	opts := pairs(c, "options")
	if len(args)+len(opts) > 0 {
		d.line(tr("| Argument or option | Type | Required | Description |"))
		d.line("|---|---|---|---|")
		for _, a := range args {
			t := typeText(get(a, "schema"))
			if str(a, "repeatable") == "true" {
				t += tr(", one or more")
			}
			req := ""
			if str(a, "required") == "true" {
				req = tr("yes")
			}
			d.line("| `<%s>` | %s | %s | %s |", str(a, "name"), cell(t), cell(req), cell(str(a, "description")))
		}
		for _, o := range opts {
			req := ""
			if str(o.Value, "required") == "true" {
				req = tr("yes")
			}
			d.line("| `--%s` | %s | %s | %s |", o.Key.Value, cell(typeText(get(o.Value, "schema"))), cell(req), cell(str(o.Value, "description")))
		}
		d.blank()
	}
	for _, f := range [][2]string{{"reads", "Reads"}, {"writes", "Writes"}} {
		if list := items(c, f[0]); len(list) > 0 {
			var parts []string
			for _, u := range list {
				parts = append(parts, "`"+str(u, "path")+"`: "+strings.TrimSuffix(strings.TrimSpace(str(u, "description")), "."))
			}
			d.para(f[1] + " " + strings.Join(parts, "; ") + ".")
		}
	}
	for _, f := range [][2]string{{"standardOutput", tr("Standard output")}, {"standardError", tr("Standard error")}} {
		if s := str(c, f[0]); s != "" {
			d.para(f[1] + ": " + s)
		}
	}
}

func crossCutting(d *doc, root *yaml.Node, state *State) {
	var held []RoleColumn
	var chains []Chain
	if state != nil {
		held, chains = state.Grants, state.Chains
	}
	perms := permissionsMatrix(root, held)
	pages := pairs(root, "pages")
	algs := pairs(root, "algorithms")
	session := get(root, "session")
	sensitive := sensitiveFields(root)
	middlewares := pairs(root, "middlewares")
	if perms == "" && session == nil && len(pages)+len(algs)+len(sensitive)+len(middlewares) == 0 {
		return
	}
	d.heading(2, tr("8. Cross-cutting concepts"))
	if len(sensitive) > 0 {
		d.heading(3, tr("Sensitive data"))
		d.para(tr("The entity fields that are not public, and the ones encrypted at rest. A personal field is masked in logs and shown only to who may see it; a credential is never answered (the pii-in-logs and encrypted-column idioms)."))
		d.line(tr("| Field | Sensitivity | At rest |"))
		d.line("|---|---|---|")
		for _, row := range sensitive {
			d.line("| %s | %s | %s |", row[0], row[1], row[2])
		}
		d.blank()
	}
	if perms != "" {
		d.heading(3, tr("Permissions"))
		d.para(tr("Access is fail-closed: every operation, command, page and route names the one permission it needs, and only the roles below grant one."))
		if len(pairs(root, "permissions")) == 0 {
			d.para(tr("The roles grant the permissions of the modules that enforce them, each named with its module: this is the estate's one matrix, and each module's technical specification shows the roles that reach its own permissions."))
		} else if len(held) > 0 {
			d.para(tr("A column named with another module is a role or a client of the identity module, which grants this module's permissions by reference."))
		}
		d.block(perms)
		if td := str(root, "trustDomain"); td != "" {
			d.para(fmt.Sprintf(tr("The trust domain is %s: the audience of every transaction token across the estate, and the base of every security event's identifier, %s/events/<rule>."), td, td))
		}
		var implying []source.Pair
		for _, p := range pairs(root, "permissions") {
			if len(strs(p.Value, "implies")) > 0 {
				implying = append(implying, p)
			}
		}
		if len(implying) > 0 {
			d.para(tr("A permission implies the ones it lists: its holder holds them too, and what they imply. A cell that says through a permission is one the role holds only by that permission's implications."))
			d.line(tr("| Permission | Implies |"))
			d.line("|---|---|")
			for _, p := range implying {
				d.line("| %s | %s |", p.Key.Value, cell(strings.Join(strs(p.Value, "implies"), ", ")))
			}
			d.blank()
		}
		if caller := source.Child(root, "caller"); caller != nil {
			d.para(tr("The caller is who is making the call, as the service knows it once the session or token has been checked: one record with the properties below, which a role's rows rule names as caller.<property>. A property the caller may lack allows null, and a comparison with it is false then."))
			d.line(tr("| Property | Type | Description |"))
			d.line("|---|---|---|")
			for _, p := range pairs(caller, "properties") {
				d.line("| %s | %s | %s |", p.Key.Value, cell(typeText(p.Value)), cell(str(p.Value, "description")))
			}
			d.blank()
		}
		var rows [][3]string
		for _, r := range pairs(root, "roles") {
			_, policies := metamodel.RowPolicies(r.Value)
			for _, row := range source.Pairs(policies) {
				rows = append(rows, [3]string{r.Key.Value, row.Key.Value, source.Str(row.Value)})
			}
		}
		if tenant := source.Child(root, "tenant"); tenant != nil && str(tenant, "key") != "" {
			shared := tr("No entity is shared.")
			if s := strs(tenant, "shared"); len(s) > 0 {
				shared = tr("Every tenant reads ") + strings.Join(s, ", ") + tr(" whole.")
			}
			key := str(tenant, "key")
			d.para(fmt.Sprintf(tr("The tenant scope: every role reaches only the records of an entity that carries %s whose %s is the caller's %s, and the table below holds that rule for each such entity, unless the role writes its own rule for it. %s"), key, key, str(tenant, "property"), shared))
		}
		if len(rows) > 0 {
			d.para(tr("A role with a rows rule reaches only the records of the entity the rule holds for, through every operation, page and job; an entity not listed is reached whole, and a caller holding several roles reaches the union of their rows. A list shows only the rows, a read by key outside them answers not found, and a change that would leave them is refused."))
			d.line(tr("| Role | Entity | Rows |"))
			d.line("|---|---|---|")
			for _, row := range rows {
				d.line("| %s | %s | `%s` |", row[0], row[1], row[2])
			}
			d.blank()
		}
		if get(get(root, "permissions"), "signedIn") != nil {
			d.para(tr("The permission signedIn is held by every caller once signed in, a person or a client, whatever their roles, and granted by no role: it opens what every person has, such as their own profile."))
		}
		var homes []string
		for _, r := range pairs(root, "roles") {
			if h := str(r.Value, "home"); h != "" {
				homes = append(homes, r.Key.Value+", "+h)
			}
		}
		if len(homes) > 0 {
			d.para(tr("The page each role is shown after signing in, its home; a person holding several roles is shown the home of the first of them, in the order the session answers them, that has one: ") + strings.Join(homes, "; ") + ".")
		}
		if get(get(root, "permissions"), "nobody") != nil {
			d.para(tr("The permission nobody closes a route on purpose: it stays in the contract and refuses every caller with the problem the design declares, so that a client still calling it is told, not given a 404 that looks like a wrong path. No role grants it."))
		}
		if clients := pairs(root, "clients"); len(clients) > 0 {
			d.para(tr("The clients: the programs that call the system, each by its software_id. An application is where a person signs in; a service calls on its own account with the roles it holds and a proof of its identity on each request, or carries a person's call. A client with roles is a column of the matrix above. A client is admitted only where an operation's callers lists it; a public client, one with no proof, has a name that is the issuer's word and no proof of origin."))
			d.line(tr("| Client | Kind | Admitted versions | Roles | Proof |"))
			d.line("|---|---|---|---|---|")
			for _, c := range clients {
				versions := tr("any")
				if v := str(c.Value, "softwareVersion"); v != "" {
					if str(c.Value, "softwareStatement") == "true" {
						versions = v + tr(", a security check: the publisher's version, in its signed software statement")
					} else {
						versions = v + tr(", a compatibility check: self-asserted")
					}
				}
				roles := strings.Join(strs(c.Value, "roles"), ", ")
				if roles == "" {
					roles = tr("none")
				}
				d.line("| %s | %s | %s | %s | %s |", c.Key.Value, str(c.Value, "kind"), cell(versions), cell(roles), cell(proofText(get(c.Value, "proof"))))
			}
			d.blank()
			d.explainRows(pairRows(root, "clients"))
		}
		var callers [][2]string
		for _, o := range operations(root) {
			if list := strs(o.node, "callers"); len(list) > 0 {
				callers = append(callers, [2]string{tr("operation ") + o.id, strings.Join(list, ", ")})
			} else if str(o.node, "permission") == "nobody" {
				callers = append(callers, [2]string{tr("operation ") + o.id, tr("closed: nobody")})
			}
		}
		for _, c := range pairs(root, "commands") {
			if list := strs(c.Value, "callers"); len(list) > 0 {
				callers = append(callers, [2]string{tr("command ") + c.Key.Value, strings.Join(list, ", ")})
			} else if str(c.Value, "permission") == "nobody" {
				callers = append(callers, [2]string{tr("command ") + c.Key.Value, tr("closed: nobody")})
			}
		}
		if len(callers) > 0 {
			d.para(tr("Who may call: an operation or command that lists its callers admits exactly them, people (anyone signed in, whose roles decide the rest) and the clients named; one that lists none admits people and refuses every client; one closed with nobody refuses everyone."))
			d.line(tr("| Operation or command | Callers |"))
			d.line("|---|---|")
			for _, row := range callers {
				d.line("| %s | %s |", row[0], cell(row[1]))
			}
			d.blank()
		}
		if tokens := pairs(root, "tokens"); len(tokens) > 0 {
			d.para(tr("The tokens: the formats the service issues and accepts. An access token rides in the Authorization header as a bearer token and is accepted only for the audience it names; a transaction token rides in the Txn-Token header across the trust domain, minted once at the edge and passed on unmodified, and each hop accepts it only from the immediate callers its via names, each proving its workload identity. A claim fills the caller's property of the same name. The one default token is what every operation accepts unless it names another."))
			d.line(tr("| Token | Kind | Header | Audience | Lifetime | Signature | Claims | Accepted by |"))
			d.line("|---|---|---|---|---|---|---|---|")
			for _, t := range tokens {
				kind, header, audience := tr("access token"), tr("Authorization: Bearer"), tr("none fixed")
				if str(t.Value, "tokenType") == "txn_token" {
					kind, header, audience = tr("transaction token"), "Txn-Token", tr("the trust domain")
				} else if aud := get(get(t.Value, "claims"), "aud"); aud != nil {
					if v := str(aud, "const"); v != "" {
						audience = v
					} else if vs := strs(aud, "enum"); len(vs) > 0 {
						audience = strings.Join(vs, ", ")
					}
				}
				name := t.Key.Value
				if str(t.Value, "default") == "true" {
					name += tr(" (default)")
				}
				var claims []string
				for _, c := range pairs(t.Value, "claims") {
					claims = append(claims, c.Key.Value)
				}
				var by []string
				for _, o := range operations(root) {
					if acceptedTokenOf(root, o.node) == t.Key.Value {
						via := strs(o.node, "via")
						if len(via) > 0 {
							by = append(by, o.id+tr(" via ")+strings.Join(via, ", "))
						} else {
							by = append(by, o.id)
						}
					}
				}
				if len(by) == 0 {
					by = []string{tr("no operation")}
				}
				sig := str(t.Value, "signature")
				if sig == "" {
					sig = tr("none: opaque")
				}
				d.line("| %s | %s, %s | %s | %s | %s | %s | %s | %s |", name, kind, str(t.Value, "format"), header, cell(audience), str(t.Value, "lifetime"), sig, cell(strings.Join(claims, ", ")), cell(strings.Join(by, "; ")))
			}
			d.blank()
			d.explainRows(pairRows(root, "tokens"))
			if chain := chainsDiagram(chains); chain != "" {
				d.para(tr("The delegation chains that reach the operations with a via, as the induction through calls finds them across the modules given with this one: from the person's application at the edge, hop by hop, with the token each hop accepts and the workload identity the caller presents on each arrow."))
				d.diagram(get(root, "tokens"), "the delegation chain", false, fence(chain))
			} else if chain := callChain(root); chain != "" {
				d.para(tr("The delegation chain each operation accepts, hop by hop, with the token on each arrow: the services via names call the operation on the person's behalf, each presenting its workload identity."))
				d.diagram(get(root, "tokens"), "the delegation chain", false, fence(chain))
			}
		}
		if se := source.Child(root, "securityEvents"); se != nil {
			d.heading(3, tr("Security events"))
			d.para(fmt.Sprintf(tr("Every refusal of a caller writes a security event, a Security Event Token (RFC 8417) holding the rule, the severity, the operation, the client, the subject and the hash of the refused token, never the token itself, to %s, the append-only store; an event of severity high, or a repeat for one client within the window the deployment sets, goes to %s, the alarm channel, as well. The events, by the rule that refuses:"), str(se, "store"), str(se, "alarm")))
			d.line(tr("| Refusal | Rule | Severity |"))
			d.line("|---|---|---|")
			d.line(tr("| a token for another audience | token_audience | high |"))
			d.line(tr("| an immediate caller not listed in via | via | high |"))
			d.line(tr("| the confused deputy, each form | deputy | high |"))
			d.line(tr("| a caller not in callers, or a closed route | callers | medium |"))
			d.line(tr("| an application not in through | through | medium |"))
			d.line(tr("| a version outside the admitted range, with a software statement | software_version | medium |"))
			d.line(tr("| a version outside the admitted range, self-asserted | software_version | low |"))
			d.line(tr("| an expired token | token | low |"))
			if source.Child(root, "signIn") != nil {
				for _, c := range signInChecks() {
					d.line(tr("| at the sign-in callback, %s | %s | %s |"), c[0], c[1], c[2])
				}
			}
			d.blank()
		}
		if rule := str(source.Child(root, "info"), "roleNames"); rule == wirename.UpperSnake {
			d.para(tr("Every role goes on the wire in upper snake case (info.roleNames): in a token's roles claim and in the tables the permission check reads, a role is its name in capitals with each hyphen an underscore."))
			d.line(tr("| Role | On the wire |"))
			d.line("|---|---|")
			for _, r := range pairs(root, "roles") {
				d.line("| %s | %s |", r.Key.Value, wirename.Role(rule, r.Key.Value))
			}
			d.blank()
		}
		d.explainRows(append(pairRows(root, "permissions"), pairRows(root, "roles")...))
	}
	if sets := pairs(root, "separationOfDuties"); len(sets) > 0 {
		d.heading(3, tr("Separation of duties"))
		d.para(tr("No role grants as many of a set's permissions as its cardinality; the validator refuses one that does. Which person holds which roles is data the specification does not hold, so each set lists the combinations of roles that together reach it: roles never to be given to one person."))
		d.line(tr("| Set | Permissions | Cardinality | Roles never given to one person |"))
		d.line("|---|---|---|---|")
		for _, set := range sets {
			cardinality := 2
			if n, err := strconv.Atoi(num(set.Value, "cardinality")); err == nil {
				cardinality = n
			}
			var combos []string
			for _, c := range roleCombinations(root, strs(set.Value, "permissions"), cardinality) {
				combos = append(combos, strings.Join(c, tr(" with ")))
			}
			reach := strings.Join(combos, "; ")
			if reach == "" {
				reach = tr("none: no roles together reach it")
			}
			d.line("| %s | %s | %d | %s |", set.Key.Value, cell(strings.Join(strs(set.Value, "permissions"), ", ")), cardinality, cell(reach))
		}
		d.blank()
		d.explainRows(rowsOf(sets))
	}
	if len(middlewares) > 0 {
		d.heading(3, tr("Middlewares"))
		d.para(tr("The steps a request passes before an operation's handler runs, each declared once. Each operation names the ones it runs, in order, under HTTP operations; a refusal answers in place of the handler."))
		ranBy := map[string][]string{}
		for _, o := range operations(root) {
			for _, n := range strs(o.node, "middlewares") {
				// A chain may name one middleware twice; its operation is listed once.
				if !slices.Contains(ranBy[n], o.id) {
					ranBy[n] = append(ranBy[n], o.id)
				}
			}
		}
		d.line(tr("| Middleware | What it checks or does | Refusals | Run by |"))
		d.line("|---|---|---|---|")
		for _, m := range middlewares {
			var refuses []string
			for _, r := range items(m.Value, "refusals") {
				text := strings.TrimSpace(str(r, "status") + " " + str(r, "problem"))
				if c := str(r, "condition"); c != "" {
					text += ": " + c
				}
				refuses = append(refuses, text)
			}
			if len(refuses) == 0 {
				refuses = []string{tr("none")}
			}
			run := strings.Join(ranBy[m.Key.Value], ", ")
			if run == "" {
				run = tr("no operation")
			}
			d.line("| %s | %s | %s | %s |", m.Key.Value, cell(str(m.Value, "description")), cell(strings.Join(refuses, "; ")), cell(run))
		}
		d.blank()
		d.explainRows(rowsOf(middlewares))
	}
	if session != nil {
		d.heading(3, tr("Sessions"))
		d.para(str(session, "description"))
		var ends []string
		if t := str(session, "idleTimeout"); t != "" {
			ends = append(ends, tr("after ")+t+tr(" without a request"))
		}
		if t := str(session, "absoluteTimeout"); t != "" {
			ends = append(ends, tr("after ")+t+tr(" from signing in, whatever the caller does"))
		}
		d.para(tr("A caller's session expires ") + strings.Join(ends, tr(", and ")) + tr(". Every operation, command and page with a permission other than public refuses a caller whose session has expired."))
		d.explain(session)
	}
	if len(pages) > 0 {
		d.heading(3, tr("Pages"))
		d.diagram(get(root, "pages"), "the pages flowchart", false, pagesFlowchart(root))
		if menus := pairs(root, "menus"); len(menus) > 0 {
			d.para(tr("The menu, each entry shown to who may open its page:"))
			menuList(d, root, menus, "")
			d.blank()
			d.explainRows(menuRows(menus, ""))
		}
		d.line(tr("| Page | Kind | Route | Entity | Permission | Shows |"))
		d.line("|---|---|---|---|---|---|")
		for _, p := range pages {
			shows := strs(p.Value, "columns")
			if len(shows) == 0 {
				shows = strs(p.Value, "fields")
			}
			text := strings.Join(shows, ", ")
			var groups []string
			for _, sec := range items(p.Value, "sections") {
				groups = append(groups, str(sec, "title")+": "+strings.Join(strs(sec, "fields"), ", "))
			}
			if len(groups) > 0 {
				text = strings.Join(groups, "; ")
			}
			if compact := strs(p.Value, "compactColumns"); len(compact) > 0 {
				text += tr("; on a compact screen ") + strings.Join(compact, ", ")
			}
			text += childRowsText(p.Value)
			entity := str(p.Value, "entity")
			switch str(p.Value, "kind") {
			case "task":
				entity = tr("none; submits to ") + str(p.Value, "submit")
			case "content":
				entity = tr("none; loads and sends nothing")
				text = blocksText(p.Value)
			case "custom":
				if entity == "" {
					entity = tr("none")
				}
				text = tr("the project's own screen, built by hand")
				if desc := strings.TrimSpace(str(p.Value, "description")); desc != "" {
					text += ": " + desc
				}
			}
			d.line("| %s | %s | %s | %s | %s | %s |", p.Key.Value, str(p.Value, "kind"), cell(str(p.Value, "route")), cell(entity), str(p.Value, "permission"), cell(text))
		}
		d.blank()
		var stateRows []string
		for _, p := range pages {
			states := get(p.Value, "states")
			for _, k := range []string{"empty", "filteredEmpty"} {
				if st := get(states, k); st != nil {
					stateRows = append(stateRows, fmt.Sprintf("| %s | %s | %s |", p.Key.Value, map[string]string{"empty": tr("empty"), "filteredEmpty": tr("filtered empty")}[k], cell(str(st, "message"))))
				}
			}
			for _, f := range pairs(states, "failed") {
				state := tr("failed: ") + f.Key.Value
				if fld := str(f.Value, "field"); fld != "" {
					state += tr(", beside ") + fld
				}
				stateRows = append(stateRows, fmt.Sprintf("| %s | %s | %s |", p.Key.Value, state, cell(str(f.Value, "message"))))
			}
		}
		d.explainRows(rowsOf(pages))
		if rows := elementRows(root, pages); len(rows) > 0 {
			d.para(tr("The elements of each page that pick, offer, hide or check something:"))
			d.line(tr("| Page | Element | What it does |"))
			d.line("|---|---|---|")
			for _, r := range rows {
				d.line("%s", r)
			}
			d.blank()
		}
		if len(stateRows) > 0 {
			d.para(tr("What each page shows when it is empty or fails; while it loads or submits, the stack draws its own:"))
			d.line(tr("| Page | State | Message |"))
			d.line("|---|---|---|")
			for _, r := range stateRows {
				d.line("%s", r)
			}
			d.blank()
		}
	}
	for _, f := range pairs(root, "flows") {
		d.heading(3, tr("Flow ")+f.Key.Value)
		d.para(str(f.Value, "description") + tr(" Done by ") + str(f.Value, "actor") + ".")
		d.diagram(f.Value, "the flowchart", false, flowFlowchart(f.Value))
		d.explain(f.Value)
	}
	if a := get(root, "accessibility"); a != nil {
		accessibilityTable(d, a, len(items(get(root, "theme"), "pairs")) > 0)
	}
	if get(root, "theme") != nil {
		themeTables(d, root)
	}
	for _, a := range algs {
		d.heading(3, tr("Algorithm ")+a.Key.Value)
		d.para(str(a.Value, "description"))
		d.explain(a.Value)
		var inputs []string
		for _, in := range pairs(a.Value, "inputs") {
			inputs = append(inputs, fmt.Sprintf("`%s` (%s)", in.Key.Value, typeText(in.Value)))
		}
		d.para(tr("Inputs: ") + strings.Join(inputs, ", ") + tr(". Output: ") + typeText(get(a.Value, "output")) + ".")
		if tab := get(a.Value, "table"); tab != nil {
			decisionTable(d, a.Value, tab)
		} else {
			d.line(tr("Formula:"))
			d.blank()
			d.line("    %s", strings.TrimSpace(str(a.Value, "formula")))
			d.blank()
		}
		if exs := items(a.Value, "examples"); len(exs) > 0 || get(a.Value, "table") == nil {
			d.line(tr("| Worked example | Inputs | Expected | Note |"))
			d.line("|---|---|---|---|")
		}
		for _, ex := range items(a.Value, "examples") {
			var in []string
			for _, p := range pairs(ex, "inputs") {
				in = append(in, p.Key.Value+" "+p.Value.Value)
			}
			d.line("| %s | %s | %s | %s |", cell(str(ex, "name")), cell(strings.Join(in, ", ")), cell(str(ex, "expected")), cell(str(ex, "note")))
		}
		d.blank()
		d.line(tr("Pseudocode:"))
		d.blank()
		d.line(tr("```text"))
		d.WriteString(strings.TrimRight(str(a.Value, "pseudocode"), "\n") + "\n")
		d.line("```")
		d.blank()
	}
}

// decisionTable writes an algorithm's decision table: a column per input
// and the output, a row per rule in order, "any" where a rule does not
// test an input (ADR-199).
func decisionTable(d *doc, a, tab *yaml.Node) {
	d.line(tr("Decision table, hit policy %s:"), str(tab, "hitPolicy"))
	d.blank()
	ins := pairs(a, "inputs")
	head, rule := tr("| Rule |"), "|---|"
	for _, in := range ins {
		head += " " + cell(in.Key.Value) + " |"
		rule += "---|"
	}
	d.line(tr("%s Output | Note |"), head)
	d.line("%s---|---|", rule)
	for i, r := range items(tab, "rules") {
		row := fmt.Sprintf("| %d |", i+1)
		when := get(r, "when")
		for _, in := range ins {
			c := get(when, in.Key.Value)
			text := tr("any")
			switch {
			case c == nil:
			case c.Kind == yaml.SequenceNode:
				var alts []string
				for _, item := range c.Content {
					alts = append(alts, item.Value)
				}
				text = strings.Join(alts, tr(" or "))
			default:
				text = c.Value
			}
			row += " " + cell(text) + " |"
		}
		d.line("%s %s | %s |", row, cell(str(r, "then")), cell(str(r, "note")))
	}
	d.blank()
}

// decisions writes the decision records; with no title they are a part of
// the implementation chapter.
func decisions(d *doc, title string, root *yaml.Node) {
	decs := pairs(root, "decisions")
	if len(decs) == 0 {
		return
	}
	level := 3
	if title == "" {
		d.heading(4, tr("Implementation decisions"))
		level = 5
	} else {
		d.heading(2, title)
	}
	// link is a decision's ID as a link to its record: the anchor its
	// heading got when it is already written, else the one it will get.
	link := func(id string) string {
		rec := get(get(root, "decisions"), id)
		if rec == nil {
			return id
		}
		anchor, ok := d.anchors["decisions/"+id]
		if !ok {
			anchor = slug(fmt.Sprintf("%s: %s", id, str(rec, "title")))
		}
		return "[" + id + "](#" + anchor + ")"
	}
	for _, p := range decs {
		dec := p.Value
		d.headed("decisions", p.Key.Value, d.heading(level, fmt.Sprintf("%s: %s", p.Key.Value, str(dec, "title"))))
		status := str(dec, "status") + ", " + str(dec, "date")
		if s := str(dec, "supersededBy"); s != "" {
			status += tr(", superseded by ") + link(s)
		}
		d.para(tr("Status: ") + status + ".")
		if links := items(dec, "restsOn"); len(links) > 0 {
			var ids []string
			for _, r := range links {
				ids = append(ids, link(r.Value))
			}
			d.para(tr("Rests on: ") + strings.Join(ids, ", ") + ".")
		}
		if ids := strs(dec, "risks"); len(ids) > 0 {
			d.para(tr("Risks: ") + strings.Join(ids, ", ") + ".")
		}
		if w := weighsLine(root, dec); w != "" {
			d.para(w)
		}
		if alts := items(dec, "alternatives"); len(alts) > 0 {
			// The simpler options the decision did not take, each with why
			// (ADR-231), one sentence each so two never run together.
			var lines []string
			for _, a := range alts {
				option := strings.TrimRight(strings.TrimSpace(str(a, "option")), ".:")
				why := strings.TrimRight(strings.TrimSpace(str(a, "why")), ".")
				lines = append(lines, option+": "+why+".")
			}
			d.para(tr("Alternatives not taken: ") + strings.Join(lines, " "))
		}
		for _, part := range [][2]string{{"context", "Context"}, {"decision", "Decision"}, {"consequences", "Consequences"}} {
			if v := strings.TrimSpace(str(dec, part[0])); v != "" {
				d.para(part[1] + ": " + v)
			}
		}
		d.explain(dec)
	}
}

func qualityTests(d *doc, root *yaml.Node) {
	tests := pairs(root, "tests")
	if len(tests) == 0 {
		return
	}
	d.heading(2, tr("10. Quality requirements"))
	d.para(tr("The design tests: what must hold on every implementation. Golden scenarios succeed; red scenarios are refused."))
	d.line(tr("| Test | Subject | Level | Scenario | Given | When | Then |"))
	d.line("|---|---|---|---|---|---|---|")
	for _, t := range tests {
		subject := testSubject(t.Value)
		if na := str(t.Value, "notApplicable"); na != "" {
			d.line("| %s | %s | %s | %s | %s | %s | %s |", t.Key.Value, cell(subject), str(t.Value, "level"), str(t.Value, "scenario"), tr("not applicable"), " ", cell(na))
			continue
		}
		d.line("| %s | %s | %s | %s | %s | %s | %s |", t.Key.Value, cell(subject), str(t.Value, "level"), str(t.Value, "scenario"), cell(str(t.Value, "given")), cell(str(t.Value, "when")), cell(str(t.Value, "then")))
	}
	d.blank()
	d.explainRows(rowsOf(tests))
}

func testSubject(t *yaml.Node) string {
	for _, k := range []string{"operation", "command", "page", "job", "process", "route", "gateway", "workflow"} {
		if v := str(t, k); v != "" {
			return k + " " + v
		}
	}
	if c := str(t, "constraint"); c != "" {
		return str(t, "entity") + tr(" constraint ") + c
	}
	if tn := get(t, "transition"); tn != nil {
		return fmt.Sprintf(tr("%s %s to %s"), str(t, "entity"), str(tn, "from"), str(tn, "to"))
	}
	if r := str(t, "requirement"); r != "" {
		return tr("requirement ") + r
	}
	if e := str(t, "entity"); e != "" {
		return e + tr(" state machine")
	}
	return ""
}

// risks is chapter 11.
func risks(d *doc, root *yaml.Node) {
	if len(pairs(root, "risks")) == 0 {
		return
	}
	d.heading(2, tr("11. Risks"))
	d.para(tr("What can go wrong with the project or the design, what is done against each risk, how it is watched, and the steps to take when it happens."))
	d.risks(root, 3)
}

// glossary is chapter 12.
func glossary(d *doc, root *yaml.Node) {
	terms := pairs(root, "glossary")
	if len(terms) == 0 {
		return
	}
	d.heading(2, tr("12. Glossary"))
	d.line(tr("| Term | Meaning |"))
	d.line("|---|---|")
	for _, t := range terms {
		d.line("| %s | %s |", cell(t.Key.Value), cell(str(t.Value, "definition")))
	}
	d.blank()
	d.explainRows(rowsOf(terms))
}

// requirements is chapter 13: the needs, the requirements with their
// attributes, and the traceability matrix: what satisfies and what
// verifies each requirement.
func requirements(d *doc, root *yaml.Node, impls []Implementation) {
	reqs := pairs(root, "requirements")
	needs := pairs(root, "needs")
	satisfied, verified := traceLinks(root, impls)
	external := map[string]bool{}
	for _, s := range pairs(root, "sources") {
		if str(s.Value, "kind") == "requirement-set" {
			external[str(s.Value, "prefix")] = true
		}
	}
	if len(reqs)+len(needs)+len(satisfied)+len(verified) == 0 {
		return
	}
	d.heading(2, tr("13. Requirements"))
	if len(needs) > 0 {
		d.heading(3, tr("Needs"))
		d.line(tr("| Need | Statement | Stakeholders | Status |"))
		d.line("|---|---|---|---|")
		for _, n := range needs {
			d.line("| %s | %s | %s | %s |", n.Key.Value, cell(str(n.Value, "statement")), cell(strings.Join(strs(n.Value, "stakeholders"), ", ")), cell(str(n.Value, "status")))
		}
		d.blank()
		d.explainRows(rowsOf(needs))
	}
	if len(reqs) > 0 {
		d.heading(3, tr("Requirements"))
		d.line(tr("| Requirement | Statement | Kind | Priority | Status | Verification | Acceptance | Needs |"))
		d.line("|---|---|---|---|---|---|---|---|")
		for _, r := range reqs {
			d.line("| %s | %s | %s | %s | %s | %s | %s | %s |", r.Key.Value, cell(str(r.Value, "statement")), str(r.Value, "kind"), str(r.Value, "priority"), str(r.Value, "status"), cell(str(r.Value, "verification")), cell(strings.Join(strs(r.Value, "acceptance"), " ")), cell(strings.Join(strs(r.Value, "needs"), ", ")))
		}
		d.blank()
		d.explainRows(rowsOf(reqs))
	}
	for _, s := range pairs(root, "sources") {
		if str(s.Value, "kind") == "requirement-set" {
			d.para(fmt.Sprintf(tr("%s: requirements with the prefix %s are in %s."), s.Key.Value, str(s.Value, "prefix"), strings.TrimSpace(str(s.Value, "title"))))
		}
	}
	d.heading(3, tr("Traceability"))
	d.para(tr("What satisfies and what verifies each requirement. An empty cell is a gap."))
	harm := harmColumn(reqs)
	d.line(tr("| Requirement |%s Satisfied by | Verified by |"), harm.header)
	d.line("|---|%s---|---|", harm.rule)
	ids := map[string]bool{}
	for _, r := range reqs {
		ids[r.Key.Value] = true
	}
	for k := range satisfied {
		ids[k] = true
	}
	for k := range verified {
		ids[k] = true
	}
	var held []string
	for _, r := range reqs {
		if h := heldElsewhere(r.Value); h != "" {
			delete(ids, r.Key.Value)
			held = append(held, r.Key.Value+", "+h)
		}
	}
	for _, k := range sortedLinks(ids) {
		d.line("| %s |%s %s | %s |", k, harm.cell(k), cell(strings.Join(unique(satisfied[k]), "; ")), cell(strings.Join(unique(verified[k]), "; ")))
	}
	d.blank()
	if len(held) > 0 {
		d.para(tr("Held elsewhere, fulfilled by another stakeholder's component and so no gap here: ") + strings.Join(held, "; ") + ".")
	}
}

// childLabel builds a reader's name for a nested object: "entities Loan".
func childLabel(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + " " + key
}

func unique(s []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// traceLinks finds, for every requirement ID, the elements that satisfy it
// and the ones that verify it, each named the way a reader finds it:
// "entities Loan", "tests loan-late".
func traceLinks(root *yaml.Node, impls []Implementation) (satisfied, verified map[string][]string) {
	satisfied = map[string][]string{}
	verified = map[string][]string{}
	var walk func(n *yaml.Node, label string)
	walk = func(n *yaml.Node, label string) {
		for _, p := range pairsOf(n) {
			switch p.Key.Value {
			case "satisfies":
				for _, r := range itemsOf(p.Value) {
					satisfied[r.Value] = append(satisfied[r.Value], label)
				}
				continue
			case "verifies":
				for _, r := range itemsOf(p.Value) {
					verified[r.Value] = append(verified[r.Value], label)
				}
				continue
			}
			walk(p.Value, childLabel(label, p.Key.Value))
		}
		for i, it := range itemsOf(n) {
			walk(it, fmt.Sprintf("%s %d", label, i+1))
		}
	}
	walk(root, "")
	for _, i := range impls {
		walk(i.Node, tr("implementation ")+str(get(i.Node, "info"), "title"))
	}
	return satisfied, verified
}

// sensitiveFields lists every entity field with a sensitivity other than
// public, or encrypted at rest: its name, its sensitivity and how it is
// stored.
func sensitiveFields(root *yaml.Node) [][3]string {
	var out [][3]string
	for _, e := range pairs(root, "entities") {
		for _, f := range pairs(e.Value, "properties") {
			sens := str(f.Value, "sensitivity")
			at := str(f.Value, "atRest")
			if (sens == "" || sens == "public") && at == "" {
				continue
			}
			if at != "" && str(f.Value, "lookup") != "" {
				at += tr(", found by ") + str(f.Value, "lookup")
			}
			if sens == "" {
				sens = tr("not stated")
			}
			out = append(out, [3]string{e.Key.Value + "." + f.Key.Value, sens, at})
		}
	}
	return out
}

// cachingText says what a route's caching sends as Cache-Control: no-store,
// or max-age with public or private by the permission and immutable when
// the design says so, as the go-dxlib generator sends it (ADR-216).
func cachingText(permission string, c *yaml.Node) string {
	if str(c, "store") != "true" {
		return "no-store"
	}
	scope := "private"
	if permission == "public" {
		scope = "public"
	}
	text := scope + tr(", max-age=") + str(c, "maxAgeSeconds")
	if str(c, "immutable") == "true" {
		text += tr(", immutable")
	}
	return text
}

// policyText writes a content security policy as its header reads, nonce
// left as the word.
func policyText(csp *yaml.Node) string {
	var parts []string
	for _, dir := range source.Pairs(csp) {
		var values []string
		for _, v := range source.Items(dir.Value) {
			values = append(values, v.Value)
		}
		parts = append(parts, strings.TrimSpace(dir.Key.Value+" "+strings.Join(values, " ")))
	}
	return strings.Join(parts, "; ")
}

// processText says how a process runs, the jobs it runs, the settings it
// reads, the signals and exit statuses it honours, when it is restarted
// and given up, its health and the monitors that watch it (ADR-211).
func processText(p *yaml.Node) string {
	text := tr("Runs ") + runsText(p) + tr("; started and watched by the service manager, acting as no role.")
	if j := strs(p, "jobs"); len(j) > 0 {
		text += tr(" Runs the jobs ") + joinAnd(j) + "."
	}
	if c := strs(p, "configuration"); len(c) > 0 {
		text += tr(" Reads the settings ") + joinAnd(c) + tr(" when it starts.")
	}
	var sigs []string
	for _, sg := range pairs(p, "signals") {
		does := strings.TrimSuffix(strings.TrimSpace(str(sg.Value, "description")), ".")
		if w := str(sg.Value, "within"); w != "" {
			does += tr(", within ") + w
		}
		sigs = append(sigs, sg.Key.Value+": "+does)
	}
	if len(sigs) > 0 {
		text += tr(" On ") + strings.Join(sigs, tr("; on ")) + "."
	}
	var codes []string
	for _, c := range pairs(p, "exitCodes") {
		codes = append(codes, c.Key.Value+tr(" when ")+strings.TrimSuffix(source.Str(c.Value), "."))
	}
	if len(codes) > 0 {
		text += tr(" Exits ") + strings.Join(codes, "; ") + "."
	}
	r := get(p, "restart")
	text += tr(" Started again: ") + restartText(r) + "."
	if e := strs(r, "exceptExitCodes"); len(e) > 0 && str(r, "when") != "never" {
		text += tr(" Never started again after exit ") + joinAnd(e) + "."
	}
	if h := get(p, "health"); h != nil {
		text += tr(" Healthy when ") + strings.TrimSuffix(strings.TrimSpace(str(h, "description")), ".") + "."
	}
	if m := strs(p, "monitors"); len(m) > 0 {
		text += tr(" Watched by ") + joinAnd(m) + "."
	}
	return text
}

// jobDetails writes what starts a job, what it acts as, reads, writes,
// calls and publishes, and how it retries.
func jobDetails(d *doc, root *yaml.Node, j *yaml.Node) {
	trigger := get(j, "trigger")
	var start string
	switch {
	case str(trigger, "schedule") != "":
		start = tr("on the schedule `") + str(trigger, "schedule") + tr("` (UTC)")
	case str(trigger, "every") != "":
		start = tr("every ") + str(trigger, "every")
	default:
		start = tr("for each ") + str(trigger, "consumes") + tr(" it consumes")
	}
	text := tr("Runs ") + start + tr(", as the role ") + str(j, "role") + "."
	if r := strs(j, "reads"); len(r) > 0 {
		text += tr(" Reads ") + joinAnd(r) + "."
	}
	if w := strs(j, "writes"); len(w) > 0 {
		text += tr(" Writes ") + joinAnd(w) + "."
	}
	if calls := calls(j); len(calls) > 0 {
		var parts []string
		for _, c := range calls {
			parts = append(parts, callText(root, c))
		}
		text += tr(" Calls ") + joinAnd(parts) + "."
	}
	if e := strs(j, "emits"); len(e) > 0 {
		text += tr(" Publishes ") + joinAnd(e) + "."
	}
	if r := get(j, "retries"); r != nil {
		after := tr("set aside for a person")
		if str(r, "then") == "discard" {
			after = tr("dropped")
		}
		text += fmt.Sprintf(tr(" A failed item is tried %s times, then %s."), str(r, "limit"), after)
	}
	d.para(text + tr(" Running it twice over the same records changes nothing a second time."))
}

// menuList writes the menu tree as a nested list.
func menuList(d *doc, root *yaml.Node, items []source.Pair, indent string) {
	for _, m := range items {
		if page := str(m.Value, "page"); page != "" {
			perm := str(get(get(root, "pages"), page), "permission")
			d.line(tr("%s- %s: page %s, %s"), indent, str(m.Value, "title"), page, perm)
			continue
		}
		d.line("%s- %s", indent, str(m.Value, "title"))
		menuList(d, root, pairs(m.Value, "items"), indent+"  ")
	}
}

// menuRows makes the rows of the menu's entries at every depth, each
// labelled with the titles on the way to it, as "Members › All members".
func menuRows(items []source.Pair, above string) []row {
	var out []row
	for _, m := range items {
		label := str(m.Value, "title")
		if label == "" {
			label = m.Key.Value
		}
		if above != "" {
			label = above + " › " + label
		}
		out = append(out, row{label, m.Value})
		out = append(out, menuRows(pairs(m.Value, "items"), label)...)
	}
	return out
}

// viewRowsTarget is the entity whose records a view's rows are, or the
// relation's name when it does not resolve.
func viewRowsTarget(root *yaml.Node, entity, relation string) string {
	if t := str(get(get(get(get(root, "entities"), entity), "relations"), relation), "target"); t != "" {
		return t
	}
	return relation
}

// viewPathField follows a view's path from an entity through its relations
// to the field it ends in, or nil, and says whether a relation on the way
// may have no record: its via field is not required, or may be null.
func viewPathField(root *yaml.Node, entity, path string) (*yaml.Node, bool) {
	hops := strings.Split(path, ".")
	cur := get(get(root, "entities"), entity)
	optional := false
	for _, hop := range hops[:len(hops)-1] {
		rel := get(get(cur, "relations"), hop)
		via := str(rel, "via")
		if !contains(strs(cur, "required"), via) || strings.Contains(typeText(get(get(cur, "properties"), via)), "or null") {
			optional = true
		}
		cur = get(get(root, "entities"), str(rel, "target"))
	}
	return get(get(cur, "properties"), hops[len(hops)-1]), optional
}

// wcagCriteria are the WCAG 2.2 success criteria a user interface built
// from a specification meets, with who meets each: the design, checked by
// the validator or not, the generator, or a person. A function, so that
// the texts are given in the language in use when a document is written.
func wcagCriteria() []struct{ id, name, level, who, how string } {
	return []struct{ id, name, level, who, how string }{
		{"1.1.1", tr("Non-text content"), "A", tr("a person"), tr("an image's text alternative is written where the image is chosen")},
		{"1.3.1", tr("Info and relationships"), "A", tr("the generator"), tr("a page's title, its labels and its order become the stack's headings and labelled controls")},
		{"1.4.1", tr("Use of color"), "A", tr("the generator"), tr("a state or a value is shown in text as well as in colour")},
		{"1.4.3", tr("Contrast (minimum)"), "AA", tr("the generator"), tr("the stack's own colours, which a person checks")},
		{"1.4.6", tr("Contrast (enhanced)"), "AAA", tr("the generator"), tr("the stack's own colours, which a person checks")},
		{"1.4.11", tr("Non-text contrast"), "AA", tr("the generator"), tr("the stack's own colours for the parts of controls, which a person checks")},
		{"2.1.1", "Keyboard", "A", tr("the generator"), tr("every action and field is reachable without a pointer")},
		{"2.4.3", tr("Focus order"), "A", tr("the design"), tr("the order of a page's fields and columns is its focus order")},
		{"2.4.6", tr("Headings and labels"), "AA", tr("the design, checked"), tr("every page has a title, every field it shows or filters by a title, and every action a label of its own")},
		{"2.5.8", tr("Target size (minimum)"), "AA", tr("the generator"), tr("every control is at least 24 by 24 CSS pixels")},
		{"3.2.3", tr("Consistent navigation"), "AA", tr("the design"), tr("the menu is one tree, the same on every page")},
		{"3.3.1", tr("Error identification"), "A", tr("the design, checked"), tr("every failed state a page declares is a message in a full sentence, shown beside the field it names when it names one")},
		{"3.3.2", tr("Labels or instructions"), "A", tr("the design, checked"), tr("every field a page shows or filters by has a title")},
		{"4.1.2", tr("Name, role, value"), "A", tr("the design, checked, and the generator"), tr("every action has a label of its own; the generator gives each control its role")},
		{"4.1.3", tr("Status messages"), "AA", tr("the design and the generator"), tr("every event's message and every state is text, which the generator announces without moving focus")},
	}
}

// accessibilityTable lists the criteria of the target's level and who
// meets each.
func accessibilityTable(d *doc, a *yaml.Node, pairs bool) {
	level := str(a, "level")
	d.heading(3, tr("Accessibility"))
	d.para(tr("The target is ") + str(a, "standard") + tr(" at level ") + level + tr(". Of its criteria, these are settled in the design or left to the generator, as the table says; the validator checks those marked checked, and every other criterion of the level is a person's to check at commissioning."))
	d.line(tr("| Criterion | Level | Met by | How |"))
	d.line("|---|---|---|---|")
	for _, c := range wcagCriteria() {
		if len(c.level) > len(level) {
			continue
		}
		who, how := c.who, c.how
		if pairs && (c.id == "1.4.3" || c.id == "1.4.6" || c.id == "1.4.11") {
			who, how = tr("the design, checked"), tr("every pair of colours the theme declares has the contrast its use asks for, in every mode")
		}
		d.line("| %s %s | %s | %s | %s |", c.id, c.name, c.level, who, how)
	}
	d.blank()
}

// tokenText writes a token's value as a reader reads it: a colour as its
// hex, a dimension or a duration with its unit, an alias as the token it
// names.
func tokenText(v *yaml.Node) string {
	if v == nil {
		return ""
	}
	if v.Kind == yaml.ScalarNode && strings.HasPrefix(v.Value, "{") && strings.HasSuffix(v.Value, "}") {
		return tr("same as ") + strings.Trim(v.Value, "{}")
	}
	if cs := items(v, "components"); len(cs) == 3 {
		var hex strings.Builder
		hex.WriteString("#")
		for _, c := range cs {
			f, err := strconv.ParseFloat(c.Value, 64)
			if err != nil {
				return ""
			}
			fmt.Fprintf(&hex, "%02x", int(math.Round(f*255)))
		}
		return hex.String()
	}
	if u := str(v, "unit"); u != "" {
		return str(v, "value") + u
	}
	if v.Kind == yaml.SequenceNode {
		var names []string
		for _, n := range v.Content {
			names = append(names, n.Value)
		}
		return strings.Join(names, ", ")
	}
	return v.Value
}

// themeTables lists the theme's tokens with their value in each mode, and
// its pairs of colours with their contrast in each.
func themeTables(d *doc, root *yaml.Node) {
	theme := get(root, "theme")
	d.heading(3, tr("Theme"))
	var rows []string
	var walk func(group *yaml.Node, prefix, typ string)
	walk = func(group *yaml.Node, prefix, typ string) {
		if t := str(group, "$type"); t != "" {
			typ = t
		}
		for _, p := range pairsOf(group) {
			if strings.HasPrefix(p.Key.Value, "$") {
				continue
			}
			path := strings.TrimPrefix(prefix+"."+p.Key.Value, ".")
			if get(p.Value, "$value") == nil {
				walk(p.Value, path, typ)
				continue
			}
			t := typ
			if own := str(p.Value, "$type"); own != "" {
				t = own
			}
			row := fmt.Sprintf("| %s | %s | %s |", path, t, cell(tokenText(get(p.Value, "$value"))))
			for _, m := range pairs(theme, "modes") {
				row += " " + cell(tokenText(get(m.Value, path))) + " |"
			}
			rows = append(rows, row)
		}
	}
	walk(get(theme, "tokens"), "", "")
	modes := pairs(theme, "modes")
	head, rule := tr("| Token | Type | Value |"), "|---|---|---|"
	for _, m := range modes {
		head += " " + m.Key.Value + " |"
		rule += "---|"
	}
	d.para(tr("The design tokens, in the format of the W3C Design Tokens Community Group. A mode's column shows the value it gives a token, and is empty where the token keeps its own."))
	d.line("%s", head)
	d.line("%s", rule)
	for _, r := range rows {
		d.line("%s", r)
	}
	d.blank()
	contrasts, modeNames := validate.ThemeContrasts(root)
	if len(contrasts) == 0 {
		return
	}
	head, rule = tr("| Text | Background | Use | Contrast |"), "|---|---|---|---|"
	for _, m := range modeNames {
		head += " " + m + " |"
		rule += "---|"
	}
	d.para(tr("The pairs of colours shown together, with their contrast in each mode:"))
	d.line("%s", head)
	d.line("%s", rule)
	for _, p := range contrasts {
		row := fmt.Sprintf("| %s | %s | %s |", p.Text, p.Background, p.Use)
		for _, r := range p.Ratios {
			row += " " + r + " |"
		}
		d.line("%s", row)
	}
	d.blank()
}

// childRowsText is what the child rows of a form add to its row of the
// pages table: each relation's title, fields, maximum and whether the
// loaded rows are locked.
func childRowsText(pg *yaml.Node) string {
	var b strings.Builder
	for _, row := range items(pg, "childRows") {
		fmt.Fprintf(&b, tr("; %s, rows of %s: %s"), str(row, "title"), str(row, "relation"), strings.Join(strs(row, "fields"), ", "))
		if max := num(row, "maximum"); max != "" {
			b.WriteString(tr(", at most ") + max)
		}
		if str(row, "lockLoadedRows") == "true" {
			b.WriteString(tr(", the loaded rows locked"))
		}
	}
	return b.String()
}

// roleCombinations lists the smallest combinations of roles that together
// grant cardinality or more of a set's permissions, counting what their
// permissions imply, in the order the roles
// are declared: a combination is left out when a smaller one inside it
// already reaches the set. Only roles that grant one of the set take part,
// and no smallest combination has more roles than the cardinality.
func roleCombinations(root *yaml.Node, perms []string, cardinality int) [][]string {
	inSet := map[string]bool{}
	for _, p := range perms {
		inSet[p] = true
	}
	type holder struct {
		name  string
		grant map[string]bool
	}
	var roles []holder
	for _, r := range pairs(root, "roles") {
		g := map[string]bool{}
		for p := range roleHolds(root, r.Value) {
			if inSet[p] {
				g[p] = true
			}
		}
		if len(g) > 0 {
			roles = append(roles, holder{r.Key.Value, g})
		}
	}
	var found [][]int
	var pick func(start int, chosen []int, size int)
	contains := func(big, small []int) bool {
		for _, s := range small {
			hit := false
			for _, b := range big {
				hit = hit || b == s
			}
			if !hit {
				return false
			}
		}
		return true
	}
	pick = func(start int, chosen []int, size int) {
		if len(chosen) == size {
			union := map[string]bool{}
			for _, i := range chosen {
				for p := range roles[i].grant {
					union[p] = true
				}
			}
			if len(union) < cardinality {
				return
			}
			for _, f := range found {
				if contains(chosen, f) {
					return
				}
			}
			found = append(found, append([]int(nil), chosen...))
			return
		}
		for i := start; i < len(roles); i++ {
			pick(i+1, append(chosen, i), size)
		}
	}
	for size := 1; size <= cardinality && size <= len(roles); size++ {
		pick(0, nil, size)
	}
	var out [][]string
	for _, f := range found {
		var names []string
		for _, i := range f {
			names = append(names, roles[i].name)
		}
		out = append(out, names)
	}
	return out
}

// workflowDetails writes what starts a workflow, where its request waits,
// the four-eyes rule every approval keeps, the pages that ask for it and
// list what waits, and the messages it publishes when it ends.
func workflowDetails(d *doc, root *yaml.Node, name string, w *yaml.Node) {
	text := tr("Starts when ") + d.known(w, "trigger", tr("the trigger"), "workflows", name) + tr(" accepts a request and answers 202; the request waits as ") + d.known(w, "subject", tr("the subject"), "workflows", name) + "."
	if str(w, "subject") != "" {
		text = strings.Replace(text, tr(" waits as "), tr(" waits as a "), 1)
	}
	var approvals []string
	for i, st := range items(w, "steps") {
		if str(st, "kind") == "approval" {
			at := []string{"workflows", name, "steps", fmt.Sprint(i)}
			approvals = append(approvals, fmt.Sprintf(tr("%s (%s, within %s)"), str(st, "name"), d.known(st, "permission", tr("the permission"), at...), d.known(st, "deadline", tr("the deadline"), at...)))
		}
	}
	if len(approvals) > 0 {
		order := ""
		if len(approvals) > 1 {
			order = tr(", in that order,")
		}
		text += tr(" It is approved at ") + joinAnd(approvals) + order + tr(" and a refusal ends it. The person who made the request never approves it.")
	}
	var tasks, decisions, waits, failures, undone []string
	for i, st := range items(w, "steps") {
		at := []string{"workflows", name, "steps", fmt.Sprint(i)}
		switch str(st, "kind") {
		case "task":
			tasks = append(tasks, fmt.Sprintf("%s (%s)", str(st, "name"), d.known(st, "permission", tr("the permission"), at...)))
		case "decision":
			decisions = append(decisions, str(st, "name"))
		case "wait":
			what := str(st, "message")
			switch {
			case str(st, "after") != "":
				what = str(st, "after")
			case str(st, "at") != "":
				what = tr("the moment ") + str(st, "at")
			}
			waits = append(waits, fmt.Sprintf("%s (%s)", str(st, "name"), what))
		case "operation":
			if f := get(st, "onFailure"); f != nil {
				then := tr("the request ends failed")
				if to := str(f, "to"); to != "" {
					then = tr("the request goes on at ") + to
				}
				failures = append(failures, tr(" If ")+str(st, "name")+tr(" fails, ")+then+".")
			}
			if comp := str(st, "compensatedBy"); comp != "" {
				undone = append([]string{fmt.Sprintf(tr("%s by %s"), str(st, "name"), comp)}, undone...)
			}
		}
	}
	if len(decisions) > 0 {
		text += tr(" It is routed by its subject at ") + joinAnd(decisions) + "."
	}
	if len(tasks) > 0 {
		text += tr(" Work is done on it at ") + joinAnd(tasks) + "."
	}
	if len(waits) > 0 {
		text += tr(" It waits at ") + joinAnd(waits) + "."
	}
	text += strings.Join(failures, "")
	if len(undone) > 0 {
		text += tr(" A request that ends refused or failed undoes ") + joinAnd(undone) + tr(", the latest first.")
	}
	var asks, inboxes []string
	for _, p := range pairs(root, "pages") {
		kind := str(p.Value, "kind")
		if str(p.Value, "submit") == str(w, "trigger") && (kind == "form" || kind == "task") {
			asks = append(asks, p.Key.Value)
		}
		if ib := get(p.Value, "inbox"); ib != nil && str(ib, "workflow") == name {
			inboxes = append(inboxes, fmt.Sprintf("%s (%s)", p.Key.Value, str(ib, "step")))
		}
	}
	if len(asks) > 0 {
		text += tr(" It is asked for on ") + joinAnd(asks) + tr(", which says the request waits.")
	}
	if len(inboxes) > 0 {
		text += tr(" What waits is listed on ") + joinAnd(inboxes) + "."
	}
	if emits := strs(w, "emits"); len(emits) > 0 {
		text += tr(" When it ends it publishes ") + joinAnd(emits) + "."
	}
	if get(w, "asIs") != nil {
		text += tr(" This is the to-be: the business runs the as-is, kept under asIs, until the change is done, and the changes document lists what moving to the to-be reaches.")
	}
	d.para(text)
}

// elementRows are the rows of the table of page elements: each picker,
// each action offered by a condition or asking for a reason, each field
// read-only or hidden, each check across a form's fields, and each field
// entered twice.
// blocksText is what a content page shows, in the pages table: each block
// in order, a heading with its level and text, a paragraph, an image with
// its path and a link with its label and where it leads.
func blocksText(page *yaml.Node) string {
	var parts []string
	for _, b := range items(page, "blocks") {
		switch {
		case get(b, "heading") != nil:
			parts = append(parts, tr("heading ")+num(get(b, "heading"), "level")+" "+str(get(b, "heading"), "text"))
		case get(b, "text") != nil:
			parts = append(parts, tr("a paragraph"))
		case get(b, "image") != nil:
			parts = append(parts, tr("image ")+str(get(b, "image"), "path"))
		case get(b, "link") != nil:
			to := str(get(b, "link"), "page")
			if to == "" {
				to = str(get(b, "link"), "href")
			}
			parts = append(parts, tr("link ")+str(get(b, "link"), "label")+tr(" to ")+to)
		}
	}
	return strings.Join(parts, "; ")
}

func elementRows(root *yaml.Node, pages []source.Pair) []string {
	var rows []string
	row := func(page, element, text string) {
		rows = append(rows, fmt.Sprintf("| %s | %s | %s |", page, cell(element), cell(text)))
	}
	for _, p := range pages {
		name, pg := p.Key.Value, p.Value
		ent := get(get(root, "entities"), str(pg, "entity"))
		for _, pk := range pairs(pg, "pickers") {
			text := tr("picked from ") + referenceText(root, str(pk.Value, "source"))
			for _, r := range pairs(ent, "relations") {
				if str(r.Value, "kind") == "many-to-one" && str(r.Value, "via") == pk.Key.Value {
					text = "a " + referenceText(root, str(r.Value, "target")) + tr(", through the relation ") + r.Key.Value + ", " + text
				}
			}
			text += tr(", showing ") + strings.Join(strs(pk.Value, "shows"), ", ")
			var fills []string
			for _, f := range pairs(pk.Value, "fills") {
				fills = append(fills, f.Key.Value+tr(" from ")+f.Value.Value)
			}
			if len(fills) > 0 {
				text += tr("; fills ") + strings.Join(fills, ", ")
			}
			row(name, tr("picker ")+pk.Key.Value, text)
		}
		for _, a := range items(pg, "actions") {
			var parts []string
			if w := str(a, "when"); w != "" {
				parts = append(parts, tr("offered while `")+w+"`")
			}
			if r := str(a, "reason"); r != "" {
				parts = append(parts, tr("its confirmation asks for a reason, sent as ")+r)
			}
			if len(parts) > 0 {
				row(name, tr("action ")+str(a, "label"), strings.Join(parts, "; "))
			}
		}
		for _, f := range pairs(pg, "fieldConditions") {
			var parts []string
			if get(f.Value, "readOnly") != nil {
				parts = append(parts, "read-only")
			}
			if w := str(f.Value, "readOnlyWhen"); w != "" {
				parts = append(parts, tr("read-only while `")+w+"`")
			}
			if w := str(f.Value, "hiddenWhen"); w != "" {
				parts = append(parts, tr("hidden while `")+w+"`")
			}
			row(name, tr("field ")+f.Key.Value, strings.Join(parts, "; "))
		}
		for _, c := range pairs(pg, "checks") {
			text := "`" + str(c.Value, "expression") + tr("`, or it is not sent: ") + str(c.Value, "message")
			if f := str(c.Value, "field"); f != "" {
				text += tr(" (beside ") + f + ")"
			}
			row(name, tr("check ")+c.Key.Value, text)
		}
		for _, f := range strs(pg, "enteredTwice") {
			row(name, tr("field ")+f, tr("entered twice; the second entry is compared and never sent"))
		}
	}
	return rows
}

// callText is a calls entry with its time limit, and for an operation of
// another specification the specification and version, or for one its
// dependency declares, its method and path or channel and message.
func callText(root *yaml.Node, c string) string {
	dep := get(get(root, "dependencies"), calledDependency(c))
	within := tr("within ") + str(dep, "timeout")
	if of := referenceOf(root, c); of != "" {
		within = of + ", " + within
	} else if _, name, ok := strings.Cut(c, "#/operations/"); ok {
		if how := operationHow(get(get(dep, "operations"), name)); how != "" {
			within = how + ", " + within
		}
	}
	return fmt.Sprintf("%s (%s)", c, within)
}

// operationHow is how a dependency's operation is called: its method and
// path, or the channel and message it sends.
func operationHow(op *yaml.Node) string {
	if m := str(op, "method"); m != "" {
		return strings.ToUpper(m) + " " + str(op, "path")
	}
	if ch := str(op, "channel"); ch != "" {
		return ch + "/" + str(op, "message")
	}
	return ""
}

// authText names a dependency's auth in words, with its standard, in the
// language in use.
func authText(auth string) string {
	return map[string]string{
		"apiKey":                  tr("an API key"),
		"basic":                   tr("a user and password (RFC 7617)"),
		"bearer":                  tr("a bearer token (RFC 6750)"),
		"oauth2ClientCredentials": tr("a token got with the client credentials grant (RFC 6749, 4.4)"),
		"mutualTls":               tr("a client certificate (RFC 8705)"),
		"signedRequest":           tr("a signed request"),
	}[auth]
}

// dependencyContract says how this system proves itself to a dependency,
// how often it may call it and the operations it declares (ADR-200).
func dependencyContract(dep *yaml.Node) string {
	var parts []string
	if str(dep, "auth") == "none" {
		parts = append(parts, tr("Is sent no credential."))
	} else if a := str(dep, "auth"); a != "" {
		text := tr("Proves itself by ") + authText(a)
		if c := str(dep, "credential"); c != "" {
			text += tr(", kept in the secret setting ") + c
		}
		parts = append(parts, text+".")
	}
	if r := get(dep, "rate"); r != nil {
		text := tr("At most ") + num(r, "requests") + tr(" calls per ") + str(r, "per")
		if b := num(r, "burst"); b != "" {
			text += ", " + b + tr(" at once above it")
		}
		parts = append(parts, text+".")
	}
	var ops []string
	for _, op := range pairs(dep, "operations") {
		ops = append(ops, op.Key.Value+" ("+operationHow(op.Value)+")")
	}
	if len(ops) > 0 {
		parts = append(parts, tr("Its operations: ")+strings.Join(ops, ", ")+".")
	}
	return strings.Join(parts, " ")
}

// contractText says a call's contract in words (ADR-200), or "" for a
// plain calls entry.
func contractText(item *yaml.Node) string {
	c := str(item, "call")
	if c == "" {
		return ""
	}
	var parts []string
	pairsText := func(key string) string {
		var out []string
		for _, p := range pairs(get(item, "mapping"), key) {
			out = append(out, "`"+p.Key.Value+" = "+p.Value.Value+"`")
		}
		return strings.Join(out, ", ")
	}
	if s := pairsText("send"); s != "" {
		parts = append(parts, tr("it sends ")+s)
	}
	if s := pairsText("receive"); s != "" {
		parts = append(parts, fmt.Sprintf(tr("keeps %s from the answer"), s))
	}
	if k := get(item, "idempotencyKey"); k != nil {
		parts = append(parts, fmt.Sprintf(tr("sends %s as `%s`, so a call made again is told from a new one"), str(k, "header"), str(k, "value")))
	}
	if r := get(item, "retries"); r != nil {
		text := fmt.Sprintf(tr("tries again %s times, %s apart"), num(r, "limit"), str(r, "delay"))
		if str(r, "backoff") == "exponential" {
			text += tr(" and twice that each time")
		}
		on := strs(r, "on")
		if len(on) > 1 {
			on = []string{strings.Join(on[:len(on)-1], ", ") + tr(" or ") + on[len(on)-1]}
		}
		parts = append(parts, text+tr(", on ")+strings.Join(on, ""))
	}
	var errs []string
	for _, p := range pairs(item, "errors") {
		errs = append(errs, fmt.Sprintf(tr("%s as %s"), p.Key.Value, p.Value.Value))
	}
	if len(errs) > 0 {
		parts = append(parts, tr("answers their ")+joinAnd(errs))
	}
	switch str(item, "mode") {
	case "async":
		parts = append(parts, tr("does not wait, and hears back by ")+str(item, "callback"))
	case "fireAndForget":
		parts = append(parts, tr("neither waits nor hears back"))
	}
	if len(parts) == 0 {
		return ""
	}
	return tr("The call to ") + c + ": " + strings.Join(parts, "; ") + "."
}

// mappingExamples writes the worked examples of a call's mapping as a
// table, each with our values, what is sent, their answer and what is
// kept (ADR-207).
func mappingExamples(d *doc, item *yaml.Node) {
	exs := items(get(item, "mapping"), "examples")
	if len(exs) == 0 {
		return
	}
	values := func(ex *yaml.Node, key string) string {
		var out []string
		for _, p := range pairs(ex, key) {
			out = append(out, p.Key.Value+" "+p.Value.Value)
		}
		return cell(strings.Join(out, ", "))
	}
	d.line(tr("| Worked example of the call to %s | Inputs | Sent | Answer | Kept | Note |"), str(item, "call"))
	d.line("|---|---|---|---|---|---|")
	for _, ex := range exs {
		d.line("| %s | %s | %s | %s | %s | %s |", cell(str(ex, "name")), values(ex, "inputs"), values(ex, "sent"), values(ex, "answer"), values(ex, "kept"), cell(str(ex, "note")))
	}
	d.blank()
}

// proofText says how a client proves its identity, in words.
func proofText(proof *yaml.Node) string {
	switch str(proof, "kind") {
	case "signedRequest":
		return tr("a signed request (RFC 9421), ") + str(proof, "algorithm") + tr(" over ") + strings.Join(strs(proof, "covers"), ", ")
	case "mutualTls":
		return tr("its client certificate (RFC 8705)")
	case "":
		return tr("none: a public client, whose name in a token is the issuer's word")
	}
	return str(proof, "kind")
}

// acceptedTokenOf is the token an operation accepts: the one it names; on
// an operation only clients call, the token the first listed client with
// a token proof presents, or "" when none does; else the default, or "".
func acceptedTokenOf(root, op *yaml.Node) string {
	if name := str(op, "token"); name != "" {
		return name
	}
	if callers := strs(op, "callers"); len(callers) > 0 && !slices.Contains(callers, "people") {
		for _, c := range callers {
			proof := source.Child(source.Child(source.Child(root, "clients"), c), "proof")
			if str(proof, "kind") == "token" && str(proof, "token") != "" {
				return str(proof, "token")
			}
		}
		return ""
	}
	for _, t := range pairs(root, "tokens") {
		if str(t.Value, "default") == "true" {
			return t.Key.Value
		}
	}
	return ""
}

// callChain draws every operation's via as a flowchart: each service
// that calls it on a person's behalf, with the token on the arrow; a
// client of the identity module is drawn by its name.
func callChain(root *yaml.Node) string {
	var b strings.Builder
	var callers, ops classes
	for _, o := range operations(root) {
		for _, caller := range strs(o.node, "via") {
			if _, ptr, ok := strings.Cut(caller, "#"); ok {
				caller = strings.TrimPrefix(ptr, tr("/clients/"))
			}
			fmt.Fprintf(&b, "    %s -->|%s| %s\n", mermaidID(caller), acceptedTokenOf(root, o.node), o.id)
			callers.add(mermaidID(caller), "external")
			ops.add(o.id, "operation")
		}
	}
	if b.Len() == 0 {
		return ""
	}
	for _, id := range ops.nodes["operation"] {
		if !callers.seen[id] {
			callers.add(id, "operation")
		}
	}
	return tr("flowchart LR\n") + b.String() + callers.String()
}

// chainsDiagram draws the chains the induction found: the person at the
// edge, then each hop as module and operation, each arrow with the token
// the next hop accepts and the proof the caller presents.
func chainsDiagram(chains []Chain) string {
	var b strings.Builder
	var cl classes
	seen := map[string]bool{}
	line := func(s string) {
		if !seen[s] {
			seen[s] = true
			b.WriteString(s)
		}
	}
	for _, c := range chains {
		if len(c.Hops) < 2 {
			continue
		}
		node := func(h Hop) string {
			return fmt.Sprintf("%s[\"%s %s\"]", mermaidID(h.Module+"_"+h.Operation), h.Module, h.Operation)
		}
		line(fmt.Sprintf(tr("    person([\"a person\"]) -->|%s| %s\n"), c.Hops[0].Token, node(c.Hops[0])))
		cl.add("person", "person")
		for _, h := range c.Hops {
			cl.add(mermaidID(h.Module+"_"+h.Operation), "operation")
		}
		for i := 1; i < len(c.Hops); i++ {
			label := c.Hops[i].Token
			if p := c.Hops[i-1].Proof; p != "" {
				label += ", " + p
			}
			line(fmt.Sprintf("    %s -->|%s| %s\n", node(c.Hops[i-1]), label, node(c.Hops[i])))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return tr("flowchart LR\n") + b.String() + cl.String()
}
