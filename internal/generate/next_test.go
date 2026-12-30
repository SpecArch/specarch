package generate

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// parsed is the root mapping of a specification given as text.
func parsed(t *testing.T, text string) *yaml.Node {
	t.Helper()
	var d yaml.Node
	if err := yaml.Unmarshal([]byte(text), &d); err != nil {
		t.Fatal(err)
	}
	return d.Content[0]
}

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

// TestNextTextNoDecider checks that the text of a question with no
// decidedBy says that no role is named, and that no line of it has an empty
// name.
func TestNextTextNoDecider(t *testing.T) {
	for _, c := range []struct{ kind, who, find string }{
		{"decision", "- Decided by: no role named (decidedBy missing)\n", "\nFind out who decides it and write that role under decidedBy of Q-1. Then put it to that role alone: say"},
		{"material", "- Needed from: no role named (decidedBy missing)\n", "\nFind out who must provide it and write that role under decidedBy of Q-1. Then put it to that role alone: say"},
	} {
		t.Run(c.kind, func(t *testing.T) {
			root := parsed(t, "questions:\n  Q-1: { question: \"Which form is it?\", kind: "+c.kind+", priority: must, blocks: [\"#/entities/Loan\"] }\n")
			n := NextOf(root, "spec/specarch.yaml", nil, nil)
			if n.Question.DecidedBy != "" {
				t.Errorf("decidedBy is %q, want it empty as the question has none", n.Question.DecidedBy)
			}
			if got := strings.Join(n.Question.Decide, " "); !strings.HasPrefix(got, "specarch decide Q-1 --by <stakeholder> --answer <answer>") {
				t.Errorf("the decide command is %s", got)
			}
			text := NextText(n)
			for _, want := range []string{c.who, c.find, `specarch decide Q-1 --by "<stakeholder>" --answer "<answer>" spec`} {
				if !strings.Contains(text, want) {
					t.Errorf("the text does not hold %q:\n%s", want, text)
				}
			}
		})
	}
}

// TestTakersNoDecider checks that the counts of the decisions and of the
// material give the questions with no decidedBy last, with a text in the
// place of the role.
func TestTakersNoDecider(t *testing.T) {
	root := parsed(t, `questions:
  Q-1: { question: "A?", kind: decision, priority: must }
  Q-2: { question: "B?", kind: decision, priority: must, decidedBy: owner }
  Q-3: { question: "C?", kind: decision, priority: must, decidedBy: clerk }
  Q-4: { question: "D?", kind: material, priority: must }
`)
	want := "Decisions to take: clerk 1, owner 1, no role named (decidedBy missing) 1. Material to provide: no role named (decidedBy missing) 1."
	if got := takers(questionsOf(root)); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
