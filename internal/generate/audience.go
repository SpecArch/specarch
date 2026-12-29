package generate

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/validate"
	"github.com/SpecArch/specarch/internal/verified"
)

// Withheld is what a document for everyone leaves out (ADR-119): the
// pointer of every internal element, outermost only, and how many each
// section lost, in document order.
type Withheld struct {
	Pointers []string
	// Questions are the pointers of the open questions left out, whose
	// every pointer is at or under an element left out.
	Questions []string
	Sections  []string        // the sections that lost an element, in document order
	Counts    map[string]int  // by section
	ids       map[string]bool // the requirements and needs left out, by ID
	// Deciders are the open questions that stay and whose decidedBy names a
	// role left out, by the question's pointer (ADR-119).
	Deciders map[string]bool
	// names are the keys, as Mark.key gives them, of the names left out at
	// a risk or at a decision's risks (ADR-263), of each tick whose role is
	// left out (ADR-262), and of each role left out at a key that holds a
	// stakeholder. A problem at one would name what is left out.
	names []string
	// roles are the pointers of the roles left out at a key that holds a
	// stakeholder: true where the document says an internal stakeholder,
	// false where it leaves the key out.
	roles map[string]bool
	// whole is the specification with what was left out. The digest a tick
	// holds is of the whole element (ADR-262).
	whole *yaml.Node
	// records are the records as written, by the record a document for
	// everyone reads in the place of each.
	records map[*yaml.Node]*yaml.Node
}

// Covers reports whether a pointer is at or under an element left out.
func (w *Withheld) Covers(ptr string) bool {
	if w == nil {
		return false
	}
	for _, p := range append(append([]string{}, w.Pointers...), w.Questions...) {
		if ptr == p || strings.HasPrefix(ptr, p+"/") {
			return true
		}
	}
	return false
}

// CoversProblem reports whether a problem at a pointer is left out: one at
// or under an element left out, or at a name left out.
func (w *Withheld) CoversProblem(ptr string) bool {
	if w == nil {
		return false
	}
	return w.Covers(ptr) || slices.ContainsFunc(w.names, func(p string) bool {
		return ptr == p || strings.HasPrefix(ptr, p+"/")
	})
}

// CoversMark reports whether a mark is left out: one at an element or a name
// left out, or one whose message gives a role left out. The second is how a
// problem of a record or of a citation is known, since the role it gives
// stands elsewhere.
func (w *Withheld) CoversMark(m Mark) bool {
	return w.CoversProblem(m.key()) || slices.ContainsFunc(m.Roles, w.CoversRole)
}

// CoversRole reports whether a role is left out: an internal stakeholder,
// or a role that is no stakeholder of the specification. The second can be
// an internal one with a typing error, and nothing says that it is not
// (ADR-119). No role given is not a role left out.
func (w *Withheld) CoversRole(role string) bool {
	if w == nil || role == "" {
		return false
	}
	return w.Covers(source.Pointer("stakeholders", role)) || get(get(w.whole, "stakeholders"), role) == nil
}

// coversRoleAt is CoversRole of the role a key holds. A value that is not
// one word is no role the specification has, so it is left out too.
func (w *Withheld) coversRoleAt(n *yaml.Node) bool {
	n = source.Deref(n)
	return n != nil && (n.Kind != yaml.ScalarNode || w.CoversRole(n.Value))
}

// CoversReader reports whether a tick is of a role left out. A document for
// everyone then gives neither the role nor the person (ADR-262).
func (w *Withheld) CoversReader(t verified.Tick) bool {
	return w.CoversRole(t.By)
}

// rolePaths are the keys of a specification that hold a stakeholder, or a
// list of them, apart from a tick's by (ADR-119): * is any name, or any
// place in a list. A document for everyone says an internal stakeholder at
// each in the place of a role left out. Only acceptedBy of a risk is left
// out as a whole (ADR-263).
var rolePaths = [][]string{
	{"sources", "*", "participants"},
	{"problem", "stakeholders"},
	{"stakeholdersComplete", "by"},
	{"needs", "*", "stakeholders"},
	{"requirements", "*", "ownedBy"},
	{"risks", "*", "acceptedBy"},
	{"scenarios", "*", "stakeholder"},
	{"scenarios", "*", "steps", "*", "actor"},
	{"handover", "to"},
	{"decisions", "*", "decidedBy"},
	{spec.QuestionsSection, "*", "decidedBy"},
}

// mappingRolePath is the one such key of an implementation file.
var mappingRolePath = []string{"mappings", "*", "ownedBy"}

// recordRolePaths are the keys of a record that hold a stakeholder, or a
// list of them, by the record's kind (ADR-119). They are the keys that the
// record schema gives the form of a role.
var recordRolePaths = map[string][][]string{
	"change":        {{"raisedBy"}, {"decision", "by"}},
	"defect":        {{"reportedBy"}},
	"incident":      {{"reportedBy"}},
	"commissioning": {{"operator"}, {"signoff", "by"}},
	"approval":      {{"approvedBy"}},
	"idea":          {{"raisedBy"}, {"decision", "by"}},
	"communication": {{"from"}, {"to"}, {"recordedBy"}},
	"session":       {{"invited"}, {"present"}, {"recordedBy"}},
	"test-session":  {{"invited"}, {"present"}, {"recordedBy"}},
	"deploy":        {{"by"}},
	"test-run":      {{"by"}},
	"gate-signoff":  {{"signoff", "by"}},
}

// roleLists are the keys that hold a list of stakeholders.
var roleLists = map[string]bool{"stakeholders": true, "participants": true, "invited": true, "present": true}

// rolesAt calls found with the place of each role left out at the keys a
// path names. A value in the wrong shape, such as one word where a list is
// expected, is left out as a whole.
func (w *Withheld) rolesAt(n *yaml.Node, path []string, found func(at []string)) {
	var walk func(n *yaml.Node, path, at []string)
	walk = func(n *yaml.Node, path, at []string) {
		n = source.Deref(n)
		if n == nil {
			return
		}
		next := func(name string) []string { return append(append([]string{}, at...), name) }
		if len(path) == 0 {
			if n.Kind == yaml.SequenceNode && roleLists[at[len(at)-1]] {
				for i, item := range n.Content {
					if w.coversRoleAt(item) {
						found(next(fmt.Sprint(i)))
					}
				}
			} else if w.coversRoleAt(n) {
				found(at)
			}
			return
		}
		switch n.Kind {
		case yaml.MappingNode:
			for _, p := range source.Pairs(n) {
				if path[0] == "*" || path[0] == p.Key.Value {
					walk(p.Value, path[1:], next(p.Key.Value))
				}
			}
		case yaml.SequenceNode:
			if path[0] == "*" {
				for i, item := range n.Content {
					walk(item, path[1:], next(fmt.Sprint(i)))
				}
			}
		}
	}
	walk(n, path, nil)
}

// internalRole is the node that says an internal stakeholder in the place
// of a role left out.
func internalRole(n *yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: tr("an internal stakeholder"), Line: n.Line, Column: n.Column}
}

// coverRoles finds the ticks and the keys that name a role left out. It
// reads each entry of verified as written: a role in the wrong form makes
// the entry no tick, and the schema's error at it gives the word.
func (w *Withheld) coverRoles() {
	for _, e := range verified.Elements(w.whole) {
		at := append(append([]string{}, e.Tokens...), verified.Key)
		v := source.Deref(source.Child(e.Node, verified.Key))
		if v == nil {
			continue
		}
		if v.Kind != yaml.SequenceNode {
			if w.coversRoleAt(source.Child(v, "by")) {
				w.names = append(w.names, source.Pointer(at...))
			}
			continue
		}
		for i, item := range v.Content {
			if w.coversRoleAt(source.Child(source.Deref(item), "by")) {
				w.names = append(w.names, source.Pointer(append(append([]string{}, at...), fmt.Sprint(i))...))
			}
		}
	}
	for _, path := range rolePaths {
		w.rolesAt(w.whole, path, func(at []string) {
			ptr := source.Pointer(at...)
			w.names = append(w.names, ptr)
			w.roles[ptr] = path[0] != "risks"
			if path[0] == spec.QuestionsSection {
				w.Deciders[source.Pointer(at[:2]...)] = true
			}
		})
	}
}

// InternalStakeholder is what a document for everyone says in the place of
// a role left out (ADR-119). The documents translate it; the line of a
// question in the problems file and the sentence about the approval are
// always English.
const InternalStakeholder = "an internal stakeholder"

// InternalTest is what a document for everyone says in the place of a test
// left out that checks a rule of a principle (ADR-264). Without it the rule
// reads as one that nothing checks. The documents translate it.
const InternalTest = "an internal test"

// CoversRef reports whether a reference, a requirement or need ID or a
// pointer, names something left out.
func (w *Withheld) CoversRef(ref string) bool {
	if w == nil {
		return false
	}
	if strings.HasPrefix(ref, "#/") {
		return w.Covers(strings.TrimPrefix(ref, "#"))
	}
	return w.ids[ref]
}

// coversLink reports whether a name in a risk, in the risks of a decision
// or in a principle is of an element left out (ADR-263, ADR-264). at is the pointer of the
// key, or of the list, that holds the name.
func (w *Withheld) coversLink(at []string, name string) bool {
	switch {
	case name == "":
	case len(at) == 3 && at[0] == "decisions" && at[2] == "risks":
		return w.Covers(source.Pointer("risks", name))
	case len(at) == 3 && at[0] == "risks" && at[2] == "from":
		return w.Covers(validate.RiskSource(w.whole, name))
	case len(at) >= 3 && at[0] == "principles" && at[len(at)-1] == "restsOn":
		return w.Covers(source.Pointer("decisions", name))
	case len(at) >= 5 && at[0] == "principles" && at[len(at)-2] == "check" && at[len(at)-1] == "test":
		return w.Covers(source.Pointer("tests", name))
	case len(at) == 5 && at[0] == "risks" && (at[2] == "mitigations" || at[2] == "watch"):
		for _, l := range validate.MitigationLinks() {
			if l.Key == at[4] {
				return w.Covers(source.Pointer(l.Section, name))
			}
		}
	}
	return false
}

// Total is the number of elements left out.
func (w *Withheld) Total() int {
	if w == nil {
		return 0
	}
	return len(w.Pointers)
}

// ForEveryone is the specification as a document for everyone reads it:
// every element whose audience is internal left out, with what is inside
// it; the satisfies, verifies and needs entries that name a requirement or
// need left out; and the open questions whose every pointer is at or under
// an element left out. A key that holds a stakeholder says an internal
// stakeholder in the place of a role left out, once in a list. A rule of a
// principle that a test left out checks says an internal test. The other
// nodes that stay are the specification's own, so their pointers do not
// change.
func ForEveryone(root *yaml.Node) (*yaml.Node, *Withheld) {
	w := &Withheld{Counts: map[string]int{}, ids: map[string]bool{}, Deciders: map[string]bool{}, roles: map[string]bool{}, whole: root}
	ids := w.ids
	var find func(n *yaml.Node, path []string)
	find = func(n *yaml.Node, path []string) {
		n = source.Deref(n)
		if n == nil {
			return
		}
		switch n.Kind {
		case yaml.MappingNode:
			if spec.IsElement(path) && str(n, "audience") == "internal" {
				w.Pointers = append(w.Pointers, source.Pointer(path...))
				if w.Counts[path[0]] == 0 {
					w.Sections = append(w.Sections, path[0])
				}
				w.Counts[path[0]]++
				if len(path) == 2 && (path[0] == "requirements" || path[0] == "needs") {
					ids[path[1]] = true
				}
				return
			}
			for _, p := range source.Pairs(n) {
				find(p.Value, append(append([]string{}, path...), p.Key.Value))
			}
		case yaml.SequenceNode:
			for i, item := range n.Content {
				find(item, append(append([]string{}, path...), fmt.Sprint(i)))
			}
		}
	}
	find(root, nil)
	w.coverRoles()
	if w.Total() == 0 && len(w.names) == 0 {
		return root, w
	}
	var keep func(n *yaml.Node, path []string) *yaml.Node
	keep = func(n *yaml.Node, path []string) *yaml.Node {
		d := source.Deref(n)
		if d == nil {
			return n
		}
		switch d.Kind {
		case yaml.MappingNode:
			out := *d
			out.Content = nil
			for _, p := range source.Pairs(d) {
				at := append(append([]string{}, path...), p.Key.Value)
				ptr := source.Pointer(at...)
				if contains(w.Pointers, ptr) {
					continue
				}
				if w.coversLink(at, source.Str(p.Value)) {
					w.names = append(w.names, ptr)
					if at[0] == "principles" && p.Key.Value == "test" {
						out.Content = append(out.Content, p.Key, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: tr("an internal test"), Line: p.Value.Line, Column: p.Value.Column})
					}
					continue
				}
				if len(at) == 2 && at[0] == spec.QuestionsSection && w.blocksOnlyWithheld(p.Value) {
					w.Questions = append(w.Questions, ptr)
					continue
				}
				if says, left := w.roles[ptr]; left {
					if says {
						out.Content = append(out.Content, p.Key, internalRole(p.Value))
					}
					continue
				}
				out.Content = append(out.Content, p.Key, keep(p.Value, at))
			}
			return &out
		case yaml.SequenceNode:
			last := ""
			if len(path) > 0 {
				last = path[len(path)-1]
			}
			out := *d
			out.Content = nil
			said := false
			for i, item := range d.Content {
				if w.roles[source.Pointer(append(append([]string{}, path...), fmt.Sprint(i))...)] {
					if !said {
						out.Content = append(out.Content, internalRole(item))
					}
					said = true
					continue
				}
				if (last == "satisfies" || last == "verifies" || last == "needs") && ids[source.Str(item)] {
					continue
				}
				if w.coversLink(path, source.Str(item)) {
					w.names = append(w.names, source.Pointer(append(append([]string{}, path...), fmt.Sprint(i))...))
					continue
				}
				out.Content = append(out.Content, keep(item, append(append([]string{}, path...), fmt.Sprint(i))))
			}
			return &out
		}
		return n
	}
	return keep(root, nil), w
}

// ForEveryoneImplementation is an implementation file as a document for
// everyone reads it: the mappings of an element left out are left out, and
// so are the satisfies entries that name a requirement left out. A mapping
// whose ownedBy is a role left out says an internal stakeholder there. path
// is the file's, by which a problem at that role is known.
func (w *Withheld) ForEveryoneImplementation(path string, root *yaml.Node) *yaml.Node {
	owners := map[string]bool{}
	w.rolesAt(root, mappingRolePath, func(at []string) {
		ptr := source.Pointer(at...)
		owners[ptr] = true
		w.names = append(w.names, implementationKey(path, ptr))
	})
	if w.Total() == 0 && len(owners) == 0 {
		return root
	}
	var keep func(n *yaml.Node, path []string) *yaml.Node
	keep = func(n *yaml.Node, path []string) *yaml.Node {
		d := source.Deref(n)
		if d == nil {
			return n
		}
		switch d.Kind {
		case yaml.MappingNode:
			out := *d
			out.Content = nil
			for _, p := range source.Pairs(d) {
				if len(path) == 1 && path[0] == "mappings" && w.Covers(strings.TrimPrefix(p.Key.Value, "#")) {
					continue
				}
				at := append(append([]string{}, path...), p.Key.Value)
				if owners[source.Pointer(at...)] {
					out.Content = append(out.Content, p.Key, internalRole(p.Value))
					continue
				}
				out.Content = append(out.Content, p.Key, keep(p.Value, at))
			}
			return &out
		case yaml.SequenceNode:
			out := *d
			out.Content = nil
			for i, item := range d.Content {
				if len(path) > 0 && path[len(path)-1] == "satisfies" && w.ids[source.Str(item)] {
					continue
				}
				out.Content = append(out.Content, keep(item, append(append([]string{}, path...), fmt.Sprint(i))))
			}
			return &out
		}
		return n
	}
	return keep(root, nil)
}

// ForEveryoneRecord is a record as a document for everyone reads it: each
// key that holds a stakeholder says an internal stakeholder in the place of
// a role left out, once in a list.
func (w *Withheld) ForEveryoneRecord(r *yaml.Node) *yaml.Node {
	roles := map[string]bool{}
	for _, path := range recordRolePaths[str(r, "kind")] {
		w.rolesAt(r, path, func(at []string) { roles[source.Pointer(at...)] = true })
	}
	if len(roles) == 0 {
		return r
	}
	var keep func(n *yaml.Node, path []string) *yaml.Node
	keep = func(n *yaml.Node, path []string) *yaml.Node {
		if roles[source.Pointer(path...)] {
			return internalRole(n)
		}
		d := source.Deref(n)
		if d == nil || d.Kind != yaml.MappingNode && d.Kind != yaml.SequenceNode {
			return n
		}
		out := *d
		out.Content = nil
		if d.Kind == yaml.MappingNode {
			for _, p := range source.Pairs(d) {
				out.Content = append(out.Content, p.Key, keep(p.Value, append(append([]string{}, path...), p.Key.Value)))
			}
			return &out
		}
		said := false
		for i, item := range d.Content {
			at := append(append([]string{}, path...), fmt.Sprint(i))
			if roles[source.Pointer(at...)] {
				if said {
					continue
				}
				said = true
			}
			out.Content = append(out.Content, keep(item, at))
		}
		return &out
	}
	out := keep(r, nil)
	if w.records == nil {
		w.records = map[*yaml.Node]*yaml.Node{}
	}
	w.records[out] = r
	return out
}

// recordAsWritten is the record that ForEveryoneRecord made r from, or r.
func (w *Withheld) recordAsWritten(r *yaml.Node) *yaml.Node {
	if w != nil && w.records[r] != nil {
		return w.records[r]
	}
	return r
}

// sayRoles is a list of roles as a document gives it: in a document for
// everyone, an internal stakeholder in the place of the first role left
// out, and the others left out not at all.
func (w *Withheld) sayRoles(roles []string) []string {
	if w == nil {
		return roles
	}
	var out []string
	said := false
	for _, r := range roles {
		if w.CoversRole(r) {
			if said {
				continue
			}
			said, r = true, tr("an internal stakeholder")
		}
		out = append(out, r)
	}
	return out
}

// blocksOnlyWithheld reports whether every pointer a question blocks is at
// or under an element left out, and it blocks one at least.
func (w *Withheld) blocksOnlyWithheld(q *yaml.Node) bool {
	found := false
	for _, item := range items(q, "blocks") {
		b, ok := spec.ParseBlock(source.Str(item))
		if !ok || !b.IsPointer() {
			return false
		}
		if !w.Covers(source.Pointer(b.Tokens...)) {
			return false
		}
		found = true
	}
	return found
}

// audienceNotice is the sentence a document for everyone starts with: how
// many internal elements it left out, in each section.
func (w *Withheld) audienceNotice() string {
	if w == nil {
		return ""
	}
	if w.Total() == 0 {
		return tr("**Audience:** everyone; the specification has no internal element.")
	}
	var parts []string
	for _, s := range w.Sections {
		parts = append(parts, fmt.Sprintf(tr("%d in %s"), w.Counts[s], s))
	}
	return fmt.Sprintf(tr("**Audience:** everyone; %s left out (%s), with the problems and open questions that concern only them."), countText(w.Total(), tr("internal element is"), tr("internal elements are")), strings.Join(parts, ", "))
}
