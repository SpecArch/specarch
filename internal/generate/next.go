package generate

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/SpecArch/specarch/internal/problems"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/validate"
	"go.yaml.in/yaml/v3"
)

// Next is the one open question of a specification to put to a person
// next, as gaps --next prints it and --json gives it (ADR-209).
type Next struct {
	// Specification is the root file, as the run names it.
	Specification string `json:"specification"`
	// Title is the specification's info.title.
	Title string `json:"title"`
	// OpenQuestions is how many questions are open.
	OpenQuestions int `json:"openQuestions"`
	// Question is the one ranked first, nil when none is open.
	Question *NextQuestion `json:"question"`
	// Intent is the gap in the intent asked before any open question
	// (ADR-244), nil when there is none.
	Intent *NextIntent `json:"intent"`
}

// NextIntent is a gap in the intent of a specification, asked before any
// open question because every other answer rests on it: a missing
// problem, then an accepted goal with no measure or target.
type NextIntent struct {
	// Rule is the validator's rule for the gap: problem_missing or
	// goal_unmeasured.
	Rule string `json:"rule"`
	// Pointer is where the answer is written: /problem or /goals/<ID>.
	Pointer string `json:"pointer"`
	// Question is the gap put as one plain question.
	Question string `json:"question"`
	// Keys are the keys the answer is written as, under the pointer.
	Keys []string `json:"keys"`
}

// NextQuestion is the question ranked first, with what the person needs
// to answer it and the command that records the answer.
type NextQuestion struct {
	ID        string   `json:"id"`
	Question  string   `json:"question"`
	Kind      string   `json:"kind"`
	Priority  string   `json:"priority"`
	DecidedBy string   `json:"decidedBy"`
	Stage     string   `json:"stage"`
	Blocks    []string `json:"blocks"`
	// Missing are, per blocked pointer, the keys missing there.
	Missing map[string][]string `json:"missing"`
	// HoldsUp are the outputs the question holds up: documents and code.
	HoldsUp []string `json:"holdsUp"`
	Options []string `json:"options"`
	// Consequences are what follows from each option, keyed by the
	// option's text as Options gives it; an option the question does not
	// explain has no entry (ADR-255).
	Consequences map[string]string `json:"consequences"`
	Insight      string            `json:"insight,omitempty"`
	Certainty    string            `json:"certainty,omitempty"`
	Names        string            `json:"names,omitempty"`
	// Decide is the command that records the answer, as arguments; the
	// answer is <answer>, the role is <stakeholder> when the question names
	// none, and --source is left out when the source is not settled
	// (SourceNote says why).
	Decide     []string `json:"decide"`
	SourceNote string   `json:"sourceNote,omitempty"`
	// Recommendation is always null from the program: the agent fills it
	// with the answer it recommends and its reason before it puts the
	// question.
	Recommendation *Recommendation `json:"recommendation"`
}

// Recommendation is the answer an agent recommends, with its reason.
type Recommendation struct {
	Answer string `json:"answer"`
	Reason string `json:"reason"`
}

// NextOf ranks the open questions of a specification and returns the
// first: by priority, then by how many outputs it holds up, then by how
// many entries it blocks, then by stage in life-cycle order, then by ID.
func NextOf(root *yaml.Node, relRoot string, impls []Implementation, state *State) Next {
	qs := questionsOf(root)
	n := Next{Specification: relRoot, Title: str(get(root, "info"), "title"), OpenQuestions: len(qs), Intent: intentGap(root)}
	if len(qs) == 0 {
		return n
	}
	outputs := outputReads(root, impls)
	held := map[string][]string{}
	for _, q := range qs {
		for _, o := range outputs {
			if q.holds(o.reads) {
				held[q.id] = append(held[q.id], o.name)
			}
		}
	}
	stageRank := func(s string) int {
		for i, st := range spec.Stages {
			if st == s {
				return i
			}
		}
		return len(spec.Stages)
	}
	sort.SliceStable(qs, func(i, j int) bool {
		a, b := qs[i], qs[j]
		if pa, pb := priorityRank(a.priority), priorityRank(b.priority); pa != pb {
			return pa < pb
		}
		if ha, hb := len(held[a.id]), len(held[b.id]); ha != hb {
			return ha > hb
		}
		if ba, bb := len(items(a.node, "blocks")), len(items(b.node, "blocks")); ba != bb {
			return ba > bb
		}
		if sa, sb := stageRank(a.stage), stageRank(b.stage); sa != sb {
			return sa < sb
		}
		return idLess(a.id, b.id)
	})
	q := qs[0]
	nq := &NextQuestion{
		ID:           q.id,
		Question:     oneParagraph(str(q.node, "question")),
		Kind:         str(q.node, "kind"),
		Priority:     q.priority,
		DecidedBy:    str(q.node, "decidedBy"),
		Stage:        q.stage,
		Blocks:       []string{},
		Missing:      map[string][]string{},
		HoldsUp:      append([]string{}, held[q.id]...),
		Options:      []string{},
		Consequences: map[string]string{},
		Insight:      oneParagraph(strings.TrimSpace(str(q.node, "why"))),
		Certainty:    str(q.node, "certainty"),
		Names:        str(q.node, "names"),
	}
	for _, item := range items(q.node, "blocks") {
		nq.Blocks = append(nq.Blocks, item.Value)
		if b, ok := spec.ParseBlock(item.Value); ok && b.IsPointer() && state != nil {
			if missing := state.Missing[source.Pointer(b.Tokens...)]; len(missing) > 0 {
				nq.Missing[item.Value] = append([]string{}, missing...)
			}
		}
	}
	explained := map[string]string{}
	for _, p := range pairs(q.node, "consequences") {
		explained[strings.TrimSpace(p.Key.Value)] = oneParagraph(p.Value.Value)
	}
	for _, o := range strs(q.node, "options") {
		nq.Options = append(nq.Options, oneParagraph(o))
		if c, ok := explained[strings.TrimSpace(o)]; ok {
			nq.Consequences[oneParagraph(o)] = c
		}
	}
	nq.Decide = []string{"specarch", "decide", q.id, "--by", orNone(nq.DecidedBy, "<stakeholder>"), "--answer", "<answer>"}
	want, kindText := "interview", "an interview"
	if q.material() {
		want, kindText = "document", "a document"
	}
	var keys []string
	for _, p := range pairs(root, "sources") {
		if str(p.Value, "kind") == want {
			keys = append(keys, p.Key.Value)
		}
	}
	switch len(keys) {
	case 1:
		nq.Decide = append(nq.Decide, "--source", keys[0])
	case 0:
		nq.SourceNote = fmt.Sprintf("the root file declares no source of kind %s; declare %s under sources for the answer to cite, and add --source with its key", want, kindText)
	default:
		nq.SourceNote = fmt.Sprintf("the root file declares %d sources of kind %s (%s); add --source with the one the answer came from", len(keys), want, joinAnd(keys))
	}
	nq.Decide = append(nq.Decide, path.Dir(relRoot))
	n.Question = nq
	return n
}

// output is one row of the open questions document's outputs table and
// the sections it reads.
type output struct {
	name     string
	reads    []string
	document bool
}

// outputReads lists the outputs the open questions document lists, each
// with the sections it reads, in the table's order.
func outputReads(root *yaml.Node, impls []Implementation) []output {
	var out []output
	for _, t := range DocumentTargets {
		if !BuiltDocuments[t] || RefinementDocuments[t] || recordDocuments[t] {
			continue
		}
		if t == "handover" && get(root, "handover") == nil {
			continue // a specification with no handover has no handover document (ADR-129)
		}
		if t == "risks" && len(pairs(root, "risks")) == 0 {
			continue // a specification with no risk has nothing to read there (ADR-263)
		}
		out = append(out, output{name: t + " document", reads: documentReads[t], document: true})
	}
	codeTargets := map[string][]string{}
	var codeNames []string
	for _, i := range impls {
		for _, p := range pairs(i.Node, "targets") {
			name := p.Key.Value
			if IsDocumentTarget(name) {
				continue
			}
			if _, seen := codeTargets[name]; !seen {
				codeNames = append(codeNames, name)
			}
			reads := strs(p.Value, "reads")
			if len(reads) == 0 {
				reads = []string{"*"}
			}
			codeTargets[name] = append(codeTargets[name], reads...)
		}
	}
	sort.Strings(codeNames)
	if len(codeNames) == 0 {
		return append(out, output{name: "code generation", reads: []string{"*"}})
	}
	for _, name := range codeNames {
		reads := codeTargets[name]
		for _, r := range reads {
			if r == "*" {
				reads = []string{"*"}
				break
			}
		}
		out = append(out, output{name: "code target " + name, reads: reads})
	}
	return out
}

// intentGap is the first gap in the intent: a specification with
// requirements and no problem, as the validator's problem_missing sees it
// on every profile, then the first accepted goal with no measure or no
// target.
func intentGap(root *yaml.Node) *NextIntent {
	if validate.ProblemMissing(root) {
		return &NextIntent{Rule: "problem_missing", Pointer: "/problem",
			Question: "What problem does the system solve: whom does it hurt, and what does it cost them today?",
			Keys:     []string{"statement", "stakeholders", "today"}}
	}
	for _, g := range pairs(root, "goals") {
		if str(g.Value, "status") != "accepted" {
			continue
		}
		var keys []string
		for _, k := range []string{"measure", "baseline", "target"} {
			if get(g.Value, k) == nil {
				keys = append(keys, k)
			}
		}
		if get(g.Value, "measure") != nil && get(g.Value, "target") != nil {
			continue
		}
		return &NextIntent{Rule: "goal_unmeasured", Pointer: source.Pointer("goals", g.Key.Value),
			Question: fmt.Sprintf("How is goal %s, %s, measured: what is counted, what is its value today, and what value is wanted?", g.Key.Value, strings.TrimSuffix(oneParagraph(str(g.Value, "statement")), ".")),
			Keys:     keys}
	}
	return nil
}

// intentText is what gaps --next prints for a gap in the intent, before
// the open question it would otherwise show.
func intentText(n Next) string {
	var b strings.Builder
	in := n.Intent
	fmt.Fprintf(&b, "Next in %s (%s): the intent comes first, before %s: %s at %s\n\n", n.Title, n.Specification, countText(n.OpenQuestions, "open question", "open questions"), in.Rule, in.Pointer)
	fmt.Fprintf(&b, "%s\n\n", in.Question)
	fmt.Fprintf(&b, "- Ask: the owner of the system\n")
	fmt.Fprintf(&b, "- Write the answer: under %s, as %s, in plain sentences\n", strings.TrimPrefix(in.Pointer, "/"), joinAnd(in.Keys))
	fmt.Fprintf(&b, "- Why first: every other answer rests on the problem and the goals\n")
	if q := n.Question; q != nil {
		fmt.Fprintf(&b, "- After it: %s, the open question ranked first\n", q.ID)
	} else {
		fmt.Fprintf(&b, "- After it: no open question\n")
	}
	fmt.Fprintf(&b, "\nPut it to the owner of the system alone, with one answer recommended and why; specarch help asking.\n")
	return b.String()
}

// NextText is what gaps --next prints for one specification: a gap in
// the intent first, when there is one, and the open question ranked
// first otherwise.
func NextText(n Next) string {
	if n.Intent != nil {
		return intentText(n)
	}
	var b strings.Builder
	q := n.Question
	if q == nil {
		fmt.Fprintf(&b, "%s (%s) has no open question.\n", n.Title, n.Specification)
		return b.String()
	}
	label := q.ID
	if given := problems.InParentheses(q.Priority, q.Kind, q.Certainty); given != "" {
		label += " " + given
	}
	fmt.Fprintf(&b, "Next question in %s (%s), ranked first of %s: %s\n\n", n.Title, n.Specification, countText(n.OpenQuestions, "open question", "open questions"), label)
	fmt.Fprintf(&b, "%s\n\n", q.Question)
	if q.Kind == "material" {
		fmt.Fprintf(&b, "- Needed from: %s\n", roleOrNone(q.DecidedBy))
	} else {
		fmt.Fprintf(&b, "- Decided by: %s\n", roleOrNone(q.DecidedBy))
	}
	var blocks []string
	for _, bl := range q.Blocks {
		if missing := q.Missing[bl]; len(missing) > 0 {
			bl += fmt.Sprintf(" (%s missing)", joinAnd(missing))
		}
		blocks = append(blocks, bl)
	}
	fmt.Fprintf(&b, "- Blocks: %s\n", strings.Join(blocks, ", "))
	if q.Names != "" {
		fmt.Fprintf(&b, "- Names: %s, the name the source gives for the key left out\n", q.Names)
	}
	if len(q.HoldsUp) > 0 {
		fmt.Fprintf(&b, "- Holds up: %s\n", joinAnd(q.HoldsUp))
	} else {
		fmt.Fprintf(&b, "- Holds up: nothing; no output reads what it blocks\n")
	}
	if q.Insight != "" {
		fmt.Fprintf(&b, "- Why it is asked: %s\n", q.Insight)
	} else {
		fmt.Fprintf(&b, "- Why it is asked: not written; say from what it blocks what the question is about and why it must be decided now\n")
	}
	if len(q.Options) > 0 {
		fmt.Fprintf(&b, "- Options, each with what choosing it leads to:\n")
		for i, o := range q.Options {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, o)
			if c, ok := q.Consequences[o]; ok {
				fmt.Fprintf(&b, "     Consequences: %s\n", c)
			} else {
				fmt.Fprintf(&b, "     Consequences: not written; say what changes, what it costs, what it makes easier or harder later, what is hard to undo and who is affected\n")
			}
		}
	} else {
		fmt.Fprintf(&b, "- Options: none written; offer two to five, each with what choosing it leads to\n")
	}
	words := make([]string, len(q.Decide))
	for i, w := range q.Decide {
		words[i] = shellWord(w)
	}
	fmt.Fprintf(&b, "- Record the answer: %s\n", strings.Join(words, " "))
	if q.SourceNote != "" {
		fmt.Fprintf(&b, "- Source: %s\n", q.SourceNote)
	}
	put := fmt.Sprintf("Put it to %s alone", q.DecidedBy)
	if q.DecidedBy == "" {
		who := "decides it"
		if q.Kind == "material" {
			who = "must provide it"
		}
		put = fmt.Sprintf("Find out who %s and write that role under decidedBy of %s. Then put it to that role alone", who, q.ID)
	}
	fmt.Fprintf(&b, "\n%s: say what it is about and what it blocks, explain every option and its consequences before naming any by its number, then recommend one and why; specarch help asking.\n", put)
	return b.String()
}

// shellWord quotes a word for a POSIX shell when it needs it; <answer> and
// <stakeholder> are written in double quotes, as the places of the answer and
// of the role.
func shellWord(w string) string {
	if w == "<answer>" || w == "<stakeholder>" {
		return `"` + w + `"`
	}
	safe := w != ""
	for _, r := range w {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_./:#=+@%", r)) {
			safe = false
			break
		}
	}
	if safe {
		return w
	}
	return "'" + strings.ReplaceAll(w, "'", `'\''`) + "'"
}
