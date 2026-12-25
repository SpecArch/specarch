package validate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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
		for _, k := range m.RequestKeys {
			if !strings.Contains(desc, " "+k+" ") {
				t.Errorf("%s: the design does not name the request key %s: %q", m.Name, k, desc)
			}
		}
		for _, r := range m.RequestRules {
			if !strings.Contains(desc, "the rule "+string(r)) {
				t.Errorf("%s: the design does not name the request rule %s: %q", m.Name, r, desc)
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

// TestLockedFilesNamesAFolderThatCannotBeSearched checks that a stage
// under a folder that cannot be searched is a read error with the
// system's text, never a stage with no folder, and that a locked file
// under it is not a file that does not exist. The Swift build has the
// same test: both skip a stage only when it does not exist.
func TestLockedFilesNamesAFolderThatCannotBeSearched(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the test takes the search permission off a folder, which does not stop this user")
	}
	specDir := filepath.Join(t.TempDir(), "spec")
	file := filepath.Join(specDir, "requirements", "loans.yaml")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("requirements: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if files, err := LockedFiles(specDir, []string{"design", "requirements"}); err != nil || len(files) != 1 || files[0].Path != "requirements/loans.yaml" {
		t.Fatalf("with the folder readable: %v, %v; want requirements/loans.yaml and no error, the stage design having no folder", files, err)
	}
	if err := os.Chmod(specDir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(specDir, 0o755) })
	_, err := LockedFiles(specDir, []string{"requirements"})
	var le *LockReadError
	if !errors.As(err, &le) || le.Path != "requirements" || le.Text != "permission denied" {
		t.Errorf("LockedFiles gives %v; want a LockReadError of requirements with the text permission denied", err)
	}
	if _, err := FileDigest(specDir, "requirements/loans.yaml"); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Errorf("FileDigest gives %v; want an error that is not fs.ErrNotExist, so the scope lock does not say removed", err)
	}
}

// TestModeShapesTurnsRequestErrorsOnlyInAWaterfall checks that an error
// at effort or decision of a change request, and a change_decision error,
// become change_request_check warnings in a waterfall specification only:
// a scrum specification and one with no mode keep them as errors.
func TestModeShapesTurnsRequestErrorsOnlyInAWaterfall(t *testing.T) {
	ds := func() []Diagnostic {
		return []Diagnostic{
			{Severity: Error, Path: "/effort/estimatedHours", Rule: RuleSchema, Message: "this is a string, but a number is expected here"},
			{Severity: Error, Path: "/status", Rule: RuleChangeDecision, Message: "CR-4 is approved but has no decision"},
			{Severity: Error, Path: "/title", Rule: RuleSchema, Message: "this is an array, but a string is expected here"},
		}
	}
	r := &record{kind: "change"}
	for _, name := range []string{"", "scrum"} {
		for _, d := range modeShapes(r, deliveryMode(name), ds()) {
			if d.Severity != Error || d.Rule == RuleChangeRequestCheck {
				t.Errorf("mode %q: %s is %s %s, want it kept as an error", name, d.Path, d.Severity, d.Rule)
			}
		}
	}
	got := modeShapes(r, deliveryMode("waterfall"), ds())
	want := map[string]Rule{"/effort/estimatedHours": RuleChangeRequestCheck, "/status": RuleChangeRequestCheck, "/title": RuleSchema}
	for _, d := range got {
		if d.Rule != want[d.Path] {
			t.Errorf("waterfall: %s is %s, want %s", d.Path, d.Rule, want[d.Path])
		}
		if (d.Rule == RuleChangeRequestCheck) != (d.Severity != Error) {
			t.Errorf("waterfall: %s is %s %s", d.Path, d.Severity, d.Rule)
		}
	}
}
