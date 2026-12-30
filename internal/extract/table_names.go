package extract

import (
	"fmt"

	"github.com/SpecArch/specarch/internal/gensql"
)

// The name of a table (ADR-265). An entity names the schema of its table as
// its namespace and does not hold the table's own name, which is physical
// design: the mapping of the entity holds it. Every reader that knows the
// tables of a database writes the name by the rules here, so that two readers
// of one table give the same name.

// namedTable is a table that a reader read as an entity, with where the
// source says it.
type namedTable struct {
	schema, name, entity, clause string
}

// mappedTable is the table as the mapping of its entity names it: alone,
// since the entity names its schema. The schema stays in it only where the
// entity cannot name it, so that generate sql stops for it (ADR-265).
func mappedTable(schema, name string) string {
	if schema != "public" && !holdsNamespace(schema) {
		return schema + "." + name
	}
	return name
}

// namespaceWhy is why a reader asks for the namespace of a schema whose name
// no namespace can hold. mapped says whether the run writes the mappings:
// generate sql stops for such a mapping, and without one it has no schema to
// stop for.
func namespaceWhy(schema string, mapped bool) string {
	why := fmt.Sprintf("An entity names the schema of its table as its namespace, in snake_case, and %s is not in snake_case. ", schema)
	if mapped {
		return why + "specarch generate sql refuses the mapping until the entity has a namespace and the mapping names the table alone."
	}
	return why + "Without a mapping of the table, specarch generate sql writes the table with no schema until the entity has a namespace."
}

// tableNamesNotHeld is what a reader that writes no implementation fragment
// says about the tables whose names the entities do not give: generate sql
// makes a name from the entity's own, such as desk.desk_loans for desk.loans.
// It is one thing, at each such entity, since one run with the fragment gives
// every name. ok is false when each entity gives the name of its table.
func tableNamesNotHeld(source string, tables []namedTable) (h notHeld, ok bool) {
	var first, derived string
	for _, t := range tables {
		namespace, qualified := "", t.name
		if holdsNamespace(t.schema) {
			namespace = t.schema
		}
		if t.schema != "public" {
			qualified = t.schema + "." + t.name
		}
		made := gensql.TableName(t.entity, namespace, "")
		if made == qualified {
			continue
		}
		if first == "" {
			first, derived, h.clause = t.schema+"."+t.name, made, t.clause
		}
		h.blocks = append(h.blocks, "#/entities/"+t.entity)
	}
	if first == "" {
		return h, false
	}
	others := ""
	if n := len(h.blocks) - 1; n > 0 {
		others = fmt.Sprintf("; the same holds for %s", plural(n, "other table"))
	}
	h.text = fmt.Sprintf("table %s: its name is physical design, which an implementation file holds under the entity's mapping, and without the mapping specarch generate sql names the table %s%s; run specarch extract %s with --implementation-out to write the mapping", first, derived, others, source)
	return h, true
}
