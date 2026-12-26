package source

import (
	"regexp"
	"strconv"
	"strings"
)

// A file that does not parse keeps what can be read (ADR-080). YAML reads a
// document as one unit and refuses it whole at the first syntax error, so
// every entry of the file would be lost and every reference to one of them
// would be reported again. Instead the file is read entry by entry, by its
// indentation: an entry is parsed with the lines of the keys above it and
// every other line made a comment, so each value keeps its line and column.
// An entry that parses with the entries kept before it is kept. One that does not is read entry by entry in
// its turn when it is a key whose value is on the lines below, and is
// otherwise kept by its name with no value (held), its line cut after the
// key, so whatever refers to it still finds it; a top-level key is left out
// instead, since nothing refers to a section by name. Each entry that does
// not parse is a syntax error at its own line and pointer, and nothing else
// is reported at it, inside it, or of it as missing (Doc.Held). A line whose
// name cannot be told, such as a key whose quote is not closed, is a syntax
// error at its own line and at the pointer of the entry that holds it. When
// nothing in that entry could be read, it is held or left out itself, since
// it reads as empty and is not.
//
// A file holds one document. A line --- or ... after its first line ends it,
// since no value of YAML can hold such a line at the start of a line. Of a
// file that does not parse only the first document is read, and a document
// with content after it is an error at its marker.

const (
	tabNote     = "this line is indented with a tab, and YAML indents with spaces only; indent it with spaces"
	heldNote    = "; the other entries of the file are read, and this one is kept by its name only until it parses"
	droppedNote = "; the other entries of the file are read, and this one is left out until it parses"
	secondNote  = "a file holds one YAML document; found a second"
)

type reader struct {
	lines    []string
	held     []string
	problems []Problem
	// unread tells that a top-level section was left out since no line in it
	// could be read.
	unread bool
}

// readable reads what can be read of a file that does not parse; nil when
// no entry can be told apart from the error.
func readable(data []byte) *Doc {
	r := &reader{lines: Lines(string(data))}
	ctx := map[int]string{}
	lo, started := 0, false
	// A directive or a document start before the first key is kept as it is.
	for lo < len(r.lines) {
		t := strings.TrimLeft(r.lines[lo], " ")
		if isMarker(r.lines[lo]) && strings.HasPrefix(t, "...") {
			// A document end before any document is an error of its own.
			if p := r.parses(ctx, map[int]string{lo: r.lines[lo]}); p != nil {
				r.problems = append(r.problems, Problem{Line: lo + 1, Path: "/", Rule: p.Rule, Message: p.Message + droppedNote, Detail: p.Detail})
				r.lines[lo] = "#"
				lo++
				continue
			}
		}
		if t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "%") && !strings.HasPrefix(t, "---") {
			break
		}
		if isMarker(r.lines[lo]) {
			if started {
				break
			}
			started = true
		}
		if t != "" && !strings.HasPrefix(t, "#") {
			ctx[lo] = r.lines[lo]
		}
		lo++
	}
	hi, second := r.firstDocument(ctx, lo)
	// A line indented with a tab is read by no YAML parser; it is left out.
	for i, l := range r.lines[:hi] {
		if strings.HasPrefix(l, "\t") && strings.TrimSpace(l) != "" {
			r.problems = append(r.problems, Problem{Line: i + 1, Path: "/", Rule: "yaml_syntax", Message: tabNote + droppedNote})
			r.lines[i] = "#"
		}
	}
	out := r.block(ctx, lo, hi, "", 0)
	if second > 0 {
		r.problems = append(r.problems, Problem{Line: second, Path: "/", Rule: "yaml_syntax", Message: secondNote})
	}
	if len(r.problems) == 0 {
		return nil
	}
	if len(out) == 0 {
		if !r.unread && hi == len(r.lines) {
			return nil
		}
		// Nothing of the file is left, and each line not read is known. The
		// error of the file read whole can name another line.
		for i := range r.problems {
			r.problems[i].Message = strings.TrimSuffix(r.problems[i].Message, droppedNote)
		}
		return &Doc{Problems: r.problems, Held: r.held}
	}
	d, _ := parseWhole([]byte(r.masked(ctx, out)))
	if d.Root == nil {
		return nil
	}
	d.Problems = append(r.problems, d.Problems...)
	d.Held = r.held
	return d
}

// Lines is a text's lines, split at each line feed and without a carriage
// return at their end, so a file with CR LF line ends has the lines it has
// with a line feed only.
func Lines(text string) []string {
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines
}

// firstDocument tells where the first document ends, and the line of the
// document with content after it, 0 when there is none. When no marker ends
// the first document, or it parses and nothing with content follows it, the
// whole file is read.
func (r *reader) firstDocument(ctx map[int]string, lo int) (end, second int) {
	end = lo
	for end < len(r.lines) && !isMarker(r.lines[end]) {
		end++
	}
	if end >= len(r.lines) {
		return len(r.lines), 0
	}
	if line, content := nextDocument(r.lines, end); content {
		return end, line
	}
	first := map[int]string{}
	for i := lo; i < end; i++ {
		first[i] = r.lines[i]
	}
	if r.parses(ctx, first) == nil {
		return len(r.lines), 0
	}
	return end, 0
}

// nextDocument tells the line of the document after the one that ends at
// line end, counted from 0: its --- line, or its first line of content when
// it has none, 0 when there is neither. content tells whether it holds
// anything. A % directive before the --- is not its line.
func nextDocument(lines []string, end int) (line int, content bool) {
	for i := end; i < len(lines); i++ {
		l := lines[i]
		if isMarker(l) {
			if line == 0 && l[0] == '-' {
				line = i + 1
			}
			l = l[3:]
		} else if strings.HasPrefix(l, "%") {
			continue
		}
		if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "#") {
			if line == 0 {
				line = i + 1
			}
			return line, true
		}
	}
	return line, false
}

// secondDocument is the line of the second document of a text that parses,
// read from the text, since the two builds' parsers name different lines of
// it; 0 when the text has none.
func secondDocument(text string) int {
	lines := splitLines(text)
	i := 0
	for i < len(lines) && !isMarker(lines[i]) {
		if t := strings.TrimSpace(lines[i]); t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "%") {
			break
		}
		i++
	}
	// The marker that starts the first document does not end it.
	for i++; i < len(lines) && !isMarker(lines[i]); i++ {
	}
	line, _ := nextDocument(lines, i)
	return line
}

// lineBreak is a line break of YAML 1.1, by which both parsers count lines.
var lineBreak = regexp.MustCompile(`\r\n|[\n\r\x{85}\x{2028}\x{2029}]`)

// splitLines is a text's lines as both parsers count them, without a byte
// order mark at its start.
func splitLines(text string) []string {
	return lineBreak.Split(strings.TrimPrefix(text, "\ufeff"), -1)
}

// isMarker tells whether a line starts or ends a document: --- or ... at its
// start, alone or before a space.
func isMarker(line string) bool {
	return (strings.HasPrefix(line, "---") || strings.HasPrefix(line, "...")) &&
		(len(line) == 3 || strings.ContainsAny(line[3:4], " \t\r"))
}

// masked is the file with the lines of every given map as they are given
// and every other line a comment.
func (r *reader) masked(parts ...map[int]string) string {
	lines := make([]string, len(r.lines))
	for i := range lines {
		lines[i] = "#"
		for _, p := range parts {
			if l, ok := p[i]; ok {
				lines[i] = l
			}
		}
	}
	return strings.Join(lines, "\n")
}

// parses reads the file made of the given lines, and returns its syntax
// error, or nil when it parses.
func (r *reader) parses(parts ...map[int]string) *Problem {
	d, syntax := parseWhole([]byte(r.masked(parts...)))
	if syntax {
		return &d.Problems[0]
	}
	return nil
}

// block reads the entries between lines lo and hi, under the keys of ctx,
// and returns the lines to read them by.
func (r *reader) block(ctx map[int]string, lo, hi int, ptr string, depth int) map[int]string {
	var starts []int
	indent, items := -1, false
	for i := lo; i < hi; i++ {
		t := strings.TrimLeft(r.lines[i], " ")
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		at := len(r.lines[i]) - len(t)
		item := t == "-" || strings.HasPrefix(t, "- ")
		if indent < 0 {
			indent, items = at, item
		}
		// A list written at the indentation of the key that holds it
		// belongs to that key.
		if at <= indent && (items || !item || at < indent) {
			starts = append(starts, i)
		}
	}
	out := map[int]string{}
	for n, s := range starts {
		e := hi
		if n+1 < len(starts) {
			e = starts[n+1]
		}
		chunk := map[int]string{}
		for i := s; i < e; i++ {
			chunk[i] = r.lines[i]
		}
		problem := r.parses(ctx, out, chunk)
		if problem == nil {
			for i, l := range chunk {
				out[i] = l
			}
			continue
		}
		if problem.Line < s+1 || problem.Line > e {
			// Read with the lines after it made comments, an entry left open
			// fails where the file ends; the error is the entry's.
			problem.Line = s + 1
		}
		line := r.lines[s]
		key, cut, item, ok := entryOf(line)
		at := ptr
		if ok {
			if item {
				key = strconv.Itoa(n)
			}
			at = ptr + "/" + EscapeToken(key)
		}
		if after := strings.TrimSpace(line[len(cut):]); ok && !item && e-s > 1 && (after == "" || strings.HasPrefix(after, "#")) {
			// A key whose value is on the lines below: read its entries.
			problems, held := len(r.problems), len(r.held)
			inner := map[int]string{s: cut}
			for k, v := range ctx {
				inner[k] = v
			}
			sub := r.block(inner, s+1, e, at, depth+1)
			nothing := len(sub) == 0
			sub[s] = cut
			if len(r.problems) > problems && r.parses(ctx, out, sub) == nil {
				if nothing {
					// It holds lines and none could be read: it is not empty.
					r.held = append(r.held, at)
					if depth == 0 {
						r.unread = true
						continue
					}
					for i := range r.problems[problems:] {
						if p := &r.problems[problems+i]; p.Path == at {
							p.Message = strings.TrimSuffix(p.Message, droppedNote) + heldNote
						}
					}
				}
				for i, l := range sub {
					out[i] = l
				}
				continue
			}
			r.problems, r.held = r.problems[:problems], r.held[:held]
		}
		if ok && depth > 0 && r.parses(ctx, out, map[int]string{s: cut}) == nil {
			out[s] = cut
			r.held = append(r.held, at)
			r.problems = append(r.problems, Problem{Line: problem.Line, Path: at, Rule: problem.Rule, Message: problem.Message + heldNote, Detail: problem.Detail})
			continue
		}
		if ok {
			r.held = append(r.held, at)
		}
		r.problems = append(r.problems, Problem{Line: problem.Line, Path: orRoot(at), Rule: problem.Rule, Message: problem.Message + droppedNote, Detail: problem.Detail})
	}
	return out
}

// entryOf reads the start of an entry's first line: a list's item, whose
// line is cut after its dash, or a key, plain or quoted without escapes,
// cut after its colon. ok is false when the line starts no entry that can
// be told.
func entryOf(line string) (key, cut string, item, ok bool) {
	t := strings.TrimLeft(line, " ")
	lead := line[:len(line)-len(t)]
	if t == "-" || strings.HasPrefix(t, "- ") {
		return "", lead + "-", true, true
	}
	var rest string
	switch {
	case strings.HasPrefix(t, `"`):
		end := strings.Index(t[1:], `"`)
		if end < 0 || strings.Contains(t[1:1+end], `\`) {
			return "", "", false, false
		}
		key, rest = t[1:1+end], t[2+end:]
	case strings.HasPrefix(t, "'"):
		end := strings.Index(t[1:], "'")
		if end < 0 || strings.HasPrefix(t[2+end:], "'") {
			return "", "", false, false
		}
		key, rest = t[1:1+end], t[2+end:]
	case strings.ContainsAny(t[:1], "[]{},&*!|>%@`#?:-\t"):
		return "", "", false, false
	default:
		colon := -1
		for i := 0; i < len(t); i++ {
			if t[i] == ':' && (i+1 == len(t) || t[i+1] == ' ') {
				colon = i
				break
			}
			if t[i] == '#' && i > 0 && t[i-1] == ' ' {
				break
			}
		}
		if colon <= 0 {
			return "", "", false, false
		}
		key, rest = strings.TrimRight(t[:colon], " "), t[colon:]
	}
	if !strings.HasPrefix(rest, ":") || len(rest) > 1 && rest[1] != ' ' {
		return "", "", false, false
	}
	return key, line[:len(line)-len(rest)+1], false, true
}
