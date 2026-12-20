package generate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/source"
)

// TestDiagramBudgetAtTheElement finds a drawing over its budget at the
// element it shows: the entity diagram at entities in the specification,
// the component diagram at layout in its implementation file. A drawing
// within its budget makes no overage.
func TestDiagramBudgetAtTheElement(t *testing.T) {
	var spec strings.Builder
	spec.WriteString("specarch: \"1.0.0\"\ninfo: { title: Case, version: 1.0.0 }\nentities:\n")
	for i := 0; i < 9; i++ {
		fmt.Fprintf(&spec, "  E%d:\n    type: object\n    properties:\n      id: { type: string }\n    primaryKey: [id]\n", i)
	}
	var impl strings.Builder
	impl.WriteString("layout:\n")
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&impl, "  p%d: { dependsOn: [p0] }\n", i)
	}
	root := source.Parse([]byte(spec.String())).Root
	implRoot := source.Parse([]byte(impl.String())).Root
	got := DiagramBudget(root, []Implementation{{Node: implRoot, Path: "go.yaml"}}, nil)
	if len(got) != 2 {
		t.Fatalf("got %d overages, want 2: %+v", len(got), got)
	}
	want := []Overage{
		{Pointer: "/entities", Message: "the entity diagram has 9 entities (budget 8)" + BudgetAdvice},
		{Implementation: "go.yaml", Pointer: "/layout", Message: "the component diagram has 10 nodes (budget 9)" + BudgetAdvice},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("overage %d: got %+v, want %+v", i, got[i], want[i])
		}
	}

	small := source.Parse([]byte("specarch: \"1.0.0\"\ninfo: { title: Case, version: 1.0.0 }\nentities:\n  A:\n    type: object\n    properties:\n      id: { type: string }\n    primaryKey: [id]\n")).Root
	if got := DiagramBudget(small, nil, nil); len(got) != 0 {
		t.Errorf("within the budget: got %+v, want none", got)
	}
}
