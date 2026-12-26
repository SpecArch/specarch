package verified

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
)

// Strip is a file's text without the ticks of its elements, under either
// key: what an approval and a gate's lock are of. rel is the file's path
// relative to the specification's folder, with slashes, which says where
// its elements are. A file with no tick is given as it is. So is one the
// parser cannot read whole, and one whose ticks cannot be taken out
// without changing its content, since its digest must then not hide them.
func Strip(rel string, data []byte) []byte {
	if !bytes.Contains(data, []byte(Key)) {
		return data
	}
	out, _, err := without(rel, data, nil, Key, OldKey)
	if err != nil {
		return data
	}
	return out
}

// ErrUnreadable is why nothing is written into a file with a syntax error.
var ErrUnreadable = errors.New("the parser cannot read the file whole")

// Whole reports whether the parser read all of a file. A key given twice
// and an unquoted date are the author's errors in a file that is read.
func Whole(doc *source.Doc) bool {
	return doc.Root != nil && !slices.ContainsFunc(doc.Problems, func(p source.Problem) bool {
		return p.Rule != "duplicate_key" && p.Rule != "unquoted_date"
	})
}

// without takes the keys out of the elements of a file, of the ones only
// names by pointer when it is not nil, and gives the text and its value.
// It is an error when the text left does not hold exactly the rest.
func without(rel string, data []byte, only map[string]bool, keys ...string) ([]byte, any, error) {
	doc := source.Parse(data)
	if !Whole(doc) {
		return nil, nil, ErrUnreadable
	}
	var cuts [][2]int
	done := map[*yaml.Node]bool{}
	want := doc.Value
	for _, e := range inFile(rel, doc.Root) {
		if only != nil && !only[e.Pointer()] {
			continue
		}
		drop(want, valueTokens(rel, e), keys)
		if done[e.Node] {
			continue
		}
		done[e.Node] = true
		c, err := cutsOf(data, e.Node, keys)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %v", e.Pointer(), err)
		}
		cuts = append(cuts, c...)
	}
	if len(cuts) == 0 {
		return data, want, nil
	}
	sort.Slice(cuts, func(i, j int) bool { return cuts[i][0] < cuts[j][0] })
	var out []byte
	at := 0
	for _, c := range cuts {
		if c[0] < at {
			return nil, nil, errors.New("two ticks overlap")
		}
		out = append(out, data[at:c[0]]...)
		at = c[1]
	}
	out = append(out, data[at:]...)
	left := source.Parse(out)
	if !Whole(left) || !reflect.DeepEqual(left.Value, want) {
		return nil, nil, errors.New("the text without the tick does not hold what the element holds")
	}
	return out, want, nil
}

// valueTokens are an element's tokens in its own file: a test is its
// file's root.
func valueTokens(rel string, e Element) []string {
	if e.Tokens[0] == "tests" && strings.HasPrefix(rel, "tests/") {
		return nil
	}
	return e.Tokens
}

func drop(v any, tokens, keys []string) {
	for _, t := range tokens {
		m, ok := v.(map[string]any)
		if !ok {
			return
		}
		v = m[t]
	}
	if m, ok := v.(map[string]any); ok {
		for _, k := range keys {
			delete(m, k)
		}
	}
}

// cutsOf gives the parts of the text that hold the keys of a mapping.
func cutsOf(data []byte, n *yaml.Node, keys []string) ([][2]int, error) {
	var out [][2]int
	pairs := len(n.Content) / 2
	isCut := func(i int) bool { return i < pairs && slices.Contains(keys, n.Content[2*i].Value) }
	for i := 0; i < pairs; i++ {
		if !isCut(i) {
			continue
		}
		start, ok := keyAt(data, n.Content[2*i])
		if !ok {
			return nil, errors.New("its key is not where the parser says")
		}
		if n.Style&yaml.FlowStyle == 0 {
			line := bytes.LastIndexByte(data[:start], '\n') + 1
			if len(bytes.Trim(data[line:start], " ")) > 0 {
				return nil, errors.New("its key is not alone at the start of a line")
			}
			out = append(out, [2]int{line, BlockEnd(data, start, start-line)})
			continue
		}
		j := i
		for isCut(j + 1) {
			j++
		}
		if j+1 < pairs {
			next, ok := keyAt(data, n.Content[2*(j+1)])
			if !ok {
				return nil, errors.New("the key after it is not where the parser says")
			}
			out = append(out, [2]int{start, next})
		} else {
			v := n.Content[2*j+1]
			at, ok := source.OffsetOf(data, v.Line, v.Column)
			if !ok {
				return nil, errors.New("its value is not where the parser says")
			}
			end := flowEnd(data, at)
			if i > 0 {
				comma := len(bytes.TrimRight(data[:start], " \t\r\n")) - 1
				if comma < 0 || data[comma] != ',' {
					return nil, errors.New("no comma stands before it")
				}
				start = comma
			}
			out = append(out, [2]int{start, end})
		}
		i = j
	}
	return out, nil
}

// keyAt is the offset of a key, when the text there is that key.
func keyAt(data []byte, k *yaml.Node) (int, bool) {
	at, ok := source.OffsetOf(data, k.Line, k.Column)
	if !ok {
		return 0, false
	}
	text := source.TokenAt(data[at:])
	return at, text == k.Value || len(text) > 1 && (text[0] == '"' || text[0] == '\'')
}

// BlockEnd is the end of the entry of a block mapping whose key starts at
// an indentation: after its last line with content that is deeper, or a
// list item at the same depth. Blank lines and comments after that belong
// to what follows.
func BlockEnd(data []byte, start, indent int) int {
	lineEnd := func(at int) int {
		if i := bytes.IndexByte(data[at:], '\n'); i >= 0 {
			return at + i + 1
		}
		return len(data)
	}
	end := lineEnd(start)
	for at := end; at < len(data); {
		next := lineEnd(at)
		line := data[at:next]
		text := bytes.TrimLeft(line, " ")
		deep := len(line) - len(text)
		trimmed := bytes.TrimSpace(text)
		switch {
		case len(trimmed) == 0 || trimmed[0] == '#':
		case deep > indent || deep == indent && (bytes.HasPrefix(text, []byte("- ")) || string(trimmed) == "-"):
			end = next
		default:
			return end
		}
		at = next
	}
	return end
}

// flowEnd is the end of the flow collection or scalar that starts at an
// offset.
func flowEnd(data []byte, at int) int {
	if data[at] != '{' && data[at] != '[' {
		return at + len(source.TokenAt(data[at:]))
	}
	depth := 0
	for i := at; i < len(data); i++ {
		switch data[i] {
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				return i + 1
			}
		case '"', '\'':
			// A quote inside a plain word is part of the word.
			if !bytes.ContainsRune([]byte(" \t\n{[,:"), rune(data[i-1])) {
				continue
			}
			if t := source.TokenAt(data[i:]); len(t) > 1 {
				i += len(t) - 1
			}
		}
	}
	return len(data)
}

// Write gives the text of a file with the ticks of the elements named by
// pointer replaced: each is given the ticks set holds, or none when the
// list is empty. Every other byte stays. refused says why an element was
// left as it was.
func Write(rel string, data []byte, set map[string][]Tick) (out []byte, refused map[string]string) {
	refused = map[string]string{}
	doc := source.Parse(data)
	if !Whole(doc) {
		for p := range set {
			refused[p] = ErrUnreadable.Error()
		}
		return data, refused
	}
	shared := sharedNodes(doc.Root)
	found := map[string]Element{}
	for _, e := range inFile(rel, doc.Root) {
		found[e.Pointer()] = e
	}
	var ptrs []string
	for p, ticks := range set {
		e, ok := found[p]
		switch {
		case !ok:
			refused[p] = "the file does not hold it as an element"
		case e.Raw.Kind == yaml.AliasNode:
			refused[p] = "it is written as an alias (*), so a tick would stand at the anchor's element too"
		case shared[e.Node]:
			refused[p] = "its anchor (&) is read in another place too, so a tick would stand there as well"
		case len(ticks) > 0 && source.Child(e.Node, OldKey) != nil:
			refused[p] = "it holds " + OldKey + "; run specarch upgrade, which moves it to " + Key
		default:
			ptrs = append(ptrs, p)
		}
	}
	sort.Strings(ptrs)
	if out, err := write(rel, data, set, ptrs); err == nil {
		return out, refused
	}
	// One of them cannot be written: find which, and write the others.
	out = data
	for _, p := range ptrs {
		next, err := write(rel, out, set, []string{p})
		if err != nil {
			refused[p] = err.Error()
			continue
		}
		out = next
	}
	return out, refused
}

func write(rel string, data []byte, set map[string][]Tick, ptrs []string) ([]byte, error) {
	if len(ptrs) == 0 {
		return data, nil
	}
	only := map[string]bool{}
	for _, p := range ptrs {
		only[p] = true
	}
	bare, _, err := without(rel, data, only, Key)
	if err != nil {
		return nil, err
	}
	type insert struct {
		at   int
		text string
	}
	var inserts []insert
	for _, e := range inFile(rel, source.Parse(bare).Root) {
		ticks := set[e.Pointer()]
		if !only[e.Pointer()] || len(ticks) == 0 {
			continue
		}
		at, text, err := place(bare, e.Node, Key+": "+render(ticks))
		if err != nil {
			return nil, err
		}
		inserts = append(inserts, insert{at, text})
	}
	sort.Slice(inserts, func(i, j int) bool { return inserts[i].at < inserts[j].at })
	var out []byte
	at := 0
	for _, i := range inserts {
		out = append(append(out, bare[at:i.at]...), i.text...)
		at = i.at
	}
	out = append(out, bare[at:]...)
	// Read the result again: without its ticks it must be the file
	// without its ticks, and each element must hold the ticks given.
	before, _, err := without(rel, data, nil, Key, OldKey)
	if err != nil {
		return nil, err
	}
	after, _, err := without(rel, out, nil, Key, OldKey)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(before, after) {
		return nil, errors.New("a tick there would change more than its own line")
	}
	for _, e := range inFile(rel, source.Parse(out).Root) {
		if !only[e.Pointer()] {
			continue
		}
		got, _ := Ticks(source.Child(e.Node, Key))
		if !slices.EqualFunc(got, set[e.Pointer()], func(a, b Tick) bool {
			return a.By == b.By && a.Name == b.Name && a.At == b.At && a.Text == b.Text
		}) {
			return nil, errors.New("the tick does not read back as it was written")
		}
	}
	return out, nil
}

// place is where an element's first key goes, and the text to write there.
func place(data []byte, n *yaml.Node, pair string) (int, string, error) {
	if len(n.Content) == 0 {
		at, ok := source.OffsetOf(data, n.Line, n.Column)
		if !ok || data[at] != '{' {
			return 0, "", errors.New("its opening brace is not where the parser says")
		}
		return at + 1, pair, nil
	}
	first, ok := keyAt(data, n.Content[0])
	if !ok {
		return 0, "", errors.New("its first key is not where the parser says")
	}
	if n.Style&yaml.FlowStyle != 0 {
		return first, pair + ", ", nil
	}
	line := bytes.LastIndexByte(data[:first], '\n') + 1
	if len(bytes.Trim(data[line:first], " ")) > 0 {
		return 0, "", errors.New("its first key is not alone at the start of a line")
	}
	eol := "\n"
	if i := bytes.IndexByte(data[first:], '\n'); i > 0 && data[first+i-1] == '\r' {
		eol = "\r\n"
	}
	return line, string(data[line:first]) + pair + eol, nil
}

// sharedNodes are the nodes an alias reaches, with everything under them.
func sharedNodes(root *yaml.Node) map[*yaml.Node]bool {
	out := map[*yaml.Node]bool{}
	var mark, walk func(n *yaml.Node)
	mark = func(n *yaml.Node) {
		if n == nil || out[n] {
			return
		}
		out[n] = true
		for _, c := range n.Content {
			mark(c)
		}
		mark(n.Alias)
	}
	walk = func(n *yaml.Node) {
		if n.Kind == yaml.AliasNode {
			mark(n.Alias)
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	walk(root)
	return out
}

// render is the ticks on one line: one as a mapping, several as a list. A
// tick read from the file keeps its extension keys.
func render(ticks []Tick) string {
	var parts []string
	for _, t := range ticks {
		fields := []string{"by: " + t.By, "name: " + quoted(t.Name), "at: " + quoted(t.At), "text: " + quoted(t.Text)}
		for _, p := range source.Pairs(t.Node) {
			switch p.Key.Value {
			case "by", "name", "at", "text":
			default:
				fields = append(fields, flow(p.Key)+": "+flow(p.Value))
			}
		}
		parts = append(parts, "{ "+strings.Join(fields, ", ")+" }")
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func quoted(s string) string {
	return flow(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.DoubleQuotedStyle, Value: s})
}

// flow is a value in flow form on one line, without comments.
func flow(n *yaml.Node) string {
	var clean func(n *yaml.Node) *yaml.Node
	clean = func(n *yaml.Node) *yaml.Node {
		n = source.Deref(n)
		c := &yaml.Node{Kind: n.Kind, Tag: n.Tag, Value: n.Value, Style: n.Style}
		if n.Kind != yaml.ScalarNode {
			c.Style = yaml.FlowStyle
		} else if n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
			c.Style = yaml.DoubleQuotedStyle
		}
		for _, x := range n.Content {
			c.Content = append(c.Content, clean(x))
		}
		return c
	}
	out, err := yaml.Marshal(clean(n))
	if err != nil {
		return `""` // a node built here always has a form
	}
	return strings.TrimSpace(string(out))
}
