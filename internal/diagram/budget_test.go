package diagram

import (
	"fmt"
	"strings"
	"testing"
)

// TestOverBudget counts each kind against its own budget: nodes and
// arrows of a flowchart, lifelines of a sequence, entities, and zones,
// nodes and paths of a deployment; the start and end of a state diagram
// are not nodes. A drawing at its budget is not over it.
func TestOverBudget(t *testing.T) {
	chain := func(n int) string {
		var b strings.Builder
		b.WriteString("flowchart LR\n")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "  n%d[\"N%d\"]\n", i, i)
		}
		for i := 1; i < n; i++ {
			fmt.Fprintf(&b, "  n%d --> n%d\n", i-1, i)
		}
		return b.String()
	}
	seq := func(n int) string {
		var b strings.Builder
		b.WriteString("sequenceDiagram\n")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "  participant p%d as P%d\n", i, i)
		}
		b.WriteString("  p0->>p1: call\n")
		return b.String()
	}
	ents := func(n int) string {
		var b strings.Builder
		b.WriteString("erDiagram\n")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "  E%d {\n    string id PK\n  }\n", i)
		}
		return b.String()
	}
	cases := []struct {
		name, text string
		deployment bool
		want       string
	}{
		{"flowchart at the budget", chain(9), false, ""},
		{"flowchart over in nodes", chain(10), false, "10 nodes (budget 9)"},
		{"sequence at the budget", seq(5), false, ""},
		{"sequence over", seq(6), false, "6 lifelines (budget 5)"},
		{"entities at the budget", ents(8), false, ""},
		{"entities over", ents(9), false, "9 entities (budget 8)"},
		{"deployment over in nodes", chain(7), true, "7 nodes (budget 6)"},
		{"state diagram without start and end", "stateDiagram-v2\n  [*] --> a\n  a --> b\n  b --> [*]\n", false, ""},
	}
	for _, c := range cases {
		d, err := Parse(c.text)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := d.OverBudget(c.deployment); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	d, err := Parse(chain(14))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := d.OverBudget(false), "14 nodes (budget 9) and 13 arrows (budget 12)"; got != want {
		t.Errorf("both counts: got %q, want %q", got, want)
	}
}
