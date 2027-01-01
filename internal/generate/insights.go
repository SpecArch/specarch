package generate

import (
	"fmt"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
)

// row is one element shown as a row of a table: the name the reader sees
// in the row, and the element's node.
type row struct {
	label string
	node  *yaml.Node
}

// explain writes an element's Insight, from its why, and one Note for each
// of its citations, under the element's own heading.
func (d *doc) explain(n *yaml.Node) {
	d.annotate("", n)
}

// explainRows writes, after a table, the Insight and Notes of every row
// that has them, each labelled with the row's name, since a table cell
// cannot hold a paragraph.
func (d *doc) explainRows(rows []row) {
	for _, r := range rows {
		d.annotate(r.label, r.node)
	}
}

func (d *doc) annotate(label string, n *yaml.Node) {
	on := ""
	if label != "" {
		on = tr(" on ") + label
	}
	if str(n, "audience") == "internal" {
		d.para(fmt.Sprintf(tr("**Audience%s:** internal, left out of a document for everyone."), on))
	}
	if o := d.origin(n); o != "" {
		if label != "" {
			o = strings.Replace(o, tr("**Origin:**"), fmt.Sprintf(tr("**Origin%s:**"), on), 1)
		}
		d.para(o)
	}
	d.open(label, n)
	d.openChanges(label, n)
	d.marksAt(label, n)
	if why := strings.TrimSpace(str(n, "why")); why != "" {
		d.para(labelled(fmt.Sprintf(tr("**Insight%s:** %s"), on, ""), why))
	}
	for _, c := range items(n, "cites") {
		d.para(fmt.Sprintf(tr("**Note%s:** %s"), on, d.citation(c)))
	}
}

// markInternal is an element's name in a table cell, followed by
// "(internal)" when its audience is internal, since a table row cannot
// hold the Audience paragraph.
func markInternal(name string, n *yaml.Node) string {
	if str(n, "audience") == "internal" {
		return cell(name) + tr(" (internal)")
	}
	return cell(name)
}

// heldElsewhere says who fulfils a requirement another stakeholder owns:
// "owned by <stakeholder>", and ", fulfilled by <reference>" when it names
// the requirement that does; "" for a requirement this system fulfils.
func heldElsewhere(r *yaml.Node) string {
	owner := str(r, "ownedBy")
	if owner == "" {
		return ""
	}
	if by := str(r, "fulfilledBy"); by != "" {
		return tr("owned by ") + owner + tr(", fulfilled by ") + by
	}
	return tr("owned by ") + owner
}

// citation is a Note's text: from the source's title and edition, the
// clause, what it says, and where to read it.
func (d *doc) citation(c *yaml.Node) string {
	key := str(c, "source")
	src := get(d.sources, key)
	if d.cited == nil {
		d.cited = map[string]bool{}
	}
	d.cited[key] = true
	from := strings.TrimSpace(str(src, "title"))
	if from == "" {
		from = key
	}
	if e := str(src, "edition"); e != "" {
		from += ", " + e
	}
	if cl := str(c, "clause"); cl != "" {
		from += tr(", clause ") + cl
	}
	text := tr("From ") + from + ": " + oneParagraph(str(c, "says"))
	if u := str(src, "url"); u != "" && !strings.HasSuffix(str(src, "kind"), "-set") { // a tracker's url is a template
		text += " <" + u + ">"
	}
	return text
}

// sourcesIndex lists every source the document cited in a Note.
func (d *doc) sourcesIndex(title string) {
	if len(d.cited) == 0 {
		return
	}
	keys := make([]string, 0, len(d.cited))
	for k := range d.cited {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	d.heading(2, title)
	d.para(tr("Every source a Note in this document cites."))
	d.line(tr("| Source | Title | Edition | Author | Where to read it |"))
	d.line("|---|---|---|---|---|")
	for _, k := range keys {
		s := get(d.sources, k)
		d.line("| %s | %s | %s | %s | %s |", k, cell(str(s, "title")), cell(str(s, "edition")), cell(str(s, "author")), cell(str(s, "url")))
	}
	d.blank()
}

// oneParagraph joins the lines of a block scalar into one paragraph.
func oneParagraph(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// labelled is a label and the text that a document prints after it as a
// paragraph; the label is "" for a text that stands alone. The words of the
// text are one paragraph, as oneParagraph makes it. A Markdown table in the
// text stays a table (ADR-276): it stands after an empty line, below the
// words before it, and the words after it are a paragraph of their own.
// Joined to the words, its rows are text with the signs of a table.
func labelled(label, text string) string {
	out := label
	for i, b := range proseBlocks(text) {
		if i == 0 && !b.table {
			out += b.text
			continue
		}
		out = strings.TrimSpace(out) + "\n\n" + b.text
	}
	return strings.TrimSpace(out)
}

// proseBlock is a run of words of a text, joined to one paragraph, or a
// Markdown table in it, as written.
type proseBlock struct {
	text  string
	table bool
}

// proseBlocks cuts a text of several lines at its Markdown tables. A table
// is a run of lines that start and end with the sign |, the second of them
// the line of dashes under the head, as the books read a table.
func proseBlocks(s string) []proseBlock {
	lines := strings.Split(s, "\n")
	var out []proseBlock
	var words []string
	flush := func() {
		if p := oneParagraph(strings.Join(words, " ")); p != "" {
			out = append(out, proseBlock{text: p})
		}
		words = nil
	}
	for i := 0; i < len(lines); i++ {
		if !tableRow(lines[i]) || i+1 >= len(lines) || !tableRule(lines[i+1]) {
			words = append(words, lines[i])
			continue
		}
		flush()
		var rows []string
		for ; i < len(lines) && tableRow(lines[i]); i++ {
			rows = append(rows, strings.TrimSpace(lines[i]))
		}
		i--
		out = append(out, proseBlock{text: strings.Join(rows, "\n"), table: true})
	}
	flush()
	return out
}

// tableRow says whether a line is a row of a Markdown table.
func tableRow(line string) bool {
	line = strings.TrimSpace(line)
	return len(line) > 1 && strings.HasPrefix(line, "|") && strings.HasSuffix(line, "|")
}

// tableRule says whether a line is the line of dashes under the head of a
// Markdown table: in each cell dashes, with a colon at an end or at both.
func tableRule(line string) bool {
	if !tableRow(line) {
		return false
	}
	for _, c := range strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|") {
		if c = strings.TrimSpace(c); !strings.Contains(c, "-") || strings.Trim(c, "-:") != "" {
			return false
		}
	}
	return true
}

// pairRows makes the rows of a section's named objects.
func pairRows(n *yaml.Node, key string) []row {
	var out []row
	for _, p := range pairs(n, key) {
		out = append(out, row{p.Key.Value, p.Value})
	}
	return out
}

// rowsOf makes rows of named objects already listed.
func rowsOf(ps []source.Pair) []row {
	var out []row
	for _, p := range ps {
		out = append(out, row{p.Key.Value, p.Value})
	}
	return out
}

// stepRows makes the rows of a list of steps, by number and name.
func stepRows(steps *yaml.Node) []row {
	var out []row
	for i, s := range itemsOf(steps) {
		out = append(out, row{fmt.Sprintf(tr("step %d, %s"), i+1, str(s, "name")), s})
	}
	return out
}
