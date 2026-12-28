package validate

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
)

// checkPrinciples checks the names in the principles (ADR-264): a check
// that names a test which is not there says that something checks the rule
// and nothing does, so it is an error, and restsOn names a decision as it
// does in a decision record. A rule without its use in the design, its
// meaning for the code or its check is the schema's error at the rule.
func (c *checker) checkPrinciples(d *design) {
	if metamodel.Design.IsEarlier(d.metaModelVersion()) {
		return
	}
	tests := topMap(d.root, "tests")
	for _, p := range source.Pairs(source.Child(d.root, "principles")) {
		name := p.Key.Value
		for i, r := range source.Items(source.Child(p.Value, "rules")) {
			at := []string{"principles", name, "rules", fmt.Sprint(i)}
			if t := source.Child(source.Child(r, "check"), "test"); t != nil && t.Value != "" && tests[t.Value] == nil {
				c.add(t, source.Pointer(append(at, "check", "test")...), RulePrincipleCheck,
					"%s is not a test of the specification, so nothing checks the rule%s", t.Value, suggest(t.Value, tests))
			}
			c.checkPrincipleRestsOn(d, r, at, "rule")
		}
		c.checkPrincipleRestsOn(d, p.Value, []string{"principles", name}, "principle")
	}
}

func (c *checker) checkPrincipleRestsOn(d *design, n *yaml.Node, at []string, what string) {
	for i, link := range source.Items(source.Child(n, "restsOn")) {
		ptr := source.Pointer(append(append([]string{}, at...), "restsOn", fmt.Sprint(i))...)
		target := d.decisions[link.Value]
		if target == nil {
			c.add(link, ptr, RuleDecision, "%s is not a decision of the specification%s", link.Value, suggest(link.Value, d.decisions))
			continue
		}
		if by := source.Str(source.Child(target, "supersededBy")); by != "" && source.Str(source.Child(target, "status")) == "superseded" {
			c.warn(link, ptr, RuleDecisionSuperseded, "%s is superseded by %s, so this %s rests on what no longer holds; read the %s again, then name %s in restsOn", link.Value, by, what, what, by)
		}
	}
}
