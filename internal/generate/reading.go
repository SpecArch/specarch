package generate

import (
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/verified"
)

// reading is how far the reading of a specification's elements is
// (ADR-262): each element in one of three states, with its ticks.
type reading struct {
	none              bool // a specification whose meta-model has no ticks
	changed, verified []readElement
	// left are the names of the elements with no tick, by section in the
	// specification's order.
	left     []readSection
	leftover int
	// unread says that a part of the specification that could hold elements
	// was not read, so no count holds them.
	unread bool
}

type readElement struct {
	pointer string
	ticks   []verified.Tick
}

type readSection struct {
	name  string
	names []string
}

// readingOf reads the ticks of a specification. In a document for everyone
// the state is of the whole element, and an element left out is not
// counted and not named. The state says what could not be read.
func readingOf(root *yaml.Node, w *Withheld, state *State) reading {
	if w.Total() > 0 {
		root = w.whole
	}
	r := reading{none: metamodel.Design.IsEarlier(str(root, metamodel.Design.Key))}
	if r.none {
		return r
	}
	at := map[string]int{}
	elements := verified.Elements(root)
	if state != nil {
		// An entry inside an element is not one of its own.
		r.unread = slices.ContainsFunc(state.Unread, func(ptr string) bool {
			return !slices.ContainsFunc(elements, func(e verified.Element) bool { return strings.HasPrefix(ptr, e.Pointer()+"/") })
		})
	}
	for _, e := range elements {
		if w.Covers(e.Pointer()) {
			continue
		}
		switch state, ticks := verified.StateOf(e.Node); state {
		case verified.Changed:
			r.changed = append(r.changed, readElement{e.Pointer(), ticks})
		case verified.Verified:
			r.verified = append(r.verified, readElement{e.Pointer(), ticks})
		default:
			section := e.Tokens[0]
			i, ok := at[section]
			if !ok {
				i = len(r.left)
				at[section] = i
				r.left = append(r.left, readSection{name: section})
			}
			name := section
			switch len(e.Tokens) {
			case 2:
				name = e.Tokens[1]
			case 3:
				name = strings.ToUpper(e.Tokens[2]) + " " + e.Tokens[1]
			}
			r.left[i].names = append(r.left[i].names, name)
			r.leftover++
		}
	}
	return r
}

// count is the line that says how many elements are in each state, "" for
// a specification that can have no ticks.
func (r reading) count() string {
	if r.none {
		return ""
	}
	text := fmt.Sprintf(tr("Elements by reading: %d verified, %d changed after they were verified, %d not verified."), len(r.verified), len(r.changed), r.leftover)
	if r.unread {
		text += tr(" The counts leave out the elements that could not be read; the errors below say where.")
	}
	return text
}

// reading lists the elements by state: the ones to read again first, then
// the ones not read, then the ones read. In a document for everyone, the
// row of a tick whose role is internal gives no name and no role.
func (d *doc) reading(r reading) {
	if len(r.changed)+len(r.verified)+len(r.left) == 0 {
		return
	}
	d.section(tr("Elements by reading"))
	d.para(tr("Who read each element and found it right, and when, as specarch verify records it in the element. An element that changed after it was verified is read and verified again."))
	table := func(title string, elements []readElement) {
		if len(elements) == 0 {
			return
		}
		d.heading(3, title)
		d.line(tr("| Element | Verified by | Role | On | Text read |"))
		d.line("|---|---|---|---|---|")
		for _, e := range elements {
			for _, t := range e.ticks {
				text := tr("as it is now")
				if t.Changed {
					text = tr("before the change")
				}
				name, role := cell(t.Name), t.By
				if d.withheld.CoversReader(t) {
					name, role = tr("an internal reader"), ""
				}
				d.line("| `%s` | %s | %s | %s | %s |", cell("#"+e.pointer), name, role, t.At, text)
			}
		}
		d.blank()
	}
	table(tr("Changed after they were verified"), r.changed)
	if len(r.left) > 0 {
		d.heading(3, tr("Not verified"))
		d.line(tr("| Section | Elements | Names |"))
		d.line("|---|---|---|")
		for _, s := range r.left {
			d.line("| %s | %d | %s |", s.name, len(s.names), cell(strings.Join(s.names, ", ")))
		}
		d.blank()
	}
	table(tr("Verified"), r.verified)
}
