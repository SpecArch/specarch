package generate

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/validate"
	"github.com/SpecArch/specarch/internal/verified"
)

// riskStatuses are the statuses of a risk, in the order they are counted.
var riskStatuses = []string{"open", "happened", "reduced", "accepted", "closed"}

// riskMark stands before a risk that needs a tick (ADR-263).
const riskMark = "! "

// Risks writes the risks alone, for the regular reading (ADR-263): how
// many there are, one table of all of them, then each one in full.
func Risks(root *yaml.Node, relRoot string, impls []Implementation, state *State) string {
	d := newDoc("risks", root, relRoot, impls, state)
	info := get(root, "info")
	d.line(tr("# %s: risks"), str(info, "title"))
	d.blank()
	risks := pairs(root, "risks")
	if len(risks) == 0 {
		d.para(fmt.Sprintf(tr("Version %s of the specification states no risk. Write each thing that can go wrong under risks, with its effect, what is done against it and the steps to take when it happens."), str(info, "version")))
		d.draftNotice("risks")
		return d.String()
	}
	d.para(fmt.Sprintf(tr("Version %s of the specification: %s. Read this document at each release and at a fixed interval, and do what each risk plans."), str(info, "version"), riskCounts(risks)))
	d.draftNotice("risks")
	d.risks(root, 2)
	d.sourcesIndex(tr("Sources"))
	return d.String()
}

// riskCounts is "3 risks (1 open, 1 reduced, 1 accepted)".
func riskCounts(risks []sourcePair) string {
	var parts []string
	for _, status := range riskStatuses {
		n := 0
		for _, r := range risks {
			if str(r.Value, "status") == status {
				n++
			}
		}
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, status))
		}
	}
	text := countText(len(risks), tr("risk"), tr("risks"))
	if len(parts) > 0 {
		text += " (" + strings.Join(parts, ", ") + ")"
	}
	return text
}

// riskTick is where the tick of a risk stands. In a document for everyone
// it is of the whole risk, since the digest is.
func (d *doc) riskTick(id string, risk *yaml.Node) (verified.State, []verified.Tick) {
	if d.withheld.Total() > 0 {
		if whole := get(get(d.withheld.whole, "risks"), id); whole != nil {
			risk = whole
		}
	}
	return verified.StateOf(risk)
}

// riskName is a risk's ID in a table cell, with ! before it while nobody
// has read the risk as it is now and promised to do what it plans.
func (d *doc) riskName(id string, risk *yaml.Node) string {
	name := markInternal(id, risk)
	if state, _ := d.riskTick(id, risk); state != verified.Verified {
		name = riskMark + name
	}
	return name
}

// riskTickLine says who read a risk and promised to do what it plans, or
// what is missing. A document for everyone names no reader whose role is
// internal.
func (d *doc) riskTickLine(id string, risk *yaml.Node) string {
	state, ticks := d.riskTick(id, risk)
	var by []string
	for _, t := range ticks {
		if state == verified.Changed && !t.Changed || d.withheld.Covers(source.Pointer("stakeholders", t.By)) {
			continue
		}
		by = append(by, fmt.Sprintf(tr("%s (%s) on %s"), t.Name, t.By, t.At))
	}
	switch {
	case state == verified.Verified && len(by) == 0:
		return tr("Read, with the promise to do what it plans.")
	case state == verified.Verified:
		return tr("Read, with the promise to do what it plans, by ") + joinAnd(by) + "."
	case state == verified.Changed && len(by) == 0:
		return tr("**!** The risk changed after it was read. Read it again, and promise with specarch verify to do what it plans.")
	case state == verified.Changed:
		return tr("**!** The risk changed after it was read by ") + joinAnd(by) + tr(". Read it again, and promise with specarch verify to do what it plans.")
	}
	return tr("**!** Nobody has read this risk and promised to do what it plans. Read it, and promise with specarch verify.")
}

// risks writes the table of the risks, then each risk under a heading at
// level.
func (d *doc) risks(root *yaml.Node, level int) {
	risks := pairs(root, "risks")
	for _, r := range risks {
		if state, _ := d.riskTick(r.Key.Value, r.Value); state != verified.Verified {
			d.para(tr("The mark ! stands at a risk that nobody has read and promised to act on, and at one that changed after that. The tick that specarch verify writes takes the mark away."))
			break
		}
	}
	d.line(tr("| Risk | Status | Likelihood | Impact | What can go wrong |"))
	d.line("|---|---|---|---|---|")
	for _, r := range risks {
		d.line("| %s | %s | %s | %s | %s |", d.riskName(r.Key.Value, r.Value), cell(str(r.Value, "status")), cell(str(r.Value, "likelihood")), cell(str(r.Value, "impact")), cell(str(r.Value, "statement")))
	}
	d.blank()
	namedBy := map[string][]string{}
	for _, dec := range pairs(root, "decisions") {
		for _, id := range strs(dec.Value, "risks") {
			namedBy[id] = append(namedBy[id], dec.Key.Value)
		}
	}
	for _, r := range risks {
		id := r.Key.Value
		d.headed("risks", id, d.heading(level, id+": "+strings.TrimSuffix(oneParagraph(str(r.Value, "statement")), ".")))
		d.para(d.riskTickLine(id, r.Value))
		d.para(tr("What can happen: ") + oneParagraph(str(r.Value, "effect")))
		d.para(d.riskStanding(r.Value))
		d.riskPlan(tr("What is done against it:"), tr("Nothing is done against it yet."), r.Value, "mitigations", validate.MitigationLinks())
		d.riskPlan(tr("How it is watched:"), tr("Nothing says how it is watched."), r.Value, "watch", validate.WatchLinks())
		if steps := strs(r.Value, "scenario"); len(steps) > 0 {
			d.line(tr("When it happens:"))
			d.blank()
			for i, s := range steps {
				d.line("%d. %s", i+1, oneParagraph(s))
			}
			d.blank()
		} else {
			d.para(tr("When it happens: no step is written yet."))
		}
		if from := strs(r.Value, "from"); len(from) > 0 {
			d.para(tr("It comes from ") + joinAnd(from) + ".")
		}
		if decs := namedBy[id]; len(decs) > 0 {
			d.para(tr("Decisions that name it: ") + strings.Join(decs, ", ") + ".")
		}
		d.explain(r.Value)
	}
}

// riskStanding is the line of a risk's status, likelihood and impact, who
// accepts it, and the records of one that happened.
func (d *doc) riskStanding(risk *yaml.Node) string {
	parts := []string{tr("Status: ") + str(risk, "status")}
	if by := str(risk, "acceptedBy"); by != "" {
		parts = append(parts, tr("accepted by ")+by)
	}
	for _, a := range [][2]string{{"likelihood", tr("likelihood: ")}, {"impact", tr("impact: ")}} {
		if v := str(risk, a[0]); v != "" {
			parts = append(parts, a[1]+v)
		}
	}
	if records := append(strs(risk, "defects"), strs(risk, "changes")...); len(records) > 0 {
		parts = append(parts, tr("recorded in ")+strings.Join(records, ", "))
	}
	return strings.Join(parts, "; ") + "."
}

// riskPlan writes the entries of mitigations or watch, each with the
// element that does it.
func (d *doc) riskPlan(title, none string, risk *yaml.Node, key string, links []validate.RiskLink) {
	entries := items(risk, key)
	if len(entries) == 0 {
		d.para(none)
		return
	}
	d.line("%s", title)
	d.blank()
	for _, e := range entries {
		var by []string
		for _, l := range links {
			if name := str(e, l.Key); name != "" {
				by = append(by, l.Key+" "+name)
			}
		}
		text := oneParagraph(str(e, "statement"))
		if len(by) > 0 {
			text = strings.TrimSuffix(text, ".") + " (" + strings.Join(by, ", ") + ")."
		}
		d.line("- %s", text)
	}
	d.blank()
}

// riskGaps lists, in the questions document, the open risks and the risks
// that need a tick (ADR-263).
func (d *doc) riskGaps(root *yaml.Node) {
	type gap struct{ name, status, impact, statement, why string }
	var gaps []gap
	for _, r := range pairs(root, "risks") {
		var why []string
		if str(r.Value, "status") == "open" {
			if len(items(r.Value, "mitigations")) == 0 {
				why = append(why, tr("open, with nothing done against it"))
			} else {
				why = append(why, tr("open, with a mitigation that does not work yet"))
			}
		}
		switch state, _ := d.riskTick(r.Key.Value, r.Value); state {
		case verified.NotVerified:
			why = append(why, tr("nobody read it and promised to do what it plans"))
		case verified.Changed:
			why = append(why, tr("it changed after it was read"))
		}
		if len(why) > 0 {
			gaps = append(gaps, gap{d.riskName(r.Key.Value, r.Value), str(r.Value, "status"), str(r.Value, "impact"), str(r.Value, "statement"), strings.Join(why, "; ")})
		}
	}
	if len(gaps) == 0 {
		return
	}
	d.section(tr("Risks"))
	d.para(tr("The open risks, and the risks that nobody has read as they are now with the promise to do what they plan; those have the mark !. The tick that specarch verify writes takes the mark away. A risk holds up no output."))
	d.line(tr("| Risk | Status | Impact | What can go wrong | What is missing |"))
	d.line("|---|---|---|---|---|")
	for _, g := range gaps {
		d.line("| %s | %s | %s | %s | %s |", g.name, cell(g.status), cell(g.impact), cell(g.statement), cell(g.why))
	}
	d.blank()
}
