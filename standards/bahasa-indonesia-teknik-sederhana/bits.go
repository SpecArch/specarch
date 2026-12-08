// Package bits checks a text against the measurable rules of Bahasa
// Indonesia Teknik Sederhana (BITS), the standard in this folder. ATURAN.md
// holds every rule; aturan.json holds the limits and the word lists the
// check reads. The package uses the Go standard library only, so the folder
// can move to a repository of its own.
//
// The check finds what a program can measure: a long sentence, a passive
// that names its agent with "oleh", an idiom, a filler phrase, a stiff
// translation of a technical term, too many "yang" in one sentence and a
// long chain of nouns. Each finding is advice for the writer. The caller
// decides how to show it; a finding never makes a text invalid.
package bits

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// The interface, the same as the writing check of SpecArch: Findings takes
// a text and its kind and gives one line for each finding, sentence by
// sentence.
const (
	// KindInstruction is a text that tells someone what to do: a step.
	KindInstruction = "instruction"
	// KindDescription is a text that says what is. Any kind other than
	// KindInstruction is read as a description.
	KindDescription = "description"
	// Hint is the advice a caller shows after the findings of a text.
	Hint = "tulis kalimat pendek, satu ide per kalimat"
)

//go:embed aturan.json
var aturanJSON []byte

// Phrase is a phrase of a word list, with the form to write in its place.
type Phrase struct {
	Text    string `json:"teks"`
	Replace string `json:"ganti"`
	Use     string `json:"pakai"`
}

// Rules is aturan.json: the limits and the word lists of the check.
type Rules struct {
	Standard             string   `json:"standard"`
	Name                 string   `json:"name"`
	InstructionWordLimit int      `json:"batasKataInstruksi"`
	DescriptionWordLimit int      `json:"batasKataDeskripsi"`
	YangLimit            int      `json:"batasYang"`
	NounChainLimit       int      `json:"batasRangkaianKataBenda"`
	Abbreviations        []string `json:"singkatan"`
	PassivePrefixes      []string `json:"awalanPasif"`
	Idioms               []string `json:"ungkapan"`
	Fillers              []Phrase `json:"kataPengisi"`
	StiffTerms           []Phrase `json:"istilahKaku"`
	FunctionWords        []string `json:"kataTugas"`
	VerbPrefixes         []string `json:"awalanKerja"`
	Markers              []string `json:"penandaBahasa"`
}

// The rules, read once from aturan.json.
var (
	rules         = mustLoad(aturanJSON)
	abbreviations = set(rules.Abbreviations)
	functionWords = set(rules.FunctionWords)
	markers       = set(rules.Markers)
)

// Load reads the rules from the bytes of aturan.json.
func Load(b []byte) (Rules, error) {
	var r Rules
	err := json.Unmarshal(b, &r)
	return r, err
}

// Current gives the rules the check reads.
func Current() Rules { return rules }

func mustLoad(b []byte) Rules {
	r, err := Load(b)
	if err != nil {
		panic("bits: aturan.json cannot be read: " + err.Error())
	}
	return r
}

func set(words []string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

// Findings lists what a text of the given kind breaks of the measurable
// rules, sentence by sentence, in Indonesian.
func Findings(text, kind string) []string {
	limit, name := rules.DescriptionWordLimit, "deskripsi"
	if kind == KindInstruction {
		limit, name = rules.InstructionWordLimit, "instruksi"
	}
	var out []string
	for i, s := range Sentences(text) {
		n := i + 1
		if w := wordCount(s); w > limit {
			out = append(out, fmt.Sprintf("kalimat %d punya %d kata, lebih dari %d untuk %s", n, w, limit, name))
		}
		used := quotedText.ReplaceAllString(s, `""`)
		lower := asciiLower(used)
		if p := passiveWithAgent(used); p != "" {
			out = append(out, fmt.Sprintf("kalimat %d pakai pasif dengan oleh (%q); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting", n, p))
		}
		for _, m := range matches(lower, rules.Idioms) {
			out = append(out, fmt.Sprintf("kalimat %d pakai ungkapan %q; tulis dengan kata biasa", n, m))
		}
		for _, m := range matches(lower, phraseTexts(rules.Fillers)) {
			if r := phraseFor(rules.Fillers, m).Replace; r != "" {
				out = append(out, fmt.Sprintf("kalimat %d pakai kata pengisi %q; ganti dengan %q", n, m, r))
			} else {
				out = append(out, fmt.Sprintf("kalimat %d pakai kata pengisi %q; buang saja", n, m))
			}
		}
		for _, m := range matches(lower, phraseTexts(rules.StiffTerms)) {
			out = append(out, fmt.Sprintf("kalimat %d pakai istilah %q; di tim biasanya disebut %q", n, m, phraseFor(rules.StiffTerms, m).Use))
		}
		if y := yangCount(lower); y > rules.YangLimit {
			out = append(out, fmt.Sprintf("kalimat %d punya %d kata yang, lebih dari %d; pecah jadi dua kalimat", n, y, rules.YangLimit))
		}
		for _, chain := range nounChains(used, kind == KindInstruction) {
			out = append(out, fmt.Sprintf("kalimat %d punya rangkaian %d kata benda (%q); sambungkan dengan untuk, dari atau milik", n, len(chain), strings.Join(chain, " ")))
		}
	}
	return out
}

// Score counts the words of a text that mark it as Indonesian: the common
// function words of aturan.json's penandaBahasa. A caller that checks texts
// in two languages compares it with the count of its other language.
func Score(text string) int {
	n := 0
	for _, w := range strings.Fields(asciiLower(text)) {
		if markers[strings.TrimFunc(w, notWordChar)] {
			n++
		}
	}
	return n
}

// asciiLower lowers the ASCII letters of s and leaves every other byte as
// it is, so an offset in s is the same offset in the result.
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

func isASCIILetter(c rune) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

func isWordByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_'
}

// notWordChar is a rune trimmed from the ends of a word: anything but an
// ASCII letter, a digit or a hyphen.
func notWordChar(r rune) bool { return !(isASCIILetter(r) || '0' <= r && r <= '9' || r == '-') }

// passiveWithAgent finds a passive that names its agent: a word that starts
// with a passive prefix (di- or ter-, with or without a hyphen) and at
// least three letters after it, at most one word between, then "oleh",
// and not "oleh karena" or "oleh sebab", which mean "because". It gives the words from
// the verb to "oleh" in lower case, or "" when there is none. A word with a
// mark after it, such as a comma, ends the clause and is no verb here.
func passiveWithAgent(s string) string {
	words := strings.Fields(asciiLower(s))
	for i, w := range words {
		if !passiveVerb(w) {
			continue
		}
		for j := i + 1; j <= i+2 && j < len(words); j++ {
			if words[j] == "oleh" {
				if j+1 < len(words) && notAgent[strings.TrimFunc(words[j+1], notWordChar)] {
					break
				}
				return strings.Join(words[i:j+1], " ")
			}
			if !plainWord(words[j]) {
				break
			}
		}
	}
	return ""
}

// notAgent holds the words that make "oleh" mean "because", not "by".
var notAgent = map[string]bool{"karena": true, "sebab": true}

func passiveVerb(w string) bool {
	if !plainWord(w) {
		return false
	}
	for _, p := range rules.PassivePrefixes {
		rest := strings.TrimPrefix(strings.TrimPrefix(w, p), "-")
		if strings.HasPrefix(w, p) && len(rest) >= 3 {
			return true
		}
	}
	return false
}

// plainWord is a word of ASCII letters and hyphens only, so it has no mark
// that ends a clause.
func plainWord(w string) bool {
	if w == "" {
		return false
	}
	for _, r := range w {
		if !isASCIILetter(r) && r != '-' {
			return false
		}
	}
	return true
}

// matches gives each phrase of list found in the lower-case text s as a
// whole phrase, with no letter, digit or underscore just before or after
// it, in the order the phrases stand in the text.
func matches(s string, list []string) []string {
	type hit struct {
		at     int
		phrase string
	}
	var hits []hit
	for _, p := range list {
		for from := 0; from <= len(s); {
			k := strings.Index(s[from:], p)
			if k < 0 {
				break
			}
			at := from + k
			end := at + len(p)
			if (at == 0 || !isWordByte(s[at-1])) && (end == len(s) || !isWordByte(s[end])) {
				hits = append(hits, hit{at, p})
			}
			from = at + 1
		}
	}
	sort.SliceStable(hits, func(a, b int) bool {
		if hits[a].at != hits[b].at {
			return hits[a].at < hits[b].at
		}
		return hits[a].phrase < hits[b].phrase
	})
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.phrase
	}
	return out
}

func phraseTexts(list []Phrase) []string {
	out := make([]string, len(list))
	for i, p := range list {
		out[i] = p.Text
	}
	return out
}

func phraseFor(list []Phrase, text string) Phrase {
	for _, p := range list {
		if p.Text == text {
			return p
		}
	}
	return Phrase{}
}

func yangCount(lower string) int {
	n := 0
	for _, w := range strings.Fields(lower) {
		if strings.TrimFunc(w, notWordChar) == "yang" {
			n++
		}
	}
	return n
}

// nounChains finds each run of more than NounChainLimit words that are
// likely nouns: words of letters and hyphens that are not function words,
// carry no verb affix (me-, ber-, di-, ter-, -kan) and have no capital
// letter, which marks a name or an abbreviation, except the first word of
// the sentence. In an instruction the first plain word that is not a
// function word is the bare verb that BITS-3 asks for, so it starts no run,
// also behind a leading function word ("Jangan salin ...", "Lalu salin
// ..."). A mark before a word starts a new
// run; a mark after a word ends the run with it. The rule misses some
// chains and finds few that are none: it is a hint for the reader, not a
// parse.
func nounChains(s string, instruction bool) [][]string {
	var out [][]string
	var run []string
	closeRun := func() {
		if len(run) > rules.NounChainLimit {
			out = append(out, run)
		}
		run = nil
	}
	verbSeen := !instruction
	for i, raw := range strings.Fields(s) {
		core := strings.TrimFunc(raw, notWordChar)
		if !verbSeen && plainWord(core) && strings.Trim(core, "-") != "" && !functionWords[asciiLower(core)] {
			verbSeen = true
			closeRun()
			continue
		}
		if !likelyNoun(core, i == 0) {
			closeRun()
			continue
		}
		if !strings.HasPrefix(raw, core) {
			closeRun()
		}
		run = append(run, core)
		if !strings.HasSuffix(raw, core) {
			closeRun()
		}
	}
	closeRun()
	return out
}

func likelyNoun(core string, first bool) bool {
	if !plainWord(core) || strings.Trim(core, "-") == "" {
		return false
	}
	lower := asciiLower(core)
	if functionWords[lower] || !first && lower != core {
		return false
	}
	for _, p := range rules.VerbPrefixes {
		if strings.HasPrefix(lower, p) && len(lower) >= len(p)+3 {
			return false
		}
	}
	return !(strings.HasSuffix(lower, "kan") && len(lower) >= 6)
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
	// quotedText is a span in double quotes, straight or curly: a phrase
	// the text mentions, not one it uses. Only its words are counted.
	quotedText = regexp.MustCompile(`"[^"]*"|\x{201C}[^\x{201D}]*\x{201D}`)
)

// Sentences splits a text into the sentences the check reads. Fenced code
// and table rows are left out. A heading is a sentence, and a list item
// starts one. A code span is one word. A sentence ends at a word whose last
// mark before closing brackets and quotes is a full stop, a question mark
// or an exclamation mark, except an abbreviation of aturan.json's singkatan
// such as "dll.", and except inside a quoted span.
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

func insideQuote(quotes [][]int, end int) bool {
	for _, q := range quotes {
		if q[0] < end && end < q[1] {
			return true
		}
	}
	return false
}

func endsSentence(w string) bool {
	if abbreviations[asciiLower(strings.TrimLeft(w, "(\"'[“‘"))] {
		return false
	}
	core := strings.TrimRight(w, ")\"'*_]”’")
	if core == "" {
		return false
	}
	last := core[len(core)-1]
	return last == '.' || last == '?' || last == '!'
}
