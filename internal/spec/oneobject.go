package spec

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/SpecArch/specarch/schema"
)

// oneObject are the sections that are one object, as the meta-model
// defines them, read once from the embedded schemas of 1.0 and of the
// earlier meta-model.
var oneObject = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, raw := range [][]byte{schema.Definition, schema.DefinitionEarlier} {
		sections, err := sectionShapes(raw)
		if err != nil {
			panic(fmt.Sprintf("spec: the embedded design schema cannot be read for its sections: %v", err))
		}
		for name, one := range sections {
			if one {
				out[name] = true
			}
		}
	}
	return out
})

// IsOneObject reports whether the meta-model defines a section as one
// object, such as caller or release, rather than as a map of named
// elements, such as entities. The schema is the one place that says it,
// so a section added to it as one object is one here too.
func IsOneObject(section string) bool { return oneObject()[section] }

// sectionShapes reads a design schema and maps each section it defines to
// whether it is one object: a section whose definition, after its $ref,
// names its own properties. A section of named elements names none and
// takes each entry through additionalProperties.
func sectionShapes(raw []byte) (map[string]bool, error) {
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Defs       map[string]json.RawMessage `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for name, def := range doc.Properties {
		if _, isSection := Sections[name]; !isSection {
			continue
		}
		out[name] = false
		for range len(doc.Defs) + 1 {
			var node struct {
				Ref        string                     `json:"$ref"`
				Properties map[string]json.RawMessage `json:"properties"`
			}
			if err := json.Unmarshal(def, &node); err != nil {
				return nil, fmt.Errorf("properties/%s: %v", name, err)
			}
			if len(node.Properties) > 0 {
				out[name] = true
				break
			}
			target, local := strings.CutPrefix(node.Ref, "#/$defs/")
			if !local || doc.Defs[target] == nil {
				break
			}
			def = doc.Defs[target]
		}
	}
	return out, nil
}
