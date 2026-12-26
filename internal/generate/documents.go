package generate

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/semver"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/validate"
)

type sourcePair = source.Pair

// Document writes the document of a target from a specification and its
// implementation files. ok is false for a target this package does not
// write.
func Document(target string, root *yaml.Node, relRoot string, impls []Implementation, state *State) (text string, ok bool) {
	var write func() string
	switch target {
	case "intent":
		write = func() string { return Intent(root, relRoot, impls, state) }
	case "brd":
		write = func() string { return BRD(root, relRoot, impls, state) }
	case "risks":
		write = func() string { return Risks(root, relRoot, impls, state) }
	case "techspec":
		write = func() string { return Techspec(root, relRoot, impls, state) }
	case "requirements":
		write = func() string { return Requirements(root, relRoot, impls, state) }
	case "testplan":
		write = func() string { return Testplan(root, relRoot, impls, state) }
	case "traceability":
		write = func() string { return Traceability(root, relRoot, impls, state) }
	case "deployment":
		write = func() string { return DeploymentGuide(root, relRoot, impls, state) }
	case "commissioning":
		write = func() string { return Commissioning(root, relRoot, impls, state) }
	case "handover":
		write = func() string { return Handover(root, relRoot, impls, state) }
	case "manual":
		write = func() string { return Manual(root, relRoot, impls, state) }
	case "operations":
		write = func() string { return Operations(root, relRoot, impls, state) }
	case "questions":
		return Questions(root, relRoot, impls, state), true
	case "comparison":
		write = func() string { return Comparison(root, relRoot, impls, state) }
	case "changes":
		return Changes(root, relRoot, impls, state), true
	case "releases":
		return Releases(root, relRoot, state), true
	case "communications":
		return Communications(root, relRoot, state), true
	case "timeline":
		return Timeline(root, relRoot, state), true
	case "testruns":
		return TestRuns(root, relRoot, state), true
	case "progress":
		return Progress(root, relRoot, state), true
	case "html":
		return Site(root, relRoot, impls, state), true
	default:
		return "", false
	}
	return place(state, write), true
}

// DocumentName is the file a target writes in the folder it owns.
func DocumentName(target string) string {
	if target == "html" {
		return "index.html"
	}
	return target + ".md"
}

// countText is "1 thing" or "n things".
func countText(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Requirements writes the requirements specification: the stakeholders,
// their needs, and the requirements with every attribute, in the order of
// a requirements specification of ISO/IEC/IEEE 29148.
func Requirements(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("requirements", root, relRoot, impls, state)
	info := get(root, "info")
	reqs := pairs(root, "requirements")
	needs := pairs(root, "needs")
	d.line(tr("# %s: requirements specification"), str(info, "title"))
	d.blank()
	d.para(fmt.Sprintf(tr("Version %s of the specification: %s, %s and %s. The order follows the requirements specification of ISO/IEC/IEEE 29148: who has a stake, what they need, then each requirement with its attributes."),
		str(info, "version"), countText(len(pairs(root, "stakeholders")), tr("stakeholder"), tr("stakeholders")), countText(len(needs), tr("need"), tr("needs")), countText(len(reqs), tr("requirement"), tr("requirements"))))
	d.draftNotice("requirements")

	d.section(tr("Purpose and scope"))
	d.para(str(info, "description"))
	if owners := strs(info, "owners"); len(owners) > 0 {
		d.para(tr("Owners: ") + strings.Join(owners, ", ") + ".")
	}

	if sh := pairs(root, "stakeholders"); len(sh) > 0 {
		d.section(tr("Stakeholders"))
		d.line(tr("| Stakeholder | Who they are | Concerns |"))
		d.line("|---|---|---|")
		for _, s := range sh {
			d.line("| %s | %s | %s |", s.Key.Value, cell(str(s.Value, "description")), cell(joinSentences(strs(s.Value, "concerns"))))
		}
		d.blank()
		d.explainRows(rowsOf(sh))
	}

	if len(needs) > 0 {
		refinedBy := map[string][]string{}
		for _, r := range reqs {
			for _, n := range strs(r.Value, "needs") {
				refinedBy[n] = append(refinedBy[n], r.Key.Value)
			}
		}
		d.section(tr("Needs"))
		d.para(tr("What the stakeholders said they need, before it was shaped into requirements, and the requirements that refine each need."))
		d.line(tr("| Need | Statement | Stakeholders | Status | Refined by |"))
		d.line("|---|---|---|---|---|")
		for _, n := range needs {
			d.line("| %s | %s | %s | %s | %s |", n.Key.Value, cell(str(n.Value, "statement")), cell(strings.Join(strs(n.Value, "stakeholders"), ", ")), cell(str(n.Value, "status")), cell(strings.Join(refinedBy[n.Key.Value], ", ")))
		}
		d.blank()
		d.explainRows(rowsOf(needs))
	}

	if len(reqs) > 0 {
		d.section(tr("Requirements"))
		d.line(tr("| Requirement | Kind | Priority | Status | Statement |"))
		d.line("|---|---|---|---|---|")
		for _, r := range reqs {
			d.line("| %s | %s | %s | %s | %s |", r.Key.Value, str(r.Value, "kind"), str(r.Value, "priority"), str(r.Value, "status"), cell(str(r.Value, "statement")))
		}
		d.blank()
		for _, r := range reqs {
			d.heading(3, r.Key.Value)
			d.para(str(r.Value, "statement"))
			var attrs []string
			for _, a := range []struct{ label, key string }{{"Kind", "kind"}, {"priority", "priority"}, {"status", "status"}} {
				if v := str(r.Value, a.key); v != "" {
					attrs = append(attrs, tr(a.label)+": "+v)
				}
			}
			if len(attrs) > 0 {
				attrs[0] = strings.ToUpper(attrs[0][:1]) + attrs[0][1:]
			}
			if v := str(r.Value, "verification"); v != "" {
				attrs = append(attrs, tr("verified by ")+v)
			}
			if n := strs(r.Value, "needs"); len(n) > 0 {
				attrs = append(attrs, tr("refines ")+strings.Join(n, ", "))
			}
			if h := strs(r.Value, "harm"); len(h) > 0 {
				attrs = append(attrs, tr("harm if not met: ")+strings.Join(h, ", "))
			}
			if held := heldElsewhere(r.Value); held != "" {
				attrs = append(attrs, held)
			}
			if len(attrs) > 0 {
				d.para(strings.Join(attrs, "; ") + ".")
			}
			if acc := strs(r.Value, "acceptance"); len(acc) > 0 {
				d.line(tr("Acceptance criteria:"))
				d.blank()
				for _, a := range acc {
					d.line("- %s", oneParagraph(a))
				}
				d.blank()
			} else {
				d.para(tr("No acceptance criteria yet."))
			}
			d.explain(r.Value)
		}
	}

	if len(pairs(root, "scenarios")) > 0 {
		d.section(tr("Scenarios"))
		d.para(tr("Cases told as a sequence across the operations, requirements, entity changes and tests the design defines, grouped by topic (ADR-251); a step with a condition is an alternative or failure branch of the steps before it."))
		d.scenarios(root, 3)
	}

	if cons := pairs(root, "constraints"); len(cons) > 0 {
		d.section(tr("Constraints"))
		d.line(tr("| Constraint | Kind | Statement |"))
		d.line("|---|---|---|")
		for _, c := range cons {
			d.line("| %s | %s | %s |", c.Key.Value, str(c.Value, "kind"), cell(str(c.Value, "statement")))
		}
		d.blank()
		d.explainRows(rowsOf(cons))
	}
	if as := pairs(root, "assumptions"); len(as) > 0 {
		d.section(tr("Assumptions"))
		d.line(tr("| Assumption | Statement |"))
		d.line("|---|---|")
		for _, a := range as {
			d.line("| %s | %s |", a.Key.Value, cell(str(a.Value, "statement")))
		}
		d.blank()
		d.explainRows(rowsOf(as))
	}
	if len(pairs(root, "risks")) > 0 {
		d.section(tr("Risks"))
		d.para(tr("What can go wrong with the project or the design, what is done against each risk, how it is watched, and the steps to take when it happens."))
		d.risks(root, 3)
	}
	if terms := pairs(root, "glossary"); len(terms) > 0 {
		d.section(tr("Glossary"))
		d.line(tr("| Term | Meaning |"))
		d.line("|---|---|")
		for _, t := range terms {
			d.line("| %s | %s |", cell(t.Key.Value), cell(str(t.Value, "definition")))
		}
		d.blank()
		d.explainRows(rowsOf(terms))
	}
	var sets []string
	for _, s := range pairs(root, "sources") {
		if str(s.Value, "kind") == "requirement-set" {
			sets = append(sets, fmt.Sprintf(tr("Requirements with the prefix %s are in %s."), str(s.Value, "prefix"), strings.TrimSpace(str(s.Value, "title"))))
		}
	}
	if len(sets) > 0 {
		d.section(tr("Requirements kept elsewhere"))
		d.para(strings.Join(sets, " "))
	}
	d.sourcesIndex(tr("Sources"))
	return d.String()
}

// Testplan writes the test plan and the test case specifications: the
// levels, how each implementation runs the tests, then every design test
// grouped by its subject, then the derived cases left out.
func Testplan(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("testplan", root, relRoot, impls, state)
	info := get(root, "info")
	tests := pairs(root, "tests")
	golden, red, na := 0, 0, 0
	var order []string
	bySubject := map[string][]row{}
	for _, t := range tests {
		switch {
		case str(t.Value, "notApplicable") != "":
			na++
		case str(t.Value, "scenario") == "red":
			red++
		default:
			golden++
		}
		s := testSubject(t.Value)
		if s == "" {
			s = tr("other")
		}
		if bySubject[s] == nil {
			order = append(order, s)
		}
		bySubject[s] = append(bySubject[s], row{t.Key.Value, t.Value})
	}
	d.line(tr("# %s: test plan"), str(info, "title"))
	d.blank()
	d.para(fmt.Sprintf(tr("Version %s of the specification: %s, %d golden and %d red, about %s. Golden tests show a path that succeeds, red tests a path that is refused. The test cases follow the test case specification of ISO/IEC/IEEE 29119-3."),
		str(info, "version"), countText(len(tests), tr("design test"), tr("design tests")), golden, red, countText(len(order), tr("subject"), tr("subjects"))))
	d.draftNotice("testplan")
	if na > 0 {
		d.para(fmt.Sprintf(tr("%s marked not applicable, with the reason."), countText(na, tr("test is"), tr("tests are"))))
	}
	// The count is the tests target's, so it is shown only where an
	// implementation file declares that target.
	var bodies share
	if implementsTests(impls) {
		bodies = bodyShare(tests)
	}
	if applies := len(tests) - na; applies > 0 && len(bodies.kinds) > 0 {
		d.para(fmt.Sprintf(tr("Of the %s that apply, the tests target writes %d with their bodies, from their input and expected outcome, and %d with a body written by hand (section 1)."),
			countText(applies, tr("test"), tr("tests")), bodies.generated, applies-bodies.generated))
	}

	d.section(tr("Levels and how the tests run"))
	levels := map[string]int{}
	for _, t := range tests {
		levels[str(t.Value, "level")]++
	}
	d.line(tr("| Level | Design tests |"))
	d.line("|---|---|")
	for _, l := range sortedKeys(levels) {
		d.line("| %s | %d |", cell(l), levels[l])
	}
	d.blank()
	d.para(tr("System and acceptance tests are design tests, written in the specification and run by every implementation. Unit and integration tests belong to one implementation and are listed with it below."))
	if len(bodies.kinds) > 0 {
		d.line(tr("| Subject | Design tests | Body generated | Body written by hand |"))
		d.line("|---|---|---|---|")
		for _, k := range bodies.kinds {
			c := bodies.byKind[k]
			d.line("| %s | %d | %d | %d |", k, c[0]+c[1], c[0], c[1])
		}
		d.blank()
		d.para(tr("The tests target writes a test's body when the test is about an operation, a command or a page and gives its `input` or `expect`: the call, and the checks of what it answers. Every other test is generated with its given, when and then and a body written by hand beside the generated file. `specarch derive --fill` adds the fixture, input and expect the design fixes to the operation and command tests that have none; it drafts no call for a page or any other subject."))
	}
	for _, i := range impls {
		testing := get(i.Node, "testing")
		if testing == nil {
			continue
		}
		d.heading(3, tr("Implementation: ")+str(get(i.Node, "info"), "title"))
		d.para(fmt.Sprintf(tr("Framework: %s. Run: `%s`."), str(testing, "framework"), str(testing, "run")))
		d.line(tr("| Suite | Level | Runs | Command |"))
		d.line("|---|---|---|---|")
		for _, s := range pairs(testing, "suites") {
			d.line("| %s | %s | %s | `%s` |", s.Key.Value, str(s.Value, "level"), cell(suiteRuns(s.Value)), cell(str(s.Value, "run")))
		}
		d.blank()
		d.explainRows(pairRows(testing, "suites"))
	}

	if len(tests) > 0 {
		d.section(tr("Test cases"))
		for _, s := range order {
			d.heading(3, strings.ToUpper(s[:1])+s[1:])
			for _, t := range bySubject[s] {
				d.heading(4, t.label)
				attrs := []string{tr("Scenario: ") + str(t.node, "scenario"), tr("level: ") + str(t.node, "level")}
				if cov := strs(t.node, "covers"); len(cov) > 0 {
					attrs = append(attrs, tr("covers ")+strings.Join(cov, ", "))
				}
				if v := strs(t.node, "verifies"); len(v) > 0 {
					attrs = append(attrs, tr("verifies ")+strings.Join(v, ", "))
				}
				d.para(strings.Join(attrs, "; ") + ".")
				if reason := str(t.node, "notApplicable"); reason != "" {
					d.para(tr("Not applicable: ") + oneParagraph(reason))
				} else {
					d.line(tr("- Given: %s"), oneParagraph(str(t.node, "given")))
					d.line(tr("- When: %s"), oneParagraph(str(t.node, "when")))
					d.line(tr("- Then: %s"), oneParagraph(str(t.node, "then")))
					d.blank()
				}
				d.explain(t.node)
			}
		}
	}
	requirementsByRelease(d, root, tests)
	testsByPackage(d, tests, state)
	stateMachines(d, root, state)
	if state != nil && len(state.LeftOut) > 0 {
		d.section(tr("Derived cases left out"))
		d.para(fmt.Sprintf(tr("%s the design implies %s no test and %s not written by default: none is about a subject that satisfies a requirement with a harm, none is a case nobody exercises by hand (a failing dependency, two writers on one record), and none is a mistake users make often. Writing a test that covers one removes it from this list."),
			countText(len(state.LeftOut), tr("case"), tr("cases")), map[bool]string{true: "has", false: "have"}[len(state.LeftOut) == 1], map[bool]string{true: "is", false: "are"}[len(state.LeftOut) == 1]))
		d.line(tr("| Subject | Case | Scenario | Why it is left out |"))
		d.line("|---|---|---|---|")
		for _, c := range state.LeftOut {
			d.line("| %s | %s | %s | %s |", cell(c.Subject), cell(c.Case), c.Scenario, cell(c.Reason))
		}
		d.blank()
	}
	if len(pairs(root, "checks")) > 0 {
		d.para(tr("The checks run on the installed system before it is handed over are in the commissioning procedure."))
	}
	d.sourcesIndex(tr("Sources"))
	return d.String()
}

// share is how many tests the tests target writes with their bodies,
// overall and by the kind of their subject, in the order of the kinds.
type share struct {
	generated int
	kinds     []string
	byKind    map[string]*[2]int // generated, written by hand
}

// implementsTests reports whether an implementation file declares the
// tests target.
func implementsTests(impls []Implementation) bool {
	for _, i := range impls {
		if get(get(i.Node, "targets"), "tests") != nil {
			return true
		}
	}
	return false
}

// bodyShare counts the tests that apply by whether the tests target
// writes their bodies: a test of an operation, a command or a page that
// gives input or expect, as specarch-gen-tests-go and its siblings read it.
func bodyShare(tests []sourcePair) share {
	sh := share{byKind: map[string]*[2]int{}}
	for _, t := range tests {
		if str(t.Value, "notApplicable") != "" {
			continue
		}
		kind := tr("other")
		for _, k := range []string{"operation", "command", "page", "job", "process", "route", "gateway", "workflow", "flow", "requirement", "constraint", "transition", "entity"} {
			if get(t.Value, k) != nil {
				kind = k
				break
			}
		}
		if sh.byKind[kind] == nil {
			sh.byKind[kind] = &[2]int{}
			sh.kinds = append(sh.kinds, kind)
		}
		called := kind == "operation" || kind == "command" || kind == "page"
		if called && (get(t.Value, "input") != nil || get(t.Value, "expect") != nil) {
			sh.generated++
			sh.byKind[kind][0]++
		} else {
			sh.byKind[kind][1]++
		}
	}
	slices.Sort(sh.kinds)
	return sh
}

// requirementsByRelease groups the requirements by the release each is
// meant for, oldest release first, with the design tests that verify
// each, when any requirement names a release.
func requirementsByRelease(d *doc, root *yaml.Node, tests []sourcePair) {
	reqs := pairs(root, "requirements")
	byRelease := map[string][]sourcePair{}
	var none []sourcePair
	for _, r := range reqs {
		if v := str(r.Value, "release"); v != "" {
			byRelease[v] = append(byRelease[v], r)
		} else {
			none = append(none, r)
		}
	}
	if len(byRelease) == 0 {
		return
	}
	versions := sortedKeys(byRelease)
	slices.SortStableFunc(versions, func(a, b string) int {
		va, okA := semver.Parse(a)
		vb, okB := semver.Parse(b)
		if !okA || !okB {
			return strings.Compare(a, b)
		}
		return semver.Compare(va, vb)
	})
	verifiedBy := map[string][]string{}
	for _, t := range tests {
		for _, id := range strs(t.Value, "verifies") {
			verifiedBy[id] = append(verifiedBy[id], t.Key.Value)
		}
	}
	d.section(tr("Requirements by release"))
	d.para(countText(len(reqs)-len(none), tr("requirement names the release it is"), tr("requirements name the release they are")) +
		tr(" meant for. Each release lists its requirements and the design tests that verify them, so a release is tested with its own scope."))
	group := func(title string, rs []sourcePair) {
		d.heading(3, title)
		d.line(tr("| Requirement | Priority | Verified by |"))
		d.line("|---|---|---|")
		for _, r := range rs {
			by := tr("none")
			if t := verifiedBy[r.Key.Value]; len(t) > 0 {
				by = strings.Join(t, ", ")
			}
			d.line("| %s | %s | %s |", r.Key.Value, cell(str(r.Value, "priority")), cell(by))
		}
		d.blank()
	}
	for _, v := range versions {
		group(tr("Release ")+v, byRelease[v])
	}
	if len(none) > 0 {
		group(tr("No release named"), none)
	}
}

// harmCol is the Harm column of a traceability matrix, there only when a
// requirement names a harm.
type harmCol struct {
	header, rule string
	harm         map[string][]string
}

func harmColumn(reqs []sourcePair) harmCol {
	h := harmCol{harm: map[string][]string{}}
	for _, r := range reqs {
		if v := strs(r.Value, "harm"); len(v) > 0 {
			h.harm[r.Key.Value] = v
			h.header, h.rule = tr(" Harm |"), "---|"
		}
	}
	return h
}

// cell is the requirement's cell with its separator, or "" without the
// column.
func (h harmCol) cell(id string) string {
	if h.header == "" {
		return ""
	}
	return " " + cell(strings.Join(h.harm[id], ", ")) + " |"
}

// suiteRuns says which tests a suite runs.
func suiteRuns(s *yaml.Node) string {
	if names := strs(s, "designTests"); len(names) > 0 {
		return tr("design tests ") + strings.Join(names, ", ")
	}
	var of []string
	for _, subj := range items(s, "designTestsOf") {
		for _, p := range pairsOf(subj) {
			of = append(of, p.Key.Value+" "+p.Value.Value)
		}
	}
	if len(of) > 0 {
		return tr("every design test of ") + strings.Join(of, ", ")
	}
	return tr("tests of this implementation only")
}

// Traceability writes the traceability matrix from needs through
// requirements to what satisfies and verifies them, and lists the gaps. It
// names elements by ID only; their Insights are in the documents that
// describe them.
func Traceability(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("traceability", root, relRoot, impls, state)
	info := get(root, "info")
	reqs := pairs(root, "requirements")
	needs := pairs(root, "needs")
	satisfied, verified := traceLinks(root, impls)

	refinedBy := map[string][]string{}
	for _, r := range reqs {
		for _, n := range strs(r.Value, "needs") {
			refinedBy[n] = append(refinedBy[n], r.Key.Value)
		}
	}
	hasDesign := false
	for _, s := range []string{"enums", "entities", "views", "permissions", "roles", "separationOfDuties", "session", "middlewares", "paths", "commands", "channels", "dependencies", "jobs", "processes", "workflows", "errors", "pages", "algorithms", "decisions"} {
		if get(root, s) != nil {
			hasDesign = true
		}
	}
	hasTests := len(pairs(root, "tests")) > 0 || len(pairs(root, "checks")) > 0 || len(pairs(root, "monitors")) > 0
	var unrefined, noAcceptance, unsatisfied, unverified []string
	var held []sourcePair
	for _, n := range needs {
		if str(n.Value, "status") != "rejected" && len(refinedBy[n.Key.Value]) == 0 {
			unrefined = append(unrefined, n.Key.Value)
		}
	}
	for _, r := range reqs {
		id := r.Key.Value
		if s := str(r.Value, "status"); s == "rejected" || s == "retired" {
			continue
		}
		if get(r.Value, "acceptance") == nil {
			noAcceptance = append(noAcceptance, id)
		}
		if heldElsewhere(r.Value) != "" {
			held = append(held, r)
			continue
		}
		if hasDesign && len(satisfied[id]) == 0 {
			unsatisfied = append(unsatisfied, id)
		}
		if hasTests && len(verified[id]) == 0 {
			unverified = append(unverified, id)
		}
	}
	uncovered := validate.UncoveredMust(root)
	gaps := len(unrefined) + len(noAcceptance) + len(unsatisfied) + len(unverified) + len(uncovered)

	d.line(tr("# %s: traceability matrix"), str(info, "title"))
	d.blank()
	summary := fmt.Sprintf(tr("Version %s of the specification: %s, %s, and %s."), str(info, "version"),
		countText(len(needs), tr("need"), tr("needs")), countText(len(reqs), tr("requirement"), tr("requirements")), countText(gaps, tr("gap"), tr("gaps")))
	summary += tr(" Each requirement is traced back to the needs it refines and forward to what satisfies it in the design and what verifies it in the tests and commissioning checks")
	if len(held) > 0 {
		summary += fmt.Sprintf(tr("; %s held elsewhere, fulfilled by another stakeholder's component"), countText(len(held), tr("requirement is"), tr("requirements are")))
	}
	d.para(summary + ".")
	d.draftNotice("traceability")

	if len(needs) > 0 {
		d.section(tr("Needs to requirements"))
		d.line(tr("| Need | Status | Refined by |"))
		d.line("|---|---|---|")
		for _, n := range needs {
			d.line("| %s | %s | %s |", markInternal(n.Key.Value, n.Value), cell(str(n.Value, "status")), cell(strings.Join(refinedBy[n.Key.Value], ", ")))
		}
		d.blank()
	}

	d.section(tr("Requirements to design and verification"))
	harm := harmColumn(reqs)
	// The goal column stands only where the specification writes goals,
	// so a matrix without them reads as before (ADR-244).
	reqGoals := requirementGoals(root)
	goalHeader, goalRule := "", ""
	goalCell := func(string) string { return "" }
	if len(pairs(root, "goals")) > 0 {
		goalHeader, goalRule = tr(" Goals |"), "---|"
		goalCell = func(id string) string { return " " + cell(strings.Join(reqGoals[id], ", ")) + " |" }
	}
	d.line(tr("| Requirement |%s Needs | Satisfied by | Verified by |"), harm.header+goalHeader)
	d.line("|---|%s---|---|---|", harm.rule+goalRule)
	ids := map[string]bool{}
	reqNode := map[string]*yaml.Node{}
	for _, r := range reqs {
		ids[r.Key.Value] = true
		reqNode[r.Key.Value] = r.Value
	}
	for k := range satisfied {
		ids[k] = true
	}
	for k := range verified {
		ids[k] = true
	}
	for _, r := range held {
		delete(ids, r.Key.Value)
	}
	for _, k := range sortedLinks(ids) {
		d.line("| %s |%s %s | %s | %s |", markInternal(k, reqNode[k]), harm.cell(k)+goalCell(k), cell(strings.Join(strs(reqNode[k], "needs"), ", ")), cell(strings.Join(unique(satisfied[k]), "; ")), cell(strings.Join(unique(verified[k]), "; ")))
	}
	d.blank()

	if scs := pairs(root, "scenarios"); len(scs) > 0 {
		inScenarios := validate.ScenarioRequirements(root)
		d.section(tr("Requirements to scenarios"))
		d.para(tr("Each requirement and the scenarios whose steps name it; a requirement of priority must that no scenario names is a gap below."))
		d.line(tr("| Requirement | Priority | Scenarios |"))
		d.line("|---|---|---|")
		for _, r := range reqs {
			if s := str(r.Value, "status"); s == "rejected" || s == "retired" {
				continue
			}
			d.line("| %s | %s | %s |", markInternal(r.Key.Value, r.Value), cell(str(r.Value, "priority")), cell(strings.Join(inScenarios[r.Key.Value], ", ")))
		}
		d.blank()
		provers := scenarioProvers(root)
		d.section(tr("Scenarios to requirements"))
		d.para(tr("Each scenario, the requirements its steps name, the operations they call and the tests that check a step or prove the scenario."))
		d.line(tr("| Scenario | Topic | Requirements | Operations | Tests |"))
		d.line("|---|---|---|---|---|")
		for _, s := range scs {
			var named, ops, tests []string
			for _, st := range items(s.Value, "steps") {
				named = append(named, strs(st, "requirements")...)
				if op := str(st, "operation"); op != "" {
					ops = append(ops, op)
				}
				tests = append(tests, strs(st, "tests")...)
			}
			tests = append(tests, provers[s.Key.Value]...)
			d.line("| %s | %s | %s | %s | %s |", markInternal(s.Key.Value, s.Value), cell(str(s.Value, "topic")), cell(strings.Join(unique(named), ", ")), cell(strings.Join(unique(ops), ", ")), cell(strings.Join(unique(tests), ", ")))
		}
		d.blank()
	}

	if len(held) > 0 {
		d.section(tr("Requirements held elsewhere"))
		d.para(tr("The promises another stakeholder's component keeps: nothing in this specification satisfies or verifies them, so they are no gap here."))
		d.line(tr("| Requirement | Needs | Owned by | Fulfilled by |"))
		d.line("|---|---|---|---|")
		for _, r := range held {
			d.line("| %s | %s | %s | %s |", markInternal(r.Key.Value, r.Value), cell(strings.Join(strs(r.Value, "needs"), ", ")), cell(str(r.Value, "ownedBy")), cell(str(r.Value, "fulfilledBy")))
		}
		d.blank()
	}

	d.section(tr("Gaps"))
	if gaps == 0 {
		d.para(tr("None: every need is refined, and every requirement has acceptance criteria, is satisfied once there is a design, and is verified once there are tests, checks or monitors."))
	} else {
		leftOut := tr("Rejected needs and rejected or retired requirements are left out.")
		if len(held) > 0 {
			leftOut = tr("Rejected needs, rejected or retired requirements and the satisfaction and verification of the requirements held elsewhere are left out.")
		}
		d.para(tr("The work the specification still owes, the same gaps the validator warns about. ") + leftOut)
		for _, g := range []struct {
			ids  []string
			what string
		}{
			{unrefined, tr("Needs no requirement refines")},
			{noAcceptance, tr("Requirements without acceptance criteria")},
			{unsatisfied, tr("Requirements no design element satisfies")},
			{unverified, tr("Requirements no test, check or monitor verifies")},
			{uncovered, tr("Requirements of priority must no scenario names")},
		} {
			if len(g.ids) > 0 {
				d.line("- %s: %s.", g.what, strings.Join(g.ids, ", "))
			}
		}
		d.blank()
	}
	return d.String()
}

// DeploymentGuide writes the deployment guide: the environments and the
// promotion path, the settings and their values in each installation, the
// installations of each implementation, then release, rollback and the
// migrations.
func DeploymentGuide(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("deployment", root, relRoot, impls, state)
	info := get(root, "info")
	envs := pairs(root, "environments")
	cfg := pairs(root, "configuration")
	d.line(tr("# %s: deployment guide"), str(info, "title"))
	d.blank()
	d.para(fmt.Sprintf(tr("Version %s of the specification: %s, %s and %s. Secrets are named here with where their value comes from, never with a value."),
		str(info, "version"), countText(len(envs), tr("environment"), tr("environments")), countText(len(cfg), tr("setting"), tr("settings")), countText(len(pairs(root, "migrations")), tr("migration"), tr("migrations"))))
	d.draftNotice("deployment")

	if len(envs) > 0 {
		d.section(tr("Environments"))
		if path := promotionPath(envs); path != "" {
			d.para(tr("A release goes ") + path + ".")
		}
		environmentsTable(d, envs)
		if names := customerRun(envs); len(names) > 0 {
			d.para(fmt.Sprintf(tr("The customer builds, installs and runs %s from the source; what the customer receives is in the handover document."), strings.Join(names, tr(" and "))))
		}
	}

	if len(cfg) > 0 {
		d.section(tr("Configuration"))
		d.line(tr("| Setting | Type | Secret | Description |"))
		d.line("|---|---|---|---|")
		for _, c := range cfg {
			secret := ""
			if str(c.Value, "secret") == "true" {
				secret = tr("yes")
			}
			d.line("| %s | %s | %s | %s |", c.Key.Value, cell(typeText(get(c.Value, "schema"))), cell(secret), cell(str(c.Value, "description")))
		}
		d.blank()
		d.explainRows(rowsOf(cfg))
	}

	for _, i := range impls {
		deps := pairs(i.Node, "deployments")
		if len(deps) == 0 {
			continue
		}
		d.section(tr("Installations: ") + str(get(i.Node, "info"), "title"))
		for _, dep := range deps {
			d.heading(3, dep.Key.Value)
			line := strings.TrimSpace(str(dep.Value, "description"))
			byCustomer := false
			if e := str(dep.Value, "environment"); e != "" {
				line += tr(" Environment: ") + e + "."
				byCustomer = str(get(get(root, "environments"), e), "runBy") == "customer"
			}
			if byCustomer {
				line += tr(" Run by the customer, who builds and installs it from the source; the handover document says what they receive.")
			}
			d.para(line)
			if servers := items(dep.Value, "servers"); len(servers) > 0 {
				d.line(tr("| Server | Description |"))
				d.line("|---|---|")
				for _, s := range servers {
					d.line("| %s | %s |", cell(str(s, "url")), cell(str(s, "description")))
				}
				d.blank()
				deploymentPicture(d, root, dep.Key.Value, dep.Value)
			}
			buildDetails(d, i.Node, get(dep.Value, "build"), 4)
			methodPara(d, get(dep.Value, "method"))
			infrastructureTable(d, get(dep.Value, "infrastructure"))
			if values := pairs(dep.Value, "configuration"); len(values) > 0 || len(cfg) > 0 && !byCustomer {
				given := map[string]string{}
				for _, v := range values {
					given[v.Key.Value] = v.Value.Value
				}
				d.line(tr("| Setting | Value |"))
				d.line("|---|---|")
				for _, c := range cfg {
					v := given[c.Key.Value]
					switch {
					case str(c.Value, "secret") == "true":
						v = tr("a secret; its description says where the value comes from")
					case v == "":
						v = tr("not set")
					}
					d.line("| %s | %s |", c.Key.Value, cell(v))
				}
				d.blank()
			}
			deploymentMonitors(d, dep.Value)
			d.explain(dep.Value)
		}
	}

	if release := get(root, "release"); release != nil {
		d.section(tr("Release"))
		d.para(str(release, "description"))
		d.explain(release)
		stepsTable(d, get(release, "steps"))
	}
	if rollback := get(root, "rollback"); rollback != nil {
		d.section(tr("Rollback"))
		d.para(str(rollback, "description"))
		d.explain(rollback)
		stepsTable(d, get(rollback, "steps"))
	}
	for _, p := range [][2]string{{"backup", "Backup"}, {"restore", "Restore"}} {
		if proc := get(root, p[0]); proc != nil {
			d.section(p[1])
			d.para(str(proc, "description"))
			d.explain(proc)
			stepsTable(d, get(proc, "steps"))
		}
	}
	if h := get(root, "handover"); h != nil {
		d.section(tr("Handover"))
		handoverText(d, root, h)
	}
	if mons := pairs(root, "monitors"); len(mons) > 0 {
		d.section(tr("Monitors"))
		monitorsTable(d, mons)
	}
	if migs := pairs(root, "migrations"); len(migs) > 0 {
		d.section(tr("Migrations"))
		for _, m := range migs {
			d.heading(3, m.Key.Value)
			d.para(str(m.Value, "description"))
			d.explain(m.Value)
			stepsTable(d, get(m.Value, "steps"))
			if rb := get(m.Value, "rollback"); rb != nil {
				d.para(tr("Reversed by:"))
				stepsTable(d, rb)
			} else {
				d.para(tr("This migration cannot be reversed."))
			}
		}
	}
	d.sourcesIndex(tr("Sources"))
	return d.String()
}

// promotionPath writes the path a release takes, from the environment
// nothing promotes to: "to development, then staging, then production".
func promotionPath(envs []sourcePair) string {
	next := map[string]string{}
	target := map[string]bool{}
	for _, e := range envs {
		if p := str(e.Value, "promotesTo"); p != "" {
			next[e.Key.Value] = p
			target[p] = true
		}
	}
	for _, e := range envs {
		if target[e.Key.Value] || next[e.Key.Value] == "" {
			continue
		}
		path := []string{e.Key.Value}
		seen := map[string]bool{e.Key.Value: true}
		for cur := next[e.Key.Value]; cur != "" && !seen[cur]; cur = next[cur] {
			path = append(path, cur)
			seen[cur] = true
		}
		return tr("to ") + strings.Join(path, tr(", then "))
	}
	return ""
}

// Commissioning writes the commissioning test procedure, one section per
// environment in the order a release reaches them, with a column for each
// step's result, and the sign-off sheet.
func Commissioning(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("commissioning", root, relRoot, impls, state)
	info := get(root, "info")
	checks := pairs(root, "checks")
	d.line(tr("# %s: commissioning procedure"), str(info, "title"))
	d.blank()
	d.para(fmt.Sprintf(tr("Version %s of the specification: %s run on the installed system before it is handed over, and the sign-off sheet. Fill in the Result column as each step is run; the filled-in run is kept as a record under `records/commissioning/`, beside the specification, not in it."),
		str(info, "version"), countText(len(checks), tr("check"), tr("checks"))))
	d.draftNotice("commissioning")

	envOrder := []string{}
	envs := pairs(root, "environments")
	if path := promotionPath(envs); path != "" {
		envOrder = strings.Split(strings.TrimPrefix(path, tr("to ")), tr(", then "))
	}
	for _, e := range envs {
		if !contains(envOrder, e.Key.Value) {
			envOrder = append(envOrder, e.Key.Value)
		}
	}
	byEnv := map[string][]sourcePair{}
	for _, c := range checks {
		env := str(c.Value, "environment")
		if !contains(envOrder, env) {
			envOrder = append(envOrder, env)
		}
		byEnv[env] = append(byEnv[env], c)
	}
	for _, env := range envOrder {
		list := byEnv[env]
		if len(list) == 0 {
			continue
		}
		title := env
		if title == "" {
			title = tr("any environment")
		}
		d.section(tr("Checks in ") + title)
		for _, c := range list {
			d.heading(3, fmt.Sprintf("%s (%s)", c.Key.Value, str(c.Value, "kind")))
			d.para(str(c.Value, "description"))
			if v := strs(c.Value, "verifies"); len(v) > 0 {
				d.para(tr("Verifies ") + strings.Join(v, ", ") + ".")
			}
			d.explain(c.Value)
			steps := itemsOf(get(c.Value, "steps"))
			if len(steps) > 0 {
				d.line(tr("| Step | Action | Expected | Result |"))
				d.line("|---|---|---|---|")
				for i, s := range steps {
					d.line("| %d. %s | %s | %s | %s |", i+1, cell(str(s, "name")), cell(str(s, "action")), cell(str(s, "check")), cell(""))
				}
				d.blank()
				d.explainRows(stepRows(get(c.Value, "steps")))
			}
		}
	}

	if signoff := get(root, "signoff"); signoff != nil {
		d.section(tr("Sign-off sheet"))
		d.line(tr("| Run | Entry |"))
		d.line("|---|---|")
		d.line(tr("| Specification version | %s |"), str(info, "version"))
		d.line(tr("| Build | %s |"), cell(""))
		d.line(tr("| Environment | %s |"), cell(""))
		d.line(tr("| Date | %s |"), cell(""))
		d.blank()
		d.para(tr("The system is accepted when every criterion is met:"))
		d.line(tr("| Criterion | Met |"))
		d.line("|---|---|")
		for _, c := range strs(signoff, "criteria") {
			d.line("| %s | %s |", cell(c), cell(""))
		}
		d.blank()
		d.line(tr("| Role | Description | Name | Signature | Date |"))
		d.line("|---|---|---|---|---|")
		for _, s := range items(signoff, "signers") {
			d.line("| %s | %s | %s | %s | %s |", str(s, "role"), cell(str(s, "description")), cell(""), cell(""), cell(""))
		}
		d.blank()
		d.explain(signoff)
	}
	d.sourcesIndex(tr("Sources"))
	return d.String()
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// joinSentences joins short sentences into one cell: "a; b".
func joinSentences(list []string) string {
	var out []string
	for _, s := range list {
		out = append(out, strings.TrimSuffix(strings.TrimSpace(s), "."))
	}
	return strings.Join(out, "; ")
}

// stateMachines is the test plan's section on each entity with a state
// machine: its diagram, then each path from an initial to a terminal state
// with the tests that walk it.
func stateMachines(d *doc, root *yaml.Node, state *State) {
	var entities []string
	for _, e := range pairs(root, "entities") {
		if str(e.Value, "stateField") != "" && len(items(e.Value, "transitions")) > 0 {
			entities = append(entities, e.Key.Value)
		}
	}
	if len(entities) == 0 {
		return
	}
	d.section(tr("State machines"))
	d.para(tr("Each entity with a state field is a state machine. A path runs from a state no move reaches to one no move leaves; a test about the entity alone walks one, and names it under covers. A path with no test is listed under the derived cases left out, or warned about when it moves through a transition that satisfies a requirement with a harm."))
	for _, e := range entities {
		d.heading(3, tr("States of ")+e)
		diagram, _ := stateDiagram(root, e)
		d.block(diagram)
		var paths []string
		if state != nil {
			paths = state.StatePaths[e]
		}
		if len(paths) == 0 {
			d.para(tr("It has no path from an initial to a terminal state."))
			continue
		}
		d.line(tr("| Path | Tests |"))
		d.line("|---|---|")
		for _, p := range paths {
			var tests []string
			for _, t := range pairs(root, "tests") {
				if str(t.Value, "entity") == e && str(t.Value, "constraint") == "" && get(t.Value, "transition") == nil && slices.Contains(strs(t.Value, "covers"), p) {
					tests = append(tests, t.Key.Value)
				}
			}
			d.line("| %s | %s |", cell(p), cell(strings.Join(tests, ", ")))
		}
		d.blank()
	}
}
