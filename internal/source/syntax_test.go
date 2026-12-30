package source

import (
	"strings"
	"testing"
)

// Each class of a parser's message has a sentence (ADR-177).
func TestEachSyntaxClassHasASentence(t *testing.T) {
	for problem, class := range syntaxClass {
		if _, ok := syntaxSentence[class]; !ok {
			t.Errorf("class %s of %q has no sentence", class, problem)
		}
	}
}

func TestFlowClass(t *testing.T) {
	for _, c := range []struct {
		text  string
		class string
	}{
		{"[!!str, a]", "tag_runs_on"},
		{"[&x !!str, a]", "tag_runs_on"},
		{"[!!null]", "tag_runs_on"},
		{"[!!str a, b]", ""},
		{"[!<tag:yaml.org,2002:str> a]", ""},
		{"[hello !world, a]", ""},
		{"{a: b, ? c ? d}", "question_in_flow"},
		{"[a?b]", "question_in_flow"},
		{"[?b]", "question_in_flow"},
		{"{? c d}", ""},
		{`["what?", 'a?b']`, ""},
		{"[a, b]  # what?", ""},
	} {
		if got, _ := flowClass([]string{c.text}, 1, 1); got != c.class {
			t.Errorf("flowClass(%q) = %q, want %q", c.text, got, c.class)
		}
	}
}

func TestEnclosing(t *testing.T) {
	for _, c := range []struct {
		text         string
		line, column int
	}{
		{"enum: [a,\n  \"]\",\n  b, !!str]", 1, 7},
		{"enum: [a,\n  'x]''y',\n  b]", 1, 7},
		{"enum: [a, # ]\n  b]", 1, 7},
		{"d: |\n  a [ b\nenum: {a: [x,\n  y], b: c,\n  d}", 3, 7},
		{"d: \"[\"\nenum: a\n  b", 3, -1},
		{"d: x [y\nenum: a\n  b", 3, -1},
		{"e: [&a x,\n!t\nq", 1, 4},
		{"e: {!t x: y,\n&a\nq", 1, 4},
	} {
		lines := strings.Split(c.text, "\n")
		if l, col := enclosing(lines, len(lines)); l != c.line || col != c.column {
			t.Errorf("enclosing(%q) = %d, %d, want %d, %d", c.text, l, col, c.line, c.column)
		}
	}
}
