// Package verified reads and writes who verified an element of a
// specification and when (ADR-262): the keyword verified inside the
// element, one tick per role, with a digest of what the person read.
package verified

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/canonical"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

const (
	// Key is the keyword that holds an element's ticks.
	Key = "verified"
	// OldKey is the extension that held one before the keyword, which
	// specarch upgrade renames.
	OldKey = "x-verified"
)

// methods are the keys of a path that are operations.
var methods = []string{"get", "post", "put", "patch", "delete"}

// Element is one element a person can verify.
type Element struct {
	Tokens []string
	Key    *yaml.Node
	// Node is the element's mapping, an alias followed; Raw is its value
	// as written.
	Node, Raw *yaml.Node
}

// Pointer is the element's JSON pointer in the specification.
func (e Element) Pointer() string { return source.Pointer(e.Tokens...) }

// Elements lists the elements of a specification's document in its order:
// info, each entry of a section of named entries, each section that is one
// object, and each operation. An entry that is not a mapping is not one:
// the schema reports it, or its file did not parse.
func Elements(root *yaml.Node) []Element {
	var out []Element
	add := func(key, raw *yaml.Node, tokens ...string) {
		if n := source.Deref(raw); n != nil && n.Kind == yaml.MappingNode {
			out = append(out, Element{Tokens: tokens, Key: key, Node: n, Raw: raw})
		}
	}
	each(root, func(k, v *yaml.Node) {
		switch section := k.Value; {
		case section == "info" || spec.IsOneObject(section):
			add(k, v, section)
		case section == "paths":
			each(v, func(p, item *yaml.Node) {
				each(item, func(m, op *yaml.Node) {
					if slices.Contains(methods, m.Value) {
						add(m, op, section, p.Value, m.Value)
					}
				})
			})
		case section == "sources" || section == spec.QuestionsSection || spec.Sections[section] != "":
			each(v, func(name, entry *yaml.Node) { add(name, entry, section, name.Value) })
		}
	})
	return out
}

// IsPlace reports whether a pointer leads where an element stands, whether
// or not the specification has one there.
func IsPlace(pointer string) bool {
	tokens := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	section := source.UnescapeToken(tokens[0])
	switch {
	case section == "info" || spec.IsOneObject(section):
		return len(tokens) == 1
	case section == "paths":
		return len(tokens) == 3 && slices.Contains(methods, tokens[2])
	}
	return len(tokens) == 2 && (section == "sources" || section == spec.QuestionsSection || spec.Sections[section] != "")
}

// Unread reports whether a problem of a specification says that content of
// a file was not read: its text does not parse, or the file cannot be
// opened. What such a problem hides is not known.
func Unread(rule, message string) bool {
	return rule == "yaml_syntax" || rule == "layout" && strings.HasPrefix(message, "cannot read ")
}

// each calls fn with every key of a mapping, once, and its value as
// written.
func each(n *yaml.Node, fn func(key, value *yaml.Node)) {
	n = source.Deref(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if k := n.Content[i]; !seen[k.Value] {
			seen[k.Value] = true
			fn(k, n.Content[i+1])
		}
	}
}

// inFile lists the elements one file of a specification holds, by its path
// relative to the specification's folder, with slashes: the root file, a
// file of a stage folder, a questions file and tests/<name>/test.yaml. Any
// other file, an implementation file among them, holds none.
func inFile(rel string, root *yaml.Node) []Element {
	parts := strings.Split(rel, "/")
	keep := func(ok func(section string) bool) []Element {
		var out []Element
		for _, e := range Elements(root) {
			if ok(e.Tokens[0]) {
				out = append(out, e)
			}
		}
		return out
	}
	switch {
	case rel == spec.RootFile:
		return Elements(root)
	case len(parts) == 1:
		return nil
	case parts[0] == "tests" && len(parts) == 3 && parts[2] == spec.TestFile:
		if n := source.Deref(root); n != nil && n.Kind == yaml.MappingNode {
			return []Element{{Tokens: []string{"tests", parts[1]}, Key: n, Node: n, Raw: root}}
		}
		return nil
	case parts[0] == "tests" || parts[0] == "implementation":
		if len(parts) != 2 {
			return nil
		}
		return keep(func(section string) bool { return section == spec.QuestionsSection })
	case slices.Contains(spec.Stages, parts[0]):
		return keep(func(section string) bool {
			return section == spec.QuestionsSection || spec.Sections[section] == parts[0]
		})
	}
	return nil
}

// Tick is one role's statement that a person read the element.
type Tick struct {
	By, Name, At, Text string
	Node               *yaml.Node // the tick as written; nil for a new one
	// Index is the tick's place in a list, or -1 for one that is not in a
	// list.
	Index int
	// Changed says that the element is not the text the person read, and
	// Now is its digest now, as StateOf gives them.
	Changed bool
	Now     string
}

var (
	role       = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	textDigest = regexp.MustCompile(`^[0-9a-f]{12}$`)
	instant    = regexp.MustCompile(`^(\d{4}-\d\d-\d\d)[Tt]([01]\d|2[0-3]):([0-5]\d):([0-5]\d|60)(?:\.\d+)?(?:[Zz]|([+-])([01]\d|2[0-3]):([0-5]\d))$`)
)

// IsRole reports whether a word is written as a stakeholder's key.
func IsRole(s string) bool { return role.MatchString(s) }

// IsInstant reports whether a text is a date and time with its time zone,
// as the schema's date-time format reads it: a second of 60 only at 23:59
// UTC, where RFC 3339 places a leap second.
func IsInstant(s string) bool {
	m := instant.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	if _, err := time.Parse(time.DateOnly, m[1]); err != nil {
		return false
	}
	if m[4] != "60" {
		return true
	}
	minutes := func(h, min string) int {
		a, _ := strconv.Atoi(h)
		b, _ := strconv.Atoi(min)
		return a*60 + b
	}
	const day = 24 * 60
	at := minutes(m[2], m[3])
	switch offset := minutes(m[6], m[7]); m[5] {
	case "+":
		at -= offset
	case "-":
		at += offset
	}
	return (at+day)%day == day-1
}

// Ticks reads the value of verified or x-verified: one tick or a list of
// them. ok is false when any part of it is not a tick, which the schema
// reports for verified; the ticks that are ones are given all the same.
func Ticks(n *yaml.Node) (ticks []Tick, ok bool) {
	n = source.Deref(n)
	if n == nil {
		return nil, false
	}
	items := []*yaml.Node{n}
	if n.Kind == yaml.SequenceNode {
		items = source.Items(n)
	}
	ok = len(items) > 0
	for i, item := range items {
		if t, is := tick(item); is {
			t.Index = i
			if n.Kind != yaml.SequenceNode {
				t.Index = -1
			}
			ticks = append(ticks, t)
		} else {
			ok = false
		}
	}
	return ticks, ok
}

func tick(n *yaml.Node) (Tick, bool) {
	if n == nil || n.Kind != yaml.MappingNode {
		return Tick{}, false
	}
	for _, p := range source.Pairs(n) {
		switch k := p.Key.Value; k {
		case "by", "name", "at", "text":
			if p.Value.Kind != yaml.ScalarNode || p.Value.ShortTag() != "!!str" && !(k == "at" && p.Value.ShortTag() == "!!timestamp") {
				return Tick{}, false
			}
		default:
			if !spec.IsExtensionKey(k) {
				return Tick{}, false
			}
		}
	}
	str := func(k string) string { return source.Str(source.Child(n, k)) }
	t := Tick{By: str("by"), Name: str("name"), At: str("at"), Text: str("text"), Node: n}
	return t, role.MatchString(t.By) && t.Name != "" && IsInstant(t.At) && textDigest.MatchString(t.Text)
}

// Old is an x-verified of an element: Node is the element's mapping, whose
// key specarch upgrade renames, and Why says why it cannot, "" when it can.
type Old struct {
	Key, Node *yaml.Node
	Pointer   string // of the key, in the specification
	Why       string
}

// OldOnes lists each x-verified at an element's own level in one file, by
// the file's path relative to the specification's folder.
func OldOnes(rel string, root *yaml.Node) []Old {
	var out []Old
	seen := map[*yaml.Node]bool{}
	for _, e := range inFile(rel, root) {
		if seen[e.Node] {
			continue
		}
		seen[e.Node] = true
		for _, p := range source.Pairs(e.Node) {
			if p.Key.Value != OldKey {
				continue
			}
			o := Old{Key: p.Key, Node: e.Node, Pointer: e.Pointer() + "/" + OldKey}
			if source.Child(e.Node, Key) != nil {
				o.Why = "the element has " + Key + " too, so specarch upgrade does not rename " + OldKey + "; keep one of them"
			} else if _, ok := Ticks(p.Value); !ok {
				o.Why = OldKey + " is not a tick, so specarch upgrade does not rename it to " + Key + "; write it with by, a stakeholder, name, the person, at, a date and time with its time zone, and text, 12 hexadecimal digits, or take it out"
			}
			out = append(out, o)
			break // a second x-verified is duplicate_key's
		}
	}
	return out
}

// Digest is a tick's text: the first 12 hexadecimal digits of the SHA-256
// of the element without its ticks, in RFC 8785's canonical JSON, of
// the value specarch model prints.
func Digest(n *yaml.Node) (string, error) {
	v := source.ValueOf(n)
	if m, ok := v.(map[string]any); ok {
		delete(m, Key)
		delete(m, OldKey)
	}
	data, err := canonical.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:12], nil
}

// State is where the reading of an element stands.
type State int

const (
	// NotVerified is an element with no tick.
	NotVerified State = iota
	// Verified is an element whose every tick is of its text now.
	Verified
	// Changed is an element with a tick of another text.
	Changed
)

// StateOf is the state of an element, with its ticks.
func StateOf(n *yaml.Node) (State, []Tick) {
	ticks, _ := Ticks(source.Child(n, Key))
	if len(ticks) == 0 {
		return NotVerified, nil
	}
	now, err := Digest(n)
	if err != nil {
		now = "none (" + err.Error() + ")"
	}
	state := Verified
	for i := range ticks {
		ticks[i].Now = now
		if ticks[i].Text != now {
			ticks[i].Changed = true
			state = Changed
		}
	}
	return state, ticks
}

// Without is a specification's document without the ticks of its elements,
// under either key. The elements with none are the document's own nodes.
func Without(root *yaml.Node) *yaml.Node {
	ticked := map[*yaml.Node]bool{}
	for _, e := range Elements(root) {
		if source.Child(e.Node, Key) != nil || source.Child(e.Node, OldKey) != nil {
			ticked[e.Node] = true
		}
	}
	if len(ticked) == 0 {
		return root
	}
	var keep func(n *yaml.Node, depth int) *yaml.Node
	keep = func(n *yaml.Node, depth int) *yaml.Node {
		d := source.Deref(n)
		if d == nil || d.Kind != yaml.MappingNode || depth == 0 {
			return n
		}
		out := *d
		out.Content = nil
		for i := 0; i+1 < len(d.Content); i += 2 {
			if k := d.Content[i].Value; ticked[d] && (k == Key || k == OldKey) {
				continue
			}
			out.Content = append(out.Content, d.Content[i], keep(d.Content[i+1], depth-1))
		}
		return &out
	}
	return keep(root, 4) // the document, a section, a path and its operation
}
