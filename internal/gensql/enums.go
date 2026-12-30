package gensql

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SpecArch/specarch/internal/enumvalue"
	"github.com/SpecArch/specarch/internal/ownership"
	"github.com/SpecArch/specarch/internal/typerows"
)

// The check of an enum that the string enum row does not render: an
// integer, a number, a boolean, or a string whose format has a type row of
// its own, such as a date or a uuid. Those rows are of every field of the
// type, so they have no check of the values, and the generator writes it
// (ADR-268). Each value is a literal of the column's type, since MariaDB
// compares a number with a text as a double, and Oracle reads a date in a
// text by the settings of the session.

// typedEnum is what the generator writes for the values of such an enum.
type typedEnum struct {
	check    string            // the condition on the column, or ""
	literals map[string]string // the literal of each value, by the value as the design writes it
	wrong    []string          // the values that are not of the field's type, and why
	cannot   string            // why the engine cannot hold the check, or ""
}

// typedEnumOf reads the enum of a field whose column has the type typ. It
// answers false for a field without an enum, and for one whose row checks
// the values.
func (g *gen) typedEnumOf(field map[string]any, typ, column string) (typedEnum, bool) {
	e := typedEnum{literals: map[string]string{}}
	column = g.name(column)
	values := g.enumValues(field)
	row, ok := typerows.Match(typerows.ShapeOf(field), g.rows)
	if len(values) == 0 || !ok || row.Enum || g.stringEnum(field) || strings.Contains(row.Check, "{values}") {
		return e, false
	}
	w := enumWriter{dialect: g.dialect, shape: typerows.ShapeOf(field), column: columnKind(typ), typ: typ, booleans: g.defaults}
	fmt.Sscan(text(field["scale"]), &w.scale)
	var literals []string
	for _, v := range values {
		l, wrong, cannot := w.literal(v)
		if wrong != "" {
			e.wrong = append(e.wrong, v+" "+wrong)
		}
		if cannot != "" {
			e.cannot = cannot
		}
		if l != "" {
			e.literals[v] = l
			literals = append(literals, l)
		}
	}
	if len(e.wrong) > 0 || e.cannot != "" {
		return e, true
	}
	pattern := plainEnumCheck
	switch {
	case w.column == "text":
		// Text compares under the collation of the column, so it takes the
		// check of a string enum (ADR-266).
		if p := g.enumCheckPattern(); strings.Contains(p, "{values}") {
			pattern = p
		}
	case w.column == "bytes" && g.dialect == "sqlserver":
		// SQL Server pads the shorter value with zeros when it compares, so
		// 0x01 equals 0x0100; the length tells them apart.
		var same []string
		for _, l := range literals {
			same = append(same, fmt.Sprintf("(%s = %s AND DATALENGTH(%s) = %d)", column, l, column, (len(l)-2)/2))
		}
		e.check = "(" + strings.Join(same, " OR ") + ")"
		return e, true
	}
	e.check = enumCheck(pattern, column, literals)
	return e, true
}

// columnKind is what a column type holds, or "" for a type whose values this
// version writes no literal for. An override may render a format as any type.
func columnKind(typ string) string {
	base, _, _ := strings.Cut(strings.ToUpper(typ), "(")
	word, _, _ := strings.Cut(strings.TrimSpace(base), " ")
	switch word {
	case "VARCHAR", "NVARCHAR", "VARCHAR2", "NVARCHAR2", "CHAR", "NCHAR", "TEXT", "LONGTEXT":
		return "text"
	case "INT", "INTEGER", "BIGINT", "SMALLINT", "TINYINT", "NUMERIC", "DECIMAL", "NUMBER", "DOUBLE", "FLOAT", "REAL", "BINARY_DOUBLE":
		return "number"
	case "BIT", "BOOLEAN":
		return "boolean"
	case "DATE", "TIME", "INTERVAL":
		return strings.ToLower(word)
	case "DATETIMEOFFSET":
		return "instant"
	case "TIMESTAMP":
		if strings.Contains(strings.ToUpper(typ), "WITH TIME ZONE") {
			return "instant"
		}
	case "UUID", "UNIQUEIDENTIFIER":
		return "uuid"
	case "BYTEA", "VARBINARY", "LONGBLOB":
		return "bytes"
	}
	return ""
}

// floatBits is the precision in an override such as FLOAT(53).
var floatBits = regexp.MustCompile(`^FLOAT ?\(([0-9]+)\)`)

// singlePrecision reports whether a type keeps a number in 32 bits. The idiom
// has no such type; an override can. FLOAT(25) and more is a double.
func singlePrecision(dialect, typ string) bool {
	typ = strings.ToUpper(typ)
	if dialect == "oracle" {
		return false
	}
	if m := floatBits.FindStringSubmatch(typ); m != nil {
		bits, err := strconv.Atoi(m[1])
		return err == nil && bits <= 24
	}
	if dialect == "mariadb" {
		return strings.HasPrefix(typ, "FLOAT")
	}
	return typ == "REAL"
}

var (
	// typeSecondDigits is the precision in a type such as TIME(3).
	typeSecondDigits = regexp.MustCompile(`(?:TIME|TIMESTAMP|DATETIMEOFFSET|INTERVAL|SECOND)\s*\(([0-9]+)\)`)
	secondFraction   = regexp.MustCompile(`[.,]([0-9]+)`)
)

// fraction is the fraction of a second in a value as the design writes it,
// without the zeros at its end. It is read from the text, since a time.Time
// drops each digit after the ninth.
func fraction(v string) string {
	if m := secondFraction.FindStringSubmatch(v); m != nil {
		return strings.TrimRight(m[1], "0")
	}
	return ""
}

// secondDigits is how many digits of a second the column holds: what its type
// says, or what the dialect gives a type that does not say it.
func (w enumWriter) secondDigits() int {
	if w.column == "text" {
		return 9 // an instant as UTC text on MariaDB (type-rendering)
	}
	if m := typeSecondDigits.FindStringSubmatch(strings.ToUpper(w.typ)); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			if w.dialect == "postgresql" {
				return min(n, 6) // PostgreSQL makes TIME(9) a TIME(6)
			}
			return n
		}
	}
	return map[string]int{"postgresql": 6, "oracle": 6, "sqlserver": 7, "mariadb": 0}[w.dialect]
}

// tooFine says why the column cannot hold the fraction of a second of a value,
// or "". The engine rounds the value, and two values can become one.
func (w enumWriter) tooFine(what, v string) string {
	digits := w.secondDigits()
	switch {
	case len(fraction(v)) <= digits:
		return ""
	case digits == 0:
		return "the column of a " + what + " on " + w.dialect + " holds whole seconds, and the enum has a fraction of a second"
	}
	return fmt.Sprintf("the column of a %s on %s holds %d digits of a second, and the enum has more", what, w.dialect, digits)
}

// enumWriter writes the values of one enum as literals of its column.
type enumWriter struct {
	dialect, column, typ string
	shape                typerows.Shape
	scale                int
	booleans             map[string]string
}

// literal is a value as a literal of the column's type. It says why the value
// is not of the field's type, or why the engine cannot compare the column with
// it; the literal of a BLOB on Oracle still serves an INSERT and a default.
func (w enumWriter) literal(v string) (sql, wrong, cannot string) {
	quote := func(s string) string { return Quote(w.dialect, s) }
	// in answers a literal where the column holds one of the kinds, the
	// value as the design writes it where it holds text, and a reason else.
	in := func(literal string, kinds ...string) (string, string, string) {
		switch {
		case slices.Contains(kinds, w.column):
			return literal, "", ""
		case w.column == "text":
			return quote(v), "", ""
		}
		return "", "", fmt.Sprintf("%s has no comparison of a %s column with a value in a check constraint that this version writes", w.dialect, w.typ)
	}
	single := ""
	if singlePrecision(w.dialect, w.typ) {
		single = "a " + w.typ + " column on " + w.dialect + " holds a number in single precision, so 0.1 in it is not equal to 0.1 in the check"
	}
	if !slices.Contains([]string{"boolean", "number", "integer", "string"}, w.shape.Type) {
		return "", "", "an enum has single values, and the field holds a list or an object"
	}
	field := enumvalue.Field{Type: w.shape.Type, Format: w.shape.Format, Precision: w.shape.Precision, Scale: w.scale}
	if wrong := field.Wrong(v); wrong != "" {
		return "", wrong, ""
	}
	switch kind := w.shape.Format; {
	case w.shape.Type == "boolean":
		return in(w.booleans[v], "boolean", "number")
	case w.shape.Type == "number":
		f, _ := strconv.ParseFloat(v, 64)
		if single != "" {
			return "", "", single
		}
		switch w.dialect {
		case "sqlserver":
			// Only a literal with an exponent is a float; 0.1 is a decimal.
			return in(strconv.FormatFloat(f, 'E', -1, 64), "number")
		case "oracle":
			return in(strconv.FormatFloat(f, 'g', -1, 64)+"d", "number")
		}
		return in(strconv.FormatFloat(f, 'g', -1, 64), "number")
	case w.shape.Type == "integer", kind == "int64", kind == "uint64":
		n, _ := enumvalue.Whole(v)
		return in(n.String(), "number")
	case kind == "decimal" && w.shape.Precision != nil:
		if single != "" {
			return "", "", single
		}
		r, _ := new(big.Rat).SetString(v)
		s := r.FloatString(w.scale)
		if strings.Contains(s, ".") {
			s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
		}
		return in(s, "number")
	case kind == "date":
		if w.dialect == "sqlserver" {
			return in(quote(v), "date")
		}
		return in("DATE "+quote(v), "date")
	case kind == "time":
		if w.column == "time" || w.column == "interval" {
			if cannot := w.tooFine("time", v); cannot != "" {
				return "", "", cannot
			}
		}
		at := v[:8]
		if f := fraction(v); f != "" {
			at += "." + f
		}
		switch w.dialect {
		case "sqlserver":
			return in(quote(at), "time")
		case "oracle":
			return in(oracleClock(v), "interval")
		}
		return in("TIME "+quote(at), "time")
	case kind == "date-time":
		return w.instant(v)
	case kind == "duration":
		m := enumvalue.Duration.FindStringSubmatch(v)
		if w.column == "interval" && m[2]+m[3] != "" {
			return "", "", "the enum has a duration in months or years, which have no fixed length: postgresql takes a month as 30 days when it compares, and the column of oracle holds days and seconds only"
		}
		if w.dialect != "oracle" || w.column != "interval" {
			if w.column == "interval" {
				if cannot := w.tooFine("duration", v); cannot != "" {
					return "", "", cannot
				}
			}
			return in("INTERVAL "+quote(v), "interval")
		}
		return w.daysAndSeconds(m)
	case kind == "uuid":
		// Where the column is text, the check compares the letters, and a
		// UUID is written in lower case (RFC 9562, section 4).
		v = strings.ToLower(v)
		return in(quote(v), "uuid")
	case kind == "byte":
		b, _ := base64.StdEncoding.DecodeString(v)
		if w.column == "text" {
			return quote(v), "", ""
		}
		h := strings.ToUpper(hex.EncodeToString(b))
		switch w.dialect {
		case "postgresql":
			return in(quote(`\x`+strings.ToLower(h)), "bytes")
		case "sqlserver":
			return in("0x"+h, "bytes")
		case "mariadb":
			return in("X"+quote(h), "bytes")
		}
		return oracleBytes(w.typ, b), "", "oracle does not compare a " + w.typ + " column in a check constraint"
	case kind == "binary":
		return "", "", "the design does not say how a value of format binary is written; format byte is base64"
	}
	return in(quote(v))
}

// instant writes a date-time in UTC, with the digits of a second that the
// column of the dialect holds.
func (w enumWriter) instant(v string) (sql, wrong, cannot string) {
	at, _ := enumvalue.Instant(v)
	if w.column == "instant" || w.column == "text" {
		if cannot := w.tooFine("date-time", v); cannot != "" {
			return "", "", cannot
		}
	}
	if l := instantText(w.dialect, w.column, at); l != "" {
		return l, "", ""
	}
	return "", "", fmt.Sprintf("the form of an instant in a %s column on %s is not one that this version writes", w.typ, w.dialect)
}

// instantText is an instant as a literal of a column, or "" for a column whose
// form of an instant this version does not write.
func instantText(dialect, column string, at time.Time) string {
	at = at.UTC()
	switch {
	case dialect == "postgresql" && column == "instant":
		return "TIMESTAMP WITH TIME ZONE " + Quote(dialect, at.Format("2006-01-02 15:04:05.999999999+00"))
	case dialect == "oracle" && column == "instant":
		return "TIMESTAMP " + Quote(dialect, at.Format("2006-01-02 15:04:05.999999999 +00:00"))
	case dialect == "sqlserver" && column == "instant":
		return Quote(dialect, at.Format("2006-01-02T15:04:05.999999999Z"))
	case dialect == "mariadb" && column == "text":
		// The column is UTC text with nine fractional digits (type-rendering).
		return Quote(dialect, at.Format("2006-01-02T15:04:05.000000000Z"))
	}
	return ""
}

// oracleClock is a time of day as an interval from midnight. Oracle takes nine
// digits of a second in a literal, and rounds it to six without SECOND(9).
func oracleClock(v string) string {
	at, second := v[:8], "SECOND"
	if f := fraction(v); f != "" {
		at += "." + f[:min(len(f), 9)]
		second = "SECOND(9)"
	}
	return "INTERVAL " + plainQuote("0 "+at) + " DAY TO " + second
}

// roundsToMidnight reports whether a column with so many digits of a second
// rounds a time of day up to 24:00:00.
func roundsToMidnight(v string, digits int) bool {
	f := fraction(v)
	f = f[:min(len(f), 9)]
	return v[:8] == "23:59:59" && len(f) > digits && strings.Trim(f[:digits], "9") == "" && f[digits] >= '5'
}

// oracleBytes are bytes as a literal of an Oracle column. HEXTORAW of no digits
// is NULL, and a BLOB can hold no bytes.
func oracleBytes(typ string, b []byte) string {
	if len(b) == 0 && isBlob(typ) {
		return "EMPTY_BLOB()"
	}
	return "HEXTORAW(" + plainQuote(strings.ToUpper(hex.EncodeToString(b))) + ")"
}

func isBlob(typ string) bool { return strings.HasPrefix(strings.ToUpper(typ), "BLOB") }

// oracleBytesType finds a column type of Oracle that holds bytes.
var oracleBytesType = regexp.MustCompile(`(?i)^(BLOB|RAW|LONG RAW)\b`)

// oracleTextLength is the longest text literal of Oracle, in bytes.
const oracleTextLength = 4000

// defaultLiteral is the default of a field as a literal of its column of type
// typ, where the text of the design is another value to the engine, or none.
// Oracle reads the text of an instant and of a date by the settings of the
// session, reads no text as a time of day, and reads the text for bytes as
// hexadecimal digits (ADR-273). MariaDB compares the text of an instant
// (ADR-270). All three are "" where the text of the design stays. Else wrong
// says why the default is no value of the field, and cannot why the engine
// takes no literal of it.
func (g *gen) defaultLiteral(field map[string]any, typ string) (literal, wrong, cannot string) {
	v, format := field["default"], typerows.ShapeOf(field).Format
	if v == nil || text(field["atRest"]) == "encrypted" || g.stringEnum(field) {
		return "", "", ""
	}
	column, oracle, known := columnKind(typ), g.dialect == "oracle", false
	switch format {
	case "date-time":
		known = (oracle || g.dialect == "mariadb") && instantText(g.dialect, column, time.Time{}) != ""
	case "date":
		known = oracle && column == "date"
	case "time":
		known = oracle && column == "interval"
	case "byte":
		known = oracle && oracleBytesType.MatchString(typ)
	}
	if !known {
		return "", "", ""
	}
	value := text(v)
	if wrong := (enumvalue.Field{Type: "string", Format: format}).Wrong(value); wrong != "" {
		return "", wrong, ""
	}
	switch format {
	case "date":
		return "DATE " + plainQuote(value), "", ""
	case "time":
		if roundsToMidnight(value, enumWriter{dialect: g.dialect, column: column, typ: typ}.secondDigits()) {
			return "", "", fmt.Sprintf("is %s, which oracle rounds to 24:00:00 in a column of type %s, and that is no time of day", value, typ)
		}
		return oracleClock(value), "", ""
	case "byte":
		b, _ := base64.StdEncoding.DecodeString(value)
		if 2*len(b) > oracleTextLength {
			return "", "", fmt.Sprintf("has %d bytes, and a literal of oracle holds %d bytes at most", len(b), oracleTextLength/2)
		}
		if len(b) == 0 && !isBlob(typ) {
			return "", "", fmt.Sprintf("has no bytes, which oracle reads as NULL in a column of type %s", typ)
		}
		return oracleBytes(typ, b), "", ""
	}
	at, _ := enumvalue.Instant(value)
	return instantText(g.dialect, column, at), "", ""
}

// defaultRecord is the key that says in the snapshot that each default of a
// format is a literal of its column. The two came in different versions.
func defaultRecord(format string) string {
	if format == "date-time" {
		return "instantDefaults"
	}
	return "literalDefaults"
}

// hadDefaultLiteral reports whether the last migration wrote the default of a
// field as defaultLiteral does, by the record in its snapshot.
func (g *gen) hadDefaultLiteral(field map[string]any, typ string) bool {
	l, _, _ := g.defaultLiteral(field, typ)
	return l != "" && g.previousDefaults[defaultRecord(typerows.ShapeOf(field).Format)]
}

// defaultRecords are the records of the defaults that defaultLiteral changes
// and that no recorded check of an enum shows.
func (g *gen) defaultRecords() map[string]bool {
	records := map[string]bool{}
	for _, e := range obj0(g.spec["entities"]) {
		for f, v := range obj0(obj0(e)["properties"]) {
			field := obj0(v)
			typ, _, ok := g.render(field, snake(f))
			if !ok {
				continue
			}
			l, _, _ := g.defaultLiteral(field, typ)
			if l == "" || l == g.literal(field["default"]) {
				continue
			}
			if e, _ := g.typedEnumOf(field, typ, snake(f)); e.check == "" || e.literals[text(field["default"])] == "" {
				records[defaultRecord(typerows.ShapeOf(field).Format)] = true
			}
		}
	}
	return records
}

// daysAndSeconds writes a duration for Oracle's INTERVAL DAY TO SECOND, whose
// days have two digits unless the type says more.
func (w enumWriter) daysAndSeconds(m []string) (sql, wrong, cannot string) {
	seconds := new(big.Int)
	for i, unit := range map[int]int64{1: 7 * 86400, 4: 86400, 5: 3600, 6: 60, 7: 1} {
		if n, ok := new(big.Int).SetString(m[i], 10); ok {
			seconds.Add(seconds, n.Mul(n, big.NewInt(unit)))
		}
	}
	if strings.Trim(m[8], ".0") != "" {
		return "", "", "the enum has a duration with a fraction of a second, which this version does not write for oracle"
	}
	if seconds.Cmp(big.NewInt(100*86400)) >= 0 {
		return "", "", "the enum has a duration of 100 days or more, and the days of an " + w.typ + " column have two digits"
	}
	n := seconds.Int64()
	return fmt.Sprintf("INTERVAL '%d %02d:%02d:%02d' DAY TO SECOND", n/86400, n%86400/3600, n%3600/60, n%60), "", ""
}

// typedEnumProblems reports the values of an enum that no column of the
// field's type holds, and an enum whose values the engine does not check.
func (g *gen) typedEnumProblems(at, f string, field map[string]any, typ string) {
	at += "/properties/" + f
	if text(field["atRest"]) == "encrypted" {
		if typerows.ShapeOf(field).Enum {
			g.warn(at, "%s has an enum and is encrypted at rest, so the database cannot check its values: the column holds the ciphertext; the code that writes %s checks each value", f, f)
		}
		return
	}
	e, _ := g.typedEnumOf(field, typ, snake(f))
	for _, w := range e.wrong {
		g.problem(at, "the enum value %s, so no column of %s can hold it; correct the value, or the type or the format of the field", w, f)
	}
	if e.cannot != "" && len(e.wrong) == 0 {
		g.warn(at, "the migration has no check of the values of %s: %s; the code that writes %s checks each value", f, e.cannot, f)
	}
}

// valueChecks are the checks of the tables that the generator writes for a
// typed enum, by the pointer of the field, as the snapshot records them.
func (g *gen) valueChecks() map[string]any {
	out := map[string]any{}
	for name, e := range obj0(g.spec["entities"]) {
		if g.owned.Covers(ownership.Entity("entities", name)) {
			continue
		}
		for f, v := range obj0(obj0(e)["properties"]) {
			field := obj0(v)
			if text(field["atRest"]) == "encrypted" {
				continue
			}
			typ, check, ok := g.render(field, snake(f))
			if !ok {
				continue
			}
			if e, _ := g.typedEnumOf(field, typ, snake(f)); e.check != "" {
				out[valueCheckKey(name, f)] = check
			}
		}
	}
	return out
}

// diffTypedEnum writes the steps of the check of a field that is a typed enum
// now or was one. recorded is the check that the last snapshot records, or
// "", and now the check of the field now. The steps that change the column
// are in s from expandFrom and contractFrom on: a check is dropped before
// them and added after them, so a type and its check never disagree.
//
// A check that takes fewer values than the table did is a contract step. The
// column keeps a check until then, which takes each value of both.
func (g *gen) diffTypedEnum(s *steps, t tableRef, at, f string, prev, cur map[string]any, recorded, now string, expandFrom, contractFrom int) {
	ft, col := t.full(), snake(f)
	at += "/properties/" + f
	_, old, _ := g.renderRow(prev, col)
	prevTyp, before, _ := g.render(prev, col)
	if recorded != "" {
		if recorded == g.bareCheck(prev, col) {
			recorded = before // only the quotes of the column are new
		}
		old = recorded
	}
	typ, _, _ := g.renderRow(cur, col)
	was, _ := g.typedEnumOf(prev, prevTyp, col)
	is, _ := g.typedEnumOf(cur, typ, col)

	// The default of a table without the check can have a form that the
	// check refuses, such as an instant on MariaDB without its nine digits.
	if v := cur["default"]; v != nil && recorded == "" && is.check != "" && !g.hadDefaultLiteral(cur, typ) {
		if l := is.literals[text(v)]; l != "" && l != g.literal(v) && g.dialect != "sqlserver" {
			s.add(g.setDefault(t, col, l))
		}
	}
	if old == now {
		return
	}
	lost, added := missing(was.literals, is.literals), missing(is.literals, was.literals)
	between, what := old, ""
	switch {
	case is.check == "":
		between = now // the field is no such enum now, or the engine has no check of it
	case recorded == "":
		what = "allow only the values of the enum in " + col + " of " + ft
		if len(g.enumValues(prev)) > 0 {
			g.warn(at, "the last migration's snapshot records no check of the values of %s, so the table takes a value outside its enum; this migration adds the check in the contract file, and that step fails while a row holds a value that the check refuses, so correct those rows first", col)
		}
	case recorded != before:
		what = "write the check of the values of " + col + " of " + ft + " again in another form"
		g.warn(at, "the check of %s in the last migration's snapshot has another form than the check now; this migration writes the check again in the contract file, and that step fails while a row holds a value that the new check refuses, so correct those rows first", col)
		if added {
			between = "(" + old + ") OR (" + now + ")"
		}
	case lost:
		what = "allow fewer values in " + col + " of " + ft
		if added {
			between = "(" + old + ") OR (" + now + ")"
		}
	default:
		between = now
	}

	ck := "ck_" + t.name + "_" + col
	change := func(stmts []string, from int, was, is string) []string {
		if was == is {
			return stmts
		}
		if was != "" {
			stmts = slices.Insert(stmts, from, g.dropConstraint(t, ck, "check", false))
		}
		if is != "" {
			stmts = append(stmts, fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s)", t.sql(g.dialect), ck, is))
		}
		return stmts
	}
	s.expand = change(s.expand, expandFrom, old, between)
	s.contract = change(s.contract, contractFrom, between, now)
	if between != now {
		s.destructive = append(s.destructive, what)
	}
}

// missing reports whether a literal of the first values is none of the
// second. Two values with one literal, 1.5 and 1.50, are one value.
func missing(of, in map[string]string) bool {
	have := map[string]bool{}
	for _, l := range in {
		have[l] = true
	}
	for _, l := range of {
		if !have[l] {
			return true
		}
	}
	return false
}

// setDefault sets the default of a column on the dialects where a default has
// no name of its own. SQL Server gives it one that no migration knows.
func (g *gen) setDefault(ref tableRef, c, literal string) string {
	t := ref.sql(g.dialect)
	c = g.name(c)
	if g.dialect == "oracle" {
		return "ALTER TABLE " + t + " MODIFY (" + c + " DEFAULT " + literal + ")"
	}
	return "ALTER TABLE " + t + " ALTER COLUMN " + c + " SET DEFAULT " + literal
}

// bareCheck is the check of a field as an older generator wrote it, without the
// quotes of a column that is a keyword.
func (g *gen) bareCheck(field map[string]any, column string) string {
	g.bareNames = true
	_, check, _ := g.render(field, column)
	g.bareNames = false
	return check
}

func valueCheckKey(entity, f string) string { return "#/entities/" + entity + "/properties/" + f }
