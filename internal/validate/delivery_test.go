package validate

import (
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestDeliveryTablesMatchTheDesign checks that the tables of the delivery
// modes are the enum of spec/design/enums/delivery.yaml: the modes and
// their record kinds and change keys, and the gates in their order with
// the stages each locks, from the waterfall's description.
func TestDeliveryTablesMatchTheDesign(t *testing.T) {
	data, err := os.ReadFile("../../spec/design/enums/delivery.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Enums map[string]struct {
			Enum              []string          `yaml:"enum"`
			ValueDescriptions map[string]string `yaml:"valueDescriptions"`
		} `yaml:"enums"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	modes := doc.Enums["DeliveryMode"]
	if len(modes.Enum) != len(DeliveryModes) {
		t.Fatalf("the design has %d modes and the table %d", len(modes.Enum), len(DeliveryModes))
	}
	for i, m := range DeliveryModes {
		if modes.Enum[i] != m.Name {
			t.Errorf("mode %d: the design has %s and the table %s", i, modes.Enum[i], m.Name)
		}
		desc := modes.ValueDescriptions[m.Name]
		for _, k := range m.Kinds {
			if !strings.Contains(desc, "record kind is "+k) {
				t.Errorf("%s: the design does not name the record kind %s: %q", m.Name, k, desc)
			}
		}
		for _, k := range m.ChangeKeys {
			if !strings.Contains(desc, k) {
				t.Errorf("%s: the design does not name the change key %s: %q", m.Name, k, desc)
			}
		}
	}
	desc := modes.ValueDescriptions["waterfall"]
	const lead = "its gates, in order: "
	at := strings.Index(desc, lead)
	if at < 0 {
		t.Fatalf("the waterfall's description does not list its gates: %q", desc)
	}
	gates := strings.Split(desc[at+len(lead):], "; ")
	if len(gates) != len(DeliveryGates) {
		t.Fatalf("the design has %d gates and the table %d: %q", len(gates), len(DeliveryGates), gates)
	}
	for i, g := range DeliveryGates {
		if want := g.Name + " locks " + strings.Join(g.Stages, ", "); gates[i] != want {
			t.Errorf("gate %d: the design says %q and the table %q", i, gates[i], want)
		}
	}
}
