// Package source reads a SpecArch YAML file into a node tree that keeps the
// line of every value, and into the plain value the JSON Schema check needs.
package source

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Problem is something wrong with the YAML itself, found while reading.
type Problem struct {
	Line    int
	Path    string
	Rule    string
	Message string
	Detail  string // the parser's own message, for a yaml_syntax error the parser gave
}

// Doc is one parsed file.
type Doc struct {
	Root     *yaml.Node // the top-level mapping, nil when nothing of the file could be read
	Value    any        // the same content as JSON values
	Problems []Problem
	Held     []string // the pointers of the entries that did not parse, kept by their names only or left out
}

var yamlLine = regexp.MustCompile(`^yaml: line (\d+): (.*)$`)

// Parse reads one YAML document. A file that does not parse keeps what can
// be read of it (see readable); when nothing can, the syntax error is
// returned as a Problem, with Root left nil. A byte order mark at its start
// is not part of the text, so no line or column counts it.
func Parse(data []byte) *Doc {
	data = TrimBOM(data)
	d, syntax := parseWhole(data)
	if !syntax {
		return d
	}
	if r := readable(data); r != nil {
		return r
	}
	return d
}

// parseWhole reads one YAML document as it is, and tells whether it failed
// on a syntax error. A directive with no --- after it is the error, whatever
// the parser stopped at.
func parseWhole(data []byte) (*Doc, bool) {
	d, syntax := parseVersion(data)
	if syntax {
		if p := directiveProblem(string(data)); p != nil {
			d.Problems[0] = *p
		}
	}
	return d, syntax
}

// parseVersion reads one YAML document with its %YAML 1.2 directive read as
// 1.1, and tells whether it failed on a syntax error.
func parseVersion(data []byte) (*Doc, bool) {
	for {
		d, syntax := parseOnce(data)
		if !syntax {
			return d, false
		}
		older, ok := olderVersion(data, d.Problems[0].Detail)
		if !ok {
			return d, true
		}
		data = older
	}
}

// otherVersion is yaml.v3's error at a %YAML directive of a version other
// than 1.1. It counts the line from 0 and names none for the first.
var otherVersion = regexp.MustCompile(`^yaml: (?:line (\d+): )?found incompatible YAML document$`)

// version12 is a %YAML 1.2 directive up to its last digit.
var version12 = regexp.MustCompile(`^%YAML[ \t]+0*1\.0*2`)

// olderVersion is the text with the %YAML 1.2 directive that yaml.v3 refused
// written as 1.1, at the same width; ok is false when the error is another
// one. yaml.v3 reads YAML 1.2 but refuses its number, and the Swift build's
// parser takes it (ADR-177). Only the line the parser names is changed, so
// the same text inside a value stays.
func olderVersion(data []byte, detail string) (older []byte, ok bool) {
	m := otherVersion.FindStringSubmatch(detail)
	if m == nil {
		return nil, false
	}
	at, _ := strconv.Atoi(m[1])
	start := 0
	if at > 0 {
		breaks := lineBreak.FindAllIndex(data, at)
		if len(breaks) < at {
			return nil, false
		}
		start = breaks[at-1][1]
	}
	directive := version12.FindIndex(data[start:])
	if directive == nil {
		return nil, false
	}
	older = bytes.Clone(data)
	older[start+directive[1]-1] = '1'
	return older, true
}

// parseOnce reads one YAML document with the parser, and tells whether it
// failed on a syntax error.
func parseOnce(data []byte) (*Doc, bool) {
	d := &Doc{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var file yaml.Node
	if err := dec.Decode(&file); err != nil {
		if errors.Is(err, io.EOF) {
			d.Problems = append(d.Problems, Problem{Line: 1, Path: "/", Rule: "yaml_syntax", Message: "the file is empty"})
			return d, false
		}
		d.Problems = append(d.Problems, syntaxProblem(data, err))
		return d, true
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err == nil {
		line := secondDocument(string(data))
		if line == 0 {
			line = extra.Line
		}
		d.Problems = append(d.Problems, Problem{Line: line, Path: "/", Rule: "yaml_syntax", Message: secondNote})
		return d, false
	} else if !errors.Is(err, io.EOF) {
		d.Problems = append(d.Problems, syntaxProblem(data, err))
		return d, true
	}
	root := file.Content[0]
	if p := flowProblem(string(data), root); p != nil {
		d.Problems = append(d.Problems, *p)
		return d, true
	}
	placeEmpty(string(data), root)
	d.Root = root
	d.Value = d.convert(root, "")
	return d, false
}

// placeEmpty puts the empty value of a key written with ? at its key. The
// parser puts it at whatever follows the key, which can be the next entry
// or the end of the file, and the two builds' parsers name different places.
// A value with an anchor stays at the anchor, which both parsers name, and so
// does each alias of it (ADR-177).
func placeEmpty(text string, n *yaml.Node) {
	var lines []string
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		for i, c := range n.Content {
			if n.Kind == yaml.MappingNode && i%2 == 1 && c.Kind == yaml.ScalarNode && c.Value == "" && c.Anchor == "" && c.Style&^yaml.TaggedStyle == 0 {
				if lines == nil {
					lines = splitLines(text)
				}
				if k := n.Content[i-1]; questionBefore(lines, k.Line, k.Column) {
					c.Line, c.Column = k.Line, k.Column
				}
			}
			walk(c)
		}
	}
	walk(n)
}

// questionBefore tells whether the key at a line and a column is written
// with a ? before it, on its line or on a line above it with only blank
// lines and comments between.
func questionBefore(lines []string, line, column int) bool {
	if line < 1 || line > len(lines) {
		return false
	}
	r := []rune(lines[line-1])
	before := strings.TrimSpace(string(r[:min(max(column-1, 0), len(r))]))
	if before != "" {
		return before == "?" || strings.HasSuffix(before, " ?") || strings.HasSuffix(before, "\t?")
	}
	for l := line - 1; l >= 1; l-- {
		r := []rune(lines[l-1])
		if c := commentAt(r); c >= 0 {
			r = r[:c]
		}
		above := strings.TrimRight(string(r), " \t\r")
		if above == "" {
			continue
		}
		// The ? stands left of its key and after nothing but indicators, so
		// a value that ends with a ? is not one.
		return strings.HasSuffix(above, "?") && strings.Trim(above, " -?:") == "" && len(above) < column
	}
	return false
}

// ValueOf converts a node tree into plain JSON values, reporting nothing:
// a repeated key keeps its first value, and a date is its text.
func ValueOf(n *yaml.Node) any {
	d := &Doc{}
	return d.convert(n, "")
}

// syntaxProblem is a parser's error in the validator's words, with the
// parser's own message as its detail. For the unclosed-block messages the
// parser gives the line where the block starts, counted from 0.
func syntaxProblem(data []byte, err error) Problem {
	line, problem, given := lineOf(err.Error())
	line, message := syntaxProblemAt(string(data), line, given, problem)
	return Problem{Line: line, Path: "/", Rule: "yaml_syntax", Message: message, Detail: err.Error()}
}

func (d *Doc) convert(n *yaml.Node, path string) any {
	switch n.Kind {
	case yaml.AliasNode:
		return d.convert(n.Alias, path)
	case yaml.MappingNode:
		m := make(map[string]any, len(n.Content)/2)
		seen := map[string]int{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			key := k.Value
			child := path + "/" + EscapeToken(key)
			if first, ok := seen[key]; ok {
				d.Problems = append(d.Problems, Problem{Line: k.Line, Path: child, Rule: "duplicate_key",
					Message: fmt.Sprintf("key %q is already defined on line %d", key, first)})
				continue
			}
			seen[key] = k.Line
			m[key] = d.convert(v, child)
		}
		return m
	case yaml.SequenceNode:
		s := make([]any, 0, len(n.Content))
		for i, c := range n.Content {
			s = append(s, d.convert(c, path+"/"+strconv.Itoa(i)))
		}
		return s
	case yaml.ScalarNode:
		return d.scalar(n, path)
	}
	return nil
}

func (d *Doc) scalar(n *yaml.Node, path string) any {
	switch n.ShortTag() {
	case "!!null":
		return nil
	case "!!bool":
		var b bool
		if n.Decode(&b) == nil {
			return b
		}
	case "!!int":
		var i int64
		if n.Decode(&i) == nil {
			return json.Number(strconv.FormatInt(i, 10))
		}
		var u uint64
		if n.Decode(&u) == nil {
			return json.Number(strconv.FormatUint(u, 10))
		}
	case "!!float":
		var f float64
		if n.Decode(&f) == nil {
			s := strconv.FormatFloat(f, 'g', -1, 64)
			if _, err := strconv.ParseFloat(s, 64); err == nil && !strings.ContainsAny(s, "IN") {
				return json.Number(s)
			}
		}
	case "!!timestamp":
		d.Problems = append(d.Problems, Problem{Line: n.Line, Path: orRoot(path), Rule: "unquoted_date",
			Message: fmt.Sprintf("%s is read by YAML as a timestamp; quote it: \"%s\"", n.Value, n.Value)})
	}
	return n.Value
}

func orRoot(p string) string {
	if p == "" {
		return "/"
	}
	return p
}

// EscapeToken escapes one JSON pointer token.
func EscapeToken(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

// UnescapeToken reverses EscapeToken.
func UnescapeToken(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~1", "/"), "~0", "~")
}

// Pointer joins tokens into a JSON pointer, "/" for none.
func Pointer(tokens ...string) string {
	if len(tokens) == 0 {
		return "/"
	}
	var b strings.Builder
	for _, t := range tokens {
		b.WriteByte('/')
		b.WriteString(EscapeToken(t))
	}
	return b.String()
}

// Resolve follows a pointer's tokens from n. It returns the deepest node it
// reached and whether it reached the end. For a mapping key it returns the
// value node.
func Resolve(n *yaml.Node, tokens []string) (*yaml.Node, bool) {
	cur := n
	for _, t := range tokens {
		next := Child(cur, t)
		if next == nil {
			return cur, false
		}
		cur = next
	}
	return cur, true
}

// Child returns the value under key in a mapping, or the item at an index in
// a sequence, following aliases; nil when there is none.
func Child(n *yaml.Node, token string) *yaml.Node {
	n = Deref(n)
	if n == nil {
		return nil
	}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == token {
				return Deref(n.Content[i+1])
			}
		}
	case yaml.SequenceNode:
		i, err := strconv.Atoi(token)
		if err == nil && i >= 0 && i < len(n.Content) {
			return Deref(n.Content[i])
		}
	}
	return nil
}

// Key returns the key node for key in a mapping, or nil.
func Key(n *yaml.Node, key string) *yaml.Node {
	n = Deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i]
		}
	}
	return nil
}

// Deref follows an alias.
func Deref(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

// Pair is one key and value of a mapping.
type Pair struct {
	Key   *yaml.Node
	Value *yaml.Node
}

// Pairs lists a mapping's entries in document order; nil for anything else.
func Pairs(n *yaml.Node) []Pair {
	n = Deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	out := make([]Pair, 0, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, Pair{n.Content[i], Deref(n.Content[i+1])})
	}
	return out
}

// Items lists a sequence's items; nil for anything else.
func Items(n *yaml.Node) []*yaml.Node {
	n = Deref(n)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	out := make([]*yaml.Node, len(n.Content))
	for i, c := range n.Content {
		out[i] = Deref(c)
	}
	return out
}

// Str returns a scalar's text, or "" for anything else.
func Str(n *yaml.Node) string {
	n = Deref(n)
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return n.Value
}

// Int returns a scalar's integer as the schema check reads it, by its tag
// (ADR-178): 0x64, 0o144, 0b1100100, 1_00 and 0144 are all 100. A quoted
// number, a float, a value past int64 or anything else is no integer.
func Int(n *yaml.Node) (int64, bool) {
	n = Deref(n)
	if n == nil || n.Kind != yaml.ScalarNode || n.ShortTag() != "!!int" {
		return 0, false
	}
	var i int64
	if n.Decode(&i) != nil {
		return 0, false
	}
	return i, true
}

// IntText returns a scalar's integer in decimal, or its text when it holds
// no integer, so that a name or a sentence says the value read, not the
// way it was written.
func IntText(n *yaml.Node) string {
	if i, ok := Int(n); ok {
		return strconv.FormatInt(i, 10)
	}
	return Str(n)
}

// IsScalar reports whether n is a scalar.
func IsScalar(n *yaml.Node) bool {
	n = Deref(n)
	return n != nil && n.Kind == yaml.ScalarNode
}
