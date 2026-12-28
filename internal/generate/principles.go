package generate

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
)

// principles writes the working principles as one table, with a row for
// each rule in its order (ADR-264).
func (d *doc) principles(root *yaml.Node) {
	ps := pairs(root, "principles")
	if len(ps) == 0 {
		return
	}
	d.heading(3, tr("Working principles"))
	d.para(tr("The principles that the design and the code follow. Each row is one rule: how this design follows it, what it means for the code, and what checks it."))
	d.line(tr("| Principle | Rule | In this design | In the code | Checked by | Rests on |"))
	d.line("|---|---|---|---|---|---|")
	for _, p := range ps {
		of := cell("**" + str(p.Value, "name") + "**: " + str(p.Value, "statement"))
		for i, r := range items(p.Value, "rules") {
			d.line("| %s | %s | %s | %s | %s | %s |", of, cell(fmt.Sprintf("%d. %s", i+1, str(r, "statement"))), cell(str(r, "design")), cell(str(r, "code")), cell(principleCheck(r)), cell(strings.Join(restsOnOf(p.Value, r), ", ")))
			of = cell(str(p.Value, "name"))
		}
	}
	d.blank()
	for _, p := range ps {
		d.annotate(p.Key.Value, p.Value)
	}
}

// restsOnOf is the decisions a rule rests on: its principle's, then its own.
func restsOnOf(principle, rule *yaml.Node) []string {
	var out []string
	for _, id := range append(strs(principle, "restsOn"), strs(rule, "restsOn")...) {
		if !contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// principleCheck says what finds a break of a rule.
func principleCheck(rule *yaml.Node) string {
	check := get(rule, "check")
	switch {
	case str(check, "program") != "":
		return tr("the program ") + str(check, "program")
	case str(check, "test") != "":
		return tr("the test ") + str(check, "test")
	case str(check, "review") != "":
		return str(check, "review")
	}
	return tr("nothing named here")
}

// PrincipleRules is one line for each rule of the principles, for a person
// who writes the code: the rule, what it means for the code and what checks
// it (ADR-264). It is empty when the specification has none.
func PrincipleRules(root *yaml.Node) []string {
	var out []string
	for _, p := range source.Pairs(source.Child(root, "principles")) {
		for i, r := range items(p.Value, "rules") {
			out = append(out, fmt.Sprintf(tr("- **%s**, rule %d: %s In the code: %s Checked by: %s."),
				oneParagraph(str(p.Value, "name")), i+1, asSentence(str(r, "statement")), asSentence(str(r, "code")), strings.TrimSuffix(oneParagraph(principleCheck(r)), ".")))
		}
	}
	return out
}

// asSentence is a text in one paragraph that ends as a sentence does.
func asSentence(s string) string {
	s = oneParagraph(s)
	if s == "" || strings.HasSuffix(s, ".") || strings.HasSuffix(s, "!") || strings.HasSuffix(s, "?") {
		return s
	}
	return s + "."
}
