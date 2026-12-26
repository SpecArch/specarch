package upgrade

import (
	"bytes"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/verified"
)

// OldRisks is the extension that held a specification's risks before the
// section risks (ADR-263).
const OldRisks = "x-risks"

// riskKeys are the keys of a risk under x-risks, and what each becomes.
var riskKeys = map[string]string{
	"risk": "statement", "can-happen": "effect", "against-it": "mitigations", "watch": "watch",
	"if-it-happens": "scenario", "state": "status", "decisions": "from", verified.OldKey: verified.Key,
}

var (
	riskID     = regexp.MustCompile(`^RISK-[0-9]+$`)
	idKey      = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$`)
	riskStates = []string{"open", "reduced", "accepted", "closed", "happened"}
)

// RiskPlace is what the rest of a specification says about its x-risks.
type RiskPlace struct {
	// Target is the file the risks move to, as upgrade prints it, when the
	// root file lists the stage requirements; empty when they stay in it.
	Target string
	// TargetExists is whether that file is there already.
	TargetExists bool
	// HasRisks is whether the specification has the section risks already.
	HasRisks bool
	// Questions are the questions that block a risk under x-risks.
	Questions []string
}

// RiskMove is how the x-risks of a root file become risks: the edits, and
// for risks that move to a file of their own the part of the text that
// moves.
type RiskMove struct {
	Changes    []Change
	start, end int
}

// Risks finds how the x-risks of the root file at path become risks. It is
// all or nothing: with a step left to the author there is no move. A file
// the parser cannot read whole has neither, since that is validate's step.
func Risks(path string, data []byte, place RiskPlace) (*RiskMove, []Step) {
	doc := source.Parse(data)
	if !verified.Whole(doc) || doc.Root.Kind != yaml.MappingNode {
		return nil, nil
	}
	key, old := source.Key(doc.Root, OldRisks), source.Child(doc.Root, OldRisks)
	if key == nil {
		return nil, nil
	}
	var steps []Step
	leave := func(n *yaml.Node, why, fix string, tokens ...string) {
		steps = append(steps, Step{Line: n.Line, Column: n.Column, Pointer: source.Pointer(append([]string{OldRisks}, tokens...)...),
			Message: why + ", so specarch upgrade does not change " + OldRisks + " to risks; " + fix})
	}
	if place.HasRisks {
		leave(key, "the specification has risks too", "move each risk of "+OldRisks+" there and take "+OldRisks+" out")
	}
	if place.TargetExists {
		leave(key, "the risks move to "+place.Target+", which is there already", "move that file away, or write the risks by hand")
	}
	for _, q := range place.Questions {
		leave(key, "question "+q+" blocks a risk by its place under "+OldRisks, "take that place out of the question's blocks, and name the risk under risks after the upgrade")
	}
	if old.Kind != yaml.MappingNode {
		leave(key, OldRisks+" does not hold risks by ID", "write each risk under a key such as RISK-1")
		return nil, steps
	}

	at, ok := source.OffsetOf(data, key.Line, key.Column)
	line := bytes.LastIndexByte(data[:at], '\n') + 1
	inFlow := func(n *yaml.Node) bool {
		i, ok := source.OffsetOf(data, n.Line, n.Column)
		return ok && data[i] == '{'
	}
	unread := func() {
		leave(key, "the text of "+OldRisks+" cannot be changed without losing a part of it", "write the risks by hand")
	}
	flow := inFlow(doc.Root)
	if !ok || place.Target != "" && (flow || len(bytes.Trim(data[line:at], " ")) > 0) {
		unread()
		return nil, steps
	}
	move := &RiskMove{}
	top, ok := keyChange(path, data, doc.Root, OldRisks, "risks")
	if !ok && !place.HasRisks {
		unread()
		return nil, steps
	}
	top.Into = place.Target
	move.Changes = append(move.Changes, top)

	want := map[string]any{}
	seen := map[string]bool{}
	for _, p := range source.Pairs(old) {
		id := p.Key.Value
		if !riskID.MatchString(id) {
			leave(p.Key, id+" is not the ID of a risk", "write it as RISK- and a number, such as RISK-1", id)
		}
		if seen[id] {
			leave(p.Key, id+" stands twice", "give each risk an ID of its own", id)
		}
		seen[id] = true
		if p.Value.Kind != yaml.MappingNode {
			leave(p.Key, id+" does not hold the keys of a risk", "write it with risk, can-happen and state", id)
			continue
		}
		r := riskEdit{path: path, data: data, risk: p.Value, flow: flow || inFlow(old) || inFlow(p.Value), want: map[string]any{}}
		r.leave = func(n *yaml.Node, why, fix, key string) {
			if key == "" {
				leave(n, why, fix, id)
			} else {
				leave(n, why, fix, id, key)
			}
		}
		r.read(id, p.Key)
		if r.lost {
			leave(p.Key, "the text of "+id+" cannot be changed without losing a part of it", "write each of its texts on one line, with no comment inside", id)
		}
		move.Changes = append(move.Changes, r.changes...)
		want[id] = r.want
	}
	if len(steps) > 0 {
		return nil, steps
	}

	// The text is changed only when it then holds exactly what it held.
	rest, _ := doc.Value.(map[string]any)
	delete(rest, OldRisks)
	holds := func(text []byte, v any) bool {
		d := source.Parse(text)
		return verified.Whole(d) && reflect.DeepEqual(d.Value, v)
	}
	if place.Target == "" {
		rest["risks"] = want
		if !holds(Apply(data, move.Changes), rest) {
			unread()
			return nil, steps
		}
		return move, nil
	}
	move.start, move.end = line, riskEnd(data, at, at-line)
	root, target := move.Split(data, move.Changes)
	if !holds(root, rest) || !holds(target, map[string]any{"risks": want}) {
		unread()
		return nil, steps
	}
	return move, nil
}

// Split makes the changes of a root file whose risks move to a file of
// their own, and gives the text of both files. The new file takes the root
// file's editor hint, for its own schema.
func (m *RiskMove) Split(data []byte, changes []Change) (root, target []byte) {
	var in []Change
	out := []Change{{Old: string(data[m.start:m.end]), offset: m.start}}
	for _, c := range changes {
		if c.offset >= m.start && c.offset < m.end {
			c.offset -= m.start
			in = append(in, c)
		} else {
			out = append(out, c)
		}
	}
	root = Apply(data, out)
	if first, _, _ := strings.Cut(string(root), "\n"); strings.HasPrefix(first, hintPrefix) {
		schema := strings.TrimSuffix(first[len(hintPrefix):], "\r")
		if folder, ok := strings.CutSuffix(schema, "specarch-design-1.0.schema.json"); ok {
			if !strings.Contains(folder, "://") && !strings.HasPrefix(folder, "/") {
				folder = "../../" + folder
			}
			target = []byte(hintPrefix + folder + "specarch-fragment-requirements-1.0.schema.json\n")
		}
	}
	target = append(target, Apply(data[m.start:m.end], in)...)
	if !bytes.HasSuffix(target, []byte("\n")) {
		target = append(target, '\n')
	}
	return root, target
}

// riskEnd is the end of the block whose key starts at an indentation, with
// the comments that follow its last line and are deeper than the key.
func riskEnd(data []byte, start, indent int) int {
	end := verified.BlockEnd(data, start, indent)
	for at := end; at < len(data); {
		next := len(data)
		if i := bytes.IndexByte(data[at:], '\n'); i >= 0 {
			next = at + i + 1
		}
		text := bytes.TrimLeft(data[at:next], " ")
		if len(bytes.TrimSpace(text)) > 0 {
			if text[0] != '#' || next-at-len(text) <= indent {
				break
			}
			end = next
		}
		at = next
	}
	return end
}

// riskEdit is the change of one risk.
type riskEdit struct {
	path    string
	data    []byte
	risk    *yaml.Node
	flow    bool // whether it stands between braces
	leave   func(n *yaml.Node, why, fix, key string)
	changes []Change
	want    map[string]any // what it holds after the change
	lost    bool           // whether a part of its text would be lost
}

func (r *riskEdit) read(id string, at *yaml.Node) {
	seen := map[string]bool{}
	for _, p := range source.Pairs(r.risk) {
		k, v := p.Key.Value, p.Value
		next, known := riskKeys[k]
		switch {
		case seen[k]:
			r.leave(p.Key, k+" stands twice in "+id, "keep one of them", k)
			continue
		case !known && strings.HasPrefix(k, "x-"):
			r.want[k] = source.ValueOf(v)
			continue
		case !known:
			r.leave(p.Key, k+" is not a key of a risk under "+OldRisks, "use risk, can-happen, against-it, watch, if-it-happens, state, decisions or "+verified.OldKey, k)
			continue
		}
		seen[k] = true
		switch k {
		case "decisions":
			if !isIDs(v) {
				r.leave(v, "decisions of "+id+" is not a list of IDs, each given once", "write it as a list such as [ADR-001]", k)
				continue
			}
			r.want[next] = source.ValueOf(v)
		case verified.OldKey:
			if _, ok := verified.Ticks(v); !ok {
				r.leave(p.Key, k+" of "+id+" is not a tick", "write it with by, name, at and text, or take it out", k)
				continue
			}
			r.want[next] = source.ValueOf(v)
		default:
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" || strings.TrimSpace(v.Value) == "" {
				r.leave(p.Key, k+" of "+id+" is not one text", "write it as one text", k)
				continue
			}
			if k == "state" && !slices.Contains(riskStates, v.Value) {
				r.leave(v, "state of "+id+" is "+v.Value, "write "+strings.Join(riskStates[:len(riskStates)-1], ", ")+" or "+riskStates[len(riskStates)-1], k)
				continue
			}
			r.want[next] = v.Value
			if k == "against-it" || k == "watch" || k == "if-it-happens" {
				r.list(k, next, p.Key, v)
			}
		}
		if next == k {
			continue
		}
		c, ok := keyChange(r.path, r.data, r.risk, k, next)
		if !ok {
			r.lost = r.lost || source.Child(r.risk, next) == nil
			continue
		}
		r.changes = append(r.changes, c)
	}
	for _, k := range []string{"risk", "can-happen", "state"} {
		if source.Child(r.risk, k) == nil {
			r.leave(at, id+" has no "+k, "add it", "")
		}
	}
}

// list writes the one text of a key as a list: the steps of the scenario,
// or one entry with a statement.
func (r *riskEdit) list(k, next string, key, v *yaml.Node) {
	start, ok := source.OffsetOf(r.data, v.Line, v.Column)
	from, isKey := source.OffsetOf(r.data, key.Line, key.Column)
	if !ok || !isKey {
		r.lost = true
		return
	}
	end, ok := r.valueEnd(start, from)
	if !ok {
		r.lost = true
		return
	}
	old, text := string(r.data[start:end]), v.Value
	if old[0] == '|' || old[0] == '>' {
		text = strings.TrimRight(text, "\n")
	}
	token := quoted(text)
	if (old[0] == '"' || old[0] == '\'') && !strings.Contains(old, "\n") {
		token = old
	}
	value := "[{ statement: " + token + " }]"
	r.want[next] = []any{map[string]any{"statement": text}}
	if k == "if-it-happens" {
		steps := scenarioSteps(text)
		value = "[" + token + "]"
		if len(steps) > 1 || steps[0] != text {
			var parts []string
			for _, s := range steps {
				parts = append(parts, quoted(s))
			}
			value = "[" + strings.Join(parts, ", ") + "]"
		}
		list := []any{}
		for _, s := range steps {
			list = append(list, s)
		}
		r.want[next] = list
	}
	r.changes = append(r.changes, Change{File: r.path, Line: v.Line, Column: v.Column, Old: old, New: value, offset: start})
}

// valueEnd is the end of the text that starts at an offset, whose key
// starts at from. ok is false when a comment stands inside it.
func (r *riskEdit) valueEnd(start, from int) (end int, ok bool) {
	data := r.data
	indent := from - bytes.LastIndexByte(data[:from], '\n') - 1
	blockEnd := func() int { return verified.BlockEnd(data, from, indent) }
	trimmed := func(end int) int { return start + len(bytes.TrimRight(data[start:end], " \t\r\n")) }
	switch q := data[start]; q {
	case '"', '\'':
		for i := start + 1; i < len(data); i++ {
			switch {
			case q == '"' && data[i] == '\\', q == '\'' && data[i] == q && i+1 < len(data) && data[i+1] == q:
				i++
			case data[i] == q:
				return i + 1, true
			}
		}
		return 0, false
	case '|', '>':
		header, _, _ := bytes.Cut(data[start:], []byte("\n"))
		// A last line that starts with # is of the text or a comment.
		end := blockEnd()
		return trimmed(end), !bytes.Contains(header, []byte("#")) && riskEnd(data, from, indent) == end
	case '&', '!', '*':
		return 0, false
	}
	limit := len(data)
	if !r.flow {
		limit = blockEnd()
	}
	for i := start; i < limit; i++ {
		if r.flow && bytes.IndexByte([]byte(",}]"), data[i]) >= 0 || data[i] == '#' && bytes.IndexByte([]byte(" \t\n"), data[i-1]) >= 0 {
			return trimmed(i), true
		}
	}
	return trimmed(limit), true
}

// scenarioSteps splits a text such as "1. Stop the release. 2. Put the
// file back." at its numbers. A text that does not count from 1 is one
// step.
func scenarioSteps(text string) []string {
	rest, ok := strings.CutPrefix(text, "1. ")
	if !ok {
		return []string{text}
	}
	var out []string
	for n := 2; ; n++ {
		mark := strconv.Itoa(n) + ". "
		at := -1
		for i := 0; i+len(mark) <= len(rest); i++ {
			if rest[i:i+len(mark)] == mark && (i == 0 || rest[i-1] == ' ' || rest[i-1] == '\n') {
				at = i
				break
			}
		}
		step := rest
		if at >= 0 {
			step, rest = rest[:at], rest[at+len(mark):]
		}
		if step = strings.Trim(step, " \n"); step == "" {
			return []string{text}
		}
		out = append(out, step)
		if at < 0 {
			return out
		}
	}
}

// isIDs reports whether a node is a list of IDs, each given once.
func isIDs(n *yaml.Node) bool {
	seen := map[string]bool{}
	for _, i := range source.Items(n) {
		if i.Kind != yaml.ScalarNode || i.ShortTag() != "!!str" || !idKey.MatchString(i.Value) || seen[i.Value] {
			return false
		}
		seen[i.Value] = true
	}
	return len(seen) > 0
}

// quoted is a text between double quotes, on one line.
func quoted(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`).Replace(s) + `"`
}
