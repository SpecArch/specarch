package generate

import (
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/gensql"
)

// tableNames is the table of each entity that stands in a namespace, as
// specarch generate sql writes it, such as lending.loans (ADR-265). The name
// in the namespace is the one of the implementation file that generates the
// SQL or maps the entity to a table. When no file does, it is the entity's
// name in snake case. When two files name different tables, both are shown.
// An entity with no namespace has no entry, so a document shows it as before.
func tableNames(root *yaml.Node, impls []Implementation) map[string]string {
	out := map[string]string{}
	for _, e := range pairs(root, "entities") {
		namespace := str(e.Value, "namespace")
		if namespace == "" {
			continue
		}
		names := map[string]bool{}
		for _, i := range impls {
			target := str(get(get(i.Node, "mappings"), "#/entities/"+e.Key.Value), "target")
			if get(get(i.Node, "targets"), "sql") != nil || strings.HasPrefix(target, "table ") {
				names[gensql.TableName(e.Key.Value, namespace, target)] = true
			}
		}
		if len(names) == 0 {
			names[gensql.TableName(e.Key.Value, namespace, "")] = true
		}
		out[e.Key.Value] = strings.Join(slices.Sorted(maps.Keys(names)), ", ")
	}
	return out
}
