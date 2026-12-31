package gensql

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// readerState is what a test says of the table members on SQL Server: the
// fields added to Member, which of them are required, the constraints and the
// plain indexes over them.
type readerState struct {
	fields      map[string]any
	required    []string
	constraints map[string]any
	indexes     [][]string
	relations   map[string]any
	primaryKey  string
}

func textField(maxLength string) map[string]any {
	return map[string]any{"type": "string", "maxLength": json.Number(maxLength)}
}

// uniqueOver is a unique constraint over fields, where a condition holds when
// there is one.
func uniqueOver(where string, fields ...any) map[string]any {
	con := map[string]any{"kind": "unique", "fields": fields}
	if where != "" {
		con["where"] = where
	}
	return con
}

// readerRun generates for a state of the table, after a snapshot when there is
// one, and answers the statements over members in the expand and the contract
// file. The statements of the views over it are left out.
func readerRun(t *testing.T, dialect, snapshot string, s readerState, destructive bool) (resp Response, expand, contract []string) {
	t.Helper()
	var existing []File
	if snapshot != "" {
		existing = []File{{Path: SnapshotName, Content: snapshot}, {Path: "0001_expand.sql", Content: "..."}}
	}
	r := request(t, dialect, existing...)
	r.Implementations[0].Settings = map[string]any{"destructive": destructive}
	member := obj0(obj0(r.Specification["entities"])["Member"])
	for f, field := range s.fields {
		obj0(member["properties"])[f] = field
	}
	for _, f := range s.required {
		member["required"] = append(slices.Clone(list(member["required"])), f)
	}
	member["constraints"] = s.constraints
	if s.relations != nil {
		member["relations"] = s.relations
	}
	if s.primaryKey != "" {
		member["primaryKey"] = []any{s.primaryKey}
		delete(obj0(r.Specification["entities"]), "Loan")
		delete(r.Specification, "views")
	}
	if len(s.indexes) > 0 {
		var indexes []any
		for _, fields := range s.indexes {
			var names []any
			for _, f := range fields {
				names = append(names, f)
			}
			indexes = append(indexes, map[string]any{"fields": names})
		}
		obj0(obj0(r.Implementations[0].Content["mappings"])["#/entities/Member"])["indexes"] = indexes
	}
	resp = Generate(r)
	for _, f := range resp.Files {
		for _, line := range strings.Split(f.Content, "\n") {
			switch {
			case !strings.Contains(line, " members") || !strings.HasPrefix(line, "ALTER ") && !strings.HasPrefix(line, "DROP INDEX ") && !strings.HasPrefix(line, "CREATE "):
			case strings.HasSuffix(f.Path, "_expand.sql"):
				expand = append(expand, line)
			case strings.HasSuffix(f.Path, "_contract.sql"):
				contract = append(contract, line)
			}
		}
	}
	return resp, expand, contract
}

// readerChange runs the change from one state to the next.
func readerChange(t *testing.T, dialect string, from, to readerState) (resp Response, expand, contract []string) {
	t.Helper()
	first, _, _ := readerRun(t, dialect, "", from, true)
	if errs := errorsOf(first); len(errs) > 0 {
		t.Fatalf("no first migration: %v", errs)
	}
	return readerRun(t, dialect, file(first, SnapshotName), to, true)
}

const (
	alterCode  = "ALTER TABLE members ALTER COLUMN code "
	alterPlace = "ALTER TABLE members ALTER COLUMN place "
	dropCode   = "ALTER TABLE members DROP CONSTRAINT code_once;"
	addCode    = "ALTER TABLE members ADD CONSTRAINT code_once UNIQUE (code);"
	dropFilter = "DROP INDEX code_once ON members;"
	addFilter  = "CREATE UNIQUE INDEX code_once ON members (code) WHERE code IS NOT NULL;"
	dropIndex  = "DROP INDEX ix_members_code ON members;"
	addIndex   = "CREATE INDEX ix_members_code ON members (code);"
)

// TestDifferReadColumn changes a column that a unique constraint or an index
// reads. SQL Server refuses a narrower type and NOT NULL there (Msg 5074), and
// NULL where the condition of an index reads the column. So the migration drops
// what reads the column and adds it again, in the form that a first migration
// gives it.
func TestDifferReadColumn(t *testing.T) {
	code := func(maxLength string) map[string]any {
		return map[string]any{"code": textField(maxLength), "place": textField("10")}
	}
	once := map[string]any{"code_once": uniqueOver("", "code")}
	atDesk := map[string]any{"code_once": uniqueOver(`place == "desk"`, "code")}
	both := map[string]any{"code_once": uniqueOver("", "code", "place")}
	index := [][]string{{"code"}}
	number := func(precision string) map[string]any {
		return map[string]any{"code": map[string]any{"type": "string", "format": "decimal", "precision": json.Number(precision), "scale": json.Number("2")}}
	}
	state := func(values ...any) map[string]any {
		return map[string]any{"code": map[string]any{"type": "string", "enum": values}}
	}
	all := []string{"code", "place"}
	for name, c := range map[string]struct {
		from, to         readerState
		expand, contract []string
	}{
		"narrower under a unique constraint": {
			readerState{fields: code("40"), required: all, constraints: once}, readerState{fields: code("30"), required: all, constraints: once},
			nil, []string{dropCode, alterCode + "NVARCHAR(60) NOT NULL;", addCode}},
		"narrower under a filtered index": {
			readerState{fields: code("40"), constraints: once}, readerState{fields: code("30"), constraints: once},
			nil, []string{dropFilter, alterCode + "NVARCHAR(60) NULL;", addFilter}},
		"narrower under a plain index": {
			readerState{fields: code("40"), indexes: index}, readerState{fields: code("30"), indexes: index},
			nil, []string{dropIndex, alterCode + "NVARCHAR(60) NULL;", addIndex}},
		"narrower, read by a condition": {
			readerState{fields: code("40"), required: all, constraints: atDesk},
			readerState{fields: map[string]any{"code": textField("40"), "place": textField("5")}, required: all, constraints: atDesk},
			nil, []string{dropFilter, alterPlace + "NVARCHAR(10) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code) WHERE (place = 'desk');"}},
		"narrower, and nothing reads it": {
			readerState{fields: code("40"), constraints: map[string]any{"code_once": uniqueOver("", "place")}, indexes: [][]string{{"place"}}},
			readerState{fields: code("30"), constraints: map[string]any{"code_once": uniqueOver("", "place")}, indexes: [][]string{{"place"}}},
			nil, []string{alterCode + "NVARCHAR(60) NULL;"}},
		"a decimal with fewer digits": {
			readerState{fields: number("9"), required: []string{"code"}, constraints: once, indexes: index}, readerState{fields: number("5"), required: []string{"code"}, constraints: once, indexes: index},
			nil, []string{dropCode, dropIndex, alterCode + "DECIMAL(5,2) NOT NULL;", addCode, addIndex}},
		"an enum that loses its longest value": {
			readerState{fields: state("open", "closed"), required: []string{"code"}, constraints: once}, readerState{fields: state("open"), required: []string{"code"}, constraints: once},
			[]string{"ALTER TABLE members DROP CONSTRAINT ck_members_code;"},
			[]string{dropCode, alterCode + "NVARCHAR(4) NOT NULL;", "ALTER TABLE members ADD CONSTRAINT ck_members_code CHECK (code COLLATE Latin1_General_100_BIN2 IN ('open') AND code NOT LIKE '% ');", addCode}},
		"required under a unique constraint": {
			readerState{fields: code("40"), constraints: once}, readerState{fields: code("40"), required: []string{"code"}, constraints: once},
			nil, []string{dropFilter, alterCode + "NVARCHAR(80) NOT NULL;", addCode}},
		"required under a plain index": {
			readerState{fields: code("40"), indexes: index}, readerState{fields: code("40"), required: []string{"code"}, indexes: index},
			nil, []string{dropIndex, alterCode + "NVARCHAR(80) NOT NULL;", addIndex}},
		"required, read by a condition": {
			readerState{fields: code("40"), required: []string{"code"}, constraints: atDesk}, readerState{fields: code("40"), required: all, constraints: atDesk},
			nil, []string{dropFilter, alterPlace + "NVARCHAR(20) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code) WHERE (place = 'desk');"}},
		"required, in a key with a condition": {
			readerState{fields: code("40"), required: []string{"place"}, constraints: atDesk}, readerState{fields: code("40"), required: all, constraints: atDesk},
			nil, []string{dropFilter, alterCode + "NVARCHAR(80) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code) WHERE (place = 'desk');"}},
		"two fields of one key": {
			readerState{fields: code("40"), constraints: both, indexes: [][]string{{"code", "place"}}}, readerState{fields: code("40"), required: all, constraints: both, indexes: [][]string{{"code", "place"}}},
			nil, []string{dropFilter, "DROP INDEX ix_members_code_place ON members;", alterCode + "NVARCHAR(80) NOT NULL;", alterPlace + "NVARCHAR(20) NOT NULL;",
				"ALTER TABLE members ADD CONSTRAINT code_once UNIQUE (code, place);", "CREATE INDEX ix_members_code_place ON members (code, place);"}},
		"one of two fields of a key": {
			readerState{fields: code("40"), constraints: both}, readerState{fields: code("40"), required: []string{"code"}, constraints: both},
			nil, []string{dropFilter, alterCode + "NVARCHAR(80) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code, place) WHERE code IS NOT NULL AND place IS NOT NULL;"}},
		"wider and required": {
			readerState{fields: code("40"), constraints: once}, readerState{fields: code("50"), required: []string{"code"}, constraints: once},
			[]string{dropFilter, alterCode + "NVARCHAR(100) NULL;", addFilter}, []string{dropFilter, alterCode + "NVARCHAR(100) NOT NULL;", addCode}},
		"required, with a new unique constraint and a new index": {
			readerState{fields: code("40")}, readerState{fields: code("40"), required: []string{"code"}, constraints: once, indexes: index},
			[]string{addFilter, addIndex}, []string{dropFilter, dropIndex, alterCode + "NVARCHAR(80) NOT NULL;", addCode, addIndex}},
		"required, and the constraint and the index go": {
			readerState{fields: code("40"), constraints: once, indexes: index}, readerState{fields: code("40"), required: []string{"code"}},
			[]string{dropFilter, dropIndex}, []string{alterCode + "NVARCHAR(80) NOT NULL;"}},
		"optional under a unique constraint": {
			readerState{fields: code("40"), required: []string{"code"}, constraints: once}, readerState{fields: code("40"), constraints: once},
			[]string{dropCode, alterCode + "NVARCHAR(80) NULL;", addFilter}, nil},
		"optional under a plain index": {
			readerState{fields: code("40"), required: []string{"code"}, indexes: index}, readerState{fields: code("40"), indexes: index},
			[]string{alterCode + "NVARCHAR(80) NULL;"}, nil},
		"optional, read by a condition": {
			readerState{fields: code("40"), required: all, constraints: atDesk}, readerState{fields: code("40"), required: []string{"code"}, constraints: atDesk},
			[]string{dropFilter, alterPlace + "NVARCHAR(20) NULL;", "CREATE UNIQUE INDEX code_once ON members (code) WHERE (place = 'desk');"}, nil},
		"optional, in a key with a condition": {
			readerState{fields: code("40"), required: all, constraints: atDesk}, readerState{fields: code("40"), required: []string{"place"}, constraints: atDesk},
			[]string{dropFilter, alterCode + "NVARCHAR(80) NULL;", "CREATE UNIQUE INDEX code_once ON members (code) WHERE (place = 'desk') AND code IS NOT NULL;"}, nil},
		"optional beside an optional field of the key": {
			readerState{fields: code("40"), required: []string{"code"}, constraints: both}, readerState{fields: code("40"), constraints: both},
			[]string{alterCode + "NVARCHAR(80) NULL;"}, nil},
		"optional, and the condition that reads it goes": {
			readerState{fields: code("40"), required: all, constraints: atDesk}, readerState{fields: code("40"), required: []string{"code"}},
			[]string{dropFilter, alterPlace + "NVARCHAR(20) NULL;"}, nil},
		"optional and narrower": {
			readerState{fields: code("40"), required: []string{"code"}, constraints: once}, readerState{fields: code("30"), constraints: once},
			[]string{dropCode, alterCode + "NVARCHAR(80) NULL;", addFilter}, []string{dropFilter, alterCode + "NVARCHAR(60) NULL;", addFilter}},
		"one field required, the other optional": {
			readerState{fields: code("40"), required: []string{"code"}, constraints: both}, readerState{fields: code("40"), required: []string{"place"}, constraints: both},
			[]string{alterCode + "NVARCHAR(80) NULL;"},
			[]string{dropFilter, alterPlace + "NVARCHAR(20) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code, place) WHERE code IS NOT NULL AND place IS NOT NULL;"}},
	} {
		resp, expand, contract := readerChange(t, "sqlserver", c.from, c.to)
		if errs := errorsOf(resp); len(errs) > 0 || !slices.Equal(expand, c.expand) || !slices.Equal(contract, c.contract) {
			t.Errorf("%s: %v\nexpand\n%s\nwant\n%s\ncontract\n%s\nwant\n%s", name, errs, strings.Join(expand, "\n"), strings.Join(c.expand, "\n"), strings.Join(contract, "\n"), strings.Join(c.contract, "\n"))
			continue
		}
		if next, _, _ := readerRun(t, "sqlserver", file(resp, SnapshotName), c.to, true); len(next.Files) != 1 {
			t.Errorf("%s: the run after it writes a migration: %v", name, next.Files)
		}
	}
}

// TestDifferReadColumnDropped drops a unique constraint in the form that the
// table has after its field became required, or optional.
func TestDifferReadColumnDropped(t *testing.T) {
	fields := map[string]any{"code": textField("40")}
	once := map[string]any{"code_once": uniqueOver("", "code")}
	required := readerState{fields: fields, required: []string{"code"}, constraints: once}
	optional := readerState{fields: fields, constraints: once}
	for name, c := range map[string]struct {
		from, to readerState
		add      string // the form that the change gives the constraint
		drop     string
	}{
		"it became required": {optional, required, addCode, dropCode},
		"it became optional": {required, optional, addFilter, dropFilter},
	} {
		resp, expand, contract := readerChange(t, "sqlserver", c.from, c.to)
		if last := append(expand, contract...); len(last) == 0 || last[len(last)-1] != c.add {
			t.Errorf("%s: the last statement is not %s:\n%s", name, c.add, strings.Join(last, "\n"))
		}
		gone := c.to
		gone.constraints = nil
		if _, expand, _ := readerRun(t, "sqlserver", file(resp, SnapshotName), gone, true); !slices.Equal(expand, []string{c.drop}) {
			t.Errorf("%s: want %s, got\n%s", name, c.drop, strings.Join(expand, "\n"))
		}
	}
}

// TestDifferReadColumnByKey reports a narrower column that a primary key or a
// foreign key reads. A key of another table can name it, so a person writes
// that change. NOT NULL under a foreign key is a step as each other.
func TestDifferReadColumnByKey(t *testing.T) {
	branch := func(target string) map[string]any {
		return map[string]any{"branch": map[string]any{"target": target, "kind": "many-to-one", "via": "code", "onDelete": "restrict"}}
	}
	once := map[string]any{"code_once": uniqueOver("", "code")}
	key := func(maxLength string) readerState {
		return readerState{fields: map[string]any{"code": textField(maxLength)}, required: []string{"code"}, primaryKey: "code", relations: map[string]any{}}
	}
	foreign := func(maxLength, target string, required ...string) readerState {
		return readerState{fields: map[string]any{"code": textField(maxLength)}, required: required, constraints: once, relations: branch(target)}
	}
	for name, c := range map[string]struct {
		from, to readerState
		what     string // what the error names
		contract []string
	}{
		"narrower under the primary key":  {key("40"), key("30"), "the primary key", nil},
		"narrower under a foreign key":    {foreign("40", "Book"), foreign("30", "Book"), "the foreign key fk_members_code", nil},
		"required under a foreign key":    {foreign("40", "Book"), foreign("40", "Book", "code"), "", []string{dropFilter, alterCode + "NVARCHAR(80) NOT NULL;", addCode}},
		"narrower, the key is elsewhere":  {foreign("40", "other#/entities/Branch"), foreign("30", "other#/entities/Branch"), "", []string{dropFilter, alterCode + "NVARCHAR(60) NULL;", addFilter}},
		"narrower, and the key goes away": {foreign("40", "Book"), readerState{fields: map[string]any{"code": textField("30")}, constraints: once, relations: map[string]any{}}, "", []string{dropFilter, alterCode + "NVARCHAR(60) NULL;", addFilter}},
	} {
		resp, _, contract := readerChange(t, "sqlserver", c.from, c.to)
		errs := errorsOf(resp)
		if !slices.Equal(contract, c.contract) {
			t.Errorf("%s: contract\n%s\nwant\n%s", name, strings.Join(contract, "\n"), strings.Join(c.contract, "\n"))
		}
		if c.what == "" && len(errs) > 0 || c.what != "" && (len(errs) != 1 || errs[0].Path != "/entities/Member/properties/code" || !strings.Contains(errs[0].Message, "while "+c.what+" reads it")) {
			t.Errorf("%s: want an error that names %q: %v", name, c.what, errs)
		}
	}
}

// TestDifferReadColumnEncrypted leaves a unique constraint over the hash of an
// encrypted field to a person, with a warning, unless a plain field beside it
// makes the contract file drop the constraint.
func TestDifferReadColumnEncrypted(t *testing.T) {
	note := map[string]any{"type": "string", "maxLength": json.Number("20"), "atRest": "encrypted", "lookup": "hash"}
	fields := map[string]any{"code": textField("40"), "note": note}
	mixed := map[string]any{"code_once": uniqueOver("", "code", "note")}
	const warns = "sqlserver refuses that step while a unique constraint reads the column"
	resp, _, contract := readerChange(t, "sqlserver", readerState{fields: fields, constraints: mixed}, readerState{fields: fields, required: []string{"code", "note"}, constraints: mixed})
	want := []string{dropFilter, alterCode + "NVARCHAR(80) NOT NULL;", "ALTER TABLE members ALTER COLUMN note VARBINARY(MAX) NOT NULL;", "ALTER TABLE members ALTER COLUMN note_hash CHAR(64) NOT NULL;", "ALTER TABLE members ADD CONSTRAINT code_once UNIQUE (code, note_hash);"}
	if !slices.Equal(contract, want) || messages(resp, warns) != 0 {
		t.Errorf("a plain field beside it: %v\n%s\nwant\n%s", resp.Diagnostics, strings.Join(contract, "\n"), strings.Join(want, "\n"))
	}
	resp, _, contract = readerChange(t, "sqlserver", readerState{fields: fields, constraints: mixed}, readerState{fields: fields, required: []string{"note"}, constraints: mixed})
	if !slices.Equal(contract, want[2:4]) || messages(resp, warns) != 1 {
		t.Errorf("only the encrypted field: %v\n%s", resp.Diagnostics, strings.Join(contract, "\n"))
	}
	// The expand file leaves the constraint of an encrypted field that becomes
	// optional, so the contract file drops a constraint and not an index.
	shorter := map[string]any{"code": textField("30"), "note": note}
	resp, _, contract = readerChange(t, "sqlserver", readerState{fields: fields, required: []string{"code", "note"}, constraints: mixed}, readerState{fields: shorter, required: []string{"code"}, constraints: mixed})
	want = []string{dropCode, alterCode + "NVARCHAR(60) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code, note_hash) WHERE code IS NOT NULL AND note_hash IS NOT NULL;"}
	if len(errorsOf(resp)) > 0 || !slices.Equal(contract, want) {
		t.Errorf("a narrower field beside an encrypted one that becomes optional: %v\n%s\nwant\n%s", resp.Diagnostics, strings.Join(contract, "\n"), strings.Join(want, "\n"))
	}
}

// TestDifferReadColumnOlderText writes a condition with every letter once, when
// a column that it reads becomes required in the same run (ADR-267).
func TestDifferReadColumnOlderText(t *testing.T) {
	fields := map[string]any{"code": textField("40"), "place": textField("10")}
	atHall := map[string]any{"code_once": uniqueOver(`place == "główna"`, "code")}
	first, _, _ := readerRun(t, "sqlserver", "", readerState{fields: fields, required: []string{"code"}, constraints: atHall}, true)
	older := strings.Replace(file(first, SnapshotName), "unicodeText: true\n", "", 1)
	resp, expand, contract := readerRun(t, "sqlserver", older, readerState{fields: fields, required: []string{"code", "place"}, constraints: atHall}, true)
	want := []string{dropFilter, alterPlace + "NVARCHAR(20) NOT NULL;", "CREATE UNIQUE INDEX code_once ON members (code) WHERE (place = N'główna');"}
	if len(expand) > 0 || !slices.Equal(contract, want) || messages(resp, "writes the constraint again in the contract file") != 1 {
		t.Errorf("%v\nexpand\n%s\ncontract\n%s\nwant\n%s", resp.Diagnostics, strings.Join(expand, "\n"), strings.Join(contract, "\n"), strings.Join(want, "\n"))
	}
}

// TestDifferReadColumnDialects changes the column alone on the other dialects,
// which take the step while a key reads the column.
func TestDifferReadColumnDialects(t *testing.T) {
	once := map[string]any{"code_once": uniqueOver("", "code")}
	state := func(maxLength string, required ...string) readerState {
		return readerState{fields: map[string]any{"code": textField(maxLength)}, required: required, constraints: once, indexes: [][]string{{"code"}}}
	}
	for _, dialect := range []string{"postgresql", "mariadb", "oracle"} {
		for name, c := range map[string][2]readerState{
			"required": {state("40"), state("40", "code")},
			"optional": {state("40", "code"), state("40")},
			"narrower": {state("40"), state("30")},
		} {
			resp, expand, contract := readerChange(t, dialect, c[0], c[1])
			if all := append(expand, contract...); len(errorsOf(resp)) > 0 || len(all) != 1 {
				t.Errorf("%s, %s: want one statement: %v\n%s", dialect, name, resp.Diagnostics, strings.Join(all, "\n"))
			}
		}
	}
}
