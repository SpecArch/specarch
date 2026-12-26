package extract

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/ledongthuc/pdf"
)

// TestPDFTableRowsSpans lays spanned cells on a grid: a header spanning
// two columns and a cell spanning two rows leave the places they cover
// empty, so every other cell keeps its column.
func TestPDFTableRowsSpans(t *testing.T) {
	table := pdfStructTable{rows: [][]pdfStructCell{
		{{rowSpan: 1, colSpan: 2}, {rowSpan: 1, colSpan: 1}},
		{{rowSpan: 2, colSpan: 1}, {rowSpan: 1, colSpan: 1}, {rowSpan: 1, colSpan: 1}},
		{{rowSpan: 1, colSpan: 1}, {rowSpan: 3, colSpan: 1}},
	}}
	names := [][]string{{"Name", "Note"}, {"a", "b", "c"}, {"d", "e"}}
	got := pdfTableRows(table, func(r, c int) string { return names[r][c] })
	want := [][]string{
		{"Name", "", "Note"},
		{"a", "b", "c"},
		{"", "d", "e"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestPDFTaggedTable reads the table of a tagged PDF as its rows and
// cells, and the same file without its structure tree as lines.
func TestPDFTaggedTable(t *testing.T) {
	for _, c := range []struct {
		name  string
		table [][]string
	}{
		{"extract-documents-pdf-tagged", [][]string{
			{"Field", "Type", "Description"},
			{"loan number", "text", "The number the desk gives the loan"},
			{"member", "text", "The member who borrows the item"},
			{"due date", "date", "The day the item must be returned"},
		}},
		{"extract-documents-pdf-untagged", nil},
	} {
		data, err := os.ReadFile("../../spec/tests/" + c.name + "/docs/loan-register.pdf")
		if err != nil {
			t.Fatal(err)
		}
		in, err := readPDF("loan-register.pdf", data, 0)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var tables [][][]string
		var texts []string
		for _, b := range in.blocks {
			switch b.kind {
			case blockTable:
				tables = append(tables, b.rows)
			case blockParagraph, blockHeading:
				texts = append(texts, b.text)
			case blockNotHeld:
				t.Errorf("%s: a line not held: %s", c.name, b.text)
			}
		}
		if c.table == nil {
			if len(tables) != 0 {
				t.Errorf("%s: got tables %q, want none", c.name, tables)
			}
			continue
		}
		if len(tables) != 1 || !reflect.DeepEqual(tables[0], c.table) {
			t.Errorf("%s: got tables %q, want %q", c.name, tables, c.table)
		}
		// The table's text is not read again as lines, and it stands
		// between the heading above it and the one below.
		want := []string{"1 Loan register", "The library keeps one record per loan.", "2 Loan fields", "3 Returns", "The system must record the return date of every loan."}
		if !reflect.DeepEqual(texts, want) {
			t.Errorf("%s: got text %q, want %q", c.name, texts, want)
		}
		order := []blockKind{}
		for _, b := range in.blocks {
			if b.kind == blockHeading || b.kind == blockTable {
				order = append(order, b.kind)
			}
		}
		if !reflect.DeepEqual(order, []blockKind{blockHeading, blockHeading, blockTable, blockHeading}) {
			t.Errorf("%s: headings and table in the order %v", c.name, order)
		}
	}
}

// TestPDFGlyphMarks checks that reading the content stream for marked
// content gives one MCID per glyph the library's Content gives, on the
// tagged fixtures, the one with ligatures set as actual text included.
func TestPDFGlyphMarks(t *testing.T) {
	for _, name := range []string{"extract-documents-pdf-tagged/docs/loan-register.pdf", "extract-documents-pdf/docs/lending-rules.pdf"} {
		data, err := os.ReadFile("../../spec/tests/" + name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		for n := 1; n <= r.NumPage(); n++ {
			p := r.Page(n)
			texts, marks := p.Content().Text, pdfGlyphMarks(p)
			if len(texts) != len(marks) {
				t.Errorf("%s page %d: %d glyphs, %d marks", name, n, len(texts), len(marks))
			}
			if len(texts) == 0 {
				continue
			}
			marked := 0
			for _, m := range marks {
				if m >= 0 {
					marked++
				}
			}
			if marked == 0 {
				t.Errorf("%s page %d: no glyph has an MCID", name, n)
			}
		}
	}
}

// TestPDFTableOverPages reads a table that runs onto a second page, a
// page holding nothing but the table's rows: it is one table, and the
// second page is not said to hold no text.
func TestPDFTableOverPages(t *testing.T) {
	data, err := os.ReadFile("testdata/long-table.pdf")
	if err != nil {
		t.Fatal(err)
	}
	in, err := readPDF("long-table.pdf", data, 0)
	if err != nil {
		t.Fatal(err)
	}
	var tables [][][]string
	for _, b := range in.blocks {
		switch b.kind {
		case blockTable:
			tables = append(tables, b.rows)
		case blockNotHeld:
			t.Errorf("a line not held at %s: %s", b.place, b.text)
		}
	}
	if len(tables) != 1 || len(tables[0]) != 71 {
		t.Fatalf("got %d tables, want one of 71 rows", len(tables))
	}
	if got := tables[0][70]; !reflect.DeepEqual(got, []string{"field 70", "text"}) {
		t.Errorf("the last row is %q, want [field 70 text]", got)
	}
}

// pdfStructVisits counts the entries of a crafted tree that are read,
// at the file and not in the walk, so that a read the walk does not
// count is counted here. The library reads an object again from its
// offset each time a reference to it is resolved, so a read that starts
// at the offset of an object is one entry visited.
type pdfStructVisits struct {
	file    io.ReaderAt
	cost    map[int64]int // the units of each object, by its offset
	largest int           // the units of the largest object
	entries int           // the entries visited
	units   int           // what they cost, in the units of pdfStructBudget
	// visited, when given, is called after each entry.
	visited func()
}

func (c *pdfStructVisits) ReadAt(p []byte, off int64) (int, error) {
	if units, ok := c.cost[off]; ok {
		c.entries++
		c.units += units
		if c.visited != nil {
			c.visited()
		}
	}
	return c.file.ReadAt(p, off)
}

// past says whether the entries visited cost more than a walk of the
// given budget may read. Four entries are allowed above the budget: the
// catalog and the tree's root, read before the walk starts; the entry
// that uses up the budget; and the K of the element the walk is then in.
func (c *pdfStructVisits) past(budget int) bool {
	return c.units > budget+4*c.largest
}

// pdfStructReader builds a PDF of the given objects, the first the
// catalog, and opens it.
func pdfStructReader(t *testing.T, objects []string) *pdf.Reader {
	t.Helper()
	r, _ := pdfStructCountedReader(t, objects)
	return r
}

// pdfStructCountedReader is pdfStructReader with the count of the
// entries read from the file after it is opened.
func pdfStructCountedReader(t *testing.T, objects []string) (*pdf.Reader, *pdfStructVisits) {
	t.Helper()
	// The library writes a dictionary with no space inside its brackets,
	// and the budget counts the size of what it writes.
	written := strings.NewReplacer("<< ", "<<", " >>", ">>")
	visits := &pdfStructVisits{cost: map[int64]int{}}
	var b strings.Builder
	b.WriteString("%PDF-1.7\n")
	var offsets []int
	for i, o := range objects {
		offsets = append(offsets, b.Len())
		units := 1 + len(written.Replace(o))/pdfStructUnit
		visits.cost[int64(b.Len())] = units
		visits.largest = max(visits.largest, units)
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	data := []byte(b.String())
	visits.file = bytes.NewReader(data)
	r, err := pdf.NewReader(visits, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	visits.entries, visits.units = 0, 0
	return r, visits
}

// pdfStructOverBudget reads the tables of a crafted tree and wants none,
// over the budget, with no more entries visited than the budget allows.
// The count and not the time is checked, so a busy machine gives the
// same result. A walk whose count goes past the budget is stopped there:
// it could run for hours.
//
// The count is a lower bound of what the walk spends, not the exact sum.
// The file sees only the references that are resolved. The walk also
// spends units on direct values: a K array written in its element, a
// name, a Pg that is absent. So how small an excess a tree can show
// depends on the tree. In TestPDFStructBudget the count is less than a
// quarter of what the walk spends, and only a walk of more than four
// times the budget is reported. The Div tree of TestPDFStructBudgetWide
// is the tight one: almost all that its walk spends is in the count, so
// it shows a small excess.
func pdfStructOverBudget(t *testing.T, objects []string) {
	t.Helper()
	r, visits := pdfStructCountedReader(t, objects)
	visits.visited = func() {
		if visits.past(pdfStructBudget) {
			t.Fatalf("the walk visited %d entries of %d units and did not stop; want it to stop at the budget of %d units", visits.entries, visits.units, pdfStructBudget)
		}
	}
	tables, over := pdfStructTables(r)
	if !over || tables != nil {
		t.Errorf("got %d tables, over %v; want none, over the budget", len(tables), over)
	}
	t.Logf("%d entries visited, %d units", visits.entries, visits.units)
}

// pdfStructWide is a K that lists one reference 2000 times.
func pdfStructWide(ref string) string {
	return "[" + strings.TrimSpace(strings.Repeat(ref+" ", 2000)) + "]"
}

// TestPDFStructBudgetCount checks the count that the budget tests rest
// on: of one tree, a walk that keeps to a budget is not past it, and a
// walk given twice that budget is.
func TestPDFStructBudgetCount(t *testing.T) {
	const budget = 10000
	for _, c := range []struct {
		given int
		past  bool
	}{{budget, false}, {2 * budget, true}} {
		r, visits := pdfStructCountedReader(t, []string{
			"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 3 0 R >>",
			"<< /Type /Pages /Kids [] /Count 0 >>",
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Div /K " + pdfStructWide("4 0 R") + " >>",
		})
		root := r.Trailer().Key("Root").Key("StructTreeRoot")
		if _, over := pdfStructTablesFrom(root, c.given); !over {
			t.Errorf("a walk given %d units is not over its budget", c.given)
		}
		if got := visits.past(budget); got != c.past {
			t.Errorf("a walk given %d units visited %d entries of %d units: past a budget of %d is %v, want %v", c.given, visits.entries, visits.units, budget, got, c.past)
		}
	}
}

// TestPDFStructBudget walks a crafted tree whose element lists itself
// twice in K: the walk branches at every level, and only the budget
// keeps it from running for hours. The tree gives no table, and says it
// was over the budget.
func TestPDFStructBudget(t *testing.T) {
	pdfStructOverBudget(t, []string{
		"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 3 0 R >>",
		"<< /Type /Pages /Kids [] /Count 0 >>",
		"<< /Type /StructTreeRoot /K 4 0 R >>",
		"<< /S /Table /K [5 0 R 5 0 R] >>",
		"<< /S /TBody /K [5 0 R 5 0 R] >>",
	})
}

// TestPDFStructBudgetWide walks crafted trees whose element lists itself
// 2000 times in K: each visit would resolve all 2000 entries, so the
// budget counts every entry of K and not only the nodes visited. One
// tree is a Div among the document's elements, one a table whose row
// lists a cell 2000 times and whose cell lists itself 2000 times.
func TestPDFStructBudgetWide(t *testing.T) {
	t.Run("Div", func(t *testing.T) {
		pdfStructOverBudget(t, []string{
			"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 3 0 R >>",
			"<< /Type /Pages /Kids [] /Count 0 >>",
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Div /K " + pdfStructWide("4 0 R") + " >>",
		})
	})
	t.Run("TableCell", func(t *testing.T) {
		pdfStructOverBudget(t, []string{
			"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 3 0 R >>",
			"<< /Type /Pages /Kids [] /Count 0 >>",
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Table /K 5 0 R >>",
			"<< /S /TR /K " + pdfStructWide("6 0 R") + " >>",
			"<< /S /TD /K " + pdfStructWide("6 0 R") + " >>",
		})
	})
}

// TestPDFStructBudgetLargeEntry walks crafted trees that name, in one
// of the entries the walk reads besides K and Pg, a reference to a
// string of a megabyte, each read once. The library reads the string
// again at each resolve, so every entry read must count what it
// resolved: the walk, given a budget of 10000 units, is over it on the
// one read (a megabyte is 16384 units). A walk that counted K and Pg
// alone spends a few units on these trees and stays under the budget.
func TestPDFStructBudgetLargeEntry(t *testing.T) {
	large := "(" + strings.Repeat("a", 1<<20) + ")"
	head := []string{
		"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 3 0 R >>",
		"<< /Type /Pages /Kids [] /Count 0 >>",
	}
	for _, c := range []struct {
		name    string
		objects []string
	}{
		{"Type", []string{
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Div /Type 5 0 R >>",
			large,
		}},
		{"S", []string{
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S 5 0 R >>",
			large,
		}},
		{"RoleMap", []string{
			"<< /Type /StructTreeRoot /RoleMap << /Div 5 0 R >> /K 4 0 R >>",
			"<< /S /Div >>",
			large,
		}},
		{"Attribute", []string{
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Table /K 6 0 R >>",
			large,
			"<< /S /TR /K 7 0 R >>",
			"<< /S /TD /A 5 0 R >>",
		}},
		{"MCID", []string{
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Table /K 6 0 R >>",
			large,
			"<< /S /TR /K 7 0 R >>",
			"<< /S /TD /K 8 0 R >>",
			"<< /Type /MCR /MCID 5 0 R >>",
		}},
		{"StructParents", []string{
			"<< /Type /StructTreeRoot /K 4 0 R >>",
			"<< /S /Div /Pg 6 0 R >>",
			large,
			"<< /Type /Page /StructParents 5 0 R >>",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := pdfStructReader(t, append(append([]string{}, head...), c.objects...))
			root := r.Trailer().Key("Root").Key("StructTreeRoot")
			if tables, over := pdfStructTablesFrom(root, 10000); !over || tables != nil {
				t.Errorf("got %d tables, over %v; want none, over a budget of 10000 units", len(tables), over)
			}
		})
	}
}

// TestPDFStructBudgetSmallEntry walks the same trees with the large
// string replaced by a short one, so that the large-entry test fails for
// the size it counts and not for anything else the trees hold.
func TestPDFStructBudgetSmallEntry(t *testing.T) {
	r := pdfStructReader(t, []string{
		"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 3 0 R >>",
		"<< /Type /Pages /Kids [] /Count 0 >>",
		"<< /Type /StructTreeRoot /K 4 0 R >>",
		"<< /S /Table /K 6 0 R >>",
		"(a)",
		"<< /S /TR /K 7 0 R >>",
		"<< /S /TD /A 5 0 R /K 8 0 R >>",
		"<< /Type /MCR /MCID 5 0 R >>",
	})
	root := r.Trailer().Key("Root").Key("StructTreeRoot")
	if _, over := pdfStructTablesFrom(root, 10000); over {
		t.Errorf("a tree of small entries is over a budget of 10000 units")
	}
}
