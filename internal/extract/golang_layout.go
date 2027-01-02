package extract

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
)

// layoutKey is the layout entry a folder of the module belongs to: the key
// that is the folder, or else the longest key that holds it; "" when none
// does. The folder is counted from the module's own, so it is empty for the
// root package, whose key is ".". That key holds no other folder: a package
// with no entry is not the root package.
func layoutKey(keys []string, folder string) string {
	if folder == "" {
		folder = "."
	}
	best := ""
	for _, k := range keys {
		if (folder == k || strings.HasPrefix(folder, k+"/")) && len(k) > len(best) {
			best = k
		}
	}
	return best
}

// goModuleVersion is a line of go.mod that gives a module path with a
// version: one of a require directive, in a block or alone.
var goModuleVersion = regexp.MustCompile(`(?m)^[ \t]*(?:require[ \t]+)?"?([^\s"()]+)"?[ \t]+v[0-9]`)

// moduleFolder is a folder of the repository counted from the module's own,
// "" or "." for the module's own folder. It is false for a folder outside
// the module's.
func (g *goReader) moduleFolder(dir string) (string, bool) {
	if g.modRoot == "." {
		return dir, true
	}
	if dir != g.modRoot && !strings.HasPrefix(dir, g.modRoot+"/") {
		return "", false
	}
	return strings.TrimPrefix(strings.TrimPrefix(dir, g.modRoot), "/"), true
}

// modulesBelow lists the other modules whose path starts with the path of
// this one, such as example.com/shelf/v2 beside example.com/shelf: those
// that go.mod requires, and those with a go.mod of their own in a folder
// of this one, which a go.work file can join with no require. An import of
// one starts as an import of a package of this module does, and is none.
func (g *goReader) modulesBelow() []string {
	var list []string
	for _, m := range goModuleVersion.FindAllSubmatch(g.modFile, -1) {
		if p := string(m[1]); strings.HasPrefix(p, g.modPath+"/") {
			list = append(list, p)
		}
	}
	for _, f := range g.r.Files {
		if path.Base(f) != "go.mod" {
			continue
		}
		if folder, in := g.moduleFolder(path.Dir(f)); in && folder != "" && folder != "." {
			list = append(list, g.modPath+"/"+folder)
		}
	}
	return list
}

// inModule says whether an import path is that of one of the modules or of
// a package in one.
func inModule(modules []string, ip string) bool {
	for _, m := range modules {
		if ip == m || strings.HasPrefix(ip, m+"/") {
			return true
		}
	}
	return false
}

// layoutDependsOn reads, for each entry of the implementation file's
// layout, the entries of the same module its files import (ADR-133): an
// import is what the code says, so an entry whose files import none of the
// module's other packages gets an empty list, and an entry with no Go file
// read gets none. A test file's imports are left out, since a test is no
// part of the package's structure. A file outside the folder of the module
// is no part of the module, so it is left out too. An import of a package
// of the module that no entry holds gives no dependency, and one line names
// the package and the entries that import it. A package of another module
// that no entry holds gets no such line, also when its path starts with the
// path of this module.
func (g *goReader) layoutDependsOn() *yaml.Node {
	if g.layout == nil || g.modPath == "" {
		return nil
	}
	var keys []string
	for _, p := range source.Pairs(g.layout) {
		keys = append(keys, p.Key.Value)
	}
	read := map[string]bool{}
	deps := map[string]map[string]bool{}
	gaps := map[string]map[string]bool{}
	others := g.modulesBelow()
	for _, f := range g.files {
		if strings.HasSuffix(f.path, "_test.go") {
			continue
		}
		rel, in := g.moduleFolder(path.Dir(f.path))
		if !in {
			continue
		}
		from := layoutKey(keys, rel)
		if from == "" {
			continue
		}
		read[from] = true
		for _, ip := range f.imports {
			if ip != g.modPath && !strings.HasPrefix(ip, g.modPath+"/") {
				continue
			}
			to := layoutKey(keys, strings.TrimPrefix(strings.TrimPrefix(ip, g.modPath), "/"))
			if to == "" {
				if inModule(others, ip) {
					continue
				}
				if gaps[ip] == nil {
					gaps[ip] = map[string]bool{}
				}
				gaps[ip][from] = true
				continue
			}
			if to == from {
				continue
			}
			if deps[from] == nil {
				deps[from] = map[string]bool{}
			}
			deps[from][to] = true
		}
	}
	out := mapping()
	edges := 0
	for _, p := range source.Pairs(g.layout) {
		if !read[p.Key.Value] {
			continue
		}
		var list []string
		for to := range deps[p.Key.Value] {
			list = append(list, to)
		}
		sort.Strings(list)
		edges += len(list)
		entry := mapping("description", scalar(child(p.Value, "description")))
		if list == nil {
			list = []string{}
		}
		set(entry, "dependsOn", list)
		set(out, p.Key.Value, entry)
	}
	if len(out.Content) == 0 {
		return nil
	}
	g.res.say("layout: read the imports of %s of the implementation file's layout, %s within the module", plural(len(out.Content)/2, "entry"), plural(edges, "dependency"))
	var packages []string
	for ip := range gaps {
		packages = append(packages, ip)
	}
	sort.Strings(packages)
	for _, ip := range packages {
		var from []string
		for k := range gaps[ip] {
			from = append(from, k)
		}
		sort.Strings(from)
		folder := strings.TrimPrefix(strings.TrimPrefix(ip, g.modPath), "/")
		if folder == "" {
			folder = "."
		}
		importers := "the entry " + from[0] + " imports"
		if len(from) > 1 {
			importers = "the entries " + strings.Join(from, ", ") + " import"
		}
		g.res.say("layout: no entry of the implementation file's layout holds the package %s, which %s, so no dependency on it is written; add the entry %s to the layout", ip, importers, folder)
	}
	return out
}

// writeLayout puts the layout entries with what each depends on into the
// implementation fragment, before the handlers' mappings.
func (g *goReader) writeLayout(writeImplementation bool) {
	if !writeImplementation {
		return
	}
	layout := g.layoutDependsOn()
	if layout == nil {
		return
	}
	frag := mapping("layout", layout)
	if g.res.Implementation != nil {
		frag.Content = append(frag.Content, g.res.Implementation.Content...)
	}
	g.res.Implementation = frag
	note := fmt.Sprintf("The layout entries specarch extract go read from the Go source under %s at commit %s, each with the entries of the same module its files import under dependsOn; they replace the dependsOn of the same keys under layout in the implementation file.", strings.Join(g.r.Paths, ", "), g.r.Commit)
	if g.res.ImplementationNote != "" {
		note = g.res.ImplementationNote + " " + note
	}
	g.res.ImplementationNote = note
}
