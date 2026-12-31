package gensql

import (
	"slices"
	"strings"
)

// What reads a column on SQL Server (ADR-275). The server refuses a narrower
// type and NOT NULL while a unique constraint or an index reads the column, and
// NULL while the condition of an index reads it (Msg 5074). So the migration
// drops what reads the column, changes the column, and adds it again.

// readersOf are the statements that drop what reads the columns of the contract
// file, before the first of them changes, and that add it again after the last.
type readersOf struct {
	constraints map[string]bool // the unique constraints among them, by name
	drop, add   []string
}

// readsOptional reports whether a unique constraint has to go before a column
// can hold NULL: its condition reads the column, or its key gets its first
// column that can. SQL Server takes one NULL in a unique constraint, so the key
// becomes a filtered index then. A person changes the form of a constraint for
// an encrypted field.
func (g *gen) readsOptional(con, prev, cur map[string]any, prevReq, curReq map[string]bool) bool {
	if g.dialect != "sqlserver" || text(con["kind"]) != "unique" {
		return false
	}
	becomes := func(f string) bool {
		return cur[f] != nil && prevReq[f] && !curReq[f] && !nullType(obj0(prev[f])) && text(obj0(cur[f])["atRest"]) != "encrypted"
	}
	if !nullableKey(con, prev, prevReq) && slices.ContainsFunc(texts(list(con["fields"])), becomes) {
		return true
	}
	return slices.ContainsFunc(sortedKeys(prev), func(f string) bool { return becomes(f) && reads(text(con["where"]), f) })
}

// contractReaders are the unique constraints and the plain indexes over the
// columns that the contract file changes. The expand file has written those of
// the design now, a unique constraint in the form that required gives it, and
// they come back in the form of a first migration.
func (g *gen) contractReaders(entity string, t tableRef, constraints, props map[string]any, required map[string]bool, add func(string) []string) readersOf {
	out := readersOf{constraints: map[string]bool{}}
	if g.dialect != "sqlserver" || len(g.contractColumns) == 0 {
		return out
	}
	for _, c := range sortedKeys(constraints) {
		con := obj0(constraints[c])
		if text(con["kind"]) == "unique" && slices.ContainsFunc(sortedKeys(props), func(f string) bool { return g.contractColumns[f] && uniqueReads(con, f) }) {
			out.constraints[c] = true
			out.drop = append(out.drop, g.dropConstraint(t, c, "unique", g.filteredUnique(con, props, required)))
			out.add = append(out.add, add(c)...)
		}
	}
	for _, ix := range g.plainIndexes(entity, t.name, obj0(obj0(obj0(g.spec["entities"])[entity])["properties"])) {
		if slices.ContainsFunc(sortedKeys(props), func(f string) bool { return g.contractColumns[f] && slices.Contains(ix.Columns, snake(f)) }) {
			out.drop = append(out.drop, g.dropIndex(t, ix.Name))
			out.add = append(out.add, g.createIndex(ix, t))
		}
	}
	return out
}

// uniqueReads reports whether a unique constraint has a field in its key or in
// its condition.
func uniqueReads(con map[string]any, field string) bool {
	return slices.Contains(texts(list(con["fields"])), field) || reads(text(con["where"]), field)
}

// warnHashReaders names the unique constraints that keep the contract file from
// making the hash of an encrypted field NOT NULL. Only a unique constraint reads
// the hash: a plain index is over the ciphertext, and no condition can read an
// encrypted field. One that the contract file drops for a plain field beside it
// is not in the way.
func (g *gen) warnHashReaders(at string, prev, cur map[string]any, prevReq, curReq map[string]bool, constraints map[string]any, dropped readersOf) {
	if g.dialect != "sqlserver" {
		return
	}
	for _, f := range sortedKeys(cur) {
		field := obj0(cur[f])
		if prev[f] == nil || text(field["atRest"]) != "encrypted" || text(field["lookup"]) != "hash" || prevReq[f] || !curReq[f] || nullType(field) {
			continue
		}
		var over []string
		for _, c := range sortedKeys(constraints) {
			if con := obj0(constraints[c]); text(con["kind"]) == "unique" && !dropped.constraints[c] && slices.Contains(texts(list(con["fields"])), f) {
				over = append(over, c)
			}
		}
		if len(over) > 0 {
			hash := snake(f) + names(g.rendering("encrypted-column", "column", "any"))["hashSuffix"]
			g.warn(at+"/properties/"+f, "the contract file makes %s NOT NULL, and sqlserver refuses that step while a unique constraint reads the column (Msg 5074), here %s; drop each one before the contract file runs, and add it again after it, in the form that a first migration gives it", hash, strings.Join(over, " and "))
		}
	}
}

// keyOver names the primary key or the foreign key of the design that reads a
// column. A foreign key of another table can name the column of a primary key,
// and the two columns of a foreign key have one width, so a person makes such a
// column narrower.
func (g *gen) keyOver(entity, field string) string {
	e := obj0(obj0(g.spec["entities"])[entity])
	if slices.Contains(texts(list(e["primaryKey"])), field) {
		return "the primary key"
	}
	if rel := obj0(relationsByVia(e)[field]); rel != nil && !elsewhere(rel) {
		return "the foreign key fk_" + ownName(g.tableName(entity)) + "_" + snake(field)
	}
	return ""
}
