package main

import (
	"bytes"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestExtractedDatabaseGeneratesSQL reads the catalogue of a database with
// three schemas, puts the mappings extract database writes into an
// implementation file as they are, and generates the SQL from them: nothing
// is refused, each table stands in its own schema again, and specarch check
// finds every table of the dump (ADR-265). A run without the mappings writes
// the same namespaces.
func TestExtractedDatabaseGeneratesSQL(t *testing.T) {
	runs := extractedCase(t, "extract-database-namespace")
	runs("extract", "database", "--implementation-out", "database.mappings.yaml", "--out", "spec", "service/catalogue.json")
	// The namespace is a fact of the design, so a run that writes no mapping
	// writes it too, and the same entities.
	runs("extract", "database", "--out", "without-mappings", "service/catalogue.json")
	for name, namespace := range map[string]string{
		"lending-loans": "lending", "lending-notes": "lending",
		"membership-members": "membership", "membership-notes": "membership", "settings": "",
	} {
		file := filepath.Join("design", "entities", name+".yaml")
		with, err := os.ReadFile(filepath.Join("spec", file))
		if err != nil {
			t.Fatal(err)
		}
		without, err := os.ReadFile(filepath.Join("without-mappings", file))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(with, without) {
			t.Errorf("%s differs without --implementation-out\n%s\nwith it:\n%s", file, without, with)
		}
		if namespace == "" {
			if bytes.Contains(without, []byte("namespace:")) {
				t.Errorf("%s names a namespace for a table in public\n%s", file, without)
			}
		} else if !bytes.Contains(without, []byte("\n    namespace: "+namespace+"\n")) {
			t.Errorf("without --implementation-out, %s lacks namespace: %s\n%s", file, namespace, without)
		}
	}
	implement(t, "database.mappings.yaml")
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

// TestExtractedDatabaseSchemaNotSnakeCase holds the other half of the rule: a
// schema whose name is not in snake_case is not converted, so generate sql
// stops for each of its tables until a person writes the namespace and takes
// the schema out of the mapping. The namespace alone does not lift it.
func TestExtractedDatabaseSchemaNotSnakeCase(t *testing.T) {
	runs := extractedCase(t, "extract-database-schema-not-snake-case")
	runs("extract", "database", "--implementation-out", "database.mappings.yaml", "--out", "spec", "service/catalogue.json")
	implement(t, "database.mappings.yaml")
	refused := func(when string, tables ...string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if status := run([]string{"generate", "sql", "--unapproved", "spec"}, &stdout, &stderr); status != 1 {
			t.Fatalf("%s: generate sql gives status %d, want 1\n%s%s", when, status, stdout.String(), stderr.String())
		}
		for _, table := range tables {
			if out := stdout.String() + stderr.String(); !strings.Contains(out, "its mapping names the table "+table) {
				t.Errorf("%s: generate sql does not name the table %s\n%s", when, table, out)
			}
		}
		if _, err := os.Stat("migrations"); !os.IsNotExist(err) {
			t.Errorf("%s: generate sql wrote migrations, or their folder cannot be read: %v", when, err)
		}
	}
	tables := []string{"Sales.orders", "old__crm.contacts", "old__crm.visits"}
	refused("as extracted", tables...)
	for name, namespace := range map[string]string{"sales-orders": "sales", "old-crm-contacts": "old_crm", "old-crm-visits": "old_crm"} {
		replaceIn(t, filepath.Join("spec", "design", "entities", name+".yaml"), "\n    type: object\n", "\n    type: object\n    namespace: "+namespace+"\n")
	}
	refused("with the namespace alone", tables...)
	for _, table := range tables {
		_, name, _ := strings.Cut(table, ".")
		replaceIn(t, implementationFile, "target: table "+table+"\n", "target: table "+name+"\n")
	}
	runs("generate", "sql", "--unapproved", "spec")
	written, err := os.ReadFile("migrations/0001_expand.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"CREATE TABLE sales.orders (", "CREATE TABLE old_crm.contacts (", "CREATE TABLE old_crm.visits ("} {
		if !strings.Contains(string(written), want) {
			t.Errorf("the migration lacks %q\n%s", want, written)
		}
	}
}

// TestCheckReadsQuotedIndexNames compares the extraction of a database whose
// names PostgreSQL prints in double quotes with its own dump: the plain index
// that the mapping lists is the one in the database (BUG-107). An index on
// other columns still differs, and so does one on a quoted column, since the
// specification's column has the name in snake_case.
func TestCheckReadsQuotedIndexNames(t *testing.T) {
	runs := extractedCase(t, "extract-database-index-quoted-names")
	runs("extract", "database", "--implementation-out", "database.mappings.yaml", "--out", "spec", "service/catalogue.json")
	implement(t, "database.mappings.yaml")
	check := func() string {
		var stdout, stderr bytes.Buffer
		run([]string{"check", "spec", "service/catalogue.json"}, &stdout, &stderr)
		return stdout.String() + stderr.String()
	}
	const index = "order.ix_order_placed_on]"
	const differs = "[index_differs user." + index
	out := check()
	if !strings.Contains(out, "1 dump compared") || strings.Contains(out, index) {
		t.Errorf("specarch check does not find the index of the quoted table as the mapping lists it\n%s", out)
	}
	if !strings.Contains(out, "[index_differs Sales.orders.orders_due]") {
		t.Errorf("specarch check does not report the index on the quoted column DueOn\n%s", out)
	}
	replaceIn(t, implementationFile, "{fields: [placedOn]}", "{fields: [id], name: ix_order_placed_on}")
	if out := check(); !strings.Contains(out, differs) {
		t.Errorf("specarch check does not report an index on another column\n%s", out)
	}
	// One column whose name holds a comma is not the two columns that the
	// name reads as.
	replaceIn(t, implementationFile, "{fields: [id], name: ix_order_placed_on}", "{fields: [placedOn, id], name: ix_order_placed_on}")
	replaceIn(t, "service/catalogue.json", `\"order\" USING btree (placed_on)`, `\"order\" USING btree (\"placed_on, id\")`)
	caseGit(t, "service", "commit", "-q", "--no-gpg-sign", "-a", "-m", "Commit 3 of the case")
	if out := check(); !strings.Contains(out, differs) {
		t.Errorf("specarch check takes an index on the one column \"placed_on, id\" for one on the columns placed_on and id\n%s", out)
	}
}

// TestExtractGoAndDatabaseAskOneNamespace reads the same schemas from a
// dxlib module and from the catalogue: a schema in snake_case is the
// namespace of its entity, and the merge of the two trees keeps one question
// for each schema that no namespace can hold. It also keeps the question for
// the names of the tables.
func TestExtractGoAndDatabaseAskOneNamespace(t *testing.T) {
	runs := extractedModule(t)
	runs("extract", "database", "--out", "trees/database", "service/catalogue.json")
	runs("extract", "go", "--source-key", "module", "--out", "trees/go", "module")
	out := runs("merge", "--out", "merged", "trees/database", "trees/go")
	for _, want := range []string{
		"on #/entities/SalesOrders/namespace, is left out; Q-1 of trees/database asks it",
		"on #/entities/OldCrmContacts/namespace, #/entities/OldCrmVisits/namespace, is left out; Q-2 of trees/database asks it",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the merge lacks %q\n%s", want, out)
		}
	}
	shelves, err := os.ReadFile("merged/design/entities/stock-room-shelves.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(shelves), "\n    namespace: stock_room\n") {
		t.Errorf("the merged entity lacks namespace: stock_room\n%s", shelves)
	}
	// Neither tree gives the names of the tables, so the merge keeps a should
	// question at each entity whose table would get another name (BUG-123).
	runs("merge", "--out", "merged-go-first", "trees/go", "trees/database")
	for _, tree := range []string{"merged", "merged-go-first"} {
		held := map[string]bool{}
		for id, question := range nameQuestions(t, tree+"/design/questions.yaml") {
			if question.Priority != "should" {
				t.Errorf("%s: %s is a %s question, want should", tree, id, question.Priority)
			}
			for _, at := range question.Blocks {
				held[at] = true
			}
		}
		want := []string{"#/entities/OldCrmContacts", "#/entities/OldCrmVisits", "#/entities/SalesOrders", "#/entities/StockRoomShelves"}
		if got := slices.Sorted(maps.Keys(held)); !slices.Equal(got, want) {
			t.Errorf("%s asks for the names of the tables at %v, want %v", tree, got, want)
		}
	}
}

// TestExtractGoAndDatabaseNameOneTable reads the same tables from a dxlib
// module and from the catalogue: the mapping of each entity both trees hold
// names the same table, and so does the mapping of each table that only the
// module declares (BUG-123).
func TestExtractGoAndDatabaseNameOneTable(t *testing.T) {
	runs := extractedModule(t)
	runs("extract", "database", "--implementation-out", "database.mappings.yaml", "--out", "trees/database", "service/catalogue.json")
	runs("extract", "go", "--implementation-out", "go.mappings.yaml", "--out", "trees/go", "module")
	database, module := mappedTargets(t, "database.mappings.yaml"), mappedTargets(t, "go.mappings.yaml")
	want := map[string]string{
		"#/entities/SalesOrders": "table Sales.orders", "#/entities/OldCrmContacts": "table old__crm.contacts",
		"#/entities/OldCrmVisits": "table old__crm.visits", "#/entities/StockRoomShelves": "table shelves",
		"#/entities/Settings": "table settings",
	}
	if !reflect.DeepEqual(module, want) {
		t.Errorf("extract go maps %v, want %v", module, want)
	}
	if len(database) != 3 {
		t.Errorf("extract database maps %v, want the three tables of the dump", database)
	}
	for entity, target := range database {
		if module[entity] != target {
			t.Errorf("%s: extract go maps %q and extract database %q", entity, module[entity], target)
		}
	}
}

// TestExtractedGoGeneratesSQL generates the SQL from the output of extract go
// alone. It stops for each table whose schema no namespace can hold, as for
// the output of extract database, and writes nothing. When a person has
// written the namespaces and has taken the schemas out of the mappings, each
// table has the name that the module declares (BUG-123).
func TestExtractedGoGeneratesSQL(t *testing.T) {
	runs := extractedModule(t)
	runs("extract", "go", "--implementation-out", "go.mappings.yaml", "--out", "spec", "module")
	implement(t, "go.mappings.yaml")
	tables := []string{"Sales.orders", "old__crm.contacts", "old__crm.visits"}
	var stdout, stderr bytes.Buffer
	if status := run([]string{"generate", "sql", "--unapproved", "spec"}, &stdout, &stderr); status != 1 {
		t.Errorf("generate sql: status %d, want 1\n%s%s", status, stdout.String(), stderr.String())
	}
	for _, table := range tables {
		if out := stdout.String() + stderr.String(); !strings.Contains(out, "its mapping names the table "+table) {
			t.Errorf("generate sql does not name the table %s\n%s", table, out)
		}
	}
	if _, err := os.Stat("migrations"); !os.IsNotExist(err) {
		t.Fatalf("generate sql wrote migrations, or their folder cannot be read: %v", err)
	}
	for name, namespace := range map[string]string{"sales-orders": "sales", "old-crm-contacts": "old_crm", "old-crm-visits": "old_crm"} {
		replaceIn(t, filepath.Join("spec", "design", "entities", name+".yaml"), "\n    type: object\n", "\n    type: object\n    namespace: "+namespace+"\n")
	}
	for _, table := range tables {
		_, name, _ := strings.Cut(table, ".")
		replaceIn(t, implementationFile, "target: table "+table+"\n", "target: table "+name+"\n")
	}
	runs("generate", "sql", "--unapproved", "spec")
	written, err := os.ReadFile("migrations/0001_expand.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"CREATE TABLE sales.orders (", "CREATE TABLE old_crm.contacts (", "CREATE TABLE old_crm.visits (",
		"CREATE TABLE stock_room.shelves (", "CREATE TABLE settings (",
	} {
		if !strings.Contains(string(written), want) {
			t.Errorf("the migration lacks %q\n%s", want, written)
		}
	}
}

// TestExtractWithoutMappingsNamesTheTable runs both readers without
// --implementation-out: the tree cannot hold the name of a table that
// generate sql would name otherwise, so one should question gives the name of
// each such table, at its entity. generate sql stops for that question alone.
// With --unapproved it writes a draft that names the question. A run that
// writes the mappings asks nothing (BUG-123).
func TestExtractWithoutMappingsNamesTheTable(t *testing.T) {
	for _, reader := range []struct {
		source, path  string
		asked, tables []string
	}{
		{"database", "service/catalogue.json",
			[]string{"SalesOrders to Sales.orders (not sales_orders)", "OldCrmContacts to old__crm.contacts (not old_crm_contacts)", "OldCrmVisits to old__crm.visits (not old_crm_visits)"},
			[]string{"sales_orders", "old_crm_contacts", "old_crm_visits"}},
		{"go", "module",
			[]string{"SalesOrders to Sales.orders (not sales_orders)", "OldCrmContacts to old__crm.contacts (not old_crm_contacts)", "OldCrmVisits to old__crm.visits (not old_crm_visits)", "StockRoomShelves to stock_room.shelves (not stock_room.stock_room_shelves)"},
			[]string{"sales_orders", "old_crm_contacts", "old_crm_visits", "stock_room.stock_room_shelves", "settings"}},
	} {
		t.Run(reader.source, func(t *testing.T) {
			runs := extractedModule(t)
			without := runs("extract", reader.source, "--out", "spec", reader.path)
			const file = "spec/design/questions.yaml"
			id, question := nameQuestion(t, file)
			for _, asked := range reader.asked {
				entity, _, _ := strings.Cut(asked, " ")
				if !strings.Contains(question.Question, asked) || !slices.Contains(question.Blocks, "#/entities/"+entity) {
					t.Errorf("%s does not ask at %s for the table %s\n%+v", id, entity, asked, question)
				}
			}
			if question.Priority != "should" || len(question.Blocks) != len(reader.asked) || len(question.Cites) != len(reader.asked) {
				t.Errorf("%s is not one should question that blocks and cites the %d tables\n%+v", id, len(reader.asked), question)
			}
			option := "run specarch extract " + reader.source + " with --implementation-out to write the mappings; should question " + id + "\n"
			if strings.Count(without, option) != 1 {
				t.Errorf("extract %s does not say once: %s\n%s", reader.source, option, without)
			}
			questions, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if why := "Without a mapping of the table, specarch generate sql writes the table with no schema until the entity has a namespace."; strings.Count(string(questions), why) != 2 {
				t.Errorf("extract %s does not say at each of the two schemas: %s\n%s", reader.source, why, questions)
			}

			// The other questions hold the SQL too, so only this one stays.
			keepQuestion(t, file, id)
			implement(t, "")
			var stdout, stderr bytes.Buffer
			status := run([]string{"generate", "sql", "spec"}, &stdout, &stderr)
			if want := "1 open question of spec blocks what sql reads (" + id + ")"; status != 1 || !strings.Contains(stderr.String(), want) {
				t.Errorf("generate sql: status %d, want 1 and %q\n%s%s", status, want, stdout.String(), stderr.String())
			}
			if _, err := os.Stat("migrations"); !os.IsNotExist(err) {
				t.Errorf("generate sql wrote migrations, or their folder cannot be read: %v", err)
			}
			runs("generate", "sql", "--unapproved", "spec")
			written, err := os.ReadFile("migrations/0001_expand.sql")
			if err != nil {
				t.Fatal(err)
			}
			wants := []string{"Draft: open question " + id + " blocks what sql reads"}
			for _, table := range reader.tables {
				wants = append(wants, "CREATE TABLE "+table+" (")
			}
			for _, want := range wants {
				if !strings.Contains(string(written), want) {
					t.Errorf("the draft lacks %q\n%s", want, written)
				}
			}

			with := runs("extract", reader.source, "--implementation-out", "with.mappings.yaml", "--out", "with", reader.path)
			if strings.Contains(with, "physical design") {
				t.Errorf("extract %s asks about the name of a table that its mappings hold\n%s", reader.source, with)
			}
		})
	}
}

// askedQuestion is what a test reads of a question in a tree.
type askedQuestion struct {
	Question, Priority string
	Blocks             []string
	Cites              []struct{ Clause string }
}

// nameQuestions is every question of a file that asks for the names of
// tables, by its id.
func nameQuestions(t *testing.T, file string) map[string]askedQuestion {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Questions map[string]askedQuestion }
	if err := yaml.Unmarshal(content, &doc); err != nil {
		t.Fatal(err)
	}
	maps.DeleteFunc(doc.Questions, func(_ string, q askedQuestion) bool {
		return !strings.HasPrefix(q.Question, "Does an implementation file map ")
	})
	return doc.Questions
}

// nameQuestion is the one question of a file that asks for the names of
// tables.
func nameQuestion(t *testing.T, file string) (string, askedQuestion) {
	t.Helper()
	found := nameQuestions(t, file)
	if len(found) != 1 {
		t.Fatalf("%s holds %d questions on the names of tables, want 1\n%+v", file, len(found), found)
	}
	for id, question := range found {
		return id, question
	}
	return "", askedQuestion{}
}

// keepQuestion takes every question but one out of a file.
func keepQuestion(t *testing.T, file, id string) {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Questions map[string]yaml.Node }
	if err := yaml.Unmarshal(content, &doc); err != nil {
		t.Fatal(err)
	}
	maps.DeleteFunc(doc.Questions, func(other string, _ yaml.Node) bool { return other != id })
	kept, err := yaml.Marshal(map[string]any{"questions": doc.Questions})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, kept, 0o644); err != nil {
		t.Fatal(err)
	}
}

// extractedModule is extractedCase for the catalogue of
// extract-database-schema-not-snake-case, with the dxlib module that declares
// its tables and two more beside it, in the folder module.
func extractedModule(t *testing.T) func(args ...string) string {
	t.Helper()
	source, err := filepath.Abs("../../spec/tests/extract-go-dxlib-schema-not-snake-case/testdata/service")
	if err != nil {
		t.Fatal(err)
	}
	runs := extractedCase(t, "extract-database-schema-not-snake-case")
	copyTree(t, source, "module")
	makeRepository(t, ".", &caseRepository{Folder: "module", Commits: [][]string{{"."}}})
	return runs
}

// mappedTargets is the target of each mapping in a fragment, none when the
// reader wrote no fragment.
func mappedTargets(t *testing.T, fragment string) map[string]string {
	t.Helper()
	content, err := os.ReadFile(fragment)
	if err != nil {
		t.Errorf("the fragment cannot be read: %v", err)
	}
	var doc struct {
		Mappings map[string]struct{ Target string }
	}
	if err := yaml.Unmarshal(content, &doc); err != nil {
		t.Fatal(err)
	}
	targets := map[string]string{}
	for at, m := range doc.Mappings {
		targets[at] = m.Target
	}
	return targets
}

// extractedCase copies the repository of a conformance case into a temporary
// folder, makes it the working folder, and returns a function that runs
// specarch there with the SQL generator and fails the test unless it exits 0.
func extractedCase(t *testing.T, name string) func(args ...string) string {
	t.Helper()
	built := newPlugins(t).build(t, "sql")
	work := t.TempDir()
	copyTree(t, "../../spec/tests/"+name+"/service", filepath.Join(work, "service"))
	makeRepository(t, work, &caseRepository{Folder: "service", Commits: [][]string{{"migrations"}, {"catalogue.json"}}})
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	t.Setenv("PATH", built+string(os.PathListSeparator)+filepath.Dir(git))
	return func(args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if status := run(args, &stdout, &stderr); status != 0 {
			t.Fatalf("specarch %s: status %d, want 0\n%s%s", strings.Join(args, " "), status, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
}

// implementationFile is the implementation file implement writes.
const implementationFile = "spec/implementation/go/database.go.specarch-implementation.yaml"

// implement puts the mappings that a reader wrote into the fragment into an
// implementation file as they are, and lists its stage in the root file, as
// any author does. No fragment, "", gives a file with no mapping.
func implement(t *testing.T, fragment string) {
	t.Helper()
	var mappings []byte
	if fragment != "" {
		var err error
		if mappings, err = os.ReadFile(fragment); err != nil {
			t.Fatal(err)
		}
	}
	const head = `specarchImplementation: "1.0.0"
info: { title: Database in Go, version: 0.1.0 }
implements: { file: ../../specarch.yaml, version: 0.1.0 }
stack: { language: { name: Go, version: "1.26" } }
targets:
  sql: { output: ../../../migrations, dialect: postgresql }
`
	if err := os.MkdirAll(filepath.Dir(implementationFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(implementationFile, append([]byte(head), mappings...), 0o644); err != nil {
		t.Fatal(err)
	}
	replaceIn(t, "spec/specarch.yaml", "design]\n", "design, implementation]\n")
}

// replaceIn replaces the one place in a file that holds the old text.
func replaceIn(t *testing.T, file, old, new string) {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(content), old); n != 1 {
		t.Fatalf("%s holds %q %d times, want 1\n%s", file, old, n, content)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(content), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}
