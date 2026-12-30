package gensql

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/validate"
)

// request builds the request specarch would send for the library lending
// example, with its sql target set to a dialect.
func request(t *testing.T, dialect string, existing ...File) *Request {
	t.Helper()
	s := spec.Load("../../examples/library-lending/spec")
	if len(s.Problems) > 0 {
		t.Fatalf("the example does not load: %v", s.Problems)
	}
	impl := s.Implementations[0]
	root := source.Parse(impl.Data).Root
	var idioms []map[string]any
	for _, u := range validate.IdiomUses(impl.Path, root, s) {
		i := map[string]any{"name": u.Name, "version": u.Version, "as": u.As}
		if u.As == "shipped" {
			i["content"] = source.ValueOf(validate.ShippedIdioms()[u.Name].Root)
		}
		idioms = append(idioms, i)
	}
	content := source.ValueOf(root).(map[string]any)
	content["targets"].(map[string]any)["sql"].(map[string]any)["dialect"] = dialect
	data, err := json.Marshal(map[string]any{"specarch": "1.0.0", "target": "sql", "root": filepath.ToSlash(s.RootFile),
		"specification": metamodel.Normalized(s.Value), "output": "../../examples/library-lending/migrations",
		"implementations": []any{map[string]any{"file": impl.Path, "content": content, "idioms": idioms}},
		"existing":        existing})
	if err != nil {
		t.Fatal(err)
	}
	r, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func migration(t *testing.T, r *Request) string {
	t.Helper()
	resp := Generate(r)
	for _, d := range resp.Diagnostics {
		if d.Severity == "error" {
			t.Fatalf("diagnostics: %v", resp.Diagnostics)
		}
	}
	for _, f := range resp.Files {
		if f.Path == "0001_expand.sql" {
			return f.Content
		}
	}
	t.Fatalf("no 0001_expand.sql among %d files", len(resp.Files))
	return ""
}

// TestDialects renders the example on each dialect and checks what each
// must say: the column types the type-rendering idiom gives it, the enum
// and boolean checks, the defaults, the encrypted email and its hash, and
// the foreign keys' ON DELETE.
func TestDialects(t *testing.T) {
	want := map[string][]string{
		"postgresql": {
			"full_name VARCHAR(200) NOT NULL", "late_fee NUMERIC(10,2) NOT NULL", "loaned_at TIMESTAMP WITH TIME ZONE NOT NULL",
			"email BYTEA NOT NULL", "email_hash CHAR(64) NOT NULL", "CONSTRAINT member_email_unique UNIQUE (email_hash)",
			"status VARCHAR(8) NOT NULL", "CHECK (status IN ('open', 'overdue', 'returned', 'lost'))",
			"is_deleted BOOLEAN DEFAULT false NOT NULL", "returned_at TIMESTAMP WITH TIME ZONE,",
			"CHECK (((lent_on IS NULL) OR (lent_on <= CAST(loaned_at AS DATE))))", "REFERENCES members (id) ON DELETE RESTRICT",
		},
		"sqlserver": {
			"full_name NVARCHAR(400) NOT NULL", "late_fee DECIMAL(10,2) NOT NULL", "loaned_at DATETIMEOFFSET NOT NULL",
			"email VARBINARY(MAX) NOT NULL", "id UNIQUEIDENTIFIER NOT NULL", "is_deleted BIT DEFAULT 0 NOT NULL",
			"REFERENCES members (id) ON DELETE NO ACTION",
		},
		"oracle": {
			"full_name VARCHAR2(200 CHAR) NOT NULL", "late_fee NUMBER(10,2) NOT NULL", "email BLOB NOT NULL",
			"id VARCHAR2(36 CHAR) NOT NULL", "is_deleted NUMBER(1) DEFAULT 0 NOT NULL", "CHECK (is_deleted IN (0, 1))",
			"CHECK (((lent_on IS NULL) OR (lent_on <= TRUNC(loaned_at))))", "REFERENCES members (id);",
		},
		"mariadb": {
			"full_name VARCHAR(200) NOT NULL", "late_fee DECIMAL(10,2) NOT NULL", "loaned_at VARCHAR(35) NOT NULL",
			"email LONGBLOB NOT NULL", "id CHAR(36) NOT NULL", "is_deleted BOOLEAN DEFAULT false NOT NULL",
		},
	}
	for dialect, lines := range want {
		sql := migration(t, request(t, dialect))
		for _, l := range lines {
			if !strings.Contains(sql, l) {
				t.Errorf("%s: the migration has no %q", dialect, l)
			}
		}
		if dialect == "oracle" && strings.Contains(sql, " VARCHAR(") {
			t.Errorf("oracle: the migration has a VARCHAR; Oracle text is VARCHAR2")
		}
	}
}

// TestOracleWideText renders text wider than VARCHAR2 always holds as a
// CLOB, and refuses it as a key.
func TestOracleWideText(t *testing.T) {
	r := request(t, "oracle")
	book := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)
	book["properties"].(map[string]any)["summary"] = map[string]any{"type": "string", "maxLength": json.Number("4000")}
	if sql := migration(t, r); !strings.Contains(sql, "summary CLOB,") {
		t.Errorf("text of 4000 characters is not a CLOB on Oracle:\n%s", sql)
	}
	book["constraints"].(map[string]any)["book_summary_unique"] = map[string]any{"kind": "unique", "fields": []any{"summary"}}
	resp := Generate(r)
	if errs := errorsOf(resp); len(errs) != 1 || !strings.Contains(errs[0].Message, "maxLength of at most 255") {
		t.Errorf("want one diagnostic about the key's width, got %v", resp.Diagnostics)
	}
}

// errorsOf is the errors among a response's diagnostics: what stops the
// migration, apart from the warnings a dialect writes around.
func errorsOf(resp Response) []Diagnostic {
	var out []Diagnostic
	for _, d := range resp.Diagnostics {
		if d.Severity == "error" {
			out = append(out, d)
		}
	}
	return out
}

// TestRows writes the library's member rule as a row security policy on
// PostgreSQL, with the caller's property read as the implementation file
// maps it, gives every other role a policy holding for every row, leaves
// the owner unbound, and on the other dialects writes nothing for it,
// warns at the rule and comments at the table.
func TestRows(t *testing.T) {
	sql := migration(t, request(t, "postgresql"))
	for _, want := range []string{
		"ALTER TABLE loans ENABLE ROW LEVEL SECURITY;",
		"CREATE POLICY rls_loans_member ON loans FOR ALL TO member USING ((member_id = CAST(NULLIF(current_setting('library.member_id', true), '') AS UUID))) WITH CHECK ((member_id = CAST(NULLIF(current_setting('library.member_id', true), '') AS UUID)));",
		"CREATE POLICY rls_loans_librarian ON loans FOR ALL TO librarian USING (true) WITH CHECK (true);",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("postgresql: the migration has no %q", want)
		}
	}
	if strings.Contains(sql, "FORCE ROW LEVEL SECURITY") {
		t.Errorf("postgresql: row security is forced, which binds the table's owner:\n%s", sql)
	}
	for _, dialect := range []string{"sqlserver", "oracle", "mariadb"} {
		r := request(t, dialect)
		resp := Generate(r)
		if errs := errorsOf(resp); len(errs) > 0 {
			t.Fatalf("%s: %v", dialect, errs)
		}
		warned := false
		for _, d := range resp.Diagnostics {
			if d.Severity == "warning" && d.Path == "/roles/member/rowPolicies/Loan" && strings.Contains(d.Message, "has no row security policy") {
				warned = true
			}
		}
		if !warned {
			t.Errorf("%s: no warning at the rule, got %v", dialect, resp.Diagnostics)
		}
		sql := file(resp, "0001_expand.sql")
		if strings.Contains(sql, "POLICY") || !strings.Contains(sql, "-- The rows rule of member on Loan, memberId == caller.memberId, is not written") {
			t.Errorf("%s: want a comment and no policy:\n%s", dialect, sql)
		}
	}
}

// TestSnapshot answers only the snapshot when nothing changed.
func TestSnapshot(t *testing.T) {
	snap := firstSnapshot(t, "postgresql")
	again := Generate(request(t, "postgresql", snap, File{Path: "0001_expand.sql", Content: "..."}))
	if len(again.Diagnostics) > 0 || len(again.Files) != 1 || again.Files[0].Path != SnapshotName || again.Files[0].Content != snap.Content {
		t.Errorf("an unchanged schema should answer only its snapshot, got %v and %v", again.Files, again.Diagnostics)
	}
}

func firstSnapshot(t *testing.T, dialect string) File {
	t.Helper()
	for _, f := range Generate(request(t, dialect)).Files {
		if f.Path == SnapshotName {
			return f
		}
	}
	t.Fatal("the first run wrote no snapshot")
	return File{}
}

// changed runs the differ on the example after a change, on a dialect.
func changed(t *testing.T, dialect string, destructive bool, change func(entities map[string]any)) Response {
	t.Helper()
	snap := firstSnapshot(t, dialect)
	r := request(t, dialect, snap, File{Path: "0001_expand.sql", Content: "..."})
	if destructive {
		r.Implementations[0].Settings = map[string]any{"destructive": true}
	}
	change(r.Specification["entities"].(map[string]any))
	return Generate(r)
}

func file(resp Response, path string) string {
	for _, f := range resp.Files {
		if f.Path == path {
			return f.Content
		}
	}
	return ""
}

func book(e map[string]any) map[string]any { return e["Book"].(map[string]any) }
func bookProps(e map[string]any) map[string]any {
	return book(e)["properties"].(map[string]any)
}

// TestDiffer checks the migration of each kind of change.
func TestDiffer(t *testing.T) {
	resp := changed(t, "postgresql", false, func(e map[string]any) {
		bookProps(e)["edition"] = map[string]any{"type": "string", "maxLength": json.Number("40")}
		bookProps(e)["title"].(map[string]any)["maxLength"] = json.Number("800")
	})
	exp := file(resp, "0002_expand.sql")
	for _, want := range []string{"ALTER TABLE books ADD COLUMN edition VARCHAR(40);", "ALTER TABLE books ALTER COLUMN title TYPE VARCHAR(800);"} {
		if !strings.Contains(exp, want) {
			t.Errorf("0002_expand.sql has no %q:\n%s%v", want, exp, resp.Diagnostics)
		}
	}
	if file(resp, SnapshotName) == "" {
		t.Error("the snapshot is not written again")
	}

	resp = changed(t, "postgresql", false, func(e map[string]any) {
		bookProps(e)["edition"] = map[string]any{"type": "string", "maxLength": json.Number("40")}
		book(e)["required"] = append(book(e)["required"].([]any), "edition")
	})
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "new required column") {
		t.Errorf("a new required column without a default should be refused, got %v", resp.Diagnostics)
	}

	drop := func(e map[string]any) {
		delete(bookProps(e), "author")
		var req []any
		for _, r := range book(e)["required"].([]any) {
			if r != "author" {
				req = append(req, r)
			}
		}
		book(e)["required"] = req
	}
	resp = changed(t, "postgresql", false, drop)
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "drop the column author of books") {
		t.Errorf("a dropped column should need destructive: true, got %v", resp.Diagnostics)
	}
	resp = changed(t, "postgresql", true, drop)
	if c := file(resp, "0002_contract.sql"); !strings.Contains(c, "ALTER TABLE books DROP COLUMN author;") {
		t.Errorf("0002_contract.sql has no DROP COLUMN: %q %v", c, resp.Diagnostics)
	}

	resp = changed(t, "postgresql", false, func(e map[string]any) {
		bookProps(e)["title"].(map[string]any)["maxLength"] = json.Number("100")
	})
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "narrow title of books") {
		t.Errorf("a narrower column should need destructive: true, got %v", resp.Diagnostics)
	}

	// MariaDB writes the type again to make a column nullable: the expand
	// file keeps the width that the column has.
	resp = changed(t, "mariadb", true, func(e map[string]any) {
		bookProps(e)["title"].(map[string]any)["maxLength"] = json.Number("100")
		book(e)["required"] = slices.DeleteFunc(book(e)["required"].([]any), func(f any) bool { return f == "title" })
	})
	if e, c := file(resp, "0002_expand.sql"), file(resp, "0003_contract.sql"); !strings.Contains(e, "MODIFY title VARCHAR(500) NULL;") || strings.Contains(e, "VARCHAR(100)") || !strings.Contains(c, "MODIFY title VARCHAR(100) NULL;") {
		t.Errorf("a column made nullable gets narrower in the contract file only:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}

	resp = changed(t, "postgresql", false, func(e map[string]any) {
		bookProps(e)["copiesOwned"] = map[string]any{"type": "string", "maxLength": json.Number("10")}
	})
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "the type of copiesOwned changed") {
		t.Errorf("a changed type should be refused, got %v", resp.Diagnostics)
	}

	resp = changed(t, "postgresql", false, func(e map[string]any) {
		e["Shelf"] = map[string]any{"type": "object", "properties": map[string]any{
			"id": map[string]any{"type": "string", "format": "uuid"}, "bookId": map[string]any{"type": "string", "format": "uuid"}},
			"required": []any{"id", "bookId"}, "primaryKey": []any{"id"},
			"relations": map[string]any{"book": map[string]any{"target": "Book", "kind": "many-to-one", "via": "bookId"}}}
	})
	exp = file(resp, "0002_expand.sql")
	for _, want := range []string{"CREATE TABLE shelf (", "ALTER TABLE shelf ADD CONSTRAINT fk_shelf_book_id FOREIGN KEY (book_id) REFERENCES books (id) ON DELETE RESTRICT;"} {
		if !strings.Contains(exp, want) {
			t.Errorf("0002_expand.sql has no %q:\n%s%v", want, exp, resp.Diagnostics)
		}
	}

	resp = changed(t, "oracle", false, func(e map[string]any) {
		bookProps(e)["edition"] = map[string]any{"type": "string", "maxLength": json.Number("40")}
	})
	if exp := file(resp, "0002_expand.sql"); !strings.Contains(exp, "ALTER TABLE books ADD (edition VARCHAR2(40 CHAR));") {
		t.Errorf("Oracle adds a column in parentheses: %q %v", exp, resp.Diagnostics)
	}
}

// TestDifferEnum widens an enum's check for a new value, and needs
// destructive: true to take one away.
func TestDifferEnum(t *testing.T) {
	snap := firstSnapshot(t, "postgresql")
	first := File{Path: "0001_expand.sql", Content: "..."}
	r := request(t, "postgresql", snap, first)
	status := r.Specification["enums"].(map[string]any)["LoanStatus"].(map[string]any)
	status["enum"] = append(status["enum"].([]any), "damaged")
	resp := Generate(r)
	exp := file(resp, "0002_expand.sql")
	for _, want := range []string{"ALTER TABLE loans DROP CONSTRAINT ck_loans_status;", "ALTER TABLE loans ADD CONSTRAINT ck_loans_status CHECK (status IN ('open', 'overdue', 'returned', 'lost', 'damaged'));"} {
		if !strings.Contains(exp, want) {
			t.Errorf("0002_expand.sql has no %q:\n%s%v", want, exp, resp.Diagnostics)
		}
	}
	r = request(t, "postgresql", snap, first)
	status = r.Specification["enums"].(map[string]any)["LoanStatus"].(map[string]any)
	status["enum"] = []any{"open", "returned", "lost", "overdue"}[:3]
	resp = Generate(r)
	if len(resp.Diagnostics) == 0 || !strings.Contains(resp.Diagnostics[0].Message, "fewer values in status of loans") {
		t.Errorf("a removed enum value should need destructive: true, got %v", resp.Diagnostics)
	}
}

// TestDifferEnumNarrower keeps the column as wide as it was in the expand file
// when an enum loses its longest value, and narrows it in the contract file.
// The two enums are one under enums, by $ref, and one of the field itself.
func TestDifferEnumNarrower(t *testing.T) {
	type field struct {
		values   []any
		required bool
		most     string // its maxLength, which the row of an enum does not write
	}
	apply := func(r *Request, status []any, state field) {
		r.Specification["enums"].(map[string]any)["LoanStatus"].(map[string]any)["enum"] = status
		b := book(r.Specification["entities"].(map[string]any))
		b["properties"].(map[string]any)["shelfState"] = map[string]any{"type": "string", "maxLength": json.Number(state.most), "enum": state.values}
		if state.required {
			b["required"] = append(b["required"].([]any), "shelfState")
		}
	}
	longStatus, shortStatus := []any{"open", "overdue", "returned", "lost"}, []any{"open", "overdue", "lost"}
	long, short := []any{"free", "reserved"}, []any{"free"}
	// next is the run after a first migration with the longer enums.
	next := func(dialect string, destructive bool, edit func(*Request), status []any, was, is field) Response {
		first := request(t, dialect)
		edit(first)
		apply(first, longStatus, was)
		snap := File{Path: SnapshotName, Content: file(Generate(first), SnapshotName)}
		r := request(t, dialect, snap, File{Path: "0001_expand.sql", Content: "..."})
		if destructive {
			r.Implementations[0].Settings = map[string]any{"destructive": true}
		}
		edit(r)
		apply(r, status, is)
		return Generate(r)
	}
	asShipped := func(*Request) {}
	written := func(resp Response) (expand, contract string) {
		for _, f := range resp.Files {
			switch {
			case strings.HasSuffix(f.Path, "_expand.sql"):
				expand += f.Content
			case strings.HasSuffix(f.Path, "_contract.sql"):
				contract += f.Content
			}
		}
		return expand, contract
	}

	for _, c := range []struct{ dialect, status, state, wider string }{
		{"postgresql", "ALTER COLUMN status TYPE VARCHAR(7);", "ALTER COLUMN shelf_state TYPE VARCHAR(4);", "ALTER COLUMN shelf_state TYPE VARCHAR(11);"},
		{"sqlserver", "ALTER COLUMN status NVARCHAR(7) NOT NULL;", "ALTER COLUMN shelf_state NVARCHAR(4) NULL;", "ALTER COLUMN shelf_state NVARCHAR(11) NULL;"},
		{"oracle", "MODIFY (status VARCHAR2(7 CHAR));", "MODIFY (shelf_state VARCHAR2(4 CHAR));", "MODIFY (shelf_state VARCHAR2(11 CHAR));"},
		{"mariadb", "MODIFY status VARCHAR(7) NOT NULL;", "MODIFY shelf_state VARCHAR(4) NULL;", "MODIFY shelf_state VARCHAR(11) NULL;"},
	} {
		narrows := func(what string, resp Response) {
			t.Helper()
			e, k := written(resp)
			for _, want := range []string{c.status, c.state} {
				if strings.Contains(e, want) || !strings.Contains(k, want) {
					t.Errorf("%s, %s: %q belongs in the contract file only:\nexpand %s\ncontract %s\n%v", c.dialect, what, want, e, k, resp.Diagnostics)
				}
			}
		}
		narrows("a lost value", next(c.dialect, true, asShipped, shortStatus, field{long, false, "20"}, field{short, false, "20"}))

		// Without the setting nothing is written, and the person hears of
		// the narrower columns.
		resp := next(c.dialect, false, asShipped, shortStatus, field{long, false, "20"}, field{short, false, "20"})
		said := fmt.Sprint(errorsOf(resp))
		if e, k := written(resp); e+k != "" || !strings.Contains(said, "narrow status of loans to ") || !strings.Contains(said, "narrow shelf_state of books to ") {
			t.Errorf("%s: a narrower enum column needs destructive: true: %s\n%s%s", c.dialect, said, e, k)
		}

		// An override whose enum row has no check: the width is all that
		// changes, so nothing else marks the step.
		noCheck := func(r *Request) { overrideEnumCheckOf(t, r, c.dialect, "") }
		narrows("no check", next(c.dialect, true, noCheck, shortStatus, field{long, false, "20"}, field{short, false, "20"}))

		// A field that becomes nullable in the same run keeps its width in
		// the expand file, where the engine writes the type again.
		resp = next(c.dialect, true, asShipped, shortStatus, field{long, true, "20"}, field{short, false, "20"})
		narrows("made nullable", resp)
		e, _ := written(resp)
		keeps := map[string]string{"sqlserver": "ALTER COLUMN shelf_state NVARCHAR(8) NULL;", "mariadb": "MODIFY shelf_state VARCHAR(8) NULL;",
			"postgresql": "ALTER COLUMN shelf_state DROP NOT NULL;", "oracle": "MODIFY (shelf_state NULL);"}[c.dialect]
		if !strings.Contains(e, keeps) {
			t.Errorf("%s: the expand file has no %q:\n%s", c.dialect, keeps, e)
		}

		// A longest value that goes for a longer one makes the column wider,
		// also when the maxLength goes down.
		resp = next(c.dialect, true, asShipped, longStatus, field{long, false, "20"}, field{[]any{"free", "written off"}, false, "12"})
		if e, k := written(resp); !strings.Contains(e, c.wider) || strings.Contains(k, c.wider) {
			t.Errorf("%s: a wider enum column belongs in the expand file:\nexpand %s\ncontract %s\n%v", c.dialect, e, k, resp.Diagnostics)
		}
	}
}

// enumRequest is a run on mariadb after the migration that wrote a snapshot.
// A check other than "" is the enum row's, in an override of the project.
func enumRequest(t *testing.T, snap File, check string) *Request {
	t.Helper()
	r := request(t, "mariadb", snap, File{Path: "0001_expand.sql", Content: "..."})
	r.Implementations[0].Settings = map[string]any{"destructive": true}
	if check != "" {
		overrideEnumCheck(t, r, check)
	}
	return r
}

func overrideEnumCheck(t *testing.T, r *Request, check string) {
	t.Helper()
	overrideEnumCheckOf(t, r, "mariadb", check)
}

func overrideEnumCheckOf(t *testing.T, r *Request, dialect, check string) {
	t.Helper()
	overrideRows(t, r, dialect, func(row map[string]any) {
		if row["enum"] == true {
			row["check"] = check
		}
	})
}

// overrideRows gives the project its own type rows: those of the idiom for
// the dialect, each as edit leaves it.
func overrideRows(t *testing.T, r *Request, dialect string, edit func(row map[string]any)) {
	t.Helper()
	for i, idiom := range r.Implementations[0].Idioms {
		if idiom.Name != "type-rendering" {
			continue
		}
		data, err := json.Marshal(obj0(obj0(obj0(idiom.Content["parts"])["types"])["stack"])[dialect])
		if err != nil {
			t.Fatal(err)
		}
		var rows map[string]any
		if err := json.Unmarshal(data, &rows); err != nil {
			t.Fatal(err)
		}
		for _, row := range list(rows["rows"]) {
			edit(obj0(row))
		}
		r.Implementations[0].Idioms[i].Override = map[string]any{
			"overrides": map[string]any{"parts": []any{"types"}},
			"parts":     map[string]any{"types": map[string]any{"stack": map[string]any{dialect: rows}}},
		}
		return
	}
	t.Fatal("the example uses no type-rendering")
}

// olderSnapshot is a mariadb snapshot as type-rendering 1.4.1 wrote it, with
// no record of the check of an enum.
func olderSnapshot(t *testing.T) File {
	t.Helper()
	return older(firstSnapshot(t, "mariadb"))
}

// older takes the record of the check out of a snapshot and dates it 1.4.1.
func older(snap File) File {
	var lines []string
	for _, l := range strings.Split(snap.Content, "\n") {
		switch {
		case strings.HasPrefix(l, "enumCheck:"):
			continue
		case strings.HasPrefix(l, "typeRendering:"):
			l = "typeRendering: 1.4.1"
		}
		lines = append(lines, l)
	}
	snap.Content = strings.Join(lines, "\n")
	return snap
}

func loanStatuses(r *Request, values ...any) {
	r.Specification["enums"].(map[string]any)["LoanStatus"].(map[string]any)["enum"] = values
}

const (
	plainLoanCheck  = "ADD CONSTRAINT ck_loans_status CHECK (status IN ("
	exactLoanCheck  = "ADD CONSTRAINT ck_loans_status CHECK (CONVERT(status USING utf8mb4) COLLATE utf8mb4_nopad_bin IN ("
	dropLoanCheck   = "ALTER TABLE loans DROP CONSTRAINT ck_loans_status;"
	binaryEnumCheck = "BINARY {column} IN ({values})"
)

// TestDifferEnumCheck takes a table of an older generator to the exact check,
// with the values it has and with a value more or less.
func TestDifferEnumCheck(t *testing.T) {
	old := olderSnapshot(t)

	resp := Generate(enumRequest(t, old, ""))
	if e, c := file(resp, "0002_expand.sql"), file(resp, "0002_contract.sql"); strings.Contains(e, "ck_loans_status") || !strings.Contains(c, dropLoanCheck) || !strings.Contains(c, exactLoanCheck) {
		t.Errorf("the old check holds until the contract file:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}

	r := enumRequest(t, old, "")
	loanStatuses(r, "open", "overdue", "returned", "lost", "damaged")
	resp = Generate(r)
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, dropLoanCheck) || !strings.Contains(e, plainLoanCheck+"'open', 'overdue', 'returned', 'lost', 'damaged'));") {
		t.Errorf("a new value needs a check in the expand file: %s %v", e, resp.Diagnostics)
	}
	if c := file(resp, "0003_contract.sql"); !strings.Contains(c, dropLoanCheck) || !strings.Contains(c, exactLoanCheck) {
		t.Errorf("the contract file has no exact check: %q", c)
	}

	r = enumRequest(t, old, "")
	loanStatuses(r, "open", "overdue", "returned")
	resp = Generate(r)
	if e, c := file(resp, "0002_expand.sql"), file(resp, "0002_contract.sql"); strings.Contains(e, "ck_loans_status") || !strings.Contains(c, dropLoanCheck) || !strings.Contains(c, exactLoanCheck+"'open', 'overdue', 'returned'));") {
		t.Errorf("a removed value waits for the contract file:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}
}

// TestDifferEnumCheckOverride keeps track of the check that a table has
// through an override of the enum row.
func TestDifferEnumCheckOverride(t *testing.T) {
	old := olderSnapshot(t)

	// An override that keeps the plain IN gets no step, and the snapshot
	// records it. Without the override, the next run writes the step.
	resp := Generate(enumRequest(t, old, plainEnumCheck))
	if file(resp, "0002_expand.sql")+file(resp, "0002_contract.sql") != "" {
		t.Errorf("a plain override gets no migration: %v", resp.Files)
	}
	kept := File{Path: SnapshotName, Content: file(resp, SnapshotName)}
	if !strings.Contains(kept.Content, "enumCheck: "+plainEnumCheck) && !strings.Contains(kept.Content, "enumCheck: '"+plainEnumCheck+"'") {
		t.Fatalf("the snapshot does not record the plain check:\n%s", kept.Content)
	}
	resp = Generate(enumRequest(t, kept, ""))
	if c := file(resp, "0002_contract.sql"); !strings.Contains(c, dropLoanCheck) || !strings.Contains(c, exactLoanCheck) {
		t.Errorf("the override taken away writes no exact check: %s %v", c, resp.Diagnostics)
	}

	// A snapshot with the exact check gets nothing more.
	resp = Generate(enumRequest(t, firstSnapshot(t, "mariadb"), ""))
	if file(resp, "0002_expand.sql")+file(resp, "0002_contract.sql") != "" {
		t.Errorf("a second run writes no migration: %v %v", resp.Files, resp.Diagnostics)
	}

	// An override that may have compared exactly already needs no
	// destructive step, and the person hears of it.
	r := enumRequest(t, old, binaryEnumCheck)
	r.Implementations[0].Settings = nil
	resp = Generate(r)
	if file(resp, "0002_expand.sql")+file(resp, "0002_contract.sql") != "" {
		t.Errorf("an exact override gets no migration: %v %v", resp.Files, resp.Diagnostics)
	}
	warned := false
	for _, d := range resp.Diagnostics {
		if d.Severity == "error" {
			t.Errorf("an exact override needs no destructive: true: %s", d.Message)
		}
		warned = warned || strings.Contains(d.Message, "does not record the check of status")
	}
	if !warned {
		t.Errorf("no warning of the unrecorded check: %v", resp.Diagnostics)
	}
}

// TestDifferEnumCheckWithNone writes no DROP where the table has no check of
// the column: a string that becomes an enum, and an override whose enum row
// has no check.
func TestDifferEnumCheckWithNone(t *testing.T) {
	resp := Generate(enumRequest(t, olderSnapshot(t), ""))
	exact := File{Path: SnapshotName, Content: file(resp, SnapshotName)}
	title := func(r *Request, enum bool) {
		p := map[string]any{"type": "string", "maxLength": json.Number("8")}
		if enum {
			p["enum"] = []any{"open", "returned"}
		}
		bookProps(r.Specification["entities"].(map[string]any))["shelfState"] = p
	}
	r := enumRequest(t, exact, "")
	title(r, false)
	plain := File{Path: SnapshotName, Content: file(Generate(r), SnapshotName)}
	r = enumRequest(t, plain, "")
	title(r, true)
	resp = Generate(r)
	all := file(resp, "0002_expand.sql") + file(resp, "0002_contract.sql")
	if strings.Contains(all, "DROP CONSTRAINT ck_books_shelf_state") || !strings.Contains(all, "ADD CONSTRAINT ck_books_shelf_state CHECK (") {
		t.Errorf("a string that becomes an enum gets a check and no drop: %q %v", all, resp.Diagnostics)
	}

	// The override's enum row has no check, on a table made with it.
	none := File{Path: SnapshotName, Content: strings.Replace(olderSnapshot(t).Content, "enums:", "enumCheck: \"\"\nenums:", 1)}
	r = enumRequest(t, none, "")
	loanStatuses(r, "open", "overdue", "returned", "lost", "damaged")
	resp = Generate(r)
	e, c := file(resp, "0002_expand.sql"), file(resp, "0002_contract.sql")
	if strings.Contains(e+c, "DROP CONSTRAINT ck_loans_status") || strings.Contains(e, "ck_loans_status") || !strings.Contains(c, exactLoanCheck) {
		t.Errorf("a recorded empty check gets only the new one, in the contract file:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}

	// An enum that becomes a string of the same width, on a table made with
	// no check.
	r = enumRequest(t, plain, "")
	title(r, true)
	bare := strings.Replace(file(Generate(r), SnapshotName), "enumCheck: ", "enumCheck: \"\" #", 1)
	r = enumRequest(t, File{Path: SnapshotName, Content: bare}, "")
	title(r, false)
	resp = Generate(r)
	all = file(resp, "0002_expand.sql") + file(resp, "0002_contract.sql")
	if strings.Contains(all, "ck_books_shelf_state") {
		t.Errorf("an enum without a check becomes a string with no drop: %q %v", all, resp.Diagnostics)
	}
}

// TestDifferEnumCheckOtherRows takes the recorded check of the string enum
// row for a field of that row only. An integer enum and a string enum with a
// format of its own have a check that valueChecks records, so a snapshot
// without enumCheck changes nothing of them.
func TestDifferEnumCheckOtherRows(t *testing.T) {
	fields := map[string]map[string]any{
		"integer":  {"type": "integer", "format": "int32", "enum": []any{json.Number("1"), json.Number("2")}},
		"date":     {"type": "string", "format": "date", "enum": []any{"2026-01-01", "2026-12-31"}},
		"dateNull": {"type": []any{"string", "null"}, "format": "date", "enum": []any{"2026-01-01"}},
	}
	for _, dialect := range []string{"mariadb", "sqlserver"} {
		for name, field := range fields {
			with := func(snaps []File, note bool) *Request {
				r := request(t, dialect, append(snaps, File{Path: "0001_expand.sql", Content: "..."})...)
				r.Implementations[0].Settings = map[string]any{"destructive": true}
				props := bookProps(r.Specification["entities"].(map[string]any))
				props["shelfLevel"] = field
				if note {
					props["shelfNote"] = map[string]any{"type": "string", "maxLength": json.Number("20")}
				}
				return r
			}
			first := request(t, dialect)
			bookProps(first.Specification["entities"].(map[string]any))["shelfLevel"] = field
			recorded := File{Path: SnapshotName, Content: file(Generate(first), SnapshotName)}
			for kind, snap := range map[string]File{"recorded": recorded, "unrecorded": older(recorded)} {
				resp := Generate(with([]File{snap}, true))
				e, c := file(resp, "0002_expand.sql"), file(resp, "0002_contract.sql")
				if !strings.Contains(e, "shelf_note") || strings.Contains(e+c, "ck_books_shelf_level") {
					t.Errorf("%s %s %s: no check of shelf_level to drop:\nexpand %s\ncontract %s\n%v", dialect, name, kind, e, c, resp.Diagnostics)
				}
				if c = file(resp, "0003_contract.sql"); kind == "unrecorded" && !strings.Contains(c, "DROP CONSTRAINT ck_loans_status") {
					t.Errorf("%s %s: the string enum keeps its contract step: %q", dialect, name, c)
				}
			}
		}
	}
}

// TestDifferEnumCheckNullable gives a nullable string enum the exact check.
func TestDifferEnumCheckNullable(t *testing.T) {
	state := map[string]any{"type": []any{"string", "null"}, "maxLength": json.Number("8"), "enum": []any{"open", "returned"}}
	first := request(t, "mariadb")
	bookProps(first.Specification["entities"].(map[string]any))["shelfState"] = state
	old := older(File{Path: SnapshotName, Content: file(Generate(first), SnapshotName)})
	r := enumRequest(t, old, "")
	bookProps(r.Specification["entities"].(map[string]any))["shelfState"] = state
	resp := Generate(r)
	if c := file(resp, "0002_contract.sql"); !strings.Contains(c, "DROP CONSTRAINT ck_books_shelf_state;") || !strings.Contains(c, "ADD CONSTRAINT ck_books_shelf_state CHECK (CONVERT(") {
		t.Errorf("no exact check of the nullable enum: %q %v", c, resp.Diagnostics)
	}
}

// TestQuote writes the N prefix only for SQL Server, and only for text with a
// letter that a code page may not have. It writes a backslash twice only for
// MariaDB, which reads it as an escape.
func TestQuote(t *testing.T) {
	for _, c := range []struct{ dialect, text, want string }{
		{"sqlserver", "open", "'open'"},
		{"sqlserver", "it's Ω", "N'it''s Ω'"},
		{"postgresql", "Ω", "'Ω'"},
		{"oracle", "Ω", "'Ω'"},
		{"mariadb", "Ω", "'Ω'"},
		{"mariadb", `it's a\b\`, `'it''s a\\b\\'`},
		{"postgresql", `a\b`, `'a\b'`},
		{"oracle", `a\b`, `'a\b'`},
		{"sqlserver", `a\b`, `'a\b'`},
	} {
		if got := Quote(c.dialect, c.text); got != c.want {
			t.Errorf("%s: %s, want %s", c.dialect, got, c.want)
		}
	}
}

// shelfState gives the books of the example an enum of the values.
func shelfState(r *Request, values ...any) {
	bookProps(r.Specification["entities"].(map[string]any))["shelfState"] = map[string]any{"type": []any{"string", "null"}, "enum": values}
}

// TestDifferUnicodeText takes a SQL Server table whose text was written
// without the N prefix to the text with every letter, once, and leaves a table
// without such text alone.
func TestDifferUnicodeText(t *testing.T) {
	first := func(values ...any) File {
		r := request(t, "sqlserver")
		shelfState(r, values...)
		return File{Path: SnapshotName, Content: file(Generate(r), SnapshotName)}
	}
	next := func(snap File, destructive bool, values ...any) Response {
		r := request(t, "sqlserver", snap, File{Path: "0001_expand.sql", Content: "..."})
		if destructive {
			r.Implementations[0].Settings = map[string]any{"destructive": true}
		}
		shelfState(r, values...)
		return Generate(r)
	}
	const (
		drop   = "ALTER TABLE books DROP CONSTRAINT ck_books_shelf_state;"
		add    = "ALTER TABLE books ADD CONSTRAINT ck_books_shelf_state CHECK ("
		binary = "shelf_state COLLATE Latin1_General_100_BIN2 IN ("
	)
	said := func(resp Response) (texts string) {
		for _, d := range resp.Diagnostics {
			if strings.HasPrefix(d.Path, "/entities/Book") {
				texts += d.Severity + ": " + d.Message + "\n"
			}
		}
		return texts
	}

	// A first letter outside ASCII in a table that had none is a new value
	// like any other: no contract step and no warning.
	ascii := first("open", "lost")
	if strings.Contains(ascii.Content, "unicodeText") {
		t.Errorf("a schema with only ASCII text records nothing:\n%s", ascii.Content)
	}
	resp := next(ascii, false, "open", "lost", "Ω")
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, add+binary+"'open', 'lost', N'Ω')") || file(resp, "0003_contract.sql") != "" || said(resp) != "" {
		t.Errorf("a new value with such a letter is an expand step: %s %v", e, resp.Diagnostics)
	}

	// A table that has every letter gets no step.
	whole := first("open", "Ω")
	if !strings.Contains(whole.Content, "unicodeText: true") {
		t.Fatalf("the snapshot does not record the text:\n%s", whole.Content)
	}
	if resp = next(whole, false, "open", "Ω"); len(resp.Files) != 1 || said(resp) != "" {
		t.Errorf("a second run writes no migration: %v %v", resp.Files, resp.Diagnostics)
	}

	// An older generator's table needs the contract step.
	lost := File{Path: SnapshotName, Content: strings.Replace(whole.Content, "unicodeText: true\n", "", 1)}
	if resp = next(lost, false, "open", "Ω"); !strings.Contains(errorsOf(resp)[0].Message, "with every letter of each value") {
		t.Errorf("the step needs destructive: true: %v", resp.Diagnostics)
	}
	resp = next(lost, true, "open", "Ω")
	if e, c := file(resp, "0002_expand.sql"), file(resp, "0002_contract.sql"); e != "" || !strings.Contains(c, drop) || !strings.Contains(c, add+binary+"'open', N'Ω')") {
		t.Errorf("the check is written again in the contract file:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}
	if w := said(resp); strings.Count(w, "warning: ") != 1 || !strings.Contains(w, "without the N prefix") {
		t.Errorf("one warning says why: %s", w)
	}

	// With a new value, the check between the two files takes the old rows,
	// each letter of the old values, and the new value.
	resp = next(lost, true, "open", "Ω", "Ж")
	if e, c := file(resp, "0002_expand.sql"), file(resp, "0003_contract.sql"); !strings.Contains(e, drop) || !strings.Contains(e, add+binary+"'open', 'Ω', N'Ω', N'Ж')") || !strings.Contains(c, add+binary+"'open', N'Ω', N'Ж')") {
		t.Errorf("a new value needs a check in the expand file:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}

	// A table of before type-rendering 1.4.2 has both faults, and hears of
	// both.
	resp = next(older(lost), true, "open", "Ω")
	if c := file(resp, "0002_contract.sql"); strings.Count(c, drop) != 1 || !strings.Contains(c, add+binary+"'open', N'Ω')") {
		t.Errorf("both faults take one step: %s %v", c, resp.Diagnostics)
	}
	if w := said(resp); !strings.Contains(w, "without the N prefix") || !strings.Contains(w, "in another case or with a trailing space") {
		t.Errorf("each fault has its warning: %s", w)
	}
}

// TestDifferUnicodeEscape finds a letter that a constraint writes as an escape:
// the SQL holds the letter, although the expression has ASCII letters only.
func TestDifferUnicodeEscape(t *testing.T) {
	const (
		check  = "ALTER TABLE books ADD CONSTRAINT book_title_real CHECK ((title <> N'Ω'));"
		filter = "CREATE UNIQUE INDEX book_title_once ON books (isbn) WHERE (title = N'Ω');"
	)
	run := func(settings map[string]any, existing ...File) Response {
		r := request(t, "sqlserver", existing...)
		c := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)["constraints"].(map[string]any)
		c["book_title_real"] = map[string]any{"kind": "check", "expression": `title != "\u03a9"`, "message": "m"}
		c["book_title_once"] = map[string]any{"kind": "unique", "fields": []any{"isbn"}, "where": `title == "\u03a9"`, "message": "m"}
		r.Implementations[0].Settings = settings
		return Generate(r)
	}
	whole := file(run(nil), SnapshotName)
	if !strings.Contains(whole, "unicodeText: true") {
		t.Errorf("the snapshot does not record the text:\n%s", whole)
	}
	lost := File{Path: SnapshotName, Content: strings.Replace(whole, "unicodeText: true\n", "", 1)}
	resp := run(map[string]any{"destructive": true}, lost, File{Path: "0001_expand.sql", Content: "..."})
	if c := file(resp, "0002_contract.sql"); !strings.Contains(c, check) || !strings.Contains(c, filter) {
		t.Errorf("both constraints are written again in the contract file: %s\n%v", c, resp.Diagnostics)
	}
}

// textRun is a run for the dialect on the example, whose books have an enum of
// the values, after the snapshot when there is one.
func textRun(t *testing.T, dialect, snapshot string, edit func(*Request), values ...any) Response {
	t.Helper()
	var existing []File
	if snapshot != "" {
		existing = []File{{Path: SnapshotName, Content: snapshot}, {Path: "0001_expand.sql", Content: "..."}}
	}
	r := request(t, dialect, existing...)
	r.Implementations[0].Settings = map[string]any{"destructive": true}
	shelfState(r, values...)
	if edit != nil {
		edit(r)
	}
	return Generate(r)
}

// bookWarnings are the messages of a run at the books.
func bookWarnings(resp Response) (texts string) {
	for _, d := range resp.Diagnostics {
		if strings.HasPrefix(d.Path, "/entities/Book") {
			texts += d.Severity + ": " + d.Message + "\n"
		}
	}
	return texts
}

// TestDifferBackslash takes a MariaDB table whose text was written with each
// backslash once to the text with every letter, once, and leaves a table
// without such text alone.
func TestDifferBackslash(t *testing.T) {
	const (
		drop  = "ALTER TABLE books DROP CONSTRAINT ck_books_shelf_state;"
		add   = "ALTER TABLE books ADD CONSTRAINT ck_books_shelf_state CHECK (CONVERT(shelf_state USING utf8mb4) COLLATE utf8mb4_nopad_bin IN ("
		sets  = "ALTER TABLE books ALTER COLUMN shelf_state SET DEFAULT "
		mode  = "SET SESSION sql_mode = REPLACE(@@SESSION.sql_mode, 'NO_BACKSLASH_ESCAPES', '');"
		again = "SET SESSION sql_mode = @sql_mode_before;"
	)

	// A first backslash in a table that had none is a new value like any
	// other, and only a file with a backslash sets the mode of the session.
	resp := textRun(t, "mariadb", "", nil, "open", "lost")
	plain := file(resp, SnapshotName)
	if e := file(resp, "0001_expand.sql"); strings.Contains(plain, "backslashText") || e == "" || strings.Contains(e, "sql_mode") {
		t.Errorf("a schema without a backslash keeps its files:\n%s", e)
	}
	resp = textRun(t, "mariadb", plain, nil, "open", "lost", `a\b`)
	e := file(resp, "0002_expand.sql")
	if !strings.Contains(e, add+`'open', 'lost', 'a\\b')`) || file(resp, "0003_contract.sql") != "" || bookWarnings(resp) != "" {
		t.Errorf("a new value with a backslash is an expand step: %s %v", e, resp.Diagnostics)
	}
	if before, after := strings.Index(e, mode), strings.Index(e, again); before < 0 || before > strings.Index(e, drop) || after < strings.Index(e, add) {
		t.Errorf("the statements stand between the two that set the mode:\n%s", e)
	}

	// A table that has every letter gets no step.
	whole := file(textRun(t, "mariadb", "", nil, "open", `a\b`), SnapshotName)
	if !strings.Contains(whole, "backslashText: true\n") {
		t.Fatalf("the snapshot does not record the text:\n%s", whole)
	}
	if resp = textRun(t, "mariadb", whole, nil, "open", `a\b`); len(resp.Files) != 1 || bookWarnings(resp) != "" {
		t.Errorf("a second run writes no migration: %v %v", resp.Files, resp.Diagnostics)
	}

	// An older generator's table needs the contract step.
	lost := strings.Replace(whole, "backslashText: true\n", "", 1)
	resp = textRun(t, "mariadb", lost, func(r *Request) { r.Implementations[0].Settings = nil }, "open", `a\b`)
	if errs := errorsOf(resp); len(errs) != 1 || !strings.Contains(errs[0].Message, "with every letter of each value") {
		t.Errorf("the step needs destructive: true: %v", resp.Diagnostics)
	}
	resp = textRun(t, "mariadb", lost, nil, "open", `a\b`)
	if e, c := file(resp, "0002_expand.sql"), file(resp, "0002_contract.sql"); e != "" || !strings.Contains(c, drop) || !strings.Contains(c, add+`'open', 'a\\b')`) {
		t.Errorf("the check is written again in the contract file:\nexpand %s\ncontract %s\n%v", e, c, resp.Diagnostics)
	}
	if w := bookWarnings(resp); strings.Count(w, "warning: ") != 1 || !strings.Contains(w, "with a backslash written once") {
		t.Errorf("one warning says why: %s", w)
	}

	// With a new value, the check between the two files takes the old rows,
	// each letter of the old values, and the new value. The older text of a
	// value whose backslash takes its closing quote is no text at all.
	lost = strings.Replace(file(textRun(t, "mariadb", "", nil, "open", `a\b`, `end\`, `it\'s`, `two\\`), SnapshotName), "backslashText: true\n", "", 1)
	resp = textRun(t, "mariadb", lost, nil, "open", `a\b`, `end\`, `it\'s`, `two\\`, "new")
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, add+`'open', 'a\b', 'two\\', 'a\\b', 'end\\', 'it\\''s', 'two\\\\', 'new')`) {
		t.Errorf("the check of the expand file: %s\n%v", e, resp.Diagnostics)
	}

	// The default with every letter waits for the check that takes it.
	withDefault := func(value string) func(*Request) {
		return func(r *Request) {
			bookProps(r.Specification["entities"].(map[string]any))["shelfState"].(map[string]any)["default"] = value
		}
	}
	lost = strings.Replace(file(textRun(t, "mariadb", "", withDefault(`a\b`), "open", `a\b`), SnapshotName), "backslashText: true\n", "", 1)
	resp = textRun(t, "mariadb", lost, withDefault(`a\b`), "open", `a\b`)
	if c := file(resp, "0002_contract.sql"); !strings.Contains(c, sets+`'a\\b';`) || strings.Index(c, sets) < strings.Index(c, add) || file(resp, "0002_expand.sql") != "" {
		t.Errorf("the default is set after the check: %s\n%v", c, resp.Diagnostics)
	}
}

// TestDifferBackslashDefaultLast sets the default with every letter once, as the
// last step of its column in the expand file or after the new check of the
// contract file. A MODIFY of the expand file names the default that the table
// has, and one of the contract file the default with every letter.
func TestDifferBackslashDefaultLast(t *testing.T) {
	const sets, modify = "ALTER TABLE books ALTER COLUMN shelf_state SET DEFAULT 'a\\\\b';", "ALTER TABLE books MODIFY shelf_state VARCHAR("
	const was, is = ` DEFAULT 'a\b'`, ` DEFAULT 'a\\b'`
	column := func(enum, required bool, maxLength string) func(*Request) {
		return func(r *Request) {
			b := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)
			field := map[string]any{"type": "string", "maxLength": json.Number(maxLength), "default": `a\b`}
			if enum {
				field["enum"] = []any{"open", `a\b`}
			}
			b["properties"].(map[string]any)["shelfState"] = field
			if required {
				b["required"] = append(slices.Clone(b["required"].([]any)), "shelfState")
			}
		}
	}
	for _, c := range []struct {
		name             string
		before, after    func(*Request)
		expand, contract string // the statements at the column that end each file
	}{
		{"no other change", column(false, true, "20"), column(false, true, "20"), sets, ""},
		{"made optional", column(false, true, "20"), column(false, false, "20"), modify + "20)" + was + " NULL;" + sets, ""},
		{"wider", column(false, true, "20"), column(false, true, "30"), modify + "30)" + was + " NOT NULL;" + sets, ""},
		{"wider and made required", column(false, false, "20"), column(false, true, "30"), modify + "30)" + was + " NULL;" + sets, modify + "30)" + is + " NOT NULL;"},
		{"made required", column(false, false, "20"), column(false, true, "20"), sets, modify + "20)" + is + " NOT NULL;"},
		{"narrower", column(false, true, "20"), column(false, true, "10"), sets, modify + "10)" + is + " NOT NULL;"},
		{"narrower and made optional", column(false, true, "20"), column(false, false, "10"), modify + "20)" + was + " NULL;" + sets, modify + "10)" + is + " NULL;"},
		{"an enum made required", column(true, false, "20"), column(true, true, "20"), "", modify + "4)" + is + " NOT NULL;" + sets},
		{"an enum made optional", column(true, true, "20"), column(true, false, "20"), modify + "4)" + was + " NULL;", sets},
	} {
		lost := strings.Replace(file(textRun(t, "mariadb", "", c.before, "open"), SnapshotName), "backslashText: true\n", "", 1)
		resp := textRun(t, "mariadb", lost, c.after, "open")
		files := map[string]string{}
		for _, f := range resp.Files {
			_, kind, _ := strings.Cut(strings.TrimSuffix(f.Path, ".sql"), "_")
			for _, line := range strings.Split(f.Content, "\n") {
				if strings.HasPrefix(line, modify) || strings.HasPrefix(line, sets) {
					files[kind] += line
				}
			}
			if at := strings.Index(f.Content, "ADD CONSTRAINT ck_books_shelf_state"); at > strings.LastIndex(f.Content, sets) {
				t.Errorf("%s: the default stands before the check that takes it:\n%s", c.name, f.Content)
			}
		}
		if files["expand"] != c.expand || files["contract"] != c.contract {
			t.Errorf("%s:\nexpand   %s\nwant     %s\ncontract %s\nwant     %s\n%v", c.name, files["expand"], c.expand, files["contract"], c.contract, resp.Diagnostics)
		}
	}
}

// TestDifferWiderAndRequired keeps a column nullable in the expand file when it
// gets wider and required in one run. NOT NULL fails while a row holds NULL, so
// it is in the contract file only.
func TestDifferWiderAndRequired(t *testing.T) {
	column := func(required bool, maxLength string, enum ...any) func(*Request) {
		return func(r *Request) {
			b := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)
			field := map[string]any{"type": "string", "maxLength": json.Number(maxLength)}
			if len(enum) > 0 {
				field["enum"] = enum
			}
			b["properties"].(map[string]any)["note"] = field
			if required {
				b["required"] = append(slices.Clone(b["required"].([]any)), "note")
			}
		}
	}
	for dialect, change := range map[string]string{
		"mariadb":   "ALTER TABLE books MODIFY note VARCHAR(",
		"sqlserver": "ALTER TABLE books ALTER COLUMN note NVARCHAR(",
	} {
		wide := map[string]string{"mariadb": "20)", "sqlserver": "40)"}[dialect] // 20 characters
		for _, c := range []struct {
			name             string
			before, after    func(*Request)
			expand, contract string // the statements that write the column in each file
		}{
			{"wider and made required", column(false, "10"), column(true, "20"), change + wide + " NULL;", change + wide + " NOT NULL;"},
			{"an enum with a longer value, made required", column(false, "20", "new"), column(true, "20", "new", "worn"), change + "4) NULL;", change + "4) NOT NULL;"},
			{"wider and required before", column(true, "10"), column(true, "20"), change + wide + " NOT NULL;", ""},
			{"wider and optional", column(false, "10"), column(false, "20"), change + wide + " NULL;", ""},
		} {
			resp := textRun(t, dialect, file(textRun(t, dialect, "", c.before, "open"), SnapshotName), c.after, "open")
			files := map[string]string{}
			for _, f := range resp.Files {
				_, kind, _ := strings.Cut(strings.TrimSuffix(f.Path, ".sql"), "_")
				for _, line := range strings.Split(f.Content, "\n") {
					if strings.HasPrefix(line, change) {
						files[kind] += line
					}
				}
			}
			if files["expand"] != c.expand || files["contract"] != c.contract {
				t.Errorf("%s, %s:\nexpand   %s\nwant     %s\ncontract %s\nwant     %s\n%v", dialect, c.name, files["expand"], c.expand, files["contract"], c.contract, resp.Diagnostics)
			}
		}
	}
}

// TestDifferEncryptedNullable changes whether an encrypted field is required.
// Its column and the hash beside it follow: NOT NULL is a step of the contract
// file, and NULL is one of the expand file.
func TestDifferEncryptedNullable(t *testing.T) {
	encrypted := func(keys ...any) map[string]any {
		field := map[string]any{"type": "string", "maxLength": json.Number("20"), "atRest": "encrypted"}
		for i := 0; i < len(keys); i += 2 {
			field[keys[i].(string)] = keys[i+1]
		}
		return field
	}
	column := func(field map[string]any, required bool, uniques []string, destructive bool) func(*Request) {
		return func(r *Request) {
			b := book(r.Specification["entities"].(map[string]any))
			b["properties"].(map[string]any)["note"] = field
			if required {
				b["required"] = append(slices.Clone(b["required"].([]any)), "note")
			}
			for _, c := range uniques {
				b["constraints"].(map[string]any)[c] = map[string]any{"kind": "unique", "fields": []any{"note"}}
			}
			r.Implementations[0].Settings = map[string]any{"destructive": destructive}
		}
	}
	// The statement that writes a column with NOT NULL, and with NULL.
	forms := map[string]func(name, typ string) (required, optional string){
		"postgresql": func(name, _ string) (string, string) {
			at := "ALTER TABLE books ALTER COLUMN " + name
			return at + " SET NOT NULL;", at + " DROP NOT NULL;"
		},
		"sqlserver": func(name, typ string) (string, string) {
			at := "ALTER TABLE books ALTER COLUMN " + name + " " + typ
			return at + " NOT NULL;", at + " NULL;"
		},
		"oracle": func(name, _ string) (string, string) {
			at := "ALTER TABLE books MODIFY (" + name
			return at + " NOT NULL);", at + " NULL);"
		},
		"mariadb": func(name, typ string) (string, string) {
			at := "ALTER TABLE books MODIFY " + name + " " + typ
			return at + " NOT NULL;", at + " NULL;"
		},
	}
	for dialect, form := range forms {
		cipher := map[string]string{"sqlserver": "VARBINARY(MAX)", "mariadb": "LONGBLOB"}[dialect]
		filled := cipher
		if dialect == "mariadb" {
			filled += " DEFAULT 'none'" // a MODIFY without it drops the default
		}
		for _, c := range []struct {
			name    string
			field   map[string]any
			typ     string // of the column of the value
			hash    bool
			uniques []string // the unique constraints over the field
		}{
			{"encrypted", encrypted(), cipher, false, nil},
			{"with a default", encrypted("default", "none"), filled, false, nil},
			{"looked up by hash", encrypted("lookup", "hash"), cipher, true, nil},
			{"looked up by a unique hash", encrypted("lookup", "hash"), cipher, true, []string{"book_note_unique"}},
			{"looked up by two unique hashes", encrypted("lookup", "hash"), cipher, true, []string{"book_note_again", "book_note_unique"}},
		} {
			required, optional := form("note", c.typ)
			if c.hash {
				r, o := form("note_hash", "CHAR(64)")
				required, optional = required+"\n"+r, optional+"\n"+o
			}
			run := func(was, is, destructive bool) (resp Response, expand, contract string) {
				first := textRun(t, dialect, "", column(c.field, was, c.uniques, true), "open")
				if errs := errorsOf(first); len(errs) > 0 {
					t.Fatalf("%s, %s: no first migration: %v", dialect, c.name, errs)
				}
				resp = textRun(t, dialect, file(first, SnapshotName), column(c.field, is, c.uniques, destructive), "open")
				files := map[string][]string{}
				for _, f := range resp.Files {
					_, kind, _ := strings.Cut(strings.TrimSuffix(f.Path, ".sql"), "_")
					for _, line := range strings.Split(f.Content, "\n") {
						if strings.HasPrefix(line, "ALTER TABLE books") {
							files[kind] = append(files[kind], line)
						}
					}
				}
				return resp, strings.Join(files["expand"], "\n"), strings.Join(files["contract"], "\n")
			}
			check := func(change string, resp Response, expand, wantExpand, contract, wantContract string) {
				if expand != wantExpand || contract != wantContract {
					t.Errorf("%s, %s, %s:\nexpand\n%s\nwant\n%s\ncontract\n%s\nwant\n%s\n%v", dialect, c.name, change, expand, wantExpand, contract, wantContract, resp.Diagnostics)
				}
			}

			resp, expand, contract := run(false, true, true)
			check("made required", resp, expand, "", contract, required)
			// SQL Server refuses NOT NULL on a column that an index reads, so
			// one warning names each constraint.
			says := bookWarnings(resp)
			if dialect == "sqlserver" && len(c.uniques) > 0 {
				if strings.Count(says, "\n") != 1 || !strings.HasPrefix(says, "warning: ") || !strings.Contains(says, "note_hash") || !strings.Contains(says, "here "+strings.Join(c.uniques, " and ")+";") {
					t.Errorf("%s, %s, made required: want one warning that names %v, got %q", dialect, c.name, c.uniques, says)
				}
			} else if says != "" {
				t.Errorf("%s, %s, made required: want no message, got %q", dialect, c.name, says)
			}

			resp, expand, contract = run(true, false, true)
			check("made optional", resp, expand, optional, contract, "")

			resp, expand, contract = run(true, true, true)
			check("not changed", resp, expand, "", contract, "")

			// Without destructive, an error of the target names the column, and
			// nothing is written.
			resp, _, _ = run(false, true, false)
			reported := ""
			for _, d := range errorsOf(resp) {
				reported += d.Path + ": " + d.Message + "\n"
			}
			if len(resp.Files) > 0 || !strings.Contains(reported, "/: the change would make note of books NOT NULL") || c.hash != strings.Contains(reported, "/: the change would make note_hash of books NOT NULL") {
				t.Errorf("%s, %s, made required without destructive: %d files and %q", dialect, c.name, len(resp.Files), reported)
			}
		}
	}
}

// TestDifferEnumList changes the enum of a list. On PostgreSQL each item is as
// wide as the longest value, so the column follows the enum: wider in the
// expand file, narrower in the contract file. The other dialects keep a list
// as JSON text, which has no such width.
func TestDifferEnumList(t *testing.T) {
	status := map[string]any{"$ref": "#/enums/LoanStatus"}
	list := map[string]any{"type": "array", "items": status}
	next := func(dialect string, field map[string]any, was, is []any) (Response, map[string]string) {
		edit := func(values []any) func(*Request) {
			return func(r *Request) {
				loanStatuses(r, values...)
				bookProps(r.Specification["entities"].(map[string]any))["states"] = field
				r.Specification["views"] = map[string]any{"BookRow": map[string]any{"from": "Book", "properties": map[string]any{}}}
			}
		}
		first := textRun(t, dialect, "", edit(was), "free")
		if e := errorsOf(first); len(e) > 0 {
			t.Fatalf("%s: no first migration: %v", dialect, e)
		}
		resp := textRun(t, dialect, file(first, SnapshotName), edit(is), "free")
		files := map[string]string{}
		for _, f := range resp.Files {
			_, kind, _ := strings.Cut(strings.TrimSuffix(f.Path, ".sql"), "_")
			files[kind] += f.Content
		}
		return resp, files
	}
	column := func(sql string) (out string) {
		for _, line := range strings.Split(sql, "\n") {
			if strings.HasPrefix(line, "ALTER TABLE books") && strings.Contains(line, "states") {
				out += line
			}
		}
		return out
	}
	const change = "ALTER TABLE books ALTER COLUMN states TYPE VARCHAR("
	short, long := []any{"open", "lost"}, []any{"open", "lost", "returned"}
	for _, c := range []struct {
		name             string
		field            map[string]any
		was, is          []any
		expand, contract string
	}{
		{"a longer value", list, short, long, change + "8)[];", ""},
		{"a list of lists", map[string]any{"type": "array", "items": list}, short, long, change + "8)[][];", ""},
		{"the longest value lost", list, long, short, "", change + "4)[];"},
		{"a new value that is not longer", list, short, []any{"open", "lost", "held"}, "", ""},
	} {
		resp, files := next("postgresql", c.field, c.was, c.is)
		if e, k := column(files["expand"]), column(files["contract"]); e != c.expand || k != c.contract {
			t.Errorf("%s:\nexpand   %s\nwant     %s\ncontract %s\nwant     %s\n%v", c.name, e, c.expand, k, c.contract, resp.Diagnostics)
		}
		// PostgreSQL refuses to change a column that a view reads.
		for kind, want := range map[string]string{"expand": c.expand, "contract": c.contract} {
			sql := files[kind]
			drop, alter, create := strings.Index(sql, "DROP VIEW book_row;"), strings.Index(sql, change), strings.Index(sql, "CREATE VIEW book_row")
			if want != "" && (drop < 0 || drop > alter || create < alter) {
				t.Errorf("%s: the %s file should drop book_row before the change and make it again after:\n%s", c.name, kind, sql)
			}
		}
	}
	for _, dialect := range []string{"sqlserver", "oracle", "mariadb"} {
		for _, values := range [][2][]any{{short, long}, {long, short}} {
			if resp, files := next(dialect, list, values[0], values[1]); len(errorsOf(resp)) > 0 || column(files["expand"]+files["contract"]) != "" {
				t.Errorf("%s: a list as JSON text needs no step: %v\n%s", dialect, resp.Diagnostics, column(files["expand"]+files["contract"]))
			}
		}
	}
}

// TestDifferBackslashConstraint writes a check constraint with a backslash
// again for an older table. A letter outside ASCII is no fault on MariaDB.
func TestDifferBackslashConstraint(t *testing.T) {
	with := func(expression string) func(*Request) {
		return func(r *Request) {
			c := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)["constraints"].(map[string]any)
			c["book_title_real"] = map[string]any{"kind": "check", "expression": expression, "message": "m"}
		}
	}
	whole := file(textRun(t, "mariadb", "", with(`title != "a\\b"`), "open"), SnapshotName)
	if !strings.Contains(whole, "backslashText: true\n") {
		t.Errorf("the snapshot does not record the text:\n%s", whole)
	}
	resp := textRun(t, "mariadb", strings.Replace(whole, "backslashText: true\n", "", 1), with(`title != "a\\b"`), "open")
	if c := file(resp, "0002_contract.sql"); !strings.Contains(c, `ADD CONSTRAINT book_title_real CHECK ((title <> 'a\\b'));`) {
		t.Errorf("the constraint is written again in the contract file: %s\n%v", c, resp.Diagnostics)
	}
	// \u03a9 is the letter Ω: the SQL holds no backslash.
	if s := file(textRun(t, "mariadb", "", with(`title != "\u03a9"`), "open"), SnapshotName); s == "" || strings.Contains(s, "backslashText") {
		t.Errorf("an escape of a letter is no backslash:\n%s", s)
	}
}

// TestConditionBackslash writes the backslash of a condition twice for
// MariaDB, once for each reader of the condition, such as a script.
func TestConditionBackslash(t *testing.T) {
	for dialect, want := range map[string]string{"mariadb": `'a\\b'`, "postgresql": `'a\b'`} {
		if got, err := Condition(request(t, dialect), "Book", `title != "a\\b"`); err != "" || !strings.Contains(got, want) {
			t.Errorf("%s: %s, want %s in it (%s)", dialect, got, want, err)
		}
	}
}

// TestDifferEmojiWidth counts an emoji as two in the width of a SQL Server
// column, and widens the column of an older generator once.
func TestDifferEmojiWidth(t *testing.T) {
	const alter = "ALTER TABLE books ALTER COLUMN shelf_state NVARCHAR("
	for dialect, want := range map[string]string{"sqlserver": "shelf_state NVARCHAR(4)", "postgresql": "shelf_state VARCHAR(2)", "mariadb": "shelf_state VARCHAR(2)"} {
		if e := file(textRun(t, dialect, "", nil, "ok", "📗📕"), "0001_expand.sql"); !strings.Contains(e, want) {
			t.Errorf("%s: no %s in\n%s", dialect, want, e)
		}
	}
	if s := file(textRun(t, "sqlserver", "", nil, "late", "📗"), SnapshotName); s == "" || strings.Contains(s, "bytePairWidth") {
		t.Errorf("an emoji that does not set the width records nothing:\n%s", s)
	}
	whole := file(textRun(t, "sqlserver", "", withViews, "ok", "📗📕"), SnapshotName)
	if !strings.Contains(whole, "bytePairWidth: true\n") {
		t.Fatalf("the snapshot does not record the width:\n%s", whole)
	}
	if resp := textRun(t, "sqlserver", whole, withViews, "ok", "📗📕"); len(resp.Files) != 1 || bookWarnings(resp) != "" {
		t.Errorf("a second run writes no migration: %v %v", resp.Files, resp.Diagnostics)
	}
	lost := strings.Replace(whole, "bytePairWidth: true\n", "", 1)
	resp := textRun(t, "sqlserver", lost, func(r *Request) { withViews(r); r.Implementations[0].Settings = nil }, "ok", "📗📕")
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, alter+"4) NULL;") || strings.Contains(e, "ck_books_shelf_state") || file(resp, "0003_contract.sql") != "" {
		t.Errorf("the wider column is an expand step: %s\n%v", e, resp.Diagnostics)
	}
	if w := bookWarnings(resp); strings.Count(w, "warning: ") != 1 || !strings.Contains(w, "outside the basic plane") {
		t.Errorf("one warning says why: %s", w)
	}

	// The older column of two emoji is as wide as one of two letters, so an
	// enum that keeps only those is no narrower.
	resp = textRun(t, "sqlserver", lost, nil, "ok")
	if c := file(resp, "0002_contract.sql"); strings.Contains(c, alter) || strings.Contains(file(resp, "0002_expand.sql"), alter) {
		t.Errorf("the width does not change: %s\n%v", c, resp.Diagnostics)
	}
}

// TestUnwritableCheck refuses a check whose function SQL is not given.
func TestUnwritableCheck(t *testing.T) {
	r := request(t, "postgresql")
	loan := r.Specification["entities"].(map[string]any)["Loan"].(map[string]any)
	loan["constraints"].(map[string]any)["loan_fee_text"] = map[string]any{"kind": "check", "expression": `string(lateFee) != ""`}
	resp := Generate(r)
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "the function string") {
		t.Errorf("want one diagnostic about the function, got %v", resp.Diagnostics)
	}
}

// TestDateDays moves a date by whole days the way each dialect keeps it a
// date.
func TestDateDays(t *testing.T) {
	for dialect, want := range map[string]string{
		"postgresql": "CHECK ((due_on <= (CAST(loaned_at AS DATE) + 28)))",
		"oracle":     "CHECK ((due_on <= (TRUNC(loaned_at) + 28)))",
		"sqlserver":  "CHECK ((due_on <= DATEADD(day, 28, CAST(loaned_at AS DATE))))",
		"mariadb":    "CHECK ((due_on <= (CAST(loaned_at AS DATE) + INTERVAL 28 DAY)))",
	} {
		r := request(t, dialect)
		loan := r.Specification["entities"].(map[string]any)["Loan"].(map[string]any)
		loan["constraints"].(map[string]any)["loan_due_within"] = map[string]any{"kind": "check", "expression": `dueOn <= date(loanedAt) + duration("P28D")`, "message": "A loan is due within 28 days."}
		if sql := migration(t, r); !strings.Contains(sql, want) {
			t.Errorf("%s: the migration has no %q:\n%s", dialect, want, sql)
		}
	}
	r := request(t, "postgresql")
	loan := r.Specification["entities"].(map[string]any)["Loan"].(map[string]any)
	loan["constraints"].(map[string]any)["loan_reminder"] = map[string]any{"kind": "check", "expression": `dueOn - duration("P2D") > date(loanedAt)`, "message": "m"}
	if sql := migration(t, r); !strings.Contains(sql, "((due_on - 2) > CAST(loaned_at AS DATE))") {
		t.Errorf("postgresql: no date moved back by two days:\n%s", sql)
	}
}

// withViews adds a view of loans with their member's name and book's
// title, and a view of members with their loans counted.
func withViews(r *Request) {
	r.Specification["views"] = map[string]any{
		"LoanRow": map[string]any{"from": "Loan", "properties": map[string]any{
			"memberName": map[string]any{"path": "member.fullName"},
			"bookTitle":  map[string]any{"path": "book.title"}}},
		"MemberRow": map[string]any{"from": "Member", "properties": map[string]any{
			"openLoans": map[string]any{"count": "loans"}}},
	}
}

// TestViews writes each view after the tables, on each dialect: the
// entity's columns, a LEFT JOIN per relation a path follows, and a count
// in a subquery.
func TestViews(t *testing.T) {
	want := map[string][]string{
		"postgresql": {"CREATE VIEW loan_row AS\nSELECT\n    t0.id,", "    t2.full_name AS member_name\nFROM loans t0\n    LEFT JOIN books t1 ON t1.id = t0.book_id\n    LEFT JOIN members t2 ON t2.id = t0.member_id;",
			"t1.title AS book_title,", "t0.is_deleted,", "t0.email_hash,", "(SELECT COUNT(*) FROM loans c WHERE c.member_id = t0.id) AS open_loans\nFROM members t0;"},
		"sqlserver": {"EXEC('CREATE VIEW loan_row AS", "(SELECT COUNT_BIG(*) FROM loans c WHERE c.member_id = t0.id) AS open_loans\nFROM members t0');"},
		"oracle":    {"FROM loans t0\n    LEFT JOIN books t1 ON t1.id = t0.book_id"},
		"mariadb":   {"CREATE VIEW member_row AS"},
	}
	for dialect, lines := range want {
		r := request(t, dialect)
		withViews(r)
		sql := migration(t, r)
		for _, l := range lines {
			if !strings.Contains(sql, l) {
				t.Errorf("%s: the migration has no %q:\n%s", dialect, l, sql)
			}
		}
		if strings.Index(sql, "CREATE VIEW") < strings.LastIndex(sql, "FOREIGN KEY") {
			t.Errorf("%s: a view is created before the foreign keys", dialect)
		}
	}
}

// TestViewRows writes no column for a view's rows, and no SQL view for a
// view that adds only rows.
func TestViewRows(t *testing.T) {
	r := request(t, "postgresql")
	withViews(r)
	views := r.Specification["views"].(map[string]any)
	views["MemberRow"].(map[string]any)["properties"].(map[string]any)["loans"] = map[string]any{"rows": "loans"}
	views["MemberWithLoans"] = map[string]any{"from": "Member", "properties": map[string]any{"loans": map[string]any{"rows": "loans"}}}
	sql := migration(t, r)
	if !strings.Contains(sql, "CREATE VIEW member_row AS") || strings.Contains(sql, "AS loans") {
		t.Errorf("member_row should be written without a column for its rows:\n%s", sql)
	}
	if strings.Contains(sql, "member_with_loans") {
		t.Errorf("MemberWithLoans adds only rows, so no SQL view is written for it:\n%s", sql)
	}
}

// TestViewCountsSoftDeleted leaves softly deleted records out of a count.
func TestViewCountsSoftDeleted(t *testing.T) {
	r := request(t, "postgresql")
	withViews(r)
	r.Specification["entities"].(map[string]any)["Loan"].(map[string]any)["deletion"] = "soft"
	if sql := migration(t, r); !strings.Contains(sql, "WHERE c.member_id = t0.id AND c.is_deleted = false)") {
		t.Errorf("the count does not leave out deleted loans:\n%s", sql)
	}
}

// TestDifferViews drops and creates a view again around a change of an
// entity it reads, and leaves it alone otherwise.
func TestDifferViews(t *testing.T) {
	first := Generate(func() *Request { r := request(t, "postgresql"); withViews(r); return r }())
	snap := File{Path: SnapshotName, Content: file(first, SnapshotName)}
	if !strings.Contains(snap.Content, "views:") {
		t.Fatalf("the snapshot has no views:\n%s", snap.Content)
	}
	r := request(t, "postgresql", snap, File{Path: "0001_expand.sql", Content: "..."})
	withViews(r)
	bookProps(r.Specification["entities"].(map[string]any))["edition"] = map[string]any{"type": "string", "maxLength": json.Number("40")}
	exp := file(Generate(r), "0002_expand.sql")
	if !strings.HasPrefix(strings.SplitN(exp, "\n", 3)[2], "DROP VIEW loan_row;") || !strings.Contains(exp, "t1.title AS book_title") || strings.Contains(exp, "member_row") {
		t.Errorf("0002_expand.sql should drop and create loan_row, which reads books, and only it:\n%s", exp)
	}

	r = request(t, "postgresql", snap, File{Path: "0001_expand.sql", Content: "..."})
	withViews(r)
	r.Implementations[0].Settings = map[string]any{"destructive": true}
	m := r.Specification["entities"].(map[string]any)["Member"].(map[string]any)
	m["properties"].(map[string]any)["fullName"].(map[string]any)["maxLength"] = json.Number("100")
	resp := Generate(r)
	con := file(resp, "0003_contract.sql")
	if !strings.Contains(con, "DROP VIEW loan_row;\n\nDROP VIEW member_row;\n\nALTER TABLE members ALTER COLUMN full_name TYPE VARCHAR(100);") || !strings.HasSuffix(con, "FROM members t0;\n") {
		t.Errorf("0003_contract.sql should drop the views reading members, narrow the column and create them again:\n%s%v", con, resp.Diagnostics)
	}
}

// TestDifferViewsEnum makes a view again when an enum of a field it reads
// changes, since PostgreSQL refuses to widen a column a view reads.
func TestDifferViewsEnum(t *testing.T) {
	first := Generate(func() *Request { r := request(t, "postgresql"); withViews(r); return r }())
	snap := File{Path: SnapshotName, Content: file(first, SnapshotName)}
	r := request(t, "postgresql", snap, File{Path: "0001_expand.sql", Content: "..."})
	withViews(r)
	status := r.Specification["enums"].(map[string]any)["LoanStatus"].(map[string]any)
	status["enum"] = append(status["enum"].([]any), "returned-damaged-beyond-repair")
	exp := file(Generate(r), "0002_expand.sql")
	drop, alter := strings.Index(exp, "DROP VIEW loan_row;"), strings.Index(exp, "ALTER COLUMN status TYPE")
	if drop < 0 || alter < 0 || drop > alter || strings.Index(exp, "CREATE VIEW loan_row") < alter {
		t.Errorf("loan_row should be dropped before status widens and made again after:\n%s", exp)
	}
}

// TestViewRefusals refuses an added field named like an audit column, a
// path to a field that is only written, and a join entity with two
// relations to one side; and counts through a join entity on SQL Server,
// leaving out softly deleted records.
func TestViewRefusals(t *testing.T) {
	refused := func(change func(r *Request), want string) {
		t.Helper()
		r := request(t, "postgresql")
		withViews(r)
		change(r)
		resp := Generate(r)
		if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, want) {
			t.Errorf("want one diagnostic with %q, got %v", want, resp.Diagnostics)
		}
	}
	views := func(r *Request) map[string]any { return r.Specification["views"].(map[string]any) }
	entities := func(r *Request) map[string]any { return r.Specification["entities"].(map[string]any) }
	refused(func(r *Request) {
		views(r)["MemberRow"].(map[string]any)["properties"].(map[string]any)["createdAt"] = map[string]any{"count": "loans"}
	}, "an audit, deleted or hash column")
	refused(func(r *Request) {
		entities(r)["Member"].(map[string]any)["properties"].(map[string]any)["fullName"].(map[string]any)["writeOnly"] = true
	}, "written and never read")

	shelving := func(r *Request, extra bool) {
		rels := map[string]any{"book": map[string]any{"target": "Book", "kind": "many-to-one", "via": "bookId"},
			"member": map[string]any{"target": "Member", "kind": "many-to-one", "via": "memberId"}}
		if extra {
			rels["sponsor"] = map[string]any{"target": "Member", "kind": "many-to-one", "via": "sponsorId"}
		}
		entities(r)["Shelving"] = map[string]any{"properties": map[string]any{
			"bookId": map[string]any{"type": "string", "format": "uuid"}, "memberId": map[string]any{"type": "string", "format": "uuid"},
			"sponsorId": map[string]any{"type": "string", "format": "uuid"}},
			"required": []any{"bookId", "memberId", "sponsorId"}, "primaryKey": []any{"bookId", "memberId"}, "relations": rels}
		entities(r)["Member"].(map[string]any)["relations"].(map[string]any)["shelved"] = map[string]any{"target": "Book", "kind": "many-to-many", "via": "Shelving"}
		views(r)["MemberRow"].(map[string]any)["properties"].(map[string]any)["shelvedBooks"] = map[string]any{"count": "shelved"}
	}
	refused(func(r *Request) { shelving(r, true) }, "exactly one many-to-one relation")

	r := request(t, "sqlserver")
	withViews(r)
	shelving(r, false)
	entities(r)["Book"].(map[string]any)["deletion"] = "soft"
	sql := migration(t, r)
	if !strings.Contains(sql, "(SELECT COUNT_BIG(*) FROM shelving c INNER JOIN books r ON r.id = c.book_id WHERE c.member_id = t0.id AND r.is_deleted = 0) AS shelved_books") {
		t.Errorf("the count through Shelving is wrong:\n%s", sql)
	}
}

// own marks an entity of a request as owned by another stakeholder.
func own(r *Request, entity string) {
	mappings, _ := r.Implementations[0].Content["mappings"].(map[string]any)
	if mappings == nil {
		mappings = map[string]any{}
		r.Implementations[0].Content["mappings"] = mappings
	}
	m, _ := mappings["#/entities/"+entity].(map[string]any)
	if m == nil {
		m = map[string]any{"target": "table " + snake(entity) + "s"}
		mappings["#/entities/"+entity] = m
	}
	m["ownedBy"] = "librarian"
}

// TestOwned checks that an owned entity gets no table, its foreign keys
// stay, the snapshot lists it, and handing a table over later writes no
// statement about it.
func TestOwned(t *testing.T) {
	r := request(t, "postgresql")
	own(r, "Member")
	resp := Generate(r)
	sql, snap := file(resp, "0001_expand.sql"), file(resp, SnapshotName)
	if strings.Contains(sql, "CREATE TABLE members") || !strings.Contains(sql, "REFERENCES members") || !strings.Contains(snap, "owned:\n  - '#/entities/Member'") {
		t.Errorf("want no members table, a key to it and the snapshot listing it, got %v\n%s\n%s", resp.Diagnostics, sql, snap)
	}
	r = request(t, "postgresql", firstSnapshot(t, "postgresql"), File{Path: "0001_expand.sql", Content: "..."})
	own(r, "Member")
	props := r.Specification["entities"].(map[string]any)["Member"].(map[string]any)["properties"].(map[string]any)
	props["nickname"] = map[string]any{"type": []any{"string", "null"}, "maxLength": json.Number("40")}
	delete(props, "email")
	resp = Generate(r)
	if len(resp.Diagnostics) > 0 || len(resp.Files) != 1 || resp.Files[0].Path != SnapshotName {
		t.Errorf("handing members over should write only the snapshot, got %v and %v", resp.Files, resp.Diagnostics)
	}
}

// withOneOpenLoan adds a unique constraint on a loan's book that holds only
// where the condition does.
func withOneOpenLoan(r *Request, fields []any, where string) {
	loan := r.Specification["entities"].(map[string]any)["Loan"].(map[string]any)
	loan["constraints"].(map[string]any)["loan_one_open"] = map[string]any{"kind": "unique", "fields": fields, "where": where, "message": "This copy is already on loan."}
}

// TestPartialUnique writes a unique constraint with a condition as a
// partial unique index on PostgreSQL and a filtered one on SQL Server, and
// refuses it on Oracle and MariaDB, and a condition SQL Server's filter
// cannot hold.
func TestPartialUnique(t *testing.T) {
	for dialect, want := range map[string]string{
		"postgresql": "CREATE UNIQUE INDEX loan_one_open ON loans (book_id) WHERE ((status = 'open') AND (returned_at IS NULL))",
		"sqlserver":  "CREATE UNIQUE INDEX loan_one_open ON loans (book_id) WHERE ((status = 'open') AND (returned_at IS NULL))",
	} {
		r := request(t, dialect)
		withOneOpenLoan(r, []any{"bookId"}, `status == "open" && returnedAt == null`)
		sql := migration(t, r)
		if !strings.Contains(sql, want) {
			t.Errorf("%s: the migration has no %q:\n%s", dialect, want, sql)
		}
		if strings.Contains(sql, "CONSTRAINT loan_one_open") {
			t.Errorf("%s: the partial constraint is also written as a plain one:\n%s", dialect, sql)
		}
	}

	r := request(t, "sqlserver")
	withOneOpenLoan(r, []any{"bookId", "returnedAt"}, `status == "open"`)
	if sql, want := migration(t, r), "CREATE UNIQUE INDEX loan_one_open ON loans (book_id, returned_at) WHERE (status = 'open') AND book_id IS NOT NULL AND returned_at IS NOT NULL"; !strings.Contains(sql, want) {
		t.Errorf("sqlserver: a nullable column joins the filter: no %q:\n%s", want, sql)
	}

	r = request(t, "postgresql")
	withOneOpenLoan(r, []any{"bookId"}, `status == "open" || status == "overdue"`)
	if sql, want := migration(t, r), "WHERE ((status = 'open') OR (status = 'overdue'))"; !strings.Contains(sql, want) {
		t.Errorf("postgresql: no %q:\n%s", want, sql)
	}

	for dialect, want := range map[string]string{
		"oracle":    "oracle has no partial unique index",
		"mariadb":   "mariadb has no partial unique index",
		"sqlserver": "joins conditions only with &&",
	} {
		r := request(t, dialect)
		withOneOpenLoan(r, []any{"bookId"}, `status == "open" || status == "overdue"`)
		resp := Generate(r)
		if errs := errorsOf(resp); len(errs) != 1 || !strings.Contains(errs[0].Message, want) || errs[0].Path != "/entities/Loan/constraints/loan_one_open" {
			t.Errorf("%s: want one diagnostic saying %q, got %v", dialect, want, resp.Diagnostics)
		}
	}
	for where, want := range map[string]string{
		`"open" == status`:          "write the field before the value",
		`size(status) > 3`:          "it compares only a field with a value",
		`loanedAt > date(loanedAt)`: "it compares only a field with a value",
	} {
		r := request(t, "sqlserver")
		withOneOpenLoan(r, []any{"bookId"}, where)
		resp := Generate(r)
		if errs := errorsOf(resp); len(errs) != 1 || !strings.Contains(errs[0].Message, want) {
			t.Errorf("sqlserver, %s: want one diagnostic saying %q, got %v", where, want, resp.Diagnostics)
		}
	}
}

// TestPartialUniqueNegatedBoolean writes a negated boolean field as the
// field equal to 0 in a SQL Server filter, which has no NOT.
func TestPartialUniqueNegatedBoolean(t *testing.T) {
	r := request(t, "sqlserver")
	book := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)
	book["properties"].(map[string]any)["withdrawn"] = map[string]any{"type": "boolean", "default": false}
	book["required"] = append(book["required"].([]any), "withdrawn")
	book["constraints"].(map[string]any)["book_isbn_unique"].(map[string]any)["where"] = "!withdrawn"
	if sql, want := migration(t, r), "CREATE UNIQUE INDEX book_isbn_unique ON books (isbn) WHERE (withdrawn = 0)"; !strings.Contains(sql, want) {
		t.Errorf("no %q:\n%s", want, sql)
	}
}

// TestDifferPartialUnique adds a partial unique index in a later
// migration, and drops and writes it again when its condition changes.
func TestDifferPartialUnique(t *testing.T) {
	resp := changed(t, "postgresql", false, func(e map[string]any) {
		e["Loan"].(map[string]any)["constraints"].(map[string]any)["loan_one_open"] = map[string]any{"kind": "unique", "fields": []any{"bookId"}, "where": `status == "open"`, "message": "m"}
	})
	if exp, want := file(resp, "0002_expand.sql"), "CREATE UNIQUE INDEX loan_one_open ON loans (book_id) WHERE (status = 'open');"; !strings.Contains(exp, want) {
		t.Errorf("0002_expand.sql has no %q:\n%s%v", want, exp, resp.Diagnostics)
	}
	for dialect, drop := range map[string]string{"postgresql": "DROP INDEX loan_one_open;", "sqlserver": "DROP INDEX loan_one_open ON loans;"} {
		base := request(t, dialect)
		withOneOpenLoan(base, []any{"bookId"}, `status == "open"`)
		var snap File
		for _, f := range Generate(base).Files {
			if f.Path == SnapshotName {
				snap = f
			}
		}
		r := request(t, dialect, snap, File{Path: "0001_expand.sql", Content: "..."})
		withOneOpenLoan(r, []any{"bookId"}, `status == "overdue"`)
		resp := Generate(r)
		exp := file(resp, "0002_expand.sql")
		for _, want := range []string{drop, "CREATE UNIQUE INDEX loan_one_open ON loans (book_id) WHERE (status = 'overdue');"} {
			if !strings.Contains(exp, want) {
				t.Errorf("%s: 0002_expand.sql has no %q:\n%s%v", dialect, want, exp, resp.Diagnostics)
			}
		}
	}
}

// TestValueObjects renders a member's address in columns of its parts and a
// list of phones as one JSON column, on each dialect, and refuses a unique
// constraint over the address.
func TestValueObjects(t *testing.T) {
	want := map[string][]string{
		"postgresql": {"address_street VARCHAR(200),", "address_city VARCHAR(100),", "phones JSONB,"},
		"sqlserver":  {"address_street NVARCHAR(400),", "phones NVARCHAR(MAX),", "CHECK (ISJSON(phones) = 1)"},
		"oracle":     {"address_street VARCHAR2(200 CHAR),", "phones CLOB,", "CHECK (phones IS JSON)"},
		"mariadb":    {"address_street VARCHAR(200),", "phones JSON,"},
	}
	add := func(r *Request) map[string]any {
		r.Specification["schemas"] = map[string]any{
			"Address": map[string]any{"type": "object", "required": []any{"street", "city"}, "properties": map[string]any{
				"street": map[string]any{"type": "string", "maxLength": json.Number("200")},
				"city":   map[string]any{"type": "string", "maxLength": json.Number("100")},
			}},
			"Phone": map[string]any{"type": "object", "required": []any{"number"}, "properties": map[string]any{
				"number": map[string]any{"type": "string", "maxLength": json.Number("30")},
			}},
		}
		member := r.Specification["entities"].(map[string]any)["Member"].(map[string]any)
		props := member["properties"].(map[string]any)
		props["address"] = map[string]any{"$ref": "#/schemas/Address"}
		props["phones"] = map[string]any{"type": "array", "items": map[string]any{"$ref": "#/schemas/Phone"}}
		return member
	}
	for dialect, lines := range want {
		r := request(t, dialect)
		add(r)
		sql := migration(t, r)
		for _, l := range append(lines, "CONSTRAINT ck_members_address CHECK ((((address_city IS NULL) AND (address_street IS NULL)) OR ((address_city IS NOT NULL) AND (address_street IS NOT NULL))))") {
			if !strings.Contains(sql, l) {
				t.Errorf("%s: the migration has no %q:\n%s", dialect, l, sql)
			}
		}
	}
	r := request(t, "postgresql")
	member := add(r)
	member["constraints"].(map[string]any)["member_address_unique"] = map[string]any{"kind": "unique", "fields": []any{"address"}}
	resp := Generate(r)
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "a unique constraint over a value object is not written") {
		t.Errorf("want one diagnostic about the unique address, got %v", resp.Diagnostics)
	}
}

// TestValueObjectEdges refuses two values whose parts share a column,
// renders a nullable list of schemas as one JSON column, and leaves the
// snapshot as it was when a schema no entity holds is added.
func TestValueObjectEdges(t *testing.T) {
	before := firstSnapshot(t, "postgresql")
	r := request(t, "postgresql")
	schemas := r.Specification["schemas"].(map[string]any)
	schemas["Spot"] = map[string]any{"type": "object", "required": []any{"latitude"}, "properties": map[string]any{
		"latitude": map[string]any{"type": "number", "format": "double"},
	}}
	schemas["Home"] = map[string]any{"type": "object", "required": []any{"spot"}, "properties": map[string]any{
		"spot": map[string]any{"$ref": "#/schemas/Spot"},
	}}
	resp := Generate(r)
	for _, f := range resp.Files {
		if f.Path == SnapshotName && f.Content != before.Content {
			t.Errorf("a schema no entity holds changed the snapshot")
		}
	}
	props := r.Specification["entities"].(map[string]any)["Member"].(map[string]any)["properties"].(map[string]any)
	props["spots"] = map[string]any{"type": []any{"array", "null"}, "items": map[string]any{"$ref": "#/schemas/Spot"}}
	if sql := migration(t, r); !strings.Contains(sql, "spots JSONB,") {
		t.Errorf("a nullable list of schemas is not one JSONB column:\n%s", sql)
	}
	props["home"] = map[string]any{"$ref": "#/schemas/Home"}
	props["homeSpot"] = map[string]any{"$ref": "#/schemas/Spot"}
	resp = Generate(r)
	if len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "is kept in the column home_spot_latitude, which") {
		t.Errorf("want one diagnostic about home_spot_latitude, got %v", resp.Diagnostics)
	}
}

// The MariaDB currentTime step is keyed on the snapshot's version, so the
// compare must order versions by number, not as text.
func TestVersionBefore(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.4.0", "1.4.1", true},
		{"1.4.1", "1.4.1", false},
		{"1.10.0", "1.4.1", false},
		{"1.3.9", "1.4.1", true},
		{"2.0.0", "1.4.1", false},
		{"", "1.4.1", true},
	} {
		if got := versionBefore(c.a, c.b); got != c.want {
			t.Errorf("versionBefore(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// TestMappedSchemaCheckNames gives a table whose mapping names its schema
// checks named after the table alone, as check reads them (BUG-109): the
// check of a value list, of a value kept in columns, and of the soft delete,
// which only Oracle writes, since its boolean is a number.
func TestMappedSchemaCheckNames(t *testing.T) {
	for _, dialect := range []string{"postgresql", "oracle"} {
		for _, target := range []string{"table loans", "table lending.loans"} {
			r := request(t, dialect)
			for _, role := range r.Specification["roles"].(map[string]any) {
				delete(role.(map[string]any), "rowPolicies") // Oracle has none, and warns
			}
			r.Implementations[0].Content["mappings"].(map[string]any)["#/entities/Loan"] = map[string]any{"target": target}
			loan := r.Specification["entities"].(map[string]any)["Loan"].(map[string]any)
			loan["deletion"] = "soft"
			props := loan["properties"].(map[string]any)
			props["shape"] = map[string]any{"type": "string", "enum": []any{"new", "used"}}
			props["place"] = map[string]any{"$ref": "#/schemas/Place"}
			schemas, _ := r.Specification["schemas"].(map[string]any)
			if schemas == nil {
				schemas = map[string]any{}
				r.Specification["schemas"] = schemas
			}
			part := map[string]any{"type": "string", "maxLength": json.Number("10")}
			schemas["Place"] = map[string]any{"type": "object", "properties": map[string]any{"floor": part, "room": part}, "required": []any{"floor", "room"}}

			tables, _, diags := Schema(r)
			if len(diags) > 0 {
				t.Fatalf("%s, %s: %v", dialect, target, diags)
			}
			i := slices.IndexFunc(tables, func(t Table) bool { return t.Entity == "Loan" })
			got := map[string]bool{}
			for _, c := range tables[i].Keys.Checks {
				got[c.Name] = true
				if strings.Contains(c.Name, ".") {
					t.Errorf("%s, %s: the check %s holds the schema", dialect, target, c.Name)
				}
			}
			want := []string{"ck_loans_shape", "ck_loans_place"}
			if dialect == "oracle" {
				want = append(want, "ck_loans_is_deleted")
			}
			for _, name := range want {
				if !got[name] {
					t.Errorf("%s, %s: no check %s among %v", dialect, target, name, got)
				}
			}
		}
	}
}

// TestDifferUnchangedNumbers makes a later migration of a table with a field
// whose shape holds a number: a list whose items have a width, or a default
// with a zero at its end. The field did not change, so only the enum beside
// it gets its step. A change of the items or of the default is refused.
func TestDifferUnchangedNumbers(t *testing.T) {
	list := func(items map[string]any) map[string]any {
		return map[string]any{"type": "array", "items": items}
	}
	str := func(width string) map[string]any {
		return map[string]any{"type": "string", "maxLength": json.Number(width)}
	}
	decimal := func(scale string) map[string]any {
		return map[string]any{"type": "string", "format": "decimal", "precision": json.Number("9"), "scale": json.Number(scale)}
	}
	double := func(value string) map[string]any {
		return map[string]any{"type": "number", "format": "double", "default": json.Number(value)}
	}
	for _, dialect := range []string{"postgresql", "mariadb", "sqlserver", "oracle"} {
		for _, c := range []struct {
			name       string
			field, now map[string]any
			refused    string
		}{
			{"a list of strings", list(str("20")), list(str("30")), "the type of labels changed"},
			{"a list of strings that becomes one of integers", list(str("20")), list(map[string]any{"type": "integer", "format": "int32"}), "the type of labels changed"},
			{"a list of lists", list(list(str("20"))), list(list(str("30"))), "the type of labels changed"},
			{"a list of decimals", list(decimal("2")), list(decimal("3")), "the type of labels changed"},
			{"a default", double("1.50"), double("1.25"), "the default of labels changed"},
		} {
			with := func(field map[string]any) func(*Request) {
				return func(r *Request) {
					bookProps(r.Specification["entities"].(map[string]any))["labels"] = field
				}
			}
			first := textRun(t, dialect, "", with(c.field), "free")
			snap := file(first, SnapshotName)
			if e := errorsOf(first); len(e) > 0 || snap == "" {
				t.Fatalf("%s: %s: no first migration: %v", dialect, c.name, e)
			}
			same := textRun(t, dialect, snap, with(c.field), "free", "held")
			if e, sql := errorsOf(same), file(same, "0002_expand.sql"); len(e) > 0 || !strings.Contains(sql, "'held'") || strings.Contains(sql, "labels") {
				t.Errorf("%s: %s: an unchanged field gets no step and stops none: %v\n%s", dialect, c.name, e, sql)
			}
			if e := fmt.Sprint(errorsOf(textRun(t, dialect, snap, with(c.now), "free", "held"))); !strings.Contains(e, c.refused) {
				t.Errorf("%s: %s: a changed field is refused with %q, got %s", dialect, c.name, c.refused, e)
			}
		}
	}
}
