package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/generate"
)

// booksRun runs document books over folder and gives the base names of
// the books it wrote, in the order of the books, and the books that its
// notes on standard output name as not written.
func booksRun(t *testing.T, folder, language, format string, more ...string) (written, left []string, status int, stdout, stderr string) {
	t.Helper()
	out := t.TempDir()
	var o, e bytes.Buffer
	args := append([]string{"document", "books", "--language", language, "--format", format, "--out", out}, more...)
	status = run(append(args, folder), &o, &e)
	for _, name := range generate.BookNames() {
		if _, err := os.Stat(filepath.Join(out, name+"."+format)); err == nil {
			written = append(written, name)
		}
	}
	files, err := os.ReadDir(out)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(files) != len(written) {
		t.Errorf("document books wrote %d files into %s, and %d of them are books in the format %s", len(files), out, len(written), format)
	}
	for _, m := range regexp.MustCompile(`(?m)^\S+: note: document books does not write (\S+): .+; .+$`).FindAllStringSubmatch(o.String(), -1) {
		left = append(left, m[1])
	}
	return written, left, status, o.String(), e.String()
}

// TestBooksOfEachExample writes the books of each example in each
// language and each format. Each of the eight books is written or named
// on standard output with its reason, never both and never neither, and
// the first four are always written. The example library-lending holds
// data for each of the eight books.
func TestBooksOfEachExample(t *testing.T) {
	folders, err := filepath.Glob("../../examples/*/spec/specarch.yaml")
	if estate, _ := filepath.Glob("../../examples/estate/*/specarch.yaml"); err == nil {
		folders = append(folders, estate...)
	}
	if err != nil || len(folders) == 0 {
		t.Fatalf("no example with a root file: %v", err)
	}
	names := generate.BookNames()
	if len(names) != 8 {
		t.Fatalf("document books has %d books; want 8: %v", len(names), names)
	}
	for _, root := range folders {
		folder := filepath.Dir(root)
		var first []string
		for _, language := range generate.Languages() {
			for _, format := range []string{"pdf", "docx"} {
				written, left, status, stdout, stderr := booksRun(t, folder, language, format)
				where := folder + " " + language + " " + format
				if status == 2 {
					t.Fatalf("%s: exit 2: %s%s", where, stdout, stderr)
				}
				if !slices.Equal(written[:min(4, len(written))], names[:4]) {
					t.Errorf("%s: the books written are %v, and the first four are always written", where, written)
				}
				for _, name := range names {
					if slices.Contains(written, name) == slices.Contains(left, name) {
						t.Errorf("%s: the book %s is written: %t, and named as not written: %t; want one of the two", where, name, slices.Contains(written, name), slices.Contains(left, name))
					}
				}
				if first == nil {
					first = written
				} else if !slices.Equal(written, first) {
					t.Errorf("%s: the books written are %v; in en as pdf they are %v", where, written, first)
				}
				if strings.HasSuffix(folder, "library-lending/spec") && !slices.Equal(written, names) {
					t.Errorf("%s: the books written are %v; want each of %v", where, written, names)
				}
			}
		}
	}
}

// TestBookOption gives --book: the named books only are written, a book
// with no data is named with its reason, a run that writes no book exits
// 2, and a name that is no book or a target that is not books is a usage
// error.
func TestBookOption(t *testing.T) {
	written, left, status, stdout, stderr := booksRun(t, "../../examples/library-lending/spec", "en", "pdf", "--book", "user-manual,operations-guide")
	if status == 2 || !slices.Equal(written, []string{"operations-guide", "user-manual"}) || len(left) != 0 {
		t.Errorf("--book user-manual,operations-guide: exit %d, wrote %v, named %v as not written: %s%s", status, written, left, stdout, stderr)
	}

	small := "../../spec/tests/document-books/project"
	written, left, status, stdout, stderr = booksRun(t, small, "en", "docx", "--book=test-document,user-manual")
	if status != 0 || !slices.Equal(written, []string{"test-document"}) || !slices.Equal(left, []string{"user-manual"}) {
		t.Errorf("--book=test-document,user-manual: exit %d, wrote %v, named %v as not written: %s%s", status, written, left, stdout, stderr)
	}
	// Two formats give one note for each book.
	var o, e bytes.Buffer
	status = run([]string{"document", "books", "--format", "pdf,docx", "--book", "test-document,user-manual", "--out", t.TempDir(), small}, &o, &e)
	if status != 0 || strings.Count(o.String(), "does not write user-manual") != 1 || !strings.Contains(e.String(), "2 files written") {
		t.Errorf("--format pdf,docx: exit %d; want 2 files and one note for user-manual: %s%s", status, o.String(), e.String())
	}

	written, left, status, stdout, stderr = booksRun(t, small, "en", "pdf", "--book", "user-manual")
	if status != 2 || len(written) != 0 || !slices.Equal(left, []string{"user-manual"}) || !strings.Contains(stderr, "no book is written") {
		t.Errorf("--book user-manual with no data for it: exit %d, wrote %v, named %v as not written; want exit 2 and the note: %s%s", status, written, left, stdout, stderr)
	}

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"document", "books", "--book", "manual", "--out", "docs", small}, `--book has no value "manual": the books are business-requirements, `},
		{[]string{"document", "books", "--book", "user-manual", "--book", "test-document", "--out", "docs", small}, "--book is given twice"},
		{[]string{"document", "books", "--book", "user-manual,user-manual", "--out", "docs", small}, "names user-manual twice"},
		{[]string{"document", "books", "--out", "docs", small, "--book"}, "--book needs a value"},
		{[]string{"document", "techspec", "--book", "user-manual", "--out", "docs", small}, "specarch document techspec takes no --book"},
	} {
		var o, e bytes.Buffer
		if status := run(c.args, &o, &e); status != 2 || !strings.Contains(e.String(), c.want) {
			t.Errorf("%v: exit %d, and standard error does not say %q: %s", c.args, status, c.want, e.String())
		}
	}
}

// TestMovedPartsAreNamed reads the technical specification book of a
// specification with data for each book: its front matter names the two
// guides that stand in other books, and the two books hold them.
func TestMovedPartsAreNamed(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if status := run([]string{"document", "books", "--format", "docx", "--out", out, "../../examples/library-lending/spec"}, &stdout, &stderr); status == 2 {
		t.Fatalf("document books: exit 2: %s%s", stdout.String(), stderr.String())
	}
	text := docxParts(t, filepath.Join(out, "technical-specification.docx"))
	for _, want := range []string{"Parts in other books", "deployment guide", "installation-and-release", "operations guide", "operations-guide"} {
		if !strings.Contains(text, want) {
			t.Errorf("technical-specification.docx does not say %q", want)
		}
	}
	for book, want := range map[string]string{
		"installation-and-release": "deployment guide",
		"operations-guide":         "operations guide",
		"test-document":            "test runs and failure trend",
		"user-manual":              "user manual",
		"project-records":          "change and defect register",
	} {
		if text := docxParts(t, filepath.Join(out, book+".docx")); !strings.Contains(text, want) {
			t.Errorf("%s.docx does not say %q", book, want)
		}
	}
}
