package spec

import (
	"testing"

	"github.com/SpecArch/specarch/schema"
)

// TestOneObjectFromSchema reads the sections that are one object from both
// embedded schemas: a section both define has the same shape in each, and
// the lists the loader and the origin rules keep by name agree with them,
// so a section added to the schema as one object fails here until each
// list has taken its side.
func TestOneObjectFromSchema(t *testing.T) {
	shapes, err := sectionShapes(schema.Definition)
	if err != nil {
		t.Fatal(err)
	}
	earlier, err := sectionShapes(schema.DefinitionEarlier)
	if err != nil {
		t.Fatal(err)
	}
	for name, one := range earlier {
		if shape, ok := shapes[name]; !ok || shape != one {
			t.Errorf("%s: one object is %v in the earlier schema, %v in 1.0 (defined there: %v)", name, one, shape, ok)
		}
	}
	current := map[string]bool{}
	for name, one := range shapes {
		if one {
			current[name] = true
		}
	}
	if len(current) == 0 {
		t.Fatal("the 1.0 schema defines no section as one object")
	}
	for _, name := range []string{"problem", "caller", "tenant", "securityEvents", "session", "signIn", "accessibility", "theme", "release", "backup"} {
		if !IsOneObject(name) {
			t.Errorf("%s is one object in the schema, but IsOneObject says no", name)
		}
	}
	for _, name := range []string{"entities", "requirements", "paths", "questions", "decisions"} {
		if IsOneObject(name) {
			t.Errorf("%s is a map of named elements, but IsOneObject says it is one object", name)
		}
	}
	for name := range singleSections {
		if !current[name] {
			t.Errorf("the loader writes %s in one file, but the schema does not define it as one object", name)
		}
	}
	for name := range current {
		switch {
		case originSections[name] && withoutOrigin[name]:
			t.Errorf("%s is both a section that carries origin and one that has none", name)
		case !originSections[name] && !withoutOrigin[name]:
			t.Errorf("%s is one object in the schema, but neither originSections nor withoutOrigin names it", name)
		}
	}
	for name := range originSections {
		if !current[name] {
			t.Errorf("originSections names %s, which the schema does not define as one object", name)
		}
	}
	for name := range withoutOrigin {
		if !current[name] {
			t.Errorf("withoutOrigin names %s, which the schema does not define as one object", name)
		}
	}
}
