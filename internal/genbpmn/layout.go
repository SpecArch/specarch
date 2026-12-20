package genbpmn

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// shape is one element of a process with its place in the diagram.
type shape struct {
	id   string
	kind string // the BPMN element: startEvent, userTask, serviceTask, receiveTask, intermediateCatchEvent, boundaryEvent, exclusiveGateway or endEvent
	// event is what a boundary or catch event waits for: timer, error or
	// compensate; for a catch event, timeDuration or timeDate.
	event string
	// forCompensation marks the service task that undoes a step.
	forCompensation bool
	name            string
	sub             string // the second line a task shows: its approvers, or the operation it calls
	ptr             string // the pointer of the element of the specification it shows
	step            map[string]any
	// attached is the task a boundary event sits on.
	attached string
	// lane is the index of the lane the shape is in: 0 the system's, then
	// one per role in the order of its first approval.
	lane int
	// aside puts the texts of a catch event on the right under it and not
	// in the middle, because a flow enters it from below.
	aside bool
	// The shape's bounds, in the diagram's pixels.
	x, y, w, h int
}

func (s *shape) cx() int     { return s.x + s.w/2 }
func (s *shape) cy() int     { return s.y + s.h/2 }
func (s *shape) right() int  { return s.x + s.w }
func (s *shape) bottom() int { return s.y + s.h }

// flow is one sequence flow with its waypoints.
type flow struct {
	id, source, target string
	label              string // what the SVG writes beside it, or ""
	condition          string // the condition a gateway's flow carries, or ""
	language           string // the language of the condition, or "" for none named
	// way is how the router takes the flow from its source to its target,
	// and line the y of the line it runs along, for a way that has one.
	way    way
	line   int
	points [][2]int
	hops   [][2]int // where the flow hops over another
	mask   *rect    // the mask its label is written on, or nil with no label
}

// way is the form of a flow's route.
type way int

const (
	across  way = iota // from the right side to the next shape's left side
	above              // from the top, along a line above the row, to the target's top
	intoEnd            // from the bottom of a gateway to the left side of an end
	below              // from a boundary event, along a line at its lane's bottom, to the target's nearest side
	round              // the same, and up the right of an end into its right side
)

// lane is one lane of the process's lane set with its band in the
// diagram.
type lane struct {
	id, name, role string // role is "" for the system's lane
	y, h           int
}

// workflow is one workflow laid out as a process.
type workflow struct {
	name, description, title string
	ptr                      string
	trigger                  string
	shapes                   []*shape
	flows                    []*flow
	associations             []*flow           // from a compensation event to the task that undoes its step
	defaults                 map[string]string // gateway id -> its default flow
	operations               []string          // the operations the process names, in order of first use
	opPointers               map[string]string // operationId -> the operation's pointer
	roles                    []string          // the roles that approve or do a task, in order of first use
	messages                 []string          // the channel messages the waits name, in order of first use
	extended                 bool              // whether a step goes beyond approvals and operation steps (ADR-198)
	compensated              bool              // whether a step names the operation that undoes it
	lanes                    []*lane           // the system's lane, then one per role that approves first on a step
	marks                    map[string][]string
	width, height            int
}

// The diagram's measures, in pixels, each a multiple of 4
// (docs/diagram-style.md, point 6): the row the steps stand on, the
// shapes' sizes and the gap between them.
const (
	margin    = 40
	eventSize = 40
	taskH     = 80
	taskMin   = 120 // holds the widest tag beside a compensation event
	gateSize  = 48
	gap       = 64
	laneX     = 12
	laneTop   = 24 // the room above a lane's shapes for its name
	lineGap   = 24 // between two lines of flows, so a label fits between them
	lineRoom  = 12 // below the last line of a lane
	asideGap  = 4  // from the side of an event to a text beside its ports
)

// The width of a character of each type role, in pixels, rounded up: a
// name in the sans face at 12, a sublabel and a label in the mono face,
// 0.6 em each, at 9 and at 8 with its tracking.
const (
	nameW  = 7
	subW   = 6
	labelW = 6
)

// width is the width of a text of characters c wide.
func width(s string, c int) int { return utf8.RuneCountInString(s) * c }

// grid4 rounds a measure up to the next multiple of 4.
func grid4(v int) int { return (v + 3) / 4 * 4 }

// expressionLanguage names the language of the conditions and moments a
// workflow's file carries: SpecArch's subset of CEL over the subject's
// fields, so a reader does not take them for XPath, BPMN's default.
const expressionLanguage = "urn:specarch:expression"

// layout lays a workflow out (ADR-085, ADR-139, ADR-198): a lane for the
// system holding the start event, the operation steps, the decisions, the
// waits, the gateways and the end events, and a lane below it per role
// that approves or does a task, in the order of the roles' first step,
// each holding the steps that role is listed first on with their
// deadlines. The steps go left to right, each approval followed by the
// gateway that ends the request when it is refused; a deadline's timer
// and a failure's error event sit on the bottom edge of their task, and
// their flows run along the bottom of the task's lane; a compensation
// event sits on the top edge, tied to the task that undoes the step in a
// row above; a branch that passes over steps runs along a line above the
// row. Every coordinate follows from the steps alone, so the same
// workflow is always drawn the same.
func layout(spec map[string]any, name string, w map[string]any) *workflow {
	wf := &workflow{name: name, description: text(w["description"]), title: text(obj(spec["info"])["title"]),
		ptr: "/workflows/" + escape(name), trigger: text(w["trigger"]), defaults: map[string]string{},
		opPointers: operationPointers(spec), marks: map[string][]string{}}
	steps := list(w["steps"])
	laneOf := map[string]int{} // a role -> its lane
	wf.lanes = []*lane{{id: "lane", name: wf.title}}
	// What the system's lane needs room for beyond the sequential subset:
	// the row of compensating tasks, the lines above the row a branch
	// passes over steps along, the refused and failed ends, and a line per
	// timer or error event on a step in it.
	refusedUsed, failedUsed, approvedSkips, skips, sysLines := false, false, 0, 0, 0
	intoRefused, intoFailed := 0, 0 // the flows that enter each end from the left
	names := map[string]int{}
	fromBelow := map[string]bool{} // the steps a deadline or a failure goes on at
	for i, s := range steps {
		st := obj(s)
		names[text(st["name"])] = i
		if to := text(st["escalateTo"]); to != "" {
			fromBelow[to] = true
		}
		if to := text(obj(st["onFailure"])["to"]); to != "" {
			fromBelow[to] = true
		}
	}
	for i, s := range steps {
		st := obj(s)
		kind := text(st["kind"])
		if kind != "approval" && kind != "operation" || st["onFailure"] != nil || st["compensatedBy"] != nil {
			wf.extended = true
		}
		if st["compensatedBy"] != nil {
			wf.compensated = true
		}
		switch kind {
		case "approval", "task":
			if kind == "approval" {
				refusedUsed = true
				intoRefused++
			}
			if kind == "task" && st["deadline"] != nil && text(st["onDeadline"]) != "escalate" {
				refusedUsed = true
			}
			role := ""
			if first := list(st["approvers"]); kind == "approval" && len(first) > 0 {
				role = text(first[0])
			}
			if first := list(st["performers"]); kind == "task" && len(first) > 0 {
				role = text(first[0])
			}
			if _, ok := laneOf[role]; role != "" && !ok {
				laneOf[role] = len(wf.lanes)
				wf.lanes = append(wf.lanes, &lane{id: "lane-" + role, name: role, role: role})
			}
			if role == "" && (kind == "approval" || st["deadline"] != nil) {
				sysLines++ // a step with no role yet stands in the system's lane
			}
		case "decision":
			for _, b := range list(st["branches"]) {
				br := obj(b)
				switch end := text(br["end"]); {
				case end == "refused":
					refusedUsed = true
					intoRefused++
				case end == "failed":
					failedUsed = true
					intoFailed++
				case end == "approved" && i+1 < len(steps):
					approvedSkips++
				case end == "" && names[text(br["to"])] != i+1:
					skips++
				}
			}
		case "wait":
			if st["deadline"] != nil && st["message"] != nil {
				refusedUsed = true
				sysLines++
			}
		case "operation":
			if f := obj(st["onFailure"]); f != nil {
				sysLines++
				if text(f["to"]) == "" {
					failedUsed = true
				}
			}
		}
	}
	skips += approvedSkips
	compBand, skipBand := 0, 0
	skipBase := 12 // from the top of the row's tasks to the first line above them
	if wf.compensated {
		compBand = taskH + 32
		skipBase += eventSize / 2 // clear of the compensation events
	}
	if skips > 0 {
		skipBand = skipBase + lineGap*skips
	}
	// The bands: the system's lane holds the row and, below it, the lines
	// the refusals run along; a role's lane holds a row of tasks and the
	// timer lines under them, one per approval in it.
	sys := wf.lanes[0]
	sys.y = laneX
	row := sys.y + laneTop + compBand + skipBand + taskH/2 // the centre line of the system's row
	// An end's lines spread above and below its centre; the part beyond
	// its circle needs room of its own.
	refusedOut := max(0, grid4(spreadOf(intoRefused)-eventSize/2))
	failedOut := max(0, grid4(spreadOf(intoFailed)-eventSize/2))
	refusedY := row + taskH/2 + 52 + refusedOut
	failedY := row + taskH/2 + 52 + failedOut
	if refusedUsed {
		failedY = refusedY + refusedOut + 76 + failedOut // below the refused end and its name
	}
	sysLineY := row + taskH/2 + 48 // the first line of the system's timers and failures
	if failedUsed {
		sysLineY = failedY + failedOut + 48
	} else if refusedUsed {
		sysLineY = refusedY + refusedOut + 48
	}
	sys.h = row + taskH/2 + 32 - sys.y
	if refusedUsed || failedUsed {
		sys.h = sysLineY - sys.y
	}
	if sysLines > 0 {
		sys.h = sysLineY + lineGap*(sysLines-1) + lineRoom - sys.y
	}
	inLane := map[int]int{}
	for _, s := range steps {
		st := obj(s)
		if first := list(st["approvers"]); text(st["kind"]) == "approval" && len(first) > 0 {
			inLane[laneOf[text(first[0])]]++
		}
		if first := list(st["performers"]); text(st["kind"]) == "task" && len(first) > 0 && st["deadline"] != nil {
			inLane[laneOf[text(first[0])]]++
		}
	}
	centre := map[int]int{0: row}
	for i := 1; i < len(wf.lanes); i++ {
		l := wf.lanes[i]
		l.y = wf.lanes[i-1].y + wf.lanes[i-1].h
		centre[i] = l.y + laneTop + taskH/2
		l.h = laneTop + taskH + eventSize/2 + lineGap*inLane[i] + lineRoom
	}
	useOp := func(op string) {
		if op == "" {
			return
		}
		for _, o := range wf.operations {
			if o == op {
				return
			}
		}
		wf.operations = append(wf.operations, op)
	}
	useRole := func(role string) {
		for _, k := range wf.roles {
			if k == role {
				return
			}
		}
		wf.roles = append(wf.roles, role)
	}
	useOp(wf.trigger)

	start := &shape{id: "start", kind: "startEvent", name: wf.trigger, ptr: wf.ptr + "/trigger", w: eventSize, h: eventSize}
	start.x = max(margin, grid4(laneX+8+(width(start.name, nameW)+1)/2-eventSize/2)) // its name 8 inside the lane
	start.y = row - eventSize/2
	wf.shapes = append(wf.shapes, start)
	x := start.right() + gap + overhang(start.name, "")
	prev := start
	var pending []*shape // gateways whose approved flow goes to the next shape
	// jumps are the flows that wait for a later step's shape: a branch of
	// a decision, by the step it goes on at.
	type jump struct {
		from              *shape
		label, condition  string
		otherwise, around bool // around: the flow passes over steps, along a line above the row
	}
	jumps := map[string][]jump{}
	skipLine := 0 // the lines above the row taken so far
	byStep := map[string]*shape{}
	type timer struct {
		t    *shape
		step map[string]any
	}
	var timers []timer
	var failures []timer
	var toDone []jump // branches that end the request approved
	var toEnd []struct {
		from       *shape
		end, label string
		condition  string
		otherwise  bool
	}
	next := func(s *shape) {
		if prev != nil {
			wf.connect(prev, s, "", "")
		}
		for _, g := range pending {
			wf.connect(g, s, "approved", "approved")
		}
		pending = nil
		prev = s
	}
	arrive := func(stepName string, s *shape) {
		for _, j := range jumps[stepName] {
			f := wf.connect(j.from, s, j.label, j.condition)
			f.language = expressionLanguage
			if j.condition == "" {
				f.language = ""
			}
			if j.around {
				f.way, f.line = above, row-taskH/2-skipBase-lineGap*skipLine
				skipLine++
			}
			if j.otherwise {
				wf.defaults[j.from.id] = f.id
			}
		}
		delete(jumps, stepName)
	}
	for i, raw := range steps {
		st := obj(raw)
		stepName := text(st["name"])
		kind := text(st["kind"])
		ptr := fmt.Sprintf("%s/steps/%d", wf.ptr, i)
		task := &shape{id: "step-" + stepName, name: stepName, ptr: ptr, step: st, h: taskH}
		switch kind {
		case "approval", "task":
			task.kind = "userTask"
			key := "approvers"
			if kind == "task" {
				key = "performers"
			}
			var roles []string
			for _, r := range list(st[key]) {
				role := text(r)
				roles = append(roles, role)
				useRole(role)
			}
			task.sub = strings.Join(roles, ", ")
			if len(roles) > 0 {
				task.lane = laneOf[roles[0]]
			}
		case "decision":
			task.kind, task.w, task.h = "exclusiveGateway", gateSize, gateSize
		case "wait":
			switch {
			case st["message"] != nil:
				task.kind, task.sub = "receiveTask", text(st["message"])
				found := false
				for _, m := range wf.messages {
					found = found || m == task.sub
				}
				if !found {
					wf.messages = append(wf.messages, task.sub)
				}
			case st["at"] != nil:
				task.kind, task.event, task.sub, task.w, task.h = "intermediateCatchEvent", "timeDate", text(st["at"]), eventSize, eventSize
			default:
				task.kind, task.event, task.sub, task.w, task.h = "intermediateCatchEvent", "timeDuration", text(st["after"]), eventSize, eventSize
			}
		default:
			task.kind = "serviceTask"
			task.sub = text(st["operation"])
			useOp(task.sub)
		}
		if task.w == 0 {
			task.w = max(taskMin, grid4(max(width(task.name, nameW), width(task.sub, subW))+24))
		}
		// Room for a name that is wider than its shape.
		switch task.kind {
		case "exclusiveGateway": // above on the left, clear of the shape before
			x = max(x, x-gap+grid4(width(task.name, nameW)+16))
		case "intermediateCatchEvent":
			if task.aside = fromBelow[stepName]; !task.aside {
				x += overhang(task.name, task.sub)
			}
		}
		// A flow into another row turns down midway between the two shapes:
		// the turn stays 8 clear of the texts under the shape before.
		if prev != nil && centre[task.lane] != prev.cy() {
			for _, c := range wf.captions(prev) {
				x = max(x, grid4(2*(c.box.x1+8)-prev.right()))
			}
		}
		task.x, task.y = x, centre[task.lane]-task.h/2
		wf.shapes = append(wf.shapes, task)
		byStep[stepName] = task
		next(task)
		arrive(stepName, task)
		x = task.right() + gap
		if task.kind == "intermediateCatchEvent" {
			x += overhang(task.name, task.sub)
			if task.aside { // the whole text is on the right
				x = max(x, task.right()+asideGap+grid4(max(width(task.name, nameW), width(task.sub, subW))+16))
			}
		}
		switch {
		case kind == "decision":
			prev = nil
			for _, b := range list(st["branches"]) {
				br := obj(b)
				label, cond, otherwise := text(br["when"]), text(br["when"]), br["otherwise"] != nil
				if otherwise {
					label = "otherwise"
				}
				x = max(x, task.right()+grid4(width(label, labelW)+24)) // a label fits before the next shape
				if end := text(br["end"]); end != "" {
					if end == "approved" {
						toDone = append(toDone, jump{from: task, label: label, condition: cond, otherwise: otherwise, around: i+1 < len(steps)})
						continue
					}
					toEnd = append(toEnd, struct {
						from       *shape
						end, label string
						condition  string
						otherwise  bool
					}{task, end, label, cond, otherwise})
					continue
				}
				to := text(br["to"])
				jumps[to] = append(jumps[to], jump{from: task, label: label, condition: cond, otherwise: otherwise, around: names[to] != i+1})
			}
			continue
		case kind == "wait" && st["message"] != nil && st["deadline"] != nil, kind == "task" && st["deadline"] != nil, kind == "approval":
			t := &shape{id: "deadline-" + stepName, kind: "boundaryEvent", event: "timer", name: text(st["deadline"]), ptr: ptr + "/deadline",
				attached: task.id, step: st, lane: task.lane, w: eventSize, h: eventSize}
			t.x, t.y = task.right()-eventSize-12, task.bottom()-eventSize/2
			wf.shapes = append(wf.shapes, t)
			timers = append(timers, timer{t, st})
		case kind == "operation":
			if comp := text(st["compensatedBy"]); comp != "" {
				c := &shape{id: "compensation-" + stepName, kind: "boundaryEvent", event: "compensate", name: "undo", ptr: ptr + "/compensatedBy",
					attached: task.id, step: st, w: eventSize, h: eventSize}
				c.x, c.y = task.right()-eventSize-12, task.y-eventSize/2
				undo := &shape{id: "undo-" + stepName, kind: "serviceTask", forCompensation: true, name: "undo " + stepName, sub: comp,
					ptr: ptr + "/compensatedBy", step: st, h: taskH}
				undo.w = task.w
				undo.x, undo.y = task.x, sys.y+laneTop
				useOp(comp)
				wf.shapes = append(wf.shapes, c, undo)
				a := &flow{id: "association-" + stepName, source: c.id, target: undo.id,
					points: [][2]int{{c.cx(), c.y}, {c.cx(), undo.bottom()}}}
				wf.associations = append(wf.associations, a)
			}
			if st["onFailure"] != nil {
				e := &shape{id: "failure-" + stepName, kind: "boundaryEvent", event: "error", name: "fails", ptr: ptr + "/onFailure",
					attached: task.id, step: st, w: eventSize, h: eventSize}
				e.x, e.y = task.x+12, task.bottom()-eventSize/2
				wf.shapes = append(wf.shapes, e)
				failures = append(failures, timer{e, st})
			}
		}
		if kind != "approval" {
			continue
		}
		g := &shape{id: "decision-" + stepName, kind: "exclusiveGateway", name: "approved?", ptr: ptr, step: st, w: gateSize, h: gateSize}
		g.x, g.y = x, row-gateSize/2
		wf.shapes = append(wf.shapes, g)
		next(g)
		prev = nil
		pending = []*shape{g}
		x = g.right() + gap
	}
	x += spreadRoom(max(intoRefused, intoFailed))
	done := &shape{id: "end-done", kind: "endEvent", name: "done", ptr: wf.ptr, w: eventSize, h: eventSize}
	done.x, done.y = x, row-eventSize/2
	wf.shapes = append(wf.shapes, done)
	next(done)
	for _, j := range toDone {
		f := wf.connect(j.from, done, j.label, j.condition)
		if j.condition != "" {
			f.language = expressionLanguage
		}
		if j.around {
			f.way, f.line = above, row-taskH/2-skipBase-lineGap*skipLine
			skipLine++
		}
		if j.otherwise {
			wf.defaults[j.from.id] = f.id
		}
	}

	last := wf.lanes[len(wf.lanes)-1]
	wf.height = last.y + last.h + laneX
	ends := map[string]*shape{}
	if refusedUsed {
		refused := &shape{id: "end-refused", kind: "endEvent", name: "refused", ptr: wf.ptr, w: eventSize, h: eventSize}
		refused.x, refused.y = done.x, refusedY-eventSize/2
		wf.shapes = append(wf.shapes, refused)
		ends["refused"] = refused
	}
	if failedUsed {
		failed := &shape{id: "end-failed", kind: "endEvent", name: "failed", ptr: wf.ptr, w: eventSize, h: eventSize}
		failed.x, failed.y = done.x, failedY-eventSize/2
		wf.shapes = append(wf.shapes, failed)
		ends["failed"] = failed
	}
	// Each approval gateway's refusal goes down to the line of the refused
	// end, and is the gateway's default flow.
	for _, s := range wf.shapes {
		if s.kind == "exclusiveGateway" && s.step != nil && text(s.step["kind"]) == "approval" {
			refused := ends["refused"]
			f := wf.connect(s, refused, "refused", "")
			f.way = intoEnd
			wf.defaults[s.id] = f.id
		}
	}
	// A decision's branch that ends the request goes down to the line of
	// its end.
	for _, e := range toEnd {
		end := ends[e.end]
		f := wf.connect(e.from, end, e.label, e.condition)
		if e.condition != "" {
			f.language = expressionLanguage
		}
		f.way = intoEnd
		if e.otherwise {
			wf.defaults[e.from.id] = f.id
		}
	}
	// A timer's or a failure's flow goes down to a line along the bottom of
	// its lane, one line per flow, and along it to the step it goes on at,
	// or up the right of an end and into it. The first event of a lane has
	// the lowest line, so the flows after it start above it and do not
	// cross it.
	events := append(append([]timer{}, timers...), failures...)
	fromRight := slices.Clone(events)
	slices.SortStableFunc(fromRight, func(a, b timer) int { return b.t.cx() - a.t.cx() })
	lines := map[*shape]int{}
	taken := map[int]int{} // by lane
	for _, ev := range fromRight {
		first := sysLineY
		if ev.t.lane != 0 {
			first = centre[ev.t.lane] + taskH/2 + eventSize/2 + lineGap
		}
		lines[ev.t] = first + lineGap*taken[ev.t.lane]
		taken[ev.t.lane]++
	}
	for _, ev := range events {
		t, y := ev.t, lines[ev.t]
		label, to, end := "after "+t.name, "", "refused"
		if t.event == "error" {
			label, to, end = "fails", text(obj(ev.step["onFailure"])["to"]), "failed"
		} else if text(ev.step["onDeadline"]) == "escalate" {
			to = text(ev.step["escalateTo"])
		}
		target, how := byStep[to], below
		if target == nil {
			target, how = ends[end], round
		}
		if target == nil {
			// A target a question still holds open, with no end of its
			// kind drawn: the event is drawn with no flow.
			continue
		}
		f := wf.connect(t, target, label, "")
		f.way, f.line = how, y
	}
	wf.route()
	wf.width = grid4(wf.rightmost() + margin)
	return wf
}

// overhang is the room a shape needs on each side for the texts written
// under it, beyond what the gap gives.
func overhang(name, sub string) int {
	return max(0, grid4(max(width(name, nameW), width(sub, subW))/2-eventSize/2-gap/2+8))
}

// rightmost is the x of the last thing drawn.
func (wf *workflow) rightmost() int {
	x := 0
	for _, s := range wf.shapes {
		x = max(x, s.right())
	}
	for _, f := range wf.flows {
		for _, p := range f.points {
			x = max(x, p[0])
		}
	}
	return x
}

// connect adds a flow from one shape to another, which the router takes
// across to the target unless the caller sets another way.
func (wf *workflow) connect(from, to *shape, label, condition string) *flow {
	f := &flow{id: fmt.Sprintf("flow-%d", len(wf.flows)+1), source: from.id, target: to.id, label: label, condition: condition}
	wf.flows = append(wf.flows, f)
	return f
}

// operationPointers maps each operationId to its operation's pointer.
func operationPointers(spec map[string]any) map[string]string {
	out := map[string]string{}
	paths := obj(spec["paths"])
	for _, p := range sortedKeys(paths) {
		item := obj(paths[p])
		for _, m := range sortedKeys(item) {
			if id := text(obj(item[m])["operationId"]); id != "" {
				out[id] = "/paths/" + escape(p) + "/" + m
			}
		}
	}
	return out
}

// escape writes a key as a JSON pointer token (RFC 6901).
func escape(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}
