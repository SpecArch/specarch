package validate

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
	bits "github.com/SpecArch/specarch/standards/bahasa-indonesia-teknik-sederhana"
)

// The writing standard (ADR-256): the text of a specification follows
// Simplified Technical English, in the style of ASD-STE100, unless
// info.writingStandard names bits, Bahasa Indonesia Teknik Sederhana, whose
// check lives in standards/bahasa-indonesia-teknik-sederhana (ADR-258), a
// list of ste and bits, or none. The check finds only what a rule can
// measure: a sentence over the word limit, a passive that names its agent
// with "by", and an idiom from a short closed list. The rest of the
// standard (one idea in each sentence, one word for one thing, the articles
// written) is a reader's judgement. Every finding is a warning, so a text
// that breaks the standard is read whole and the specification compiles.

// WritingStandardSTE, WritingStandardBITS and WritingStandardNone are the
// values of info.writingStandard; left out, the standard is ste. A list of
// ste and bits checks each text by the standard of its language.
const (
	WritingStandardSTE  = "ste"
	WritingStandardBITS = "bits"
	WritingStandardNone = "none"
)

// englishMarkers are the common English function words that mark a text
// as English, counted against bits.Score when a specification names both
// standards.
var englishMarkers = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true, "be": true, "by": true,
	"each": true, "for": true, "from": true, "if": true, "in": true, "is": true, "it": true, "must": true,
	"not": true, "of": true, "on": true, "or": true, "that": true, "the": true, "this": true, "to": true,
	"when": true, "will": true, "with": true,
}

// englishScore counts the English marker words of a text, as bits.Score
// counts the Indonesian ones: each word in lower case, with the marks at
// its ends taken off.
func englishScore(text string) int {
	n := 0
	for _, w := range strings.Fields(text) {
		w = strings.TrimFunc(w, func(r rune) bool {
			return !('a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '-')
		})
		if englishMarkers[asciiLower(w)] {
			n++
		}
	}
	return n
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// The word limits of one sentence: an instruction tells someone to do
// something, a description says what is.
const (
	instructionWordLimit = 20
	descriptionWordLimit = 25
)

// writingKeys are the keys whose text the check reads, with the kind of
// text each holds: an instruction (a step's action and check) or a
// description. A key not listed is not read: a name, a title, a message a
// user sees, a formula and an example's value are not prose of the
// specification. An instruction key is read only in a step (isStep).
var writingKeys = map[string]string{
	"description":  "description",
	"summary":      "description",
	"statement":    "description",
	"definition":   "description",
	"acceptance":   "description",
	"context":      "description",
	"decision":     "description",
	"consequences": "description",
	"why":          "description",
	"effect":       "description",
	"scenario":     "description",
	"action":       "instruction",
	"check":        "instruction",
}

// principleKeys are the keys read only in a rule of a principle, whose
// design, code and named review are prose (ADR-264); elsewhere they are
// names.
var principleKeys = map[string]bool{"design": true, "code": true, "review": true}

// proseKind is the kind of text the check reads under key in the mapping at
// path, or empty when it does not read it.
func proseKind(key string, path []string) string {
	kind := writingKeys[key]
	if kind == "instruction" && !isStep(path) {
		return ""
	}
	if principleKeys[key] && len(path) >= 4 && path[0] == "principles" && path[2] == "rules" {
		return "description"
	}
	return kind
}

// passiveWithAgent is a form of "be", at most one adverb ending in -ly, a
// past participle (a word ending in -ed or a common irregular one) and
// "by": the passive a rule finds without guessing, because it names the
// agent that the active sentence puts first. A passive without "by" ("is
// kept") is often the plainest way to state a rule, and is left to the
// reader.
var passiveWithAgent = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_])((?:is|are|was|were|be|been|being) (?:[A-Za-z]+ly )?(?:[A-Za-z]+ed|built|chosen|done|drawn|found|given|held|kept|known|left|made|meant|put|read|run|seen|sent|set|shown|taken|told|written) by)(?:$|[^A-Za-z0-9_])`)

// writingIdioms is SpecArch's own short closed list of idioms and figures
// of speech that a reader in a second language may not know.
var writingIdioms = []string{
	"a piece of cake",
	"at the end of the day",
	"back to square one",
	"ballpark figure",
	"bells and whistles",
	"bite the bullet",
	"by and large",
	"cut corners",
	"drop the ball",
	"game changer",
	"heavy lifting",
	"hit the ground running",
	"in a nutshell",
	"jump through hoops",
	"keep an eye on",
	"low-hanging fruit",
	"move the needle",
	"moving target",
	"on the back burner",
	"on the fly",
	"on the same page",
	"out of the box",
	"rule of thumb",
	"silver bullet",
	"the bottom line",
	"think outside the box",
	"touch base",
	"under the hood",
	"up in the air",
}

var idiomPattern = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_])(` + strings.Join(writingIdioms, "|") + `)(?:$|[^A-Za-z0-9_])`)

// quotedText is a span in double quotes, straight or curly: a phrase the
// text mentions, such as an example of what not to write, and not one it
// uses. The passive and idiom rules do not read it; its words still count.
var quotedText = regexp.MustCompile(`"[^"]*"|\x{201C}[^\x{201D}]*\x{201D}`)

// stepLists are the keys that hold a list of steps whose action and check
// are instructions: the steps of a procedure, a migration, a check and a
// dead-letter queue, a migration's rollback and a monitor's response.
var stepLists = map[string]bool{"steps": true, "rollback": true, "response": true}

// isStep tells whether the mapping at path is a step whose action and check
// hold an instruction: an item of a list of steps, and not a step of a flow,
// whose action is the label of an action on a page.
func isStep(path []string) bool {
	n := len(path)
	if n < 2 || !stepLists[path[n-2]] {
		return false
	}
	if _, err := strconv.Atoi(path[n-1]); err != nil {
		return false
	}
	return n < 4 || path[n-4] != "flows"
}

// abbreviations end in a full stop that ends no sentence.
var abbreviations = map[string]bool{"e.g.": true, "i.e.": true, "etc.": true, "cf.": true, "vs.": true}

// writingStandards are the standards the text of the file follows, in the
// order its info.writingStandard names them: ste when the file gives none,
// and none when it says none. A value the check does not know is left out;
// the schema reports it.
func (c *checker) writingStandards() []string {
	v := source.Deref(source.Child(source.Child(c.root, "info"), "writingStandard"))
	if v == nil {
		return []string{WritingStandardSTE}
	}
	var names []string
	if v.Kind == yaml.SequenceNode {
		for _, item := range source.Items(v) {
			names = append(names, source.Str(item))
		}
	} else {
		names = []string{source.Str(v)}
	}
	var out []string
	for _, n := range names {
		if (n == WritingStandardSTE || n == WritingStandardBITS) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	if len(out) == 0 && len(names) == 1 && names[0] == "" {
		return []string{WritingStandardSTE}
	}
	return out
}

// standardOf is the standard a text is checked by: the only one, or, when
// the file names ste and bits, the one whose language has more marker
// words in the text, and the first named on a tie.
func standardOf(standards []string, text string) string {
	if len(standards) == 1 {
		return standards[0]
	}
	id, en := bits.Score(text), englishScore(text)
	switch {
	case id > en:
		return WritingStandardBITS
	case en > id:
		return WritingStandardSTE
	}
	return standards[0]
}

// checkWritingStandard warns of each text that breaks a measurable rule of
// the writing standard, once per text, naming every rule it breaks.
func (c *checker) checkWritingStandard() {
	standards := c.writingStandards()
	if len(standards) == 0 {
		return
	}
	walkProse(c.root, nil, func(n *yaml.Node, path []string) {
		for _, p := range source.Pairs(n) {
			kind := proseKind(p.Key.Value, path)
			if kind == "" {
				continue
			}
			v := source.Deref(p.Value)
			at := append(append([]string{}, path...), p.Key.Value)
			switch {
			case source.IsScalar(v):
				c.checkWriting(v, at, kind, standards)
			case v != nil && v.Kind == yaml.SequenceNode:
				for i, item := range source.Items(v) {
					if source.IsScalar(item) {
						c.checkWriting(item, append(append([]string{}, at...), fmt.Sprint(i)), kind, standards)
					}
				}
			}
		}
	})
}

// walkProse calls fn on every mapping in the tree, with its path, as walk
// does, but does not go into a value that is data (dataValue).
func walkProse(n *yaml.Node, path []string, fn func(*yaml.Node, []string)) {
	n = source.Deref(n)
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		fn(n, path)
		for _, p := range source.Pairs(n) {
			if !dataValue(n, p.Key.Value, source.Deref(p.Value), path) {
				walkProse(p.Value, append(append([]string{}, path...), p.Key.Value), fn)
			}
		}
	case yaml.SequenceNode:
		for i, item := range source.Items(n) {
			walkProse(item, append(append([]string{}, path...), fmt.Sprint(i)), fn)
		}
	}
}

// dataValue tells whether the value v of key in the mapping m at path holds
// names or data of the system and no prose of the specification, so that a
// key in it named like a prose key, such as an input named description, is
// not read: the values of an enum under valueDescriptions, the list of
// examples of an algorithm, a mapping or a field, the conditions and the
// output of a decision rule, the default and const of a field or a claim,
// which have a type, and the value of a design token.
func dataValue(m *yaml.Node, key string, v *yaml.Node, path []string) bool {
	switch key {
	case "valueDescriptions", "$value":
		return true
	case "examples":
		return v != nil && v.Kind == yaml.SequenceNode
	case "when", "then":
		n := len(path)
		if n < 2 || path[n-2] != "rules" {
			return false
		}
		_, err := strconv.Atoi(path[n-1])
		return err == nil
	case "default", "const":
		t := source.Deref(source.Child(m, "type"))
		return t != nil && (t.Kind == yaml.ScalarNode || t.Kind == yaml.SequenceNode)
	}
	return false
}

func (c *checker) checkWriting(n *yaml.Node, path []string, kind string, standards []string) {
	if standardOf(standards, n.Value) == WritingStandardBITS {
		if findings := bits.Findings(n.Value, kind); len(findings) > 0 {
			c.warn(n, source.Pointer(path...), RuleWritingStandard,
				"the text breaks the writing standard bits: %s; %s, or set info.writingStandard to none",
				strings.Join(findings, "; "), bits.Hint)
		}
		return
	}
	if findings := WritingFindings(n.Value, kind); len(findings) > 0 {
		c.warn(n, source.Pointer(path...), RuleWritingStandard,
			"the text breaks the writing standard ste: %s; write short active sentences, one idea each, or set info.writingStandard to none",
			strings.Join(findings, "; "))
	}
}

// WritingFindings lists what a text of the given kind, instruction or
// description, breaks of the measurable rules, sentence by sentence.
func WritingFindings(text, kind string) []string {
	limit, name := descriptionWordLimit, "a description"
	if kind == "instruction" {
		limit, name = instructionWordLimit, "an instruction"
	}
	var out []string
	for i, s := range Sentences(text) {
		if w := wordCount(s); w > limit {
			out = append(out, fmt.Sprintf("sentence %d has %d words, more than %d for %s", i+1, w, limit, name))
		}
		used := quotedText.ReplaceAllString(s, `""`)
		if m := passiveWithAgent.FindStringSubmatch(used); m != nil {
			out = append(out, fmt.Sprintf("sentence %d is in the passive voice (%q); put who acts first", i+1, strings.ToLower(m[1])))
		}
		for _, m := range idiomPattern.FindAllStringSubmatch(used, -1) {
			out = append(out, fmt.Sprintf("sentence %d has the idiom %q; say it in plain words", i+1, strings.ToLower(m[1])))
		}
	}
	return out
}

// wordCount counts the words of a sentence: the parts between spaces that
// hold a letter or a digit, so a dash standing alone is no word.
func wordCount(s string) int {
	n := 0
	for _, w := range strings.Fields(s) {
		if strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

var (
	headingLine = regexp.MustCompile(`^#{1,6} `)
	listMarker  = regexp.MustCompile(`^(?:[-*+]|[0-9]+[.)]) `)
	codeSpan    = regexp.MustCompile("`[^`]*`")
)

// Sentences splits a text into the sentences the check counts. Fenced code
// and table rows are left out. A heading is a sentence, and a list item
// starts one. A code span is one word. A sentence ends at a word whose
// last mark before closing brackets and quotes is a full stop, a question
// mark or an exclamation mark, except an abbreviation such as "e.g.", and
// except inside a quoted span: a quote is a mention, so its full stops end
// no sentence of the text, and the passive and idiom rules see it whole.
// Words are separated by spaces, tabs and line breaks.
func Sentences(text string) []string {
	var blocks []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, " "))
			cur = nil
		}
	}
	fenced := false
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			fenced = !fenced
			flush()
		case fenced:
		case t == "" || strings.HasPrefix(t, "|"):
			flush()
		case headingLine.MatchString(t):
			flush()
			cur = append(cur, strings.TrimLeft(t, "#"))
			flush()
		case listMarker.MatchString(t):
			flush()
			cur = append(cur, t[len(listMarker.FindString(t)):])
		default:
			cur = append(cur, t)
		}
	}
	flush()
	var out []string
	for _, b := range blocks {
		b = codeSpan.ReplaceAllString(b, "code")
		quotes := quotedText.FindAllStringIndex(b, -1)
		var words []string
		start := 0
		for _, span := range fieldSpans(b) {
			w := b[span[0]:span[1]]
			words = append(words, w)
			if endsSentence(w) && !insideQuote(quotes, span[1]) {
				out = append(out, strings.Join(words[start:], " "))
				start = len(words)
			}
		}
		if start < len(words) {
			out = append(out, strings.Join(words[start:], " "))
		}
	}
	return out
}

// fieldSpans gives the start and end of each word of s, the parts between
// spaces, as strings.Fields splits them.
func fieldSpans(s string) [][2]int {
	var out [][2]int
	start := -1
	for i, r := range s {
		switch {
		case unicode.IsSpace(r) && start >= 0:
			out = append(out, [2]int{start, i})
			start = -1
		case !unicode.IsSpace(r) && start < 0:
			start = i
		}
	}
	if start >= 0 {
		out = append(out, [2]int{start, len(s)})
	}
	return out
}

// insideQuote tells whether a word that ends at end ends inside a quoted
// span, before its closing quote.
func insideQuote(quotes [][]int, end int) bool {
	for _, q := range quotes {
		if q[0] < end && end < q[1] {
			return true
		}
	}
	return false
}

// endsSentence tells whether a word ends its sentence. The opening and
// closing marks are brackets and quotes, straight or curly.
func endsSentence(w string) bool {
	if abbreviations[strings.ToLower(strings.TrimLeft(w, "(\"'[\u201C\u2018"))] {
		return false
	}
	core := strings.TrimRight(w, ")\"'*_]\u201D\u2019")
	if core == "" {
		return false
	}
	last := core[len(core)-1]
	return last == '.' || last == '?' || last == '!'
}
