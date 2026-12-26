package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/SpecArch/specarch/internal/disk"
	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
	"github.com/SpecArch/specarch/internal/verified"
)

// verifyOptions are what verify was asked for.
type verifyOptions struct {
	by, name, at string
	elements     []string // pointers, without the #
	undo         bool
}

// runVerify writes into each element, or each that --element names, who
// verified it and when, and with --undo takes that away (ADR-262). Nothing
// else in a file changes.
func runVerify(args []string, stdout, stderr io.Writer) int {
	var o verifyOptions
	w := disk.Real
	var paths []string
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "specarch verify: "+format+"\n\n%s", append(a, usage)...)
		return 2
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			paths = append(paths, args[i+1:]...)
			break
		}
		if a == "--undo" {
			o.undo = true
			continue
		}
		if a == "--dry-run" {
			w = disk.DryRun(stdout)
			continue
		}
		if !strings.HasPrefix(a, "-") || len(a) == 1 {
			paths = append(paths, a)
			continue
		}
		key, value, given := strings.Cut(a, "=")
		if !slices.Contains([]string{"--by", "--name", "--at", "--element"}, key) {
			fmt.Fprintf(stderr, "specarch verify has no option %s; its options are --by, --name, --at, --element, --undo and --dry-run\n\n%s", a, usage)
			return 2
		}
		if !given {
			if i+1 >= len(args) {
				return usageError("%s needs a value", key)
			}
			i++
			value = args[i]
		}
		switch key {
		case "--by":
			o.by = value
		case "--name":
			o.name = value
		case "--at":
			o.at = value
		default:
			if !strings.HasPrefix(value, "#/") {
				return usageError("--element %s is not a pointer; write it as #/<section>/<name>, such as #/decisions/ADR-7", value)
			}
			o.elements = append(o.elements, strings.TrimPrefix(value, "#"))
		}
	}
	switch {
	case o.by != "" && !verified.IsRole(o.by):
		return usageError("--by %s is not a stakeholder's key; a key is lower-case words joined by hyphens, such as system-analyst", o.by)
	case strings.ContainsFunc(o.name, unicode.IsControl) || o.name != "" && strings.TrimSpace(o.name) == "":
		return usageError("--name is empty or holds a control character; give the person's name on one line")
	case o.undo && o.at != "":
		return usageError("--at says when an element was verified, so it does not go with --undo; leave one of them out")
	case !o.undo && o.by == "":
		return usageError("needs --by <stakeholder>, the role that verified")
	case !o.undo && o.name == "":
		return usageError("needs --name <person>, the person who verified")
	case len(paths) == 0:
		fmt.Fprintf(stderr, "specarch verify needs at least one folder\n\n%s", usage)
		return 2
	}
	if o.at == "" {
		o.at = time.Now().Format(time.RFC3339)
	} else if !verified.IsInstant(o.at) {
		return usageError("--at %s is not a date and time with its time zone; write it as 2026-12-25T23:50:00+07:00", o.at)
	}
	inputs, ioError := collect(paths, stderr)
	if ioError {
		return 2
	}
	var specs []*spec.Spec
	for _, in := range inputs {
		switch {
		case in.root != "":
			specs = append(specs, spec.Load(in.root))
		case in.estate == nil:
			fmt.Fprintf(stderr, "specarch verify: %s is not a specification; name the folder that holds %s\n", in.implementation+in.other, spec.RootFile)
			return 2
		}
	}
	if len(specs) == 0 {
		fmt.Fprintf(stderr, "specarch verify: no specification given; name a folder that holds %s\n", spec.RootFile)
		return 2
	}
	status := 0
	for _, s := range specs {
		status = max(status, verify(s, o, w, stderr))
	}
	return status
}

// verify writes or removes the ticks of one specification.
func verify(s *spec.Spec, o verifyOptions, w *disk.Writer, stderr io.Writer) int {
	status := 0
	refuse := func(pointer, why string) {
		fmt.Fprintf(stderr, "specarch verify: #%s of %s was not written: %s\n", pointer, s.Dir, why)
		status = 1
	}
	if v := source.Str(source.Child(s.Root, metamodel.Design.Key)); metamodel.Design.IsEarlier(v) {
		fmt.Fprintf(stderr, "specarch verify: %s is on meta-model %s, which has no %s; run specarch upgrade %s, and verify again\n", s.RootFile, v, verified.Key, s.Dir)
		return 1
	}
	if s.Root == nil {
		for _, p := range s.Problems {
			fmt.Fprintf(stderr, "specarch verify: %s:%d: %s: %s\n", p.File, p.Line, p.Rule, p.Message)
		}
		return 1
	}
	if !o.undo && source.Child(source.Child(s.Root, "stakeholders"), o.by) == nil {
		fmt.Fprintf(stderr, "specarch verify: warning: %s is not a stakeholder of %s, so validate warns at each of its ticks (verified_by); add it under stakeholders\n", o.by, s.Dir)
	}
	elements := verified.Elements(s.Root)
	known := map[string]bool{}
	for _, e := range elements {
		known[e.Pointer()] = true
	}
	for _, p := range o.elements {
		if !known[p] {
			refuse(p, whyNoElement(s, p))
		}
	}
	if len(o.elements) == 0 {
		for _, p := range s.Problems {
			switch {
			case !verified.Unread(p.Rule, p.Message):
			case p.Path == "/":
				fmt.Fprintf(stderr, "specarch verify: %s:%d was not read, and no element in it was written: %s\n", p.File, p.Line, p.Message)
				status = 1
			default:
				refuse(p.Path, unreadAt(p))
			}
		}
	}
	// The ticks each file's elements get, by pointer.
	files := map[string]map[string][]verified.Tick{}
	kept := 0
	for _, e := range elements {
		p := e.Pointer()
		if len(o.elements) > 0 && !slices.Contains(o.elements, p) {
			continue
		}
		var ticks []verified.Tick
		if n := source.Child(e.Node, verified.Key); n != nil {
			var ok bool
			if ticks, ok = verified.Ticks(n); !ok {
				refuse(p, "its "+verified.Key+" holds more than ticks with by, name, at and text; correct it as validate says")
				continue
			}
		}
		next, why := nextTicks(e, ticks, o)
		if why != "" {
			refuse(p, why)
			continue
		}
		if next == nil {
			kept++
			continue
		}
		file := s.Files[e.Key]
		if files[file] == nil {
			files[file] = map[string][]verified.Tick{}
		}
		files[file][p] = *next
	}
	var names []string
	for f := range files {
		names = append(names, f)
	}
	sort.Strings(names)
	written := 0
	for _, f := range names {
		rel, err := filepath.Rel(s.Dir, f)
		if err != nil {
			fmt.Fprintf(stderr, "specarch verify: cannot read %s: %v\n", f, err)
			return 2
		}
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(stderr, "specarch verify: cannot read %s: %s\n", f, spec.PlainIOError(err))
			return 2
		}
		out, refused := verified.Write(filepath.ToSlash(rel), data, files[f])
		var left []string
		for p := range refused {
			left = append(left, p)
		}
		sort.Strings(left)
		for _, p := range left {
			why := refused[p]
			if why == verified.ErrUnreadable.Error() {
				why += "; correct " + f
			}
			refuse(p, why)
		}
		if len(refused) == len(files[f]) {
			continue
		}
		if err := w.WriteFile(f, out, 0o644); err != nil {
			fmt.Fprintf(stderr, "specarch verify: cannot write %s: %s\n", f, spec.PlainIOError(err))
			return 2
		}
		written += len(files[f]) - len(refused)
	}
	did, same := "verified", "verified before by the same person and not changed"
	if o.undo {
		did, same = "no longer verified as asked", "with no such tick"
	}
	note := ""
	if w.Dry() {
		note = "; nothing written (--dry-run)"
	}
	fmt.Fprintf(stderr, "specarch verify: %s: %s %s, %d %s%s\n", s.Dir, plural(written, "element"), did, kept, same, note)
	return status
}

// whyNoElement says why a pointer names no element: the parser could not
// read the entry, the section it is in or a part of it (ADR-080), a file
// that may hold it was not read, the entry holds no mapping, or the
// specification has none there.
func whyNoElement(s *spec.Spec, pointer string) string {
	why := "it is no element of the specification; an element is an entry of a section, a section that is one object, info or an operation"
	if !verified.IsPlace(pointer) {
		return why
	}
	var files []string
	for _, p := range s.Problems {
		switch {
		case !verified.Unread(p.Rule, p.Message):
		case p.Path == pointer:
			return unreadAt(p)
		case strings.HasPrefix(pointer, p.Path+"/"):
			return fmt.Sprintf("the parser cannot read #%s, which may hold it; correct %s:%d", p.Path, p.File, p.Line)
		case strings.HasPrefix(p.Path, pointer+"/"):
			return fmt.Sprintf("the parser cannot read #%s, a part of it; correct %s:%d", p.Path, p.File, p.Line)
		case p.Path == "/":
			files = append(files, fmt.Sprintf("%s:%d", p.File, p.Line))
		}
	}
	if len(files) > 0 {
		return "it is no element of what could be read, and a file that may hold it was not read; correct " + strings.Join(files, ", ")
	}
	n := s.Root
	for _, t := range strings.Split(pointer[1:], "/") {
		n = source.Child(n, source.UnescapeToken(t))
	}
	if n != nil {
		return fmt.Sprintf("it is empty or no mapping, so it holds nothing to verify; correct %s:%d as validate says", s.Files[n], n.Line)
	}
	return why
}

// unreadAt says that the parser cannot read an entry, and where.
func unreadAt(p spec.Problem) string {
	return fmt.Sprintf("the parser cannot read it; correct %s:%d", p.File, p.Line)
}

// nextTicks are the ticks an element has after verify, or nil when they
// stay as they are; why says why it cannot have them.
func nextTicks(e verified.Element, ticks []verified.Tick, o verifyOptions) (next *[]verified.Tick, why string) {
	out := []verified.Tick{}
	if o.undo {
		for _, t := range ticks {
			if o.by != "" && t.By != o.by || o.name != "" && t.Name != o.name {
				out = append(out, t)
			}
		}
		if len(out) == len(ticks) {
			return nil, ""
		}
		return &out, ""
	}
	text, err := verified.Digest(e.Node)
	if err != nil {
		return nil, "its digest cannot be calculated: " + err.Error()
	}
	mine := verified.Tick{By: o.by, Name: o.name, At: o.at, Text: text}
	placed := false
	for _, t := range ticks {
		switch {
		case t.By != o.by:
			out = append(out, t)
		case t.Name == o.name && t.Text == text:
			return nil, ""
		case !placed:
			out = append(out, mine)
			placed = true
		}
	}
	if !placed {
		out = append(out, mine)
	}
	return &out, ""
}
