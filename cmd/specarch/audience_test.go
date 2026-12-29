package main

import (
	"archive/zip"
	"bytes"
	"io"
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
	project := "../../spec/tests/document-questions-internal-record-roles/project"
	if status := run([]string{"document", "books", "--format", "docx", "--audience", "external", "--out", out, project}, &stdout, &stderr); status != 0 {
		t.Fatalf("document books --audience external: exit %d: %s%s", status, stdout.String(), stderr.String())
	}
	books, err := filepath.Glob(filepath.Join(out, "*.docx"))
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 4 {
		t.Fatalf("wrote %d books, want 4: %v", len(books), books)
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
