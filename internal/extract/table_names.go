package extract

import (
	"fmt"

	"go.yaml.in/yaml/v3"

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
	cite                         *yaml.Node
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
// asks about the tables whose names the entities do not give: generate sql
// makes a name from the entity's own, such as desk.desk_loans for desk.loans.
// It is one should question, at each such entity, since one run with the
// fragment gives every name, and the SQL waits for it. It gives the name of
// each table and the name that generate sql makes. ok is false when each
// entity gives the name of its table.
func tableNamesNotHeld(source string, tables []namedTable) (h notHeld, ok bool) {
	var names, maps []string
	var cites []*yaml.Node
	for _, t := range tables {
		namespace, declared := "", t.name
		if holdsNamespace(t.schema) {
			namespace = t.schema
		}
		if t.schema != "public" {
			declared = t.schema + "." + t.name
		}
		made := gensql.TableName(t.entity, namespace, "")
		if made == declared {
			continue
		}
		if h.clause == "" {
			h.clause = t.clause
		}
		h.blocks = append(h.blocks, "#/entities/"+t.entity)
		names = append(names, declared)
		maps = append(maps, fmt.Sprintf("%s to %s (not %s)", t.entity, declared, made))
		cites = append(cites, t.cite)
	}
	if len(names) == 0 {
		return h, false
	}
	option := fmt.Sprintf("specarch extract %s with --implementation-out", source)
	entities, held, mappings := "each of these entities to its table", "the names of the tables "+joinAnd(names)+" are", "the mappings"
	if len(names) == 1 {
		entities, held, mappings = "this entity to its table", "the name of the table "+names[0]+" is", "the mapping"
	}
	h.text = fmt.Sprintf("%s physical design, which an implementation file holds; run %s to write %s", held, option, mappings)
	h.should = &heldQuestion{
		question: fmt.Sprintf("Does an implementation file map %s: %s?", entities, joinAnd(maps)),
		why:      fmt.Sprintf("The name of a table is physical design, so the mapping of its entity holds it. Without the mapping, specarch generate sql makes the name from the name of the entity, which is not the name in the source. A run of %s writes %s.", option, mappings),
		cites:    cites,
	}
	return h, true
}
