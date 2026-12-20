package generate

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// The kind of each node of a diagram, in the Mermaid text
// (docs/diagram-style.md, points 3 and 4): a flowchart carries one
// classDef per class it uses and one class line per class, listing its
// nodes in order; a sequence carries a %% class comment per participant.
// The class words are fixed words of SpecArch, so they are not translated.

// classes collects the class of each node of a flowchart, in the order
// the nodes are drawn.
type classes struct {
	order []string
	nodes map[string][]string
	seen  map[string]bool
}

// add gives a node its class; a node keeps the first class it is given.
func (c *classes) add(id, class string) {
	if c.nodes == nil {
		c.nodes, c.seen = map[string][]string{}, map[string]bool{}
	}
	if c.seen[id] {
		return
	}
	c.seen[id] = true
	if _, ok := c.nodes[class]; !ok {
		c.order = append(c.order, class)
	}
	c.nodes[class] = append(c.nodes[class], id)
}

// String is the classDef and class lines, empty when no node has a class.
func (c *classes) String() string {
	var b strings.Builder
	for _, cl := range c.order {
		fmt.Fprintf(&b, "  classDef %s %s\n", cl, classStyle(cl))
	}
	for _, cl := range c.order {
		fmt.Fprintf(&b, "  class %s %s\n", strings.Join(c.nodes[cl], ","), cl)
	}
	return b.String()
}

// classStyle is a class's style for a Markdown viewer: a stroke only, so
// a viewer's dark theme keeps its own fill and text colour. The focal
// node takes the accent, an identity provider a dash; the others a 1px
// stroke, which changes nothing and names the class.
func classStyle(class string) string {
	switch class {
	case "focal":
		return "stroke:#bf4520,stroke-width:2px"
	case "identityProvider":
		return "stroke-dasharray:4 3"
	}
	return "stroke-width:1px"
}

// kindClass is the class of a dependency's kind: its kind for a store or
// an identity provider, external for another system.
func kindClass(kind string) string {
	switch kind {
	case "database", "messageBroker", "fileStore", "identityProvider":
		return kind
	}
	return "external"
}

// dependencyClass is the class of a dependency the design declares.
func dependencyClass(root *yaml.Node, name string) string {
	return kindClass(str(get(get(root, "dependencies"), name), "kind"))
}

// participantClass is the %% class comment of a sequence's participant.
func participantClass(b *strings.Builder, id, class string) {
	fmt.Fprintf(b, "  %%%% class %s %s\n", id, class)
}
