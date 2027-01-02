package generate

import (
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
)

// TestNoDocumentLeavesTheBooks holds the documents of the four books of
// ADR-248, written here by hand, against the books of today: each of
// these documents is in a book, and a document that left its book is
// named in the table "Parts in other books" of that book (ADR-278).
func TestNoDocumentLeavesTheBooks(t *testing.T) {
	before := map[string][]string{
		"business-requirements":      {"brd"},
		"requirements-specification": {"requirements", "traceability"},
		"technical-specification":    {"techspec", "deployment", "operations"},
		"test-document":              {"testplan", "traceability"},
	}
	defs := map[string]bookDef{}
	holder := map[string]string{}
	for _, def := range bookDefs() {
		defs[def.name] = def
		for _, target := range def.targets {
			if _, ok := holder[target]; !ok {
				holder[target] = def.name
			}
		}
	}
	for book, documents := range before {
		def, ok := defs[book]
		if !ok {
			t.Errorf("the book %s is no book any more", book)
			continue
		}
		if def.data != nil {
			t.Errorf("the book %s is not always written: it has a condition on the data", book)
		}
		for _, document := range documents {
			switch {
			case slices.Contains(def.targets, document):
			case holder[document] == "":
				t.Errorf("the document %s left the book %s, and no book holds it", document, book)
			case !slices.Contains(def.elsewhere, document):
				t.Errorf("the document %s left the book %s for %s, and the table of the parts in other books does not name it", document, book, holder[document])
			}
		}
	}
}

// TestBookPlan reads two small specifications: one with no data for the
// four new books, and one with a part for each.
func TestBookPlan(t *testing.T) {
	parse := func(text string) *yaml.Node {
		t.Helper()
		doc := source.Parse([]byte(text))
		if doc.Root == nil {
			t.Fatalf("the specification does not parse:\n%s", text)
		}
		return doc.Root
	}
	small := parse("specarch: \"1.0\"\ninfo:\n  title: Small\n  version: 1.0.0\nentities:\n  Item:\n    fields:\n      id: { type: string }\nenvironments: {}\n")
	written, left := bookPlan(nil, small, nil, &State{})
	var names, leftNames []string
	for _, def := range written {
		names = append(names, def.name)
	}
	for _, b := range left {
		leftNames = append(leftNames, b.Name)
		if b.Reason == "" {
			t.Errorf("the book %s is not written, and it has no reason", b.Name)
		}
	}
	if want := BookNames()[:4]; !slices.Equal(names, want) {
		t.Errorf("the books written are %v; want %v", names, want)
	}
	if want := BookNames()[4:]; !slices.Equal(leftNames, want) {
		t.Errorf("the books not written are %v; want %v", leftNames, want)
	}
	// The technical specification names the two guides that left it, each
	// with the reason why its book is not written.
	for _, def := range written {
		if def.name != "technical-specification" {
			continue
		}
		if len(def.parts) != 2 {
			t.Fatalf("the technical specification names %d parts in other books; want 2", len(def.parts))
		}
		for _, p := range def.parts {
			if p.reason == "" {
				t.Errorf("the part %s is in %s, which is not written, and the row gives no reason", p.title, p.book)
			}
		}
	}

	full := parse("specarch: \"1.0\"\ninfo:\n  title: Full\n  version: 1.0.0\nenvironments:\n  live: { description: The live system. }\nmonitors:\n  up: { description: The system answers. }\npages:\n  home: { title: Home }\nquestions:\n  Q-1: { question: Which hours? }\n")
	written, left = bookPlan(nil, full, nil, &State{})
	if len(left) != 0 || len(written) != len(BookNames()) {
		t.Fatalf("the plan writes %d books and leaves %v; want each of %v written", len(written), left, BookNames())
	}
	for _, def := range written {
		switch def.name {
		case "installation-and-release":
			// The specification has no handover, so the book says why the
			// handover document is not in it.
			if slices.Contains(def.targets, "handover") || len(def.absent) != 1 {
				t.Errorf("installation-and-release holds %v and gives %d reasons for a document that is not in it; want no handover and 1 reason", def.targets, len(def.absent))
			}
		case "technical-specification":
			for _, p := range def.parts {
				if p.reason != "" {
					t.Errorf("the part %s is in %s, which is written, and the row says: %s", p.title, p.book, p.reason)
				}
			}
		}
		if len(def.contains) != len(def.targets) {
			t.Errorf("the book %s holds %d documents and names %d in its front matter", def.name, len(def.targets), len(def.contains))
		}
	}

	// --book takes the named books only, and still names one with no data.
	written, left = bookPlan([]string{"test-document", "user-manual"}, small, nil, &State{})
	if len(written) != 1 || written[0].name != "test-document" || len(left) != 1 || left[0].Name != "user-manual" {
		t.Errorf("the plan of test-document and user-manual writes %d books and leaves %v", len(written), left)
	}
}

// TestBookReasonsInEveryLanguage requires of every language's catalog
// the reason of each book that is not written, and of the handover
// document that is not in its book: the code gives them to tr as values,
// so the check of the texts in the code does not see them.
func TestBookReasonsInEveryLanguage(t *testing.T) {
	reasons := []string{noHandoverPart}
	for _, def := range bookDefs() {
		if (def.data == nil) != (def.reason == "") {
			t.Errorf("the book %s has a condition on the data or a reason, and not both", def.name)
		}
		if def.reason != "" {
			reasons = append(reasons, def.reason)
		}
	}
	for _, tag := range Languages()[1:] {
		c, err := LoadCatalog(tag)
		if err != nil {
			t.Fatal(err)
		}
		for _, reason := range reasons {
			if c.Translations[reason] == "" || !c.Dynamic[reason] {
				t.Errorf("the catalog of %s does not give, under dynamic: %q", tag, reason)
			}
		}
	}
}
