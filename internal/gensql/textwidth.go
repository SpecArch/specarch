package gensql

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/SpecArch/specarch/internal/expr"
	"github.com/SpecArch/specarch/internal/typerows"
)

// The width of text on SQL Server (ADR-271). NVARCHAR(n) counts byte-pairs,
// and a character outside the basic plane, such as an emoji, takes two. So a
// text column has two byte-pairs for each character of its maxLength, and is
// NVARCHAR(MAX) where that is more than the 4000 that n can be. A column that
// an older generator wrote has one, and the next expand file makes it wider.

const (
	maxText = "NVARCHAR(MAX)"
	// mostPairText is the longest maxLength that an older generator gave a
	// width of its own. Longer text was NVARCHAR(MAX) already.
	mostPairText = 4000
)

// auditText is the field of an audit column that holds an id or a name.
var auditText = map[string]any{"type": "string", "maxLength": json.Number("255")}

// maxBytePairs fills {maxBytePairs}: the byte-pairs that a text of maxLength
// characters can take.
func maxBytePairs(field map[string]any) string {
	n, err := strconv.Atoi(text(field["maxLength"]))
	if err != nil {
		return ""
	}
	return strconv.Itoa(2 * n)
}

// isPairText reports whether a field is a text column whose width follows the
// byte-pairs of its maxLength. Longer text was NVARCHAR(MAX) already.
func (g *gen) isPairText(field map[string]any) bool {
	n := typerows.ShapeOf(field).MaxLength
	return n != nil && *n <= mostPairText && g.isPlainText(field)
}

// isPlainText reports whether a field is a text column of SQL Server, of any
// length, by the rows that count byte-pairs. The rows of an override that keep
// {maxLength} have none.
func (g *gen) isPlainText(field map[string]any) bool {
	s := typerows.ShapeOf(field)
	if g.dialect != "sqlserver" || s.Type != "string" || s.Enum || text(field["atRest"]) == "encrypted" {
		return false
	}
	one := 1
	short, _ := typerows.Match(typerows.Shape{Type: "string", MaxLength: &one}, g.rows)
	row, ok := typerows.Match(s, g.rows)
	return ok && strings.Contains(short.Render, "{maxBytePairs}") && (row.Render == short.Render || row.Render == maxText)
}

// pairTextToEnum reports whether a text column gets the values of an enum, or
// loses them, and stays NVARCHAR(n): the two rows differ, and SQL Server
// changes the width in place. The check of the enum keeps it from doing so to
// NVARCHAR(MAX).
func (g *gen) pairTextToEnum(prev, cur map[string]any, oldTyp, newTyp string) bool {
	if !(g.isPairText(prev) && g.stringEnum(cur) || g.stringEnum(prev) && g.isPairText(cur)) {
		return false
	}
	return !slices.ContainsFunc([]string{oldTyp, newTyp}, func(typ string) bool { return typ == maxText || !strings.HasPrefix(typ, "NVARCHAR(") })
}

// holdsPairText reports whether one of the snapshot's entities has such a
// column, an audit column included.
func (g *gen) holdsPairText(entities map[string]any) bool {
	for _, e := range entities {
		if obj0(e)["audited"] == true && g.isPairText(auditText) {
			return true
		}
		for _, f := range obj0(obj0(e)["properties"]) {
			if g.isPairText(obj0(f)) {
				return true
			}
		}
	}
	return false
}

var sized = regexp.MustCompile(`^(N?)(?:VAR)?(?:CHAR|BINARY)\((\d+|MAX)\)$`)

// textWidth is the number of byte-pairs of a text type, and the largest
// number for NVARCHAR(MAX).
func textWidth(typ string) int {
	m := sized.FindStringSubmatch(typ)
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return math.MaxInt
	}
	return n
}

// keyBytes is the most bytes that a value of a type takes in an index of SQL
// Server.
func keyBytes(typ string) int {
	if m := sized.FindStringSubmatch(typ); m != nil && m[2] != "MAX" {
		if m[1] == "N" {
			return 2 * textWidth(typ)
		}
		return textWidth(typ)
	}
	name, _, _ := strings.Cut(typ, "(")
	return map[string]int{"UNIQUEIDENTIFIER": 16, "DECIMAL": 17, "DATETIMEOFFSET": 10, "BIGINT": 8, "FLOAT": 8, "TIME": 5, "INT": 4, "DATE": 3, "BIT": 1}[name]
}

// warnKeyBytes says that a text of its maxLength may not fit a key: SQL Server
// takes a key whose columns can hold more than an index does, and refuses the
// row that does.
func (g *gen) warnKeyBytes(at, what string, most int, fields []string, props map[string]any) {
	if g.dialect != "sqlserver" {
		return
	}
	bytes, holdsText := 0, false
	for _, f := range fields {
		field := obj0(props[f])
		typ := names(g.rendering("encrypted-column", "column", g.dialect))["hash"]
		if text(field["atRest"]) != "encrypted" {
			typ, _, _ = g.render(field, snake(f))
		}
		bytes += keyBytes(typ)
		holdsText = holdsText || g.isPairText(field)
	}
	if holdsText && bytes > most {
		g.warn(at, "%s can take %d bytes, since a character outside the basic plane, such as an emoji, takes 4, and sqlserver keeps at most %d bytes there; it refuses a row whose key takes more (Msg 1946), so give the text of the key a shorter maxLength if it can hold such characters", what, bytes, most)
	}
}

// widen records that the expand file makes a column wider.
func (g *gen) widen(entity, field string) {
	if g.widened == nil {
		return
	}
	if g.widened[entity] == nil {
		g.widened[entity] = map[string]bool{}
	}
	g.widened[entity][field] = true
}

// widenedColumns are the columns that the expand file makes wider. SQL Server
// refuses that while a foreign key or a filtered index reads the column (Msg
// 5074), so the differ has to know them before it writes the first step.
func (g *gen) widenedColumns(prev, cur map[string]any) map[string]map[string]bool {
	if g.dialect != "sqlserver" {
		return nil
	}
	diags, warnings := g.diags, g.warnings
	g.widened = map[string]map[string]bool{}
	pe, ce := obj0(prev["entities"]), obj0(cur["entities"])
	for _, name := range sortedKeys(ce) {
		if pe[name] != nil && !ownedIn(cur, "entities", name) {
			g.diffEntity(&steps{}, name, obj0(pe[name]), obj0(ce[name]), obj0(prev["enums"]), obj0(cur["enums"]))
		}
	}
	g.diags, g.warnings = diags, warnings
	return g.widened
}

// keyWidened reports whether a column of the foreign key of a relation gets
// wider, in the entity that has the key or in its target.
func (g *gen) keyWidened(entity string, rel map[string]any) bool {
	target := text(rel["target"])
	return g.widened[entity][text(rel["via"])] ||
		slices.ContainsFunc(texts(list(obj0(obj0(g.spec["entities"])[target])["primaryKey"])), func(f string) bool { return g.widened[target][f] })
}

// dropKeysOfWidened are the statements that drop each foreign key over a
// column that gets wider, before the first of them does. Both columns of a
// foreign key have the same width (Msg 1753), so the keys come back after the
// last table.
func (g *gen) dropKeysOfWidened(prev, cur map[string]any) []string {
	var out []string
	pe := obj0(prev["entities"])
	for _, name := range sortedKeys(pe) {
		rels := relationsByVia(obj0(pe[name]))
		for _, via := range sortedKeys(rels) {
			rel := obj0(rels[via])
			if elsewhere(rel) || !g.keyWidened(name, rel) {
				continue
			}
			t := tableIn(name, namespaceOf(pe, name), obj0(prev["mappings"]))
			key := "fk_" + t.name + "_" + snake(via)
			mine, theirs := name, text(rel["target"])
			if ownedIn(cur, "entities", name) {
				mine, theirs = theirs, mine
			}
			if ownedIn(cur, "entities", theirs) {
				g.warn("/entities/"+mine, "this migration makes the column of %s that %s has wider, and another stakeholder owns %s; sqlserver refuses the step while the key stands or its two columns differ in width, so that stakeholder drops the key or gives its own column the same width first", key, mine, theirs)
			}
			if mine == name {
				out = append(out, g.dropForeignKey(t, key))
			}
		}
	}
	return out
}

// readsWidened reports whether a unique constraint has a column that gets
// wider, in its key or in its condition.
func (g *gen) readsWidened(entity string, con map[string]any) bool {
	for f := range g.widened[entity] {
		if slices.Contains(texts(list(con["fields"])), f) || reads(text(con["where"]), f) {
			return true
		}
	}
	return false
}

// reads reports whether an expression names a field.
func reads(expression, field string) bool {
	n, errs := expr.Parse(expression)
	if len(errs) > 0 {
		return false
	}
	var in func(n *expr.Node) bool
	in = func(n *expr.Node) bool {
		return n != nil && (n.Op == expr.OpName && n.Text == field || slices.ContainsFunc(n.Args, in))
	}
	return in(n)
}

// holdsType says what of the table keeps SQL Server from changing a column to
// or from NVARCHAR(MAX): a default, whose name the server chose, or a check. A
// change to NVARCHAR(MAX) comes before the expand file drops and adds checks,
// so the table has those of the last migration. A change from it is in the
// contract file, so the table has those of the design now.
func (g *gen) holdsType(entity, field string, prev map[string]any, fromMax bool) string {
	if prev["default"] != nil {
		return "the column has a default"
	}
	checks := g.previousConstraints
	if fromMax {
		checks = obj0(obj0(obj0(g.spec["entities"])[entity])["constraints"])
	}
	for _, c := range sortedKeys(checks) {
		if con := obj0(checks[c]); text(con["kind"]) == "check" && reads(text(con["expression"]), field) {
			return "the check " + c + " reads it"
		}
	}
	return ""
}

// widthReason says why a text column has the type that it has now.
func widthReason(field map[string]any) string {
	if text(field["maxLength"]) == "" {
		return "to hold a text of any length"
	}
	return "to hold each text of its maxLength"
}

// indexOver names a key or an index of the design that reads a column. SQL
// Server refuses to make the column narrower while it stands (Msg 5074).
func (g *gen) indexOver(entity, field string) string {
	e := obj0(obj0(g.spec["entities"])[entity])
	if slices.Contains(texts(list(e["primaryKey"])), field) {
		return "the primary key"
	}
	constraints := obj0(e["constraints"])
	for _, c := range sortedKeys(constraints) {
		if con := obj0(constraints[c]); text(con["kind"]) == "unique" && (slices.Contains(texts(list(con["fields"])), field) || reads(text(con["where"]), field)) {
			return "the unique constraint " + c
		}
	}
	for _, ix := range g.plainIndexes(entity, g.tableName(entity), obj0(e["properties"])) {
		if slices.Contains(ix.Columns, snake(field)) {
			return "the index " + ix.Name
		}
	}
	if relationsByVia(e)[field] != nil {
		return "the foreign key fk_" + ownName(g.tableName(entity)) + "_" + snake(field)
	}
	return ""
}

// widenAudit makes the audit columns of an older table wider. No field of the
// entity stands for them.
func (g *gen) widenAudit(s *steps, entity string, table tableRef) {
	audit := names(g.rendering("audit-fields", "columns", "any"))
	for _, k := range []string{"createdBy", "createdByName", "lastModifiedBy", "lastModifiedByName"} {
		old, _, _ := g.renderBefore(auditText, audit[k])
		if now, _, _ := g.render(auditText, audit[k]); audit[k] != "" && textWidth(old) < textWidth(now) {
			s.add(g.alterType(table, audit[k], now, "", false))
			g.widen(entity, "")
			g.olderText = true
		}
	}
}

// warnOlderText says once why the columns of an older snapshot change, though
// the design does not.
func (g *gen) warnOlderText() {
	if g.olderText {
		g.warn("/", "the last migration's snapshot is of a specarch-gen-sql that gave a text column of sqlserver one byte-pair for each character of its maxLength, and a character outside the basic plane, such as an emoji, takes two, so a text of maxLength characters may not fit; this migration gives each such column two, except a column whose own warning says that it must be NVARCHAR(MAX), and drops and adds again the foreign keys and the filtered indexes over them")
	}
}
