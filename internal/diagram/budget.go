package diagram

import (
	"fmt"
	"strings"
)

// The complexity budget of the style guide (docs/diagram-style.md, point
// 6): about 9 nodes and 12 arrows in a diagram, 5 lifelines in a
// sequence, 8 entities, and 3 zones, 6 nodes and 8 paths in a deployment.
// A diagram over its budget is still drawn in full; the budget only names
// the overage, for a finding.
const (
	budgetNodes      = 9
	budgetArrows     = 12
	budgetLifelines  = 5
	budgetEntities   = 8
	budgetZones      = 3
	budgetDeployNode = 6
	budgetPaths      = 8
)

// OverBudget names how a diagram goes over its budget, each count with
// its limit, empty when it does not. A deployment diagram (deployment or network) has a budget of its
// own. The start and end of a state diagram are not counted as nodes.
func (d *Diagram) OverBudget(deployment bool) string {
	var over []string
	check := func(n, limit int, what string) {
		if n > limit {
			over = append(over, fmt.Sprintf("%d %s (budget %d)", n, what, limit))
		}
	}
	nodes := 0
	for _, n := range d.Nodes {
		if n.Shape != Start && n.Shape != End {
			nodes++
		}
	}
	switch {
	case d.Kind == Sequence:
		check(len(d.Participants), budgetLifelines, "lifelines")
	case d.Kind == Entity:
		check(nodes, budgetEntities, "entities")
	case deployment:
		check(len(d.Groups), budgetZones, "zones")
		check(nodes, budgetDeployNode, "nodes")
		check(len(d.Edges), budgetPaths, "paths")
	default:
		check(nodes, budgetNodes, "nodes")
		check(len(d.Edges), budgetArrows, "arrows")
	}
	return strings.Join(over, " and ")
}
