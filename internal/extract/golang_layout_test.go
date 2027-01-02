package extract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGoLayoutOtherModules reads a module that imports packages of other
// modules whose paths start with its own: a module that go.mod requires in
// a block, one that it requires on a line alone, and one in a folder of its
// own that no require names. None is a package of this module, so none
// gets the line that asks for a layout entry. A package of this module with
// no entry gets it, also when its path starts with the letters of one of
// the others.
func TestGoLayoutOtherModules(t *testing.T) {
	dir := goModuleRepository(t, map[string]string{
		"service/go.mod": `module example.com/shelf

go 1.27

require example.com/shelf/client v1.2.0

require (
	example.com/shelf/v2 v2.0.1 // indirect
	example.com/other v1.0.0
)
`,
		"service/shelf.go": `package shelf

import (
	"example.com/other"
	"example.com/shelf/client"
	"example.com/shelf/client/retry"
	"example.com/shelf/clients"
	"example.com/shelf/internal/store"
	"example.com/shelf/tools"
	later "example.com/shelf/v2/store"
)
`,
		"service/clients/clients.go":      "package clients\n",
		"service/internal/store/store.go": "package store\n",
		"service/tools/go.mod":            "module example.com/shelf/tools\n\ngo 1.27\n",
		"service/tools/tools.go":          "package tools\n",
	})
	file := filepath.Join(t.TempDir(), "shelf.go.specarch-implementation.yaml")
	if err := os.WriteFile(file, []byte(`specarchImplementation: "0.1"
info: { title: Shelf in Go, version: 0.1.0 }
implements: { file: ../spec/specarch.yaml, version: 0.1.0 }
stack: { language: { name: Go, version: "1.27" } }
layout:
  ".": { description: The root package. }
  internal/store: { description: The store. }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Go([]string{dir}, filepath.Join(t.TempDir(), "out"), "code", file, true)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range res.Lines {
		if strings.HasPrefix(line, "layout: ") {
			got = append(got, line)
		}
	}
	want := []string{
		"layout: read the imports of 2 entries of the implementation file's layout, 1 dependency within the module",
		"layout: no entry of the implementation file's layout holds the package example.com/shelf/clients, which the entry . imports, so no dependency on it is written; add the entry clients to the layout",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the layout lines are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
