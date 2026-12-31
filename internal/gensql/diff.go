package gensql

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/mark"
	"github.com/SpecArch/specarch/internal/ownership"
	"github.com/SpecArch/specarch/internal/typerows"
)

// The differ: what changed between the snapshot of the last migration and
// the schema now, written as the next migrations. What only adds (a table,
// a column, a constraint, a wider type, an enum value, a nullable column)
// goes into an expand file; what can lose data (a dropped table or column,
// a narrower type, a removed enum value, NOT NULL on a nullable column)
// into a contract file of its own, written only when the target's settings
// say destructive: true. What the differ cannot tell apart from a rename or
// a rewrite fails generation, so a person writes it.

// steps are the statements of the next migrations.
type steps struct {
	expand, contract []string
	destructive      []string // what the contract steps do, for the message when they are not allowed
}

func (s *steps) add(stmt string) { s.expand = append(s.expand, stmt) }
func (s *steps) remove(stmt, what string) {
	s.contract = append(s.contract, stmt)
	s.destructive = append(s.destructive, what)
}
func (s *steps) empty() bool                      { return len(s.expand)+len(s.contract) == 0 }
func (g *gen) cannot(at, format string, a ...any) { g.problem(at, format, a...) }

// diff compares the snapshot of the last migration with the schema now.
func (g *gen) diff(prevText string) *steps {
	var prev map[string]any
	if err := yaml.Unmarshal([]byte(prevText), &prev); err != nil {
		g.cannot("/", "%s cannot be read (%v); restore it from the folder's history", SnapshotName, err)
		return nil
	}
	var cur map[string]any
	if err := yaml.Unmarshal([]byte(g.snapshot()), &cur); err != nil {
		g.cannot("/", "the snapshot of the schema cannot be written (%v); this is a bug in specarch-gen-sql", err)
		return nil
	}
	if d := text(prev["dialect"]); d != g.dialect {
		g.cannot("/", "the folder holds %s migrations and the target is %s now; a new dialect starts in a new folder", d, g.dialect)
		return nil
	}
	g.previous = text(prev["typeRendering"])
	g.previousEnumCheck, g.previousHasEnumCheck = text(prev["enumCheck"]), prev["enumCheck"] != nil
	g.previousKeptText = prev[textRecords[g.dialect]] == true
	g.previousBytePairs = prev["bytePairWidth"] == true
	g.previousPairText = prev["bytePairText"] == true
	g.previousValueChecks = obj0(prev["valueChecks"])
	g.previousDefaults = map[string]bool{"instantDefaults": prev["instantDefaults"] == true, "literalDefaults": prev["literalDefaults"] == true}
	s := &steps{}
	pe, ce := obj0(prev["entities"]), obj0(cur["entities"])
	pm, cm := obj0(prev["mappings"]), obj0(cur["mappings"])
	var fks []string
	olderRows := g.bareRows()
	for _, stmt := range g.createNamespaces(g.namespaces(), namespacesOf(prev)) {
		s.add(strings.TrimSuffix(stmt, ";"))
	}
	g.widened = g.widenedColumns(prev, cur)
	for _, stmt := range g.dropKeysOfWidened(prev, cur) {
		s.add(stmt)
	}
	for _, name := range sortedKeys(ce) {
		e := obj0(ce[name])
		if ownedIn(cur, "entities", name) {
			continue // another stakeholder changes it
		}
		if pe[name] == nil {
			t := g.table(name, obj0(obj0(g.spec["entities"])[name]))
			s.add(strings.TrimSuffix(t.create(g.dialect), ";\n"))
			fks = append(fks, t.foreignKeys...)
			continue
		}
		if text(pm["#/entities/"+name]) != text(cm["#/entities/"+name]) {
			g.cannot("/entities/"+name, "the table of %s changed in its mapping, which reads as a drop and a create; rename the table by hand in a migration of its own", name)
			continue
		}
		if was, is := namespaceOf(pe, name), namespaceOf(ce, name); was != is {
			g.cannot("/entities/"+name+"/namespace", "the namespace of %s changed from %s to %s, which reads as a drop and a create; move the table by hand in a migration of its own", name, orNone(was), orNone(is))
			continue
		}
		expand, contract := len(s.expand), len(s.contract)
		fks = append(fks, g.diffEntity(s, name, obj0(pe[name]), e, obj0(prev["enums"]), obj0(cur["enums"]))...)
		g.diffIndexes(s, name, list(obj0(prev["indexes"])["#/entities/"+name]), list(obj0(cur["indexes"])["#/entities/"+name]))
		g.diffPolicies(s, g.tableOf(name), obj0(obj0(prev["rows"])["#/entities/"+name]), obj0(obj0(cur["rows"])["#/entities/"+name]), obj0(olderRows["#/entities/"+name]))
		// The marks of an entity and its fields go above the first
		// statement that changes its table.
		switch {
		case len(s.expand) > expand:
			s.expand[expand] = g.entityMarks(name) + s.expand[expand]
		case len(s.contract) > contract:
			s.contract[contract] = g.entityMarks(name) + s.contract[contract]
		}
	}
	for _, name := range sortedKeys(pe) {
		if ce[name] == nil && !ownedIn(prev, "entities", name) {
			s.remove("DROP TABLE "+tableIn(name, namespaceOf(pe, name), pm).sql(g.dialect), "drop the table of "+name)
		}
	}
	for _, fk := range fks {
		s.add(fk)
	}
	g.warnOlderText()
	drop, create := g.staleViews(prev, cur)
	var creates []string
	for _, name := range create {
		if stmt := g.createView(name); stmt != "" {
			creates = append(creates, g.marks("/views/"+mark.Escape(name), "")+stmt)
		}
	}
	if len(g.diags) > 0 {
		return s
	}
	// A view is dropped before the statements and created after them, in
	// the expand file, and again around a contract file, whose statements
	// may change a column the view reads.
	s.expand = append(append(drop, s.expand...), creates...)
	if len(s.contract) > 0 && len(creates) > 0 {
		var dropNew []string
		for _, name := range create {
			dropNew = append(dropNew, "DROP VIEW "+g.viewRef(name, obj0(obj0(g.spec["views"])[name])).sql(g.dialect))
		}
		s.contract = append(append(dropNew, s.contract...), creates...)
	}
	return s
}

// ownedIn reports whether a snapshot lists an entity or a view as owned by
// another stakeholder.
func ownedIn(snapshot map[string]any, section, name string) bool {
	for _, ptr := range list(snapshot["owned"]) {
		if text(ptr) == ownership.Entity(section, name) {
			return true
		}
	}
	return false
}

// diffEntity compares one entity, and answers the foreign keys to add.
func (g *gen) diffEntity(s *steps, name string, prev, cur, prevEnums, curEnums map[string]any) []string {
	t := g.tableOf(name)
	tn, ft, alter := t.name, t.full(), "ALTER TABLE "+t.sql(g.dialect)
	at := "/entities/" + name
	if !reflect.DeepEqual(prev["primaryKey"], cur["primaryKey"]) {
		g.cannot(at+"/primaryKey", "the primary key of %s changed; moving a key under live rows is a migration a person writes", name)
		return nil
	}
	pp, cp := obj0(prev["properties"]), obj0(cur["properties"])
	preq, creq := requiredSet(prev), requiredSet(cur)
	specProps := obj0(obj0(obj0(g.spec["entities"])[name])["properties"])
	pc, cc := obj0(prev["constraints"]), obj0(cur["constraints"])
	g.previousConstraints = pc
	contractFrom := len(s.contract)
	g.contractColumns = map[string]bool{}
	// inTheWay are the unique constraints that are dropped before the columns
	// change: a filtered index over a column that gets wider, and one that
	// readsOptional names.
	inTheWay := map[string]bool{}
	for _, c := range sortedKeys(pc) {
		con := obj0(pc[c])
		filtered := g.filteredUnique(con, pp, preq)
		if filtered && g.readsWidened(name, con) || g.readsOptional(con, pp, cp, preq, creq) {
			inTheWay[c] = true
			s.add(g.dropConstraint(t, c, "unique", filtered))
		}
	}

	for _, f := range sortedKeys(cp) {
		if pp[f] != nil {
			g.diffField(s, t, at, f, obj0(pp[f]), obj0(cp[f]), obj0(specProps[f]), preq[f], creq[f], prevEnums, curEnums)
			continue
		}
		field := obj0(specProps[f])
		fc, ok := g.fieldColumn(tn, at, f, field, creq[f], false)
		if !ok {
			continue
		}
		if !fc.nullable && field["default"] == nil && field["generatedDefault"] == nil {
			g.cannot(at+"/properties/"+f, "%s is a new required column of a table that may hold rows; add it nullable and backfill it, or give it a default", f)
			continue
		}
		for _, l := range fc.lines {
			s.add(g.addColumn(t, l))
		}
		if fc.check != "" {
			s.add(alter + " ADD " + fc.check)
		}
	}
	for _, f := range sortedKeys(pp) {
		if cp[f] == nil {
			s.remove(g.dropColumn(t, snake(f)), "drop the column "+snake(f)+" of "+ft)
			if text(obj0(pp[f])["lookup"]) == "hash" {
				s.remove(g.dropColumn(t, snake(f)+names(g.rendering("encrypted-column", "column", "any"))["hashSuffix"]), "drop the hash column of "+snake(f))
			}
		}
	}

	switch {
	case prev["audited"] != true && cur["audited"] == true:
		g.cannot(at+"/audited", "%s became audited, and its audit columns are NOT NULL on a table that may hold rows; add them by hand with a backfill", name)
	case prev["audited"] == true && cur["audited"] != true:
		audit := names(g.rendering("audit-fields", "columns", "any"))
		for _, k := range []string{"createdAt", "createdBy", "createdByName", "lastModifiedAt", "lastModifiedBy", "lastModifiedByName"} {
			if c := audit[k]; c != "" {
				s.remove(g.dropColumn(t, c), "drop the audit column "+c+" of "+ft)
			}
		}
	case cur["audited"] == true:
		g.widenAudit(s, name, t)
	}
	deleted := names(g.rendering("soft-delete", "column", "any"))["deleted"]
	switch {
	case text(prev["deletion"]) != "soft" && text(cur["deletion"]) == "soft":
		typ, check, _ := g.render(map[string]any{"type": "boolean"}, deleted)
		s.add(g.addColumn(t, g.columnLine(deleted, typ, g.defaults["false"], false)))
		if check != "" {
			s.add(fmt.Sprintf("%s ADD CONSTRAINT ck_%s_%s CHECK (%s)", alter, tn, deleted, check))
		}
	case text(prev["deletion"]) == "soft" && text(cur["deletion"]) != "soft":
		s.remove(g.dropColumn(t, deleted), "drop the soft delete column of "+ft)
	}

	specEntity := obj0(obj0(g.spec["entities"])[name])
	addConstraintOver := func(c string, required any) []string {
		one := map[string]any{"properties": specEntity["properties"], "required": required, "primaryKey": specEntity["primaryKey"],
			"constraints": map[string]any{c: obj0(specEntity["constraints"])[c]}}
		ct := g.constraintsOnly(name, one)
		var out []string
		for _, con := range ct.constraints {
			out = append(out, alter+" ADD "+con)
		}
		return append(out, ct.indexes...)
	}
	addConstraint := func(c string) []string { return addConstraintOver(c, specEntity["required"]) }
	// Until the contract file, a column that becomes required can hold NULL, so
	// a unique constraint of the expand file has the form for that.
	var required []any
	for _, f := range list(specEntity["required"]) {
		if pp[text(f)] == nil || preq[text(f)] {
			required = append(required, f)
		}
	}
	// The expand file leaves a constraint that is the same and not in the way, so
	// the table has the form of the last migration. It writes each other one.
	filteredNow := func(c string) bool {
		if !inTheWay[c] && reflect.DeepEqual(pc[c], cc[c]) {
			return g.filteredUnique(obj0(pc[c]), pp, preq)
		}
		return g.filteredUnique(obj0(cc[c]), cp, requiredSet(map[string]any{"required": required}))
	}
	readers := g.contractReaders(name, t, cc, cp, filteredNow, addConstraint)
	g.warnHashReaders(at, pp, cp, preq, creq, cc, readers)
	for _, c := range sortedKeys(pc) {
		if !inTheWay[c] && (cc[c] == nil || !reflect.DeepEqual(pc[c], cc[c])) {
			s.add(g.dropConstraint(t, c, text(obj0(pc[c])["kind"]), g.filteredUnique(obj0(pc[c]), pp, preq)))
		}
	}
	for _, c := range sortedKeys(cc) {
		if pc[c] == nil || !reflect.DeepEqual(pc[c], cc[c]) {
			for _, stmt := range addConstraintOver(c, required) {
				s.add(stmt)
			}
			continue
		}
		if inTheWay[c] {
			// An older text of its condition is corrected in the contract file.
			g.plainText = g.wrotePlainText() && g.constraintHoldsSpecialText(obj0(cc[c]))
			for _, stmt := range addConstraintOver(c, required) {
				s.add(stmt)
			}
			g.plainText = false
		}
	}
	// The text of a constraint that an older generator wrote for SQL Server or
	// MariaDB may have lost letters. The constraint with every letter can refuse a
	// row that the table took, so it is a contract step.
	for _, c := range sortedKeys(cc) {
		con := obj0(cc[c])
		if pc[c] == nil || !reflect.DeepEqual(pc[c], cc[c]) || !g.wrotePlainText() || !g.constraintHoldsSpecialText(con) {
			continue
		}
		if !readers.constraints[c] {
			s.contract = append(s.contract, g.dropConstraint(t, c, text(con["kind"]), g.filteredUnique(con, pp, preq)))
			s.contract = append(s.contract, addConstraint(c)...)
		}
		s.destructive = append(s.destructive, "write "+c+" of "+ft+" with every letter of its text")
		g.warn(at+"/constraints/"+c, "%s %s; this migration writes the constraint again in the contract file, and that step fails while the table holds rows that the constraint refuses, so correct those rows first", g.lostTextReason(), c)
	}
	s.contract = append(slices.Insert(s.contract, contractFrom, readers.drop...), readers.add...)

	var fks []string
	prel, crel := relationsByVia(prev), relationsByVia(cur)
	for _, via := range sortedKeys(prel) {
		if (crel[via] == nil || !reflect.DeepEqual(prel[via], crel[via])) && !elsewhere(obj0(prel[via])) && !g.keyWidened(name, obj0(prel[via])) {
			s.add(g.dropForeignKey(t, "fk_"+tn+"_"+snake(via)))
		}
	}
	for _, via := range sortedKeys(crel) {
		if (prel[via] == nil || !reflect.DeepEqual(prel[via], crel[via]) || g.keyWidened(name, obj0(crel[via]))) && !elsewhere(obj0(crel[via])) {
			fks = append(fks, g.foreignKey(t, obj0(crel[via])))
		}
	}
	return fks
}

// diffField compares one field that is in both. prev and cur are the field in
// the snapshot of the last migration and in the one of now, both read from
// YAML, so a number that did not change is equal in both; specField is the
// field in the specification.
func (g *gen) diffField(s *steps, t tableRef, at, f string, prev, cur, specField map[string]any, prevReq, curReq bool, prevEnums, curEnums map[string]any) {
	tn, ft, col := t.name, t.full(), snake(f)
	same := func(keys ...string) bool {
		for _, k := range keys {
			if text(prev[k]) != text(cur[k]) {
				return false
			}
		}
		return true
	}
	if !same("$ref", "format", "atRest", "lookup") || !reflect.DeepEqual(prev["type"], cur["type"]) || !reflect.DeepEqual(prev["items"], cur["items"]) {
		g.cannot(at+"/properties/"+f, "the type of %s changed; a column that changes its type is a migration a person writes, in an expand and a contract step", f)
		return
	}
	if !same("default", "generatedDefault") {
		g.cannot(at+"/properties/"+f, "the default of %s changed, which this version does not write; change it by hand in a migration of its own", f)
		return
	}
	// The snapshot keeps a generated default by its name, so a change of
	// the expression type-rendering names for it is no change to the
	// compare above. MariaDB's currentTime is the one such change: before
	// 1.4.1 it was CURRENT_TIMESTAMP, which writes the engine's own form
	// into the VARCHAR(35) of an instant (BUG-044, BUG-051).
	// A project that stays behind at an older version, or names
	// CURRENT_TIMESTAMP in an override, gets no step.
	if now := g.defaults["currentTime"]; g.dialect == "mariadb" && text(cur["generatedDefault"]) == "currentTime" &&
		versionBefore(g.previous, "1.4.1") && !versionBefore(g.version, "1.4.1") && now != "" && now != "CURRENT_TIMESTAMP" {
		s.add(g.setDefault(t, col, now))
		g.warn(at+"/properties/"+f, "the last migration's snapshot is of type-rendering %s, whose currentTime on mariadb is CURRENT_TIMESTAMP, so a row whose %s it filled holds '2006-01-02 15:04:05' in the session's time zone rather than the instant's UTC text; this migration sets the default to %s, and the rows written before it are converted in a migration a person writes", orUnknown(g.previous), col, now)
	}
	newDefault := ""
	if d, ok := specField["default"].(string); ok && g.lostLetters(d) && g.dialect == "mariadb" {
		newDefault = g.setDefault(t, col, g.quote(d))
		g.warn(at+"/properties/"+f, "%s the default of %s; this migration sets the default again, and a person corrects the rows that took it", g.lostTextReason(), col)
	} else if ok && g.lostLetters(d) {
		g.warn(at+"/properties/"+f, "%s the default of %s; the server gave that default a name of its own, so no migration changes it here; set it to %s in a migration of your own, and correct the rows that took it", g.lostTextReason(), col, g.quote(d))
	}
	prevNullable, curNullable := !prevReq || nullType(prev), !curReq || nullType(specField)
	if text(cur["atRest"]) == "encrypted" {
		if prevNullable != curNullable {
			g.diffEncryptedNullable(s, t, f, specField, curNullable)
		}
		if newDefault != "" {
			s.add(newDefault)
		}
		return // the ciphertext type does not follow the field's width
	}
	prevShape := withValues(prev, prevEnums)
	oldTyp, oldCheck, ok1 := g.renderBefore(prevShape, col)
	newTyp, newCheck, ok2 := g.render(specField, col)
	if !ok1 || !ok2 {
		return // a missing row is reported by the table
	}
	recordedValues := text(g.previousValueChecks[valueCheckKey(strings.TrimPrefix(at, "/entities/"), f)])
	was, wasTyped := g.typedEnumOf(prevShape, oldTyp, col)
	is, isTyped := g.typedEnumOf(specField, newTyp, col)
	if l, _, _ := g.defaultLiteral(specField, newTyp); l != "" && l != g.literal(specField["default"]) && !g.hadDefaultLiteral(specField, newTyp) {
		value := text(specField["default"])
		// An older generator wrote the default as the design does, but for a
		// value of an enum whose check the snapshot records. An enum that is
		// new or gets its first check sets its own default (diffTypedEnum).
		has := recordedValues != "" && was.literals[value] != ""
		gets := recordedValues == "" && is.check != "" && is.literals[value] != ""
		if !has && !gets {
			newDefault = g.setDefault(t, col, l)
			g.warn(at+"/properties/"+f, "the last migration's snapshot does not say that the default of %s is written as a literal of its column on %s, so the table can have the text of the design; this migration sets the default again, and a person corrects the rows that took it", col, g.dialect)
		}
	}
	// A MODIFY of MariaDB writes the whole column, and drops a default that it
	// does not name. The default with every letter comes at the end of the
	// expand file, or after the new check of the contract file, so a step of
	// the expand file keeps the one that the table has. A plain text whose
	// backslash takes its closing quote is not one that a table has.
	def := g.columnDefault(specField, newTyp, col)
	expandDef := def
	if d, ok := specField["default"].(string); ok && g.dialect == "mariadb" && g.lostLetters(d) && !takesQuote.MatchString(d) {
		expandDef = plainQuote(d)
	}
	expandFrom, contractFrom := len(s.expand), len(s.contract)
	oldRow, newRow := g.rowOf(prevShape), g.rowOf(specField)
	entity := strings.TrimPrefix(at, "/entities/")
	toEnum := g.pairTextToEnum(prevShape, specField, oldTyp, newTyp)
	pairText := toEnum || g.isPlainText(prevShape) && g.isPlainText(specField)
	// The error comes before the warning that leaves the column: the expand file
	// adds a new key or index, and SQL Server has none over NVARCHAR(MAX).
	if (toEnum || pairText && oldTyp == maxText) && textWidth(newTyp) < textWidth(oldTyp) {
		if what := g.indexOver(entity, f); what != "" {
			g.cannot(at+"/properties/"+f, "%s moves from %s to %s, and sqlserver refuses a narrower column while %s reads it; drop what is named, change the column and add it again, by hand", col, oldTyp, newTyp, what)
			return
		}
	}
	if pairText && oldTyp != newTyp && (oldTyp == maxText || newTyp == maxText) {
		if what := g.holdsType(entity, f, prev, oldTyp == maxText); what != "" {
			g.warn(at+"/properties/"+f, "%s is %s and must be %s %s, and sqlserver refuses that change while %s, so no migration changes it here; drop what is named, change the column and add it again in a migration of your own", col, oldTyp, newTyp, widthReason(specField), what)
			newTyp = oldTyp
		}
	}
	if g.bytePairs && !g.previousBytePairs && g.isWideEnum(g.enumValues(prevShape)) && oldTyp != newTyp {
		g.warn(at+"/properties/"+f, "the last migration's snapshot is of a specarch-gen-sql that counted a letter outside the basic plane, such as an emoji, as one in the width of a column, and sqlserver counts it as two, so %s is %s and cannot hold the longest value of its enum; this migration makes it %s", col, oldTyp, newTyp)
	}
	expandTyp := newTyp // the type of the column after the expand file
	if oldTyp != newTyp {
		switch {
		case oldRow != newRow && !pairText:
			g.cannot(at+"/properties/"+f, "%s moves from %s to %s on %s, a change of column type the engine does not make in place; write it by hand", f, oldTyp, newTyp, g.dialect)
			return
		case pairText && textWidth(newTyp) >= textWidth(oldTyp), !pairText && g.wider(newRow, prevShape, specField):
			// MariaDB and SQL Server write NULL or NOT NULL with the type. NOT
			// NULL fails while a row holds NULL, so a column that was nullable
			// stays so until the contract file.
			s.add(g.alterType(t, col, newTyp, expandDef, prevNullable || curNullable))
			g.widen(entity, f)
			g.olderText = g.olderText || g.isPairText(prevShape) && !g.previousPairText
		default:
			if what := g.keyOver(entity, f); what != "" && g.dialect == "sqlserver" {
				g.cannot(at+"/properties/"+f, "%s gets narrower, from %s to %s, and sqlserver refuses that while %s reads it (Msg 5074); drop what is named, change the column and add it again, by hand", col, oldTyp, newTyp, what)
				return
			}
			expandTyp = oldTyp
			g.contractColumns[f] = true
			s.remove(g.alterType(t, col, newTyp, def, curNullable), "narrow "+col+" of "+ft+" to "+newTyp)
		}
	}
	nullability := func() {
		switch {
		case prevNullable && !curNullable:
			g.contractColumns[f] = true
			s.remove(g.setNullable(t, col, newTyp, def, false), "make "+col+" of "+ft+" NOT NULL")
		case !prevNullable && curNullable:
			s.add(g.setNullable(t, col, expandTyp, expandDef, true))
		}
	}
	if wasTyped || isTyped || recordedValues != "" {
		nullability()
		g.diffTypedEnum(s, t, at, f, prevShape, specField, recordedValues, newCheck, expandFrom, contractFrom)
		if newDefault != "" {
			s.add(newDefault)
		}
		return
	}
	// The check of an enum on MariaDB and SQL Server compares the words as
	// the design writes them from 1.4.2. The snapshot records that check, so
	// the old one is rendered as the table has it, and a project whose
	// override keeps the plain IN gets the new check when it takes the
	// override away.
	// A recorded check may be empty: an override whose enum row has none.
	// The record is of the string enum row, so it says nothing of the check
	// of another field.
	compares, lost, recorded := false, false, ""
	oldValues := g.enumValues(prevShape)
	if g.stringEnum(prevShape) && recordsEnumCheck(g.dialect) {
		recorded = g.previousEnumCheck
		known := g.previousHasEnumCheck
		switch {
		case known:
		case g.overridden("type-rendering", "types", g.dialect):
			// Which check the table has is not known: an override that was
			// there before the record may compare exactly already.
			if g.stringEnum(specField) {
				g.warn(at+"/properties/"+f, "the last migration's snapshot does not record the check of %s on %s, and an override of this project gives the types, so the table is taken to have the check of today's rows; if it has another check, write it again in a migration of your own", col, g.dialect)
			}
		default:
			recorded, known = plainEnumCheck, true // the shipped check before 1.4.2 (BUG-097)
		}
		now := g.enumCheckPattern()
		if !known {
			recorded = now
		}
		// An older generator wrote the values for SQL Server without the N
		// prefix, and for MariaDB with one backslash, so its check may hold
		// another letter.
		lost = newCheck != "" && strings.Contains(recorded, "{values}") && g.lostLetters(oldValues...)
		switch {
		case lost:
			oldCheck = enumCheck(recorded, g.name(col), quoted(oldValues, plainQuote))
		case known:
			oldCheck = enumCheck(recorded, g.name(col), quoted(oldValues, g.quote))
		}
		compares = known && newCheck != "" && recorded != now && now != plainEnumCheck
	}
	if oldCheck != newCheck {
		ck := "ck_" + tn + "_" + col
		add := func(check string) string {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s)", t.sql(g.dialect), ck, check)
		}
		drop := ""
		if oldCheck != "" {
			drop = g.dropConstraint(t, ck, "check", false)
		}
		switch {
		case compares || lost:
			// The check refuses values that the database took before, so it
			// is a contract step. The old check holds until then. Where a
			// value is new, the expand file lets it in with a check of the
			// old form over the old and the new values.
			if added := newValues(oldValues, g.enumValues(specField)); len(added) > 0 && drop != "" {
				values := quoted(oldValues, g.quote)
				if lost {
					// The rows hold the old values as the server read them
					// from the plain text, and the service writes each letter.
					// A plain text whose backslash takes its closing quote
					// was never read.
					values = nil
					for _, v := range oldValues {
						if g.dialect != "mariadb" || !takesQuote.MatchString(v) {
							values = append(values, plainQuote(v))
						}
					}
					for _, v := range oldValues {
						if g.special(v) {
							values = append(values, g.quote(v))
						}
					}
				}
				s.add(drop)
				s.add(add(enumCheck(recorded, g.name(col), append(values, quoted(added, g.quote)...))))
			}
			if drop != "" {
				s.contract = append(s.contract, drop)
			}
			what := "compare the values of " + col + " of " + ft + " as the design writes them"
			differs := "differs from the check now"
			if recorded == "" {
				differs = "is none"
			}
			if compares && recorded == plainEnumCheck {
				what = "refuse another case and a trailing space in " + col + " of " + ft
				differs = "also accepts a value in another case or with a trailing space"
			}
			if lost {
				what += ", with every letter of each value"
				g.warn(at+"/properties/"+f, "%s the check of %s; this migration writes the check again in the contract file, and that step fails while a row holds a value that the new check refuses, so correct those rows first", g.lostTextReason(), col)
			}
			if enumShrank(prevShape, specField, g) {
				what += ", and allow fewer values in it"
			}
			s.remove(add(newCheck), what)
			if compares {
				g.warn(at+"/properties/"+f, "the last migration's snapshot is of type-rendering %s, whose check of %s on %s %s; this migration writes the check again in the contract file, and that step fails while a row holds a value that the new check refuses, so correct those rows first", orUnknown(g.previous), col, g.dialect, differs)
			}
		case newCheck != "" && len(oldValues) == 0 && len(g.enumValues(specField)) > 0:
			// The field was no enum, so the version that runs can write a value
			// outside the list. A check of the old row holds until then.
			if drop != "" {
				s.contract = append(s.contract, drop)
			}
			s.remove(add(newCheck), "allow only the values of the enum in "+col+" of "+ft)
		default:
			if drop != "" {
				s.add(drop)
			}
			switch {
			case newCheck == "":
			case enumShrank(prevShape, specField, g):
				s.remove(add(newCheck), "allow fewer values in "+col+" of "+ft)
			default:
				s.add(add(newCheck))
			}
		}
	}
	nullability()
	// The old check of an enum refuses the default with every letter, so there
	// it waits for the new check.
	switch {
	case newDefault == "":
	case lost:
		s.contract = append(s.contract, newDefault)
	default:
		s.add(newDefault)
	}
}

// diffEncryptedNullable writes whether the column of an encrypted field, and the
// hash beside it, can be NULL now. NOT NULL fails while a row holds NULL, so it
// is a step of the contract file.
func (g *gen) diffEncryptedNullable(s *steps, t tableRef, f string, field map[string]any, nullable bool) {
	enc := names(g.rendering("encrypted-column", "column", g.dialect))
	ft, col := t.full(), snake(f)
	set := func(c, typ, def string) {
		if nullable {
			s.add(g.setNullable(t, c, typ, def, true))
			return
		}
		s.remove(g.setNullable(t, c, typ, def, false), "make "+c+" of "+ft+" NOT NULL")
	}
	set(col, enc["ciphertext"], g.columnDefault(field, enc["ciphertext"], col))
	if text(field["lookup"]) != "hash" {
		return
	}
	hash := col + names(g.rendering("encrypted-column", "column", "any"))["hashSuffix"]
	set(hash, enc["hash"], "")
}

// takesQuote finds a backslash that MariaDB reads as an escape of the quote
// after it, or of the closing quote of the text.
var takesQuote = regexp.MustCompile(`(^|[^\\])(\\\\)*\\('|$)`)

// withValues is a field with the values of its enum in place of the reference
// to it, also in the items of a list. A field of the last snapshot takes the
// values that the enum had then.
func withValues(field, enums map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range field {
		out[k] = v
	}
	if name, ok := strings.CutPrefix(text(field["$ref"]), "#/enums/"); ok {
		out["enum"] = obj0(enums[name])["enum"]
		delete(out, "$ref")
		out["type"] = "string"
	}
	if items, ok := obj(field["items"]); ok {
		out["items"] = withValues(items, enums)
	}
	return out
}

// renderBefore is render as the last migration wrote the width of an enum and
// of a text column.
func (g *gen) renderBefore(field map[string]any, column string) (typ, check string, ok bool) {
	now := g.bytePairs
	g.bytePairs, g.asBefore = now && g.previousBytePairs, true
	typ, check, ok = g.render(field, column)
	g.bytePairs, g.asBefore = now, false
	return typ, check, ok
}

// rowOf is the render pattern of the row that renders a field.
func (g *gen) rowOf(field map[string]any) string {
	t, _, _ := g.renderPattern(field)
	return t
}

// wider reports whether a field holds at least what it held: a longer
// maxLength, or more precision at the same scale. The column of an enum is
// as wide as its longest value where the row says so, whatever its maxLength.
// A list whose row writes the type of its items is as wide as they are.
func (g *gen) wider(row string, prev, cur map[string]any) bool {
	if strings.Contains(row, "{items}") {
		items := obj0(cur["items"])
		return g.wider(g.rowOf(items), obj0(prev["items"]), items)
	}
	if strings.Contains(row, "{longestValue}") {
		return longestValue(g.enumValues(cur), g.bytePairs) >= longestValue(g.enumValues(prev), g.bytePairs && g.previousBytePairs)
	}
	n := func(m map[string]any, k string) int {
		var v int
		fmt.Sscan(text(m[k]), &v)
		return v
	}
	if text(prev["scale"]) != text(cur["scale"]) && cur["scale"] != nil {
		return false
	}
	return n(cur, "maxLength") >= n(prev, "maxLength") && n(cur, "precision") >= n(prev, "precision")
}

// plainEnumCheck is the check of an enum that compares under the collation
// of the column.
const plainEnumCheck = "{column} IN ({values})"

// recordsEnumCheck reports whether a snapshot records the check of an enum:
// on the dialects whose plain check follows the collation of the database.
func recordsEnumCheck(dialect string) bool { return dialect == "mariadb" || dialect == "sqlserver" }

// stringEnum reports whether the string enum row renders a field: a string
// with enum values and no format that has a row of its own. An integer enum,
// or an enum of dates, has another row, and its check is typedEnumOf's.
func (g *gen) stringEnum(field map[string]any) bool {
	s := typerows.ShapeOf(field)
	for _, r := range g.rows {
		if s.Format != "" && r.Format == s.Format {
			return false
		}
	}
	return s.Type == "string" && s.Enum
}

// enumCheckPattern is the check of the row that renders an enum now.
func (g *gen) enumCheckPattern() string {
	row, _ := typerows.Match(typerows.ShapeOf(map[string]any{"type": "string", "enum": []any{"a"}}), g.rows)
	return row.Check
}

// enumCheck writes a check pattern for a column and the literals of its
// values.
func enumCheck(pattern, col string, literals []string) string {
	return strings.NewReplacer("{column}", col, "{values}", strings.Join(literals, ", ")).Replace(pattern)
}

func quoted(values []string, quote func(string) string) []string {
	var out []string
	for _, v := range values {
		out = append(out, quote(v))
	}
	return out
}

// newValues are the values that the old ones do not have.
func newValues(old, cur []string) []string {
	var out []string
	for _, v := range cur {
		if !slices.Contains(old, v) {
			out = append(out, v)
		}
	}
	return out
}

// lostLetters reports whether the engine may have changed a letter of texts
// that the last migration wrote.
func (g *gen) lostLetters(texts ...string) bool {
	return g.wrotePlainText() && slices.ContainsFunc(texts, g.special)
}

// wrotePlainText reports whether the last migration is of an older generator,
// which wrote every text for SQL Server without the N prefix and a backslash
// for MariaDB once.
func (g *gen) wrotePlainText() bool { return textRecords[g.dialect] != "" && !g.previousKeptText }

// lostTextReason says why the engine may hold another text than the design. The
// name of what holds the text follows it.
func (g *gen) lostTextReason() string {
	how := "without the N prefix, so the server may have changed a letter in"
	if g.dialect == "mariadb" {
		how = "with a backslash written once, so the server may have dropped the backslash or changed the letter after it in"
	}
	return "the last migration's snapshot is of a specarch-gen-sql that wrote text for " + g.dialect + " " + how
}

// enumShrank reports whether an enum lost a value.
func enumShrank(prev, cur map[string]any, g *gen) bool {
	have := map[string]bool{}
	for _, v := range g.enumValues(cur) {
		have[v] = true
	}
	for _, v := range texts(list(prev["enum"])) {
		if !have[v] {
			return true
		}
	}
	return false
}

func requiredSet(e map[string]any) map[string]bool {
	out := map[string]bool{}
	for _, r := range list(e["required"]) {
		out[text(r)] = true
	}
	return out
}

func relationsByVia(e map[string]any) map[string]any {
	out := map[string]any{}
	for _, r := range obj0(e["relations"]) {
		rel := obj0(r)
		if k := text(rel["kind"]); (k == "many-to-one" || k == "one-to-one") && text(rel["via"]) != "" {
			out[text(rel["via"])] = rel
		}
	}
	return out
}

// filteredUnique reports whether a unique constraint was written as a
// filtered index: one with a condition, or on SQL Server one over a
// nullable column.
func (g *gen) filteredUnique(c, props map[string]any, req map[string]bool) bool {
	if text(c["kind"]) != "unique" {
		return false
	}
	if text(c["where"]) != "" {
		return true // a partial unique index on the engines that write one
	}
	return g.dialect == "sqlserver" && nullableKey(c, props, req)
}

// nullableKey reports whether a column of a unique constraint can hold NULL.
func nullableKey(c, props map[string]any, req map[string]bool) bool {
	return slices.ContainsFunc(texts(list(c["fields"])), func(f string) bool { return !req[f] || nullType(obj0(props[f])) })
}

// The statements, per dialect.

func (g *gen) addColumn(ref tableRef, line string) string {
	t := ref.sql(g.dialect)
	switch g.dialect {
	case "oracle":
		return "ALTER TABLE " + t + " ADD (" + line + ")"
	case "sqlserver":
		return "ALTER TABLE " + t + " ADD " + line
	}
	return "ALTER TABLE " + t + " ADD COLUMN " + line
}

func (g *gen) dropColumn(t tableRef, c string) string {
	return "ALTER TABLE " + t.sql(g.dialect) + " DROP COLUMN " + g.name(c)
}

// alterType changes the type of a column. MariaDB writes the whole column again,
// so its statement names the default def too, or "" for a column without one;
// the other engines keep the default that the column has.
func (g *gen) alterType(ref tableRef, c, typ, def string, nullable bool) string {
	t := ref.sql(g.dialect)
	c = g.name(c)
	null := " NOT NULL"
	if nullable {
		null = " NULL"
	}
	switch g.dialect {
	case "postgresql":
		return "ALTER TABLE " + t + " ALTER COLUMN " + c + " TYPE " + typ
	case "sqlserver":
		return "ALTER TABLE " + t + " ALTER COLUMN " + c + " " + typ + null
	case "oracle":
		return "ALTER TABLE " + t + " MODIFY (" + c + " " + typ + ")"
	}
	if def != "" {
		typ += " DEFAULT " + def
	}
	return "ALTER TABLE " + t + " MODIFY " + c + " " + typ + null
}

func (g *gen) setNullable(ref tableRef, column, typ, def string, nullable bool) string {
	t, c := ref.sql(g.dialect), g.name(column)
	switch g.dialect {
	case "postgresql":
		if nullable {
			return "ALTER TABLE " + t + " ALTER COLUMN " + c + " DROP NOT NULL"
		}
		return "ALTER TABLE " + t + " ALTER COLUMN " + c + " SET NOT NULL"
	case "oracle":
		if nullable {
			return "ALTER TABLE " + t + " MODIFY (" + c + " NULL)"
		}
		return "ALTER TABLE " + t + " MODIFY (" + c + " NOT NULL)"
	}
	return g.alterType(ref, column, typ, def, nullable)
}

func (g *gen) dropConstraint(ref tableRef, name, kind string, filtered bool) string {
	t := ref.sql(g.dialect)
	if filtered && g.dialect == "postgresql" {
		return "DROP INDEX " + ref.sqlIn(g.dialect, name)
	}
	name = g.name(name)
	switch {
	case filtered:
		return "DROP INDEX " + name + " ON " + t
	case g.dialect == "mariadb" && kind == "unique":
		return "ALTER TABLE " + t + " DROP INDEX " + name
	}
	return "ALTER TABLE " + t + " DROP CONSTRAINT " + name
}

// diffIndexes drops the plain indexes of a table that are gone or changed
// and creates the new ones, after its columns; an index holds no data, so
// both are expand steps (ADR-121).
func (g *gen) diffIndexes(s *steps, name string, prev, cur []any) {
	t := g.tableOf(name)
	key := func(ix any) string { return fmt.Sprint(obj0(ix)["name"], obj0(ix)["columns"]) }
	had, has := map[string]bool{}, map[string]bool{}
	for _, ix := range prev {
		had[key(ix)] = true
	}
	for _, ix := range cur {
		has[key(ix)] = true
	}
	for _, ix := range prev {
		if !has[key(ix)] {
			s.add(g.dropIndex(t, text(obj0(ix)["name"])))
		}
	}
	for _, ix := range cur {
		if !had[key(ix)] {
			s.add(g.createIndex(plainIndex{text(obj0(ix)["name"]), texts(list(obj0(ix)["columns"]))}, t))
		}
	}
}

// dropIndex drops a plain index: SQL Server and MariaDB name its table,
// PostgreSQL and Oracle its namespace.
func (g *gen) dropIndex(t tableRef, name string) string {
	if g.dialect == "sqlserver" || g.dialect == "mariadb" {
		return "DROP INDEX " + g.name(name) + " ON " + t.sql(g.dialect)
	}
	return "DROP INDEX " + t.sqlIn(g.dialect, name)
}

func (g *gen) dropForeignKey(ref tableRef, name string) string {
	t := ref.sql(g.dialect)
	if g.dialect == "mariadb" {
		return "ALTER TABLE " + t + " DROP FOREIGN KEY " + name
	}
	return "ALTER TABLE " + t + " DROP CONSTRAINT " + name
}

// elsewhere says whether a relation leads to another specification's
// entity, whose table is in another database, so it has no foreign key.
func elsewhere(rel map[string]any) bool {
	dep, _, ok := strings.Cut(text(rel["target"]), "#")
	return ok && dep != ""
}

// versionBefore reports whether version a comes before b, by their dotted
// numbers; a version that cannot be read comes before every other.
func versionBefore(a, b string) bool {
	var x, y [3]int
	if n, _ := fmt.Sscanf(a, "%d.%d.%d", &x[0], &x[1], &x[2]); n != 3 {
		return true
	}
	fmt.Sscanf(b, "%d.%d.%d", &y[0], &y[1], &y[2])
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

func orUnknown(v string) string {
	if v == "" {
		return "unknown"
	}
	return v
}
