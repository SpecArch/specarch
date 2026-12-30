package gensql

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The cases generate-sql-keyword-names-<dialect> pin the statements of each
// dialect, and scripts/test-sql-names.sh runs them on the engines. The tests
// here pin what those cases do not show.

// quotedCheck is the column check in the quotes of each dialect.
var quotedCheck = map[string]string{"postgresql": `"check"`, "sqlserver": "[check]", "oracle": `"CHECK"`, "mariadb": "`check`"}

// checkRun is a run whose books have an enum of numbers in the column check. On
// PostgreSQL the rows of a member depend on it too.
func checkRun(t *testing.T, dialect, snapshot string, values ...string) Response {
	t.Helper()
	var existing []File
	if snapshot != "" {
		existing = []File{{Path: SnapshotName, Content: snapshot}, {Path: "0001_expand.sql", Content: "..."}}
	}
	r := request(t, dialect, existing...)
	r.Implementations[0].Settings = map[string]any{"destructive": true}
	bookProps(r.Specification["entities"].(map[string]any))["check"] = int32Enum(values...)
	roles := r.Specification["roles"].(map[string]any)
	for _, role := range roles {
		delete(role.(map[string]any), "rowPolicies")
	}
	if dialect == "postgresql" {
		roles["member"].(map[string]any)["rowPolicies"] = map[string]any{"Book": "check == 1"}
	}
	return Generate(r)
}

// TestDifferKeywordNames makes a later migration of a table whose snapshot is of
// a generator that wrote no quotes. The quotes alone are no change, so there is
// no migration. A change of the enum is a change of the values only.
func TestDifferKeywordNames(t *testing.T) {
	for dialect, col := range quotedCheck {
		snap := file(checkRun(t, dialect, "", "1", "2"), SnapshotName)
		if !strings.Contains(snap, col+" IN (1, 2)") {
			t.Errorf("%s: the snapshot does not record the check as the table has it, on %s:\n%s", dialect, col, snap)
		}
		older := strings.ReplaceAll(snap, col, "check")

		same := checkRun(t, dialect, older, "1", "2")
		if len(same.Diagnostics) != 0 || len(same.Files) != 1 || file(same, SnapshotName) != snap {
			t.Errorf("%s: want only the snapshot with quotes, got %v and %v", dialect, same.Files, same.Diagnostics)
		}

		more := checkRun(t, dialect, older, "1", "2", "3")
		sql := file(more, "0002_expand.sql")
		want := fmt.Sprintf("ALTER TABLE books ADD CONSTRAINT ck_books_check CHECK (%s IN (1, 2, 3));", col)
		if len(more.Diagnostics) != 0 || len(more.Files) != 2 || !strings.Contains(sql, want) || strings.Contains(sql, "POLICY") {
			t.Errorf("%s: want one expand file with %q, got %v and %v", dialect, want, more.Files, more.Diagnostics)
		}
	}
}

// TestKeywordRoles writes the role user in quotes, and a keyword that CREATE
// POLICY reads as the role of the session without them.
func TestKeywordRoles(t *testing.T) {
	for role, want := range map[string]string{"user": `TO "user" USING`, "current_user": "TO current_user USING", "SESSION_USER": "TO SESSION_USER USING"} {
		r := request(t, "postgresql")
		r.Implementations[0].Content["mappings"].(map[string]any)["#/roles/member"] = map[string]any{"target": "role " + role}
		if sql := migration(t, r); !strings.Contains(sql, want) {
			t.Errorf("the role %s: the migration has no %q", role, want)
		}
	}
}

// TestKeywordRefusedInQuotes reports a name that the engine refuses in quotes
// too, at the element that gives it.
func TestKeywordRefusedInQuotes(t *testing.T) {
	column := func(r *Request) {
		bookProps(r.Specification["entities"].(map[string]any))["rowid"] = map[string]any{"type": "string", "maxLength": json.Number("20")}
	}
	constraint := func(r *Request) {
		book(r.Specification["entities"].(map[string]any))["constraints"].(map[string]any)["primary"] = map[string]any{"kind": "unique", "fields": []any{"title"}}
		bookProps(r.Specification["entities"].(map[string]any))["title"].(map[string]any)["maxLength"] = json.Number("200")
	}
	index := func(r *Request) {
		m := r.Implementations[0].Content["mappings"].(map[string]any)["#/entities/Loan"].(map[string]any)
		m["indexes"] = []any{map[string]any{"fields": []any{"memberId"}, "name": "primary"}}
	}
	namespace := func(r *Request) {
		for _, e := range r.Specification["entities"].(map[string]any) {
			e.(map[string]any)["namespace"] = "public"
		}
	}
	role := func(r *Request) {
		r.Implementations[0].Content["mappings"].(map[string]any)["#/roles/member"] = map[string]any{"target": "role none"}
	}
	for _, c := range []struct {
		what, dialect, path, message string
		edit                         func(*Request)
	}{
		{"column", "oracle", "/entities/Book/properties/rowid", "oracle refuses the name rowid for a column, also in quotes; give it another name", column},
		{"column", "postgresql", "", "", column},
		{"constraint", "mariadb", "/entities/Book/constraints/primary", "mariadb refuses the name primary for a unique constraint, also in quotes; give it another name", constraint},
		{"constraint", "postgresql", "", "", constraint},
		{"index", "mariadb", "/entities/Loan", "mariadb refuses the name primary for an index, also in quotes; give it another name", index},
		{"index", "sqlserver", "", "", index},
		{"namespace", "sqlserver", "/entities/Book/namespace", "sqlserver refuses the name public for a namespace, also in quotes; give it another name", namespace},
		{"namespace", "postgresql", "", "", namespace},
		{"role", "postgresql", "/roles/member", "postgresql refuses the name none for a database role, also in quotes; give it another name", role},
	} {
		r := request(t, c.dialect)
		c.edit(r)
		errs := errorsOf(Generate(r))
		found := slices.ContainsFunc(errs, func(d Diagnostic) bool { return d.Path == c.path && d.Message == c.message })
		// Each entity in a refused namespace has the error.
		if c.path == "" && len(errs) != 0 || c.path != "" && (!found || len(errs) != 1 && c.what != "namespace") {
			t.Errorf("%s, %s: want %q at %q, got %v", c.dialect, c.what, c.message, c.path, errs)
		}
	}
}

// TestKeywordNameLength counts the name of an index without the quotes and the
// namespace that the statement of Oracle gives it.
func TestKeywordNameLength(t *testing.T) {
	for length, want := range map[int]int{128: 0, 129: 1} {
		r := request(t, "oracle")
		entities := r.Specification["entities"].(map[string]any)
		for _, e := range entities {
			e.(map[string]any)["namespace"] = "user"
		}
		m := r.Implementations[0].Content["mappings"].(map[string]any)["#/entities/Loan"].(map[string]any)
		name := strings.Repeat("n", length)
		m["indexes"] = []any{map[string]any{"fields": []any{"memberId"}, "name": name}}
		if errs := errorsOf(Generate(r)); len(errs) != want || want == 1 && !strings.Contains(errs[0].Message, fmt.Sprintf("%s is %d bytes long", name, length)) {
			t.Errorf("a name of %d bytes: want %d errors, got %v", length, want, errs)
		}
	}
}
