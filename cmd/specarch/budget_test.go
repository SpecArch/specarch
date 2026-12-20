package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/generate"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/validate"
)

// TestEstateBudget warns an estate whose map of references between
// modules goes over the budget, at the estate's modules, and not one
// within it.
func TestEstateBudget(t *testing.T) {
	estateText := "specarchEstate: \"1.0.0\"\ninfo: { title: Estate, version: 1.0.0 }\nmodules:\n  m0: { location: m0, version: 1.0.0 }\n"
	e := &validate.Estate{Path: "/estate/specarch-estate.yaml", Root: source.Parse([]byte(estateText)).Root}
	modules := func(n int) []generate.EstateModule {
		var out []generate.EstateModule
		for i := 0; i < n; i++ {
			m := generate.EstateModule{Key: fmt.Sprintf("m%d", i), Version: "1.0.0"}
			if i > 0 {
				m.Root = source.Parse([]byte("dependencies:\n  base: { specification: m0, version: 1.0.0 }\n")).Root
			}
			out = append(out, m)
		}
		return out
	}
	for _, language := range []string{generate.DefaultLanguage, "id"} {
		t.Run(language, func(t *testing.T) {
			release, err := generate.UseLanguage(language)
			if err != nil {
				t.Fatalf("use language %s: %v", language, err)
			}
			defer release()
			d, ok := estateBudget(e, modules(10))
			if !ok {
				t.Fatalf("10 modules: no warning; the map:\n%s", generate.EstateMap(modules(10)))
			}
			if d.Rule != validate.RuleDiagramBudget || d.Path != "/modules" || d.Line != 3 || d.Severity != validate.Warning {
				t.Errorf("10 modules: got %+v, want a diagram_budget warning at /modules, line 3", d)
			}
			if !strings.Contains(d.Message, "10 nodes (budget 9)") {
				t.Errorf("10 modules: the message %q does not name the count and the limit", d.Message)
			}
			if _, ok := estateBudget(e, modules(9)); ok {
				t.Errorf("9 modules: a warning, want none")
			}
			if text := generate.Estate(e.Root, "specarch-estate.yaml", modules(10), nil); !strings.Contains(text, generate.EstateMap(modules(10))) {
				t.Errorf("the estate document does not draw the map the budget counts:\n%s", text)
			}
		})
	}
}
