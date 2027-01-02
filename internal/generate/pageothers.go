package generate

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/mdbook"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/verified"
)

// leftPart is a part of the specification no book shows: a value, or a
// whole mapping or list none of whose values is shown.
type leftPart struct {
	file     string // the implementation file it stands in, "" for the design
	tokens   []string
	node     *yaml.Node
	pointers []string // the ids of what it holds
}

// lineRange is a run of lines, from at up to end.
type lineRange struct{ at, end int }

// others finds what no book shows, gives every element its place, and adds
// the tab Others.
func (p *pager) others(root *yaml.Node, state *State) {
	p.at, p.given = map[string]bool{}, map[*yaml.Node]bool{}
	whole := []lineRange{{0, len(p.lines)}}
	var front []lineRange
	for _, l := range p.lines {
		if l.front {
			front = append(front, lineRange{l.at, l.at + 1})
		}
	}
	for _, s := range source.Pairs(source.Deref(root)) {
		where, node := whole, source.Deref(s.Value)
		if s.Key.Value == "info" || source.IsScalar(node) {
			where = front
		}
		p.walk([]string{s.Key.Value}, node, where, nil)
	}
	for _, impl := range p.impls {
		p.implementation(impl, whole)
	}

	tab := &PageTab{ID: p.unique("others"), Name: tr("Others"), Kind: "others", Left: len(p.parts)}
	if len(p.noBooks) > 0 {
		tab.Parts = append(tab.Parts, p.booksNotWritten())
	}
	if len(p.parts) > 0 {
		tab.Parts = append(tab.Parts, p.leftTable())
	}
	if parts := state.Site; parts != nil {
		if len(parts.Problems) > 0 {
			tab.Parts = append(tab.Parts, p.problemList(parts.Problems))
		}
		if part, ok := p.pictures("workflows", tr("Workflow diagrams"), "image", parts.Workflows); ok {
			tab.Parts = append(tab.Parts, part)
		}
		part, ok := p.pictures("screens", tr("Screens"), "screen", parts.Previews)
		var why []string
		if parts.NoPreviews != "" {
			why = append(why, fmt.Sprintf(tr("No screen previews: %s"), parts.NoPreviews))
		}
		for _, name := range sortedKeys(parts.NoPreview) {
			why = append(why, fmt.Sprintf(tr("No preview of the page %s: %s"), name, parts.NoPreview[name]))
		}
		if !ok && len(why) > 0 {
			part = PagePart{Name: "screens", Blocks: []*PageBlock{p.othersHeading("screens", tr("Screens"))}}
		}
		for _, w := range why {
			part.Blocks = append(part.Blocks, &PageBlock{Kind: "paragraph", Text: plainSpans(w)})
		}
		if len(part.Blocks) > 0 {
			tab.Parts = append(tab.Parts, part)
		}
	}
	tab.Parts = append(tab.Parts, p.projectParts(tab.ID, "")...)
	if len(tab.Parts) > 0 {
		p.page.Tabs = append(p.page.Tabs, tab)
	}
}

// walk gives the value at tokens its place and finds what of it no book
// shows. where are the lines about what holds it, and holder the line its
// holder stands at. It says whether a book shows any of it.
func (p *pager) walk(tokens []string, n *yaml.Node, where []lineRange, holder *pageLine) bool {
	n = source.Deref(n)
	if p.given[n] && !p.known[source.Pointer(tokens...)] {
		// Its holder's line gives the whole of it.
		if holder != nil && n.Kind != yaml.ScalarNode {
			p.putAll(holder.pointers, tokens, n)
		}
		return true
	}
	if n == nil || n.Kind == yaml.ScalarNode || len(n.Content) == 0 {
		pointer := source.Pointer(tokens...)
		if p.known != nil && !p.known[pointer] || p.known == nil && p.shows(tokens, n, where) {
			return true
		}
		p.left[pointer] = true
		p.parts = append(p.parts, leftPart{tokens: tokens, node: n})
		return false
	}
	best, about := p.about(tokens, n, where)
	if best == nil {
		best = holder
	}
	if len(tokens) == 1 && !spec.IsOneObject(tokens[0]) {
		about = where // its entries stand in every document
	}
	if about == nil {
		about = where
		if len(tokens) == 2 && tokens[0] != "info" && tokens[0] != "paths" && !spec.IsOneObject(tokens[0]) {
			about = nil // no line is about the entry
		}
	}
	start, any := len(p.parts), false
	ids := []string{anchor(source.Pointer(tokens...))}
	held := map[string]*yaml.Node{}
	if n.Kind == yaml.MappingNode {
		for _, c := range source.Pairs(n) {
			held[c.Key.Value] = c.Value
		}
	}
	p.said(n, about)
	name := source.Deref(held["name"])
	if e := entryNames(tokens, n); e != nil {
		p.entry = e
	}
	if best != nil && name != nil && slices.ContainsFunc(best.names, func(s string) bool { return s == strings.TrimSpace(name.Value) }) {
		p.given[name] = true // the line it stands at has its name
	}
	child := func(token string, v *yaml.Node) bool {
		return p.walk(append(slices.Clone(tokens), token), v, about, best)
	}
	if n.Kind == yaml.MappingNode {
		for _, c := range source.Pairs(n) {
			if child(c.Key.Value, c.Value) {
				any = true
			}
		}
		// type: object beside properties says no more than they do.
		if held["properties"] != nil && source.Str(held["type"]) == "object" && any {
			p.parts = slices.DeleteFunc(p.parts, func(l leftPart) bool {
				return len(l.tokens) == len(tokens)+1 && l.tokens[len(tokens)] == "type" && source.Pointer(l.tokens[:len(tokens)]...) == source.Pointer(tokens...)
			})
		}
	} else {
		for i, item := range n.Content {
			if child(fmt.Sprint(i), item) {
				any = true
			}
		}
	}
	if !any && !(len(tokens) == 1 && best != nil) {
		// None of it is shown: it is one part, which holds what it holds.
		for _, l := range p.parts[start:] {
			ids = append(ids, l.pointers...)
		}
		p.parts = append(p.parts[:start], leftPart{tokens: tokens, node: n, pointers: ids})
		return false
	}
	if best != nil {
		p.put(best.pointers, ids...)
	} else if start < len(p.parts) {
		p.parts[start].pointers = append(p.parts[start].pointers, ids...)
	} else if len(p.lines) > 0 {
		p.put(p.lines[0].pointers, ids...)
	}
	return true
}

// implementation finds what no book shows of an implementation file. A
// pointer of the page is one of the design, so a value of the file gets no
// id: each part stands under the name of its file, with its line. A value
// of one word is looked for in the lines that name what holds it. With no
// such line it is not shown, so that it stands in Others.
func (p *pager) implementation(impl Implementation, whole []lineRange) {
	root := source.Deref(impl.Node)
	if root == nil || root.Kind != yaml.MappingNode {
		return
	}
	p.entry = nil
	name := path.Base(impl.Rel)
	if p.in.Place != nil {
		for _, s := range source.Pairs(root) {
			if _, at := p.in.Place(s.Value); at != "" {
				name = at[:strings.LastIndexByte(at, ':')]
				break
			}
		}
	}
	p.fileNames[impl.Rel] = name
	// What a book says of the file itself stands under the heading with
	// its title, before the first heading below that one.
	var lead []lineRange
	if title := str(get(root, "info"), "title"); title != "" {
		for _, l := range p.lines {
			if l.level > 0 && hasWord(l.text, title) {
				end := l.at + 1
				for end < l.end && p.lines[end].level == 0 {
					end++
				}
				lead = append(lead, lineRange{l.at, end})
			}
		}
	}
	for _, s := range source.Pairs(root) {
		tokens, node := []string{s.Key.Value}, source.Deref(s.Value)
		switch {
		case s.Key.Value == "implements" || source.IsScalar(node):
			// No book says which file and version the file implements,
			// nor its meta-model: only a mark shows such a value.
			p.fileWalk(impl.Rel, tokens, node, nil, nil, nil)
		case s.Key.Value == "info":
			p.fileWalk(impl.Rel, tokens, node, lead, nil, lead)
		default:
			p.fileWalk(impl.Rel, tokens, node, whole, nil, nil)
		}
	}
}

// fileWalk finds what no book shows of the value at tokens in an
// implementation file. whole are the lines of the page the file can stand
// in, where the lines about what holds the value, and under the lines that
// what holds it was looked for in, when those are not the whole page. It
// says whether a book shows any of it.
func (p *pager) fileWalk(file string, tokens []string, n *yaml.Node, whole, under, where []lineRange) bool {
	n = source.Deref(n)
	key := file + "#" + source.Pointer(tokens...)
	if n == nil || n.Kind == yaml.ScalarNode || len(n.Content) == 0 {
		if p.known != nil && !p.known[key] || p.known == nil && (p.given[n] || p.shows(tokens, n, where)) {
			return true
		}
		p.left[key] = true
		p.parts = append(p.parts, leftPart{file: file, tokens: tokens, node: n})
		return false
	}
	// The lines with the name of the entry are looked for under the
	// headings of what holds it. A key of the root and its entries stand
	// in every document, so they are looked for on the whole page. That is
	// sure only where a line shows a sentence of the entry.
	look, next := whole, []lineRange(nil)
	if where != nil && (len(tokens) > 2 || !p.marked(n)) {
		// A heading that only has the word of the holder in it can lead
		// away, so the lines the holder was looked for in count too.
		look = append(p.near(where), under...)
		next = look
	}
	best, about := p.about(tokens, n, look)
	if len(about) > 0 {
		where = about
	}
	p.said(n, where)
	if name := source.Deref(get(n, "name")); n.Kind == yaml.MappingNode && name != nil && name.Kind == yaml.ScalarNode && strings.TrimSpace(name.Value) != "" {
		// A line gives a name when it starts with it, or when it has it
		// beside the key of what holds it, as language Go 1.26. Such a
		// line gives each other value of the mapping that stands in it.
		value, holder := strings.TrimSpace(name.Value), tokens[len(tokens)-1]
		if !hasLetter(holder) && len(tokens) > 1 {
			holder = tokens[len(tokens)-2]
		}
		holder = strings.TrimSuffix(plainName(holder), "s")
		if best != nil && slices.Contains(best.names, value) {
			p.given[name] = true
		}
		for _, r := range where {
			for _, l := range p.lines[r.at:r.end] {
				if holder == "" || !hasWord(l.text, value) || !strings.Contains(l.plain(), holder) {
					continue
				}
				p.given[name] = true
				for _, c := range source.Pairs(n) {
					if c.Value.Kind == yaml.ScalarNode && len(strings.TrimSpace(c.Value.Value)) > 1 && hasWord(l.text, strings.TrimSpace(c.Value.Value)) {
						p.given[c.Value] = true
					}
				}
			}
		}
	}
	start, any := len(p.parts), false
	if n.Kind == yaml.MappingNode {
		for _, c := range source.Pairs(n) {
			if p.fileWalk(file, append(slices.Clone(tokens), c.Key.Value), c.Value, whole, next, where) {
				any = true
			}
		}
	} else {
		for i, item := range n.Content {
			if p.fileWalk(file, append(slices.Clone(tokens), fmt.Sprint(i)), item, whole, next, where) {
				any = true
			}
		}
	}
	if !any {
		// None of it is shown: it is one part.
		p.parts = append(p.parts[:start], leftPart{file: file, tokens: tokens, node: n})
		return false
	}
	return true
}

// marked says whether a line of the page shows a sentence of a value.
func (p *pager) marked(n *yaml.Node) bool {
	n = source.Deref(n)
	if n == nil {
		return false
	}
	if k, ok := p.number[n]; ok && len(p.first[k]) > 0 {
		return true
	}
	return n.Kind != yaml.ScalarNode && slices.ContainsFunc(n.Content, p.marked)
}

// near are the lines under the headings that lines stand under.
func (p *pager) near(where []lineRange) []lineRange {
	var out []lineRange
	for _, r := range where {
		under := r
		for at := r.at; at >= 0; at-- {
			if h := p.lines[at]; h.level > 0 && h.end > r.at {
				under = lineRange{h.at, h.end}
				break
			}
		}
		out = append(out, under)
	}
	return out
}

// entryNames are the names a line can give an entry by, nil for what is no
// entry.
func entryNames(tokens []string, n *yaml.Node) []string {
	switch {
	case len(tokens) == 3 && tokens[0] == "paths":
		return []string{plainName(tokens[2] + tokens[1]), plainName(tokens[1] + tokens[2]), plainName(str(n, "operationId"))}
	case len(tokens) == 2 && tokens[0] != "paths" && !spec.IsOneObject(tokens[0]):
		return []string{plainName(tokens[1])}
	case len(tokens) == 1:
		return []string{plainName(tokens[0])}
	}
	return nil
}

// said notes the keys of a field that a book gives in other words: a type
// and its format are one word, and its bounds are a phrase. The documents
// write both with typeText and limits, so a key is given where leaving it
// out would change the text that stands in a line about the field.
func (p *pager) said(n *yaml.Node, where []lineRange) {
	if n.Kind != yaml.MappingNode || get(n, "type") == nil && get(n, "$ref") == nil {
		return
	}
	for i, write := range []func(*yaml.Node) string{typeText, limits} {
		text := write(n)
		// The books print a pattern as code, without the signs around it.
		if text == "" || !p.stands(strings.ReplaceAll(text, "`", ""), where) {
			continue
		}
		for k := 0; k+1 < len(n.Content); k += 2 {
			without := *n
			without.Content = slices.Concat(n.Content[:k], n.Content[k+2:])
			// The word for a type gives the type, also where the format
			// alone makes the word, such as uuid.
			if i == 0 && n.Content[k].Value == "type" || write(&without) != text {
				p.given[source.Deref(n.Content[k+1])] = true
			}
		}
	}
}

func (p *pager) stands(text string, where []lineRange) bool {
	for _, r := range where {
		for _, l := range p.lines[r.at:r.end] {
			if hasWord(l.text, text) {
				return true
			}
		}
	}
	return false
}

// putAll gives a value and all it holds the same place.
func (p *pager) putAll(at *[]string, tokens []string, n *yaml.Node) {
	n = source.Deref(n)
	if n == nil || n.Kind == yaml.ScalarNode {
		return
	}
	p.put(at, anchor(source.Pointer(tokens...)))
	for _, c := range source.Pairs(n) {
		p.putAll(at, append(slices.Clone(tokens), c.Key.Value), c.Value)
	}
	if n.Kind == yaml.SequenceNode {
		for i, c := range n.Content {
			p.putAll(at, append(slices.Clone(tokens), fmt.Sprint(i)), c)
		}
	}
}

func (p *pager) put(at *[]string, ids ...string) {
	for _, id := range ids {
		if !p.at[id] {
			p.at[id], p.ids[id] = true, true
			*at = append(*at, id)
		}
	}
}

// about finds the lines about an entry: those that start with its name, and
// among them, when a book shows its values, those that lead to a value. The
// best leads to the most values; a heading comes before a row.
func (p *pager) about(tokens []string, n *yaml.Node, where []lineRange) (*pageLine, []lineRange) {
	names := []string{tokens[len(tokens)-1]}
	if len(tokens) == 2 && tokens[0] == "paths" {
		names = nil // a path has no line of its own; its operations have
	}
	if len(tokens) == 3 && tokens[0] == "paths" {
		names = []string{tokens[2] + " " + tokens[1], str(n, "operationId")}
	}
	if name := str(n, "name"); name != "" && len(names) > 0 && !hasLetter(names[0]) {
		names = append(names, name) // an item of a list is known by its name
	}
	shown := map[int]bool{}
	var values func(*yaml.Node)
	values = func(n *yaml.Node) {
		n = source.Deref(n)
		if n == nil {
			return
		}
		if k, ok := p.number[n]; ok {
			for _, l := range p.first[k] {
				shown[l.at] = true
			}
		}
		if n.Kind != yaml.ScalarNode {
			for _, c := range n.Content {
				values(c)
			}
		}
	}
	values(n)
	score := func(l *pageLine) int {
		k := 0
		for at := range shown {
			if at >= l.at && at < l.end {
				k++
			}
		}
		return k
	}
	var best *pageLine
	most := -1
	var with, all, titled []lineRange
	for _, name := range names {
		if name == "" || !hasLetter(name) && !(len(tokens) > 2 && tokens[len(tokens)-2] == "responses") {
			continue
		}
		about := slices.Clone(p.named[plainName(name)])
		if len(tokens) < 4 {
			// A heading such as States of Loan is about the entry too.
			for _, l := range p.lines {
				if l.level > 1 && !slices.Contains(about, l) && hasWord(l.text, name) {
					about = append(about, l)
				}
			}
		}
		for _, l := range about {
			if !within(where, l.at) {
				continue
			}
			k := score(l)
			all = append(all, lineRange{l.at, l.end})
			if k > 0 {
				with = append(with, lineRange{l.at, l.end})
			} else if l.head == "" && len(tokens) == 2 {
				titled = append(titled, lineRange{l.at, l.end})
			}
			if k > most || k == most && best.level == 0 && l.level > 0 {
				best, most = l, k
			}
		}
	}
	if len(with) > 0 {
		all = append(with, titled...)
	}
	if best == nil {
		// No line has its name: it stands where its first value does.
		for at := range shown {
			if within(where, at) && (best == nil || at < best.at) {
				best = p.lines[at]
			}
		}
	}
	return best, all
}

func hasLetter(s string) bool { return strings.IndexFunc(s, unicode.IsLetter) >= 0 }

func within(where []lineRange, at int) bool {
	for _, r := range where {
		if at >= r.at && at < r.end {
			return true
		}
	}
	return false
}

// shows says whether a book shows a value. A value of several words is
// shown where both its marks are. A value of one word, a number or a
// boolean is looked for in the lines about what holds it, and has to be a
// telling word or to stand with its key; when that is not sure, the value
// is not shown, so that it stands in Others.
func (p *pager) shows(tokens []string, n *yaml.Node, where []lineRange) bool {
	extension := slices.ContainsFunc(tokens, func(t string) bool { return strings.HasPrefix(t, "x-") })
	if n == nil {
		return false
	}
	if k, ok := p.number[n]; ok {
		if len(p.first[k]) > 0 && len(p.last[k]) > 0 {
			return true
		}
		text := plainName(n.Value)
		return !extension && slices.ContainsFunc(p.loose, func(l string) bool { return strings.Contains(l, text) })
	}
	if extension {
		return false
	}
	key := tokens[len(tokens)-1]
	if _, err := fmt.Sscanf(key, "%d", new(int)); err == nil && len(tokens) > 1 {
		key = tokens[len(tokens)-2]
	}
	key = strings.TrimSuffix(plainName(key), "s")
	value := strings.TrimSpace(n.Value)
	telling := n.Tag == "!!str" && len([]rune(value)) >= 4
	if title := p.sources[value]; title != "" && key == "source" && p.stands(title, where) {
		return true
	}
	for _, r := range where {
		for _, l := range p.lines[r.at:r.end] {
			withKey := key != "" && strings.Contains(l.plain(), key)
			switch {
			case n.Tag == "!!bool" && value == "true":
				if withKey {
					return true
				}
			case value == "" || n.Tag == "!!null" || n.Tag == "!!bool" || n.Kind != yaml.ScalarNode:
			case (telling || withKey) && hasWord(l.text, value):
				return true
			}
		}
	}
	// Another table gives it too, in a line that names the entry, such as
	// the requirements a table satisfies. A word that says little by
	// itself, such as string, does not count there.
	if !telling || strings.IndexFunc(value, func(r rune) bool { return unicode.IsDigit(r) || unicode.IsUpper(r) || r == '-' || r == '.' }) < 0 {
		return false
	}
	for _, l := range p.lines {
		if hasWord(l.text, value) {
			if slices.ContainsFunc(p.entry, func(e string) bool { return e != "" && strings.Contains(l.plain(), e) }) {
				return true
			}
		}
	}
	return false
}

// hasWord says whether a text holds a word that is not part of a longer one.
func hasWord(text, word string) bool {
	inWord := func(r rune, size int) bool {
		return size > 0 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_')
	}
	for from := 0; ; {
		i := strings.Index(text[from:], word)
		if i < 0 {
			return false
		}
		i += from
		if !inWord(utf8.DecodeLastRuneInString(text[:i])) && !inWord(utf8.DecodeRuneInString(text[i+len(word):])) {
			return true
		}
		from = i + len(word)
	}
}

func (p *pager) othersHeading(name, text string) *PageBlock {
	return &PageBlock{Kind: "heading", Level: 1, ID: p.unique("others/" + name), Text: plainSpans(text)}
}

// booksNotWritten names each book that has no tab, because the
// specification holds no data for it, with the reason and the first key
// to fill (ADR-278).
func (p *pager) booksNotWritten() PagePart {
	out := PagePart{Name: "no-books", Blocks: []*PageBlock{
		p.othersHeading("no-books", tr("Books that are not written")),
		{Kind: "paragraph", Text: plainSpans(tr("The specification holds no data for these books, so this page has no tab for them and specarch document books does not write them. Each line gives the reason and the first part to write."))},
	}}
	for _, b := range p.noBooks {
		out.Blocks = append(out.Blocks, &PageBlock{Kind: "paragraph", Text: append([]PageSpan{{Text: b.Name, Code: true}}, plainSpans(": "+tr(b.Reason))...)})
	}
	return out
}

// leftTable lists the parts no book shows by section, each with its place.
func (p *pager) leftTable() PagePart {
	out := PagePart{Name: "left", Blocks: []*PageBlock{
		p.othersHeading("left", tr("Parts that no book shows")),
		{Kind: "paragraph", Text: plainSpans(fmt.Sprintf(tr("%d parts of the specification stand in no book of this page. Each one is here with its value and its place, so that nothing of the specification is missing. A part that a book shows in other words, or in a drawing only, is here too. A part of an implementation file stands under the name of its file."), len(p.parts)))},
	}}
	var table *PageBlock
	section, first := "", true
	for _, l := range p.parts {
		// A section of the design, or an implementation file.
		of, row := l.tokens[0], "others"
		if l.file != "" {
			of = p.fileNames[l.file]
			row = "others/" + anchor(of)
		}
		if first || of != section {
			section, first = of, false
			table = &PageBlock{Kind: "table", Rows: []PageRow{{Cells: [][]PageSpan{plainSpans(tr("Part")), plainSpans(tr("Value")), plainSpans(tr("Place"))}}}}
			out.Blocks = append(out.Blocks, &PageBlock{Kind: "heading", Level: 2, ID: p.unique("others/left/" + anchor(section)), Text: plainSpans(section)}, table)
		}
		pointer, place := source.Pointer(l.tokens...), ""
		if p.in.Place != nil && l.node != nil {
			as := l.node
			if o := p.origin[source.Deref(as)]; o != nil {
				as = o // a tick beside it made a copy of it
			}
			if written, at := p.in.Place(as); at != "" {
				pointer, place = written, at
			}
		}
		if place == "" {
			place = tr("not written in a file")
		}
		table.Rows = append(table.Rows, PageRow{ID: p.unique(row + anchor(pointer)), Cells: [][]PageSpan{
			{{Text: pointer, Code: true}}, {{Text: written(l.node), Code: true}}, {{Text: place, Place: true}}}})
		p.put(&table.Rows[len(table.Rows)-1].Pointers, l.pointers...)
	}
	return out
}

// written is a value as YAML, without its comments.
func written(n *yaml.Node) string {
	var bare func(n *yaml.Node) *yaml.Node
	bare = func(n *yaml.Node) *yaml.Node {
		n = source.Deref(n)
		if n == nil {
			return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
		}
		out := yaml.Node{Kind: n.Kind, Tag: n.Tag, Value: n.Value, Style: n.Style &^ yaml.TaggedStyle}
		for _, c := range n.Content {
			out.Content = append(out.Content, bare(c))
		}
		return &out
	}
	n = bare(n)
	if n.Kind == yaml.ScalarNode {
		if n.Value == "" {
			return `""`
		}
		return n.Value
	}
	var b strings.Builder
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	if err := e.Encode(n); err != nil {
		return fmt.Sprintf(tr("the value cannot be written as YAML: %v"), err)
	}
	return strings.TrimSpace(b.String())
}

// problemPlace is the file, line and column that a line or a note of the
// problems file starts with.
var problemPlace = regexp.MustCompile(`^[^\s:]+:\d+:\d+: `)

// problemList is every problem of the problems file, in its order.
func (p *pager) problemList(listed []Listed) PagePart {
	table := &PageBlock{Kind: "table", Rows: []PageRow{{Cells: [][]PageSpan{plainSpans(tr("Problem")), plainSpans(tr("Kind")), plainSpans(tr("What it says")), plainSpans(tr("Entry"))}}}}
	for _, l := range listed {
		kind := l.Severity
		if kind == "question" {
			kind = tr("open question")
		}
		entry := []PageSpan{}
		if l.Pointer != "" {
			s := PageSpan{Text: l.Pointer, Code: true}
			if at, ok := deepestShown(p.at, anchor(l.Pointer)); ok {
				s.To = at
			}
			entry = append(entry, s)
		}
		// A line of the problems file starts with its file, line and column,
		// and each of its notes does too.
		var says []PageSpan
		for i, line := range append([]string{l.Line}, l.Notes...) {
			if i > 0 {
				says = append(says, PageSpan{Text: "\n"})
			}
			at := problemPlace.FindString(line)
			if at != "" {
				says = append(says, PageSpan{Text: at, Place: true})
			}
			says = append(says, PageSpan{Text: line[len(at):]})
		}
		table.Rows = append(table.Rows, PageRow{ID: p.unique("problem-" + anchor(l.ID)), Cells: [][]PageSpan{plainSpans(l.ID), plainSpans(kind), says, entry}})
	}
	return PagePart{Name: "problems", Blocks: []*PageBlock{
		p.othersHeading("problems", tr("All problems and open questions")),
		{Kind: "paragraph", Text: plainSpans(tr("Every problem of the specification, as the problems file lists them, with the entry that it concerns."))},
		table,
	}}
}

// pictures is a part with one picture for each name.
func (p *pager) pictures(name, title, kind string, files map[string]string) (PagePart, bool) {
	if len(files) == 0 {
		return PagePart{}, false
	}
	out := PagePart{Name: name, Blocks: []*PageBlock{p.othersHeading(name, title)}}
	for _, k := range sortedKeys(files) {
		out.Blocks = append(out.Blocks,
			&PageBlock{Kind: "heading", Level: 2, ID: p.unique("others/" + name + "/" + anchor(k)), Text: plainSpans(k)},
			&PageBlock{Kind: kind, Code: files[k], Alt: title + ": " + k})
	}
	return out, true
}

// folders are the folders of the project's own parts, each a tab. The parts
// of a folder with the name of a book go to the tab Others, since a
// project's part never stands for a book. That holds for each book of
// BookNames, also for one that has no tab because the specification holds
// no data for it (ADR-278).
func (p *pager) folders() []string {
	var tabs []string
	books := BookNames()
	for i, part := range p.in.Parts {
		if part.Tab == "" {
			continue
		}
		if slices.Contains(books, slug(part.Tab)) {
			p.in.Parts[i].Tab, p.in.Parts[i].Name = "", part.Tab+"/"+part.Name
			continue
		}
		if !slices.Contains(tabs, part.Tab) {
			tabs = append(tabs, part.Tab)
		}
	}
	return tabs
}

// project adds the tabs of the folders after the books.
func (p *pager) project(folders []string) {
	at := slices.IndexFunc(p.page.Tabs, func(t *PageTab) bool { return t.Kind == "others" })
	if at < 0 {
		at = len(p.page.Tabs)
	}
	for i, name := range folders {
		id := p.unique("page-" + slug(name))
		t := &PageTab{ID: id, Name: capitalise(strings.ReplaceAll(name, "-", " ")), Kind: "project"}
		t.Parts = append([]PagePart{{Name: "notice", Blocks: []*PageBlock{{Kind: "quote", Text: plainSpans(tr("The project gives this tab. SpecArch does not write this book yet, and does not check the text."))}}}}, p.projectParts(id, name)...)
		p.page.Tabs = slices.Insert(p.page.Tabs, at+i, t)
	}
}

// projectParts are the project's own files of a tab, as blocks.
func (p *pager) projectParts(id, tab string) []PagePart {
	var out []PagePart
	for _, f := range p.in.Parts {
		if f.Tab != tab {
			continue
		}
		base := slug(strings.TrimSuffix(strings.TrimSuffix(f.Name, ".md"), ".svg"))
		if strings.HasSuffix(f.Name, ".svg") {
			out = append(out, PagePart{Name: f.Name, Blocks: []*PageBlock{
				{Kind: "heading", Level: 1, ID: p.unique(id + "/" + base), Text: plainSpans(f.Name)},
				{Kind: "image", Code: f.Text, Alt: f.Name}}})
			continue
		}
		// A project's text links to the ids of the specification, and what
		// it shows is no part of a book, so its lines are not kept.
		b := mdbook.Prepare(mdbook.Options{Parts: []mdbook.Part{{Name: base, Markdown: f.Text}}, Slug: slug})
		c := &blockWriter{p: p, b: b, book: id, part: base, ids: &mdbook.Book{IDDest: p.idDest}}
		kept := len(p.lines)
		blocks := c.blocks(b.Parts[1].Blocks, nil)
		for name, lines := range p.named {
			p.named[name] = slices.DeleteFunc(lines, func(l *pageLine) bool { return l.at >= kept })
		}
		p.lines = p.lines[:kept]
		out = append(out, PagePart{Name: f.Name, Blocks: blocks})
	}
	return out
}

// elements lists what a person can tick, each with the digest of its text.
func (p *pager) elements(root *yaml.Node) {
	for _, e := range verified.Elements(root) {
		digest, err := verified.Digest(e.Node)
		id := anchor(e.Pointer())
		if err != nil || !p.at[id] {
			continue
		}
		p.page.Elements = append(p.page.Elements, PageElement{Pointer: e.Pointer(), ID: id, Digest: digest})
	}
}

// pageWords are the words of the page's own parts.
func pageWords() map[string]string {
	return map[string]string{
		"version":    tr("version %s"),
		"panelWidth": tr("Width of the panel"),
		"dragPanel":  tr("Drag to change the width. Double-click for the normal width."),
		"contents":   tr("Contents"),
		"books":      tr("Books"),
		"search":     tr("Search every book"),
		"found":      tr("%d of %d"),
		"none":       tr("nothing found"),
		"next":       tr("Next"),
		"previous":   tr("Previous"),
		"theme":      tr("Colours"),
		"light":      tr("Light"),
		"dark":       tr("Dark"),
		"system":     tr("As the system"),
		"smaller":    tr("Smaller text"),
		"larger":     tr("Larger text"),
		"wide":       tr("Full width"),
		"side":       tr("Contents list"),
		"left":       tr("%d parts that no book shows"),
		"mark":       tr("to the list of this book"),
		"validate":   tr("Validate"),
		"showPanel":  tr("Show panel"),
		"hidePanel":  tr("Hide panel"),
		"panel":      tr("Checks of the specification"),
		"commands":   tr("Other commands that only read"),
		"run":        tr("Run it"),
		"running":    tr("Running %s…"),
		"clean":      tr("No error and no warning."),
		"counts":     tr("Errors: %d. Warnings: %d."),
		"noAnswer":   tr("The local service does not answer: %s. Start it again with specarch document html --open."),
		"stale":      tr("The page could not be made again. The last good page stands below. The reason: %s"),
		"tick":       tr("Mark as checked"),
		"checked":    tr("Checked by %s on %s"),
		"changed":    tr("The text changed after the check by %s on %s"),
		"progress":   tr("%d of %d checked"),
		"nextOpen":   tr("Next not checked"),
		"oldMarks":   tr("Marks that match no line now: %d. They stay in the file %s, and the panel lists them."),
		"lostMarks":  tr("Marks that match no line now"),
		"lostWhy":    tr("Each mark is in its file as it was written. The page has no line with its name now, so it shows no tick for it."),
		"lostAt":     tr("Time"),
		"lostBy":     tr("Role"),
		"lostName":   tr("Person"),
		"lostText":   tr("Digest of the text"),
		"lostLine":   tr("Line"),
		"notSaved":   tr("The mark is not saved: %s"),
	}
}
