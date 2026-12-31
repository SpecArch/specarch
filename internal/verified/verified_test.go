package verified

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

func ticks(t *testing.T, by ...string) []Tick {
	t.Helper()
	var out []Tick
	for _, b := range by {
		out = append(out, Tick{By: b, Name: `Ayu "É" Example: #1`, At: "2026-12-25T23:50:00+07:00", Text: "4c6b29bc4db8"})
	}
	return out
}

// TestExamplesRoundTrip writes a tick into every element of every file of
// every example and takes it out: each file is then what it was, and with
// the ticks it is, to an approval, what it was.
func TestExamplesRoundTrip(t *testing.T) {
	roots, _, _, err := spec.Find("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, root := range roots {
		merged := map[string]bool{}
		for _, e := range Elements(spec.Load(root).Root) {
			merged[e.Pointer()] = true
		}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yaml") {
				return err
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			one, two, none := map[string][]Tick{}, map[string][]Tick{}, map[string][]Tick{}
			for _, e := range inFile(rel, source.Parse(data).Root) {
				if !merged[e.Pointer()] {
					t.Errorf("%s holds %s, which the specification does not", p, e.Pointer())
				}
				delete(merged, e.Pointer())
				one[e.Pointer()], two[e.Pointer()], none[e.Pointer()] = ticks(t, "a"), ticks(t, "a", "b"), nil
				total++
			}
			if len(one) == 0 {
				return nil
			}
			at := data
			step := func(set map[string][]Tick) []byte {
				out, refused := Write(rel, at, set)
				if len(refused) > 0 {
					t.Errorf("%s: refused %v", p, refused)
				}
				if !bytes.Equal(Strip(rel, out), data) {
					t.Errorf("%s: without its ticks it is not what it was", p)
				}
				at = out
				return out
			}
			first := step(one)
			if got := bytes.Count(first, []byte("\n")) - bytes.Count(data, []byte("\n")); got > len(one) {
				t.Errorf("%s: %d new lines for %d elements", p, got, len(one))
			}
			step(two)
			if !bytes.Equal(step(one), first) {
				t.Errorf("%s: the second role's tick taken out does not leave the first's", p)
			}
			if !bytes.Equal(step(none), data) {
				t.Errorf("%s: not byte for byte what it was", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		for p := range merged {
			t.Errorf("%s: no file holds %s", root, p)
		}
	}
	if total < 500 {
		t.Errorf("%d elements in %d examples; the test reads too few", total, len(roots))
	}
	t.Logf("%d elements in %d specifications", total, len(roots))
}

// TestWriteForms holds each way an element can be written.
func TestWriteForms(t *testing.T) {
	tick := `verified: { by: a, name: "Ayu \"É\" Example: #1", at: "2026-12-25T23:50:00+07:00", text: "4c6b29bc4db8" }`
	for name, c := range map[string]struct{ rel, before, after, refused string }{
		"block":               {"design/d.yaml", "enums:\n  # why\n  A:\n    # first\n    type: string\n", "enums:\n  # why\n  A:\n    # first\n    " + tick + "\n    type: string\n", ""},
		"flow":                {"design/d.yaml", "enums:\n  A: { type: string }\n", "enums:\n  A: { " + tick + ", type: string }\n", ""},
		"empty":               {"design/d.yaml", "enums:\n  A: {}\n", "enums:\n  A: {" + tick + "}\n", ""},
		"flow over lines":     {"design/d.yaml", "enums:\n  A: {\n    type: string, # x\n    enum: [a] }\n", "enums:\n  A: {\n    " + tick + ", type: string, # x\n    enum: [a] }\n", ""},
		"carriage returns":    {"design/d.yaml", "enums:\r\n  A:\r\n    type: string\r\n", "enums:\r\n  A:\r\n    " + tick + "\r\n    type: string\r\n", ""},
		"no last line ending": {"design/d.yaml", "enums:\n  A:\n    type: string", "enums:\n  A:\n    " + tick + "\n    type: string", ""},
		"a problem mark":      {"design/d.yaml", "enums:\n  # specarch-problem: x\n  A:\n    # specarch-problem: y\n    type: string\n", "enums:\n  # specarch-problem: x\n  A:\n    # specarch-problem: y\n    " + tick + "\n    type: string\n", ""},
		"alias":               {"design/d.yaml", "enums:\n  B: &b\n    type: string\n  A: *b\n", "", "alias"},
		"anchor":              {"design/d.yaml", "enums:\n  A: &b\n    type: string\n  B: *b\n", "", "anchor"},
		"shared section":      {"design/d.yaml", "x-all: &b\n  A:\n    type: string\nenums: *b\n", "", "anchor"},
		"extension":           {"design/d.yaml", "enums:\n  A:\n    x-verified: 1\n    type: string\n", "", "specarch upgrade"},
		"unreadable":          {"design/d.yaml", "enums:\n  A:\n    type: string\n  B: [\n", "", "cannot read the file whole"},
		"another stage":       {"operation/d.yaml", "enums:\n  A:\n    type: string\n", "", "does not hold it"},
	} {
		t.Run(name, func(t *testing.T) {
			out, refused := Write(c.rel, []byte(c.before), map[string][]Tick{"/enums/A": ticks(t, "a")})
			if c.refused != "" {
				if !strings.Contains(refused["/enums/A"], c.refused) || string(out) != c.before {
					t.Fatalf("refused %q, text %q", refused, out)
				}
				return
			}
			if len(refused) > 0 || string(out) != c.after {
				t.Fatalf("refused %v\n got %q\nwant %q", refused, out, c.after)
			}
			if got := string(Strip(c.rel, out)); got != c.before {
				t.Fatalf("Strip gives %q, not %q", got, c.before)
			}
		})
	}
}

// TestStrip holds what an approval leaves out, and what it does not.
func TestStrip(t *testing.T) {
	for name, c := range map[string]struct{ rel, text, want string }{
		"by hand, over lines, last":   {"design/d.yaml", "enums:\n  A:\n    type: string\n    verified:\n      - by: a\n\n        text: x\n    # of B\n  B: {}\n", "enums:\n  A:\n    type: string\n    # of B\n  B: {}\n"},
		"list at the key's own depth": {"design/d.yaml", "enums:\n  A:\n    verified:\n    - by: a\n    type: string\n", "enums:\n  A:\n    type: string\n"},
		"flow, last, both keys":       {"design/d.yaml", "enums:\n  A: { type: string, verified: { name: \"a, }\" }, x-verified: 1 }\n", "enums:\n  A: { type: string }\n"},
		"flow, between":               {"design/d.yaml", "enums:\n  A: { type: string, x-verified: [1, 2], enum: [a] }\n", "enums:\n  A: { type: string, enum: [a] }\n"},
		"flow, alone":                 {"design/d.yaml", "enums:\n  A: { verified: { by: a } }\n", "enums:\n  A: {  }\n"},
		"flow, more than one byte":    {"design/d.yaml", "enums:\n  A: { title: \"é𝄞\", verified: { name: \"É\" }, type: string }\n", "enums:\n  A: { title: \"é𝄞\", type: string }\n"},
		"a test":                      {"tests/one/test.yaml", "level: unit\nverified: { by: a }\n", "level: unit\n"},
		"a property of that name":     {"design/d.yaml", "entities:\n  A:\n    properties:\n      verified: { type: boolean }\n", ""},
		"a section of that name":      {"design/d.yaml", "enums:\n  verified:\n    type: string\n", ""},
		"a path item":                 {"design/d.yaml", "paths:\n  /a:\n    x-verified: 1\n    get: {}\n", ""},
		"a case's own files":          {"tests/one/input/specarch.yaml", "info:\n  verified: 1\n", ""},
		"an implementation file":      {"implementation/go/a.go.specarch-implementation.yaml", "decisions:\n  A:\n    verified: 1\n", ""},
		"carriage returns":            {"design/d.yaml", "enums:\r\n  A:\r\n    verified:\r\n      by: a\r\n    type: string\r\n", "enums:\r\n  A:\r\n    type: string\r\n"},
		"an unquoted time":            {"design/d.yaml", "enums:\n  A:\n    verified: { at: 2026-12-25T23:50:00+07:00 }\n    type: string\n", "enums:\n  A:\n    type: string\n"},
		"the key twice":               {"design/d.yaml", "enums:\n  A:\n    verified: 1\n    type: string\n    verified: 2\n", "enums:\n  A:\n    type: string\n"},
		"an alias":                    {"design/d.yaml", "enums:\n  A: &a\n    verified: 1\n    type: string\n  B: *a\n", "enums:\n  A: &a\n    type: string\n  B: *a\n"},
		"unreadable":                  {"design/d.yaml", "enums:\n  A:\n    verified: 1\n    type: string\n  B: [\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			want := c.want
			if want == "" {
				want = c.text
			}
			if got := string(Strip(c.rel, []byte(c.text))); got != want {
				t.Fatalf("got  %q\nwant %q", got, want)
			}
		})
	}
}

// TestInstant holds the time of a tick to what the schema accepts, so that
// a tick the schema takes is one here.
func TestInstant(t *testing.T) {
	for s, want := range map[string]bool{
		"2026-12-25T23:50:00+07:00":  true,
		"2026-12-25t23:50:00.125z":   true,
		"2028-02-29T00:00:00-23:59":  true,
		"2026-12-31T23:59:60Z":       true,
		"2027-01-01T06:59:60+07:00":  true,
		"2026-12-31T18:59:60-05:00":  true,
		"2026-12-31T23:59:60+07:00":  false,
		"2026-02-29T00:00:00Z":       false,
		"2026-12-25T9:50:00Z":        false,
		"2026-12-25T23:50:00,5Z":     false,
		"2026-12-25T23:50:00":        false,
		"2026-12-25 23:50:00Z":       false,
		"2026-12-25T24:00:00Z":       false,
		"2026-12-25T23:50:00+24:00":  false,
		"2026-12-25T23:50:00Z\n":     false,
		"2026-12-25T23:50:00+07:00 ": false,
	} {
		if got := IsInstant(s); got != want {
			t.Errorf("%q: %v, not %v", s, got, want)
		}
	}
}

// TestOldOnes holds what upgrade renames and what it leaves: a second
// x-verified of one element is not renamed over the first.
func TestOldOnes(t *testing.T) {
	good := `{ by: a, name: A, at: "2026-12-25T23:50:00Z", text: "4c6b29bc4db8" }`
	text := "enums:\n  A:\n    x-verified: " + good + "\n    x-verified: " + good + "\n  B: { x-verified: [] }\n  C: { x-verified: " + good + ", verified: " + good + " }\n  D: { x-verified: [" + good + "] }\n"
	var got []string
	for _, o := range OldOnes("design/d.yaml", source.Parse([]byte(text)).Root) {
		got = append(got, o.Pointer+" "+strconv.FormatBool(o.Why == ""))
	}
	want := []string{"/enums/A/x-verified true", "/enums/B/x-verified false", "/enums/C/x-verified false", "/enums/D/x-verified true"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// TestDigest holds the digest to its definition: the canonical JSON of the
// element without its ticks, so its layout does not count.
func TestDigest(t *testing.T) {
	want := "2cfb385b41e2"
	for _, text := range []string{
		"b: 0x10\na: \"é\"\n",
		"# note\na: é\nverified: { by: a }\nx-verified: 1\nb: 16.0\n",
	} {
		got, err := Digest(source.Parse([]byte(text)).Root)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%q: %s, not %s", text, got, want)
		}
	}
}

// TestWithout holds the document without ticks to the one never verified.
func TestWithout(t *testing.T) {
	with := source.Parse([]byte("info: { verified: { by: a }, title: T }\npaths:\n  /a:\n    x-verified: 1\n    get: { x-verified: 1, summary: S }\nentities:\n  verified: { type: object, verified: [], properties: { verified: { type: boolean } } }\n")).Root
	want := source.Parse([]byte("info: { title: T }\npaths:\n  /a:\n    x-verified: 1\n    get: { summary: S }\nentities:\n  verified: { type: object, properties: { verified: { type: boolean } } }\n")).Root
	before := source.ValueOf(with)
	if got := source.ValueOf(Without(with)); !reflect.DeepEqual(got, source.ValueOf(want)) {
		t.Errorf("got %v", got)
	}
	if !reflect.DeepEqual(source.ValueOf(with), before) {
		t.Error("the document itself changed")
	}
	if Without(want) != want {
		t.Error("a document with no tick is not given as it is")
	}
}
