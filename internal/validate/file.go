package validate

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

// Kind is the kind of a SpecArch file, read from its name.
type Kind int

const (
	KindNone Kind = iota
	KindDesign
	KindImplementation
	KindRecord
	KindIdiom
	KindEstate
)

const (
	RootFile             = spec.RootFile
	ImplementationSuffix = spec.ImplementationSuffix
)

// KindOf tells the kind of a file from its name: the root file of a
// specification, an implementation file, an estate, or none of them.
func KindOf(name string) Kind {
	switch {
	case name == RootFile || strings.HasSuffix(name, "/"+RootFile):
		return KindDesign
	case name == spec.EstateFile || strings.HasSuffix(name, "/"+spec.EstateFile):
		return KindEstate
	case strings.HasSuffix(name, ImplementationSuffix):
		return KindImplementation
	}
	return KindNone
}

// Loader reads the specification rooted at a folder: the implementation
// file names it under implements.
type Loader func(dir string) *spec.Spec

// CheckSpec runs every check on a specification and on the implementation
// files inside it, and returns the diagnostics to report, sorted. What an
// open question covers is left out; CheckSpecCovered returns it too.
func CheckSpec(s *spec.Spec, given ...Given) []Diagnostic {
	kept, _ := CheckSpecCovered(s, given...)
	return kept
}

// CheckSpecCovered runs every check and returns the diagnostics to report
// and, apart, the ones an open must question covers (see Covered), both
// sorted.
func CheckSpecCovered(s *spec.Spec, given ...Given) (kept, covered []Diagnostic) {
	all := checkSpecAll(s, given...)
	p := SpecPlacer(s)
	if s.Root == nil {
		p.Place(all)
		Sort(all)
		return all, nil
	}
	kept, covered = Covered(all, s.Root)
	p.Place(kept)
	p.Place(covered)
	Sort(kept)
	Sort(covered)
	return kept, covered
}

// SpecPlacer places the diagnostics of a specification: ids name files
// from the specification's folder.
func SpecPlacer(s *spec.Spec) *Placer {
	return &Placer{Root: s.Root, Files: s.Files, RootFile: s.RootFile, Dir: s.Dir}
}

func checkSpecAll(s *spec.Spec, given ...Given) []Diagnostic {
	c := &checker{file: s.RootFile, files: s.Files}
	for _, g := range given {
		c.given = g
	}
	for _, p := range s.Problems {
		c.addFile(p.File, p.Line, p.Path, Rule(p.Rule), "%s", p.Message)
		c.detail(p.Detail)
	}
	var out []Diagnostic
	var d *design
	if s.Root != nil {
		c.root = s.Root
		if c.rootIsSpec() {
			c.checkSchema(KindDesign, s.Value)
			c.checkChangeLog()
			c.checkWritingStandard()
			c.checkBoundaryDesign()
			d = newDesign(c.root)
			d.spec = s
			c.checkDesign(d)
		}
	}
	own := withoutEchoes(withoutHeld(c.diags, s.Held))
	if d != nil && !metamodel.Design.IsEarlier(d.metaModelVersion()) {
		own = modeSettingShapes(own)
	}
	out = append(out, own...)
	for _, impl := range s.Implementations {
		ic := &checker{file: impl.Path}
		ic.runImplementation(impl.Data, s)
		out = append(out, withoutEchoes(ic.diags)...)
	}
	if d != nil {
		out = append(out, checkRecords(s, d)...)
	}
	Sort(out)
	return out
}

// CheckImplementation checks one implementation file given on its own. The
// specification it implements is loaded through load.
func CheckImplementation(path string, data []byte, load Loader) []Diagnostic {
	c := &checker{file: path}
	c.runImplementation(data, nil, load)
	ds := withoutEchoes(c.diags)
	(&Placer{Dir: filepath.Dir(path)}).Place(ds)
	Sort(ds)
	return ds
}

// CheckNamed reports a file given by name that is neither a root file nor
// an implementation file.
func CheckNamed(path string) []Diagnostic {
	c := &checker{file: path}
	if root := spec.RootOf(path); root != "" {
		c.addLine(1, "/", RuleFileKind, "this file is part of the specification whose root file is %s; run specarch validate on that specification's folder", filepath.Join(root, RootFile))
	} else {
		c.addLine(1, "/", RuleFileKind, "the file is neither %s nor an implementation file (*%s); name a specification's folder or root file", RootFile, ImplementationSuffix)
	}
	(&Placer{Dir: filepath.Dir(path)}).Place(c.diags)
	return c.diags
}

// withoutHeld drops what is reported at or inside an entry of a file that
// did not parse, kept by its name only or left out (ADR-080), and the
// schema's report that it is missing: its value is not read, so whatever is
// said of it only repeats the syntax error.
func withoutHeld(ds []Diagnostic, held []spec.Held) []Diagnostic {
	if len(held) == 0 {
		return ds
	}
	out := ds[:0]
	for _, d := range ds {
		if !isHeld(d, held) {
			out = append(out, d)
		}
	}
	return out
}

// isHeld tells whether a diagnostic is about a held entry. A layout
// problem is kept: it says what was not read, such as a stage folder that
// a broken stages leaves unlisted.
func isHeld(d Diagnostic, held []spec.Held) bool {
	if d.Rule == RuleYAMLSyntax || d.Rule == RuleLayout {
		return false
	}
	for _, h := range held {
		if d.File != h.File {
			continue
		}
		if d.Path == h.Path || strings.HasPrefix(d.Path, h.Path+"/") {
			return true
		}
		cut := strings.LastIndex(h.Path, "/")
		if d.Rule == RuleSchema && orSlash(h.Path[:cut]) == d.Path && d.Message == source.UnescapeToken(h.Path[cut+1:])+" is missing; add it here" {
			return true
		}
	}
	return false
}

func orSlash(ptr string) string {
	if ptr == "" {
		return "/"
	}
	return ptr
}

// heldIn is the entries of one file read on its own that did not parse.
func heldIn(file string, doc *source.Doc) []spec.Held {
	held := make([]spec.Held, len(doc.Held))
	for i, h := range doc.Held {
		held[i] = spec.Held{File: file, Path: h}
	}
	return held
}

// withoutEchoes drops a diagnostic that only repeats a schema error: one at
// the same path, or inside a key the schema refused. A missing key is
// reported at the object that lacks it, so it says nothing wrong about what
// the object does hold; it makes no echo of the other errors there. A
// syntax error is never an echo: it is the reason for the schema error.
func withoutEchoes(ds []Diagnostic) []Diagnostic {
	schemaAt := map[string]bool{}
	var refused []string
	for _, d := range ds {
		if d.Rule == RuleSchema {
			if !strings.HasSuffix(d.Message, " is missing; add it here") {
				schemaAt[d.Path] = true
			}
			if strings.Contains(d.Message, "is not a key this object can have") {
				refused = append(refused, d.Path+"/")
			}
		}
	}
	out := ds[:0]
	for _, d := range ds {
		if d.Rule != RuleSchema && d.Rule != RuleYAMLSyntax && d.Severity == Error {
			if schemaAt[d.Path] {
				continue
			}
			echo := false
			for _, r := range refused {
				if strings.HasPrefix(d.Path+"/", r) {
					echo = true
					break
				}
			}
			if echo {
				continue
			}
		}
		out = append(out, d)
	}
	return out
}

type checker struct {
	file  string                // the file diagnostics name when a node is not known
	files map[*yaml.Node]string // the file of each node of a merged specification
	root  *yaml.Node
	diags []Diagnostic
	text  Placer // the lines of the files read, for an expression's column
	given Given  // the specifications given with this one, by name
	// zone is the specification's timeZone, UTC when it declares none or
	// one the database does not hold, and zoneDeclared whether it declares
	// one (ADR-193); checkTimeZone sets both.
	zone         *time.Location
	zoneDeclared bool
}

// zoneOf is the zone date() of an instant reads: the specification's
// timeZone, and UTC when none is set.
func (c *checker) zoneOf() *time.Location {
	if c.zone == nil {
		return time.UTC
	}
	return c.zone
}

func (c *checker) fileOf(n *yaml.Node) string {
	if n != nil && c.files != nil {
		if f, ok := c.files[n]; ok {
			return f
		}
	}
	return c.file
}

func (c *checker) add(n *yaml.Node, path string, rule Rule, format string, args ...any) {
	line := 1
	if n != nil && n.Line > 0 {
		line = n.Line
	}
	c.addFile(c.fileOf(n), line, path, rule, format, args...)
}

func (c *checker) addLine(line int, path string, rule Rule, format string, args ...any) {
	c.addFile(c.file, line, path, rule, format, args...)
}

func (c *checker) addFile(file string, line int, path string, rule Rule, format string, args ...any) {
	if path == "" {
		path = "/"
	}
	if line < 1 {
		line = 1
	}
	c.diags = append(c.diags, Diagnostic{File: file, Line: line, Severity: Error, Path: path, Rule: rule, Message: fmt.Sprintf(format, args...)})
}

// detail keeps the YAML parser's own message with the problem added last.
func (c *checker) detail(d string) {
	c.diags[len(c.diags)-1].Detail = d
}

// gives keeps the stakeholder roles that the message of the problem added
// last gives.
func (c *checker) gives(roles ...string) {
	c.diags[len(c.diags)-1].Roles = roles
}

// givesAt keeps the role a key holds with every problem at that key: the
// schema's too, whose text gives a role in the wrong form. The role can be a
// stakeholder that the specification declares in that same form.
func (c *checker) givesAt(path, role string) {
	for i := range c.diags {
		if c.diags[i].Path == path {
			c.diags[i].Roles = []string{role}
		}
	}
}

func (c *checker) warn(n *yaml.Node, path string, rule Rule, format string, args ...any) {
	c.add(n, path, rule, format, args...)
	c.diags[len(c.diags)-1].Severity = Warning
}

// rootIsSpec refuses a root file that starts with specarchImplementation,
// since every later check would only repeat that one mistake.
func (c *checker) rootIsSpec() bool {
	if c.root.Kind != yaml.MappingNode {
		return true // the schema reports it
	}
	hasDesign := source.Key(c.root, "specarch") != nil
	hasImpl := source.Key(c.root, "specarchImplementation") != nil
	if hasImpl && !hasDesign {
		c.add(source.Key(c.root, "specarchImplementation"), "/specarchImplementation", RuleFileKind,
			"%s is a specification's root file but starts with specarchImplementation; an implementation file is named <name>.<stack>%s", RootFile, ImplementationSuffix)
		return false
	}
	return true
}

// runImplementation checks an implementation file. With s given, the file
// is part of that specification; otherwise load reads the one it names.
func (c *checker) runImplementation(data []byte, s *spec.Spec, load ...Loader) {
	doc := source.Parse(data)
	for _, p := range doc.Problems {
		c.addLine(p.Line, p.Path, Rule(p.Rule), "%s", p.Message)
		c.detail(p.Detail)
	}
	if doc.Root == nil {
		return
	}
	c.root = doc.Root
	if c.root.Kind == yaml.MappingNode && source.Key(c.root, "specarch") != nil && source.Key(c.root, "specarchImplementation") == nil {
		c.add(source.Key(c.root, "specarch"), "/specarch", RuleFileKind,
			"the file is named as an implementation file but starts with specarch; a specification's root file is named %s", RootFile)
		return
	}
	c.checkSchema(KindImplementation, doc.Value)
	c.checkChangeLog()
	c.checkBoundaryImplementation()
	c.checkTargetFormats()
	var l Loader
	if len(load) > 0 {
		l = load[0]
	}
	c.checkImplementation(s, l)
	c.diags = withoutHeld(c.diags, heldIn(c.file, doc))
}
