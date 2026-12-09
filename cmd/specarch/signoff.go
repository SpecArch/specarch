package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/disk"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/validate"
)

// signoffOptions are the options of specarch log signoff, in the order
// they are asked for.
var signoffOptions = []string{"gate", "by", "date", "note"}

// logSignoff writes the sign-off of one gate of the simplified waterfall
// with the digest of each file the gate locks (ADR-259, ADR-260), so that
// no person types a digest. A project in another mode still gets the
// record, and validate warns mode_bleed at it.
func logSignoff(args []string, stdout, stderr io.Writer, kept **logResult) int {
	values := map[string]string{}
	w := disk.Real
	var rest []string
	single := map[string]bool{}
	for _, o := range signoffOptions {
		single[o] = true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if a == "--dry-run" {
			w = disk.DryRun(stdout)
			continue
		}
		if !strings.HasPrefix(a, "-") || len(a) == 1 {
			rest = append(rest, a)
			continue
		}
		name, value, inline := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if !single[name] {
			fmt.Fprintf(stderr, "specarch log signoff has no option %s; its options are --%s, each with a value, and --dry-run\n\n%s", a, strings.Join(signoffOptions, ", --"), usage)
			return 2
		}
		if !inline {
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "specarch log signoff: %s needs a value\n\n%s", a, usage)
				return 2
			}
			value = args[i+1]
			i++
		}
		values[name] = value
	}
	if len(rest) != 1 {
		fmt.Fprintf(stderr, "specarch log signoff needs one folder, the specification's\n\n%s", usage)
		return 2
	}
	folder := rest[0]
	specs, invalid, status := readSpecs([]string{folder}, "log", stdout, stderr)
	if status != 0 {
		return status
	}
	if len(specs) != 1 {
		fmt.Fprintf(stderr, "specarch log signoff: %s holds %d specifications; name the folder of the one the gate signs off\n", folder, len(specs))
		return 2
	}
	l := specs[0]
	root := l.spec.Root
	if root == nil {
		fmt.Fprintf(stderr, "specarch log signoff: nothing of %s could be read, so no stakeholder can be checked; fix the errors above first\n", l.spec.RootFile)
		return 1
	}
	result := &logResult{Missing: []logMissing{}}
	if kept != nil {
		*kept = result
	}
	var gates []string
	for _, g := range validate.DeliveryGates {
		gates = append(gates, g.Name)
	}
	stakeholders := sortedPairKeys(source.Child(root, "stakeholders"))
	miss := func(option, ask string, choices []string) {
		if choices == nil {
			choices = []string{}
		}
		result.Missing = append(result.Missing, logMissing{Option: option, Ask: ask, Choices: choices})
	}
	if values["gate"] == "" {
		miss("gate", "which gate is signed off", gates)
	}
	if values["by"] == "" {
		miss("by", "who signed the gate off, by role: the owner, or the client's named person as a role", stakeholders)
	}
	if values["date"] == "" {
		miss("date", "the date of the sign-off, written as 2026-11-02", nil)
	}
	if len(result.Missing) > 0 {
		for _, m := range result.Missing {
			line := fmt.Sprintf("missing --%s: ask %s", m.Option, m.Ask)
			if len(m.Choices) > 0 {
				line += "; one of " + strings.Join(m.Choices, ", ")
			}
			fmt.Fprintln(stdout, line)
		}
		fmt.Fprintf(stderr, "specarch log signoff: %s not given; ask what each line above asks, and run it again with every option; nothing written\n", plural(len(result.Missing), "option"))
		return 1
	}
	refuse := func(format string, args ...any) int {
		fmt.Fprintf(stderr, "specarch log signoff: "+format+"; nothing written\n", args...)
		return 1
	}
	idx := validate.GateIndex(values["gate"])
	if idx < 0 {
		return refuse("--gate %s is not a gate; use one of %s", values["gate"], strings.Join(gates, ", "))
	}
	if source.Child(source.Child(root, "stakeholders"), values["by"]) == nil {
		return refuse("--by %s is not a stakeholder of %s; use one of %s", values["by"], l.spec.Dir, strings.Join(stakeholders, ", "))
	}
	if _, err := time.Parse("2006-01-02", values["date"]); err != nil {
		return refuse("--date %s is not a date; write it as 2026-11-02", values["date"])
	}
	gate := validate.DeliveryGates[idx]
	files, err := validate.LockedFiles(l.spec.Dir, gate.Stages)
	if err != nil {
		// A *LockReadError names the file or folder and the error; exit 2,
		// as for every file that could not be read.
		fmt.Fprintf(stderr, "specarch log signoff: %v, so the files that %s locks cannot be listed; make it readable, and run it again; nothing written\n", err, gate.Name)
		return 2
	}

	records := parsedRecords(l.spec)
	id := nextRecordID(records.ids("gate-signoff"), "GS")
	recordPath := filepath.Join(l.spec.RecordsDir, "gate-signoffs", id+".yaml")
	if _, err := os.Stat(recordPath); err == nil {
		fmt.Fprintf(stderr, "specarch log signoff: %s exists although no gate-signoff record carries %s; read it, and name it after the record it holds or remove it\n", recordPath, id)
		return 2
	}
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	add := func(key string, n *yaml.Node) { m.Content = append(m.Content, scalarNode(key), n) }
	add("specarchRecord", quotedNode("1.0.0"))
	add("kind", scalarNode("gate-signoff"))
	add("id", scalarNode(id))
	add("gate", scalarNode(gate.Name))
	add("signoff", &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
		scalarNode("by"), scalarNode(values["by"]), scalarNode("date"), quotedNode(values["date"]),
	}})
	stages := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
	for _, s := range gate.Stages {
		stages.Content = append(stages.Content, scalarNode(s))
	}
	list := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, f := range files {
		list.Content = append(list.Content, &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
			scalarNode("path"), scalarNode(f.Path), scalarNode("digest"), scalarNode(f.Digest),
		}})
	}
	if len(files) == 0 {
		list.Style = yaml.FlowStyle
	}
	add("locked", &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
		scalarNode("stages"), stages, scalarNode("files"), list,
	}})
	if values["note"] != "" {
		add("note", scalarNode(values["note"]))
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "# Written by specarch log signoff. The digests are of the locked files at the sign-off; do not edit them.\n")
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(m); err != nil {
		fmt.Fprintf(stderr, "specarch log signoff: cannot write the record: %v\n", err)
		return 2
	}
	if err := enc.Close(); err != nil {
		fmt.Fprintf(stderr, "specarch log signoff: cannot write the record: %v\n", err)
		return 2
	}
	if !w.Dry() {
		if err := os.MkdirAll(filepath.Dir(recordPath), 0o755); err != nil {
			fmt.Fprintf(stderr, "specarch log signoff: cannot make %s: %v\n", filepath.Dir(recordPath), err)
			return 2
		}
	}
	if err := w.WriteFile(recordPath, b.Bytes(), 0o644); err != nil {
		fmt.Fprintf(stderr, "specarch log signoff: cannot write %s: %v\n", recordPath, err)
		return 2
	}
	result.Record, result.ID = filepath.ToSlash(recordPath), id
	summary := fmt.Sprintf("gate %s, %s locked in %s", gate.Name, plural(len(files), "file"), strings.Join(gate.Stages, ", "))
	if w.Dry() {
		fmt.Fprint(stdout, b.String())
		fmt.Fprintf(stderr, "specarch log signoff: %s would be written to %s, %s; nothing written (--dry-run)\n", id, result.Record, summary)
	} else {
		fmt.Fprintf(stdout, "%s\n", result.Record)
		fmt.Fprintf(stderr, "specarch log signoff: %s written to %s, %s\n", id, result.Record, summary)
	}
	switch mode := validate.DeliveryModeOf(root); mode {
	case "waterfall":
	case "":
		if raw := source.Str(source.Child(source.Child(root, "info"), "deliveryMode")); raw != "" {
			fmt.Fprintf(stderr, "specarch log signoff: warning: the delivery mode of %s is %s, which is not a mode (delivery_mode_missing); a gate sign-off belongs to info.deliveryMode: waterfall\n", l.spec.RootFile, raw)
		} else {
			fmt.Fprintf(stderr, "specarch log signoff: warning: %s names no delivery mode (delivery_mode_missing); a gate sign-off belongs to info.deliveryMode: waterfall\n", l.spec.RootFile)
		}
	default:
		fmt.Fprintf(stderr, "specarch log signoff: warning: the delivery mode of %s is %s, and a gate sign-off belongs to the waterfall mode (mode_bleed); validate warns at the record\n", l.spec.RootFile, mode)
	}
	if invalid {
		fmt.Fprintln(stderr, "specarch log signoff: the input has errors; they are printed above")
		return 1
	}
	return 0
}
