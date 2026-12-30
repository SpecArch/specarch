package generate

import (
	"strings"
	"testing"
)

// TestNextTextParentheses checks that the line of the question ranked
// first gives in parentheses only the keys the question has, and has no
// parentheses for a question with none of them.
func TestNextTextParentheses(t *testing.T) {
	for _, c := range []struct{ name, priority, kind, certainty, want string }{
		{"no kind", "must", "", "", "Q-1 (must)"},
		{"no kind, with a certainty", "should", "", "suspected", "Q-1 (should, suspected)"},
		{"no priority", "", "decision", "", "Q-1 (decision)"},
		{"none of them", "", "", "", "Q-1"},
		{"priority and kind", "must", "decision", "", "Q-1 (must, decision)"},
		{"all three", "could", "material", "suspected", "Q-1 (could, material, suspected)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			n := Next{Title: "Lending", Specification: "specarch.yaml", OpenQuestions: 1, Question: &NextQuestion{
				ID: "Q-1", Priority: c.priority, Kind: c.kind, Certainty: c.certainty}}
			line, _, _ := strings.Cut(NextText(n), "\n")
			want := "Next question in Lending (specarch.yaml), ranked first of 1 open question: " + c.want
			if line != want {
				t.Errorf("got  %s\nwant %s", line, want)
			}
		})
	}
}
