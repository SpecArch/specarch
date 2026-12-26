package validate

import (
	"strconv"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/verified"
)

// checkVerified warns at each tick of an element (ADR-262) whose text is
// not the element's now, and at one whose role is not a stakeholder. An
// element with no tick is no problem. A value that is no tick is the
// schema's error, and a file on a meta-model before 1.0.0 has no ticks.
func (c *checker) checkVerified(d *design) {
	if metamodel.Design.IsEarlier(d.metaModelVersion()) {
		return
	}
	for _, e := range verified.Elements(d.root) {
		_, ticks := verified.StateOf(e.Node)
		for _, t := range ticks {
			at := append(append([]string{}, e.Tokens...), verified.Key)
			if t.Index >= 0 {
				at = append(at, strconv.Itoa(t.Index))
			}
			if d.stakeholders[t.By] == nil {
				c.warn(source.Child(t.Node, "by"), source.Pointer(append(at, "by")...), RuleVerifiedBy,
					"%s, the role in which %s verified the element, is not a stakeholder of the specification%s; correct by, or add the role under stakeholders", t.By, t.Name, suggest(t.By, d.stakeholders))
			}
			if t.Changed {
				c.warn(source.Child(t.Node, "text"), source.Pointer(append(at, "text")...), RuleVerifiedChanged,
					"the element changed after %s verified it as %s on %s: its digest is now %s, not %s; read it again and run `specarch verify --by %s --name <person> --element '#%s' <folder>`, or undo the change", t.Name, t.By, t.At, t.Now, t.Text, t.By, e.Pointer())
			}
		}
	}
}
