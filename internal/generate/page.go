package generate

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/diagram"
	"github.com/SpecArch/specarch/internal/mdbook"
	"github.com/SpecArch/specarch/internal/pdf"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/verified"
)

// The content of the html target (ADR-276), as the renderer in page/ takes
// it: a tab for each book that the books target writes for the
// specification (ADR-278), the tabs the project adds, and the tab Others. This file says what stands where; the renderer says
// how it looks.

// Page is the whole content of the page.
type Page struct {
	Language string `json:"language"`
	Title    string `json:"title"`
	Version  string `json:"version"`
	// Header is the generated-from comment of the file.
	Header string     `json:"header"`
	Tabs   []*PageTab `json:"tabs"`
	// Words are the page's own words in its language.
	Words map[string]string `json:"words"`
	// DiagramCSS are the rules that colour the drawings.
	DiagramCSS string `json:"diagramCSS"`
	// Elements are what a person can tick, in the specification's order;
	// none on a page for everyone.
	Elements []PageElement `json:"elements"`
}

// PageTab is one tab. Kind is book, project or others.
type PageTab struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Kind  string     `json:"kind"`
	Left  int        `json:"left"`
	Parts []PagePart `json:"parts"`
}

// PagePart is one document of a tab.
type PagePart struct {
	Name   string       `json:"name"`
	Blocks []*PageBlock `json:"blocks"`
}

// PageBlock is one block. Kind is heading, paragraph, quote, table, list,
// code, rule, diagram, image or screen.
type PageBlock struct {
	Kind  string `json:"kind"`
	ID    string `json:"id,omitempty"`
	Level int    `json:"level,omitempty"`
	// Pointers are the ids of the elements that stand here.
	Pointers []string   `json:"pointers,omitempty"`
	Text     []PageSpan `json:"text,omitempty"`
	Rows     []PageRow  `json:"rows,omitempty"`
	// Even is true for a table of steps: its columns have the same width.
	Even    bool       `json:"even,omitempty"`
	Items   []PageItem `json:"items,omitempty"`
	Ordered bool       `json:"ordered,omitempty"`
	// Code is the text of a code block, the shapes of a diagram, an image
	// as SVG, or a screen as HTML.
	Code   string  `json:"code,omitempty"`
	Alt    string  `json:"alt,omitempty"`
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
	// Back is, for a paragraph that marks a problem or a gap, the id of its
	// entry in the list of its book.
	Back string `json:"back,omitempty"`
}

// PageRow is a row of a table; the first of a table is its head.
type PageRow struct {
	ID       string       `json:"id,omitempty"`
	Pointers []string     `json:"pointers,omitempty"`
	Cells    [][]PageSpan `json:"cells"`
}

// PageItem is an item of a list.
type PageItem struct {
	ID       string       `json:"id,omitempty"`
	Label    string       `json:"label"`
	Pointers []string     `json:"pointers,omitempty"`
	Text     []PageSpan   `json:"text"`
	Sub      []*PageBlock `json:"sub,omitempty"`
}

// PageSpan is a run of text in one style; To is the id it links to, URI an
// address outside the page. Place says that the text is a file and a line.
// A line added above moves it, so it is no part of the text that a person
// ticks.
type PageSpan struct {
	Text   string `json:"text"`
	Strong bool   `json:"strong,omitempty"`
	Italic bool   `json:"italic,omitempty"`
	Code   bool   `json:"code,omitempty"`
	To     string `json:"to,omitempty"`
	URI    string `json:"uri,omitempty"`
	Place  bool   `json:"place,omitempty"`
}

// PageElement is an element with the digest of its text (ADR-262).
type PageElement struct {
	Pointer string `json:"pointer"`
	ID      string `json:"id"`
	Digest  string `json:"digest"`
}

// ProjectPart is a file the project adds to the page: Markdown or SVG, as
// its name says. Tab is the folder it stands in, "" for the tab Others.
type ProjectPart struct {
	Tab, Name, Text string
}

// PageInput is what the page needs beside the input of a document.
type PageInput struct {
	// Place gives the pointer of a value in the specification as written,
	// and its file and line; both are "" for a value that is not written.
	Place func(n *yaml.Node) (pointer, place string)
	Parts []ProjectPart
}

// PageContent gathers the content of the page.
//
// What no book shows is the same in every language, so it is found in the
// English books: a translated word, such as the one for a kind, does not
// hold the value that it gives. The caller holds the language in use, so
// it can be put aside here.
func PageContent(root *yaml.Node, relRoot string, impls []Implementation, state *State, in PageInput) *Page {
	var left map[string]bool
	if own := active; own != nil {
		active = nil
		left = gather(root, relRoot, impls, state, PageInput{}, nil).left
		active = own
	}
	return gather(root, relRoot, impls, state, in, left).page
}

// gather makes the page. known are the pointers of the values no book
// shows, nil to find them.
func gather(root *yaml.Node, relRoot string, impls []Implementation, state *State, in PageInput, known map[string]bool) *pager {
	if state == nil {
		state = &State{}
	}
	d := newDoc("html", root, relRoot, impls, state)
	title := str(get(root, "info"), "title")
	if title == "" {
		title = tr("Specification")
	}
	p := &pager{
		page: &Page{Language: activeLanguage(), Title: title, Version: str(get(root, "info"), "version"),
			Header: strings.TrimSpace(d.String()), DiagramCSS: pageDiagramCSS, Words: pageWords(), Tabs: []*PageTab{}, Elements: []PageElement{}},
		in: in, known: known, left: map[string]bool{}, ids: map[string]bool{}, dests: map[string]string{}, idDest: map[string]string{},
		named: map[string][]*pageLine{}, first: map[int][]*pageLine{}, last: map[int][]*pageLine{}, origin: map[*yaml.Node]*yaml.Node{},
		impls: impls, fileNames: map[string]string{},
	}
	// The documents name the files they are made from as the output folder
	// sees them. Such a path is a place and no text of the specification. So
	// the documents that a value is looked for in are written apart from
	// those that the page shows, with a fence around each path, and what
	// stands between two fences is left out. What no book shows is then the
	// same for every output folder.
	fencedRoot, fencedState := fencedPath(relRoot), *state
	fencedState.RecordsRel = fencedPath(state.RecordsRel)
	fencedImpls := slices.Clone(impls)
	for i := range fencedImpls {
		fencedImpls[i].Rel = fencedPath(impls[i].Rel)
	}
	// No document shows a tick, so the marks are put in a copy without them.
	bare := verified.Without(root)
	origins(p.origin, root, bare)
	marks := &valueMarks{number: map[*yaml.Node]int{}}
	marked := marks.copy(bare)
	// The values of the implementation files carry marks too.
	markedImpls := slices.Clone(fencedImpls)
	for i := range markedImpls {
		markedImpls[i].Node = marks.copy(impls[i].Node)
	}
	p.number, p.sources = marks.number, map[string]string{}
	for _, s := range pairs(bare, "sources") {
		p.sources[s.Key.Value] = str(s.Value, "title")
	}

	// A book with no data in the specification has no tab, and the tab
	// Others names it with the reason (ADR-278).
	defs, left := bookPlan(nil, bare, impls, state)
	p.noBooks = left
	texts, shadows := map[string]string{}, map[string]string{}
	for _, def := range defs {
		for _, t := range def.targets {
			if _, ok := texts[t]; !ok {
				texts[t], _ = Document(t, bare, relRoot, impls, state)
				fenced, _ := Document(t, bare, fencedRoot, fencedImpls, &fencedState)
				shadow, _ := Document(t, marked, fencedRoot, markedImpls, &fencedState)
				shadows[t] = p.align(fenced, shadow)
			}
		}
	}
	books := make([]*mdbook.Book, len(defs))
	fronts := make([]string, len(defs))
	for i, def := range defs {
		var parts []mdbook.Part
		for _, t := range def.targets {
			parts = append(parts, mdbook.Part{Name: t, Markdown: texts[t]})
		}
		front := frontMatter(bare, relRoot, state, title+": "+def.title, def, "html")
		fronts[i] = p.align(frontMatter(bare, fencedRoot, &fencedState, title+": "+def.title, def, "html"),
			frontMatter(marked, fencedRoot, &fencedState, title+": "+def.title, def, "html"))
		books[i] = mdbook.Prepare(mdbook.Options{FrontMatter: front, Parts: parts, IDs: elementIDs(bare), Slug: slug, IsMark: isMark})
		p.ids[def.name] = true
		// A link to what its own book does not hold goes to the first book
		// that does.
		for _, name := range books[i].Names {
			reach(p.dests, name, def.name+"/"+books[i].Dests[name])
		}
		for id, dest := range books[i].IDDest {
			reach(p.idDest, id, def.name+"/"+dest)
		}
	}
	for i, def := range defs {
		p.book(def, books[i], fronts[i], shadows)
	}
	folders := p.folders()
	p.others(bare, state)
	p.project(folders)
	if state.Withheld == nil {
		p.elements(root)
	}
	return p
}

// origins notes each mapping that the copy without ticks made anew, with
// the node of the specification it stands for. The place of a value is
// known for the node as written only.
func origins(into map[*yaml.Node]*yaml.Node, was, now *yaml.Node) {
	was, now = source.Deref(was), source.Deref(now)
	if was == now || was == nil || now == nil || was.Kind != yaml.MappingNode || now.Kind != yaml.MappingNode {
		return
	}
	into[now] = was
	old := map[string]*yaml.Node{}
	for _, c := range source.Pairs(was) {
		old[c.Key.Value] = c.Value
	}
	for _, c := range source.Pairs(now) {
		origins(into, old[c.Key.Value], c.Value)
	}
}

func reach(dests map[string]string, name, id string) {
	if _, ok := dests[name]; !ok {
		dests[name] = id
	}
}

// pager makes the page.
type pager struct {
	page   *Page
	in     PageInput
	ids    map[string]bool   // every id given
	dests  map[string]string // a destination of a book -> the first id for it
	idDest map[string]string // an element id -> the first id for it

	lines []*pageLine
	named map[string][]*pageLine // the lines that start with a name
	// number is the number of each marked value; first and last are the
	// lines that show the first and the last words of a value.
	number      map[*yaml.Node]int
	first, last map[int][]*pageLine
	// loose are the lines whose text the marks changed, so a mark in them
	// says nothing: a value is looked for in them by its text.
	loose []string

	impls []Implementation
	// fileNames is the name each implementation file is listed by.
	fileNames map[string]string

	sources map[string]string // the title of each source, which a citation gives
	// origin is, for a mapping of the copy without ticks, the node as
	// written.
	origin map[*yaml.Node]*yaml.Node

	at    map[string]bool // the pointers that have an id
	given map[*yaml.Node]bool
	entry []string // the names of the entry that is read
	parts []leftPart
	// left are the pointers of the values no book shows; known are those
	// that are found already, nil for none.
	left, known map[string]bool
	// noBooks are the books that are not written for the specification.
	noBooks []BookLeft
}

// pageLine is a heading, a table row, a list item, a paragraph or a code
// block of a book.
type pageLine struct {
	text     string
	names    []string
	head     string    // the head of the table a row stands in
	pointers *[]string // the ids of the elements that stand here
	level    int       // of a heading, else 0
	at, end  int       // its place in lines, and the first line after what it heads
	front    bool      // in the front matter, or at the start of a document
	letters  string    // what plain gives, once it was asked
}

// plain is the plain name of the line with the head of its table. Every
// value is looked for in it, so it is made one time.
func (l *pageLine) plain() string {
	if l.letters == "" {
		l.letters = plainName(l.text + " " + l.head)
	}
	return l.letters
}

// unique gives an id once.
func (p *pager) unique(id string) string {
	free := id
	for n := 2; p.ids[free]; n++ {
		free = fmt.Sprintf("%s~%d", id, n)
	}
	p.ids[free] = true
	return free
}

// The fences of a path (ADR-276): two characters that Unicode keeps for the
// use inside a program, so no text of a specification is taken for a path.
// The fence that opens ends with a slash. The name that a document takes
// from a fenced path with path.Base then keeps the closing fence alone, for
// every output folder, and is no path.
const (
	fenceOpen  = "\uFDD0/"
	fenceClose = "\uFDD1"
)

// fencedPath is a path as the documents that are searched print it.
func fencedPath(path string) string {
	if path == "" {
		return ""
	}
	return fenceOpen + path + fenceClose
}

// placeless is a text without each path that stands between two fences. The
// name of a file, which keeps one fence, stays.
func placeless(text string) string {
	for {
		from := strings.Index(text, fenceOpen)
		if from < 0 {
			break
		}
		to := strings.Index(text[from:], fenceClose)
		if to < 0 {
			break
		}
		text = text[:from] + text[from+to+len(fenceClose):]
	}
	return strings.ReplaceAll(text, fenceClose, "")
}

// searched is the text that a value is looked for in: the text of a shadow
// without its marks and without its paths.
func searched(shadow string) string { return placeless(stripMarks(shadow)) }

func (p *pager) line(pointers *[]string, level int, text string, names ...string) *pageLine {
	l := &pageLine{text: text, names: names, pointers: pointers, level: level, at: len(p.lines), end: len(p.lines) + 1}
	p.lines = append(p.lines, l)
	seen := map[string]bool{"": true}
	for _, n := range names {
		if n = plainName(n); !seen[n] {
			seen[n] = true
			p.named[n] = append(p.named[n], l)
		}
	}
	return l
}

// see notes the values whose marks a text holds.
func (p *pager) see(l *pageLine, text string) {
	for _, r := range text {
		switch {
		case r >= firstMark && r < firstMark+markCount:
			n := int(r - firstMark)
			p.first[n] = append(p.first[n], l)
		case r >= lastMark && r < lastMark+markCount:
			n := int(r - lastMark)
			p.last[n] = append(p.last[n], l)
		}
	}
}

// book adds the tab of a book: its front matter, its documents and its
// list of problems and gaps, as the pdf of the book holds them.
func (p *pager) book(def bookDef, b *mdbook.Book, front string, shadows map[string]string) {
	t := &PageTab{ID: def.name, Name: capitalise(def.title), Kind: "book"}
	p.page.Tabs = append(p.page.Tabs, t)
	start := len(p.lines)
	for i := range b.Parts {
		part := &b.Parts[i]
		shadow := front
		if i > 0 {
			shadow = shadows[part.Name]
		}
		c := &blockWriter{p: p, b: b, book: def.name, part: part.Name, ids: &mdbook.Book{IDDest: map[string]string{}}}
		for id, to := range p.idDest {
			c.ids.IDDest[id] = to
		}
		for id, to := range b.IDDest {
			c.ids.IDDest[id] = def.name + "/" + to
		}
		from := len(p.lines)
		t.Parts = append(t.Parts, PagePart{Name: part.Name, Blocks: c.blocks(part.Blocks, mdbook.Parse(shadow))})
		for j := from; j < len(p.lines) && (i == 0 || j < from+4); j++ {
			p.lines[j].front = true
		}
	}
	list := []*PageBlock{{Kind: "heading", Level: 1, ID: p.unique(def.name + "/" + mdbook.ProblemsDest), Text: plainSpans(tr("Problems and gaps"))}}
	if len(b.Marks) == 0 {
		list = append(list, &PageBlock{Kind: "paragraph", Text: plainSpans(tr("No problem or gap is marked in this book."))})
	} else {
		list = append(list, &PageBlock{Kind: "paragraph", Text: plainSpans(fmt.Sprintf(tr("%d problems and gaps are marked in this book, each at its entry; each number links to the mark, and the mark's label links back here."), len(b.Marks)))})
		l := &PageBlock{Kind: "list", Ordered: true}
		for _, m := range b.Marks {
			l.Items = append(l.Items, PageItem{ID: p.unique(def.name + "/" + m.Back), Label: fmt.Sprintf("%d.", m.N),
				Text: []PageSpan{{Text: b.Titles[m.Part] + ": " + m.Text, To: def.name + "/" + m.Dest}}})
		}
		list = append(list, l)
	}
	t.Parts = append(t.Parts, PagePart{Name: "problems", Blocks: list})
	for _, l := range p.lines[start:] {
		if l.level > 0 {
			for l.end < len(p.lines) && (p.lines[l.end].level == 0 || p.lines[l.end].level > l.level) {
				l.end++
			}
		}
	}
}

// blockWriter turns the blocks of one part of a book into the page's.
type blockWriter struct {
	p          *pager
	b          *mdbook.Book
	ids        *mdbook.Book // the element ids, with the page's ids for them
	book, part string
}

// blocks takes the blocks that the page shows and their shadow: the same
// blocks with the values marked and the paths fenced. A block without a
// shadow is its own.
func (c *blockWriter) blocks(in, shadow []mdbook.Block) []*PageBlock {
	out := make([]*PageBlock, 0, len(in))
	for i := range in {
		s := in[i]
		if len(shadow) == len(in) && shadow[i].Kind == in[i].Kind {
			s = shadow[i]
		}
		from := len(c.p.lines)
		out = append(out, c.block(&in[i], &s))
		// What Parameters: says is the table or the list after it.
		if i > 0 && in[i-1].Kind == mdbook.ParagraphBlock && in[i-1].Mark == nil && from > 0 && (in[i].Kind == mdbook.TableBlock || in[i].Kind == mdbook.ListBlock) {
			if before := c.p.lines[from-1]; strings.HasSuffix(strings.TrimSpace(before.text), ":") {
				before.end = len(c.p.lines)
			}
		}
	}
	return out
}

func (c *blockWriter) block(b, shadow *mdbook.Block) *PageBlock {
	p, out := c.p, &PageBlock{}
	switch b.Kind {
	case mdbook.HeadingBlock:
		out.Kind, out.Level, out.ID = "heading", b.Level, p.unique(c.book+"/"+b.Dest)
		out.Text = c.spans(b.Text, c.book+"/"+b.Dest)
		marked := mdbook.PlainText(shadow.Text)
		text := searched(marked)
		before, _, _ := strings.Cut(text, ":")
		short, _, _ := strings.Cut(text, " (")
		p.see(p.line(&out.Pointers, b.Level, text, text, before, short), marked)
	case mdbook.ParagraphBlock, mdbook.QuoteBlock:
		out.Kind, out.Text = "paragraph", c.spans(b.Text, "")
		if b.Kind == mdbook.QuoteBlock {
			out.Kind = "quote"
		}
		marked := mdbook.PlainText(shadow.Text)
		text := searched(marked)
		if b.Mark != nil {
			out.ID, out.Back = p.unique(c.book+"/"+b.Mark.Dest), c.book+"/"+b.Mark.Back
			// The mark of an open question shows the question. Each other
			// mark quotes what it is about, and does not show it.
			if rest, ok := strings.CutPrefix(text, questionLead()+" "); ok {
				id, _, _ := strings.Cut(rest, " ")
				p.see(p.line(&out.Pointers, 0, text, id), marked)
			}
			return out
		}
		name, _, _ := strings.Cut(text, ":")
		// Origin on LEND-1: is about LEND-1.
		on := name[strings.LastIndexByte(name, ' ')+1:]
		p.see(p.line(&out.Pointers, 0, text, name, on), marked)
	case mdbook.TableBlock:
		out.Kind, out.Rows = "table", make([]PageRow, len(b.Rows))
		head := ""
		for r, row := range b.Rows {
			w := &out.Rows[r]
			self := ""
			if r < len(b.RowDest) && b.RowDest[r] != "" {
				self = c.book + "/" + b.RowDest[r]
				w.ID = p.unique(self)
			}
			// The cells of the shadow, or the row's own without one.
			cells := row
			if r < len(shadow.Rows) && len(shadow.Rows[r]) == len(row) {
				cells = shadow.Rows[r]
			}
			text := make([]string, len(row))
			w.Cells = make([][]PageSpan, len(row))
			for i, cell := range row {
				w.Cells[i], text[i] = c.spans(cell, self), searched(mdbook.PlainText(cells[i]))
			}
			if r == 0 {
				head = strings.Join(text, "\n")
				continue
			}
			var names []string
			if len(text) > 0 {
				names = append(names, text[0])
			}
			if len(text) > 1 {
				// An operation's row starts with its method and its path.
				names = append(names, text[0]+" "+text[1])
			}
			l := p.line(&w.Pointers, 0, strings.Join(text, "\n"), names...)
			l.head = head
			if r < len(shadow.Rows) {
				for _, cell := range shadow.Rows[r] {
					p.see(l, mdbook.PlainText(cell))
				}
			}
		}
		out.Even = stepTable(out.Rows)
	case mdbook.ListBlock:
		out.Kind, out.Ordered, out.Items = "list", b.Ordered, make([]PageItem, len(b.Items))
		for i := range b.Items {
			it, w, s := &b.Items[i], &out.Items[i], b.Items[i]
			if i < len(shadow.Items) {
				s = shadow.Items[i]
			}
			marked := mdbook.PlainText(s.Text)
			text := searched(marked)
			name, _, _ := strings.Cut(text, ":")
			w.Label, w.Text = it.Label, c.spans(it.Text, "")
			l := p.line(&w.Pointers, 0, text, name)
			p.see(l, marked)
			w.Sub = c.blocks(it.Sub, s.Sub)
			l.end = len(p.lines)
		}
	case mdbook.CodeBlock:
		out.Kind, out.Code = "code", b.Code
		if b.Lang == "mermaid" {
			draw(out, b.Code)
		}
		p.see(p.line(&out.Pointers, 0, searched(shadow.Code)), shadow.Code)
	default:
		out.Kind = "rule"
	}
	return out
}

func plainSpans(s string) []PageSpan { return []PageSpan{{Text: s}} }

// spans are the runs of a text with their links: those written, and each
// element id at the line that describes it. self is the id of the line the
// text stands in, which links nowhere from itself.
func (c *blockWriter) spans(in []mdbook.Span, self string) []PageSpan {
	out := []PageSpan{}
	for i, s := range in {
		style := PageSpan{Text: s.Text, Strong: s.Style&mdbook.Strong != 0, Italic: s.Style&mdbook.Emphasis != 0, Code: s.Style&mdbook.Mono != 0}
		switch {
		case s.Link != "":
			style.To, style.URI = c.resolve(s.Link)
			out = append(out, style)
			if style.To == "" && style.URI == "" && (i+1 >= len(in) || in[i+1].Link != s.Link) {
				out = append(out, PageSpan{Text: " (" + s.Link + ")"})
			}
		case style.Code:
			out = append(out, style)
		default:
			for _, seg := range c.ids.IDLinks(s.Text, self) {
				run := style
				run.Text, run.To = seg.Text, seg.Dest
				out = append(out, run)
			}
		}
	}
	return out
}

// resolve is where a link of a document goes: its own book first, then the
// first book that holds the target.
func (c *blockWriter) resolve(target string) (to, uri string) {
	if strings.HasPrefix(target, "#/") {
		// A part of the project links to an element by its pointer.
		for _, id := range []string{target[1:], anchor(target[1:])} {
			if c.p.at[id] {
				return id, ""
			}
		}
	}
	dest, uri := c.b.Resolve(c.part, target)
	if uri != "" {
		return "", uri
	}
	if dest != "" {
		return c.book + "/" + c.b.Dests[dest], ""
	}
	file, anchor, _ := strings.Cut(target, "#")
	name, ok := strings.CutSuffix(file, ".md")
	if !ok || strings.Contains(name, "/") {
		return "", ""
	}
	if anchor != "" {
		name += "/" + anchor
	}
	return c.p.dests[name], ""
}

// draw replaces the source of a Mermaid diagram by the drawing the pdf of
// the book holds. A diagram that cannot be drawn stays as its source, with
// the reason.
func draw(out *PageBlock, src string) {
	measure, err := pdf.DiagramMeasure()
	var g *diagram.Drawing
	if err == nil {
		g, err = diagram.Draw(src, measure, diagram.Fit{Width: 1036})
	}
	if err != nil {
		out.Alt = fmt.Sprintf(tr("Mermaid diagram, printed as its source, since it could not be drawn: %s."), err)
		return
	}
	format := map[diagram.Kind]string{diagram.Flowchart: tr("Flowchart of %s."), diagram.State: tr("State diagram of %s."), diagram.Entity: tr("Entity diagram of %s."), diagram.Sequence: tr("Sequence diagram between %s.")}[g.Kind]
	if format == "" {
		format = "%s"
	}
	var names []string
	for _, n := range g.Names {
		if n = strings.Join(strings.Fields(n), " "); n != "" {
			names = append(names, n)
		}
	}
	out.Kind, out.Code, out.Alt = "diagram", g.SVG(measure), fmt.Sprintf(format, strings.Join(names, ", "))
	out.Width, out.Height = math.Ceil(g.W), math.Ceil(g.H)
}

// pageDiagramCSS are the rules of the drawings: the colours of the diagram
// style in both skins, as the variables of the page's light and dark theme.
var pageDiagramCSS = ":root{" + diagram.Light.Variables() + "}\n" +
	`@media (prefers-color-scheme:dark){:root:not([data-theme="light"]){` + diagram.Dark.Variables() + "}}\n" +
	`:root[data-theme="dark"]{` + diagram.Dark.Variables() + "}\n" +
	"@media print{:root,:root[data-theme]{" + diagram.Light.Variables() + "}}\n" +
	diagram.ColourRules("svg.drawing ", diagram.Variable) + diagram.TypeRules("svg.drawing ") +
	"svg.drawing{background:" + diagram.Variable(diagram.Paper) + "}\n"

// The marks of the values (ADR-276): a mark is a character of the private
// use planes, put beside the first and beside the last space of a value in
// a copy of the specification. The documents are written from the copy too,
// and a mark in a line says which value the line shows. Text that a
// document cuts short keeps the first mark and loses the last.
const (
	firstMark = 0xF0000
	lastMark  = 0x100000
	markCount = 0xFFFE
)

type valueMarks struct {
	number map[*yaml.Node]int
}

func (m *valueMarks) copy(n *yaml.Node) *yaml.Node {
	d := source.Deref(n)
	if d == nil {
		return n
	}
	out := *d
	switch d.Kind {
	case yaml.ScalarNode:
		text := strings.TrimSpace(d.Value)
		a, z := strings.IndexByte(text, ' '), strings.LastIndexByte(text, ' ')
		if a < 0 || d.Tag != "!!str" || len(m.number) >= markCount {
			return d
		}
		lead := strings.Index(d.Value, text)
		k := len(m.number)
		m.number[d] = k
		out.Value = d.Value[:lead+a+1] + string(rune(firstMark+k)) + d.Value[lead+a+1:lead+z+1] + string(rune(lastMark+k)) + d.Value[lead+z+1:]
	case yaml.MappingNode:
		out.Content = nil
		for _, p := range source.Pairs(d) {
			out.Content = append(out.Content, p.Key, m.copy(p.Value))
		}
	default:
		out.Content = nil
		for _, item := range d.Content {
			out.Content = append(out.Content, m.copy(item))
		}
	}
	return &out
}

func stripMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= firstMark && r < firstMark+markCount || r >= lastMark && r < lastMark+markCount {
			return -1
		}
		return r
	}, s)
}

// align is a document's text with the marks of its shadow in every line the
// two have alike. A line only the text has stands as it is, and is one of
// the loose lines.
func (p *pager) align(text, shadow string) string {
	with := map[string][]string{}
	for _, l := range strings.Split(shadow, "\n") {
		bare := stripMarks(l)
		with[bare] = append(with[bare], l)
	}
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if same := with[l]; len(same) > 0 {
			lines[i], with[l] = same[0], same[1:]
		} else if strings.TrimSpace(l) != "" {
			p.loose = append(p.loose, plainName(placeless(l)))
		}
	}
	return strings.Join(lines, "\n")
}

// plainName is a text by its letters and digits alone, in lower case, so
// that separationOfDuties is the name of the heading Separation of duties.
func plainName(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// stepTable reports whether a table has a column for the action of a step. The
// heads are compared in the language of the page.
func stepTable(rows []PageRow) bool {
	if len(rows) == 0 {
		return false
	}
	for _, cell := range rows[0].Cells {
		var head strings.Builder
		for _, span := range cell {
			head.WriteString(span.Text)
		}
		if head.String() == tr("Action") || head.String() == tr("What happens") {
			return true
		}
	}
	return false
}
