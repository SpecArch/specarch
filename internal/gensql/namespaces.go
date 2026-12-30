package gensql

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/SpecArch/specarch/internal/ownership"
)

// The namespace of an entity (ADR-265): the schema of the database in which
// its table stands. A statement names the table with its namespace, such as
// lending.loans. The names of its constraints, indexes and policies are made
// of the table's own name, since a dot cannot stand in them. An entity with
// no namespace whose mapping names a schema is refused by generate sql.

// tableRef is a table or a view: its own name, and the namespace it stands
// in or "".
type tableRef struct {
	namespace, name string
}

// full is the name without quotes, for a message and for another generator; a
// statement takes sql.
func (t tableRef) full() string { return t.in(t.name) }

// in is a name in the namespace of the table.
func (t tableRef) in(name string) string {
	if t.namespace == "" {
		return name
	}
	return t.namespace + "." + name
}

// inNamespace is a name in a namespace. A mapping may name the same
// namespace already, and it is not written twice.
func inNamespace(namespace, name string) tableRef {
	if namespace != "" {
		name = strings.TrimPrefix(name, namespace+".")
	}
	return tableRef{namespace, name}
}

// tableOf is the table of an entity of the specification.
func (g *gen) tableOf(entity string) tableRef {
	return tableFor(entity, namespaceOf(obj0(g.spec["entities"]), entity), text(obj0(obj0(g.impl.Content["mappings"])["#/entities/"+entity])["target"]))
}

// tableIn is the table of an entity as the snapshot's mappings name it.
func tableIn(entity, namespace string, mappings map[string]any) tableRef {
	return tableFor(entity, namespace, text(mappings["#/entities/"+entity]))
}

// tableFor is an entity's table: the mapping's when its target names one
// (table loans), otherwise the entity's name in snake case.
func tableFor(entity, namespace, target string) tableRef {
	if rest, ok := strings.CutPrefix(target, "table "); ok {
		if i := strings.IndexAny(rest, " ,"); i >= 0 {
			rest = rest[:i]
		}
		if rest != "" {
			return inNamespace(namespace, rest)
		}
	}
	return inNamespace(namespace, snake(entity))
}

// TableName is the name a statement uses for the table of an entity, for a
// reader of the specification that writes no SQL, such as a document.
func TableName(entity, namespace, target string) string {
	return tableFor(entity, namespace, target).full()
}

// Qualify is a name in a namespace, as a statement writes it, for a
// generator that names a table or a view by its own rule.
func Qualify(namespace, name string) string { return inNamespace(namespace, name).full() }

// viewRef is a view of the specification.
func (g *gen) viewRef(name string, view map[string]any) tableRef {
	return viewOf(name, namespaceOf(obj0(g.spec["entities"]), text(view["from"])), obj0(g.impl.Content["mappings"]))
}

// namespaceOf is the namespace of an entity, or "".
func namespaceOf(entities map[string]any, entity string) string {
	return text(obj0(entities[entity])["namespace"])
}

// checkNamespace reports a mapping that puts the table in another namespace
// than the design does.
func (g *gen) checkNamespace(entity string, t tableRef) {
	if t.namespace != "" && strings.Contains(t.name, ".") {
		g.problem("/entities/"+entity+"/namespace", "%s stands in the namespace %s, and its mapping names the table %s; take the schema out of the mapping, or correct the namespace", entity, t.namespace, t.name)
	}
}

// namespaceForm is the form the meta-model gives namespace: snake_case.
var namespaceForm = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// checkMappedSchema reports a mapping that names the schema of a table whose
// entity has no namespace: the names of the constraints and indexes are made
// of the table's name, and no engine reads one that holds a dot. Only the
// migrations are refused: the other readers of a mapping keep working with
// it.
func (g *gen) checkMappedSchema(entity string, t tableRef) {
	if t.namespace != "" {
		return
	}
	dot := strings.LastIndex(t.name, ".")
	if dot < 0 {
		return
	}
	// The schema is suggested as it stands only where namespace accepts it.
	fix := fmt.Sprintf("write the schema in snake_case as namespace at %s, and only the table in the mapping", entity)
	if namespaceForm.MatchString(t.name[:dot]) {
		fix = fmt.Sprintf("write namespace: %s at %s, and table %s in the mapping", t.name[:dot], entity, t.name[dot+1:])
	}
	g.problem("/entities/"+entity, "%s has no namespace, and its mapping names the table %s, so a name of a constraint or an index would hold a dot; %s", entity, t.name, fix)
}

// namespaces are the namespaces of the entities this specification writes a
// table for, each with one entity that stands in it.
func (g *gen) namespaces() map[string]any {
	out := map[string]any{}
	entities := obj0(g.spec["entities"])
	for _, name := range sortedKeys(entities) {
		if n := namespaceOf(entities, name); n != "" && out[n] == nil && !g.owned.Covers(ownership.Entity("entities", name)) {
			out[n] = name
		}
	}
	return out
}

// namespacesOf are the namespaces a snapshot's tables stand in.
func namespacesOf(snapshot map[string]any) map[string]any {
	out := map[string]any{}
	entities := obj0(snapshot["entities"])
	for name := range entities {
		if n := namespaceOf(entities, name); n != "" && !ownedIn(snapshot, "entities", name) {
			out[n] = name
		}
	}
	return out
}

// createNamespaces are the statements that create the namespaces that are
// not there yet, in name order. A namespace may hold the tables of another
// specification too, so each statement leaves one that exists as it is, and
// no migration drops one.
func (g *gen) createNamespaces(now, before map[string]any) []string {
	var out []string
	for _, n := range sortedKeys(now) {
		if before[n] != nil {
			continue
		}
		switch g.dialect {
		case "sqlserver":
			// CREATE SCHEMA is the first statement of a batch, and a
			// migration runs as one batch.
			out = append(out, fmt.Sprintf("IF SCHEMA_ID(%s) IS NULL EXEC(%s);", g.quote(n), g.quote("CREATE SCHEMA "+g.name(n))))
		case "oracle":
			entity := text(now[n])
			g.warn("/entities/"+entity+"/namespace", "the namespace %s is not created: a schema of Oracle is a user, which a person with the right to do so creates before the migration runs", n)
			out = append(out, fmt.Sprintf("-- The namespace %s is not created here: a schema of Oracle is a user, which a person with the right to do so creates before this migration runs.", n))
		case "postgresql":
			if n == "public" {
				continue // every database has it, and the statement asks for a right that the service may lack
			}
			fallthrough
		default:
			// MariaDB takes CREATE SCHEMA for CREATE DATABASE, its layer
			// above a table.
			out = append(out, "CREATE SCHEMA IF NOT EXISTS "+g.name(n)+";")
		}
	}
	return out
}

// indexToCreate is the name CREATE INDEX gives an index: Oracle puts an
// index in the schema of the user who creates it unless the name says
// another; the other engines keep it with its table.
func (g *gen) indexToCreate(t tableRef, name string) string {
	if g.dialect == "oracle" {
		return t.sqlIn(g.dialect, name)
	}
	return g.name(name)
}

// orNone names a namespace in a message.
func orNone(namespace string) string {
	if namespace == "" {
		return "none"
	}
	return namespace
}
