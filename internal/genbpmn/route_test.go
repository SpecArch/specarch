package genbpmn

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/diagram"
)

// stress is a workflow with more of everything than the cases: a decision
// of six branches into every end and over steps, four approvals in three
// lanes, deadlines that refuse and escalate, and failures that end the
// request or go on at a step.
const stress = `
info: { title: Desk }
workflows:
  busy:
    trigger: ask
    steps:
      - name: route
        kind: decision
        branches:
          - { when: "a > 100", to: first }
          - { when: "a == 0", end: refused }
          - { when: "a < 0", end: failed }
          - { when: "a == 1", end: approved }
          - { when: "a == 2", to: take }
          - { otherwise: true, to: second }
      - { name: first, kind: approval, approvers: [lead], deadline: P1D, onDeadline: refuse }
      - { name: second, kind: approval, approvers: [manager, lead], deadline: P2D, onDeadline: refuse }
      - name: sort
        kind: decision
        branches:
          - { when: "b == 1", end: refused }
          - { when: "b == 2", end: failed }
          - { otherwise: true, to: take }
      - { name: take, kind: task, performers: [clerk], deadline: P1D, onDeadline: escalate, escalateTo: third }
      - { name: third, kind: approval, approvers: [manager], deadline: P3D, onDeadline: refuse }
      - { name: hold, kind: operation, operation: holdFunds, compensatedBy: releaseFunds, onFailure: { end: failed } }
      - { name: pay, kind: operation, operation: pay, onFailure: { to: wait } }
      - { name: fourth, kind: approval, approvers: [clerk], deadline: PT4H, onDeadline: refuse }
      - { name: wait, kind: wait, after: PT1H }
`

// drawings are the workflows of every bpmn case and the stress workflow.
func drawings(t *testing.T) []*workflow {
	t.Helper()
	var out []*workflow
	files, err := filepath.Glob(filepath.Join(cases, "generate-bpmn*", "project", "specarch.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no bpmn case found: %v", err)
	}
	add := func(spec map[string]any) {
		ws := obj(spec["workflows"])
		for _, name := range sortedKeys(ws) {
			out = append(out, layout(spec, name, obj(ws[name])))
		}
	}
	for _, f := range files {
		add(load(t, f))
	}
	var spec map[string]any
	if err := yaml.Unmarshal([]byte(stress), &spec); err != nil {
		t.Fatal(err)
	}
	add(spec)
	return out
}

// pieces are the pieces of a route, each from one point to the next.
func pieces(f *flow) [][2][2]int {
	var out [][2][2]int
	for i := 0; i+1 < len(f.points); i++ {
		out = append(out, [2][2]int{f.points[i], f.points[i+1]})
	}
	return out
}

// box is the rectangle a piece covers.
func box(p [2][2]int) rect {
	return rect{min(p[0][0], p[1][0]), min(p[0][1], p[1][1]), max(p[0][0], p[1][0]), max(p[0][1], p[1][1])}
}

// inside says whether the piece runs through the inside of r, past its
// outline.
func inside(p [2][2]int, r rect) bool {
	b := box(p)
	if b.x0 == b.x1 {
		return b.x0 > r.x0 && b.x0 < r.x1 && b.y0 < r.y1 && b.y1 > r.y0
	}
	return b.y0 > r.y0 && b.y0 < r.y1 && b.x0 < r.x1 && b.x1 > r.x0
}

// The router's rules (docs/diagram-style.md, points 5, 6 and 7): the shapes
// on the grid of 4, every piece upright or level, no two flows on one
// track, no port nearer than 8 to a corner of a task, no flow behind a
// shape or a text, a hop at each crossing with room
// beside it, and each label's mask clear of the shapes, the texts, the
// lines and the other masks.
func TestRouterRules(t *testing.T) {
	for _, wf := range drawings(t) {
		name := wf.name
		for _, s := range wf.shapes {
			if s.x%4 != 0 || s.y%4 != 0 || s.w%4 != 0 || s.h%4 != 0 {
				t.Errorf("%s: %s is at %d,%d, %dx%d, off the grid of 4", name, s.id, s.x, s.y, s.w, s.h)
			}
		}
		for _, s := range wf.shapes {
			for _, c := range wf.captions(s) {
				if c.box.x0 < laneX+4 || c.box.x1 > wf.width-laneX-4 {
					t.Errorf("%s: the text %q of %s is at %d to %d, outside its lane %s", name, c.text.S, s.id, c.box.x0, c.box.x1, wf.lanes[s.lane].id)
				}
			}
		}
		all := wf.drawn()
		for _, f := range all {
			for _, p := range pieces(f) {
				if p[0][0] != p[1][0] && p[0][1] != p[1][1] {
					t.Errorf("%s: %s has a diagonal piece %v", name, f.id, p)
				}
			}
		}
		for i, a := range all {
			for _, b := range all[i+1:] {
				for _, p := range pieces(a) {
					for _, q := range pieces(b) {
						pb, qb := box(p), box(q)
						level := pb.y0 == pb.y1 && qb.y0 == qb.y1 && pb.y0 == qb.y0 && min(pb.x1, qb.x1) > max(pb.x0, qb.x0)
						upright := pb.x0 == pb.x1 && qb.x0 == qb.x1 && pb.x0 == qb.x0 && min(pb.y1, qb.y1) > max(pb.y0, qb.y0)
						if level || upright {
							t.Errorf("%s: %s and %s share the track %v", name, a.id, b.id, pb)
						}
					}
				}
			}
		}
		for _, f := range all {
			for _, s := range wf.shapes {
				if s.id == f.source || s.id == f.target {
					continue
				}
				r := rect{s.x, s.y, s.right(), s.bottom()}
				for _, p := range pieces(f) {
					if inside(p, r) {
						t.Errorf("%s: %s runs behind %s", name, f.id, s.id)
					}
				}
			}
			for _, s := range wf.shapes {
				for _, c := range wf.captions(s) {
					for _, p := range pieces(f) {
						if box(p).meets(c.box) || inside(p, c.box) {
							t.Errorf("%s: %s runs through the text %q of %s", name, f.id, c.text.S, s.id)
						}
					}
				}
			}
		}
		for i, a := range all {
			for _, b := range all[i+1:] {
				for _, p := range pieces(a) {
					for _, q := range pieces(b) {
						c, ok := crossing(p[0], p[1], q[0], q[1])
						if ok && !slices.Contains(a.hops, c) && !slices.Contains(b.hops, c) {
							t.Errorf("%s: %s and %s cross at %v with no hop", name, a.id, b.id, c)
						}
					}
				}
			}
		}
		ends := 0
		for _, f := range all {
			for _, end := range []struct {
				id string
				p  [2]int
			}{{f.source, f.points[0]}, {f.target, f.points[len(f.points)-1]}} {
				i := slices.IndexFunc(wf.shapes, func(s *shape) bool { return s.id == end.id })
				if i < 0 || inset(wf.shapes[i], 12) != 0 {
					continue
				}
				s, x, y := wf.shapes[i], end.p[0], end.p[1]
				var gap int
				switch {
				case y == s.y || y == s.bottom():
					gap = min(x-s.x, s.right()-x)
				case x == s.x || x == s.right():
					gap = min(y-s.y, s.bottom()-y)
				default:
					t.Errorf("%s: %s ends at %v, off the edge of %s", name, f.id, end.p, s.id)
					continue
				}
				ends++
				if gap < 8 {
					t.Errorf("%s: the port of %s on %s at %v is %d from a corner, under 8", name, f.id, s.id, end.p, gap)
				}
			}
		}
		if ends == 0 {
			t.Errorf("%s: no flow ends on a task, so the ports were not checked", name)
		}
		const clear = int(diagram.TurnRadius + diagram.HopRadius)
		for _, f := range all {
			for _, h := range f.hops {
				dist := func(p [2]int) int { return max(p[0]-h[0], h[0]-p[0]) + max(p[1]-h[1], h[1]-p[1]) }
				for _, p := range f.points {
					if dist(p) < clear {
						t.Errorf("%s: the hop of %s at %v is %d from the turn or end %v, under %d", name, f.id, h, dist(p), p, clear)
					}
				}
				for _, o := range f.hops {
					if o != h && dist(o) < int(2*diagram.HopRadius) {
						t.Errorf("%s: the hops of %s at %v and %v overlap", name, f.id, h, o)
					}
				}
			}
		}
		taken := wf.taken()
		var masks []rect
		for _, f := range wf.flows {
			if f.label == "" {
				continue
			}
			if f.mask == nil {
				t.Errorf("%s: the label %q of %s has no place", name, f.label, f.id)
				continue
			}
			m := *f.mask
			for _, r := range append(slices.Clone(taken), masks...) {
				if m.meets(r) {
					t.Errorf("%s: the label %q of %s covers %v", name, f.label, f.id, r)
					break
				}
			}
			masks = append(masks, m)
		}
	}
}

// Every text of the workflow SVG keeps 4.5:1 on what is under it, and
// every line and mark 3:1, in the light and the dark skin, as the file is
// written (docs/diagram-style.md, point 1).
func TestSVGKeepsItsContrast(t *testing.T) {
	for _, wf := range drawings(t) {
		svg := wf.svg("header", "Draft")
		for _, s := range []diagram.Skin{diagram.Light, diagram.Dark} {
			found, err := diagram.ContrastFindings(svg, s)
			if err != nil {
				t.Fatalf("%s: %v", wf.name, err)
			}
			for _, f := range found {
				t.Errorf("%s: %s", wf.name, f)
			}
		}
	}
}

// The checker finds a text under its contrast: soft on a card in the dark
// skin is 3.92:1.
func TestContrastCheckerFindsSoftOnCard(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><rect class="fill-card" x="0" y="0" width="100" height="40"/>` +
		`<text class="fill-soft" x="10" y="20" font-size="9">sub</text><text class="fill-muted" x="10" y="30" font-size="9">sub</text></svg>`
	found, err := diagram.ContrastFindings(svg, diagram.Dark)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || !strings.Contains(found[0], "in soft is 3.92:1") {
		t.Errorf("found %v, want the soft text alone, at 3.92:1", found)
	}
}
