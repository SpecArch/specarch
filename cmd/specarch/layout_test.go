package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const (
	goModule         = "github.com/SpecArch/specarch"
	goImplementation = "../../spec/implementation/go/specarch.go.specarch-implementation.yaml"
)

// layoutEntry is what the layout of an implementation file says of one
// package. DependsOn is nil when the entry has no dependsOn.
type layoutEntry struct {
	DependsOn *[]string `yaml:"dependsOn"`
}

// The layout of the Go implementation file is the design of the program's
// packages, so it says what the code says: each package that the Go code
// imports and each command has an entry, and dependsOn holds exactly the
// packages of this module that the entry's files import (ADR-133).
func TestLayoutMatchesImports(t *testing.T) {
	data, err := os.ReadFile(goImplementation)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Layout map[string]layoutEntry `yaml:"layout"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		t.Fatalf("%s: %v", goImplementation, err)
	}
	imports, err := moduleImports("../..")
	if err != nil {
		t.Fatal(err)
	}
	// The walk reached the root package, a command and a package outside
	// internal; without them an empty list of faults proves nothing.
	for _, folder := range []string{".", "cmd/specarch", "internal/generate", "vocabularies"} {
		if _, ok := imports[folder]; !ok {
			t.Fatalf("the walk of the repository found no Go file in %s", folder)
		}
	}
	for _, fault := range layoutFaults(file.Layout, imports) {
		t.Errorf("%s: layout: %s", goImplementation, fault)
	}
}

func TestLayoutFaults(t *testing.T) {
	list := func(names ...string) layoutEntry { return layoutEntry{DependsOn: &names} }
	imports := map[string][]string{
		".":             nil,
		"cmd/a":         {".", "internal/b"},
		"internal/b":    {"third/c/one"},
		"third/c/one":   {"third/c/two"},
		"third/c/two":   nil,
		"tools/unnamed": {"internal/b"},
	}
	whole := func() map[string]layoutEntry {
		return map[string]layoutEntry{
			".": list(), "cmd/a": list(".", "internal/b"), "internal/b": list("third/c"), "third/c": list(),
			// No Go file is in it, so the imports say nothing of it.
			"readers/dart": {},
		}
	}
	cases := []struct {
		name   string
		change func(map[string]layoutEntry)
		want   []string
	}{
		{"the layout says what the code says", func(map[string]layoutEntry) {}, nil},
		{"an imported package with no entry", func(l map[string]layoutEntry) { delete(l, "third/c") }, []string{
			"internal/b: dependsOn names third/c, which the package does not import",
			"third/c/one has no entry, and the Go code imports it",
			"third/c/two has no entry, and the Go code imports it",
		}},
		{"the root package with no entry", func(l map[string]layoutEntry) { delete(l, "."); l["cmd/a"] = list("internal/b") }, []string{
			". has no entry, and the Go code imports it",
		}},
		{"a command with no entry", func(l map[string]layoutEntry) { delete(l, "cmd/a") }, []string{
			"cmd/a has no entry, and it is a command",
		}},
		{"an import that dependsOn leaves out", func(l map[string]layoutEntry) { l["cmd/a"] = list(".") }, []string{
			"cmd/a: dependsOn does not name internal/b, which the package imports",
		}},
		{"a name that the package does not import", func(l map[string]layoutEntry) { l["internal/b"] = list(".", "third/c") }, []string{
			"internal/b: dependsOn names ., which the package does not import",
		}},
		{"a package with no dependsOn", func(l map[string]layoutEntry) { l["third/c"] = layoutEntry{} }, []string{
			"third/c has no dependsOn; write an empty list for a package that imports no other",
		}},
	}
	for _, c := range cases {
		layout := whole()
		c.change(layout)
		if got := layoutFaults(layout, imports); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// layoutFaults compares a layout with the imports of each folder of the
// module and gives one line for each difference, sorted. A folder belongs
// to the longest key that holds it. A program outside cmd/ that no package
// imports, such as a tool of the repository, needs no entry.
func layoutFaults(layout map[string]layoutEntry, imports map[string][]string) []string {
	keyOf := func(folder string) string {
		best := ""
		for key := range layout {
			if (folder == key || strings.HasPrefix(folder, key+"/")) && len(key) > len(best) {
				best = key
			}
		}
		return best
	}
	faults := map[string]bool{}
	want := map[string]map[string]bool{}
	for folder, list := range imports {
		from := keyOf(folder)
		if from == "" && strings.HasPrefix(folder, "cmd/") {
			faults[folder+" has no entry, and it is a command"] = true
		}
		if from != "" && want[from] == nil {
			want[from] = map[string]bool{}
		}
		for _, imported := range list {
			to := keyOf(imported)
			switch {
			case to == "":
				faults[imported+" has no entry, and the Go code imports it"] = true
			case from != "" && to != from:
				want[from][to] = true
			}
		}
	}
	for key, names := range want {
		if layout[key].DependsOn == nil {
			faults[key+" has no dependsOn; write an empty list for a package that imports no other"] = true
			continue
		}
		has := map[string]bool{}
		for _, name := range *layout[key].DependsOn {
			has[name] = true
			if !names[name] {
				faults[fmt.Sprintf("%s: dependsOn names %s, which the package does not import", key, name)] = true
			}
		}
		for name := range names {
			if !has[name] {
				faults[fmt.Sprintf("%s: dependsOn does not name %s, which the package imports", key, name)] = true
			}
		}
	}
	var out []string
	for fault := range faults {
		out = append(out, fault)
	}
	sort.Strings(out)
	return out
}

// moduleImports reads, for each folder of the module at root that holds a
// Go file, the folders of the module its files import, "." for the root.
// It reads the files of every platform. It leaves out test files, and the
// folders that are no part of the program: spec/ and examples/, whose Go
// files are test cases and samples, testdata/, hidden folders and folders
// with a go.mod of their own.
func moduleImports(root string) (map[string][]string, error) {
	out := map[string][]string{}
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if rel == "spec" || rel == "examples" || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(file, "go.mod")); err == nil {
				return filepath.SkipDir
			} else if !os.IsNotExist(err) {
				return err
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		folder := path.Dir(rel)
		if _, ok := out[folder]; !ok {
			out[folder] = nil
		}
		for _, spec := range parsed.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return fmt.Errorf("%s: import %s: %w", rel, spec.Path.Value, err)
			}
			if name == goModule {
				out[folder] = append(out[folder], ".")
			} else if inside, ok := strings.CutPrefix(name, goModule+"/"); ok {
				out[folder] = append(out[folder], inside)
			}
		}
		return nil
	})
	return out, err
}
