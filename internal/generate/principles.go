package generate

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
)

// principles writes the working principles as one table, with a row for
// each rule in its order (ADR-264). A principle with no rules has one row,
// which says so.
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
		of := cell(principleIdea(p))
		rules := principleRules(p.Value)
		if len(rules) == 0 {
			d.line("| %s | %s |   |   |   | %s |", of, tr("no rule written here"), cell(strings.Join(restsOnOf(p.Value, nil), ", ")))
		}
		for i, r := range rules {
			d.line("| %s | %s | %s | %s | %s | %s |", of, cell(fmt.Sprintf("%d. %s", i+1, orNothing(textOf(r, "statement")))), cell(orNothing(str(r, "design"))), cell(orNothing(str(r, "code"))), cell(principleCheck(r)), cell(strings.Join(restsOnOf(p.Value, r), ", ")))
			of = cell(principleName(p))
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

// principleName is what people call a principle, or its key when the
// specification gives it no name yet.
func principleName(p source.Pair) string {
	if name := str(p.Value, "name"); name != "" {
		return name
	}
	return p.Key.Value
}

// principleIdea is the name of a principle and its idea, as far as the
// specification states them.
func principleIdea(p source.Pair) string {
	name := "**" + oneParagraph(principleName(p)) + "**"
	if idea := textOf(p.Value, "statement"); idea != "" {
		return name + ": " + oneParagraph(idea)
	}
	return name
}

// principleRules is the rules of a principle in their order. A rule that
// stands under rules without a list is an error, and it is still read.
func principleRules(principle *yaml.Node) []*yaml.Node {
	n := source.Deref(get(principle, "rules"))
	switch {
	case n == nil || n.Tag == "!!null":
		return nil
	case n.Kind == yaml.MappingNode && len(n.Content) > 0, n.Kind == yaml.ScalarNode && n.Value != "":
		return []*yaml.Node{n}
	}
	return source.Items(n)
}

// textOf is the text under a key, or the element itself when it is written
// as plain text in place of its keys.
func textOf(n *yaml.Node, key string) string {
	if n := source.Deref(n); n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!null" {
		return ""
	}
	if s := source.Str(n); s != "" {
		return s
	}
	return str(n, key)
}

// orNothing is a text, or the words for a part that is not written.
func orNothing(s string) string {
	if strings.TrimSpace(s) == "" {
		return tr("nothing named here")
	}
	return s
}

// principleCheck says what finds a break of a rule. A check that names more
// than one checker is an error, and each one is shown. A document for
// everyone has the words InternalTest in place of the name of an internal
// test (ForEveryone).
func principleCheck(rule *yaml.Node) string {
	check := get(rule, "check")
	var by []string
	if s := str(check, "program"); s != "" {
		by = append(by, tr("the program ")+s)
	}
	switch s := str(check, "test"); s {
	case "":
	case tr(InternalTest):
		by = append(by, s)
	default:
		by = append(by, tr("the test ")+s)
	}
	if s := textOf(check, "review"); s != "" {
		by = append(by, s)
	}
	return orNothing(strings.Join(by, "; "))
}

// PrincipleRules is one line for each rule of the principles, for a person
// who writes the code: the rule, what it means for the code and what checks
// it (ADR-264). A principle with no rules has one line too, which says so.
// It is empty when the specification has no principles.
func PrincipleRules(root *yaml.Node) []string {
	var out []string
	for _, p := range pairs(root, "principles") {
		rules := principleRules(p.Value)
		if len(rules) == 0 {
			out = append(out, fmt.Sprintf(tr("- %s No rule is written here."), asSentence(principleIdea(p))))
		}
		for i, r := range rules {
			out = append(out, fmt.Sprintf(tr("- **%s**, rule %d: %s In the code: %s Checked by: %s."),
				oneParagraph(principleName(p)), i+1, asSentence(orNothing(textOf(r, "statement"))), asSentence(orNothing(str(r, "code"))), strings.TrimSuffix(oneParagraph(principleCheck(r)), ".")))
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
