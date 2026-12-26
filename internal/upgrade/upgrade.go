// Package upgrade finds what moving one file to the newest version of its
// format changes (docs/meta-model-1.0.0.md, specarch upgrade): its version
// line, its editor hint, the keys 1.0.0 renamed and the risks (Risks). Each change is an edit
// of the text at the line and column the parser gives, so the rest of the
// file stays byte for byte as it was.
package upgrade

import (
	"bytes"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/verified"
)

// Kind is what a file of a specification holds, which says which version
// line it has.
type Kind int

const (
	// Root is a specification's root file, whose version line is specarch.
	Root Kind = iota
	// Fragment is a file under a stage folder or a test, with no version
	// line of its own.
	Fragment
	// Implementation is an implementation file.
	Implementation
	// Idiom is an idiom beside an implementation file.
	Idiom
	// Record is a record beside a specification.
	Record
	// Estate is an estate file.
	Estate
)

// formats gives the format of each kind that has a version line.
var formats = map[Kind]metamodel.Format{
	Root:           metamodel.Design,
	Implementation: metamodel.Implementation,
	Idiom:          metamodel.Idiom,
	Record:         metamodel.Record,
	Estate:         metamodel.Estate,
}

// Change is one edit of a file: at the line and column (from 1, in
// characters, as the parser gives them), the text old becomes new.
type Change struct {
	File         string
	Line, Column int
	Old, New     string
	Into         string // the file the text moves to, when it leaves this one
	offset       int    // in bytes, from the file's start
}

// String is the change as upgrade prints it, on one line.
func (c Change) String() string {
	s := c.File + ":" + strconv.Itoa(c.Line) + ":" + strconv.Itoa(c.Column) + ": " + strings.NewReplacer("\r", "", "\n", `\n`).Replace(c.Old) + " -> " + c.New
	if c.Into != "" {
		s += " in " + c.Into
	}
	return s
}

const hintPrefix = "# yaml-language-server: $schema="

// schemaFile matches the file name of a SpecArch schema before 1.0, its kind
// and version apart.
var schemaFile = regexp.MustCompile(`(specarch-(?:design|fragment-[a-z]+|implementation|record|idiom|estate))-(0\.[0-9]+)(\.schema\.json)$`)

// releaseURL is SpecArch's repository's files at a commit or tag.
var releaseURL = regexp.MustCompile(`^(https://raw\.githubusercontent\.com/SpecArch/specarch/)([^/]+)(/schema/)`)

// Changes lists what moving the file at path to 1.0.0 changes in it, in
// the order they appear. program is the program's version, whose release
// tag a hint that names a release URL moves to. specCurrent says, for a
// root file or a fragment, whether its specification is read as 1.0 after
// the move (StaysEarlier of the root file's line is false); a file of
// another kind goes by its own version line. The hint and the renamed keys
// move only in a file read as 1.0 after the move, since an earlier schema
// refuses the new keys. Of a file the parser reads only in part, the
// entries it read are edited; validate's problem at the parser's position
// is the step left to the author. rel is the file's path relative to its
// specification's folder, with slashes, which says where a root file's or
// a fragment's elements are.
func Changes(path, rel string, data []byte, kind Kind, program string, specCurrent bool) []Change {
	var out []Change
	doc := source.Parse(data)
	var root *yaml.Node
	if doc.Root != nil && doc.Root.Kind == yaml.MappingNode {
		root = doc.Root
	}
	f, own := formats[kind]
	current := specCurrent
	if own && kind != Root {
		current = root == nil || !StaysEarlier(f, source.Child(root, f.Key))
	}
	if c, ok := hint(path, data, program); ok && current {
		out = append(out, c)
	}
	if root == nil {
		return out
	}
	if own {
		if n := source.Child(root, f.Key); Moves(f, n) {
			if c, ok := scalarChange(path, data, n, metamodel.Current); ok {
				out = append(out, c)
			}
		}
	}
	if current && (kind == Root || kind == Fragment) {
		for _, r := range source.Pairs(source.Child(root, "roles")) {
			if c, ok := keyChange(path, data, r.Value, metamodel.RowPoliciesOldKey, metamodel.RowPoliciesKey); ok {
				out = append(out, c)
			}
		}
		if c, ok := keyChange(path, data, source.Child(root, "handover"), metamodel.SourceDeliveryOldKey, metamodel.SourceDeliveryKey); ok {
			out = append(out, c)
		}
		for _, o := range verified.OldOnes(rel, root) {
			if o.Why != "" {
				continue
			}
			if c, ok := keyChange(path, data, o.Node, verified.OldKey, verified.Key); ok {
				out = append(out, c)
			}
		}
	}
	Sort(out)
	return out
}

// Sort puts the changes of one file in the order they appear in it.
func Sort(changes []Change) {
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].offset < changes[j].offset })
}

// Moves reports whether the version line n moves to 1.0.0: a string on an
// earlier version. A number, such as an unquoted 0.3, is not rewritten,
// since its type is the author's error, which validate reports.
func Moves(f metamodel.Format, n *yaml.Node) bool {
	return n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!str" && f.IsEarlier(n.Value)
}

// StaysEarlier reports whether a file whose version line of format f is
// line is still read as a version before 1.0.0 after the move: the line is
// read as an earlier version, as validate reads a number such as an
// unquoted 0.3, and is not one upgrade moves. A line upgrade moves, one
// already on 1.0, and one the program does not read, whose file it reads
// as 1.0.0, are not.
func StaysEarlier(f metamodel.Format, line *yaml.Node) bool {
	return f.IsEarlier(source.Str(line)) && !Moves(f, line)
}

// Step is a version line the move leaves off 1.0.0, a step left to the
// author: at the line and column (from 1), the pointer of the line, or /
// for a file that has none, and what to do.
type Step struct {
	Line, Column int
	Pointer      string
	Message      string
}

// Left is the step the move leaves at the version line of a file of a kind
// that has one: a missing line, a value that is not a string, such as an
// unquoted 0.3 the parser reads as a number, or a string that is neither
// on 1.0 nor an earlier version upgrade moves, such as "0.4" or "1.0".
// After the move, a file with no step reads 1.0.x on its version line.
// A file the parser cannot read is validate's step.
func Left(data []byte, kind Kind) (Step, bool) {
	f, ok := formats[kind]
	if !ok {
		return Step{}, false
	}
	doc := source.Parse(data)
	if doc.Root == nil || doc.Root.Kind != yaml.MappingNode {
		return Step{}, false
	}
	n := source.Child(doc.Root, f.Key)
	again := ", and run specarch upgrade again"
	if n == nil {
		return Step{Line: doc.Root.Line, Column: doc.Root.Column, Pointer: "/", Message: "the file has no version line " + f.Key + ", which specarch upgrade does not add; add " + f.Key + " with the version the file is written in" + again}, true
	}
	at := source.Pointer(f.Key)
	if n.Kind != yaml.ScalarNode || n.Tag != "!!str" {
		what := "not a string"
		if n.Kind == yaml.ScalarNode && (n.Tag == "!!float" || n.Tag == "!!int") {
			what = "a number, not a string"
		}
		return Step{Line: n.Line, Column: n.Column, Pointer: at, Message: "the version line " + f.Key + " is " + what + ", which specarch upgrade does not rewrite; quote it, such as " + strconv.Quote(f.Earlier[len(f.Earlier)-1]) + again}, true
	}
	switch f.Classify(n.Value) {
	case metamodel.Known, metamodel.Earlier:
		return Step{}, false
	}
	earlier := make([]string, 0, len(f.Earlier))
	for i := len(f.Earlier) - 1; i >= 0; i-- {
		earlier = append(earlier, f.Earlier[i])
	}
	moved := earlier[0]
	if len(earlier) > 1 {
		moved = strings.Join(earlier[:len(earlier)-1], ", ") + " and " + earlier[len(earlier)-1]
	}
	return Step{Line: n.Line, Column: n.Column, Pointer: at, Message: "the version line " + f.Key + " is " + strconv.Quote(n.Value) + ", which specarch upgrade does not move: it moves " + moved + " to " + metamodel.Current + " and leaves 1.0.x as it is; give the version the file is written in" + again}, true
}

// LeftTicks are the steps the move leaves at the x-verified of a root
// file's or a fragment's elements: one that is not a tick, and one beside
// a verified (ADR-262).
func LeftTicks(rel string, data []byte, kind Kind, specCurrent bool) []Step {
	doc := source.Parse(data)
	if !specCurrent || kind != Root && kind != Fragment || doc.Root == nil {
		return nil
	}
	var out []Step
	for _, o := range verified.OldOnes(rel, doc.Root) {
		if o.Why != "" {
			out = append(out, Step{Line: o.Key.Line, Column: o.Key.Column, Pointer: o.Pointer, Message: o.Why})
		}
	}
	return out
}

// hint is the change of the first line's editor hint to the 1.0 schema of
// its kind: a release URL of SpecArch's repository moves to the program's
// tag, and a relative path keeps its folder.
func hint(path string, data []byte, program string) (Change, bool) {
	if !bytes.HasPrefix(data, []byte(hintPrefix)) {
		return Change{}, false
	}
	end := bytes.IndexByte(data, '\n')
	if end < 0 {
		end = len(data)
	}
	old := strings.TrimRight(string(data[len(hintPrefix):end]), "\r")
	m := schemaFile.FindStringSubmatchIndex(old)
	if m == nil {
		return Change{}, false
	}
	next := old[:m[3]] + "-1.0" + old[m[6]:]
	if u := releaseURL.FindStringSubmatch(next); u != nil {
		next = u[1] + "v" + program + u[3] + next[len(u[0]):]
	}
	if next == old {
		return Change{}, false
	}
	return Change{File: path, Line: 1, Column: len(hintPrefix) + 1, Old: old, New: next, offset: len(hintPrefix)}, true
}

// scalarChange rewrites a scalar value to value, keeping its quoting.
func scalarChange(path string, data []byte, n *yaml.Node, value string) (Change, bool) {
	at, ok := source.OffsetOf(data, n.Line, n.Column)
	if !ok {
		return Change{}, false
	}
	old := source.TokenAt(data[at:])
	if old == "" {
		return Change{}, false
	}
	next := value
	switch old[0] {
	case '"':
		next = `"` + value + `"`
	case '\'':
		next = "'" + value + "'"
	}
	return Change{File: path, Line: n.Line, Column: n.Column, Old: old, New: next, offset: at}, true
}

// keyChange renames the key old of the mapping obj to key, keeping its
// quoting, unless obj gives both: that is a step left to the author,
// reported by validate.
func keyChange(path string, data []byte, obj *yaml.Node, old, key string) (Change, bool) {
	k := source.Key(obj, old)
	if k == nil || source.Child(obj, key) != nil {
		return Change{}, false
	}
	at, ok := source.OffsetOf(data, k.Line, k.Column)
	if !ok {
		return Change{}, false
	}
	text := source.TokenAt(data[at:])
	if text != old && text != `"`+old+`"` && text != "'"+old+"'" {
		return Change{}, false // not the key as written: one the reader added
	}
	next := key
	if text[0] == '"' || text[0] == '\'' {
		next = text[:1] + key + text[:1]
	}
	return Change{File: path, Line: k.Line, Column: k.Column, Old: text, New: next, offset: at}, true
}

// Apply makes the changes of one file to its text. The changes are the
// ones Changes and Risks gave for that text.
func Apply(data []byte, changes []Change) []byte {
	sorted := append([]Change(nil), changes...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].offset > sorted[j].offset })
	out := append([]byte(nil), data...)
	for _, c := range sorted {
		out = append(out[:c.offset], append([]byte(c.New), out[c.offset+len(c.Old):]...)...)
	}
	return out
}
