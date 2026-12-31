package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/SpecArch/specarch/internal/generate"
	"github.com/SpecArch/specarch/internal/validate"
)

// jsonFormat is the version of the objects --json prints.
const jsonFormat = "1.0.0"

// jsonOutput is the one object --json prints on standard output.
type jsonOutput struct {
	Format      string           `json:"specarchOutput"`
	Command     string           `json:"command"`
	ExitStatus  int              `json:"exitStatus"`
	Meaning     string           `json:"meaning,omitempty"`
	Remedy      string           `json:"remedy,omitempty"`
	Diagnostics []jsonDiagnostic `json:"diagnostics"`
	Lines       []string         `json:"lines"`
	Messages    []string         `json:"messages"`
	// Try is what specarch try evaluated, its evaluations as data.
	Try *validate.Tried `json:"try,omitempty"`
	// TryOperation is what specarch try evaluated of an operation's
	// mapping examples (ADR-207).
	TryOperation *validate.TriedOperation `json:"tryOperation,omitempty"`
	// Next is what specarch gaps --next ranked first, per specification
	// (ADR-209).
	Next []generate.Next `json:"next,omitempty"`
	// Log is what specarch log wrote, or what it still needs (ADR-220).
	Log *logResult `json:"log,omitempty"`
	// Compare is the comparison specarch compare wrote or printed
	// (ADR-232).
	Compare *comparison `json:"compare,omitempty"`
}

// jsonDiagnostic is a problem line, by its fields.
type jsonDiagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
	ID       string `json:"id"`
}

// jsonError is the one object --json prints on standard error, on exit 2.
type jsonError struct {
	Format     string   `json:"specarchError"`
	Command    string   `json:"command"`
	ExitStatus int      `json:"exitStatus"`
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	Detail     []string `json:"detail"`
	Remedy     string   `json:"remedy,omitempty"`
}

// problemLine is a problem line as validate.Diagnostic.String writes it.
var problemLine = regexp.MustCompile(`^(.+?):(\d+):(\d+): (error|warning|question|note): (.*?): ([a-z][a-z0-9_]*): (.*) \[([^\]]+)\]$`)

// takeJSON takes --json out of the arguments before any --, and says
// whether it was there. The value of an option that takes one is passed
// over, so decide --answer --json answers "--json". capabilities keeps
// --json too, wherever it was given: its --json is its listing.
func takeJSON(args []string) ([]string, bool) {
	if !slices.Contains(args, "--json") {
		return args, false
	}
	takesValue := valueOptions(args)
	found := false
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		if a == "--json" {
			found = true
			continue
		}
		rest = append(rest, a)
		if takesValue[strings.TrimLeft(a, "-")] && strings.HasPrefix(a, "-") && i+1 < len(args) {
			i++
			rest = append(rest, args[i])
		}
	}
	if !found {
		return args, false
	}
	if len(rest) > 0 && rest[0] == "capabilities" {
		rest = append([]string{"capabilities", "--json"}, rest[1:]...)
	}
	return rest, true
}

// valueOptions is the options that take a value, given as -name or
// --name with the value next, of the command the arguments run, as its
// definition says; none when it is not known.
func valueOptions(args []string) map[string]bool {
	var words []string
	for _, a := range args {
		if a == "--json" {
			continue
		}
		if a == "--" || strings.HasPrefix(a, "-") {
			break
		}
		words = append(words, a)
	}
	commands, err := ownCommands()
	if err != nil {
		return nil
	}
	name := commandName(words)
	for _, c := range commands {
		if c.Name != name {
			continue
		}
		out := map[string]bool{}
		for _, o := range c.Options {
			if !o.Boolean() {
				out[o.Name] = true
			}
		}
		return out
	}
	return nil
}

// commandName is the name of the command the arguments run, as the
// specification names it: help for -h, and a command of two words, such
// as idioms diff or decision why, by both words when the definitions
// hold that name.
func commandName(args []string) string {
	if len(args) == 0 {
		return ""
	}
	if args[0] == "-h" || args[0] == "--help" {
		return "help"
	}
	if len(args) > 1 {
		two := args[0] + " " + args[1]
		if commands, err := ownCommands(); err == nil {
			for _, c := range commands {
				if c.Name == two {
					return two
				}
			}
		}
	}
	return args[0]
}

// runJSON runs a command with its output caught and prints it as one
// object on standard output, and on exit 2 an error object on standard
// error. model's document and capabilities' listing, printed on exit 0,
// are already one JSON object each and are printed as they are.
func runJSON(args []string, stdout, stderr io.Writer) int {
	var out, errText bytes.Buffer
	var tried *validate.Tried
	var triedOperation *validate.TriedOperation
	var next []generate.Next
	var logged *logResult
	var compared *comparison
	var status int
	if commandName(args) == "mcp" {
		// mcp's standard output is its JSON-RPC answers; one object around
		// them would be no answer a client reads.
		status = 2
		fmt.Fprintf(&errText, "specarch mcp takes no --json: it writes JSON-RPC 2.0 on standard output itself; run specarch mcp alone\n\n%s", usage)
	} else if commandName(args) == "document" && slices.Contains(args, "--open") {
		// It ends only when a person stops it, so an agent's client would
		// wait for its answer for ever.
		status = 2
		fmt.Fprintf(&errText, "specarch document html --open serves a page until a person stops it, so it gives no JSON and is no tool of specarch mcp; run it in a terminal, or write the page with specarch document html --out <folder>\n\n%s", usage)
	} else if len(args) > 0 && args[0] == "try" {
		status = tryInto(args[1:], &out, &errText, &tried, &triedOperation)
	} else if len(args) > 0 && args[0] == "gaps" {
		status = gapsInto(args[1:], &out, &errText, &next)
	} else if len(args) > 0 && args[0] == "log" {
		status = logInto(args[1:], &out, &errText, &logged)
	} else if len(args) > 0 && args[0] == "compare" {
		status = compareInto(args[1:], &out, &errText, &compared)
	} else {
		status = dispatch(args, &out, &errText)
	}
	name := commandName(args)
	if (name == "model" || name == "capabilities") && status == 0 && json.Valid(out.Bytes()) {
		stdout.Write(out.Bytes())
		return status
	}
	meaning, remedy := exitMeaning(name, status)
	o := jsonOutput{Format: jsonFormat, Command: name, ExitStatus: status, Meaning: meaning, Remedy: remedy, Diagnostics: []jsonDiagnostic{}, Lines: []string{}, Messages: []string{}, Try: tried, TryOperation: triedOperation, Next: next, Log: logged, Compare: compared}
	for _, line := range lines(out.String()) {
		if m := problemLine.FindStringSubmatch(line); m != nil {
			l, _ := strconv.Atoi(m[2])
			c, _ := strconv.Atoi(m[3])
			o.Diagnostics = append(o.Diagnostics, jsonDiagnostic{File: m[1], Line: l, Column: c, Severity: m[4], Path: m[5], Rule: m[6], Message: m[7], ID: m[8]})
			continue
		}
		o.Lines = append(o.Lines, line)
	}
	messages := withoutUsage(lines(errText.String()))
	if status != 2 {
		o.Messages = append(o.Messages, messages...)
	}
	writeJSON(stdout, o)
	if status == 2 {
		e := jsonError{Format: jsonFormat, Command: name, ExitStatus: status, Code: errorCode(errText.String()), Detail: []string{}, Remedy: remedy}
		if len(messages) > 0 {
			e.Message = messages[0]
			e.Detail = append(e.Detail, messages[1:]...)
		}
		if e.Remedy == "" {
			e.Remedy = "Run specarch help for the commands and their arguments, correct the command line, and run it again."
		}
		writeJSON(stderr, e)
	}
	return status
}

// exitMeaning is what an exit status means for a command, and the remedy,
// from its definition.
func exitMeaning(name string, status int) (string, string) {
	commands, err := ownCommands()
	if err != nil {
		return "", ""
	}
	for _, c := range commands {
		if c.Name != name {
			continue
		}
		for _, e := range c.ExitCodes {
			if e.Status == status {
				return e.Meaning, e.Remedy
			}
		}
	}
	return "", ""
}

// errorCode is the stable code of a failure, from what the command
// printed: a usage error ends with the usage text.
func errorCode(text string) string {
	switch {
	case strings.Contains(text, "\nusage:\n") || strings.HasPrefix(text, "usage:\n") || strings.Contains(text, "has no topic") || strings.Contains(text, "takes no argument"):
		return "usage"
	case strings.Contains(text, "plug-in"):
		return "plugin"
	case strings.Contains(text, "cannot write"):
		return "write"
	case strings.Contains(text, "cannot read"):
		return "read"
	}
	return "failed"
}

// withoutUsage drops the usage text a usage error prints after its reason.
func withoutUsage(ls []string) []string {
	for i, l := range ls {
		if l == "usage:" {
			ls = ls[:i]
			break
		}
	}
	for len(ls) > 0 && ls[len(ls)-1] == "" {
		ls = ls[:len(ls)-1]
	}
	return ls
}

func lines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func writeJSON(w io.Writer, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		data = []byte(`{"specarchError":"` + jsonFormat + `","code":"failed","message":"cannot encode the output as JSON"}`)
	}
	w.Write(append(data, '\n'))
}
