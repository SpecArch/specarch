package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestExtractedDatabaseGeneratesSQL reads the catalogue of a database with
// three schemas, puts the mappings extract database writes into an
// implementation file as they are, and generates the SQL from them: nothing
// is refused, each table stands in its own schema again, and specarch check
// finds every table of the dump (ADR-265).
func TestExtractedDatabaseGeneratesSQL(t *testing.T) {
	built := newPlugins(t).build(t, "sql")
	work := t.TempDir()
	copyTree(t, "../../spec/tests/extract-database-namespace/service", filepath.Join(work, "service"))
	makeRepository(t, work, &caseRepository{Folder: "service", Commits: [][]string{{"migrations"}, {"catalogue.json"}}})
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	t.Setenv("PATH", built+string(os.PathListSeparator)+filepath.Dir(git))
	runs := func(args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if status := run(args, &stdout, &stderr); status != 0 {
			t.Fatalf("specarch %s: status %d, want 0\n%s%s", strings.Join(args, " "), status, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	runs("extract", "database", "--implementation-out", "database.mappings.yaml", "--out", "spec", "service/catalogue.json")
	mappings, err := os.ReadFile("database.mappings.yaml")
	if err != nil {
		t.Fatal(err)
	}
	const head = `specarchImplementation: "1.0.0"
info: { title: Database in Go, version: 0.1.0 }
implements: { file: ../../specarch.yaml, version: 0.1.0 }
stack: { language: { name: Go, version: "1.26" } }
targets:
  sql: { output: ../../../migrations, dialect: postgresql }
`
	if err := os.MkdirAll("spec/implementation/go", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("spec/implementation/go/database.go.specarch-implementation.yaml", append([]byte(head), mappings...), 0o644); err != nil {
		t.Fatal(err)
	}
	// A folder of a stage is listed in the root file, as for any author.
	root, err := os.ReadFile("spec/specarch.yaml")
	if err != nil {
		t.Fatal(err)
	}
	listed := strings.Replace(string(root), "\nstages: [design]\n", "\nstages: [design, implementation]\n", 1)
	if listed == string(root) {
		t.Fatalf("the extracted root file no longer has stages: [design]\n%s", root)
	}
	if err := os.WriteFile("spec/specarch.yaml", []byte(listed), 0o644); err != nil {
		t.Fatal(err)
	}
	runs("generate", "sql", "--unapproved", "spec")
	written, err := os.ReadFile("migrations/0001_expand.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(written)
	for _, want := range []string{
		"CREATE SCHEMA IF NOT EXISTS lending;", "CREATE SCHEMA IF NOT EXISTS membership;",
		"CREATE TABLE lending.loans (", "CREATE TABLE lending.notes (",
		"CREATE TABLE membership.members (", "CREATE TABLE membership.notes (", "CREATE TABLE settings (",
		"CREATE INDEX ix_loans_due_on ON lending.loans (due_on);", "CREATE INDEX loans_by_label ON lending.loans (label);",
		"REFERENCES membership.members (id)",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("the migration lacks %q\n%s", want, sql)
		}
	}
	if out := runs("check", "spec", "service/catalogue.json"); !strings.Contains(out, "0 differences") {
		t.Errorf("specarch check finds a difference between the dump and its own extraction\n%s", out)
	}
}
