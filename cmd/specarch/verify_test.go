package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/SpecArch/specarch/internal/approval"
	"github.com/SpecArch/specarch/internal/generate"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/verified"
)

// place is the line and the column of a problem line, which a new line
// above it moves.
var place = regexp.MustCompile(`(?m)^([^:\n]+):\d+:\d+: `)

// riskMarks are the lines and the mark that a document shows for the tick of
// a risk.
var riskMarks = regexp.MustCompile(`(?m)^(The mark ! stands at a risk|\*\*!\*\* |Read, with the promise to do what it plans, by ).*\n\n?`)

func withoutRiskMarks(text string) string {
	return strings.ReplaceAll(riskMarks.ReplaceAllString(text, ""), "| ! RISK-", "| RISK-")
}

// TestVerifyExamples verifies every element of every example and takes the
// ticks out again. With the ticks an approval holds, validate prints no new
// problem, each document but those on the refinement and those that show the
// risks stays current, and the html page moves only the lines of its problems; a
// changed text voids the approval and the tick; and without the ticks every
// file is byte for byte what it was (SA-157).
func TestVerifyExamples(t *testing.T) {
	noPlugins(t)
	dir := t.TempDir()
	copyExamples(t, filepath.Join(dir, "examples"))
	t.Chdir(dir)
	command := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		status := run(args, &stdout, &stderr)
		return status, stdout.String(), stderr.String()
	}
	problems := func() string {
		_, out, _ := command("validate", "examples")
		return place.ReplaceAllString(out, "$1: ")
	}
	// A module of the estate names no stakeholder, so a tick there warns.
	reader := func(s *spec.Spec) string {
		for _, p := range source.Pairs(source.Child(s.Root, "stakeholders")) {
			return p.Key.Value
		}
		return "reader"
	}
	unknownReader := regexp.MustCompile(`(?m)^.*: verified_by: reader, .*\n`)
	// The documents that --check finds current, by target.
	documents := func() map[string]string {
		out := map[string]string{}
		for _, target := range generate.DocumentTargets {
			if generate.BuiltDocuments[target] && !generate.RefinementDocuments[target] && target != "html" {
				status, stdout, stderr := command("document", target, "--check", "examples")
				out[target] = strings.Join([]string{string(rune('0' + status)), stdout, stderr}, "\n")
			}
		}
		return out
	}
	roots, _, _, err := spec.Find("examples")
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, "examples")
	wasProblems, wasDocuments := problems(), documents()

	total, unnamed := 0, 0
	for _, root := range roots {
		s := spec.Load(root)
		want := len(verified.Elements(s.Root))
		role := reader(s)
		if role == "reader" {
			unnamed += want
		}
		digest, err := approval.Digest(s.Dir)
		if err != nil {
			t.Fatal(err)
		}
		status, _, stderr := command("verify", "--by", role, "--name", "Alex Example", "--at", "2026-12-25T23:50:00+07:00", root)
		if status != 0 {
			t.Fatalf("verify %s exits %d\n%s", root, status, stderr)
		}
		s = spec.Load(root)
		for _, e := range verified.Elements(s.Root) {
			if state, ticks := verified.StateOf(e.Node); state != verified.Verified || len(ticks) != 1 || ticks[0].By != role {
				t.Errorf("%s: %s is not verified: %v %v", root, e.Pointer(), state, ticks)
			}
		}
		total += want
		if got, err := approval.Digest(s.Dir); err != nil || got != digest {
			t.Errorf("%s: the ticks change the digest of an approval (%v)", root, err)
		}
	}
	if total < 500 {
		t.Errorf("%d elements in %d specifications; the test reads too few", total, len(roots))
	}
	ticked := snapshot(t, "examples")
	now := problems()
	if got := len(unknownReader.FindAllString(now, -1)); got != unnamed {
		t.Errorf("validate warns verified_by at %d ticks, not at the %d of a role no specification names", got, unnamed)
	}
	if now = unknownReader.ReplaceAllString(now, ""); now != wasProblems {
		t.Errorf("validate prints other problems with the ticks:\n%s\nwithout them:\n%s", now, wasProblems)
	}
	// The documents that show the risks lose the mark ! at each risk, and
	// show nothing else (ADR-263). They are written again, compared and put
	// back, so that the check below finds every other document current.
	for _, target := range []string{"requirements", "techspec", "risks"} {
		if status, _, stderr := command("document", target, "examples"); status != 0 {
			t.Errorf("document %s exits %d\n%s", target, status, stderr)
		}
	}
	marked := 0
	for p, text := range snapshot(t, "examples") {
		if text == ticked[p] {
			continue
		}
		if filepath.Ext(p) == ".md" {
			marked++
			if strings.Contains(text, "| ! RISK-") || strings.Contains(text, "**!**") {
				t.Errorf("%s shows ! at a risk with a tick", p)
			}
			if withoutRiskMarks(text) != withoutRiskMarks(ticked[p]) {
				t.Errorf("%s shows more than the ticks of its risks", p)
			}
		} else if filepath.Ext(p) != ".pdf" {
			t.Errorf("the ticks change %s", p)
		}
		if _, ok := ticked[p]; !ok {
			t.Errorf("a document is new: %s", p)
		}
	}
	if marked != 3 {
		t.Errorf("%d documents show the ticks of the risks, not the 3 of library-lending", marked)
	}
	for target, now := range documents() {
		if now != wasDocuments[target] {
			t.Errorf("document %s --check with the ticks:\n%s\nwithout them:\n%s", target, now, wasDocuments[target])
		}
	}
	for p, text := range ticked {
		if ext := filepath.Ext(p); ext == ".md" || ext == ".pdf" {
			if err := os.WriteFile(filepath.Join("examples", p), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The page gives the line of each problem and of each part in Others,
	// which a tick above it moves; nothing else on it changes.
	if status, _, stderr := command("document", "html", "examples"); status != 0 {
		t.Errorf("document html exits %d\n%s", status, stderr)
	}
	lines := regexp.MustCompile(`\.yaml:\d+(:\d+: |<)`)
	pages := 0
	for p, page := range snapshot(t, "examples") {
		if filepath.Base(p) != "index.html" {
			continue
		}
		pages++
		if lines.ReplaceAllString(page, ".yaml: ") != lines.ReplaceAllString(before[p], ".yaml: ") {
			t.Errorf("%s shows more than other lines of its problems and of its parts in Others", p)
		}
		if err := os.WriteFile(filepath.Join("examples", p), []byte(before[p]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if pages == 0 {
		t.Error("no example has a page")
	}
	for _, root := range roots {
		if status, _, stderr := command("verify", "--by", reader(spec.Load(root)), "--name", "Alex Example", root); status != 0 || !strings.Contains(stderr, ": 0 elements verified, ") {
			t.Errorf("verify %s a second time: exit %d\n%s", root, status, stderr)
		}
	}
	if d := changedFiles(ticked, snapshot(t, "examples")); len(d) > 0 {
		t.Errorf("a second verify changed %v", d)
	}
	if status, _, stderr := command("verify", "--undo", "examples"); status != 0 {
		t.Fatalf("verify --undo exits %d\n%s", status, stderr)
	}
	if d := changedFiles(before, snapshot(t, "examples")); len(d) > 0 {
		t.Errorf("verify and --undo changed %v", d)
	}
	t.Logf("%d elements in %d specifications", total, len(roots))
}

// TestVerifyChangedText changes one word of a verified element: the
// approval no longer holds and the tick is out of date. A property with the
// name verified is content, so it counts too.
func TestVerifyChangedText(t *testing.T) {
	dir := copyFolder(t, "../../examples/release-watcher")
	root := filepath.Join(dir, "spec")
	s := spec.Load(root)
	var stdout, stderr bytes.Buffer
	role := source.Pairs(source.Child(s.Root, "stakeholders"))[0].Key.Value
	if status := run([]string{"verify", "--by", role, "--name", "Alex Example", root}, &stdout, &stderr); status != 0 {
		t.Fatalf("exit %d\n%s", status, stderr.String())
	}
	digest, err := approval.Digest(root)
	if err != nil {
		t.Fatal(err)
	}
	requirement := source.Pairs(source.Child(s.Root, "requirements"))[0].Key
	file := s.Files[requirement]
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]string{
		"a word":                 "    statement: Also, ",
		"an extension's own key": "    x-note: { verified: true }\n    statement: ",
	} {
		at := bytes.Index(data, []byte("  "+requirement.Value+":"))
		text := string(data[:at]) + strings.Replace(string(data[at:]), "    statement: ", edit, 1)
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := approval.Digest(root); err != nil || got == digest {
			t.Errorf("%s: the approval's digest stays the same (%v)", name, err)
		}
		stdout.Reset()
		run([]string{"validate", root}, &stdout, &stderr)
		var lines []string
		for _, l := range strings.Split(stdout.String(), "\n") {
			if strings.Contains(l, ": verified_changed: ") {
				lines = append(lines, l)
			}
		}
		if len(lines) != 1 || !strings.Contains(lines[0], "/requirements/"+requirement.Value+"/verified/text") {
			t.Errorf("%s: validate reports %q", name, lines)
		}
	}
}
