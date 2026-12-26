package upgrade

import (
	"reflect"
	"strings"
	"testing"
)

// TestScenarioSteps holds when a text is split at its numbers: only when it
// counts from 1, one by one, with a text at each number.
func TestScenarioSteps(t *testing.T) {
	for text, want := range map[string][]string{
		"1. Stop. 2. Put it back.":        {"Stop.", "Put it back."},
		"1. Stop.\n2. Put it back.":       {"Stop.", "Put it back."},
		"1. Stop.":                        {"Stop."},
		"Stop. 2. Put it back.":           {"Stop. 2. Put it back."},
		"1. Stop. 3. Put it back.":        {"Stop. 3. Put it back."},
		"1. 2. Put it back.":              {"1. 2. Put it back."},
		"1. Install version 1.2. 2. Read": {"Install version 1.2.", "Read"},
	} {
		if got := scenarioSteps(text); !reflect.DeepEqual(got, want) {
			t.Errorf("scenarioSteps(%q) = %q, want %q", text, got, want)
		}
	}
}

// TestRisksShapes holds the shapes of a file the cases leave out: a root
// between braces, line ends of two characters, and texts that would lose a
// part.
func TestRisksShapes(t *testing.T) {
	root := "specarch: \"1.0.0\"\nx-risks:\n  RISK-1:\n    risk: A\n    can-happen: B\n    watch: each month\n    state: open\n"
	changed := "specarch: \"1.0.0\"\nrisks:\n  RISK-1:\n    statement: A\n    effect: B\n    watch: [{ statement: \"each month\" }]\n    status: open\n"
	for name, c := range map[string]struct{ in, want string }{
		"block":  {root, changed},
		"crlf":   {strings.ReplaceAll(root, "\n", "\r\n"), strings.ReplaceAll(changed, "\n", "\r\n")},
		"braces": {`{ x-risks: { RISK-1: { risk: A, can-happen: B, watch: each month, state: open } } }`, `{ risks: { RISK-1: { statement: A, effect: B, watch: [{ statement: "each month" }], status: open } } }`},
		"empty":  {"x-risks: {}\n", "risks: {}\n"},
		"tag":    {strings.Replace(root, "each month", "!!str each month", 1), ""},
		"anchor": {strings.Replace(root, "each month", "&a each month", 1), ""},
		"lost":   {strings.Replace(root, "each month", "|\n      each month\n      # a line of the text", 1), ""},
	} {
		move, steps := Risks("specarch.yaml", []byte(c.in), RiskPlace{})
		if (move == nil) != (c.want == "") || (len(steps) == 0) != (move != nil) {
			t.Errorf("%s: move %v, steps %v", name, move, steps)
			continue
		}
		if move != nil {
			if got := string(Apply([]byte(c.in), move.Changes)); got != c.want {
				t.Errorf("%s: got %q, want %q", name, got, c.want)
			}
		}
	}
	// A root between braces has no block that can move.
	if move, steps := Risks("specarch.yaml", []byte("{ x-risks: {} }"), RiskPlace{Target: "requirements/risks/risks.yaml"}); move != nil || len(steps) != 1 {
		t.Errorf("a root between braces moves: %v, %v", move, steps)
	}
}
