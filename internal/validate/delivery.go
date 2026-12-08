package validate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/metamodel"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

// The delivery modes (ADR-259, ADR-260): simplified scrum for a product
// and simplified waterfall for a client project. The modes are plain data,
// the tables below, the same as spec/design/enums/delivery.yaml; the rules
// that read them are written once. Every rule of a mode is a warning: a
// record of a mode is read whole, whatever it lacks.

// DeliveryMode is one mode: the record kinds that belong to it, and the
// keys of a change request that belong to it.
type DeliveryMode struct {
	Name       string
	Kinds      []string
	ChangeKeys []string
}

// DeliveryGate is one gate of the simplified waterfall: the stages, each
// a folder of the specification, whose YAML files its sign-off locks.
type DeliveryGate struct {
	Name   string
	Stages []string
}

// DeliveryModes lists the modes, in the order of the design's enum.
var DeliveryModes = []DeliveryMode{
	{Name: "scrum", Kinds: []string{"cycle"}},
	{Name: "waterfall", Kinds: []string{"gate-signoff"}, ChangeKeys: []string{"waitsFor", "lockedFiles"}},
}

// DeliveryGates lists the gates of the waterfall, in their order.
var DeliveryGates = []DeliveryGate{
	{Name: "specification-and-scope", Stages: []string{"requirements"}},
	{Name: "design-and-contract", Stages: []string{"design", "tests"}},
	{Name: "build-and-quality", Stages: []string{"implementation"}},
	{Name: "acceptance-and-handover", Stages: []string{"deployment", "commissioning", "operation"}},
}

// Cycle queue bounds of the simplified scrum.
const (
	cycleQueueMin = 3
	cycleQueueMax = 7
)

var cycleStatuses = []string{"planned", "open", "closed"}

func deliveryMode(name string) *DeliveryMode {
	for i := range DeliveryModes {
		if DeliveryModes[i].Name == name {
			return &DeliveryModes[i]
		}
	}
	return nil
}

// GateIndex is the place of a gate in the order, -1 for a name that is
// not a gate.
func GateIndex(name string) int {
	for i, g := range DeliveryGates {
		if g.Name == name {
			return i
		}
	}
	return -1
}

func gateNames() string {
	var names []string
	for _, g := range DeliveryGates {
		names = append(names, g.Name)
	}
	return strings.Join(names, ", ")
}

func modeNames() string {
	var names []string
	for _, m := range DeliveryModes {
		names = append(names, m.Name)
	}
	return strings.Join(names, " or ")
}

// DeliveryModeOf is the mode a specification names in info.deliveryMode,
// "" when it names none or a value that is not a mode.
func DeliveryModeOf(root *yaml.Node) string {
	v := source.Str(source.Child(source.Child(root, "info"), "deliveryMode"))
	if deliveryMode(v) == nil {
		return ""
	}
	return v
}

// checkDeliveryMode warns when a specification on meta-model 1.0.0 or
// later names no delivery mode, or a value that is not one: the tool
// never picks a mode for a project.
func (c *checker) checkDeliveryMode(d *design) {
	if metamodel.Design.IsEarlier(d.metaModelVersion()) {
		return
	}
	info := source.Child(d.root, "info")
	n := source.Child(info, "deliveryMode")
	v := source.Str(n)
	switch {
	case n == nil:
		at := info
		if at == nil {
			at = d.root
		}
		c.warn(at, "/info", RuleDeliveryModeMissing, "the specification names no delivery mode, and the tool does not pick one; add info.deliveryMode: scrum for a product the team owns, or waterfall for a client project with gates and change requests")
	case deliveryMode(v) == nil:
		c.warn(n, "/info/deliveryMode", RuleDeliveryModeMissing, "%s is not a delivery mode, so the specification is read as one with no mode; write %s", v, modeNames())
	}
}

// LockedFile is one file a gate sign-off locks, with its digest.
type LockedFile struct {
	Path   string `yaml:"path"`
	Digest string `yaml:"digest"`
}

// LockReadError is a file or folder of a locked stage that cannot be
// read: its path relative to the specification's folder, and the error
// text without the path, the same in both builds.
type LockReadError struct {
	Path string
	Text string
}

func (e *LockReadError) Error() string {
	return e.Path + " cannot be read (" + e.Text + ")"
}

// LockedFiles lists the YAML files of the stages a gate locks, each with
// its digest, the paths relative to the specification's folder, in byte
// order. A stage with no folder adds nothing. A file or folder that
// cannot be read is a *LockReadError.
func LockedFiles(specDir string, stages []string) ([]LockedFile, error) {
	var out []LockedFile
	relOf := func(p string) string {
		if rel, err := filepath.Rel(specDir, p); err == nil {
			return filepath.ToSlash(rel)
		}
		return filepath.ToSlash(p)
	}
	for _, st := range stages {
		root := filepath.Join(specDir, st)
		info, err := os.Stat(root)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, &LockReadError{Path: relOf(root), Text: spec.PlainIOError(err)}
		}
		if !info.IsDir() {
			return nil, &LockReadError{Path: relOf(root), Text: "not a directory"}
		}
		err = filepath.WalkDir(root, func(p string, de fs.DirEntry, err error) error {
			if err != nil {
				return &LockReadError{Path: relOf(p), Text: spec.PlainIOError(err)}
			}
			if de.IsDir() {
				if p != root && strings.HasPrefix(de.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(de.Name(), ".yaml") {
				return nil
			}
			dg, err := FileDigest(p)
			if err != nil {
				return &LockReadError{Path: relOf(p), Text: spec.PlainIOError(err)}
			}
			out = append(out, LockedFile{Path: relOf(p), Digest: dg})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// FileDigest is sha256: and the SHA-256 of a file without its problem
// marks, as the approval digest takes each file.
func FileDigest(p string) (string, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(source.StripMarks(data))
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// checkDelivery applies the rules of the delivery modes across the
// records: mode_bleed, cycle_check, gate_signoff and scope_lock.
func (rc *recordChecks) checkDelivery(recs []*record) {
	mode := DeliveryModeOf(rc.d.root)
	if m := deliveryMode(mode); m != nil {
		rc.checkModeBleed(recs, m)
	}
	for _, r := range recs {
		switch r.kind {
		case "cycle":
			rc.checkCycle(r)
		case "gate-signoff":
			rc.checkGateSignoff(r)
		}
	}
	rc.checkCycleTests(recs)
	rc.checkScopeLock(recs)
}

// checkModeBleed warns at each record, and at each key of a change
// request, that belongs to the other mode.
func (rc *recordChecks) checkModeBleed(recs []*record, m *DeliveryMode) {
	for _, other := range DeliveryModes {
		if other.Name == m.Name {
			continue
		}
		for _, r := range recs {
			if contains(other.Kinds, r.kind) {
				r.c.warn(source.Child(r.root, "kind"), "/kind", RuleModeBleed, "a record of kind %s belongs to the %s mode, and the specification's delivery mode is %s; %s", r.kind, other.Name, m.Name, bleedRemedy(m.Name))
			}
			if r.kind != "change" {
				continue
			}
			for _, k := range other.ChangeKeys {
				if n := source.Child(r.root, k); n != nil {
					r.c.warn(n, "/"+k, RuleModeBleed, "%s of %s belongs to the %s mode, and the specification's delivery mode is %s; %s", k, r.str("id"), other.Name, m.Name, bleedRemedy(m.Name))
				}
			}
		}
	}
}

func bleedRemedy(mode string) string {
	if mode == "waterfall" {
		return "a client project with locked scope is not run as a backlog: take the work into a change request, or change info.deliveryMode when the project is a product"
	}
	return "a product build does not carry a client's gate ceremony: take the record out, or change info.deliveryMode when the project is a client project"
}

// checkCycle applies cycle_check to one cycle: the queue of 3 to 7 work
// packages, each with its boundary, data impacts, invariants and the
// acceptance criteria of its requirements, the rules codified, and the
// checks that run before a cycle closes.
func (rc *recordChecks) checkCycle(r *record) {
	id := r.str("id")
	if n := source.Child(r.root, "status"); n != nil && !contains(cycleStatuses, source.Str(n)) {
		r.c.warn(n, "/status", RuleCycleCheck, "%s is not a status of a cycle, so the close check is not run; write planned, open or closed", source.Str(n))
	}
	queue := source.Child(r.root, "workPackages")
	items := source.Items(queue)
	if len(items) < cycleQueueMin || len(items) > cycleQueueMax {
		at := queue
		if at == nil {
			at = source.Child(r.root, "id")
		}
		r.c.warn(at, "/workPackages", RuleCycleCheck, "the queue of %s holds %s, and a cycle's queue holds %d to %d work packages; split the cycle, or add the packages it needs", id, countOf(len(items), "work package"), cycleQueueMin, cycleQueueMax)
	}
	closed := r.str("status") == "closed"
	inQueue := map[string]bool{}
	for i, item := range items {
		v := source.Str(item)
		ptr := source.Pointer("workPackages", fmt.Sprint(i))
		inQueue[v] = true
		wp := rc.set["work-package"][v]
		if wp == nil {
			r.c.warn(item, ptr, RuleCycleCheck, "%s is not a work package: there is no records/work-packages/%s.yaml; an item of the queue is a work-package record", v, v)
			continue
		}
		var missing []string
		for _, k := range []string{"boundary", "dataImpacts", "invariants"} {
			if source.Child(wp.root, k) == nil {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			r.c.warn(item, ptr, RuleCycleCheck, "%s states no %s; an item of a cycle states each, and an empty list says none on purpose", v, strings.Join(missing, ", "))
		}
		for _, req := range source.Items(source.Child(wp.root, "requirements")) {
			if node := rc.d.requirements[req.Value]; node != nil && len(source.Items(source.Child(node, "acceptance"))) == 0 {
				r.c.warn(item, ptr, RuleCycleCheck, "requirement %s of %s has no acceptance criteria, so nobody can tell when the item is done; add acceptance to the requirement", req.Value, v)
			}
		}
		if !closed {
			continue
		}
		switch st := wp.str("status"); st {
		case "done", "withdrawn":
		default:
			r.c.warn(item, ptr, RuleCycleCheck, "%s is closed and %s is %s; a closed cycle holds only done or withdrawn packages, so finish it, move it to the next cycle or withdraw it", id, v, statusText(st))
		}
	}
	codified := source.Child(r.root, "rulesCodified")
	if closed && codified == nil {
		r.c.warn(source.Child(r.root, "status"), "/status", RuleCycleCheck, "%s is closed and has no rulesCodified; list each repeated mistake or gap the cycle turned into a rule or a check, or write rulesCodified: [] when it codified nothing", id)
	}
	for i, item := range source.Items(codified) {
		n := source.Child(item, "from")
		if v := source.Str(n); n != nil && v != "" && !inQueue[v] {
			r.c.warn(n, source.Pointer("rulesCodified", fmt.Sprint(i), "from"), RuleCycleCheck, "%s is not in the queue of %s; a codified rule comes from an item of the cycle", v, id)
		}
	}
}

// checkCycleTests is the cycle_check of the tests of a closed cycle's
// done packages: each golden or red test that verifies one of their
// requirements has a passed result.
func (rc *recordChecks) checkCycleTests(recs []*record) {
	for _, r := range recs {
		if r.kind != "cycle" || r.str("status") != "closed" {
			continue
		}
		for i, item := range source.Items(source.Child(r.root, "workPackages")) {
			wp := rc.set["work-package"][item.Value]
			if wp == nil || wp.str("status") != "done" {
				continue
			}
			if tests := rc.unverified(wp, recs); len(tests) > 0 {
				r.c.warn(item, source.Pointer("workPackages", fmt.Sprint(i)), RuleCycleCheck, "%s is closed and %s is done, but %s %s no passed result in a test-run record; run the tests and record the run before the cycle closes", r.str("id"), item.Value, strings.Join(tests, ", "), hasHave(len(tests)))
			}
		}
	}
}

func statusText(s string) string {
	if s == "" {
		return "without a status"
	}
	return s
}

func countOf(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

func hasHave(n int) string {
	if n == 1 {
		return "has"
	}
	return "have"
}

// checkGateSignoff applies gate_signoff to one sign-off: its gate is a
// gate, the gate in front of it is signed off on or before its date, its
// signer is a stakeholder, and it holds what it locks.
func (rc *recordChecks) checkGateSignoff(r *record) {
	id := r.str("id")
	gateNode := source.Child(r.root, "gate")
	gate := source.Str(gateNode)
	idx := GateIndex(gate)
	switch {
	case gateNode == nil:
		r.c.warn(source.Child(r.root, "id"), "/gate", RuleGateSignoff, "%s names no gate, so the scope lock cannot read it; add gate: one of %s", id, gateNames())
	case idx < 0:
		r.c.warn(gateNode, "/gate", RuleGateSignoff, "%s is not a gate%s; a gate is one of %s", gate, suggestList(gate, DeliveryGates), gateNames())
	}
	signoff := source.Child(r.root, "signoff")
	by := source.Child(signoff, "by")
	date := source.Str(source.Child(signoff, "date"))
	switch {
	case by == nil || date == "":
		at := signoff
		if at == nil {
			at = source.Child(r.root, "id")
		}
		r.c.warn(at, "/signoff", RuleGateSignoff, "%s has no signoff with by and date, so nobody is named as the one who signed the gate; add by, the stakeholder role that signed it, and date", id)
	case rc.d.stakeholders[by.Value] == nil:
		r.c.warn(by, "/signoff/by", RuleGateSignoff, "%s is not a stakeholder of the specification%s; the signer of a gate is a stakeholder role, never a person's name", by.Value, suggest(by.Value, rc.d.stakeholders))
	}
	if idx > 0 && date != "" {
		prev := DeliveryGates[idx-1].Name
		signed := false
		for _, other := range rc.set["gate-signoff"] {
			od := source.Str(source.Child(source.Child(other.root, "signoff"), "date"))
			if other.str("gate") == prev && od != "" && od <= date {
				signed = true
			}
		}
		if !signed {
			r.c.warn(gateNode, "/gate", RuleGateSignoff, "%s signs off %s on %s, and the gate in front of it, %s, has no sign-off on or before that date; sign the gates off in their order", id, gate, date, prev)
		}
	}
	if source.Child(r.root, "locked") == nil {
		r.c.warn(source.Child(r.root, "id"), "/locked", RuleGateSignoff, "%s holds no locked files, so the scope lock has nothing to compare; write the sign-off with specarch log signoff, which takes the digest of each locked file", id)
	}
}

func suggestList(name string, gates []DeliveryGate) string {
	m := map[string]*yaml.Node{}
	for _, g := range gates {
		m[g.Name] = &yaml.Node{}
	}
	return suggest(name, m)
}

// latestSignoffs is the latest sign-off of each gate, by its date and
// then by its path: the one whose locks hold now.
func latestSignoffs(recs []*record) map[string]*record {
	out := map[string]*record{}
	for _, r := range recs {
		if r.kind != "gate-signoff" || GateIndex(r.str("gate")) < 0 {
			continue
		}
		g := r.str("gate")
		date := source.Str(source.Child(source.Child(r.root, "signoff"), "date"))
		if cur := out[g]; cur == nil || source.Str(source.Child(source.Child(cur.root, "signoff"), "date")) <= date {
			out[g] = r
		}
	}
	return out
}

// checkScopeLock compares the latest sign-off of each gate with the files
// on disk, and warns at the sign-off of each locked file that changed, was
// removed or was added after it, unless an approved change request covers
// it. A change request covers a file of a gate when it names the file in
// lockedFiles, is approved, waits for no gate that is not signed off, and
// was decided on or after the date of that gate's sign-off: a request
// decided before the lock is not a request for a change after it.
func (rc *recordChecks) checkScopeLock(recs []*record) {
	latest := latestSignoffs(recs)
	if len(latest) == 0 {
		return
	}
	type request struct {
		id, why, date string
		files         map[string]bool
	}
	var requests []request
	for _, r := range recs {
		if r.kind != "change" {
			continue
		}
		q := request{id: r.str("id"), files: map[string]bool{}}
		decision := source.Child(r.root, "decision")
		q.date = source.Str(source.Child(decision, "date"))
		switch w := r.str("waitsFor"); {
		case source.Str(source.Child(decision, "outcome")) != "approved":
			q.why = q.id + " names it and is not approved"
		case w != "" && latest[w] == nil:
			q.why = q.id + " names it and waits for " + w + ", which is not signed off"
		case q.date == "":
			q.why = q.id + " names it and has no decision date, so it cannot be placed after the sign-off"
		}
		for _, f := range source.Items(source.Child(r.root, "lockedFiles")) {
			q.files[f.Value] = true
		}
		requests = append(requests, q)
	}
	for _, g := range DeliveryGates {
		r := latest[g.Name]
		if r == nil {
			continue
		}
		id := r.str("id")
		date := source.Str(source.Child(source.Child(r.root, "signoff"), "date"))
		// cover is "" when a change request covers the file, and otherwise
		// the end of the warning: why no change request covers it.
		cover := func(p string) string {
			var pending []string
			for _, q := range requests {
				switch {
				case !q.files[p]:
				case q.why != "":
					pending = append(pending, q.why)
				case q.date < date:
					pending = append(pending, q.id+" names it and was decided on "+q.date+", before the sign-off")
				default:
					return ""
				}
			}
			if len(pending) == 0 {
				return "with no approved change request that names it in lockedFiles"
			}
			return "and no change request covers it yet (" + strings.Join(pending, "; ") + ")"
		}
		files := source.Child(source.Child(r.root, "locked"), "files")
		locked := map[string]bool{}
		for i, item := range source.Items(files) {
			pathNode := source.Child(item, "path")
			p := source.Str(pathNode)
			ptr := source.Pointer("locked", "files", fmt.Sprint(i), "path")
			if p == "" {
				continue
			}
			locked[p] = true
			if !insideSpec(p) {
				r.c.warn(pathNode, ptr, RuleScopeLock, "%s is outside the specification's folder, and a lock holds only the specification's own files; write the path relative to the folder of specarch.yaml", p)
				continue
			}
			why := cover(p)
			if why == "" {
				continue
			}
			got, err := FileDigest(filepath.Join(rc.specDir, filepath.FromSlash(p)))
			switch {
			case errors.Is(err, fs.ErrNotExist):
				r.c.warn(pathNode, ptr, RuleScopeLock, "%s is locked by %s (%s, %s) and is removed, %s; restore the file, or raise a change request", p, id, g.Name, date, why)
			case err != nil:
				r.c.warn(pathNode, ptr, RuleScopeLock, "%s is locked by %s (%s, %s) and cannot be read (%s), so the lock cannot compare it; make the file readable, then run validate again", p, id, g.Name, date, spec.PlainIOError(err))
			case got != source.Str(source.Child(item, "digest")):
				r.c.warn(pathNode, ptr, RuleScopeLock, "%s is locked by %s (%s, %s) and changed after the sign-off, %s; undo the change, or raise a change request and name the file in its lockedFiles", p, id, g.Name, date, why)
			}
		}
		lockedAt := source.Child(r.root, "locked")
		if lockedAt == nil {
			lockedAt = source.Child(r.root, "id")
		}
		now, err := LockedFiles(rc.specDir, g.Stages)
		if err != nil {
			bad, text := strings.Join(g.Stages, ", "), err.Error()
			var le *LockReadError
			if errors.As(err, &le) {
				bad, text = le.Path, le.Text
			}
			r.c.warn(lockedAt, "/locked", RuleScopeLock, "%s is in a stage that %s (%s, %s) locks and cannot be read (%s), so a file added after the sign-off cannot be found; make it readable, then run validate again", bad, id, g.Name, date, text)
			continue
		}
		for _, f := range now {
			if locked[f.Path] {
				continue
			}
			if why := cover(f.Path); why != "" {
				r.c.warn(lockedAt, "/locked", RuleScopeLock, "%s is in a stage that %s (%s, %s) locks and was added after the sign-off, %s; take it out, or raise a change request", f.Path, id, g.Name, date, why)
			}
		}
	}
}

func insideSpec(p string) bool {
	if path.IsAbs(p) || filepath.IsAbs(p) {
		return false
	}
	c := path.Clean(p)
	return c != ".." && !strings.HasPrefix(c, "../")
}
