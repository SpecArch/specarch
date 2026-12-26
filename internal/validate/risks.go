package validate

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
)

// RiskLink is a key of a mitigation or of an entry of watch that names an
// element, with the section that holds it and what the element is called.
type RiskLink struct{ Key, Section, what string }

var (
	mitigationLinks = []RiskLink{
		{"decision", "decisions", "a decision"},
		{"requirement", "requirements", "a requirement"},
		{"test", "tests", "a test"},
		{"monitor", "monitors", "a monitor"},
		{"job", "jobs", "a job"},
	}
	watchLinks = []RiskLink{{"job", "jobs", "a job"}, {"monitor", "monitors", "a monitor"}}
)

// MitigationLinks are the keys of a mitigation that name an element.
func MitigationLinks() []RiskLink { return mitigationLinks }

// WatchLinks are the keys of an entry of watch that name an element.
func WatchLinks() []RiskLink { return watchLinks }

// riskSources are the sections a risk can come from, in the order a name
// is looked up.
var riskSources = []string{"decisions", "assumptions", "constraints", "requirements"}

// checkRisks warns at each gap of a risk (ADR-263): no scenario, an open
// risk with no mitigation, an accepted one that names nobody, one that
// happened with no record, a name that is not there, and a source that no
// longer holds. Each is a warning, since a risk with a gap is still one
// that people must read. An acceptedBy that is no stakeholder is the
// stakeholder rule's error, as every other role is.
func (c *checker) checkRisks(d *design) {
	if metamodel.Design.IsEarlier(d.metaModelVersion()) {
		return
	}
	risks := topMap(d.root, "risks")
	for _, p := range source.Pairs(source.Child(d.root, "decisions")) {
		for i, n := range source.Items(source.Child(p.Value, "risks")) {
			if n.Value != "" && risks[n.Value] == nil {
				c.warn(n, source.Pointer("decisions", p.Key.Value, "risks", fmt.Sprint(i)), RuleRiskReference,
					"%s is not a risk of the specification%s", n.Value, suggest(n.Value, risks))
			}
		}
	}
	prefixes := d.requirementSetPrefixes()
	for _, p := range source.Pairs(source.Child(d.root, "risks")) {
		c.checkRisk(d, p.Key, p.Value, prefixes)
	}
}

func (c *checker) checkRisk(d *design, key, risk *yaml.Node, prefixes map[string]*yaml.Node) {
	id := key.Value
	ptr := source.Pointer("risks", id)
	if len(source.Items(source.Child(risk, "scenario"))) == 0 {
		c.warn(key, ptr, RuleRiskScenario,
			"risk %s has no scenario, so nobody knows what to do when it happens; add scenario, the steps to take in order", id)
	}
	switch source.Str(source.Child(risk, "status")) {
	case "open":
		if len(source.Items(source.Child(risk, "mitigations"))) == 0 {
			c.warn(key, ptr, RuleRiskUnmitigated,
				"risk %s is open and has no mitigation, so nothing is planned against it; add mitigations, or set status to accepted and name who accepts it in acceptedBy", id)
		}
	case "accepted":
		if source.Str(source.Child(risk, "acceptedBy")) == "" {
			c.warn(key, ptr, RuleRiskAcceptedBy,
				"risk %s is accepted and does not say who accepts it; add acceptedBy, the stakeholder who takes the risk", id)
		}
	case "happened":
		if len(source.Items(source.Child(risk, "defects")))+len(source.Items(source.Child(risk, "changes"))) == 0 {
			c.warn(key, ptr, RuleRiskHappened,
				"risk %s happened and names no record of it; add defects or changes, the records that say what happened and what is done", id)
		}
	}
	if by := source.Child(risk, "acceptedBy"); by != nil && by.Value != "" && d.stakeholders[by.Value] == nil {
		c.add(by, source.Pointer("risks", id, "acceptedBy"), RuleStakeholder,
			"%s is not a stakeholder of the specification%s", by.Value, suggest(by.Value, d.stakeholders))
	}
	for _, list := range []struct {
		key   string
		links []RiskLink
	}{{"mitigations", mitigationLinks}, {"watch", watchLinks}} {
		for i, entry := range source.Items(source.Child(risk, list.key)) {
			for _, l := range list.links {
				n := source.Child(entry, l.Key)
				if n == nil || n.Value == "" || l.Key == "requirement" && inRequirementSet(n.Value, prefixes) {
					continue
				}
				if known := topMap(d.root, l.Section); known[n.Value] == nil {
					c.warn(n, source.Pointer("risks", id, list.key, fmt.Sprint(i), l.Key), RuleRiskReference,
						"%s is not %s of the specification%s", n.Value, l.what, suggest(n.Value, known))
				}
			}
		}
	}
	for i, n := range source.Items(source.Child(risk, "from")) {
		if n.Value == "" {
			continue
		}
		at := source.Pointer("risks", id, "from", fmt.Sprint(i))
		section, from := riskSource(d.root, n.Value)
		status := source.Str(source.Child(from, "status"))
		switch {
		case from == nil && inRequirementSet(n.Value, prefixes):
		case from == nil:
			known := map[string]*yaml.Node{}
			for _, s := range riskSources {
				for k, v := range topMap(d.root, s) {
					known[k] = v
				}
			}
			c.warn(n, at, RuleRiskReference,
				"%s is not a decision, an assumption, a constraint or a requirement of the specification%s", n.Value, suggest(n.Value, known))
		case section == "decisions" && status == "superseded":
			by := source.Str(source.Child(from, "supersededBy"))
			if by == "" {
				by = "a later decision"
			}
			c.warn(n, at, RuleRiskFrom,
				"%s is superseded by %s, so risk %s comes from what no longer holds; read the risk again, then name what it comes from now, or take %s out of from", n.Value, by, id, n.Value)
		case section == "decisions" && status == "deprecated":
			c.warn(n, at, RuleRiskFrom,
				"%s is deprecated, so risk %s comes from what no longer holds; read the risk again, then name what it comes from now, or take %s out of from", n.Value, id, n.Value)
		case section == "requirements" && (status == "rejected" || status == "retired"):
			c.warn(n, at, RuleRiskFrom,
				"requirement %s is %s, so risk %s comes from what no longer holds; read the risk again, then name what it comes from now, or take %s out of from", n.Value, status, id, n.Value)
		}
	}
}

// riskSource finds the element a from entry names, and its section.
func riskSource(root *yaml.Node, id string) (string, *yaml.Node) {
	for _, s := range riskSources {
		if n := source.Child(source.Child(root, s), id); n != nil {
			return s, n
		}
	}
	return "", nil
}

// RiskSource is the pointer of the element that a from entry of a risk
// names, or empty when the specification has none.
func RiskSource(root *yaml.Node, id string) string {
	section, n := riskSource(root, id)
	if n == nil {
		return ""
	}
	return source.Pointer(section, id)
}

// inRequirementSet reports whether an ID has the prefix of a requirement
// set declared under sources, whose requirements are not held here.
func inRequirementSet(id string, prefixes map[string]*yaml.Node) bool {
	prefix, _, ok := strings.Cut(id, "-")
	return ok && prefixes[prefix] != nil
}

// checkRiskRecords checks that each defect and change request a risk
// names is a record, or falls in a declared defect-set or change-set.
func (rc *recordChecks) checkRiskRecords(root *checker) {
	at := &record{c: root}
	for _, p := range source.Pairs(source.Child(rc.d.root, "risks")) {
		for _, list := range []struct{ key, kind string }{{"defects", "defect"}, {"changes", "change"}} {
			for i, n := range source.Items(source.Child(p.Value, list.key)) {
				rc.recordID(at, n, source.Pointer("risks", p.Key.Value, list.key, fmt.Sprint(i)), list.kind)
			}
		}
	}
}

// OpenHighRisks are the open risks of high impact that keep approve from
// going on: none unless info.refusesOpenHighRisks is true (ADR-263).
func OpenHighRisks(root *yaml.Node) []string {
	if source.Str(source.Child(source.Child(root, "info"), "refusesOpenHighRisks")) != "true" {
		return nil
	}
	var out []string
	for _, p := range source.Pairs(source.Child(root, "risks")) {
		if source.Str(source.Child(p.Value, "status")) == "open" && source.Str(source.Child(p.Value, "impact")) == "high" {
			out = append(out, p.Key.Value)
		}
	}
	return out
}
