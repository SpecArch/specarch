package validate

import (
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"
)

// approve goes on with an open risk of high impact unless the project set
// info.refusesOpenHighRisks to true (ADR-263).
func TestOpenHighRisksOnlyWithTheSetting(t *testing.T) {
	const risks = `
risks:
  RISK-1: { status: open, impact: high }
  RISK-2: { status: open, impact: low }
  RISK-3: { status: reduced, impact: high }
  RISK-4: { status: open }
`
	for _, tc := range []struct {
		name, info string
		want       []string
	}{
		{"left out", "info: { title: Lending }", nil},
		{"false", "info: { title: Lending, refusesOpenHighRisks: false }", nil},
		{"true", "info: { title: Lending, refusesOpenHighRisks: true }", []string{"RISK-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var root yaml.Node
			if err := yaml.Unmarshal([]byte(tc.info+risks), &root); err != nil {
				t.Fatal(err)
			}
			if got := OpenHighRisks(root.Content[0]); !slices.Equal(got, tc.want) {
				t.Errorf("OpenHighRisks is %v, want %v", got, tc.want)
			}
		})
	}
}
