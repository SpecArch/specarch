package diagram

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// connectorProblems checks a laid-out graph against the connector rules
// of docs/diagram-style.md point 5 and names each break: a diagonal
// piece (rule 1), two edges on one line or two tracks nearer than 12
// (rule 3), ports out of the order of where their edges go, a port nearer
// than 8 units to a corner of a straight side, and a port on a round or
// pointed side off its outline or outside its middle half (rule 4), a
// piece through a node (rule 5), a mask on a node or on a line (rule 6), a
// mask nearer than 6 to its own line (rule 2), and a cardinality text on
// a line.
func connectorProblems(d *Diagram, g *Drawing, dir string) []string {
	nodeOf := map[string]*Node{}
	for _, n := range d.Nodes {
		nodeOf[n.ID] = n
	}
	var out []string
	boxOf := map[string]Box{}
	for _, b := range g.Boxes {
		boxOf[b.ID] = b
	}
	type seg struct {
		route, at int
		a, b      Point
	}
	var segs []seg
	for ri, r := range g.routes {
		name := r.from + "->" + r.to
		for i := 0; i+1 < len(r.pts); i++ {
			a, b := r.pts[i], r.pts[i+1]
			if a.X != b.X && a.Y != b.Y {
				out = append(out, fmt.Sprintf("%s: diagonal piece %v to %v", name, a, b))
			}
			segs = append(segs, seg{ri, i, a, b})
		}
		for k, at := range []int{0, len(r.pts) - 1} {
			id := r.from
			if k == 1 {
				id = r.to
			}
			b, p := boxOf[id], r.pts[at]
			if !r.boxLike[k] {
				// A round or pointed side: the port is on the outline and
				// over the middle half of the side.
				q := r.pts[1]
				if k == 1 {
					q = r.pts[len(r.pts)-2]
				}
				across := p.Y == q.Y
				c, lo, length, pm, cm := p.X, b.X, b.W, p.Y, b.Y+b.H/2
				if across {
					c, lo, length, pm, cm = p.Y, b.Y, b.H, p.X, b.X+b.W/2
				}
				if c < lo+length/4-0.5 || c > lo+length*3/4+0.5 {
					out = append(out, fmt.Sprintf("%s: the port %v on the round side of %s is outside its middle half", name, p, id))
				}
				side := 1
				if pm < cm {
					side = -1
				}
				v := &vertex{n: nodeOf[id], w: b.W, h: b.H}
				if o := outline(v, across, b.X+b.W/2, b.Y+b.H/2, side, c); math.Abs(o-pm) > 1 {
					out = append(out, fmt.Sprintf("%s: the port %v is %.1f off the outline of %s", name, p, math.Abs(o-pm), id))
				}
				continue
			}
			var along, length float64
			switch {
			case near(p.Y, b.Y) || near(p.Y, b.Y+b.H):
				along, length = p.X-b.X, b.W
			case near(p.X, b.X) || near(p.X, b.X+b.W):
				along, length = p.Y-b.Y, b.H
			default:
				out = append(out, fmt.Sprintf("%s: the port %v is not on a side of %s %+v", name, p, id, b))
				continue
			}
			if along < portEdge-0.01 || length-along < portEdge-0.01 {
				out = append(out, fmt.Sprintf("%s: the port %v is %.1f from a corner of %s", name, p, math.Min(along, length-along), id))
			}
		}
	}
	lo := func(a, b float64) float64 { return math.Min(a, b) }
	hi := func(a, b float64) float64 { return math.Max(a, b) }
	for i, s := range segs {
		for _, t := range segs[i+1:] {
			if s.route == t.route {
				continue
			}
			sv, tv := s.a.X == s.b.X, t.a.X == t.b.X
			if sv && tv && near(s.a.X, t.a.X) && hi(lo(s.a.Y, s.b.Y), lo(t.a.Y, t.b.Y))+0.5 < lo(hi(s.a.Y, s.b.Y), hi(t.a.Y, t.b.Y)) ||
				!sv && !tv && near(s.a.Y, t.a.Y) && hi(lo(s.a.X, s.b.X), lo(t.a.X, t.b.X))+0.5 < lo(hi(s.a.X, s.b.X), hi(t.a.X, t.b.X)) {
				out = append(out, fmt.Sprintf("%s->%s and %s->%s share a line: %v-%v and %v-%v",
					g.routes[s.route].from, g.routes[s.route].to, g.routes[t.route].from, g.routes[t.route].to, s.a, s.b, t.a, t.b))
			}
		}
	}
	// Rule 3: two tracks, the pieces of two edges that run along a channel
	// (horizontal down, vertical across) between their first and last
	// piece, stand 12 apart where they run side by side. The pieces that
	// run through a rank are not tracks: they stand where their ports and
	// points stand, and two of them may be less than 12 apart for a few
	// units next to a channel.
	track := func(s seg) bool {
		return s.at > 0 && s.at+2 < len(g.routes[s.route].pts) && (s.a.X == s.b.X) == (dir == "LR")
	}
	for i, s := range segs {
		if !track(s) {
			continue
		}
		for _, t := range segs[i+1:] {
			if s.route == t.route || !track(t) {
				continue
			}
			sv, tv := s.a.X == s.b.X, t.a.X == t.b.X
			var gap float64
			switch {
			case sv && tv && hi(lo(s.a.Y, s.b.Y), lo(t.a.Y, t.b.Y))+0.5 < lo(hi(s.a.Y, s.b.Y), hi(t.a.Y, t.b.Y)):
				gap = math.Abs(s.a.X - t.a.X)
			case !sv && !tv && hi(lo(s.a.X, s.b.X), lo(t.a.X, t.b.X))+0.5 < lo(hi(s.a.X, s.b.X), hi(t.a.X, t.b.X)):
				gap = math.Abs(s.a.Y - t.a.Y)
			default:
				continue
			}
			if gap > 0.5 && gap < trackGap-0.5 {
				out = append(out, fmt.Sprintf("the tracks of %s->%s and %s->%s are %.1f apart: %v-%v and %v-%v",
					g.routes[s.route].from, g.routes[s.route].to, g.routes[t.route].from, g.routes[t.route].to, gap, s.a, s.b, t.a, t.b))
			}
		}
	}
	// Rule 4: the ports of one side of a node are in the order of where
	// their edges meet the rank beside it, so their lines do not cross
	// near the node.
	type end struct {
		port, next float64
		name       string
	}
	sides := map[string][]end{}
	for _, r := range g.routes {
		if r.from == r.to || len(r.pts) < 2 {
			continue
		}
		n := len(r.pts)
		for k := 0; k < 2; k++ {
			id, p, q := r.from, r.pts[0], r.pts[1]
			if k == 1 {
				id, p, q = r.to, r.pts[n-1], r.pts[n-2]
			}
			b := boxOf[id]
			key, port := fmt.Sprintf("%s x%v", id, p.X > b.X+b.W/2), p.Y
			if p.X == q.X {
				key, port = fmt.Sprintf("%s y%v", id, p.Y > b.Y+b.H/2), p.X
			}
			sides[key] = append(sides[key], end{port, r.next[k], r.from + "->" + r.to})
		}
	}
	for key, ends := range sides {
		for i, a := range ends {
			for _, b := range ends[i+1:] {
				if (a.port-b.port)*(a.next-b.next) < -0.25 {
					out = append(out, fmt.Sprintf("%s: the ports of %s and %s are out of the order of where they go", key, a.name, b.name))
				}
			}
		}
	}
	inside := func(x0, y0, x1, y1 float64, s seg) bool {
		return lo(s.a.X, s.b.X) < x1-0.5 && hi(s.a.X, s.b.X) > x0+0.5 && lo(s.a.Y, s.b.Y) < y1-0.5 && hi(s.a.Y, s.b.Y) > y0+0.5
	}
	for _, s := range segs {
		r := g.routes[s.route]
		last := s.at+2 == len(r.pts)
		for _, b := range g.Boxes {
			own := b.ID == r.from || b.ID == r.to
			if own && (s.at == 0 || last) {
				continue
			}
			if inside(b.X, b.Y, b.X+b.W, b.Y+b.H, s) {
				out = append(out, fmt.Sprintf("%s->%s runs through %s: %v-%v", r.from, r.to, b.ID, s.a, s.b))
			}
		}
	}
	for _, r := range g.routes {
		x, y, w, h := r.mask[0], r.mask[1], r.mask[2], r.mask[3]
		if w == 0 {
			continue
		}
		for _, b := range g.Boxes {
			if x < b.X+b.W && b.X < x+w && y < b.Y+b.H && b.Y < y+h {
				out = append(out, fmt.Sprintf("the label of %s->%s lies on %s", r.from, r.to, b.ID))
			}
		}
		for _, s := range segs {
			if inside(x, y, x+w, y+h, s) {
				o := g.routes[s.route]
				out = append(out, fmt.Sprintf("the label of %s->%s lies on the line of %s->%s", r.from, r.to, o.from, o.to))
			}
		}
		// Rule 2: the mask stands maskGap clear of its own line.
		for i := 0; i+1 < len(r.pts); i++ {
			a, b := r.pts[i], r.pts[i+1]
			dx := hi(0, hi(lo(a.X, b.X)-(x+w), x-hi(a.X, b.X)))
			dy := hi(0, hi(lo(a.Y, b.Y)-(y+h), y-hi(a.Y, b.Y)))
			if gap := math.Hypot(dx, dy); gap < maskGap-0.5 {
				out = append(out, fmt.Sprintf("the label of %s->%s is %.1f from its own line, less than %v", r.from, r.to, gap, maskGap))
			}
		}
	}
	// A cardinality text lies on no line.
	if d.Kind == Entity {
		for _, t := range g.Texts {
			if t.Type != ArrowLabel || cardinalityText(cardOf(t.S)) == "" {
				continue
			}
			w := tracked(approx, t.S, t.Size, t.Type, t.Track)
			for _, s := range segs {
				if inside(t.X, t.Y-t.Size*0.8, t.X+w, t.Y+t.Size*0.25, s) {
					o := g.routes[s.route]
					out = append(out, fmt.Sprintf("the cardinality %q at %.0f,%.0f lies on the line of %s->%s", t.S, t.X, t.Y, o.from, o.to))
				}
			}
		}
	}
	return out
}

// cardOf is the Mermaid cardinality a cardinality text stands for.
func cardOf(text string) string {
	for _, c := range []string{"||", "|o", "}|", "}o"} {
		if cardinalityText(c) == text {
			return c
		}
	}
	return ""
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.5 }

// minTurn is the least radius of a turn where there is no room for
// TurnRadius (docs/diagram-style.md, point 5, rule 1).
const minTurn = 6.0

// jogs names each piece between two turns that is shorter than 2*minTurn:
// each turn takes half of it, so a shorter one leaves a turn less than
// minTurn, a small jog.
func jogs(g *Drawing) []string {
	var out []string
	for _, r := range g.routes {
		for i := 1; i+2 < len(r.pts); i++ {
			a, b := r.pts[i], r.pts[i+1]
			if l := math.Abs(a.X-b.X) + math.Abs(a.Y-b.Y); l < 2*minTurn-0.01 {
				out = append(out, fmt.Sprintf("%s->%s: a jog of %.1f between two turns at %v-%v", r.from, r.to, l, a, b))
			}
		}
	}
	return out
}

// jogCeiling is how many small jogs the layout still draws over every
// generated block, down and across. Each stands where a node is too
// narrow for a port to meet the line of the point beside it (a box of one
// short word, a point kept gapDummy from its neighbour). The count may
// fall, never rise.
const jogCeiling = 131

// TestTurnsHaveRoom holds rule 1 of point 5: a turn has a radius of 8, or
// 6 where there is no room. The diagrams below, whose nodes leave room,
// draw no small jog: a start dot's centre off the grid, points a few units
// apart, and ports spread on one side. Over every generated block the
// jogs that remain stay at most jogCeiling, each logged.
func TestTurnsHaveRoom(t *testing.T) {
	for name, src := range map[string]string{
		"start dot":     "stateDiagram-v2\n  [*] --> Draft\n  Draft --> Submitted: submit\n  Submitted --> Approved: approve\n  Approved --> [*]\n",
		"labels across": "flowchart LR\n  A[Start request] --> B{Valid?}\n  B -->|yes| C[Store record]\n  B -->|no| D[Reject with reason]\n  C --> E[(Database)]\n  C --> F[Notify user]\n",
		"entities":      "erDiagram\n  CUSTOMER ||--o{ LOAN : holds\n  LOAN ||--|{ PAYMENT : receives\n  LOAN }o--|| PRODUCT : of\n  CUSTOMER |o--o| ADDRESS : lives\n",
	} {
		d, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, dir := range []string{"TD", "LR"} {
			for _, j := range jogs(d.graph(approx, dir, Fit{})) {
				t.Errorf("%s (%s): %s", name, dir, j)
			}
		}
	}
	n := 0
	eachBlock(t, func(p, src string) {
		d, err := Parse(src)
		if err != nil || d.Kind == Sequence {
			return
		}
		for _, dir := range []string{"TD", "LR"} {
			for _, j := range jogs(d.graph(approx, dir, Fit{Width: 640, Height: 933})) {
				t.Logf("%s (%s): %s", p, dir, j)
				n++
			}
		}
	})
	if n > jogCeiling {
		t.Errorf("%d small jogs over every block, more than %d", n, jogCeiling)
	}
}

// nearCrossings names each place where two edges of one side of a node
// cross within three pieces of their ports. Rule 4 orders the ports by
// where each edge meets the rank beside the node (connectorProblems
// checks that order); an edge that turns again after that rank, past a
// label's point, can still cross its neighbour there when the order of
// the ranks puts their far ends the other way round.
func nearCrossings(g *Drawing) []string {
	boxOf := map[string]Box{}
	for _, b := range g.Boxes {
		boxOf[b.ID] = b
	}
	type end struct {
		pts  []Point
		name string
	}
	sides := map[string][]end{}
	var keys []string
	for _, r := range g.routes {
		if r.from == r.to || len(r.pts) < 2 {
			continue
		}
		n := len(r.pts)
		for k := 0; k < 2; k++ {
			id, near := r.from, append([]Point(nil), r.pts[:min(4, n)]...)
			if k == 1 {
				id, near = r.to, nil
				for i := n - 1; i >= max(n-4, 0); i-- {
					near = append(near, r.pts[i])
				}
			}
			b, p, q := boxOf[id], near[0], near[1]
			key := fmt.Sprintf("%s x%v", id, p.X > b.X+b.W/2)
			if p.X == q.X {
				key = fmt.Sprintf("%s y%v", id, p.Y > b.Y+b.H/2)
			}
			if _, ok := sides[key]; !ok {
				keys = append(keys, key)
			}
			sides[key] = append(sides[key], end{near, r.from + "->" + r.to})
		}
	}
	cross := func(a, b, c, d Point) bool {
		if a.X == b.X && c.Y == d.Y {
			a, b, c, d = c, d, a, b
		}
		if a.Y != b.Y || c.X != d.X {
			return false
		}
		return c.X > math.Min(a.X, b.X)+0.5 && c.X < math.Max(a.X, b.X)-0.5 && a.Y > math.Min(c.Y, d.Y)+0.5 && a.Y < math.Max(c.Y, d.Y)-0.5
	}
	var out []string
	for _, key := range keys {
		ends := sides[key]
		for i, e := range ends {
			for _, f := range ends[i+1:] {
				met := false
				for x := 0; x+1 < len(e.pts) && !met; x++ {
					for y := 0; y+1 < len(f.pts) && !met; y++ {
						met = cross(e.pts[x], e.pts[x+1], f.pts[y], f.pts[y+1])
					}
				}
				if met {
					out = append(out, fmt.Sprintf("%s: %s and %s cross within three pieces of their ports", key, e.name, f.name))
				}
			}
		}
	}
	return out
}

// nearCrossingCeiling is how many such crossings the layout still draws
// over every generated block, down and across. Each stands in a dense
// graph (the package graph of docs/techspec.md, the context graph of
// spec/specarch.md) where an edge turns again after a label's point. The
// count may fall, never rise.
const nearCrossingCeiling = 43

// TestPortCrossingsNearNodes holds the aim of rule 4, that the lines of
// one side do not cross near the node: none on the pressure diagrams, and
// at most nearCrossingCeiling over every generated block, each logged.
func TestPortCrossingsNearNodes(t *testing.T) {
	for name, src := range pressure {
		d, _ := Parse(src)
		for _, dir := range []string{"TD", "LR"} {
			for _, c := range nearCrossings(d.graph(approx, dir, Fit{})) {
				t.Errorf("%s (%s): %s", name, dir, c)
			}
		}
	}
	n := 0
	eachBlock(t, func(p, src string) {
		d, err := Parse(src)
		if err != nil || d.Kind == Sequence {
			return
		}
		for _, dir := range []string{"TD", "LR"} {
			for _, c := range nearCrossings(d.graph(approx, dir, Fit{Width: 640, Height: 933})) {
				t.Logf("%s (%s): %s", p, dir, c)
				n++
			}
		}
	})
	if n > nearCrossingCeiling {
		t.Errorf("%d crossings near a node over every block, more than %d", n, nearCrossingCeiling)
	}
}

// TestConnectorRules lays out every flowchart, state diagram and entity
// diagram of the repository across and down, and holds each to the
// connector rules (docs/diagram-style.md, point 5; build item 3): no
// diagonal piece, no shared track, no edge through a node, no mask on a
// node or a line, and no port nearer than 8 units to a corner.
func TestConnectorRules(t *testing.T) {
	graphs := 0
	eachBlock(t, func(p, src string) {
		d, err := Parse(src)
		if err != nil || d.Kind == Sequence {
			return
		}
		graphs++
		for _, dir := range []string{"TD", "LR"} {
			g := d.graph(approx, dir, Fit{Width: 640, Height: 933})
			for _, problem := range connectorProblems(d, g, dir) {
				t.Errorf("%s (%s): %s", p, dir, problem)
			}
		}
	})
	if graphs < 50 {
		t.Fatalf("only %d graphs checked", graphs)
	}
}

// pressure is the diagrams where the layout is pressed.
var pressure = map[string]string{
	"crossings":        "flowchart TD\n  a --> d\n  a --> e\n  b --> c\n  b --> e\n  c --> d\n  a --> f\n  b --> f\n  c --> f\n  d --> f\n  e --> f\n",
	"back":             "flowchart TD\n  a --> b\n  b --> c\n  c --> d\n  d -->|\"again\"| a\n  c -.-> a\n",
	"labels":           "flowchart LR\n  a -->|\"first label\"| b\n  a -->|\"second\"| c\n  b -->|\"long label of a step\"| d\n  c --> d\n  a --> d\n",
	"loops":            "stateDiagram-v2\n  [*] --> open\n  open --> open : retry\n  open --> closed : close\n  closed --> [*]\n",
	"long loop":        "stateDiagram-v2\n  [*] --> open\n  open --> open : retry the request after a pause\n  open --> closed : close\n  pending --> closed : expire\n  closed --> [*]\n",
	"long loop beside": "stateDiagram-v2\n  [*] --> a\n  [*] --> b\n  a --> a : keep waiting for the next event\n  a --> c\n  b --> c\n",
	"two loops":        "stateDiagram-v2\n  [*] --> open\n  open --> open : retry\n  open --> open : timeout\n  open --> closed : close\n  closed --> [*]\n",
	"three loops":      "stateDiagram-v2\n  [*] --> open\n  open --> open : retry\n  open --> open\n  open --> open : timeout\n  open --> closed : close\n",
	"two long loops":   "stateDiagram-v2\n  [*] --> open\n  open --> open : retry the request after a pause\n  open --> open : keep waiting for the next event\n  open --> closed : close\n  pending --> closed : expire\n",
	"round loops":      "flowchart TD\n  a{\"choose\"} --> b\n  a -->|\"again\"| a\n  a -->|\"once more\"| a\n  c((\"hub\")) --> b\n  c -->|\"turn\"| c\n  c --> c\n",
	"only loops":       "flowchart TD\n  a --> b\n  c -->|\"first\"| c\n  c -->|\"second\"| c\n  c -->|\"third\"| c\n",
	"round ports":      "flowchart TD\n  a{\"choose\"} --> b\n  a --> c\n  a --> d\n  a --> e\n  f((\"hub\")) --> b\n  f --> c\n  f --> d\n  f --> e\n",
	"many relations":   "erDiagram\n  A ||--o{ B : has\n  A ||--o{ C : has\n  A ||--o{ D : has\n  A ||--o{ E : has\n  A ||--o{ F : has\n  A ||--o{ G : has\n  A ||--o{ H : has\n",
	"shapes":           "flowchart TD\n  a{\"choose\"} --> b((\"one\"))\n  a --> c[(\"two\")]\n  a --> d{{\"three\"}}\n  b --> e[/\"four\"/]\n  c --> e\n  d --> e\n  e --> f>\"five\"]\n",
	"zones":            "flowchart LR\n  subgraph one [\"One\"]\n    a\n    b\n  end\n  subgraph two [\"Two\"]\n    c\n  end\n  a --> b\n  b --> c\n  a --> c\n  c --> d\n",
	"entities":         "erDiagram\n  A ||--o{ B : has\n  A ||--|| C : owns\n  B }o--|| C : refers\n  B |o..o| D : may\n",
}

// The rules hold where the layout is pressed: crossing edges, a back
// edge, a long edge over ranks, labels, loops, several edges on one side
// and the round and pointed shapes.
func TestConnectorRulesUnderPressure(t *testing.T) {
	for name, src := range pressure {
		d, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, dir := range []string{"TD", "LR"} {
			g := d.graph(approx, dir, Fit{})
			for _, problem := range connectorProblems(d, g, dir) {
				t.Errorf("%s (%s): %s", name, dir, problem)
			}
		}
	}
}

// The loops of one node each have their own line and their own label: no
// two of them share a line, no mask lies on another mask, and each label
// is in the drawing.
func TestLoopsOfOneNodeStandApart(t *testing.T) {
	for _, name := range []string{"two loops", "three loops", "two long loops", "round loops", "only loops"} {
		d, err := Parse(pressure[name])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, dir := range []string{"TD", "LR"} {
			g := d.graph(approx, dir, Fit{})
			for _, problem := range append(loopProblems(d, g), jogs(g)...) {
				t.Errorf("%s (%s): %s", name, dir, problem)
			}
			for _, r := range g.routes {
				if r.from == r.to {
					t.Logf("%s (%s): %v mask %v", name, dir, r.pts, r.mask)
				}
			}
		}
	}
}

// loopApart is the least distance between the lines of two loops of one
// node where they run side by side: more than three strokes of an edge.
const loopApart = 4.0

// loopProblems names each loop of the diagram that has no route, each
// pair of loops of one node whose lines have a point of a turn in common
// or whose masks lie on each other, and each label of a loop that is not
// in the drawing.
func loopProblems(d *Diagram, g *Drawing) []string {
	var out []string
	want := map[string]int{}
	for _, e := range d.Edges {
		if e.From != e.To {
			continue
		}
		want[e.From]++
		if e.Label == "" {
			continue
		}
		found := false
		for _, t := range g.Texts {
			// A long label is wrapped: its first line starts with its
			// first word.
			found = found || t.Type == ArrowLabel && strings.HasPrefix(t.S, strings.Fields(e.Label)[0])
		}
		if !found {
			out = append(out, fmt.Sprintf("the label %q of the loop of %s is not in the drawing", e.Label, e.From))
		}
	}
	got := map[string][]*route{}
	for _, r := range g.routes {
		if r.from == r.to {
			got[r.from] = append(got[r.from], r)
		}
	}
	for id, n := range want {
		if len(got[id]) != n {
			out = append(out, fmt.Sprintf("%s has %d loops and %d routes", id, n, len(got[id])))
		}
	}
	for id, rs := range got {
		for i, a := range rs {
			for _, b := range rs[i+1:] {
				for _, p := range a.pts {
					for _, q := range b.pts {
						if near(p.X, q.X) && near(p.Y, q.Y) {
							out = append(out, fmt.Sprintf("two loops of %s both turn at %v", id, p))
						}
					}
				}
				for i := 0; i+1 < len(a.pts); i++ {
					for j := 0; j+1 < len(b.pts); j++ {
						p, q, u, w := a.pts[i], a.pts[i+1], b.pts[j], b.pts[j+1]
						gap := -1.0
						switch {
						case p.X == q.X && u.X == w.X && math.Max(math.Min(p.Y, q.Y), math.Min(u.Y, w.Y)) < math.Min(math.Max(p.Y, q.Y), math.Max(u.Y, w.Y)):
							gap = math.Abs(p.X - u.X)
						case p.Y == q.Y && u.Y == w.Y && math.Max(math.Min(p.X, q.X), math.Min(u.X, w.X)) < math.Min(math.Max(p.X, q.X), math.Max(u.X, w.X)):
							gap = math.Abs(p.Y - u.Y)
						}
						if gap >= 0 && gap < loopApart-0.01 {
							out = append(out, fmt.Sprintf("the lines of two loops of %s are %.1f apart, less than %v: %v-%v and %v-%v", id, gap, loopApart, p, q, u, w))
						}
					}
				}
				if a.mask[2] > 0 && b.mask[2] > 0 &&
					a.mask[0] < b.mask[0]+b.mask[2] && b.mask[0] < a.mask[0]+a.mask[2] &&
					a.mask[1] < b.mask[1]+b.mask[3] && b.mask[1] < a.mask[1]+a.mask[3] {
					out = append(out, fmt.Sprintf("two labels of the loops of %s lie on each other: %v and %v", id, a.mask, b.mask))
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// looped is the random graph of one seed with one to three loops on each
// of two of its nodes, some with a label.
func looped(seed int64) string {
	r := rand.New(rand.NewSource(seed + 7919))
	var b strings.Builder
	b.WriteString(randomGraph(seed))
	for _, id := range []string{"n0", "n3"} {
		for i := 1 + r.Intn(3); i > 0; i-- {
			label := ""
			if r.Intn(3) > 0 {
				label = fmt.Sprintf("|\"%s%d loop\"|", id, i)
			}
			fmt.Fprintf(&b, "  %s -->%s %s\n", id, label, id)
		}
	}
	return b.String()
}

// The connector rules hold on random graphs with several loops on a node,
// and each loop has its own line and label: the same 300 on each run.
func TestLoopsOnRandomGraphs(t *testing.T) {
	for seed := int64(0); seed < 300; seed++ {
		src := looped(seed)
		d, err := Parse(src)
		if err != nil {
			t.Fatalf("seed %d: %v\n%s", seed, err, src)
		}
		for _, dir := range []string{"TD", "LR"} {
			g := d.graph(approx, dir, Fit{})
			for _, problem := range append(connectorProblems(d, g, dir), loopProblems(d, g)...) {
				t.Errorf("seed %d (%s): %s", seed, dir, problem)
			}
		}
	}
}

// swaps is the diagrams where the edges of one channel take each other's
// places across it. Each edge leaves where the next one arrives, round to
// the first, so no order of one track for each edge keeps them apart.
var swaps = map[string]string{
	"two edges":   "flowchart TD\n  c --> f\n  e --> b\n  e --> a\n  b --> f\n  d --> f\n  b --> a\n",
	"three edges": "flowchart TD\n  a --> e\n  a --> f\n  e --> c\n  b --> d\n  e --> a\n  e --> f\n  b --> e\n  f --> e\n  d --> b\n  b --> f\n",
}

// Two edges that take each other's places in a channel do not share a
// line (point 5, rule 3), and neither do three.
func TestSwappedEdgesShareNoLine(t *testing.T) {
	for name, src := range swaps {
		d, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, dir := range []string{"TD", "LR"} {
			for _, problem := range connectorProblems(d, d.graph(approx, dir, Fit{}), dir) {
				t.Errorf("%s (%s): %s", name, dir, problem)
			}
		}
	}
}

// randomGraph is the source of one graph for one seed: 5 to 13 nodes with
// names of different lengths, and some edges with a label.
func randomGraph(seed int64) string {
	r := rand.New(rand.NewSource(seed))
	nodes := 5 + r.Intn(9)
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for i := 0; i < nodes; i++ {
		fmt.Fprintf(&b, "  n%d[\"%s\"]\n", i, strings.Repeat("node ", 1+r.Intn(4)))
	}
	used := map[[2]int]bool{}
	for i := nodes + r.Intn(2*nodes); i > 0; i-- {
		from, to := r.Intn(nodes), r.Intn(nodes)
		if from == to || used[[2]int{from, to}] {
			continue
		}
		used[[2]int{from, to}] = true
		label := ""
		if r.Intn(5) == 0 {
			label = "|\"a label\"|"
		}
		fmt.Fprintf(&b, "  n%d -->%s n%d\n", from, label, to)
	}
	return b.String()
}

// The connector rules hold on graphs that no person chose: the same 1000
// on each run, dense enough that many edges take each other's places.
func TestConnectorRulesOnRandomGraphs(t *testing.T) {
	for seed := int64(0); seed < 1000; seed++ {
		src := randomGraph(seed)
		d, err := Parse(src)
		if err != nil {
			t.Fatalf("seed %d: %v\n%s", seed, err, src)
		}
		for _, dir := range []string{"TD", "LR"} {
			for _, problem := range connectorProblems(d, d.graph(approx, dir, Fit{}), dir) {
				t.Errorf("seed %d (%s): %s", seed, dir, problem)
			}
		}
	}
}

// zoned is the random graph of one seed with some of its nodes in a
// subgraph, and the ids of those nodes.
func zoned(seed int64) (string, map[string]bool) {
	src := randomGraph(seed)
	in := map[string]bool{}
	var b strings.Builder
	b.WriteString(src + "  subgraph g1 [\"One\"]\n")
	for _, id := range []string{"n1", "n2", "n4", "n6", "n8"} {
		if strings.Contains(src, "  "+id+"[") {
			fmt.Fprintf(&b, "    %s\n", id)
			in[id] = true
		}
	}
	b.WriteString("  end\n")
	return b.String(), in
}

// The layout of a graph with a subgraph ends, and the frame of the subgraph
// holds only its own nodes. The layout moves a subgraph past the frames
// before it, and a rounding error must not make it do the same move again.
// Seed 3, drawn down, is such a graph. Which other seeds are depends on the
// last bit of each sum, so the test takes a range of them. A layout that does
// not end fails the test at the deadline.
func TestLayoutWithSubgraphEnds(t *testing.T) {
	const seeds = 200
	var now atomic.Value
	now.Store("no graph")
	problems := make(chan []string, 1)
	go func() {
		var out []string
		for seed := int64(0); seed < seeds; seed++ {
			src, in := zoned(seed)
			d, err := Parse(src)
			if err != nil {
				out = append(out, fmt.Sprintf("seed %d: %v\n%s", seed, err, src))
				continue
			}
			for _, dir := range []string{"TD", "LR"} {
				name := fmt.Sprintf("seed %d (%s)", seed, dir)
				now.Store(name)
				for _, id := range strangers(d.graph(approx, dir, Fit{}), in) {
					out = append(out, fmt.Sprintf("%s: the frame of g1 covers %s", name, id))
				}
			}
		}
		problems <- out
	}()
	select {
	case out := <-problems:
		for _, problem := range out {
			t.Error(problem)
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("the layout of %s does not end", now.Load())
	}
}

// strangers is the nodes that lie in the frame round the nodes of in and
// are not of them. A node that no arrow touches stands in the grid under the
// graph, with a frame of its own there, so it is left out.
func strangers(g *Drawing, in map[string]bool) []string {
	linked := map[string]bool{}
	for _, r := range g.routes {
		linked[r.from], linked[r.to] = true, true
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, b := range g.Boxes {
		if in[b.ID] && linked[b.ID] {
			x0, y0 = math.Min(x0, b.X-8), math.Min(y0, b.Y-8-zoneHead)
			x1, y1 = math.Max(x1, b.X+b.W+8), math.Max(y1, b.Y+b.H+8)
		}
	}
	var out []string
	for _, b := range g.Boxes {
		if !in[b.ID] && linked[b.ID] && b.X < x1 && x0 < b.X+b.W && b.Y < y1 && y0 < b.Y+b.H {
			out = append(out, b.ID)
		}
	}
	return out
}

// untouched is the diagrams where a line or a label reaches below the
// lowest node an arrow touches, or beside a node no arrow touches: the nodes
// no arrow touches stand clear of both.
var untouched = map[string]string{
	"loop above":        "flowchart LR\n  a[\"node node node\"] --> b\n  a -->|\"wait for the next event\"| a\n  c[\"node node node\"]\n",
	"tall loop beside":  "flowchart TD\n  a --> b\n  b -->|\"" + strings.Repeat("wait for the next event ", 14) + "\"| b\n  c[\"node node node node\"]\n  d[\"node node node node\"]\n",
	"loop in the grid":  "flowchart LR\n  a[\"node node node node\"]\n  b[\"node node node node\"]\n  c[\"node node node node\"]\n  d[\"node node node node\"]\n  e[\"node node node node\"]\n  a --> a\n",
	"label in the grid": "flowchart LR\n  a[\"node node node node\"]\n  b[\"node node node node\"]\n  c[\"node node node node\"]\n  d[\"node node node node\"]\n  e[\"node node node node\"]\n  a -->|\"wait for the next event\"| a\n",
}

// No edge runs through a node that no arrow touches, and no label lies on
// one (point 5, rules 5 and 6). The seeds are the random graphs, of the first
// 25000, where an edge that leads back runs below every node an arrow
// touches.
func TestEdgesClearOfUntouchedNodes(t *testing.T) {
	srcs := map[string]string{}
	for name, src := range untouched {
		srcs[name] = src
	}
	for _, seed := range []int64{2231, 3895, 4387, 9216, 15485, 16538, 16690, 22712} {
		srcs[fmt.Sprintf("seed %d", seed)] = randomGraph(seed)
	}
	for name, src := range srcs {
		d, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, dir := range []string{"TD", "LR"} {
			for _, problem := range connectorProblems(d, d.graph(approx, dir, Fit{}), dir) {
				t.Errorf("%s (%s): %s", name, dir, problem)
			}
		}
	}
}

// A crossing gets a hop on the less important edge: the dashed one, or of
// two solid ones the later in the source.
func TestHopsOnTheLessImportantEdge(t *testing.T) {
	for _, src := range []string{
		"flowchart TD\n  a --> c\n  b --> d\n  a --> d\n  b --> c\n",
		"flowchart TD\n  a -.-> d\n  b --> c\n  a --> c\n  b --> d\n",
	} {
		d, _ := Parse(src)
		g := d.graph(approx, "TD", Fit{})
		hops := 0
		for i, r := range g.routes {
			for _, h := range r.hops {
				hops++
				for j, o := range g.routes {
					if j == i || !onRoute(o, h) {
						continue
					}
					if !r.dashed && o.dashed || r.dashed == o.dashed && i < j {
						t.Errorf("%s->%s hops over %s->%s, which is less important", r.from, r.to, o.from, o.to)
					}
				}
			}
		}
		if hops == 0 {
			t.Errorf("crossing edges, no hop:\n%s", src)
		}
	}
}

// onRoute says whether a point lies on a piece of a route.
func onRoute(r *route, p Point) bool {
	for i := 0; i+1 < len(r.pts); i++ {
		a, b := r.pts[i], r.pts[i+1]
		if near(a.X, p.X) && near(b.X, p.X) && p.Y > math.Min(a.Y, b.Y) && p.Y < math.Max(a.Y, b.Y) ||
			near(a.Y, p.Y) && near(b.Y, p.Y) && p.X > math.Min(a.X, b.X) && p.X < math.Max(a.X, b.X) {
			return true
		}
	}
	return false
}

// An entity relation writes its cardinality as text at each end, with the
// meaning of Mermaid's four symbols, and draws no crow's foot.
func TestCardinalityIsText(t *testing.T) {
	d, _ := Parse("erDiagram\n  A ||--o{ B : has\n  C |o--|{ D : may\n")
	g := d.Draw(approx, Fit{})
	var words []string
	for _, tx := range g.Texts {
		if tx.Type == ArrowLabel {
			words = append(words, tx.S)
		}
	}
	got := strings.Join(words, " ")
	for _, want := range []string{"1", "0..*", "0..1", "1..*"} {
		if !strings.Contains(" "+got+" ", " "+want+" ") {
			t.Errorf("cardinality %q not written; texts: %q", want, got)
		}
	}
	for _, p := range g.Paths {
		if p.Fill == nil && p.Stroke != nil && len(p.Segs) == 2 && p.Segs[1].Op == 'L' {
			a, b := p.Segs[0].Pts[0], p.Segs[1].Pts[0]
			if a.X != b.X && a.Y != b.Y {
				t.Errorf("a diagonal stroke, a crow's foot: %v to %v", a, b)
			}
		}
	}
}

// An arrow that reaches an external, store or security node is link; in a
// diagram with zones, one that joins two zones is. Others are muted.
func TestLinkArrows(t *testing.T) {
	strokes := func(src string) map[Role]int {
		d, _ := Parse(src)
		g := d.graph(approx, "LR", Fit{})
		n := map[Role]int{}
		for _, p := range g.Paths {
			if p.Stroke != nil && p.Width == edgeWidth && p.Fill == nil {
				n[p.Stroke.Role]++
			}
		}
		return n
	}
	got := strokes("flowchart LR\n  a[\"App\"] --> b[\"Store\"]\n  a --> c[\"Other\"]\n  class b database\n  class a service\n  class c service\n")
	if got[Link] != 1 || got[Muted] != 1 {
		t.Errorf("no zones: want one link and one muted arrow, got %v", got)
	}
	got = strokes("flowchart LR\n  subgraph z [\"Zone\"]\n    a\n    b\n  end\n  a --> b\n  b --> c\n")
	if got[Link] != 1 || got[Muted] != 1 {
		t.Errorf("zones: want one link and one muted arrow, got %v", got)
	}
}

// The legend names each arrow kind a drawing uses (point 6); a drawing of
// backend nodes and plain arrows alone has no legend.
func TestLegendNamesArrowKinds(t *testing.T) {
	d, _ := Parse("flowchart LR\n  a --> b\n  b -.-> c\n")
	g := d.Draw(approx, Fit{})
	if strings.Join(g.Legend, " ") != "arrow dashed" {
		t.Errorf("legend %q, want the plain and the dashed arrow", g.Legend)
	}
	d, _ = Parse("flowchart LR\n  a --> b\n  b --> c\n")
	if g := d.Draw(approx, Fit{}); len(g.Legend) != 0 {
		t.Errorf("one arrow kind and backend nodes drew a legend: %q", g.Legend)
	}
	// Every arrow reaches an external node: the one kind, link, has its
	// sample, so the legend says what the coloured arrow means.
	d, _ = Parse("flowchart LR\n  a --> x\n  b --> x\n  classDef external fill:#fff\n  class x external\n")
	if g := d.Draw(approx, Fit{}); !strings.HasSuffix(strings.Join(g.Legend, " "), "link") || strings.Contains(strings.Join(g.Legend, " "), "arrow") {
		t.Errorf("legend %q, want the external node and the link sample only", g.Legend)
	}
	// External nodes and plain arrows: the plain arrow has its sample too.
	d, _ = Parse("flowchart LR\n  x --> a\n  a --> b\n  classDef external fill:#fff\n  class x external\n")
	if g := d.Draw(approx, Fit{}); strings.Join(g.Legend, " ") != "backend external arrow" {
		t.Errorf("legend %q, want backend, external and arrow", g.Legend)
	}
}

// A message's label stands on a mask 6 units above its line, and a call to
// a store is link.
func TestSequenceMessages(t *testing.T) {
	d, _ := Parse("sequenceDiagram\n  participant a as App\n  participant b as Db\n  %% class b database\n  a->>b: read the row\n  b-->>a: the row\n  a->>a: check it\n")
	g := d.Draw(approx, Fit{})
	masks, links := 0, 0
	for _, p := range g.Paths {
		if p.Fill != nil && p.Fill.Role == Paper && p.Stroke == nil && len(p.Segs) > 5 {
			masks++
		}
		if p.Stroke != nil && p.Stroke.Role == Link && p.Fill == nil {
			links++
		}
	}
	if masks < 3 {
		t.Errorf("%d masks, want one under each of the 3 labels", masks)
	}
	// The call to the store, and the legend's sample of a link.
	if links != 2 || !strings.Contains(strings.Join(g.Legend, " "), "link") {
		t.Errorf("%d link lines and the legend %q, want the call to the store and its sample", links, g.Legend)
	}
}
