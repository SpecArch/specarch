package validate

import (
	"reflect"
	"strings"
	"testing"
)

func TestSentences(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"two sentences", "The reader opens the file. It reads every line.", []string{"The reader opens the file.", "It reads every line."}},
		{"abbreviation ends no sentence", "Name a key, e.g. title, in the file. Then save it.", []string{"Name a key, e.g. title, in the file.", "Then save it."}},
		{"a version number ends no sentence", "Version 1.8.4 reads it. Done.", []string{"Version 1.8.4 reads it.", "Done."}},
		{"a full stop inside a bracket ends one", "It stops (see the guide.) Then it goes on.", []string{"It stops (see the guide.)", "Then it goes on."}},
		{"a code span is one word", "Run `specarch validate spec. examples` now. Next.", []string{"Run code now.", "Next."}},
		{"lines of one paragraph join", "The first line\ngoes on here.", []string{"The first line goes on here."}},
		{"a list item starts a sentence", "Steps:\n- open the file\n- read it\n1. close it", []string{"Steps:", "open the file", "read it", "close it"}},
		{"a heading is a sentence", "## Overview\nThe text.", []string{"Overview", "The text."}},
		{"fenced code and tables are left out", "Before.\n```\ncode. here.\n```\n| a | b |\n|---|---|\nAfter.", []string{"Before.", "After."}},
		{"a question and an exclamation end one", "Is it read? Yes! It is.", []string{"Is it read?", "Yes!", "It is."}},
		{"a full stop before a curly closing quote ends one", "The clerk says \u201cclose it.\u201d Then the clerk leaves.", []string{"The clerk says \u201cclose it.\u201d", "Then the clerk leaves."}},
		{"a full stop inside a quote ends none", `The note says "the loan is closed. It is read by the clerk." Then it ends.`, []string{`The note says "the loan is closed. It is read by the clerk."`, "Then it ends."}},
		{"a full stop inside a curly quote ends none", "It says \u201cstop. go.\u201d Next.", []string{"It says \u201cstop. go.\u201d", "Next."}},
	}
	for _, c := range cases {
		if got := Sentences(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: Sentences(%q) = %q, want %q", c.name, c.text, got, c.want)
		}
	}
}

func TestWritingFindings(t *testing.T) {
	long := strings.Repeat("word ", 25) + "end."
	cases := []struct {
		name string
		text string
		kind string
		want []string
	}{
		{"short active text", "The validator reads the file.", "description", nil},
		{"26 words in a description", long, "description", []string{"sentence 1 has 26 words, more than 25 for a description"}},
		{"21 words in an instruction", strings.Repeat("word ", 20) + "end.", "instruction", []string{"sentence 1 has 21 words, more than 20 for an instruction"}},
		{"20 words in an instruction", strings.Repeat("word ", 19) + "end.", "instruction", nil},
		{"a dash alone is no word", strings.Repeat("word ", 24) + "- end.", "description", nil},
		{"passive with by", "The file is read by the validator.", "description", []string{`sentence 1 is in the passive voice ("is read by"); put who acts first`}},
		{"passive with an adverb", "It Was Quickly Checked By the owner.", "description", []string{`sentence 1 is in the passive voice ("was quickly checked by"); put who acts first`}},
		{"passive without by is left alone", "The record is kept.", "description", nil},
		{"by after a noun is no passive", "The list is sorted, by name.", "description", nil},
		{"an idiom", "We build it on the fly. Then In A Nutshell it ends.", "description", []string{
			`sentence 1 has the idiom "on the fly"; say it in plain words`,
			`sentence 2 has the idiom "in a nutshell"; say it in plain words`}},
		{"an idiom inside a word is none", "The onthe fly reader.", "description", nil},
		{"a quoted passive is a mention", `Do not write "is read by" in a rule.`, "description", nil},
		{"a quoted idiom is a mention", "The list holds \u201con the fly\u201d and others.", "description", nil},
		{"a quote that holds a full stop is a mention", `The note says "the loan is closed. It is read by the clerk." Then it ends.`, "description", nil},
		{"the words of a quote still count", `"` + strings.Repeat("word ", 25) + `end."`, "description", []string{"sentence 1 has 26 words, more than 25 for a description"}},
		{"every finding of a text, in order", long + " It is written by hand.", "description", []string{
			"sentence 1 has 26 words, more than 25 for a description",
			`sentence 2 is in the passive voice ("is written by"); put who acts first`}},
	}
	for _, c := range cases {
		if got := WritingFindings(c.text, c.kind); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: WritingFindings(%q) = %q, want %q", c.name, c.text, got, c.want)
		}
	}
}

func TestStandardOf(t *testing.T) {
	both := []string{WritingStandardSTE, WritingStandardBITS}
	cases := []struct {
		name      string
		standards []string
		text      string
		want      string
	}{
		{"one standard reads every text", []string{WritingStandardBITS}, "The validator reads the file.", WritingStandardBITS},
		{"an English text", both, "The validator reads the file and writes the report.", WritingStandardSTE},
		{"an Indonesian text", both, "Validator membaca file yang dikirim dari server.", WritingStandardBITS},
		{"a tie goes to the first named", both, "Deploy.", WritingStandardSTE},
		{"a tie goes to the first named, bits first", []string{WritingStandardBITS, WritingStandardSTE}, "Deploy.", WritingStandardBITS},
	}
	for _, c := range cases {
		if got := standardOf(c.standards, c.text); got != c.want {
			t.Errorf("%s: standardOf(%q, %q) = %q, want %q", c.name, c.standards, c.text, got, c.want)
		}
	}
}

// The sentences of a text are the same with CR LF line ends as with a line
// feed only. A quoted value can hold them, written with escapes.
func TestSentencesOfCRLF(t *testing.T) {
	text := "# Head\n\nOne here. Two here.\n\n- Three\n- Four\n\n```\ncode\n```\n\nFive"
	want := Sentences(text)
	if len(want) != 6 {
		t.Fatalf("Sentences(%q) = %q, want 6 sentences", text, want)
	}
	if got := Sentences(strings.ReplaceAll(text, "\n", "\r\n")); !reflect.DeepEqual(got, want) {
		t.Errorf("with CR LF line ends: %q, want %q", got, want)
	}
}
