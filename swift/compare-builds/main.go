// Command compare-builds runs the Go build and the Swift build of specarch
// on the same inputs and prints every difference between the two runs.
//
//	go run ./swift/compare-builds <go specarch> <swift specarch>
//
// Run it from the repository root. It has three parts:
//
//  1. Every case of spec/tests whose command the Swift build has: both
//     builds run in a copy of the case's folder each, and the exit status,
//     the standard output, the standard error and the files after the run
//     are compared.
//  2. Every case of a command the Swift build does not have: the Swift
//     build must refuse it with exit status 2 and name the Go build.
//  3. Every specification and estate under spec/ and examples/, each alone
//     and all together: validate and model of both builds are compared.
//
// It exits 1 when a run differs, 2 when it cannot do its work.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// offered are the commands of the Swift build (Command.swift, run).
var offered = map[string]bool{"validate": true, "model": true, "try": true, "upgrade": true, "version": true, "help": true, "-h": true, "--help": true}

type conformanceCase struct {
	Arguments     []string `yaml:"arguments"`
	ExitStatus    int      `yaml:"exitStatus"`
	StandardInput *string  `yaml:"standardInput"`
	Plugins       []string `yaml:"plugins"`
	Repository    any      `yaml:"repository"`
	Repositories  []any    `yaml:"repositories"`
}

type result struct {
	status int
	stdout string
	stderr string
	files  map[string][]byte
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "compare-builds: "+format+"\n", args...)
	os.Exit(2)
}

// readTree reads every file under dir, by its slash path, without the
// top-level names given.
func readTree(dir string, skip ...string) map[string][]byte {
	out := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		top := strings.SplitN(rel, "/", 2)[0]
		for _, s := range skip {
			if top == s {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		if d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = data
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		fail("cannot read %s: %v", dir, err)
	}
	return out
}

// runIn runs the binary with the arguments in the folder, with a PATH that
// holds nothing, as the conformance suite does.
func runIn(binary, dir string, args []string) result {
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(dir, "no-plugins"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	status := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		status = exit.ExitCode()
	} else if err != nil {
		fail("cannot run %s %s: %v", binary, strings.Join(args, " "), err)
	}
	return result{status: status, stdout: stdout.String(), stderr: stderr.String()}
}

// runCase runs the binary on a copy of the case's inputs.
func runCase(binary string, inputs map[string][]byte, args []string) result {
	work, err := os.MkdirTemp("", "compare-builds-")
	if err != nil {
		fail("cannot make a temporary folder: %v", err)
	}
	defer os.RemoveAll(work)
	// The path without symbolic links, so that a path a build prints is the
	// same text whichever way the build asks for its working folder.
	if real, err := filepath.EvalSymlinks(work); err == nil {
		work = real
	}
	for name, content := range inputs {
		p := filepath.Join(work, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			fail("cannot make %s: %v", filepath.Dir(p), err)
		}
		if err := os.WriteFile(p, content, 0o644); err != nil {
			fail("cannot write %s: %v", p, err)
		}
	}
	r := runIn(binary, work, args)
	r.files = readTree(work)
	// A path under the temporary folder differs by run, not by build.
	r.stdout = strings.ReplaceAll(r.stdout, work, "<work>")
	r.stderr = strings.ReplaceAll(r.stderr, work, "<work>")
	return r
}

// differences names what differs between the two runs.
func differences(g, s result) []string {
	var out []string
	if g.status != s.status {
		out = append(out, fmt.Sprintf("exit status: go %d, swift %d", g.status, s.status))
	}
	if g.stdout != s.stdout {
		out = append(out, "standard output:\n"+firstDifference(g.stdout, s.stdout))
	}
	if g.stderr != s.stderr {
		out = append(out, "standard error:\n"+firstDifference(g.stderr, s.stderr))
	}
	names := map[string]bool{}
	for n := range g.files {
		names[n] = true
	}
	for n := range s.files {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	for _, n := range sorted {
		gf, gok := g.files[n]
		sf, sok := s.files[n]
		switch {
		case !gok:
			out = append(out, "file "+n+": only after the swift run")
		case !sok:
			out = append(out, "file "+n+": only after the go run")
		case !bytes.Equal(gf, sf):
			out = append(out, "file "+n+":\n"+firstDifference(string(gf), string(sf)))
		}
	}
	return out
}

// firstDifference prints the first line that differs, from each build.
func firstDifference(g, s string) string {
	gl, sl := strings.Split(g, "\n"), strings.Split(s, "\n")
	for i := 0; i < len(gl) || i < len(sl); i++ {
		var a, b string
		if i < len(gl) {
			a = gl[i]
		}
		if i < len(sl) {
			b = sl[i]
		}
		if a != b {
			return fmt.Sprintf("    line %d of %d (go) and %d (swift)\n    go:    %s\n    swift: %s", i+1, len(gl), len(sl), a, b)
		}
	}
	return "    (same lines)"
}

func main() {
	if len(os.Args) != 3 {
		fail("usage: go run ./swift/compare-builds <go specarch> <swift specarch>")
	}
	goBin, err := filepath.Abs(os.Args[1])
	if err != nil {
		fail("%v", err)
	}
	swiftBin, err := filepath.Abs(os.Args[2])
	if err != nil {
		fail("%v", err)
	}
	for _, b := range []string{goBin, swiftBin} {
		if _, err := os.Stat(b); err != nil {
			fail("cannot read the build %s: %v", b, err)
		}
	}
	const tests = "spec/tests"
	entries, err := os.ReadDir(tests)
	if err != nil {
		fail("cannot read %s: %v; run it from the repository root", tests, err)
	}
	differing := 0
	same := map[string]int{}       // by command: cases with the same run
	different := map[string]int{}  // by command: cases with a different run
	refused := map[string]int{}    // by command: cases the Swift build refuses as the Go build's
	notRefused := map[string]int{} // by command: cases the Swift build does not refuse so
	noCase := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		src := filepath.Join(tests, e.Name())
		raw, err := os.ReadFile(filepath.Join(src, "case.yaml"))
		if errors.Is(err, fs.ErrNotExist) {
			noCase++
			continue
		}
		if err != nil {
			fail("cannot read %s: %v", filepath.Join(src, "case.yaml"), err)
		}
		var c conformanceCase
		if err := yaml.Unmarshal(raw, &c); err != nil {
			fail("cannot read %s: %v", filepath.Join(src, "case.yaml"), err)
		}
		command := ""
		if len(c.Arguments) > 0 {
			command = c.Arguments[0]
		}
		if !offered[command] {
			// The Swift build needs no input to refuse a command.
			s := runIn(swiftBin, os.TempDir(), c.Arguments)
			want := fmt.Sprintf("specarch %s: this build has no %s verb; the Go build of specarch has it\n", command, command)
			if s.status == 2 && s.stdout == "" && s.stderr == want {
				refused[command]++
			} else {
				notRefused[command]++
				differing++
				fmt.Printf("DIFFERENT %s (%s): the Swift build does not refuse it as a command of the Go build: exit status %d, standard error %q\n", e.Name(), command, s.status, firstLine(s.stderr))
			}
			continue
		}
		if c.StandardInput != nil || len(c.Plugins) > 0 || c.Repository != nil || len(c.Repositories) > 0 {
			fail("%s is a case of %s with a standard input, a plug-in or a repository, which this tool does not set up", e.Name(), command)
		}
		inputs := readTree(src, "case.yaml", "test.yaml", "expected")
		g := runCase(goBin, inputs, c.Arguments)
		s := runCase(swiftBin, inputs, c.Arguments)
		if g.status != c.ExitStatus {
			fail("%s: the Go build exits %d and the case says %d; the build is not the one of this tree", e.Name(), g.status, c.ExitStatus)
		}
		if d := differences(g, s); len(d) > 0 {
			different[command]++
			differing++
			fmt.Printf("DIFFERENT %s (%s)\n  %s\n", e.Name(), strings.Join(c.Arguments, " "), strings.Join(d, "\n  "))
		} else {
			same[command]++
		}
	}

	// Part 3: every specification and estate, alone and together.
	var roots []string
	for _, top := range []string{"spec", "examples"} {
		err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && filepath.ToSlash(p) == tests {
				return filepath.SkipDir // the cases' own inputs, run in part 1
			}
			if !d.IsDir() && (d.Name() == "specarch.yaml" || d.Name() == "specarch-estate.yaml") {
				if d.Name() == "specarch.yaml" {
					roots = append(roots, filepath.Dir(p))
				} else {
					roots = append(roots, p)
				}
			}
			return nil
		})
		if err != nil {
			fail("cannot search %s: %v", top, err)
		}
	}
	sort.Strings(roots)
	here, err := os.Getwd()
	if err != nil {
		fail("%v", err)
	}
	runs := [][]string{{"spec", "examples"}}
	for _, r := range roots {
		runs = append(runs, []string{r})
	}
	specSame, specDifferent := 0, 0
	for _, paths := range runs {
		for _, command := range []string{"validate", "model"} {
			args := append([]string{command}, paths...)
			g := runIn(goBin, here, args)
			s := runIn(swiftBin, here, args)
			if d := differences(g, s); len(d) > 0 {
				specDifferent++
				differing++
				fmt.Printf("DIFFERENT %s\n  %s\n", strings.Join(args, " "), strings.Join(d, "\n  "))
			} else {
				specSame++
			}
		}
	}

	fmt.Println()
	fmt.Println("cases of a command both builds have: exit status, standard output, standard error and files compared")
	for _, command := range keys(same, different) {
		fmt.Printf("  %-10s %4d the same, %d different\n", command, same[command], different[command])
	}
	fmt.Println("cases of a command only the Go build has: the Swift build exits 2 and names the Go build")
	for _, command := range keys(refused, notRefused) {
		fmt.Printf("  %-12s %4d refused so, %d not\n", command, refused[command], notRefused[command])
	}
	fmt.Printf("folders of %s with no case.yaml (a design test of no command): %d\n", tests, noCase)
	fmt.Printf("specifications and estates under spec/ and examples/: %d, each alone and \"spec examples\" together, validate and model: %d runs the same, %d different\n", len(roots), specSame, specDifferent)
	if differing > 0 {
		fmt.Printf("compare-builds: %d runs differ\n", differing)
		os.Exit(1)
	}
	fmt.Println("compare-builds: no run differs")
}

func firstLine(s string) string {
	return strings.SplitN(s, "\n", 2)[0]
}

func keys(maps ...map[string]int) []string {
	seen := map[string]bool{}
	for _, m := range maps {
		for k := range m {
			seen[k] = true
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
