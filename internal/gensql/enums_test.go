package gensql

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/typerows"
)

// shelfField gives the books of the example a field of its own.
func shelfField(r *Request, field map[string]any) *Request {
	bookProps(r.Specification["entities"].(map[string]any))["shelfLevel"] = field
	return r
}

// afterField is the next run, with the field now, on a table that the
// generator made with the field before.
func afterField(t *testing.T, dialect string, before, now map[string]any, edit func(snapshot string) string) Response {
	t.Helper()
	first := shelfField(request(t, dialect), before)
	snap := file(Generate(first), SnapshotName)
	if snap == "" {
		t.Fatalf("%s: no first migration: %v", dialect, Generate(first).Diagnostics)
	}
	if edit != nil {
		snap = edit(snap)
	}
	r := shelfField(request(t, dialect, File{Path: SnapshotName, Content: snap}, File{Path: "0001_expand.sql", Content: "..."}), now)
	r.Implementations[0].Settings = map[string]any{"destructive": true}
	return Generate(r)
}

// withoutChecks is a snapshot of a generator that wrote no such check.
func withoutChecks(snapshot string) string {
	var out []string
	skip := false
	for _, l := range strings.Split(snapshot, "\n") {
		if skip = l == "valueChecks:" || skip && strings.HasPrefix(l, " "); !skip {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func numbers(ns ...string) []any {
	var out []any
	for _, n := range ns {
		out = append(out, json.Number(n))
	}
	return out
}

func int32Enum(ns ...string) map[string]any {
	return map[string]any{"type": "integer", "format": "int32", "enum": numbers(ns...)}
}

// statements are the lines of the migration that name the field's column.
func statements(sql string) string {
	var out []string
	for _, l := range strings.Split(sql, "\n") {
		if strings.Contains(l, "shelf_level") && !strings.HasPrefix(l, "-- ") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

const (
	shelfDrop = "ALTER TABLE books DROP CONSTRAINT ck_books_shelf_level;"
	shelfAdd  = "ALTER TABLE books ADD CONSTRAINT ck_books_shelf_level CHECK ("
)

// TestDifferTypedEnum puts each change of an enum that is not text of its own
// row into the file it belongs in: what lets more values in is an expand
// step, and what refuses a value that the table took is a contract step.
func TestDifferTypedEnum(t *testing.T) {
	plain := map[string]any{"type": "integer", "format": "int32"}
	price := func(precision string, values ...any) map[string]any {
		return map[string]any{"type": "string", "format": "decimal", "precision": json.Number(precision), "scale": json.Number("2"), "enum": values}
	}
	big := func(ns ...string) map[string]any {
		return map[string]any{"type": "integer", "format": "uint64", "enum": numbers(ns...)}
	}
	for name, c := range map[string]struct {
		before, now      map[string]any
		edit             func(string) string
		expand, contract []string
		warns            string
	}{
		"nothing changed":   {before: int32Enum("1", "2"), now: int32Enum("1", "2")},
		"a value added":     {before: int32Enum("1", "2"), now: int32Enum("1", "2", "3"), expand: []string{shelfDrop, shelfAdd + "shelf_level IN (1, 2, 3));"}},
		"a value removed":   {before: int32Enum("1", "2"), now: int32Enum("1"), contract: []string{shelfDrop, shelfAdd + "shelf_level IN (1));"}},
		"one for another":   {before: int32Enum("1", "2"), now: int32Enum("1", "3"), expand: []string{shelfDrop, shelfAdd + "(shelf_level IN (1, 2)) OR (shelf_level IN (1, 3)));"}, contract: []string{shelfDrop, shelfAdd + "shelf_level IN (1, 3));"}},
		"the enum is new":   {before: plain, now: int32Enum("1"), contract: []string{shelfAdd + "shelf_level IN (1));"}},
		"the enum is gone":  {before: int32Enum("1"), now: plain, expand: []string{shelfDrop}},
		"no check recorded": {before: int32Enum("1"), now: int32Enum("1", "2"), edit: withoutChecks, contract: []string{shelfAdd + "shelf_level IN (1, 2));"}, warns: "records no check of the values of shelf_level"},
		"another form recorded": {before: int32Enum("1"), now: int32Enum("1", "2"), edit: func(s string) string { return strings.Replace(s, "shelf_level IN (1)", "shelf_level = 1", 1) },
			expand: []string{shelfDrop, shelfAdd + "(shelf_level = 1) OR (shelf_level IN (1, 2)));"}, contract: []string{shelfDrop, shelfAdd + "shelf_level IN (1, 2));"}, warns: "another form"},
		"one value in two forms": {before: price("5", "1.5"), now: price("5", "1.50")},
		"a wider column": {before: price("5", "1.5"), now: price("9", "1.5", "1000"),
			expand: []string{shelfDrop, "ALTER TABLE books ALTER COLUMN shelf_level TYPE NUMERIC(9,2);", shelfAdd + "shelf_level IN (1.5, 1000));"}},
		"a narrower column": {before: price("9", "1.5", "1000"), now: price("5", "1.5"),
			contract: []string{shelfDrop, "ALTER TABLE books ALTER COLUMN shelf_level TYPE NUMERIC(5,2);", shelfAdd + "shelf_level IN (1.5));"}},
		"a number wider than int64": {before: big("18446744073709551615"), now: big("18446744073709551615", "7"),
			expand: []string{shelfDrop, shelfAdd + "shelf_level IN (18446744073709551615, 7));"}},
	} {
		resp := afterField(t, "postgresql", c.before, c.now, c.edit)
		if errs := errorsOf(resp); len(errs) > 0 {
			t.Errorf("%s: %v", name, errs)
			continue
		}
		expand, contract := "", ""
		for _, f := range resp.Files {
			switch {
			case strings.HasSuffix(f.Path, "_expand.sql"):
				expand = statements(f.Content)
			case strings.HasSuffix(f.Path, "_contract.sql"):
				contract = statements(f.Content)
			}
		}
		if want := strings.Join(c.expand, "\n"); expand != want {
			t.Errorf("%s: the expand file has\n%s\nwant\n%s", name, expand, want)
		}
		if want := strings.Join(c.contract, "\n"); contract != want {
			t.Errorf("%s: the contract file has\n%s\nwant\n%s", name, contract, want)
		}
		warned := ""
		for _, d := range resp.Diagnostics {
			warned += d.Message + "\n"
		}
		if (c.warns == "") != (warned == "") || !strings.Contains(warned, c.warns) {
			t.Errorf("%s: warnings %q, want %q", name, warned, c.warns)
		}
	}
}

// TestDifferTypedEnumOracleBoolean drops the check that the row of a boolean
// has on Oracle before it adds the one with the values, and gives the row's
// check back when the enum goes.
func TestDifferTypedEnumOracleBoolean(t *testing.T) {
	enum, plain := map[string]any{"type": "boolean", "enum": []any{true}}, map[string]any{"type": "boolean"}
	both := shelfAdd + "(shelf_level IN (0, 1)) AND shelf_level IN (1));"
	resp := afterField(t, "oracle", enum, enum, withoutChecks)
	if got := statements(file(resp, "0002_contract.sql")); got != shelfDrop+"\n"+both {
		t.Errorf("an older table: %q %v", got, resp.Diagnostics)
	}
	resp = afterField(t, "oracle", enum, plain, nil)
	if got := statements(file(resp, "0002_expand.sql")); got != shelfDrop+"\n"+shelfAdd+"shelf_level IN (0, 1));" {
		t.Errorf("the enum is gone: %q %v", got, resp.Diagnostics)
	}
}

// TestSinglePrecision holds the types that an override can give a number and
// that do not hold 0.1 as the check writes it.
func TestSinglePrecision(t *testing.T) {
	for _, c := range []struct {
		dialect, typ string
		cannot       bool
	}{
		{"postgresql", "REAL", true}, {"postgresql", "DOUBLE PRECISION", false}, {"postgresql", "FLOAT(53)", false},
		{"sqlserver", "REAL", true}, {"sqlserver", "FLOAT(24)", true}, {"sqlserver", "FLOAT", false}, {"sqlserver", "FLOAT(53)", false},
		{"mariadb", "FLOAT", true}, {"mariadb", "FLOAT(7,4)", true}, {"mariadb", "FLOAT(53)", false}, {"mariadb", "DOUBLE", false}, {"oracle", "BINARY_DOUBLE", false},
	} {
		w := enumWriter{dialect: c.dialect, typ: c.typ, column: columnKind(c.typ), shape: typerows.Shape{Type: "number"}}
		if l, wrong, cannot := w.literal("0.1"); (cannot != "") != c.cannot || (l == "") != c.cannot || wrong != "" {
			t.Errorf("%s %s: %q, %q, %q", c.dialect, c.typ, l, wrong, cannot)
		}
		precision := 5
		w.shape, w.scale = typerows.Shape{Type: "string", Format: "decimal", Precision: &precision}, 2
		if l, wrong, cannot := w.literal("0.1"); (cannot != "") != c.cannot || (l == "") != c.cannot || wrong != "" {
			t.Errorf("a decimal in %s %s: %q, %q, %q", c.dialect, c.typ, l, wrong, cannot)
		}
	}
}

// TestDifferTypedEnumDefault sets the default of an older table to the form
// that the new check takes, before the check is there.
func TestDifferTypedEnumDefault(t *testing.T) {
	at := map[string]any{"type": "string", "format": "date-time", "enum": []any{"2026-07-01T00:00:00Z"}, "default": "2026-07-01T00:00:00Z"}
	for dialect, want := range map[string]string{
		"mariadb":    "ALTER TABLE books ALTER COLUMN shelf_level SET DEFAULT '2026-07-01T00:00:00.000000000Z';",
		"postgresql": "ALTER TABLE books ALTER COLUMN shelf_level SET DEFAULT TIMESTAMP WITH TIME ZONE '2026-07-01 00:00:00+00';",
		"oracle":     "ALTER TABLE books MODIFY (shelf_level DEFAULT TIMESTAMP '2026-07-01 00:00:00 +00:00');",
		"sqlserver":  "",
	} {
		resp := afterField(t, dialect, at, at, withoutChecks)
		if got := statements(file(resp, "0002_expand.sql")); got != want {
			t.Errorf("%s: the expand file has %q, want %q; %v", dialect, got, want, resp.Diagnostics)
		}
		if again := afterField(t, dialect, at, at, nil); file(again, "0002_expand.sql")+file(again, "0002_contract.sql") != "" {
			t.Errorf("%s: a second run writes a migration: %v", dialect, again.Files)
		}
	}
}

// TestTypedEnumLiterals writes a value as a literal of its column on each
// dialect, and says why it cannot.
func TestTypedEnumLiterals(t *testing.T) {
	text := func(format, value string) map[string]any {
		return map[string]any{"type": "string", "format": format, "enum": []any{value}}
	}
	number := func(value string) map[string]any {
		return map[string]any{"type": "number", "format": "double", "enum": numbers(value)}
	}
	for _, c := range []struct {
		dialect string
		field   map[string]any
		want    string // in the migration
		says    string // in a diagnostic
	}{
		{"sqlserver", number("0.1"), "CHECK (shelf_level IN (1E-01))", ""},
		{"oracle", number("1e3"), "CHECK (shelf_level IN (1000d))", ""},
		{"postgresql", number("-2.5"), "CHECK (shelf_level IN (-2.5))", ""},
		{"oracle", text("uuid", "0B0E7F0A-1C1D-4E2F-8A3B-4C5D6E7F8A9B"), "CHECK (shelf_level IN ('0b0e7f0a-1c1d-4e2f-8a3b-4c5d6e7f8a9b'))", ""},
		{"oracle", text("duration", "P1W"), "CHECK (shelf_level IN (INTERVAL '7 00:00:00' DAY TO SECOND))", ""},
		{"oracle", text("duration", "P100D"), "shelf_level INTERVAL DAY TO SECOND", "100 days or more"},
		{"oracle", text("duration", "PT0.5S"), "shelf_level INTERVAL DAY TO SECOND", "fraction of a second"},
		{"postgresql", text("duration", "P1M"), "shelf_level INTERVAL", "no fixed length"},
		{"mariadb", text("duration", "P1M"), "IN ('P1M'))", ""},
		{"mariadb", text("time", "09:00:00.0"), "CHECK (shelf_level IN (TIME '09:00:00.0'))", ""},
		{"mariadb", text("time", "09:00:00.5"), "shelf_level TIME", "whole seconds"},
		{"postgresql", text("time", "09:00:00.5"), "CHECK (shelf_level IN (TIME '09:00:00.5'))", ""},
		{"postgresql", text("date-time", "2026-01-01T00:00:00.0000001Z"), "shelf_level TIMESTAMP WITH TIME ZONE", "holds 6 digits"},
		{"sqlserver", text("date-time", "2026-01-01T00:00:00.0000001Z"), "IN ('2026-01-01T00:00:00.0000001Z'))", ""},
		{"oracle", text("byte", "AQI="), "shelf_level BLOB", "does not compare a BLOB column"},
		{"postgresql", text("binary", "AQI="), "shelf_level BYTEA", "format binary"},
		{"postgresql", text("duration", "P"), "", "not an ISO 8601 duration"},
		{"postgresql", text("duration", "PT"), "", "not an ISO 8601 duration"},
		{"postgresql", text("duration", "P1DT"), "", "not an ISO 8601 duration"},
		{"postgresql", text("date-time", "2026-01-01T00:00:00"), "", "not a date-time with its offset"},
		{"postgresql", text("int64", "9223372036854775808"), "", "not an int64"},
		{"postgresql", text("uint64", "-1"), "", "not an uint64"},
		{"postgresql", text("byte", "AQ"), "", "not base64"},
		{"postgresql", int32Enum("1.5"), "", "not an int32"},
	} {
		resp := Generate(shelfField(request(t, c.dialect), c.field))
		sql := statements(file(resp, "0001_expand.sql"))
		if c.want == "" && sql != "" || !strings.Contains(sql, c.want) {
			t.Errorf("%s %v: %q, want %q", c.dialect, c.field, sql, c.want)
		}
		says := ""
		for _, d := range resp.Diagnostics {
			if strings.HasSuffix(d.Path, "/shelfLevel") {
				says += d.Message + "\n"
			}
		}
		if (c.says == "") != (says == "") || !strings.Contains(says, c.says) {
			t.Errorf("%s %v: says %q, want %q", c.dialect, c.field, says, c.says)
		}
		if c.says != "" && strings.Contains(sql, "ck_books_shelf_level") {
			t.Errorf("%s %v: a check that the diagnostic denies: %s", c.dialect, c.field, sql)
		}
	}
}

// TestTypedEnumEncrypted says that the database cannot check a ciphertext.
func TestTypedEnumEncrypted(t *testing.T) {
	field := int32Enum("1", "2")
	field["atRest"] = "encrypted"
	resp := Generate(shelfField(request(t, "postgresql"), field))
	if sql := file(resp, "0001_expand.sql"); strings.Contains(sql, "ck_books_shelf_level") || len(resp.Diagnostics) != 1 || !strings.Contains(resp.Diagnostics[0].Message, "holds the ciphertext") {
		t.Errorf("want no check and one warning: %v", resp.Diagnostics)
	}
}
