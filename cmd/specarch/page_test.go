package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/SpecArch/specarch/internal/generate"
)

// asProgram makes the test binary run as specarch, for the server of the
// page, which starts the program it came from.
const asProgram = "SPECARCH_TEST_AS_PROGRAM"

// python and chrome are what this machine has, "" for none. No test but
// those of this file opens Chrome.
var python, chrome string

// atVerify names a change of a file that the test binary makes when it runs
// as specarch verify, so that a test can change the specification while a
// tick is written. It is a JSON text of a changeAtVerify.
const atVerify = "SPECARCH_TEST_AT_VERIFY"

// changeAtVerify replaces Old by New in File, one time, before or after the
// first specarch verify that writes a tick.
type changeAtVerify struct{ When, File, Old, New string }

func (c *changeAtVerify) apply(when string) {
	if c == nil || c.When != when {
		return
	}
	data, err := os.ReadFile(c.File)
	if err != nil {
		panic(err)
	}
	if strings.Contains(string(data), c.Old) {
		if err := os.WriteFile(c.File, []byte(strings.Replace(string(data), c.Old, c.New, 1)), 0o600); err != nil {
			panic(err)
		}
	}
}

// modelStops names a file. When it exists, the test binary that runs as
// specarch model removes it and ends with exit status 1. A test stops the
// reading of the ticks one time with it.
const modelStops = "SPECARCH_TEST_MODEL_STOPS"

func TestMain(m *testing.M) {
	if os.Getenv(asProgram) != "" {
		if file := os.Getenv(modelStops); file != "" && len(os.Args) > 1 && os.Args[1] == "model" && os.Remove(file) == nil {
			fmt.Fprintln(os.Stderr, "the test stops specarch model one time")
			os.Exit(1)
		}
		var change *changeAtVerify
		if text := os.Getenv(atVerify); text != "" && len(os.Args) > 1 && os.Args[1] == "verify" && !slices.Contains(os.Args, "--undo") {
			change = &changeAtVerify{}
			if err := json.Unmarshal([]byte(text), change); err != nil {
				panic(err)
			}
		}
		change.apply("before")
		status := run(os.Args[1:], os.Stdout, os.Stderr)
		change.apply("after")
		os.Exit(status)
	}
	python, _ = exec.LookPath("python3")
	chrome, _ = findChrome()
	if err := os.Setenv("CHROME", "off"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// pythonFolder is a folder with python3 and nothing else.
func pythonFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if python == "" {
		t.Fatal("this machine has no python3, which draws the page of specarch document html")
	}
	// The link names the program itself and not a wrapper that looks at its
	// own folder.
	real, err := exec.Command(python, "-c", "import sys; print(sys.executable)").Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(strings.TrimSpace(string(real)), filepath.Join(dir, "python3")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// writePage writes the page of a specification and returns its text.
func writePage(t *testing.T, folder string, options ...string) string {
	t.Helper()
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if status := run(append([]string{"document", "html", "--out", out, folder}, options...), &stdout, &stderr); status == 2 {
		t.Fatalf("document html %v %s: exit 2: %s%s", options, folder, stdout.String(), stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

var (
	pageDrawing = regexp.MustCompile(`(?s)<svg class="drawing".*?</svg>`)
	pageUnread  = regexp.MustCompile(`(?s)<svg.*?</svg>|<a class="back".*?</a>|<p class="bookname">.*?</p>`)
	pageBlock   = regexp.MustCompile(`<br>|</?(?:p|td|th|tr|h[1-6]|li|ul|ol|pre|table|thead|tbody|div|figure|section|article|blockquote)\b[^>]*>`)
	anyTag      = regexp.MustCompile(`(?s)<[^>]*>`)
)

// section is the HTML of one tab.
// bookTabs are the tabs of the books of a page, in order: the books that
// document books writes for the specification (ADR-278).
func bookTabs(page string) []string {
	var tabs []string
	for _, m := range regexp.MustCompile(`<section class="book book" id="([^"]*)"`).FindAllStringSubmatch(page, -1) {
		tabs = append(tabs, m[1])
	}
	return tabs
}

func section(t *testing.T, page, name string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<section class="book [a-z]+" id="` + regexp.QuoteMeta(name) + `".*?</section>`).FindString(page)
	if m == "" {
		t.Fatalf("the page has no tab %s", name)
	}
	return m
}

// TestPageShowsATableOfAText writes a Markdown table into two texts,
// between two sentences: the description of an entity, which a book prints
// as a paragraph of its own, and the why of a requirement, which the books
// print after the label Insight. Each book that prints the text shows the
// table as a table, with the sentences around it, and no tab shows a row
// of it as text with its signs. The Markdown document has the same table.
func TestPageShowsATableOfAText(t *testing.T) {
	folder := pageProject(t, "document-html-others")
	before := snapshot(t, folder)
	for file, change := range map[string][2]string{
		"design/all.yaml": {"    description: A copy a member can borrow.\n",
			"    description: |\n      A copy a member can borrow.\n\n      | Shelf | Hours |\n      | --- | --- |\n      | Night shelf | 20:00 to 08:00 |\n      | Day shelf | 08:00 to 20:00 |\n\n      The desk takes each book back.\n"},
		"specarch.yaml": {"    statement: The desk shall take a book back at any hour.\n",
			"    statement: The desk shall take a book back at any hour.\n    why: |\n      The hours differ by the day.\n\n      | Day | Open |\n      | --- | --- |\n      | Monday | 08:00 |\n\n      The desk tells each change.\n"},
	} {
		if !strings.Contains(before[file], change[0]) {
			t.Fatalf("%s has no %q", file, change[0])
		}
		writeFiles(t, folder, map[string]string{file: strings.Replace(before[file], change[0], change[1], 1)})
	}
	page := writePage(t, folder)
	for book, wants := range map[string][]string{
		"technical-specification":    {"<th>Shelf</th><th>Hours</th>", "<td>Night shelf</td><td>20:00 to 08:00</td>", "<td>Day shelf</td><td>08:00 to 20:00</td>", "A copy a member can borrow.</p>", "The desk takes each book back.</p>"},
		"requirements-specification": {"The hours differ by the day.</p>", "<th>Day</th><th>Open</th>", "<td>Monday</td><td>08:00</td>", "The desk tells each change.</p>"},
		"business-requirements":      {"The hours differ by the day.</p>", "<th>Day</th><th>Open</th>", "<td>Monday</td><td>08:00</td>", "The desk tells each change.</p>"},
	} {
		tab := section(t, page, book)
		for _, want := range wants {
			if !strings.Contains(tab, want) {
				t.Errorf("the tab %s lacks %q", book, want)
			}
		}
	}
	for _, name := range append(bookTabs(page), "others") {
		words := plainWords(section(t, page, name))
		for _, sign := range []string{"| Shelf", "Shelf |", "| Day", "Day |", "---"} {
			if strings.Contains(words, sign) {
				t.Errorf("the tab %s shows a row of a table as text: it has %q", name, sign)
			}
		}
	}
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if status := run([]string{"document", "requirements", "--out", out, folder}, &stdout, &stderr); status == 2 {
		t.Fatalf("document requirements: exit 2: %s%s", stdout.String(), stderr.String())
	}
	const want = "**Insight:** The hours differ by the day.\n\n| Day | Open |\n| --- | --- |\n| Monday | 08:00 |\n\nThe desk tells each change.\n"
	if text := snapshot(t, out)["requirements.md"]; !strings.Contains(text, want) {
		t.Errorf("requirements.md lacks\n%s\nIt has:\n%s", want, text)
	}
}

// TestOthersHoldsWhatNoBookShows compares the parts in the tab Others with
// a list written by hand from the specification and the books: each key x-,
// a value of one word, a value false or true, a number, and a mapping none
// of whose values is shown, each at its file and line. The implementation
// file gives its keys x-, the file it implements and its meta-model, which
// no book prints; its title, its stack and the target of its mapping stand
// in the technical specification, so they are not in the list.
func TestOthersHoldsWhatNoBookShows(t *testing.T) {
	page := writePage(t, pageProject(t, "document-html-others"))
	others := section(t, page, "others")
	got := othersRows(t, page)
	slices.Sort(got)
	want := []string{
		"/entities/Book/properties/onShelf/x-default-of-old-system | true | design/all.yaml:7",
		"/entities/Book/x-table-size | 40000 rows | design/all.yaml:10",
		"/implements | {file: ../../specarch.yaml, version: 1.0.0} | implementation/go/night-shelf.go.specarch-implementation.yaml:3",
		"/info/deliveryMode | scrum | specarch.yaml:2",
		"/mappings/#~1entities~1Book/x-hidden-choice | one row for each copy | implementation/go/night-shelf.go.specarch-implementation.yaml:9",
		"/requirements/CASE-1/x-demand | asked twice a week | specarch.yaml:20",
		"/specarchImplementation | 1.0.0 | implementation/go/night-shelf.go.specarch-implementation.yaml:1",
		"/stakeholders/night-guard/x-watch | the guard counts the shelf | specarch.yaml:7",
		"/stakeholdersComplete/date | 2026-12-31 | specarch.yaml:8",
		"/x-pool | 4 | implementation/go/night-shelf.go.specarch-implementation.yaml:10",
		"/x-shelf | open: true places: 12 label: Night shelf | specarch.yaml:21",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Others holds\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if left := fmt.Sprintf(`title="%d parts that no book shows">%[1]d<`, len(want)); !strings.Contains(page, left) {
		t.Errorf("the tab Others does not give the number %d", len(want))
	}
	if link := `<a href="#/entities/Book">the book</a>`; !strings.Contains(others, link) {
		t.Error("the link of a part of the project to an element is no link")
	}
	if name := "business-requirements/extra.md"; strings.Contains(section(t, page, "business-requirements"), "More about the business") || !strings.Contains(others, "More about the business") {
		t.Errorf("the project's part %s is not in Others alone", name)
	}
	handbook := section(t, page, "page-operations-handbook")
	if !strings.Contains(handbook, "SpecArch does not write this book yet") || !strings.Contains(handbook, "Lock the drawer") {
		t.Error("the folder of a book that SpecArch does not write is no tab that says so")
	}
}

// TestFolderOfABookComesInOthers gives the project a folder in page/ with
// the name of a book that is written for the specification, and one with
// the name of a book that is not written, because the specification holds
// no data for it. The text of each folder is in the tab Others. No folder
// gets a tab of its own that says SpecArch does not write the book
// (ADR-278).
func TestFolderOfABookComesInOthers(t *testing.T) {
	project := pageProject(t, "document-html-others")
	root := filepath.Join(project, "specarch.yaml")
	text, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	// The monitor gives the operations guide its data. Nothing gives the
	// user manual data.
	if err := os.WriteFile(root, append(text, "monitors:\n  shelf-answers: { description: The night shelf answers. }\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	for folder, line := range map[string]string{"operations-guide": "Count the shelf at six.", "user-manual": "Put the book on the shelf."} {
		if err := os.MkdirAll(filepath.Join(project, "page", folder), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, "page", folder, "more.md"), []byte("# More\n\n"+line+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	page := writePage(t, project)
	tabs := bookTabs(page)
	if !slices.Contains(tabs, "operations-guide") || slices.Contains(tabs, "user-manual") {
		t.Fatalf("the tabs of the books are %v; want a tab operations-guide and no tab user-manual", tabs)
	}
	others := section(t, page, "others")
	if !strings.Contains(others, "Count the shelf at six.") || strings.Contains(section(t, page, "operations-guide"), "Count the shelf at six.") {
		t.Error("the folder page/operations-guide, of a book that is written, is not in Others alone")
	}
	if !strings.Contains(others, "Put the book on the shelf.") {
		t.Error("the folder page/user-manual, of a book that is not written, is not in Others")
	}
	if !strings.Contains(others, "Books that are not written") || !strings.Contains(others, "<code>user-manual</code>") {
		t.Error("Others does not name user-manual as a book that is not written")
	}
	for _, id := range []string{"page-operations-guide", "page-user-manual"} {
		if strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("the page has a tab %s for a folder with the name of a book", id)
		}
	}
	// The folder of a book that SpecArch does not write keeps its tab and
	// its notice, and no other tab has that notice.
	if n := strings.Count(page, "SpecArch does not write this book yet"); n != 1 || !strings.Contains(section(t, page, "page-operations-handbook"), "SpecArch does not write this book yet") {
		t.Errorf("the notice of a book that SpecArch does not write stands %d times on the page; want 1, in the tab of operations-handbook", n)
	}
}

// othersRows are the parts in the tab Others: pointer, value and place.
func othersRows(t *testing.T, page string) []string {
	t.Helper()
	var got []string
	for _, row := range regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`).FindAllStringSubmatch(section(t, page, "others"), -1) {
		if cells := tabLines(row[1]); len(cells) == 3 && strings.HasPrefix(cells[0], "/") {
			got = append(got, strings.Join(cells, " | "))
		}
	}
	return got
}

// TestOthersIsTheSameForEveryOutputFolder writes the page of one
// specification into folders that see its files in different ways. The
// books name the root file and the folder of the records as each folder
// sees them. One path holds the name of the specification. One is the name
// of the root file alone, which the address of a source ends with. The path
// of the records is one dot for its own folder, and the word records for
// the folder above it, which is also the name of an entity in the second
// specification. What no book shows is the same for all.
func TestOthersIsTheSameForEveryOutputFolder(t *testing.T) {
	// others writes the page of a copy of the specification into the folder
	// that out names, and gives the rows of Others and the page.
	others := func(t *testing.T, from, name, into string, change map[string][2]string, out func(folder string) string) ([]string, string) {
		t.Helper()
		folder := filepath.Join(t.TempDir(), name)
		if err := os.CopyFS(filepath.Join(folder, into), os.DirFS(from)); err != nil {
			t.Fatal(err)
		}
		for file, words := range change {
			text := snapshot(t, folder)[file]
			if !strings.Contains(text, words[0]) {
				t.Fatalf("%s has no %q", file, words[0])
			}
			writeFiles(t, folder, map[string]string{file: strings.ReplaceAll(text, words[0], words[1])})
		}
		to := out(folder)
		var stdout, stderr bytes.Buffer
		if status := run([]string{"document", "html", "--out", to, filepath.Join(folder, "spec")}, &stdout, &stderr); status == 2 {
			t.Fatalf("document html --out %s: exit 2: %s%s", to, stdout.String(), stderr.String())
		}
		page := snapshot(t, to)["index.html"]
		return othersRows(t, page), page
	}
	far := func(string) string { return filepath.Join(t.TempDir(), "far", "away") }
	folders := []struct {
		what  string
		out   func(folder string) string
		names string // how the page names the root file from this folder
	}{
		{"a folder beside the specification", func(folder string) string { return filepath.Join(folder, "site") }, "from ../spec/specarch.yaml, version"},
		{"the folder of the root file", func(folder string) string { return filepath.Join(folder, "spec") }, "from specarch.yaml, version"},
		{"the folder of the records", func(folder string) string { return filepath.Join(folder, "records") }, "from ../spec/specarch.yaml, version"},
		{"the folder above the specification and the records", func(folder string) string { return folder }, "from spec/specarch.yaml, version"},
	}
	for _, c := range []struct {
		what, from, name, into string
		change                 map[string][2]string
		lacks, holds           string // a row that Others must not have, and one that it has
	}{
		{"an example", "../../examples/lending-desk", "lending-desk", "", nil,
			"/sources/estate-gateway/url", "/info/name | lending-desk | specarch.yaml:"},
		{"an entity with the name records", "../../spec/tests/document-html-others/project", "night-shelf", "spec",
			map[string][2]string{"spec/design/all.yaml": {"  Book:", "  records:"}, "spec/implementation/go/night-shelf.go.specarch-implementation.yaml": {"#/entities/Book", "#/entities/records"}},
			"/entities/records/required", "/entities/records/x-table-size | 40000 rows | design/all.yaml:"},
	} {
		t.Run(c.what, func(t *testing.T) {
			want, page := others(t, c.from, c.name, c.into, c.change, far)
			if !strings.Contains(page, "/"+c.name+"/spec/specarch.yaml") {
				t.Fatal("the page of the folder far away does not name the root file as that folder sees it")
			}
			if !slices.ContainsFunc(want, func(row string) bool { return strings.HasPrefix(row, c.holds) }) {
				t.Errorf("Others lacks %q, which no book shows:\n%s", c.holds, strings.Join(want, "\n"))
			}
			if slices.ContainsFunc(want, func(row string) bool { return strings.HasPrefix(row, c.lacks) }) {
				t.Errorf("Others holds a row %q, which a book shows:\n%s", c.lacks, strings.Join(want, "\n"))
			}
			for _, f := range folders {
				got, page := others(t, c.from, c.name, c.into, c.change, f.out)
				if !strings.Contains(page, f.names) {
					t.Errorf("%s: the page does not name its files with %q", f.what, f.names)
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s: Others holds %d parts, and %d for a folder far away:\n%s\nand\n%s", f.what, len(got), len(want), strings.Join(got, "\n"), strings.Join(want, "\n"))
				}
			}
		})
	}
}

func plainWords(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(anyTag.ReplaceAllString(s, ""))), " ")
}

// tabLines are the texts of a tab, one for each line, cell and item.
func tabLines(section string) []string {
	var out []string
	for _, s := range strings.Split(pageBlock.ReplaceAllString(pageUnread.ReplaceAllString(section, ""), "\x00"), "\x00") {
		if s = plainWords(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

var (
	docxParagraph = regexp.MustCompile(`(?s)<w:p[ >].*?</w:p>`)
	docxStyle     = regexp.MustCompile(`w:pStyle w:val="([^"]*)"`)
	docxGap       = regexp.MustCompile(`<w:(?:tab|br)/>`)
)

// bookLines are the texts of a Word book, one for each paragraph, without
// the list of contents and without the sources of the diagrams, which it
// counts: the page draws them.
func bookLines(t *testing.T, path string) (lines []string, diagrams int) {
	t.Helper()
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	f, err := z.Open("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	inDiagram, before := false, ""
	for _, p := range docxParagraph.FindAllString(string(data), -1) {
		style := ""
		if m := docxStyle.FindStringSubmatch(p); m != nil {
			style = m[1]
		}
		if style == "Caption" {
			diagrams++
			inDiagram = true
			continue
		}
		inDiagram = inDiagram && style == "CodeBlock"
		text := plainWords(docxGap.ReplaceAllString(p, " "))
		if inDiagram || strings.HasPrefix(style, "TOC") || text == "" {
			continue
		}
		// The book has a paragraph for each line of a code block, and the
		// page one block.
		if style == "CodeBlock" && before == style {
			lines[len(lines)-1] += " " + text
		} else {
			lines = append(lines, text)
		}
		before = style
	}
	return lines, diagrams
}

// TestPageHoldsEachBook compares each tab with the book of the same name
// that document books writes: every line of the book is in the tab, in the
// same order, and the tab has no other line. The list of problems at the
// end is worded with the title of the document in each line on the page
// and above the lines in the book, so there the lines are compared without
// their numbers and titles.
func TestPageHoldsEachBook(t *testing.T) {
	for _, folder := range []string{"../../examples/library-lending", "../../examples/lending-desk"} {
		for _, language := range generate.Languages() {
			t.Run(filepath.Base(folder)+" "+language, func(t *testing.T) {
				options := []string{"--language", language}
				page := writePage(t, folder, options...)
				out := t.TempDir()
				var stdout, stderr bytes.Buffer
				if status := run(append([]string{"document", "books", "--format", "docx", "--out", out, folder}, options...), &stdout, &stderr); status == 2 {
					t.Fatalf("document books: exit 2: %s%s", stdout.String(), stderr.String())
				}
				list := "Problems and gaps"
				if language != generate.DefaultLanguage {
					catalog, err := generate.LoadCatalog(language)
					if err != nil {
						t.Fatal(err)
					}
					list = catalog.Translations[list]
				}
				// The place of the root file is from the folder that holds the
				// files, which are two folders of the same depth.
				var tabs []string
				for _, m := range regexp.MustCompile(`<section class="book book" id="([^"]*)"`).FindAllStringSubmatch(page, -1) {
					tabs = append(tabs, m[1])
				}
				// A book with no data in the specification is not written and
				// has no tab (ADR-278).
				var written []string
				for _, name := range generate.BookNames() {
					if _, err := os.Stat(filepath.Join(out, name+".docx")); err == nil {
						written = append(written, name)
					}
				}
				if !slices.Equal(tabs, written) {
					t.Fatalf("the tabs are %v, and document books writes %v", tabs, written)
				}
				if len(written) < 4 {
					t.Fatalf("document books writes %v, and the first four books are always written", written)
				}
				for _, name := range tabs {
					tab := section(t, page, name)
					got := tabLines(tab)
					want, diagrams := bookLines(t, filepath.Join(out, name+".docx"))
					if drawn := len(pageDrawing.FindAllString(tab, -1)); drawn != diagrams {
						t.Errorf("%s: the tab draws %d diagrams, and the book has %d", name, drawn, diagrams)
					}
					g, w := lastIndex(got, list), lastIndex(want, list)
					if g < 0 || w < 0 {
						t.Fatalf("%s: no heading %q in the tab (%d) or the book (%d)", name, list, g, w)
					}
					sameLines(t, name, got[:g], want[:w])
					numbered := regexp.MustCompile(`^\d+\. (.*)$`)
					title, items, listed := "", []string{}, got[g+1:]
					for _, l := range want[w+1:] {
						if m := numbered.FindStringSubmatch(l); m != nil {
							items = append(items, title+": "+m[1])
						} else {
							title = l
						}
					}
					if len(listed) > 0 {
						listed = listed[1:] // the sentence before the list
					}
					// The front matter has no title of its own on the page.
					for i := range min(len(items), len(listed)) {
						if _, text, ok := strings.Cut(items[i], ": "); ok && strings.HasSuffix(listed[i], ": "+text) {
							items[i] = listed[i]
						}
					}
					sameLines(t, name+", the list of problems", listed, items)
				}
			})
		}
	}
}

func lastIndex(lines []string, line string) int {
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i] == line {
			return i
		}
	}
	return -1
}

func sameLines(t *testing.T, what string, got, want []string) {
	t.Helper()
	for i := range max(len(got), len(want)) {
		g, w := "(no line)", "(no line)"
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			t.Errorf("%s: line %d of %d in the tab is\n%s\nand of %d in the book it is\n%s", what, i+1, len(got), g, len(want), w)
			return
		}
	}
}

var (
	pageID   = regexp.MustCompile(` id="([^"]*)"`)
	pageLink = regexp.MustCompile(` href="#([^"]*)"`)
)

// TestPageIsWhole checks each page as a file: each id is there once, each
// link reaches one, every element of the specification has its place, the
// page makes no request, and no part of it is hidden from a reader without
// JavaScript.
func TestPageIsWhole(t *testing.T) {
	for _, folder := range []string{"../../examples/library-lending", "../../examples/lending-desk"} {
		page := writePage(t, folder)
		body := page[strings.Index(page, "<body>"):strings.Index(page, `<script type="application/json"`)]
		body = regexp.MustCompile(`(?s) srcdoc="[^"]*"`).ReplaceAllString(body, "")
		ids := map[string]bool{}
		for _, m := range pageID.FindAllStringSubmatch(body, -1) {
			id := html.UnescapeString(m[1])
			if ids[id] {
				t.Errorf("%s: the id %s is there twice", folder, id)
			}
			ids[id] = true
		}
		for _, m := range pageLink.FindAllStringSubmatch(body, -1) {
			if id := html.UnescapeString(m[1]); id != "" && !ids[id] {
				t.Errorf("%s: the link #%s reaches nothing", folder, id)
			}
		}
		for id := range pageData(t, page).Elements {
			if !ids[id] {
				t.Errorf("%s: the element %s has no place", folder, id)
			}
		}
		for _, bad := range []string{"<link", "@import", "@font-face", " src=\"http", "url(http"} {
			if strings.Contains(page, bad) {
				t.Errorf("%s: the page holds %q, which makes a request", folder, bad)
			}
		}
		if !strings.Contains(page, `content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:"`) || !strings.Contains(page, `data-mode="file"`) {
			t.Errorf("%s: the page allows a request, or does not say that it is a file", folder)
		}
		for _, m := range regexp.MustCompile(`<section class="book[^>]*>`).FindAllString(page, -1) {
			if strings.Contains(m, "hidden") {
				t.Errorf("%s: %s is hidden without JavaScript", folder, m)
			}
		}
		if again := writePage(t, folder); again != page {
			t.Errorf("%s: a second run writes another page", folder)
		}
	}
}

type dataOfPage struct {
	Elements map[string][2]string `json:"elements"`
	Lines    map[string]string    `json:"lines"`
}

func pageData(t *testing.T, page string) dataOfPage {
	t.Helper()
	_, rest, ok := strings.Cut(page, `<script type="application/json" id="data">`)
	text, _, end := strings.Cut(rest, "</script>")
	var data dataOfPage
	if err := json.Unmarshal([]byte(text), &data); !ok || !end || err != nil {
		t.Fatalf("the data of the page does not read: %v", err)
	}
	return data
}

// TestPageForEveryone writes the page with --audience external: a key x- in
// an internal element, what the page knows of it, the parts of the project
// and the ticks are left out, and a key x- beside it is there.
func TestPageForEveryone(t *testing.T) {
	folder := pageProject(t, "document-html-others")
	all := writePage(t, folder)
	var stdout, stderr bytes.Buffer
	out := t.TempDir()
	if status := run([]string{"document", "html", "--audience", "external", "--out", out, folder}, &stdout, &stderr); status != 0 {
		t.Fatalf("exit %d: %s%s", status, stdout.String(), stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	everyone := string(data)
	for _, secret := range []string{"the guard counts the shelf", "night-guard", "shelf.svg", "Notes of the project"} {
		if !strings.Contains(all, secret) {
			t.Errorf("the page of the team lacks %q", secret)
		}
		if strings.Contains(everyone, secret) {
			t.Errorf("the page for everyone gives %q", secret)
		}
	}
	if want := "asked twice a week"; !strings.Contains(everyone, want) {
		t.Errorf("the page for everyone lacks %q, which is not internal", want)
	}
	if d := pageData(t, everyone); len(d.Elements)+len(d.Lines) > 0 {
		t.Errorf("the page for everyone gives %d elements and %d lines to tick", len(d.Elements), len(d.Lines))
	}
	if want := "left out of a page for everyone"; !strings.Contains(stderr.String(), want) {
		t.Errorf("the run does not say that the parts of the project are %s: %s", want, stderr.String())
	}
}

// pageProject is a copy of the project of a design test.
func pageProject(t *testing.T, name string) string {
	t.Helper()
	return copyFolder(t, filepath.Join("..", "..", "spec", "tests", name, "project"))
}

// TestPageOptions runs the options of the html target that a design test
// cannot: with no python3, with a template of its own and with one that
// fails.
func TestPageOptions(t *testing.T) {
	folder := pageProject(t, "document-writes-html")
	document := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		status := run(append([]string{"document"}, args...), &stdout, &stderr)
		return status, stdout.String(), stderr.String()
	}
	t.Run("a template of its own", func(t *testing.T) {
		template, out := t.TempDir(), t.TempDir()
		writeFiles(t, template, map[string]string{"page.css": "/* the style of the project */ :root { --top: 1px; }"})
		if status, _, stderr := document("html", "--template", template, "--out", out, folder); status != 0 {
			t.Fatalf("exit %d: %s", status, stderr)
		}
		page := snapshot(t, out)["index.html"]
		if !strings.Contains(page, "/* the style of the project */") || strings.Contains(page, "--sidewidth: 300px") || !strings.Contains(page, "'use strict'") {
			t.Error("the page does not have the style of --template and the script of the program")
		}
		// A page that render.py cannot make leaves the last good one.
		writeFiles(t, template, map[string]string{"render.py": "raise SystemExit('the drawing broke')"})
		status, _, stderr := document("html", "--template", template, "--out", out, folder)
		if status != 2 || !strings.Contains(stderr, "the drawing broke") || !strings.Contains(stderr, "exit status 1") {
			t.Errorf("a render.py that fails: exit %d: %s", status, stderr)
		}
		if snapshot(t, out)["index.html"] != page {
			t.Error("a render.py that fails takes the last good page away")
		}
		writeFiles(t, template, map[string]string{"render.py": "", "template.html": "{{NOTHING}}"})
		if status, _, stderr := document("html", "--template", template, "--out", out, folder); status != 2 || !strings.Contains(stderr, "it wrote no page") {
			t.Errorf("a render.py that writes nothing: exit %d: %s", status, stderr)
		}
		if err := os.Remove(filepath.Join(template, "render.py")); err != nil {
			t.Fatal(err)
		}
		if status, _, stderr := document("html", "--template", template, "--out", out, folder); status != 2 || !strings.Contains(stderr, "no such value: NOTHING") {
			t.Errorf("a template with an unknown value: exit %d: %s", status, stderr)
		}
		empty := t.TempDir()
		if status, _, stderr := document("html", "--template", empty, "--out", out, folder); status != 2 || !strings.Contains(stderr, "has none of the files") {
			t.Errorf("a template with no file: exit %d: %s", status, stderr)
		}
	})
	t.Run("no python3", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		out := t.TempDir()
		for _, args := range [][]string{{"html", "--out", out, folder}, {"html", "--open", folder}} {
			if status, _, stderr := document(args...); status != 2 || !strings.Contains(stderr, "there is no python3") || !strings.Contains(stderr, "install Python 3") {
				t.Errorf("document %v: exit %d: %s", args, status, stderr)
			}
		}
		if len(snapshot(t, out)) > 0 {
			t.Error("a page was written without python3")
		}
		if status, _, stderr := document("books", "--out", out, folder); status != 0 {
			t.Errorf("document books needs python3: exit %d: %s", status, stderr)
		}
	})
	t.Run("a role that is no stakeholder", func(t *testing.T) {
		status, stdout, stderr := document("html", "--open", "--by", "nobody-known", "--name", "Alex Example", folder)
		if status != 2 || stdout != "" || !strings.Contains(stderr, "--by nobody-known is no stakeholder of") || !strings.Contains(stderr, "the keys are owner") {
			t.Errorf("exit %d: %s%s", status, stdout, stderr)
		}
	})
	t.Run("a block that cannot be drawn", func(t *testing.T) {
		render, err := os.ReadFile("../../page/render.py")
		if err != nil {
			t.Fatal(err)
		}
		// The second block of the first document becomes a drawing with no
		// size, which render.py cannot draw.
		const reads = "    content = json.loads(sys.stdin.buffer.read().decode(\"utf-8\"))\n"
		breaks := reads + "    content[\"tabs\"][0][\"parts\"][1][\"blocks\"][1] = {\"kind\": \"diagram\", \"id\": \"broken-block\", \"code\": \"\", \"alt\": \"\"}\n"
		if strings.Count(string(render), reads) != 1 {
			t.Fatalf("render.py does not read its content with %q", reads)
		}
		template, out := t.TempDir(), t.TempDir()
		writeFiles(t, template, map[string]string{"render.py": strings.Replace(string(render), reads, breaks, 1)})
		status, _, stderr := document("html", "--template", template, "--out", out, folder)
		if status != 0 {
			t.Fatalf("exit %d: %s", status, stderr)
		}
		if want := "the block broken-block is not drawn: KeyError: 'width' (render.py:"; !strings.Contains(stderr, want) {
			t.Errorf("standard error does not say %q: %s", want, stderr)
		}
		broken, whole := snapshot(t, out)["index.html"], writePage(t, folder)
		if want := `<p class="fault">broken-block: KeyError: &#x27;width&#x27;</p>`; strings.Count(broken, want) != 1 {
			t.Fatalf("the page does not have the error at the block one time: %s", want)
		}
		first := regexp.MustCompile(`<section class="book [a-z]+" id="([^"]*)"`).FindStringSubmatch(whole)[1]
		got, want := tabLines(section(t, broken, first)), tabLines(section(t, whole, first))
		at := slices.IndexFunc(got, func(l string) bool { return strings.HasPrefix(l, "broken-block: KeyError") })
		if at < 1 || at >= len(want) || !slices.Equal(got[:at], want[:at]) {
			t.Fatalf("the blocks before the one that is not drawn are not all there: the error is line %d of %d", at, len(got))
		}
		if rest := got[at+1:]; len(rest) == 0 || len(rest) > len(want)-at || !slices.Equal(rest, want[len(want)-len(rest):]) {
			t.Errorf("the blocks after the one that is not drawn are not all there: %d lines after the error, and the whole tab has %d lines", len(rest), len(want))
		}
		for _, name := range append(bookTabs(whole), "others") {
			if name != first && section(t, broken, name) != section(t, whole, name) {
				t.Errorf("the tab %s differs from the one of the whole page", name)
			}
		}
	})
	t.Run("no Chrome", func(t *testing.T) {
		t.Setenv("CHROME", filepath.Join(t.TempDir(), "chrome"))
		out := t.TempDir()
		status, _, stderr := document("html", "--out", out, folder)
		if status != 0 || !strings.Contains(stderr, "nobody checked that") {
			t.Errorf("exit %d: %s", status, stderr)
		}
		if len(snapshot(t, out)) != 1 {
			t.Error("the page is not written without Chrome")
		}
	})
}

// served is a running specarch document html --open.
type served struct {
	t       *testing.T
	address string
	said    *sharedBuffer
}

type sharedBuffer struct {
	sync.Mutex
	bytes.Buffer
}

func (b *sharedBuffer) Write(p []byte) (int, error) {
	b.Lock()
	defer b.Unlock()
	return b.Buffer.Write(p)
}

func (b *sharedBuffer) text() string {
	b.Lock()
	defer b.Unlock()
	return b.String()
}

func open(t *testing.T, folder string, options ...string) *served {
	t.Helper()
	return openWith(t, nil, folder, options...)
}

// openWith starts the server with more values in its environment.
func openWith(t *testing.T, env []string, folder string, options ...string) *served {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(program, append([]string{"document", "html", "--open", folder}, options...)...)
	// BROWSER is the program that Python opens an address with.
	cmd.Env = append(append(os.Environ(), asProgram+"=1", "BROWSER=true"), env...)
	s := &served{t: t, said: &sharedBuffer{}}
	cmd.Stderr = s.said
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// The errors of the specification come before the address.
	lines := bufio.NewReader(out)
	line, err := lines.ReadString('\n')
	for err == nil && !strings.HasPrefix(line, "http://") {
		line, err = lines.ReadString('\n')
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		if err := cmd.Wait(); err != nil {
			t.Errorf("the server ends with %v: %s", err, s.said.text())
		}
	})
	s.address = strings.TrimSpace(line)
	if !regexp.MustCompile(`^http://127\.0\.0\.1:\d+/$`).MatchString(s.address) {
		t.Fatalf("the server gives the address %q: %s", s.address, s.said.text())
	}
	return s
}

// ask sends a call as the page does; change alters it first.
func (s *served) ask(method, path, body string, change func(*http.Request)) (int, string, http.Header) {
	s.t.Helper()
	r, err := http.NewRequest(method, s.address+path, strings.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", strings.TrimSuffix(s.address, "/"))
	}
	if change != nil {
		change(r)
	}
	answer, err := http.DefaultClient.Do(r)
	if err != nil {
		s.t.Fatal(err)
	}
	defer answer.Body.Close()
	data, err := io.ReadAll(answer.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return answer.StatusCode, string(data), answer.Header
}

type stateOfPage struct {
	Version string `json:"version"`
	Fault   string `json:"fault"`
	Can     bool   `json:"can"`
	Ticks   map[string][]struct {
		By   string `json:"by"`
		Name string `json:"name"`
		At   string `json:"at"`
		Text string `json:"text"`
	} `json:"ticks"`
}

func (s *served) state() stateOfPage {
	s.t.Helper()
	status, text, _ := s.ask("GET", "state", "", nil)
	var state stateOfPage
	if err := json.Unmarshal([]byte(text), &state); err != nil || status != 200 {
		s.t.Fatalf("state: HTTP %d: %v: %s", status, err, text)
	}
	return state
}

// until waits for a state the server comes to by itself.
func (s *served) until(what string, good func(stateOfPage) bool) stateOfPage {
	s.t.Helper()
	for end := time.Now().Add(30 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		state := s.state()
		if good(state) {
			return state
		}
		if time.Now().After(end) {
			s.t.Fatalf("the server does not come to: %s; it has %+v: %s", what, state, s.said.text())
		}
	}
}

// TestServedPageRefuses sends the server what no page of its own sends. It
// refuses each call with the reason, and no file changes.
func TestServedPageRefuses(t *testing.T) {
	folder := pageProject(t, "document-writes-html")
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(folder, "away")); err != nil {
		t.Fatal(err)
	}
	s := open(t, folder, "--by", "owner", "--name", "Alex Example")
	page := pageData(t, writePage(t, folder))
	var element string
	for id := range page.Elements {
		element = id
		break
	}
	before := snapshot(t, filepath.Join(folder, "design"))
	tick := fmt.Sprintf(`{"name": %q, "on": true, "text": %q}`, element, page.Elements[element][1])
	port := regexp.MustCompile(`:\d+`).FindString(strings.TrimPrefix(s.address, "http:"))
	for _, c := range []struct {
		what, method, path, body string
		change                   func(*http.Request)
		status                   int
		says                     string
	}{
		{"another Host", "GET", "", "", func(r *http.Request) { r.Host = "evil.example" + port }, 403, "the Host"},
		{"another Host for a tick", "POST", "tick", tick, func(r *http.Request) { r.Host = "evil.example" + port }, 403, "the Host"},
		{"another port as Host", "GET", "state", "", func(r *http.Request) { r.Host = "127.0.0.1:1" }, 403, "the Host"},
		{"another Origin", "POST", "tick", tick, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, 403, "the Origin"},
		{"another Origin that reads", "GET", "state", "", func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, 403, "the Origin"},
		{"no Origin for a write", "POST", "tick", tick, func(r *http.Request) { r.Header.Del("Origin") }, 403, "the Origin"},
		{"the Origin null", "POST", "run", "{}", func(r *http.Request) { r.Header.Set("Origin", "null") }, 403, "the Origin"},
		{"a form", "POST", "tick", tick, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415, "application/json"},
		{"a body with no JSON", "POST", "tick", "x", nil, 400, "this is no JSON"},
		{"a list", "POST", "tick", "[]", nil, 400, "a JSON object"},
		{"too much", "POST", "tick", strings.Repeat(" ", 1<<20+1), nil, 413, "1048576"},
		{"another call", "POST", "write", "{}", nil, 404, "no such call: /write"},
		{"a file", "GET", "../specarch.yaml", "", nil, 404, "no such page"},
		{"a tick with a file", "POST", "tick", `{"name": "a", "on": true, "text": "b", "file": "c"}`, nil, 400, "nothing else"},
		{"a tick on nothing", "POST", "tick", `{"name": "/no/line", "on": true, "text": "b"}`, nil, 404, "no line /no/line"},
		{"a tick on another text", "POST", "tick", fmt.Sprintf(`{"name": %q, "on": true, "text": "old"}`, element), nil, 409, "read it again"},
		{"validate with a path", "POST", "validate", `{"paths": ["/"]}`, nil, 400, "takes no input"},
		{"a command that writes", "POST", "run", `{"tool": "derive", "inputs": {"folder": ["."]}}`, nil, 403, "derive is no command that only reads"},
		{"a command that is none", "POST", "run", `{"tool": ["validate"], "inputs": {}}`, nil, 403, "no command that only reads"},
		{"a path outside", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["/etc"]}}`, nil, 403, "outside the folder"},
		{"a path up", "POST", "run", `{"tool": "validate", "inputs": {"paths": [".", "design/../.."]}}`, nil, 403, "outside the folder"},
		{"a link that leads outside", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["away"]}}`, nil, 403, "outside the folder"},
		{"the home folder", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["~"]}}`, nil, 403, "outside the folder"},
		{"a path after a second sign", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["a=b=../../x"]}}`, nil, 403, "outside the folder"},
		{"a path after a colon", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["a=b:/etc"]}}`, nil, 403, "outside the folder"},
		{"an option as a path", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["--out=/tmp"]}}`, nil, 400, "may not start with -"},
		{"an input that is none", "POST", "run", `{"tool": "validate", "inputs": {"paths": ["."], "out": "x"}}`, nil, 400, "no input is named out"},
		{"an input of another type", "POST", "run", `{"tool": "validate", "inputs": {"paths": "."}}`, nil, 400, "not of the type array"},
		{"a missing input", "POST", "run", `{"tool": "validate", "inputs": {}}`, nil, 400, "is missing"},
	} {
		status, text, _ := s.ask(c.method, c.path, c.body, c.change)
		if status != c.status || !strings.Contains(text, c.says) {
			t.Errorf("%s: HTTP %d, want %d with %q: %s", c.what, status, c.status, c.says, text)
		}
	}
	if d := changedFiles(before, snapshot(t, filepath.Join(folder, "design"))); len(d) > 0 {
		t.Errorf("a refused call changed %v", d)
	}
	if found, _ := os.ReadDir(outside); len(found) > 0 {
		t.Errorf("a refused call wrote %v outside the folder", found)
	}
	if status, _, header := s.ask("GET", "", "", nil); status != 200 || header.Get("X-Frame-Options") != "DENY" || header.Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("the page: HTTP %d with %v", status, header)
	}
}

// TestServedPageCommands runs the panel: Validate gives what specarch
// validate finds, and the list holds the commands that only read.
func TestServedPageCommands(t *testing.T) {
	folder := pageProject(t, "document-html-marks-problems")
	s := open(t, folder)
	status, text, _ := s.ask("POST", "validate", "{}", nil)
	var got struct {
		Diagnostics []struct{ Severity, Rule string } `json:"diagnostics"`
	}
	if err := json.Unmarshal([]byte(text), &got); err != nil || status != 200 {
		t.Fatalf("validate: HTTP %d: %v: %s", status, err, text)
	}
	var stdout, stderr bytes.Buffer
	run([]string{"validate", folder}, &stdout, &stderr)
	want := strings.Count(stdout.String(), ": error: ") + strings.Count(stdout.String(), ": warning: ")
	if len(got.Diagnostics) != want || want == 0 {
		t.Errorf("validate gives %d findings on the page and %d in a terminal", len(got.Diagnostics), want)
	}

	status, text, _ = s.ask("GET", "tools", "", nil)
	var listed struct {
		Tools []struct{ Name string } `json:"tools"`
	}
	if err := json.Unmarshal([]byte(text), &listed); err != nil || status != 200 {
		t.Fatalf("tools: HTTP %d: %v: %s", status, err, text)
	}
	names := map[string]bool{}
	for _, one := range listed.Tools {
		names[one.Name] = true
	}
	for _, tool := range listing(definedCommands(t), true).Tools {
		only := tool.Annotations.ReadOnly
		if tool.Name != "mcp" && names[tool.Name] != only {
			t.Errorf("the page offers %s: %v, and it only reads: %v", tool.Name, names[tool.Name], only)
		}
	}
	status, text, _ = s.ask("POST", "run", `{"tool": "gaps", "inputs": {"paths": ["."]}}`, nil)
	if status != 200 || !strings.Contains(text, `"isError"`) {
		t.Errorf("gaps: HTTP %d: %s", status, text)
	}
	if status, text, _ = s.ask("POST", "tick", `{"name": "a", "on": true, "text": "b"}`, nil); status != 403 || !strings.Contains(text, "--by") {
		t.Errorf("a tick with no role: HTTP %d: %s", status, text)
	}
}

// TestServedPageTicks ticks an element and a line of the page and takes
// both ticks back, reads the ticks of an older form, and follows a change
// of the text.
func TestServedPageTicks(t *testing.T) {
	folder := pageProject(t, "document-html-others")
	root := filepath.Join(folder, "specarch.yaml")
	data, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	// The tick of an older form: the digest is of the JSON text of Python.
	old := `{"description": "A person who borrows books."}`
	sum, err := exec.Command(python, "-c", "import hashlib, sys; print(hashlib.sha256(sys.argv[1].encode()).hexdigest()[:12])", old).Output()
	if err != nil {
		t.Fatal(err)
	}
	was := "member: { description: A person who borrows books. }"
	with := fmt.Sprintf("member: { description: A person who borrows books., x-verified: { by: member, name: Alex Example, at: \"2026-12-01T10:00:00+07:00\", text: %q } }", strings.TrimSpace(string(sum)))
	if !strings.Contains(string(data), was) {
		t.Fatalf("%s has no %q", root, was)
	}
	// The marks of an older form in verified.txt: the name of the line and
	// the digest were made another way, so no line of the page has them.
	olderMarks := "2026-12-01T10:05:00+07:00 | member | Alex Example | 0123456789ab | TBL-7\n2026-12-02T08:00:00+07:00 | night-guard | Sam Example | ba9876543210 | picture of the shelf\n"
	writeFiles(t, folder, map[string]string{"specarch.yaml": strings.Replace(string(data), was, with, 1), "verified.txt": "# The marks of the page.\n" + olderMarks})
	before := snapshot(t, folder)

	s := open(t, folder, "--by", "member", "--name", "Alex Example")
	page := pageData(t, s.page())
	state := s.state()
	for name, want := range map[string][4]string{"TBL-7": {"member", "Alex Example", "2026-12-01T10:05:00+07:00", "0123456789ab"}, "picture of the shelf": {"night-guard", "Sam Example", "2026-12-02T08:00:00+07:00", "ba9876543210"}} {
		ticks := state.Ticks[name]
		if len(ticks) != 1 || [4]string{ticks[0].By, ticks[0].Name, ticks[0].At, ticks[0].Text} != want {
			t.Errorf("the mark of the older form on %s reads as %+v, want %v", name, ticks, want)
		}
	}
	const stakeholder = "/stakeholders/member"
	if ticks := state.Ticks[stakeholder]; len(ticks) != 1 || ticks[0].Text != page.Elements[stakeholder][1] || ticks[0].Name != "Alex Example" {
		t.Errorf("the tick of the older form reads as %+v; the text is %v", ticks, page.Elements[stakeholder])
	}
	if !state.Can {
		t.Error("a person cannot tick, although --by gives the role")
	}

	const element = "/entities/Book"
	send := func(name string, on bool, text string) {
		t.Helper()
		if status, answer, _ := s.ask("POST", "tick", fmt.Sprintf(`{"name": %q, "on": %v, "text": %q}`, name, on, text), nil); status != 200 {
			t.Fatalf("tick %s %v: HTTP %d: %s", name, on, status, answer)
		}
	}
	send(element, true, page.Elements[element][1])
	if ticks := s.state().Ticks[element]; len(ticks) != 1 || ticks[0].By != "member" || ticks[0].Text != page.Elements[element][1] {
		t.Errorf("after a tick on %s the state has %+v", element, ticks)
	}
	if d := changedFiles(before, snapshot(t, folder)); !slices.Equal(d, []string{"design/all.yaml"}) {
		t.Errorf("a tick on an element changes %v", d)
	}
	if text := snapshot(t, folder)["design/all.yaml"]; strings.Count(text, " verified:") != 1 {
		t.Errorf("a tick on an element is not one key verified in it:\n%s", text)
	}
	send(element, false, page.Elements[element][1])
	if d := changedFiles(before, snapshot(t, folder)); len(d) > 0 {
		t.Errorf("a tick taken back leaves changes in %v", d)
	}

	var line string
	for name := range page.Lines {
		if line == "" || name < line {
			line = name
		}
	}
	send(line, true, page.Lines[line])
	notes := snapshot(t, folder)["verified.txt"]
	last := strings.Split(strings.TrimSpace(notes), "\n")
	words := strings.Split(last[len(last)-1], " | ")
	if len(words) != 5 || words[1] != "member" || words[2] != "Alex Example" || words[3] != page.Lines[line] || words[4] != line {
		t.Errorf("verified.txt says %q for the line %s", words, line)
	}
	if !strings.HasPrefix(notes, before["verified.txt"]) {
		t.Errorf("a tick on a line changes the marks that were in verified.txt:\n%s", notes)
	}
	if ticks := s.state().Ticks[line]; len(ticks) != 1 {
		t.Errorf("after a tick on the line %s the state has %+v", line, ticks)
	}
	var stdout, stderr bytes.Buffer
	if status := run([]string{"validate", folder}, &stdout, &stderr); strings.Contains(stdout.String(), "verified.txt") || status == 2 {
		t.Errorf("validate says of verified.txt: exit %d: %s%s", status, stdout.String(), stderr.String())
	}
	send(line, false, page.Lines[line])
	if text := snapshot(t, folder)["verified.txt"]; text != before["verified.txt"] {
		t.Errorf("a tick taken back leaves verified.txt as\n%s\nand it was\n%s", text, before["verified.txt"])
	}

	// A tick whose text changed stays, and no longer is of the text of now.
	send(element, true, page.Elements[element][1])
	version := s.state().Version
	text := snapshot(t, folder)["design/all.yaml"]
	writeFiles(t, folder, map[string]string{"design/all.yaml": strings.Replace(text, "A copy a member can borrow.", "A copy a member borrows.", 1)})
	state = s.until("the page after a change of the specification", func(now stateOfPage) bool { return now.Version != version })
	now := pageData(t, s.page())
	if ticks := state.Ticks[element]; len(ticks) != 1 || ticks[0].Text == now.Elements[element][1] {
		t.Errorf("after a change of its text the tick of %s is %+v and its text %v", element, ticks, now.Elements[element])
	}
}

// TestServedPageTickDuringChange changes the specification while a tick is
// written. A tick is never stored for a text that the person did not read,
// and the page follows each change that is not the tick.
func TestServedPageTickDuringChange(t *testing.T) {
	const book, need, read = "/entities/Book", "/needs/NEED-1", "A copy a member can borrow."
	for _, c := range []struct {
		what, element, file, when, old, new string
		status                              int
	}{
		{"the text of the element changes before the tick is written", book, "design/all.yaml", "before", read, "A copy that a member borrows for a week.", 409},
		{"another element of the file changes before the tick is written", need, "specarch.yaml", "before", "asked twice a week", "asked three times a week", 200},
		{"the text of the element changes after the tick is written", book, "design/all.yaml", "after", read, "A copy that a member borrows for a week.", 200},
	} {
		t.Run(c.what, func(t *testing.T) {
			folder := pageProject(t, "document-html-others")
			change, err := json.Marshal(changeAtVerify{When: c.when, File: filepath.Join(folder, c.file), Old: c.old, New: c.new})
			if err != nil {
				t.Fatal(err)
			}
			s := openWith(t, []string{atVerify + "=" + string(change)}, folder, "--by", "member", "--name", "Alex Example")
			page, version := pageData(t, s.page()), s.state().Version
			digest := page.Elements[c.element][1]
			if digest == "" {
				t.Fatalf("the page has no element %s", c.element)
			}
			status, answer, _ := s.ask("POST", "tick", fmt.Sprintf(`{"name": %q, "on": true, "text": %q}`, c.element, digest), nil)
			if status != c.status {
				t.Fatalf("the tick: HTTP %d, want %d: %s", status, c.status, answer)
			}
			text := snapshot(t, folder)[c.file]
			if !strings.Contains(text, c.new) {
				t.Fatalf("the test did not change the file:\n%s", text)
			}
			if stored := strings.Contains(text, " verified:"); stored != (c.status == 200) {
				t.Errorf("after HTTP %d the file holds a tick: %v:\n%s", status, stored, text)
			}
			if c.status == 409 && !strings.Contains(answer, "changed while the mark was written") {
				t.Errorf("the refusal does not give the reason: %s", answer)
			}
			// The page follows the change, although a tick was written at
			// the same time.
			state := s.until("the page after the change during the tick", func(now stateOfPage) bool { return now.Version != version })
			now := pageData(t, s.page()).Elements[c.element][1]
			ticks := state.Ticks[c.element]
			switch {
			case c.status == 409:
				if len(ticks) > 0 {
					t.Errorf("the tick that was refused is in the state: %+v", ticks)
				}
			case len(ticks) != 1 || ticks[0].Text != digest:
				t.Errorf("the tick is not of the text that the person read (%s): %+v", digest, ticks)
			}
			// Only where the element kept its text, the page shows it as
			// checked.
			same := c.old != read
			if same != (now == digest) {
				t.Errorf("the element kept its text: %v, and the page has the digest %s after %s", same, now, digest)
			}
			if good := len(ticks) == 1 && ticks[0].Text == now; good != same {
				t.Errorf("the page shows the element as checked: %v", good)
			}
		})
	}
}

// TestServedPageTickNotReadAgain stops the reading of the ticks one time,
// right after the server wrote a tick or took one out. The text of a tick
// that was written is not compared then, so the server takes the tick back
// and gives the reason. A tick that a person took out stays out. The page
// goes on after each.
func TestServedPageTickNotReadAgain(t *testing.T) {
	const element = "/entities/Book"
	for _, c := range []struct {
		what string
		line bool // a line of the page that is no element
		on   bool // the tick that is not read again is written, or else taken out
	}{
		{"a tick on an element is written", false, true},
		{"a tick on a line is written", true, true},
		{"a tick on an element is taken out", false, false},
		{"a tick on a line is taken out", true, false},
	} {
		t.Run(c.what, func(t *testing.T) {
			folder := pageProject(t, "document-html-others")
			stop := filepath.Join(t.TempDir(), "stop")
			s := openWith(t, []string{modelStops + "=" + stop}, folder, "--by", "member", "--name", "Alex Example")
			page, before := pageData(t, s.page()), snapshot(t, folder)
			name, text, file := element, page.Elements[element][1], "design/all.yaml"
			if c.line {
				name, file = "", "verified.txt"
				for line := range page.Lines {
					if name == "" || line < name {
						name = line
					}
				}
				text = page.Lines[name]
			}
			if name == "" || text == "" {
				t.Fatalf("the page has no such line: %q with the text %q", name, text)
			}
			tick := func(on bool) (int, string) {
				t.Helper()
				status, answer, _ := s.ask("POST", "tick", fmt.Sprintf(`{"name": %q, "on": %v, "text": %q}`, name, on, text), nil)
				return status, answer
			}
			// stored says whether the file holds the tick.
			stored := func() bool {
				now := snapshot(t, folder)[file]
				if c.line {
					return strings.Contains(now, " | "+name+"\n")
				}
				return strings.Contains(now, " verified:")
			}
			if !c.on {
				if status, answer := tick(true); status != 200 || !stored() {
					t.Fatalf("the tick before the test: HTTP %d, in the file: %v: %s", status, stored(), answer)
				}
			}
			// The server has seen every file now, so the next specarch model
			// is the one that reads the ticks after this tick.
			writeFiles(t, filepath.Dir(stop), map[string]string{"stop": ""})
			status, answer := tick(c.on)
			if _, err := os.Stat(stop); err == nil {
				t.Fatalf("the reading of the ticks was not stopped: HTTP %d: %s", status, answer)
			}
			if stored() {
				t.Errorf("after HTTP %d the file holds the tick:\n%s", status, snapshot(t, folder)[file])
			}
			if c.on {
				for _, want := range []string{"the marks cannot be read again after the mark on " + name + " was written", "specarch model ended with exit status 1", "the test stops specarch model one time", "so the mark is taken back"} {
					if status != 500 || !strings.Contains(answer, want) {
						t.Errorf("HTTP %d, want 500 with %q: %s", status, want, answer)
					}
				}
				if !c.line && snapshot(t, folder)[file] != before[file] {
					t.Errorf("the tick that is taken back leaves %s as\n%s", file, snapshot(t, folder)[file])
				}
			} else {
				var state stateOfPage
				if err := json.Unmarshal([]byte(answer), &state); err != nil || status != 200 || len(state.Ticks[name]) > 0 {
					t.Errorf("HTTP %d, want 200 and no tick on %s: %v: %s", status, name, err, answer)
				}
				// The server writes the line before it answers. It comes to
				// the test through a pipe, so it can come after the answer.
				const want = "is out of its file, and the marks are not read again: specarch model ended with exit status 1"
				for end := time.Now().Add(10 * time.Second); !strings.Contains(s.said.text(), want); time.Sleep(50 * time.Millisecond) {
					if time.Now().After(end) {
						t.Errorf("the server does not say on standard error that the ticks were not read again: %s", s.said.text())
						break
					}
				}
			}
			if ticks := s.state().Ticks[name]; len(ticks) > 0 {
				t.Errorf("the state has the tick: %+v", ticks)
			}
			// The page goes on: the same tick is written and read now.
			if status, answer := tick(true); status != 200 || !stored() {
				t.Fatalf("the tick after the stop: HTTP %d, in the file: %v: %s", status, stored(), answer)
			}
			state := s.until("the tick that was written after the stop", func(now stateOfPage) bool { return len(now.Ticks[name]) == 1 })
			if state.Fault != "" || state.Ticks[name][0].Text != text {
				t.Errorf("after the stop the page has the fault %q and the tick %+v, want the text %s", state.Fault, state.Ticks[name], text)
			}
		})
	}
}

func (s *served) page() string {
	s.t.Helper()
	status, text, _ := s.ask("GET", "", "", nil)
	if status != 200 {
		s.t.Fatalf("the page: HTTP %d: %s", status, text)
	}
	return text
}

// TestServedPageStays changes the template while the page is served: the
// page follows, a template that fails leaves the last good page with the
// reason, and a good one takes the reason away.
func TestServedPageStays(t *testing.T) {
	folder, template := pageProject(t, "document-writes-html"), t.TempDir()
	writeFiles(t, template, map[string]string{"page.css": "/* first */"})
	s := open(t, folder, "--template", template)
	first := s.page()
	if !strings.Contains(first, "/* first */") || !strings.Contains(first, `data-mode="served"`) || !strings.Contains(first, "connect-src 'self'") {
		t.Error("the served page is not the one of the template, made for the server")
	}
	version := s.state().Version
	writeFiles(t, template, map[string]string{"page.css": "/* second */"})
	version = s.until("the page after a change of the template", func(now stateOfPage) bool { return now.Version != version }).Version
	second := s.page()
	if !strings.Contains(second, "/* second */") {
		t.Error("the page does not have the changed style")
	}
	writeFiles(t, template, map[string]string{"template.html": "{{NOTHING}}"})
	state := s.until("the reason why there is no new page", func(now stateOfPage) bool { return now.Fault != "" })
	if !strings.Contains(state.Fault, "no such value: NOTHING") || state.Version != version || s.page() != second {
		t.Errorf("a broken template: the reason is %q, and the last good page stays: %v", state.Fault, s.page() == second)
	}
	if err := os.Remove(filepath.Join(template, "template.html")); err != nil {
		t.Fatal(err)
	}
	s.until("the page with no reason", func(now stateOfPage) bool { return now.Fault == "" })
	if s.page() != second {
		t.Error("the page of the repaired template differs from the last good one")
	}
}

// inChrome opens a page in Chrome, without a window, with a script of the
// test in it, and gives what the script returned.
func inChrome(t *testing.T, page, address string, width int, script string) map[string]any {
	t.Helper()
	at := strings.LastIndex(page, "</body>")
	file := filepath.Join(t.TempDir(), "page.html")
	if err := os.WriteFile(file, []byte(page[:at]+"<script>"+probe(script)+"</script>"+page[at:]), 0o600); err != nil {
		t.Fatal(err)
	}
	return probed(t, "file://"+file+address, width)
}

// probe is a script that runs the script of a test when the page is there,
// and puts what it returned on the html element.
func probe(script string) string {
	return `addEventListener('load', async () => {
const root = document.documentElement, faults = [];
addEventListener('error', (event) => faults.push(event.message));
const wait = () => new Promise((done) => setTimeout(done, 200));
let out;
try { out = await (async () => {` + script + `})(); } catch (fault) { out = { error: String(fault.stack) }; }
root.dataset.probe = JSON.stringify({ ...out, faults, drawn: root.dataset.drawn, width: innerWidth });
});`
}

// probed opens an address and gives what the probe on it returned.
func probed(t *testing.T, address string, width int) map[string]any {
	t.Helper()
	out := chromeRun(t, "--window-size="+fmt.Sprint(width)+",900", "--virtual-time-budget=60000", "--dump-dom", address)
	m := regexp.MustCompile(`<html[^>]* data-probe="([^"]*)"`).FindSubmatch(out)
	if m == nil {
		t.Fatalf("the page gives no result in Chrome at %d wide", width)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), &got); err != nil {
		t.Fatal(err)
	}
	if got["error"] != nil || got["drawn"] != "yes" || len(got["faults"].([]any)) > 0 || got["width"] != float64(width) {
		t.Fatalf("the page at %d wide: %v", width, got)
	}
	return got
}

func chromeRun(t *testing.T, args ...string) []byte {
	t.Helper()
	if chrome == "" {
		t.Skip("this machine has no Chrome")
	}
	var out, said bytes.Buffer
	cmd := exec.Command(chrome, append([]string{"--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir=" + t.TempDir()}, args...)...)
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = &out, &said, 5*time.Second
	if err := cmd.Run(); err != nil && out.Len() == 0 {
		t.Fatalf("%s: %v: %s", chrome, err, said.String())
	}
	return out.Bytes()
}

// TestPageInChrome uses the page as a reader does, at three widths: each tab
// can be clicked and opens its book, nothing scrolls sideways, a link opens
// the tab of its line, an address does so too, and the search finds a text
// in every tab.
func TestPageInChrome(t *testing.T) {
	page := writePage(t, "../../examples/library-lending")
	tabs := append(bookTabs(page), "others")
	for _, width := range []int{700, 1280, 1800} {
		got := inChrome(t, page, "", width, `
const tabs = [...document.querySelectorAll('#books a')], clicked = [], rows = new Set();
for (const tab of tabs) {
  const box = tab.getBoundingClientRect(), x = box.x + box.width / 2, y = box.y + box.height / 2;
  rows.add(Math.round(box.y));
  if (box.left < 0 || box.right > innerWidth) throw new Error(tab.textContent + ' is outside the window');
  if (!tab.contains(document.elementFromPoint(x, y))) throw new Error(tab.textContent + ' is covered');
  document.elementFromPoint(x, y).click();
  await wait();
  const shown = [...document.querySelectorAll('.book')].filter((one) => one.checkVisibility({ contentVisibilityAuto: true }) && !one.hidden);
  clicked.push([tab.dataset.book, shown.map((one) => one.id).join(' '), location.hash, tab.getAttribute('aria-current')].join(' | '));
}
const bar = document.getElementById('bar'), main = document.querySelector('main').getBoundingClientRect();
const service = [...document.querySelectorAll('.served, .tick')].filter((one) => one.checkVisibility()).length;
return { clicked, service, rows: rows.size, sideways: Math.max(root.scrollWidth - innerWidth, bar.scrollWidth - bar.clientWidth), under: main.top + scrollY - bar.offsetHeight };`)
		var want []any
		for _, name := range tabs {
			want = append(want, name+" | "+name+" | #"+name+" | true")
		}
		if !slices.Equal(got["clicked"].([]any), want) {
			t.Errorf("at %d wide the tabs open\n%v\nwant\n%v", width, got["clicked"], want)
		}
		if got["service"].(float64) > 0 {
			t.Errorf("at %d wide the page as a file shows %v parts that need the server", width, got["service"])
		}
		if got["sideways"].(float64) > 0 {
			t.Errorf("at %d wide the page scrolls sideways by %v", width, got["sideways"])
		}
		if got["under"].(float64) < 0 {
			t.Errorf("at %d wide the bar covers the text by %v", width, got["under"])
		}
		t.Logf("%d wide: the tabs stand in %v rows", width, got["rows"])
	}

	got := inChrome(t, page, "#/entities/Loan", 1280, `
const shown = () => document.querySelector('.book:not([hidden])').id;
const place = document.getElementById('/entities/Loan'), first = [shown(), place.closest('.book').id, document.querySelector('.aimed')?.contains(place)];
const top = document.querySelector('.aimed').getBoundingClientRect().top, bar = document.getElementById('bar').offsetHeight;
let across = 0;
for (const from of document.querySelectorAll('.book')) {
  const link = [...from.querySelectorAll('a[href^="#"]')].find((one) => document.getElementById(one.getAttribute('href').slice(1))?.closest('.book') !== from);
  if (!link) continue;
  document.querySelector('#books a[data-book="' + from.id + '"]').click(); await wait();
  link.click(); await wait();
  const to = document.getElementById(link.getAttribute('href').slice(1)).closest('.book').id;
  if (shown() !== to) throw new Error(link.getAttribute('href') + ' opens ' + shown() + ' and not ' + to);
  across += 1;
}
const search = document.getElementById('search'), found = {};
for (const book of document.querySelectorAll('.book')) {
  // A text that this tab holds and the tabs before it do not.
  const before = [...document.querySelectorAll('.book')].slice(0, [...document.querySelectorAll('.book')].indexOf(book)).map((one) => one.textContent.toLowerCase().replace(/\s+/g, ' ')).join(' ');
  const line = [...book.querySelectorAll('p, td')].map((one) => one.textContent.toLowerCase().replace(/\s+/g, ' ').trim()).find((text) => text.length > 12 && text.length < 200 && !before.includes(text));
  search.value = line; search.dispatchEvent(new Event('input')); await wait();
  document.getElementById('find').requestSubmit(); await wait();
  found[book.id] = shown() + (document.querySelector('.hit') ? '' : ' no hit') ;
}
return { first, top, bar, across, found };`)
	if first := got["first"].([]any); first[0] != first[1] || first[2] != true {
		t.Errorf("the address #/entities/Loan opens %v", first)
	}
	if got["top"].(float64) < got["bar"].(float64) {
		t.Errorf("the line of the address stands at %v, under the bar of %v", got["top"], got["bar"])
	}
	if got["across"].(float64) < 1 {
		t.Error("no link of the page leads to another tab")
	}
	for _, name := range tabs {
		if got["found"].(map[string]any)[name] != name {
			t.Errorf("the search for a text of %s opens %v", name, got["found"].(map[string]any)[name])
		}
	}
}

// TestServedPageInChrome uses the served page as a person does: Validate
// shows what is wrong with a link to its entry, the list of commands runs
// one, the panel hides again, and a tick on the page is in the file.
func TestServedPageInChrome(t *testing.T) {
	if chrome == "" {
		t.Skip("this machine has no Chrome")
	}
	folder, template := pageProject(t, "document-html-others"), t.TempDir()
	script, err := os.ReadFile("../../page/page.js")
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, template, map[string]string{"page.js": string(script) + probe(`
const el = (id) => document.getElementById(id), seen = (one) => one.checkVisibility();
const until = async (what, good) => { for (let i = 0; i < 100; i += 1) { const found = good(); if (found) return found; await wait(); } throw new Error('never: ' + what); };
await until('the ticks', () => el('progress').textContent);
const before = [el('panelbutton').textContent, seen(el('panel'))];
el('validate').click();
await until('the result', () => el('result').querySelector('li, .clean'));
const shown = [el('panelbutton').textContent, seen(el('panel'))];
const finding = el('result').querySelector('li'), to = finding.querySelector('a').getAttribute('href');
await until('the commands', () => document.querySelector('#tools details'));
const names = [...document.querySelectorAll('#tools summary')].map((one) => one.textContent.split(':')[0]);
const gaps = document.querySelectorAll('#tools details')[names.indexOf('gaps')];
gaps.open = true; gaps.querySelector('form').requestSubmit();
await until('the answer', () => el('answer').querySelector('pre'));
const answer = el('answer').querySelector('pre').textContent, main = document.querySelector('main').getBoundingClientRect(), panel = el('panel').getBoundingClientRect();
const box = [...document.querySelectorAll('.tick')].find((one) => one.dataset.name === '/entities/Book');
box.click();
await until('the tick', () => el('progress').textContent.startsWith('1 '));
const lost = [...document.querySelectorAll('#lostlist tr')].map((row) => [...row.cells].map((cell) => cell.textContent).join(' | ')), lostSeen = seen(el('lost'));
el('panelbutton').click();
const hidden = [el('panelbutton').textContent, seen(el('panel'))];
return { before, shown, hidden, finding: finding.textContent, to, reaches: Boolean(document.getElementById(to.slice(1))), names, answer, beside: main.right <= panel.left, notice: el('notice').textContent, checked: box.checked, title: box.title, lost, lostSeen };`)})
	// The marks of an older form match no line of the page.
	const older = "2026-12-01T10:05:00+07:00 | member | Alex Example | 0123456789ab | TBL-7"
	writeFiles(t, folder, map[string]string{"verified.txt": "# The marks of the page.\n" + older + "\n"})
	s := open(t, folder, "--template", template, "--by", "member", "--name", "Alex Example")
	got := probed(t, s.address, 1280)
	if lost := got["lost"].([]any); len(lost) != 1 || lost[0] != older || got["lostSeen"] != true {
		t.Errorf("the panel lists the marks that match no line as %v, shown: %v; want %q", lost, got["lostSeen"], older)
	}
	for key, want := range map[string]string{"before": "[Show panel false]", "shown": "[Hide panel true]", "hidden": "[Show panel false]", "reaches": "true", "beside": "true", "notice": "Marks that match no line now: 1. They stay in the file verified.txt, and the panel lists them.", "checked": "true"} {
		if fmt.Sprint(got[key]) != want {
			t.Errorf("%s is %v, want %s", key, got[key], want)
		}
	}
	if finding := got["finding"].(string); !strings.Contains(finding, "unheard: member was never heard") || got["to"] != "#/stakeholders/member" {
		t.Errorf("Validate shows %q with a link to %v", finding, got["to"])
	}
	if slices.Contains(got["names"].([]any), any("derive")) || !slices.Contains(got["names"].([]any), any("gaps")) {
		t.Errorf("the panel lists %v", got["names"])
	}
	if !strings.Contains(got["title"].(string), "Alex Example (member)") {
		t.Errorf("the box says %q", got["title"])
	}
	if text := snapshot(t, folder)["design/all.yaml"]; !strings.Contains(text, "verified:") || !strings.Contains(text, "Alex Example") {
		t.Errorf("the tick on the page is not in the file:\n%s", text)
	}
}

// TestPageWithoutScriptAndInPrint opens the page without its script, and
// with the rules of the print: every tab is on it, one after the other, and
// nothing that needs the script is.
func TestPageWithoutScriptAndInPrint(t *testing.T) {
	page := writePage(t, "../../examples/lending-desk")
	const media = "@media print"
	if strings.Count(page, media) < 2 {
		t.Fatalf("the page has no rules for the print")
	}
	at := strings.LastIndex(page, "<script>")
	for name, opened := range map[string]string{
		"no script": page[:at] + "<script>document.documentElement.dataset.drawn = 'yes'</script>\n</body>\n</html>\n",
		"print":     strings.ReplaceAll(page, media, "@media all"),
	} {
		got := inChrome(t, opened, "#test-document", 1280, `
const shown = [], seen = (one) => one.checkVisibility() && one.getBoundingClientRect().height > 0;
let end = -Infinity;
for (const book of document.querySelectorAll('.book')) {
  const box = book.getBoundingClientRect(), last = [...book.querySelectorAll('p, tr, li')].pop();
  if (seen(book) && seen(last) && box.top >= end) shown.push(book.id);
  end = box.bottom;
}
return { shown, tools: [...document.querySelectorAll('.script, .served, .tick')].filter(seen).map((one) => one.id || one.className) };`)
		var want []any
		for _, name := range append(bookTabs(page), "others") {
			want = append(want, name)
		}
		if !slices.Equal(got["shown"].([]any), want) {
			t.Errorf("%s: the page shows %v, one after the other; want %v", name, got["shown"], want)
		}
		if tools := got["tools"].([]any); len(tools) > 0 {
			t.Errorf("%s: the page shows %v, which need the script", name, tools)
		}
	}
}
