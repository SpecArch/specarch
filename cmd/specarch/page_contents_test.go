package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The contents list groups three headings with the same first words, keeps the
// fifth level whole, and drops a group only when the heading above names it.
func TestPageContentsListGroupsHeadings(t *testing.T) {
	program := `
import sys
sys.path.insert(0, "../../page")
import render
def heading(level, text):
    return {"kind": "heading", "level": level, "id": text, "text": [{"text": text}]}
def tab(*blocks):
    return {"id": "t", "parts": [{"blocks": list(blocks)}]}
three = ["States of the order", "States of the loan", "States of the card"]
print(render.side(tab(heading(1, "User guide"), *[heading(2, "Use of " + x) for x in "ABC"])))
print("--")
print(render.side(tab(heading(1, "Model"), *[heading(2, x) for x in three])))
print("--")
print(render.side(tab(*[heading(n, "L%d" % n) for n in range(1, 5)], *[heading(5, x) for x in three])))
`
	out, err := exec.Command(python, "-I", "-c", program).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	lists := strings.Split(string(out), "\n--\n")
	if len(lists) != 3 {
		t.Fatalf("want 3 lists, got %s", out)
	}
	if !strings.Contains(lists[0], ">Use of …</a>") {
		t.Errorf("\"User guide\" does not name the group \"Use of\": %s", lists[0])
	}
	if !strings.Contains(lists[1], ">States of …</a>") || !strings.Contains(lists[1], ">Loan</a>") {
		t.Errorf("no group of states: %s", lists[1])
	}
	if strings.Contains(lists[2], "group") || !strings.Contains(lists[2], ">States of the card</a>") {
		t.Errorf("the fifth level lost a heading: %s", lists[2])
	}
}
