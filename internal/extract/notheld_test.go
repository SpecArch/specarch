package extract

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestAskNotHeldKeepsEachThingApart writes a should question for one thing
// not held, then asks for another thing at the same pointer. The second gets
// a question of its own, and the count said before the writing is the number
// written. A question that the reader asked still stands for both.
func TestAskNotHeldKeepsEachThingApart(t *testing.T) {
	const at = "#/entities/Loan"
	items := []notHeld{
		{text: "the name of the table", clause: "a.go:1", blocks: []string{at}, should: &heldQuestion{"Which table?", "The SQL waits for it.", []*yaml.Node{citation("code", "a.go:1", "The table.")}}},
		{text: "a.go:2: an option", clause: "a.go:2", blocks: []string{at}, asked: at},
	}
	questions, next, res := mapping(), 0, &Result{}
	count := couldCount(oneQuestions(questions), items)
	askNotHeld(res, oneQuestions(questions), &next, "code", items)
	said := strings.Join(res.Lines, "\n")
	if count != 2 || next != 2 || len(questions.Content) != 4 {
		t.Errorf("counted %d questions and wrote %d, want 2 and 2\n%s", count, len(questions.Content)/2, said)
	}
	for _, want := range []string{"the name of the table; should question Q-1", "an option; could question Q-2"} {
		if !strings.Contains(said, want) {
			t.Errorf("the lines lack %q\n%s", want, said)
		}
	}

	questions, next, res = mapping("Q-1", mapping("priority", "must", "blocks", []string{at})), 1, &Result{}
	askNotHeld(res, oneQuestions(questions), &next, "code", items[1:])
	if said := strings.Join(res.Lines, "\n"); next != 1 || !strings.Contains(said, "an option; must question Q-1") {
		t.Errorf("the question that the reader asked does not stand for the option\n%s", said)
	}
}
