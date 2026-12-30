package gensql

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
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
		{"mariadb", text("time", "09:00:00.0"), "CHECK (shelf_level IN (TIME '09:00:00'))", ""},
		{"mariadb", text("time", "09:00:00.5"), "shelf_level TIME", "whole seconds"},
		{"oracle", text("time", "09:00:00.5"), "shelf_level INTERVAL DAY(0) TO SECOND(0)", "whole seconds"},
		{"postgresql", text("time", "09:00:00.5"), "CHECK (shelf_level IN (TIME '09:00:00.5'))", ""},
		{"postgresql", text("time", "09:00:00.123456"), "CHECK (shelf_level IN (TIME '09:00:00.123456'))", ""},
		{"postgresql", text("time", "09:00:00.1234567"), "shelf_level TIME", "holds 6 digits"},
		{"postgresql", text("time", "09:00:00.12345600"), "CHECK (shelf_level IN (TIME '09:00:00.123456'))", ""},
		{"sqlserver", text("time", "09:00:00.1234567"), "CHECK (shelf_level IN ('09:00:00.1234567'))", ""},
		{"sqlserver", text("time", "09:00:00.12345678"), "shelf_level TIME", "holds 7 digits"},
		{"postgresql", text("duration", "PT0.123456S"), "CHECK (shelf_level IN (INTERVAL 'PT0.123456S'))", ""},
		{"postgresql", text("duration", "PT0.1234567S"), "shelf_level INTERVAL", "holds 6 digits"},
		{"sqlserver", text("duration", "PT0.1234567S"), "IN ('PT0.1234567S')", ""},
		{"postgresql", text("date-time", "2026-01-01T00:00:00.0000001Z"), "shelf_level TIMESTAMP WITH TIME ZONE", "holds 6 digits"},
		{"sqlserver", text("date-time", "2026-01-01T00:00:00.0000001Z"), "IN ('2026-01-01T00:00:00.0000001Z'))", ""},
		{"sqlserver", text("date-time", "2026-01-01T00:00:00.12345670001Z"), "shelf_level DATETIMEOFFSET", "holds 7 digits"},
		{"oracle", text("date-time", "2026-01-01T00:00:00.1234567Z"), "shelf_level TIMESTAMP WITH TIME ZONE", "holds 6 digits"},
		{"mariadb", text("date-time", "2026-01-01T00:00:00.123456789Z"), "IN ('2026-01-01T00:00:00.123456789Z'))", ""},
		{"mariadb", text("date-time", "2026-01-01T00:00:00.1234567891Z"), "shelf_level VARCHAR", "holds 9 digits"},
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

// TestTypedEnumOverride gives the format another column type in an override of
// the project: a type that this version writes no literal for gets a warning
// and no check, and a precision in the type says how many digits of a second
// the column holds.
func TestTypedEnumOverride(t *testing.T) {
	for _, c := range []struct {
		dialect, format, typ, value string
		check, says                 string
	}{
		{"postgresql", "date", "TIMESTAMP", "2026-01-31", "", "postgresql has no comparison of a TIMESTAMP column with a value in a check constraint that this version writes"},
		{"postgresql", "date-time", "TIMESTAMP", "2026-01-31T09:00:00Z", "", "the form of an instant in a TIMESTAMP column on postgresql is not one that this version writes"},
		{"mariadb", "date-time", "DATETIME(6)", "2026-01-31T09:00:00Z", "", "the form of an instant in a DATETIME(6) column on mariadb is not one that this version writes"},
		{"postgresql", "time", "TIME(3)", "09:00:00.123", "shelf_level IN (TIME '09:00:00.123')", ""},
		{"postgresql", "time", "TIME(3)", "09:00:00.1234", "", "holds 3 digits"},
		{"postgresql", "time", "TIME(9)", "09:00:00.1234567", "", "holds 6 digits"},
		{"postgresql", "duration", "INTERVAL(9)", "PT0.1234567S", "", "holds 6 digits"},
		{"mariadb", "time", "TIME(6)", "09:00:00.5", "shelf_level IN (TIME '09:00:00.5')", ""},
		{"oracle", "time", "INTERVAL DAY(0) TO SECOND(3)", "09:00:00.5", "shelf_level IN (INTERVAL '0 09:00:00.5' DAY TO SECOND(9))", ""},
		{"oracle", "time", "INTERVAL DAY(0) TO SECOND", "09:00:00.1234567", "", "holds 6 digits"},
		{"postgresql", "duration", "INTERVAL(0)", "PT0.5S", "", "whole seconds"},
		{"postgresql", "date-time", "TIMESTAMP(0) WITH TIME ZONE", "2026-01-31T09:00:00.5Z", "", "whole seconds"},
		{"oracle", "date-time", "TIMESTAMP(9) WITH TIME ZONE", "2026-01-31T09:00:00.123456789Z", "shelf_level IN (TIMESTAMP '2026-01-31 09:00:00.123456789 +00:00')", ""},
		{"mariadb", "time", "VARCHAR(20)", "09:00:00.5", "IN ('09:00:00.5')", ""},
	} {
		r := shelfField(request(t, c.dialect), map[string]any{"type": "string", "format": c.format, "enum": []any{c.value}})
		overrideRows(t, r, c.dialect, func(row map[string]any) {
			if row["format"] == c.format {
				row["render"] = c.typ
			}
		})
		resp := Generate(r)
		sql, says := statements(file(resp, "0001_expand.sql")), ""
		for _, d := range resp.Diagnostics {
			if strings.HasSuffix(d.Path, "/shelfLevel") {
				says += d.Message + "\n"
			}
		}
		if !strings.Contains(sql, "shelf_level "+c.typ) || !strings.Contains(sql, c.check) || strings.Contains(sql, "ck_books_shelf_level") != (c.check != "") {
			t.Errorf("%s %s %s: %q, want the check %q", c.dialect, c.typ, c.value, sql, c.check)
		}
		if (c.says == "") != (says == "") || !strings.Contains(says, c.says) {
			t.Errorf("%s %s %s: says %q, want %q", c.dialect, c.typ, c.value, says, c.says)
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

// TestStringEnumEncrypted says the same for an enum of plain strings, in the
// field and by reference, on each dialect.
func TestStringEnumEncrypted(t *testing.T) {
	for _, dialect := range []string{"postgresql", "sqlserver", "oracle", "mariadb"} {
		for name, field := range map[string]map[string]any{
			"in the field": {"type": "string", "enum": []any{"low", "high"}, "atRest": "encrypted"},
			"by reference": {"$ref": "#/enums/LoanStatus", "atRest": "encrypted"},
		} {
			resp := Generate(shelfField(request(t, dialect), field))
			says := ""
			for _, d := range resp.Diagnostics {
				if strings.HasSuffix(d.Path, "/shelfLevel") {
					says += d.Severity + ": " + d.Message + "\n"
				}
			}
			if sql := file(resp, "0001_expand.sql"); sql == "" || strings.Contains(sql, "ck_books_shelf_level") || strings.Count(says, "\n") != 1 || !strings.HasPrefix(says, "warning: ") || !strings.Contains(says, "holds the ciphertext") {
				t.Errorf("%s, an enum %s: want no check and one warning: %q", dialect, name, says)
			}
		}
	}
}

// TestDifferStringEnumNew gives a plain string field an enum. The version that
// runs can write a value outside the list, so the check is a contract step.
func TestDifferStringEnumNew(t *testing.T) {
	plain := map[string]any{"type": "string", "maxLength": json.Number("4")}
	enum := map[string]any{"type": "string", "maxLength": json.Number("4"), "enum": []any{"low", "high"}}
	for _, dialect := range []string{"postgresql", "sqlserver", "oracle", "mariadb"} {
		resp := afterField(t, dialect, plain, enum, nil)
		expand, contract := "", ""
		for _, f := range resp.Files {
			switch {
			case strings.HasSuffix(f.Path, "_expand.sql"):
				expand = statements(f.Content)
			case strings.HasSuffix(f.Path, "_contract.sql"):
				contract = statements(f.Content)
			}
		}
		if dialect == "sqlserver" {
			// The text had two byte-pairs for each character (ADR-271).
			narrower, ok := strings.CutPrefix(contract, "ALTER TABLE books ALTER COLUMN shelf_level NVARCHAR(4) NULL;\n")
			if !ok {
				t.Errorf("%s: the column gets the width of the enum first: %q", dialect, contract)
			}
			contract = narrower
		}
		if len(errorsOf(resp)) > 0 || expand != "" || !strings.HasPrefix(contract, shelfAdd) || strings.Contains(contract, "\n") {
			t.Errorf("%s: want the check in the contract file only: expand %q, contract %q, %v", dialect, expand, contract, resp.Diagnostics)
		}
		// The way back lets more values in.
		resp = afterField(t, dialect, enum, plain, nil)
		if got := statements(file(resp, "0002_expand.sql")); got == "" || strings.Contains(got, "ADD CONSTRAINT") || file(resp, "0003_contract.sql") != "" {
			t.Errorf("%s: the enum is gone: %q %v", dialect, got, resp.Diagnostics)
		}
	}
}

// TestDateTimeDefault writes the default of a date-time that is no enum as each
// other value of the column is. Oracle reads a text by the settings of the
// session, and MariaDB holds an instant as UTC text with nine digits of a second.
func TestDateTimeDefault(t *testing.T) {
	const at = "2026-07-01T07:00:00+07:00"
	for _, c := range []struct {
		dialect, value, typ string
		enum                []any
		want, says          string
	}{
		{dialect: "oracle", value: at, want: "TIMESTAMP WITH TIME ZONE DEFAULT TIMESTAMP '2026-07-01 00:00:00 +00:00'"},
		{dialect: "oracle", value: "2026-07-01T00:00:00.1234567Z", want: "DEFAULT TIMESTAMP '2026-07-01 00:00:00.1234567 +00:00'"},
		{dialect: "oracle", value: "2026-07-01T00:00:00.1234567Z", enum: []any{"2026-07-01T00:00:00.1234567Z"}, want: "DEFAULT TIMESTAMP '2026-07-01 00:00:00.1234567 +00:00'", says: "holds 6 digits"},
		{dialect: "oracle", value: at, typ: "VARCHAR2(40)", want: "DEFAULT '" + at + "'"},
		{dialect: "oracle", value: "2026-07-01", says: "the default of shelfLevel is not a date-time"},
		{dialect: "mariadb", value: at, want: "VARCHAR(35) DEFAULT '2026-07-01T00:00:00.000000000Z'"},
		{dialect: "mariadb", value: at, typ: "DATETIME(6)", want: "DEFAULT '" + at + "'"},
		{dialect: "mariadb", value: "2026-07-01", typ: "DATETIME(6)", want: "DEFAULT '2026-07-01'"},
		{dialect: "mariadb", value: "2026-07-01", says: "the default of shelfLevel is not a date-time"},
		{dialect: "postgresql", value: at, want: "DEFAULT '" + at + "'"},
		{dialect: "sqlserver", value: at, want: "DEFAULT '" + at + "'"},
	} {
		field := map[string]any{"type": "string", "format": "date-time", "default": c.value}
		if c.enum != nil {
			field["enum"] = c.enum
		}
		r := shelfField(request(t, c.dialect), field)
		if c.typ != "" {
			overrideRows(t, r, c.dialect, func(row map[string]any) {
				if row["format"] == "date-time" {
					row["render"] = c.typ
				}
			})
		}
		resp := Generate(r)
		sql, says := statements(file(resp, "0001_expand.sql")), ""
		for _, d := range resp.Diagnostics {
			if strings.HasSuffix(d.Path, "/shelfLevel") {
				says += d.Message + "\n"
			}
		}
		if (sql == "") != (c.want == "") || !strings.Contains(sql, c.want) {
			t.Errorf("%s %s %s: %q, want %q", c.dialect, c.value, c.typ, sql, c.want)
		}
		if (c.says == "") != (says == "") || !strings.Contains(says, c.says) {
			t.Errorf("%s %s %s: says %q, want %q", c.dialect, c.value, c.typ, says, c.says)
		}
	}
}

// withoutInstants is a snapshot of a generator that wrote such a default as
// the design does.
func withoutInstants(snapshot string) string {
	return strings.Replace(snapshot, "instantDefaults: true\n", "", 1)
}

// TestDifferDateTimeDefault sets such a default again in a table of an older
// generator, once, and each step that writes the column again names it.
func TestDifferDateTimeDefault(t *testing.T) {
	field := func(more ...string) map[string]any {
		f := map[string]any{"type": "string", "format": "date-time", "default": "2026-07-01T00:00:00Z"}
		for i := 0; i < len(more); i += 2 {
			f[more[i]] = more[i+1]
		}
		return f
	}
	outside := field()
	outside["enum"] = []any{"2026-08-01T00:00:00Z"}
	const maria = "ALTER TABLE books ALTER COLUMN shelf_level SET DEFAULT '2026-07-01T00:00:00.000000000Z';"
	const modify = "ALTER TABLE books MODIFY shelf_level VARCHAR(35) DEFAULT '2026-07-01T00:00:00.000000000Z'"
	const oracle = "ALTER TABLE books MODIFY (shelf_level DEFAULT TIMESTAMP '2026-07-01 00:00:00 +00:00');"
	require := func(r *Request, required bool) {
		if !required {
			return
		}
		book := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)
		book["required"] = append(book["required"].([]any), "shelfLevel")
	}
	for _, c := range []struct {
		name, dialect    string
		field            map[string]any
		was, is          bool // required
		expand, contract string
	}{
		{"nothing changed", "mariadb", field(), true, true, maria, ""},
		{"nothing changed", "oracle", field(), true, true, oracle, ""},
		{"nothing changed", "postgresql", field(), true, true, "", ""},
		{"nothing changed", "sqlserver", field(), true, true, "", ""},
		{"the default has the form already", "mariadb", field("default", "2026-07-01T00:00:00.000000000Z"), true, true, "", ""},
		{"encrypted", "mariadb", field("atRest", "encrypted"), true, true, "", ""},
		{"becomes required", "mariadb", field(), false, true, maria, modify + " NOT NULL;"},
		{"becomes optional", "mariadb", field(), true, false, modify + " NULL;\n" + maria, ""},
		{"a default outside the enum", "mariadb", outside, true, true, maria, ""},
	} {
		first := shelfField(request(t, c.dialect), c.field)
		require(first, c.was)
		resp := Generate(first)
		snap := file(resp, SnapshotName)
		if snap == "" {
			t.Errorf("%s, %s: no first migration: %v", c.dialect, c.name, resp.Diagnostics)
			continue
		}
		again := func(snapshot string) Response {
			r := shelfField(request(t, c.dialect, File{Path: SnapshotName, Content: snapshot}, File{Path: "0001_expand.sql", Content: "..."}), c.field)
			require(r, c.is)
			r.Implementations[0].Settings = map[string]any{"destructive": true}
			return Generate(r)
		}
		resp = again(withoutInstants(snap))
		expand, contract, warned := "", "", 0
		for _, f := range resp.Files {
			switch {
			case strings.HasSuffix(f.Path, "_expand.sql"):
				expand = statements(f.Content)
			case strings.HasSuffix(f.Path, "_contract.sql"):
				contract = statements(f.Content)
			}
		}
		for _, d := range resp.Diagnostics {
			if strings.HasSuffix(d.Path, "/shelfLevel") && strings.Contains(d.Message, "the default of shelf_level") {
				warned++
			}
		}
		if expand != c.expand || contract != c.contract {
			t.Errorf("%s, %s:\nexpand %s\nwant %s\ncontract %s\nwant %s\n%v", c.dialect, c.name, expand, c.expand, contract, c.contract, resp.Diagnostics)
		}
		if (warned == 1) != (c.expand != "") {
			t.Errorf("%s, %s: %d warnings on the default: %v", c.dialect, c.name, warned, resp.Diagnostics)
		}
		// A snapshot of this generator needs no step for the default.
		for _, s := range []string{snap, file(resp, SnapshotName)} {
			next := again(s)
			for _, f := range next.Files {
				if f.Path != SnapshotName && strings.Contains(statements(f.Content), "SET DEFAULT") {
					t.Errorf("%s, %s: the default is set a second time: %s", c.dialect, c.name, f.Content)
				}
			}
		}
	}
}

// TestOracleDefault writes the default of a date, a time and base64 as a literal
// of its column. Oracle reads no such text as the value: it refuses the table, or
// it takes base64 as hexadecimal digits.
func TestOracleDefault(t *testing.T) {
	long := func(n int) string { return base64.StdEncoding.EncodeToString(make([]byte, n)) }
	for _, c := range []struct {
		format, value, typ string
		enum               []any
		want, says         string
	}{
		{format: "date", value: "2026-07-01", want: "DATE DEFAULT DATE '2026-07-01'"},
		{format: "date", value: "2026-07-01", enum: []any{"2026-07-01"}, want: "DATE DEFAULT DATE '2026-07-01'"},
		{format: "date", value: "2026-07-01", enum: []any{"2026-08-01"}, want: "DATE DEFAULT DATE '2026-07-01'"},
		{format: "date", value: "2026-07-01", typ: "VARCHAR2(10)", want: "VARCHAR2(10) DEFAULT '2026-07-01'"},
		{format: "date", value: "2026-02-30", says: "error: the default of shelfLevel is not a date, such as 2026-01-31, so no column of it can hold 2026-02-30"},
		{format: "time", value: "09:00:00", want: "INTERVAL DAY(0) TO SECOND(0) DEFAULT INTERVAL '0 09:00:00' DAY TO SECOND"},
		{format: "time", value: "09:00:00.50", want: "DEFAULT INTERVAL '0 09:00:00.5' DAY TO SECOND(9)"},
		{format: "time", value: "09:00:00.12345678912", want: "DEFAULT INTERVAL '0 09:00:00.123456789' DAY TO SECOND(9)"},
		{format: "time", value: "23:59:59.4", want: "DEFAULT INTERVAL '0 23:59:59.4' DAY TO SECOND(9)"},
		{format: "time", value: "23:59:59.5", says: "error: the default of shelfLevel is 23:59:59.5, which oracle rounds to 24:00:00"},
		{format: "time", value: "23:59:59.5", typ: "INTERVAL DAY(0) TO SECOND(1)", want: "DEFAULT INTERVAL '0 23:59:59.5' DAY TO SECOND(9)"},
		{format: "time", value: "23:59:59.95", typ: "INTERVAL DAY(0) TO SECOND(1)", says: "rounds to 24:00:00"},
		{format: "time", value: "23:59:59.9999999999", typ: "INTERVAL DAY(0) TO SECOND(9)", want: "DEFAULT INTERVAL '0 23:59:59.999999999' DAY TO SECOND(9)"},
		{format: "time", value: "09:00:00.5", enum: []any{"09:00:00.5"}, want: "DEFAULT INTERVAL '0 09:00:00.5' DAY TO SECOND(9)", says: "holds whole seconds"},
		{format: "time", value: "9:00", says: "error: the default of shelfLevel is not a time of day"},
		{format: "byte", value: "AQI=", want: "BLOB DEFAULT HEXTORAW('0102')"},
		{format: "byte", value: "AQI=", enum: []any{"AQI="}, want: "BLOB DEFAULT HEXTORAW('0102')", says: "does not compare a BLOB"},
		{format: "byte", value: "AQI=", typ: "RAW(20)", want: "RAW(20) DEFAULT HEXTORAW('0102')"},
		{format: "byte", value: "AQI=", typ: "CLOB", want: "CLOB DEFAULT 'AQI='"},
		{format: "byte", value: "", want: "BLOB DEFAULT EMPTY_BLOB()"},
		{format: "byte", value: "", typ: "RAW(20)", says: "error: the default of shelfLevel has no bytes, which oracle reads as NULL in a column of type RAW(20)"},
		{format: "byte", value: "", enum: []any{"", "AQI="}, want: "BLOB DEFAULT EMPTY_BLOB()", says: "does not compare a BLOB"},
		{format: "byte", value: long(2000), want: "BLOB DEFAULT HEXTORAW('" + strings.Repeat("0", 4000) + "')"},
		{format: "byte", value: long(2001), says: "error: the default of shelfLevel has 2001 bytes, and a literal of oracle holds 2000 bytes at most"},
		{format: "byte", value: "AQI", says: "error: the default of shelfLevel is not base64"},
		{format: "duration", value: "P7D", want: "INTERVAL DAY TO SECOND DEFAULT 'P7D'"},
	} {
		name := fmt.Sprintf("%s %.40s %s %.40v", c.format, c.value, c.typ, c.enum)
		field := map[string]any{"type": "string", "format": c.format, "default": c.value}
		if c.enum != nil {
			field["enum"] = c.enum
		}
		r := shelfField(request(t, "oracle"), field)
		if c.typ != "" {
			overrideRows(t, r, "oracle", func(row map[string]any) {
				if row["format"] == c.format {
					row["render"] = c.typ
				}
			})
		}
		resp := Generate(r)
		sql, says := statements(file(resp, "0001_expand.sql")), ""
		for _, d := range resp.Diagnostics {
			if strings.HasSuffix(d.Path, "/shelfLevel") {
				says += d.Severity + ": " + d.Message + "\n"
			}
		}
		if (sql == "") != (c.want == "") || !strings.Contains(sql, c.want) {
			t.Errorf("%s: %.200q, want %.200q", name, sql, c.want)
		}
		if (c.says == "") != (says == "") || !strings.Contains(says, c.says) {
			t.Errorf("%s: says %q, want %q", name, says, c.says)
		}
	}
}

// TestDifferOracleDefault sets such a default again, once, in a table whose
// snapshot does not record its form. The record of a date-time says nothing of
// the other formats, since an older generator wrote it beside their text.
func TestDifferOracleDefault(t *testing.T) {
	const sets = "ALTER TABLE books MODIFY (shelf_level DEFAULT "
	without := func(snapshot string) string { return strings.Replace(snapshot, "literalDefaults: true\n", "", 1) }
	instants := func(snapshot string) string {
		return strings.Replace(snapshot, "literalDefaults: true\n", "instantDefaults: true\n", 1)
	}
	field := func(format, value string, enum ...any) map[string]any {
		f := map[string]any{"type": "string", "format": format, "default": value}
		if enum != nil {
			f["enum"] = enum
		}
		return f
	}
	date, clock, hex := field("date", "2026-07-01"), field("time", "09:00:00"), field("byte", "ABCD")
	dates := field("date", "2026-07-01", "2026-07-01", "2026-08-01")
	for _, c := range []struct {
		name          string
		before, after map[string]any
		edit          func(string) string
		expand        string
		warned        bool
	}{
		{"a date", date, date, without, sets + "DATE '2026-07-01');", true},
		{"a date beside a date-time of the older generator", date, date, instants, sets + "DATE '2026-07-01');", true},
		{"a time", clock, clock, without, sets + "INTERVAL '0 09:00:00' DAY TO SECOND);", true},
		{"base64", hex, hex, without, sets + "HEXTORAW('001083'));", true},
		{"no bytes", field("byte", ""), field("byte", ""), without, sets + "EMPTY_BLOB());", true},
		{"a date with the record", date, date, nil, "", false},
		{"base64 with the record", hex, hex, nil, "", false},
		{"a date that gets an enum", date, dates, without, sets + "DATE '2026-07-01');", false},
		{"a date with the record that gets an enum", date, dates, nil, "", false},
		{"an enum of dates, whose check shows the default", dates, dates, nil, "", false},
		{"an enum of dates that is gone", dates, date, nil, "ALTER TABLE books DROP CONSTRAINT ck_books_shelf_level;", false},
	} {
		resp := afterField(t, "oracle", c.before, c.after, c.edit)
		warned := false
		for _, d := range resp.Diagnostics {
			warned = warned || strings.HasSuffix(d.Path, "/shelfLevel") && strings.Contains(d.Message, "the default of shelf_level is written as a literal of its column on oracle")
		}
		if got := statements(file(resp, "0002_expand.sql")); got != c.expand || warned != c.warned || len(errorsOf(resp)) > 0 {
			t.Errorf("%s: %q, want %q; warned %v; %v", c.name, got, c.expand, warned, resp.Diagnostics)
		}
	}

	// A UUID has no such record: Oracle keeps it as text, and its default takes
	// the lower case of the new check, also beside a default with the record.
	const upper = "0B0E7F0A-1C1D-4E2F-8A3B-4C5D6E7F8A9B"
	record := func(snapshot string) string { return snapshot + "literalDefaults: true\n" }
	resp := afterField(t, "oracle", field("uuid", upper), field("uuid", upper, upper), record)
	if got, want := statements(file(resp, "0002_expand.sql")), sets+"'"+strings.ToLower(upper)+"');"; got != want {
		t.Errorf("a uuid that gets an enum: %q, want %q; %v", got, want, resp.Diagnostics)
	}
}

// TestTypedEnumWrongValue says at the field that no column can hold a value
// that is not of its type. The check of the specification says so first
// (enum_value), and a request to the generator can come without that check.
func TestTypedEnumWrongValue(t *testing.T) {
	for _, dialect := range []string{"postgresql", "mariadb", "sqlserver", "oracle"} {
		resp := Generate(shelfField(request(t, dialect), int32Enum("1", "2147483648")))
		errs := errorsOf(resp)
		if len(resp.Files) > 0 || len(errs) != 1 || !strings.Contains(errs[0].Message, "the enum value 2147483648 is not an int32, so no column of shelfLevel can hold it") {
			t.Errorf("%s: want no file and one error: %v", dialect, errs)
		}
	}
}

// TestDifferKeepsDefault writes a column again, with another type or another
// NULL rule. A MODIFY of MariaDB drops a default that it does not name, so each
// one names it. The other engines keep it, so their statements do not.
func TestDifferKeepsDefault(t *testing.T) {
	const modify, sets = "ALTER TABLE books MODIFY shelf_level ", "ALTER TABLE books ALTER COLUMN shelf_level SET DEFAULT "
	const now = "(DATE_FORMAT(UTC_TIMESTAMP(6), '%Y-%m-%dT%H:%i:%s.%f000Z'))"
	const upper, lower = "0B0E7F0A-1C1D-4E2F-8A3B-4C5D6E7F8A9B", "'0b0e7f0a-1c1d-4e2f-8a3b-4c5d6e7f8a9b'"
	field := func(pairs ...any) map[string]any {
		f := map[string]any{}
		for i := 0; i < len(pairs); i += 2 {
			f[pairs[i].(string)] = pairs[i+1]
		}
		return f
	}
	text := func(maxLength string, more ...any) map[string]any {
		return field(append([]any{"type", "string", "maxLength", json.Number(maxLength), "default", "it's new"}, more...)...)
	}
	price := func(precision string) map[string]any {
		return field("type", "string", "format", "decimal", "precision", json.Number(precision), "scale", json.Number("2"), "default", "1.50")
	}
	count := field("type", "integer", "format", "int32", "default", json.Number("3"))
	open := field("type", "boolean", "default", true)
	key := field("type", "string", "format", "uuid", "generatedDefault", "identifier")
	written := field("type", "string", "format", "date-time", "generatedDefault", "currentTime")
	level := func(values ...any) map[string]any { return field("type", "string", "enum", values, "default", "new") }
	branch := field("type", "string", "format", "uuid", "default", upper)
	branches := field("type", "string", "format", "uuid", "default", upper, "enum", []any{upper})
	run := func(dialect string, before, after map[string]any, was, is bool, edit func(string) string) (expand, contract string, resp Response) {
		t.Helper()
		require := func(r *Request, required bool) *Request {
			if required {
				book := r.Specification["entities"].(map[string]any)["Book"].(map[string]any)
				book["required"] = append(book["required"].([]any), "shelfLevel")
			}
			return r
		}
		first := Generate(require(shelfField(request(t, dialect), before), was))
		snap := file(first, SnapshotName)
		if snap == "" {
			t.Fatalf("%s: no first migration: %v", dialect, first.Diagnostics)
		}
		if edit != nil {
			snap = edit(snap)
		}
		r := require(shelfField(request(t, dialect, File{Path: SnapshotName, Content: snap}, File{Path: "0001_expand.sql", Content: "..."}), after), is)
		r.Implementations[0].Settings = map[string]any{"destructive": true}
		resp = Generate(r)
		for _, f := range resp.Files {
			var column []string
			for _, l := range strings.Split(statements(f.Content), "\n") {
				if !strings.Contains(l, "CONSTRAINT") {
					column = append(column, l)
				}
			}
			switch {
			case strings.HasSuffix(f.Path, "_expand.sql"):
				expand = strings.Join(column, "\n")
			case strings.HasSuffix(f.Path, "_contract.sql"):
				contract = strings.Join(column, "\n")
			}
		}
		return expand, contract, resp
	}
	older := func(snapshot string) string { // before currentTime was UTC text
		return regexp.MustCompile(`(?m)^typeRendering: .*$`).ReplaceAllString(snapshot, "typeRendering: 1.4.0")
	}
	for _, c := range []struct {
		name             string
		before, after    map[string]any
		was, is          bool // required
		edit             func(string) string
		expand, contract string
	}{
		{"made optional", text("20"), text("20"), true, false, nil, modify + "VARCHAR(20) DEFAULT 'it''s new' NULL;", ""},
		{"made required", text("20"), text("20"), false, true, nil, "", modify + "VARCHAR(20) DEFAULT 'it''s new' NOT NULL;"},
		{"wider", text("20"), text("30"), true, true, nil, modify + "VARCHAR(30) DEFAULT 'it''s new' NOT NULL;", ""},
		{"narrower", text("20"), text("10"), false, false, nil, "", modify + "VARCHAR(10) DEFAULT 'it''s new' NULL;"},
		{"wider and made required", text("20"), text("30"), false, true, nil, modify + "VARCHAR(30) DEFAULT 'it''s new' NULL;", modify + "VARCHAR(30) DEFAULT 'it''s new' NOT NULL;"},
		{"narrower and made optional", text("20"), text("10"), true, false, nil, modify + "VARCHAR(20) DEFAULT 'it''s new' NULL;", modify + "VARCHAR(10) DEFAULT 'it''s new' NULL;"},
		{"no default", field("type", "string", "maxLength", json.Number("20")), field("type", "string", "maxLength", json.Number("20")), true, false, nil, modify + "VARCHAR(20) NULL;", ""},
		{"a wider decimal", price("5"), price("9"), true, true, nil, modify + "DECIMAL(9,2) DEFAULT '1.50' NOT NULL;", ""},
		{"a number", count, count, true, false, nil, modify + "INT DEFAULT 3 NULL;", ""},
		{"a boolean", open, open, false, true, nil, "", modify + "BOOLEAN DEFAULT true NOT NULL;"},
		{"an identifier", key, key, true, false, nil, modify + "CHAR(36) DEFAULT (UUID()) NULL;", ""},
		{"the time now", written, written, false, true, nil, "", modify + "VARCHAR(35) DEFAULT " + now + " NOT NULL;"},
		{"the time now of an older snapshot", written, written, false, true, older, sets + now + ";", modify + "VARCHAR(35) DEFAULT " + now + " NOT NULL;"},
		{"the time now of an older snapshot, made optional", written, written, true, false, older, sets + now + ";\n" + modify + "VARCHAR(35) DEFAULT " + now + " NULL;", ""},
		{"an enum with a longer value", level("new"), level("new", "worn"), true, true, nil, modify + "VARCHAR(4) DEFAULT 'new' NOT NULL;", ""},
		{"an enum without its longest value", level("new", "worn"), level("new"), true, true, nil, "", modify + "VARCHAR(3) DEFAULT 'new' NOT NULL;"},
		{"a uuid that gets an enum and is made required", branch, branches, false, true, nil, sets + lower + ";", modify + "CHAR(36) DEFAULT " + lower + " NOT NULL;"},
	} {
		expand, contract, resp := run("mariadb", c.before, c.after, c.was, c.is, c.edit)
		if expand != c.expand || contract != c.contract {
			t.Errorf("%s:\nexpand   %s\nwant     %s\ncontract %s\nwant     %s\n%v", c.name, expand, c.expand, contract, c.contract, resp.Diagnostics)
		}
	}
	for _, dialect := range []string{"postgresql", "sqlserver", "oracle"} {
		expand, contract, resp := run(dialect, text("20"), text("30"), false, true, nil)
		if expand == "" || contract == "" || strings.Contains(expand+contract, "DEFAULT") {
			t.Errorf("%s keeps the default by itself:\nexpand   %s\ncontract %s\n%v", dialect, expand, contract, resp.Diagnostics)
		}
	}
}
