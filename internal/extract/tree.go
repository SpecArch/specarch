package extract

import (
	"bytes"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/disk"
	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

// The schema line of every root file a reader writes.
const SchemaLine = "# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/v1.10.0/schema/specarch-design-1.0.schema.json\n"

// Node builders. A tree is built from yaml.Node values, never from Go
// maps, so its keys keep the order they were added in.

func mapping(pairs ...any) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode}
	for i := 0; i+1 < len(pairs); i += 2 {
		set(m, pairs[i].(string), pairs[i+1])
	}
	return m
}

// set adds a key to a mapping; a nil value leaves it out.
func set(m *yaml.Node, key string, v any) {
	n := value(v)
	if n == nil {
		return
	}
	m.Content = append(m.Content, str(key), n)
}

func value(v any) *yaml.Node {
	switch v := v.(type) {
	case nil:
		return nil
	case *yaml.Node:
		return v
	case string:
		return str(v)
	case int:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(v)}
	case int64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(v, 10)}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v)}
	case []string:
		s := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
		for _, x := range v {
			s.Content = append(s.Content, str(x))
		}
		return s
	case []*yaml.Node:
		s := &yaml.Node{Kind: yaml.SequenceNode}
		s.Content = v
		return s
	}
	panic(fmt.Sprintf("extract: no YAML node for %T", v))
}

func str(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

// literal is a number written as it was read, such as a default of 0.50.
func literal(tag, s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: s}
}

func flow(n *yaml.Node) *yaml.Node {
	n.Style = yaml.FlowStyle
	return n
}

// citation is one entry of cites, written on one line.
func citation(source, clause, says string) *yaml.Node {
	return flow(mapping("source", source, "clause", clause, "says", says))
}

// Tree is a specification tree being written: its files by their path from
// the tree's root.
type Tree struct {
	files map[string]*yaml.Node
}

func newTree() *Tree { return &Tree{files: map[string]*yaml.Node{}} }

func (t *Tree) put(path string, n *yaml.Node) { t.files[path] = n }

// Write writes the tree into out, creating the folder. It writes only its
// own files; it never removes one. Before writing, every source's outline
// is completed with the clauses the tree cites of it, and every
// question's pointer is anchored in the tree.
func (t *Tree) Write(w *disk.Writer, out string) error {
	t.completeOutlines()
	t.anchorBlocks()
	names := make([]string, 0, len(t.files))
	for name := range t.files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		text, err := encode(t.files[name])
		if err != nil {
			return err
		}
		if name == "specarch.yaml" {
			text = append([]byte(SchemaLine), text...)
		}
		if err := w.WriteFile(filepath.Join(out, filepath.FromSlash(name)), text, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// WriteFragment writes an implementation fragment a reader wrote, with the
// note as its first comment.
func WriteFragment(w *disk.Writer, path string, n *yaml.Node, note string) error {
	text, err := encode(n)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	for _, line := range wrap(note, 76) {
		b.WriteString("# " + line + "\n")
	}
	b.Write(text)
	return w.WriteFile(path, b.Bytes(), 0o644)
}

// wrap breaks a text into lines of at most width characters, at spaces.
func wrap(text string, width int) []string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(text) {
		if line != "" && len(line)+1+len(w) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// completeOutlines adds to every source that lists its clauses each clause
// the tree cites of it that falls under none listed, so the outline holds
// everything the reader looked at: a file it set aside with a question, a
// section of a document a question is about. A clause only questions cite
// says so in its title; the validator warns of a citation outside the
// outline (source_clause), and gaps shows what each clause produced.
func (t *Tree) completeOutlines() {
	root := t.files[spec.RootFile]
	if root == nil {
		return
	}
	for _, src := range source.Pairs(source.Child(root, "sources")) {
		clauses := source.Child(src.Value, "clauses")
		if clauses == nil || len(source.Items(clauses)) == 0 {
			continue
		}
		var listed []string
		for _, cl := range source.Items(clauses) {
			if v := source.Str(source.Child(cl, "clause")); v != "" {
				listed = append(listed, v)
			}
		}
		inOutline := func(clause string) bool {
			for _, l := range listed {
				if spec.ClauseUnder(clause, l) {
					return true
				}
			}
			return false
		}
		cited := map[string]bool{} // clause -> only questions cite it
		var order []string
		var visit func(n *yaml.Node, inQuestion bool)
		visit = func(n *yaml.Node, inQuestion bool) {
			n = source.Deref(n)
			if n == nil {
				return
			}
			switch n.Kind {
			case yaml.MappingNode:
				for _, p := range source.Pairs(n) {
					if p.Key.Value == "cites" {
						for _, c := range source.Items(p.Value) {
							if source.Str(source.Child(c, "source")) != src.Key.Value {
								continue
							}
							clause := source.Str(source.Child(c, "clause"))
							if clause == "" || inOutline(clause) {
								continue
							}
							if only, seen := cited[clause]; !seen {
								cited[clause] = inQuestion
								order = append(order, clause)
							} else if only && !inQuestion {
								cited[clause] = false
							}
						}
						continue
					}
					visit(p.Value, inQuestion || p.Key.Value == "questions")
				}
			case yaml.SequenceNode:
				for _, item := range source.Items(n) {
					visit(item, inQuestion)
				}
			}
		}
		names := make([]string, 0, len(t.files))
		for name := range t.files {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			visit(t.files[name], false)
		}
		sort.Strings(order)
		for _, clause := range order {
			title := "Read for what cites it"
			if cited[clause] {
				title = "Set aside; the question that cites it says why"
			}
			clauses.Content = append(clauses.Content, flow(mapping("clause", clause, "title", title)))
		}
	}
}

// anchorBlocks makes every pointer a question of the tree blocks one that
// exists in the tree: a reader asks its question at the place an element
// would have had, and then leaves the element out, so the pointer is cut
// to the deepest element that exists and at most one missing key under it,
// the one the question is about, as the validator's question_block rule
// allows; a pointer whose element is not written blocks its section.
// Nothing else in the tree is a licence for a pointer that resolves to
// nothing, and validate refuses the tree for it.
func (t *Tree) anchorBlocks() {
	for _, file := range t.files {
		questions := child(file, "questions")
		if questions == nil || questions.Kind != yaml.MappingNode {
			continue
		}
		for i := 1; i < len(questions.Content); i += 2 {
			blocks := child(questions.Content[i], "blocks")
			if blocks == nil || blocks.Kind != yaml.SequenceNode {
				continue
			}
			var kept []*yaml.Node
			seen := map[string]bool{}
			for _, b := range blocks.Content {
				if b.Kind == yaml.ScalarNode {
					b.Value = t.anchor(b.Value)
				}
				if b.Kind == yaml.ScalarNode && seen[b.Value] {
					continue
				}
				seen[b.Value] = true
				kept = append(kept, b)
			}
			blocks.Content = kept
		}
	}
}

// anchor is the pointer cut to what the tree has, or the text as it is
// when it is a stage, a section, not a pointer, or resolves already.
func (t *Tree) anchor(text string) string {
	b, ok := spec.ParseBlock(text)
	if !ok || !b.IsPointer() {
		return text
	}
	n := t.element(b.Tokens[0], b.Tokens[1])
	if n == nil {
		return b.Tokens[0]
	}
	reached := 2
	for _, token := range b.Tokens[2:] {
		next := source.Child(n, token)
		if next == nil {
			break
		}
		n, reached = next, reached+1
	}
	if reached == len(b.Tokens) {
		return text
	}
	return "#" + source.Pointer(b.Tokens[:reached+1]...)
}

// element is the element of a section the tree writes, in whichever of
// its files holds it: a section may be spread over files, one per element.
func (t *Tree) element(section, name string) *yaml.Node {
	// A test is a folder of its own, its file the test itself.
	if section == "tests" {
		if e := t.files["tests/"+name+"/test.yaml"]; e != nil {
			return e
		}
	}
	for _, file := range t.files {
		if e := source.Child(child(file, section), name); e != nil {
			return e
		}
	}
	return nil
}

// ListStage lists a stage among the root file's stages, in life-cycle
// order, when it is not there yet.
func (t *Tree) ListStage(stage string) {
	root := t.files[spec.RootFile]
	if root == nil {
		return
	}
	have := map[string]bool{stage: true}
	stages := source.Child(root, "stages")
	for _, item := range source.Items(stages) {
		have[item.Value] = true
	}
	var list []string
	for _, s := range spec.Stages {
		if have[s] {
			list = append(list, s)
		}
	}
	if stages == nil {
		// The stages go after info, where a reader writes them.
		n := value(list)
		at := len(root.Content)
		for i := 0; i+1 < len(root.Content); i += 2 {
			if root.Content[i].Value == "info" {
				at = i + 2
			}
		}
		root.Content = append(root.Content[:at], append([]*yaml.Node{str("stages"), n}, root.Content[at:]...)...)
		return
	}
	*stages = *value(list)
}

// Files is the tree's file names, sorted.
func (t *Tree) Files() []string {
	var names []string
	for name := range t.files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func encode(n *yaml.Node) ([]byte, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// The root of every tree a reader writes: tracking origin, with the one
// code source read.
func rootFile(title, description string, stages []string, sources *yaml.Node) *yaml.Node {
	info := mapping("title", title, "version", "0.1.0", "description", block(description), "tracksOrigin", true)
	// The version line is quoted, as every specification writes it.
	root := mapping("specarch", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: metamodel.Current, Style: yaml.DoubleQuotedStyle}, "info", info)
	if len(stages) > 0 {
		set(root, "stages", stages)
	}
	set(root, "sources", sources)
	return root
}

// block is a text written as a YAML literal block.
func block(s string) *yaml.Node {
	n := str(s)
	n.Style = yaml.LiteralStyle
	return n
}

// codeSource is the source entry of the repository read.
func codeSource(r *Read, out string, clauses []*yaml.Node) (*yaml.Node, error) {
	url, err := relativeURL(out, r.Repository.Root)
	if err != nil {
		return nil, err
	}
	return mapping(
		"kind", "code",
		"title", "The code repository",
		"edition", r.Commit,
		"url", url,
		"clauses", clauses,
	), nil
}

// relativeURL is the repository's folder as seen from the tree's root.
func relativeURL(out, repo string) (string, error) {
	abs, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	// out may not exist yet: resolve the nearest folder that does.
	resolved, rest := abs, ""
	for {
		if r, err := filepath.EvalSymlinks(resolved); err == nil {
			resolved = filepath.Join(r, rest)
			break
		}
		parent := filepath.Dir(resolved)
		if parent == resolved {
			break
		}
		rest = filepath.Join(filepath.Base(resolved), rest)
		resolved = parent
	}
	rel, err := filepath.Rel(resolved, repo)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

// The stakeholder a tree with a question names: the reader cannot know who
// decides, so the reviewer renames it to the real role.
const owner = "system-owner"

func ownerStakeholder() *yaml.Node {
	return mapping(owner, mapping(
		"description", "Whoever owns the system that was read and answers for it; the reviewer replaces this with the real role.",
		"origin", "inferred",
		"why", "The surface names no one, and every question needs a stakeholder to decide it.",
	))
}

// kebab writes a name in kebab-case for a file name: loan_items and
// LoanItems both become loan-items.
func kebab(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case r == '_' || r == ' ' || r == '.' || r == '-':
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
				b.WriteByte('-')
			}
		case upperASCII(r):
			// A capital starts a word after a small letter or a digit; in a
			// run of capitals only the last starts one, and only when a
			// small letter follows it: HTTPServer is http-server, README
			// is readme, FSD-Login is fsd-login.
			if i > 0 && b.Len() > 0 && !strings.HasSuffix(b.String(), "-") && (!upperASCII(rs[i-1]) || i+1 < len(rs) && lowerASCII(rs[i+1])) {
				b.WriteByte('-')
			}
			b.WriteRune(r + ('a' - 'A'))
		default:
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), "-")
}

func upperASCII(r rune) bool { return r >= 'A' && r <= 'Z' }
func lowerASCII(r rune) bool { return r >= 'a' && r <= 'z' }
