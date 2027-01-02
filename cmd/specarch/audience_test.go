package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBooksGiveNoInternalApprover reads the text of each book for everyone:
// the front matter has the sentence about the approval, which gave the role
// of an internal stakeholder (ADR-119). A conformance case compares the
// files of a book only as bytes, so its result does not show the sentence.
func TestBooksGiveNoInternalApprover(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	project := "../../spec/tests/document-html-internal-record-roles/project"
	if status := run([]string{"document", "books", "--format", "docx", "--audience", "external", "--out", out, project}, &stdout, &stderr); status != 0 {
		t.Fatalf("document books --audience external: exit %d: %s%s", status, stdout.String(), stderr.String())
	}
	books, err := filepath.Glob(filepath.Join(out, "*.docx"))
	if err != nil {
		t.Fatal(err)
	}
	if len(books) < 4 {
		t.Fatalf("wrote %d books, want the first four at least: %v", len(books), books)
	}
	for _, path := range books {
		text := docxParts(t, path)
		if strings.Contains(text, "approver") {
			t.Errorf("%s gives the internal role approver", filepath.Base(path))
		}
		if want := "approved on 2026-12-15 by an internal stakeholder"; !strings.Contains(text, want) {
			t.Errorf("%s does not say %q", filepath.Base(path), want)
		}
	}
}

// docxParts is the content of every part of a Word file.
func docxParts(t *testing.T, path string) string {
	t.Helper()
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var text strings.Builder
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.Copy(&text, r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	return text.String()
}

// TestQuestionWithNoKindGivesItsPriority writes each document that shows an
// open question, for the team and for everyone, from a specification whose
// questions leave out kind. The parentheses give only the keys the question
// has, with no comma before a key that is missing.
func TestQuestionWithNoKindGivesItsPriority(t *testing.T) {
	project := "../../spec/tests/document-questions-question-no-kind/project"
	for _, target := range []string{"html", "questions", "techspec", "requirements"} {
		for _, audience := range [][]string{nil, {"--audience", "external"}} {
			t.Run(strings.Join(append([]string{target}, audience...), " "), func(t *testing.T) {
				out := t.TempDir()
				var stdout, stderr bytes.Buffer
				args := append([]string{"document", target}, audience...)
				if status := run(append(args, "--out", out, project), &stdout, &stderr); status != 1 {
					t.Fatalf("exit %d, want 1 for the missing kinds: %s%s", status, stdout.String(), stderr.String())
				}
				name := target + ".md"
				if target == "html" {
					name = "index.html"
				}
				data, err := os.ReadFile(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				text := string(data)
				for _, want := range []string{"Q-1 (must)", "Q-2 (should, suspected)", "Q-3 (could, decision)"} {
					if !strings.Contains(text, want) {
						t.Errorf("%s does not say %q", name, want)
					}
				}
				for _, bad := range []string{"(must, )", "(should, , ", "(, ", "Q-4 ("} {
					if strings.Contains(text, bad) {
						t.Errorf("%s says %q", name, bad)
					}
				}
			})
		}
	}
}
