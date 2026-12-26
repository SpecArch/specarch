package source

import (
	"reflect"
	"strings"
	"testing"
)

// The parser refuses %YAML 1.2, so its line is read as 1.1. The text of the
// file and the same words inside a value stay (BUG-086).
func TestOlderVersion(t *testing.T) {
	const refused = "yaml: found incompatible YAML document"
	for _, c := range []struct {
		name, text, detail, want string
	}{
		{"first line", "%YAML 1.2\n---\na: 1\n", refused, "%YAML 1.1\n---\na: 1\n"},
		{"after a comment", "# %YAML 1.2\n%YAML 1.2\n---\na: 1\n", "yaml: line 1: found incompatible YAML document", "# %YAML 1.2\n%YAML 1.1\n---\na: 1\n"},
		{"after other line breaks", "# a\r# b\u0085# c\r\n%YAML 1.2\r---\ra: 1\r", "yaml: line 3: found incompatible YAML document", "# a\r# b\u0085# c\r\n%YAML 1.1\r---\ra: 1\r"},
		{"another version", "%YAML 1.3\n---\na: 1\n", refused, ""},
		{"another major version", "%YAML 2.2\n---\na: 1\n", refused, ""},
		{"another error", "%YAML 1.2\n---\na: [\n", "yaml: line 3: did not find expected node content", ""},
		{"a line past the end", "%YAML 1.2\n", "yaml: line 9: found incompatible YAML document", ""},
	} {
		data := []byte(c.text)
		got, ok := olderVersion(data, c.detail)
		if ok != (c.want != "") || string(got) != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, ok, c.want)
		}
		if string(data) != c.text {
			t.Errorf("%s: the text of the file was changed to %q", c.name, data)
		}
	}
}

func TestVersionDirectiveIsRead(t *testing.T) {
	d := Parse([]byte("%YAML 1.2\n---\na: \"%YAML 1.2\"\nb: |\n  %YAML 1.2\n"))
	if len(d.Problems) != 0 {
		t.Fatalf("problems: %+v", d.Problems)
	}
	v, _ := d.Value.(map[string]any)
	if v["a"] != "%YAML 1.2" || v["b"] != "%YAML 1.2\n" {
		t.Errorf("the values were changed: %#v", v)
	}
	if d := Parse([]byte("%YAML 1.3\n---\na: 1\n")); len(d.Problems) == 0 {
		t.Error("%YAML 1.3 was read")
	}
}

// The line of a second document is its --- line, or its first line of
// content when it has none (BUG-085).
func TestSecondDocument(t *testing.T) {
	for _, c := range []struct {
		name, text string
		want       int
	}{
		{"one document", "a: 1\n", 0},
		{"one document with markers", "---\na: 1\n...\n", 0},
		{"the marker", "a: 1\n---\n\n# note\nb: 2\n", 2},
		{"after a first marker", "---\na: 1\n---\nb: 2\n", 3},
		{"after a comment and a directive", "# note\n%YAML 1.1\n---\na: 1\n---\nb: 2\n", 5},
		{"a directive before the marker", "a: 1\n...\n%YAML 1.1\n---\nb: 2\n", 4},
		{"no marker", "a: 1\n...\n\nb: 2\n", 4},
		{"nothing after the marker", "a: 1\n---\n", 2},
		{"content on the marker's line", "a: 1\n--- b\n", 2},
		{"not a marker", "a: 1\n---b: 2\n", 0},
		{"other line breaks", "a: 1\r\nb: 2\rc: 3\u0085---\nd: 4\n", 4},
		{"the line breaks of Unicode", "a: 1\u2028b: 2\u2029---\nd: 4\n", 3},
		{"a byte order mark before a comment", "\ufeff# note\n---\na: 1\n---\nb: 2\n", 4},
	} {
		if got := secondDocument(c.text); got != c.want {
			t.Errorf("%s: line %d, want %d", c.name, got, c.want)
		}
	}
}

// An empty value with an anchor is at the anchor, and so is each alias of it,
// whichever of their keys has a ? (BUG-084).
func TestEmptyValueOfAlias(t *testing.T) {
	for _, c := range []struct {
		name, text   string
		line, column int
	}{
		{"the alias has a question", "k:\n  a: &e\n  ? b\n  : *e\n", 2, 6},
		{"the anchor has a question", "k:\n  ? a\n  : &e\n  b: *e\n", 3, 5},
	} {
		d := Parse([]byte(c.text))
		if len(d.Problems) != 0 || d.Root == nil {
			t.Errorf("%s: %+v", c.name, d.Problems)
			continue
		}
		for _, key := range []string{"a", "b"} {
			v, whole := Resolve(d.Root, []string{"k", key})
			if !whole || v.Line != c.line || v.Column != c.column {
				t.Errorf("%s: the value of %s is at %d:%d, want %d:%d", c.name, key, v.Line, v.Column, c.line, c.column)
			}
		}
	}
}

// The empty value of a key written with ? is at its key, and that of a key
// with a colon stays after the colon (BUG-084).
func TestEmptyValuePlace(t *testing.T) {
	for _, c := range []struct {
		name, text   string
		line, column int
	}{
		{"a question", "k:\n  ? a # note\n", 2, 5},
		{"the key on the next line", "k:\n  ?\n\n    a\n  ? b\n", 4, 5},
		{"a colon", "k:\n  a:\n  b: 1\n", 2, 5},
		{"a key that ends with a question mark", "k:\n  a?:\n", 2, 6},
		{"after other line breaks", "k:\r  ? a # note\r", 2, 5},
		{"an anchor", "k:\n  ? a\n  : &e\n", 3, 5},
	} {
		d := Parse([]byte(c.text))
		if len(d.Problems) != 0 || d.Root == nil {
			t.Errorf("%s: %+v", c.name, d.Problems)
			continue
		}
		v := d.Root.Content[1].Content[1]
		if v.Line != c.line || v.Column != c.column {
			t.Errorf("%s: the empty value is at %d:%d, want %d:%d", c.name, v.Line, v.Column, c.line, c.column)
		}
	}
}

// A file with CR LF line ends that does not parse gives the same errors, and
// keeps the same entries, as the file with a line feed only (BUG-088).
func TestReadableOfCRLF(t *testing.T) {
	for _, c := range []struct{ name, text string }{
		{"a key with entries below it", "k:\n  a:\n    \"b: 1\n  c: 2\n"},
		{"an empty line before a broken entry", "k:\n  a: 1\n\n  b: [1\n  c: 2\n"},
		{"a list item alone on its line", "k:\n  -\n    \"a: 1\n  - b: 2\n"},
		{"only broken lines", "k:\n  \"a: 1\n  \"b: 2\n"},
		{"a line indented with a tab", "k:\n  a: 1\n\tb: 2\n  c: 3\n"},
		{"a second document", "k:\n  \"a: 1\nl: 2\n---\nb: 2\n"},
		{"a marker before the first document", "...\nk:\n  a: [1\n  b: 2\n"},
		{"no line end after the last line", "k:\n  a: 1\n  b: [1"},
	} {
		want := Parse([]byte(c.text))
		if len(want.Problems) == 0 {
			t.Errorf("%s: the text parses", c.name)
		}
		got := Parse([]byte(strings.ReplaceAll(c.text, "\n", "\r\n")))
		if !reflect.DeepEqual(got.Problems, want.Problems) {
			t.Errorf("%s: problems %+v, want %+v", c.name, got.Problems, want.Problems)
		}
		if !reflect.DeepEqual(got.Held, want.Held) {
			t.Errorf("%s: held %v, want %v", c.name, got.Held, want.Held)
		}
		if !reflect.DeepEqual(got.Value, want.Value) {
			t.Errorf("%s: read %v, want %v", c.name, got.Value, want.Value)
		}
	}
}

// A flow collection and a repeated key read the same with CR LF line ends as
// with a line feed only, also in a file that parses (BUG-089).
func TestFlowOfCRLF(t *testing.T) {
	for _, c := range []struct {
		name, text string
		problems   int
	}{
		{"a key's ? alone on its line", "k: [\n  ?\n    a\n    : 1]\n", 0},
		{"a ? inside a value", "k: [a,\n  b?c]\n", 1},
		{"a tag on the line before the collection", "k: !t\n  [a, b?c]\n", 1},
		{"a collection not closed below a block scalar", "a: |\n  x\n\n  - [\nb: !t\n  {a: 1\n", 1},
		{"a repeated key", "k:\n  a: 1\n  a: 2\n", 1},
	} {
		want := Parse([]byte(c.text)).Problems
		if len(want) != c.problems {
			t.Errorf("%s: problems %+v, want %d", c.name, want, c.problems)
		}
		if got := Parse([]byte(strings.ReplaceAll(c.text, "\n", "\r\n"))).Problems; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: problems %+v, want %+v", c.name, got, want)
		}
	}
}

// Lines splits at each line feed and drops the carriage return before it.
func TestLines(t *testing.T) {
	for _, c := range []struct {
		text string
		want []string
	}{
		{"", []string{""}},
		{"a\nb\n", []string{"a", "b", ""}},
		{"a\r\n\r\nb\r\n", []string{"a", "", "b", ""}},
		{"a\r\nb\nc\r", []string{"a", "b", "c"}},
		{"a\rb\r\r\nc", []string{"a\rb\r", "c"}},
	} {
		if got := Lines(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Lines(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

// A file that starts with a byte order mark reads as the same file without
// it, at the same lines and columns, also when it does not parse (BUG-092).
func TestByteOrderMark(t *testing.T) {
	const mark = "\ufeff"
	for _, c := range []struct{ name, text string }{
		{"nothing else", ""},
		{"a value on the first line", "k: {a: 1}\n"},
		{"two keys", "k: 1\nl: 2\n"},
		{"a version directive", "%YAML 1.1\n---\nk: 1\n"},
		{"a later version directive", "%YAML 1.2\n---\nk: 1\n"},
		{"a version that is not read", "%YAML 1.3\n---\nk: 1\n"},
		{"a directive with no document start", "%YAML 1.1\nk: 1\n"},
		{"a document start", "---\nk: 1\n"},
		{"a document end", "...\nk:\n  a: [\n  b: 1\n"},
		{"a comment and a second document", "# note\n---\na: 1\n---\nb: 2\n"},
		{"a question on the first line", "? k\n"},
		{"a ? inside a value", "k: [a?b]\n"},
		{"a repeated key", "k: 1\nk: 2\n"},
		{"a broken entry after a directive", "%YAML 1.2\n---\nk:\n  \"a: 1\n  b: 2\n"},
		{"a broken first line", "k: \"a\nl:\n  b: 2\n"},
		{"other line breaks", "%YAML 1.2\r---\rk:\r  a: 1\r"},
	} {
		want := Parse([]byte(c.text))
		for _, marks := range []string{mark, mark + mark} {
			got := Parse([]byte(marks + c.text))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s, %d marks: %+v, want %+v", c.name, len(marks)/len(mark), got, want)
			}
		}
	}
}

// The offset of a column does not count a byte order mark (BUG-092).
func TestOffsetOfByteOrderMark(t *testing.T) {
	for _, text := range []string{"k: \"é\" # note\nl: 2\n", "\n k: 1"} {
		for line := 1; line <= 3; line++ {
			for column := 1; column <= 10; column++ {
				want, wantOK := OffsetOf([]byte(text), line, column)
				got, ok := OffsetOf([]byte("\ufeff"+text), line, column)
				if ok != wantOK || ok && got != want+3 {
					t.Errorf("%q at %d:%d: %d, %v; want %d, %v", text, line, column, got, ok, want+3, wantOK)
				}
			}
		}
	}
}

// A directive with no --- after it is the error, whatever the parser stops
// at after it. The line is the one before the first text after it (BUG-093).
func TestDirectiveWithoutDocumentStart(t *testing.T) {
	const missing, version = "no_document_start", "directive"
	for _, c := range []struct {
		name, text string
		line       int
		class      string
	}{
		{"a key", "%YAML 1.1\nk: 1\n", 1, missing},
		{"version 1.2", "%YAML 1.2\nk: 1\n", 1, missing},
		{"a tag handle", "%TAG !e! tag:e,1:\nk: 1\n", 1, missing},
		{"nothing", "%YAML 1.1\n", 1, missing},
		{"a list", "%YAML 1.1\n- a\n", 1, missing},
		{"a question", "%YAML 1.1\n? a\n", 1, missing},
		{"a quote that is not closed", "%YAML 1.1\n\"a\n", 1, missing},
		{"a character YAML keeps", "%YAML 1.1\n[@a]\n", 1, missing},
		{"an error further on", "%YAML 1.1\n# note\n\na: b: c\n", 3, missing},
		{"text like a marker", "%YAML 1.1\n---k: 1\n", 1, missing},
		{"after a comment, with other line breaks", "# note\r%YAML 1.1\u0085k: 1\r", 2, missing},
		{"after a document start", "---\n%YAML 1.1\nk: 1\n", 2, missing},
		{"a version that is not read", "%YAML 1.3\nk: 1\n", 1, version},
		{"a directive given twice", "%YAML 1.1\n%YAML 1.1\nk: 1\n", 1, version},
		{"a document start after it", "%YAML 1.1\n--- # note\na: b: c\n", 3, "colon_out_of_place"},
	} {
		d, syntax := parseWhole([]byte(c.text))
		if !syntax {
			t.Errorf("%s: no syntax error", c.name)
			continue
		}
		if p := d.Problems[0]; p.Line != c.line || p.Message != syntaxSentence[c.class] {
			t.Errorf("%s: line %d, %s; want line %d, %s", c.name, p.Line, p.Message, c.line, c.class)
		}
	}
}
