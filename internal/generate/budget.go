package generate

import (
	"fmt"
	"strings"

	"github.com/SpecArch/specarch/internal/diagram"
	"github.com/SpecArch/specarch/internal/source"
	"go.yaml.in/yaml/v3"
)

// Overage is one element whose drawings go over the complexity budget of
// the diagram style (docs/diagram-style.md, point 6): the element each
// drawing shows, as a pointer into the root file or, with Implementation,
// into that implementation file, and what goes over.
type Overage struct {
	Implementation string // the implementation file's path; "" for the specification
	Pointer        string
	Message        string
}

// drawn is a drawing a document wrote, while the budget records them.
type drawn struct {
	key, what, text string
	deployment      bool
}

// budgetRecord collects the drawings while DiagramBudget writes the
// documents, with each mapping of the implementation files as the file's
// path and its pointer there, joined by a NUL.
type budgetRecord struct {
	drawings     []drawn
	implPointers map[*yaml.Node]string
}

// diagram writes a drawing of the element at, named what (the entity
// diagram, the sequence of an operation), and records it while the
// budget is counted. deployment says that it is a deployment or network
// diagram, which has a budget of its own.
func (d *doc) diagram(at *yaml.Node, what string, deployment bool, s string) {
	if r := d.budget; r != nil && s != "" {
		key, ok := d.pointerOf[source.Deref(at)]
		if !ok {
			key, ok = r.implPointers[source.Deref(at)]
		}
		if ok {
			r.drawings = append(r.drawings, drawn{key: key, what: what, text: s, deployment: deployment})
		}
	}
	d.block(s)
}

// DiagramBudget finds the drawings of the documents that go over the
// budget: those of the technical specification and of the handover, which
// together draw every kind (the other documents draw the same pictures of
// the same elements). A drawing shown in several documents counts once,
// and the drawings of one element over the budget make one Overage. state
// gives the delegation chains found across the modules, as for the
// documents.
func DiagramBudget(root *yaml.Node, impls []Implementation, state *State) []Overage {
	r := &budgetRecord{implPointers: map[*yaml.Node]string{}}
	for _, i := range impls {
		for n, ptr := range pointers(i.Node) {
			r.implPointers[n] = i.Path + "\x00" + ptr
		}
	}
	st := &State{budget: r}
	if state != nil {
		st.Chains, st.Records, st.Missing = state.Chains, state.Records, state.Missing
	}
	Techspec(root, "", impls, st)
	if get(root, "handover") != nil {
		Handover(root, "", impls, st)
	}
	var out []Overage
	byKey := map[string]int{}
	seen := map[string]bool{}
	for _, dr := range r.drawings {
		if seen[dr.key+"\x00"+dr.what] {
			continue
		}
		seen[dr.key+"\x00"+dr.what] = true
		over := Over(dr.text, dr.deployment)
		if over == "" {
			continue
		}
		msg := fmt.Sprintf("%s has %s", dr.what, over)
		if i, ok := byKey[dr.key]; ok {
			out[i].Message += "; " + msg
			continue
		}
		o := Overage{Pointer: dr.key}
		if path, ptr, ok := strings.Cut(dr.key, "\x00"); ok {
			o.Implementation, o.Pointer = path, ptr
		}
		o.Message = msg
		byKey[dr.key] = len(out)
		out = append(out, o)
	}
	for i := range out {
		out[i].Message += BudgetAdvice
	}
	return out
}

// BudgetAdvice ends every budget finding: the drawing is drawn in full,
// and the finding says how to bring it under.
const BudgetAdvice = "; each drawing is still drawn in full: split the element so that each drawing stays within the budget, or accept the warning"

// Over is how a drawing, a Mermaid fence or its text, goes over its
// budget; "" when it does not, or when it does not parse (the pdf says
// that itself).
func Over(text string, deployment bool) string {
	text = strings.TrimPrefix(strings.TrimSpace(text), "```mermaid")
	text = strings.TrimSuffix(strings.TrimSpace(text), "```")
	dg, err := diagram.Parse(text)
	if err != nil {
		return ""
	}
	return dg.OverBudget(deployment)
}
