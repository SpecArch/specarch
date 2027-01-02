package diagram

import (
	"math"
	"sort"
)

// The connectors of a graph (docs/diagram-style.md, point 5): after the
// layout has placed the ranks and their order, each edge gets a port on
// each node it joins, a track of its own in each channel between two
// ranks, rounded turns, a hop where it crosses a more important edge, and
// its label on a mask beside its line.

// The sizes of the router, in layout units.
const (
	trackGap  = 12.0 // between two tracks of one channel
	stubMin   = 16.0 // from a rank to the first track of a channel: a turn and an arrowhead
	portEdge  = 8.0  // the least distance from a port to a corner of its side
	maskGap   = 6.0  // between a line and the mask of its label
	loopReach = 20.0 // how far a loop stands out from its node
	loopHalf  = 8.0  // half the distance between the two ends of a loop
	loopStep  = 8.0  // between the lines of two loops of one node, across the ranks
	loopWiden = 6.0  // how much each further loop of a node adds to the half of its widest loop
	loopGap   = 4.0  // between the masks of two loops of one node
)

// route is an edge as the router laid it out, in drawing order: its
// orthogonal points, the nodes it joins and its label's mask. The tests of
// the connector rules read it.
type route struct {
	pts      []Point
	from, to string
	mask     [4]float64 // x, y, w, h; w is 0 for no label
	boxLike  [2]bool    // whether each end meets a straight side
	// next is, for each end, where across the ranks the edge meets the
	// rank beside its node: the ports of one side are in its order.
	next     [2]float64
	hops     []Point
	dashed   bool
	headless bool
}

// shapePolygon is the outline of a node drawn as a polygon, else nil.
func shapePolygon(s Shape, x, y, w, h float64) []Point {
	cx, cy := x+w/2, y+h/2
	switch s {
	case Diamond:
		return []Point{{cx, y}, {x + w, cy}, {cx, y + h}, {x, cy}}
	case Hexagon:
		k := h * 0.3
		return []Point{{x + k, y}, {x + w - k, y}, {x + w, cy}, {x + w - k, y + h}, {x + k, y + h}, {x, cy}}
	case Parallelogram:
		k := h * 0.35
		return []Point{{x + k, y}, {x + w, y}, {x + w - k, y + h}, {x, y + h}}
	case Trapezoid:
		k := h * 0.35
		return []Point{{x + k, y}, {x + w - k, y}, {x + w, y + h}, {x, y + h}}
	case Asymmetric:
		k := h * 0.45
		return []Point{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}, {x + k, cy}}
	}
	return nil
}

// outline is where the line across the ranks at cross c leaves a vertex
// centred on (cx, cy), on the side after it (side 1) or before it (-1),
// along the ranks.
func outline(v *vertex, across bool, cx, cy float64, side int, c float64) float64 {
	hm, hc, cm, cc := v.h/2, v.w/2, cy, cx
	if across {
		hm, hc, cm, cc = v.w/2, v.h/2, cx, cy
	}
	s := float64(side)
	if v.n == nil || v.n.boxed() || boxLike(v.n, across) {
		return cm + s*hm
	}
	o := c - cc
	round := func(r float64) float64 { return math.Sqrt(math.Max(0, 1-(o/r)*(o/r))) }
	switch v.n.Shape {
	case Circle, Start, End:
		return cm + s*hm*round(hc)
	case Stadium: // across only: its ends are half circles
		return cm + s*(hm-hc+hc*round(hc))
	case Cylinder: // down only: its ends are flat ellipses
		const ry = 4.0
		return cm + s*(hm-ry+ry*round(hc))
	}
	poly := shapePolygon(v.n.Shape, cx-v.w/2, cy-v.h/2, v.w, v.h)
	best, found := cm+s*hm, false
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		ac, bc, am, bm := a.X, b.X, a.Y, b.Y
		if across {
			ac, bc, am, bm = a.Y, b.Y, a.X, b.X
		}
		if ac == bc || (ac-c)*(bc-c) > 0 {
			continue
		}
		at := am + (bm-am)*(c-ac)/(bc-ac)
		if !found || s*at > s*best {
			best, found = at, true
		}
	}
	return best
}

// spreadPorts gives the ends that meet one side of a vertex their places
// across the ranks, in the order of where each comes from (toward). On a
// straight side the k-th of N sits at L*k/(N+1), on the grid of 4 where it
// can be, and never nearer than portEdge to a corner; one end alone meets
// the side where its line comes from when that is far enough from the
// corners, so it runs straight. A round or a pointed side takes one end at
// its middle, and several over its middle half.
func spreadPorts(lo, length float64, straight bool, toward []float64) []float64 {
	n := len(toward)
	out := make([]float64, n)
	if !straight {
		if n == 1 {
			out[0] = lo + length/2
			return out
		}
		for k := range out {
			out[k] = lo + length/4 + length/2*float64(k+1)/float64(n+1)
		}
		return out
	}
	if n == 1 {
		out[0] = lo + length/2
		if t := toward[0]; t >= lo+portEdge && t <= lo+length-portEdge {
			out[0] = t
		}
		return out
	}
	snapped := true
	for k := range out {
		at := length * float64(k+1) / float64(n+1)
		at = math.Min(math.Max(math.Round(at/4)*4, portEdge), length-portEdge)
		if k > 0 && at <= out[k-1]-lo {
			snapped = false
		}
		out[k] = lo + at
	}
	if snapped {
		return out
	}
	for k := range out {
		out[k] = lo + portEdge + (length-2*portEdge)*float64(k)/float64(n-1)
	}
	return out
}

// piece is the part of an edge between two adjacent ranks: from cross a on
// the rank before to cross b on the rank after, across the channel between
// them on its track.
type piece struct {
	chain, link int
	a, b        float64
	track       int
	// rest is the second half of a piece cut in two (cutCycles), else nil.
	// The first half ends where rest starts, between the two tracks.
	rest *piece
	// second is whether this is such a second half: it leaves no rank.
	second bool
}

// above says whether p needs a track before the one of q: p leaves the
// rank before the channel at the cross where q arrives at the rank after.
// On one track, or in the other order, the two would share a line there.
func (p *piece) above(q *piece) bool {
	return !p.second && q.rest == nil && math.Abs(p.a-q.b) < 0.5
}

// cycle is the first pieces found that each need a track before the next
// one, and the last before the first; nil when some order of the tracks
// keeps every piece of the channel apart.
func cycle(ps []*piece) []*piece {
	done := map[*piece]bool{}
	var path []*piece
	var walk func(p *piece) []*piece
	walk = func(p *piece) []*piece {
		for i, q := range path {
			if q == p {
				return path[i:]
			}
		}
		if done[p] {
			return nil
		}
		path = append(path, p)
		for _, q := range ps {
			if p.above(q) {
				if found := walk(q); found != nil {
					return found
				}
			}
		}
		path = path[:len(path)-1]
		done[p] = true
		return nil
	}
	for _, p := range ps {
		if found := walk(p); found != nil {
			return found
		}
	}
	return nil
}

// cutPlace is where a piece from a to b is cut: a cross trackGap clear of
// each line that runs through the channel, taken in order across it, and
// how far it lies outside the piece. A place in the piece is the middle of
// its widest gap between two lines; when every gap is too narrow, it is
// the nearest place on either side.
func cutPlace(a, b float64, lines []float64) (at, outside float64) {
	lo, hi := math.Min(a, b), math.Max(a, b)
	at, outside = lines[0]-trackGap, lo-lines[0]+trackGap
	widest := 0.0
	try := func(place, away, gap float64) {
		if away < outside || away == outside && gap > widest {
			at, outside, widest = place, away, gap
		}
	}
	for i, l := range lines {
		next := math.Inf(1)
		if i+1 < len(lines) {
			next = lines[i+1]
		}
		switch {
		case next-l < 2*trackGap:
		case next <= lo:
			try(next-trackGap, lo-next+trackGap, next-l)
		case l >= hi:
			try(l+trackGap, l+trackGap-hi, next-l)
		default:
			try((l+next)/2, 0, next-l)
		}
	}
	return at, outside
}

// cutCycles cuts one piece of each cycle of a channel in two, and returns
// the pieces with the new halves. In a cycle, each edge leaves where the
// next one arrives, so no order of whole pieces keeps them apart: two
// edges that take each other's places are the shortest. The first half
// needs only a track before the pieces it leaves beside, and the second
// only one after those it arrives beside, so neither is in a cycle again.
// The piece cut is the one with a place for the cut in it, or nearest to
// it. straight is where the edges that do not turn run through.
func cutCycles(ps []*piece, straight []float64) []*piece {
	for c := cycle(ps); c != nil; c = cycle(ps) {
		lines := append([]float64(nil), straight...)
		for _, p := range ps {
			lines = append(lines, p.a, p.b)
		}
		sort.Float64s(lines)
		cut := c[0]
		at, outside := cutPlace(cut.a, cut.b, lines)
		for _, p := range c[1:] {
			if t, o := cutPlace(p.a, p.b, lines); o < outside {
				cut, at, outside = p, t, o
			}
		}
		cut.rest = &piece{chain: cut.chain, link: cut.link, a: at, b: cut.b, second: true}
		cut.b = at
		ps = append(ps, cut.rest)
	}
	return ps
}

// assignTracks gives each piece of one channel that turns a track, and
// returns how many the channel needs. Pieces whose spans overlap get
// different tracks. They are ordered so that, of two pieces that go the
// same way, the one that starts further back runs deeper, which keeps them
// from crossing; and a piece that leaves where another arrives runs above
// it, so the two never share a line. A piece that no order keeps apart
// from the others is cut in two, each half with its own track (cutCycles).
func assignTracks(ps []*piece, straight []float64) int {
	if len(ps) == 0 {
		return 0
	}
	order := append([]*piece(nil), cutCycles(ps, straight)...)
	sort.SliceStable(order, func(i, j int) bool {
		p, q := order[i], order[j]
		pr, qr := p.b > p.a, q.b > q.a
		if pr != qr {
			return pr
		}
		if pr {
			return p.a > q.a
		}
		return p.a < q.a
	})
	for round := 0; round < len(order)*len(order); round++ {
		moved := false
		for i := range order {
			for j := 0; j < i; j++ {
				if order[i].above(order[j]) {
					p := order[i]
					copy(order[j+1:i+1], order[j:i])
					order[j] = p
					moved = true
				}
			}
		}
		if !moved {
			break
		}
	}
	span := func(p *piece) (float64, float64) { return math.Min(p.a, p.b), math.Max(p.a, p.b) }
	n := 0
	for i, p := range order {
		lo, hi := span(p)
		t := 0
		for _, q := range order[:i] {
			qlo, qhi := span(q)
			if lo < qhi+4 && qlo < hi+4 || q.above(p) {
				t = max(t, q.track+1)
			}
		}
		p.track = t
		n = max(n, t+1)
	}
	return n
}

// channelWidth is the room between two ranks: the gap of the layout, or
// the room its tracks need, whichever is more.
func channelWidth(gap, stub float64, tracks int) float64 {
	if tracks == 0 {
		return gap
	}
	return math.Max(gap, trackGap*float64(tracks-1)+2*stub)
}

// segment is a straight piece of a route, in drawing order.
type segment struct {
	route, at int // the route and the index of its first point
	a, b      Point
}

// placeHops finds where two routes cross and gives the less important one
// a hop there: a dashed edge is less important than a solid one, and of
// two alike the later in the source. A hop needs room on its straight
// piece: clear of a turn by the turn and the hop, of an arrowhead by the
// head, and of another hop. Where the less important edge has no room, the
// other hops; where neither has, the crossing stays plain.
func placeHops(rs []*route) {
	var segs []segment
	for ri, r := range rs {
		for i := 0; i+1 < len(r.pts); i++ {
			segs = append(segs, segment{ri, i, r.pts[i], r.pts[i+1]})
		}
	}
	vertical := func(s segment) bool { return s.a.X == s.b.X }
	inside := func(v, a, b float64) bool { return v > math.Min(a, b)+0.5 && v < math.Max(a, b)-0.5 }
	room := func(s segment, c Point) bool {
		r := rs[s.route]
		along := math.Abs(c.X-s.a.X) + math.Abs(c.Y-s.a.Y)
		length := math.Abs(s.b.X-s.a.X) + math.Abs(s.b.Y-s.a.Y)
		need0, need1 := HopRadius+2, HopRadius+2
		if s.at > 0 {
			need0 = TurnRadius + HopRadius
		}
		if s.at+2 < len(r.pts) {
			need1 = TurnRadius + HopRadius
		} else if !r.headless {
			need1 = 8 + HopRadius + 2
		}
		if along < need0 || length-along < need1 {
			return false
		}
		for _, h := range r.hops {
			if math.Abs(h.X-c.X)+math.Abs(h.Y-c.Y) < 2*HopRadius+4 {
				return false
			}
		}
		return true
	}
	for _, v := range segs {
		if !vertical(v) {
			continue
		}
		for _, h := range segs {
			if h.route == v.route || vertical(h) || !inside(v.a.X, h.a.X, h.b.X) || !inside(h.a.Y, v.a.Y, v.b.Y) {
				continue
			}
			c := Point{v.a.X, h.a.Y}
			first, second := v, h
			rv, rh := rs[v.route], rs[h.route]
			if rv.dashed == rh.dashed && h.route > v.route || rh.dashed && !rv.dashed {
				first, second = h, v
			}
			switch {
			case room(first, c):
				rs[first.route].hops = append(rs[first.route].hops, c)
			case room(second, c):
				rs[second.route].hops = append(rs[second.route].hops, c)
			}
		}
	}
}

// cardinalityText is the text the guide writes at an end of a relation for
// Mermaid's cardinality on either side of the line.
func cardinalityText(card string) string {
	switch card {
	case "||":
		return "1"
	case "|o", "o|":
		return "0..1"
	case "}|", "|{":
		return "1..*"
	case "}o", "o{":
		return "0..*"
	}
	return ""
}

// cardinality writes a relation's cardinality as text at its end p, the
// line leaving the box toward q: beside the line, 10 units from the box,
// to the right of a vertical line and above a horizontal one.
func (g *Drawing) cardinality(m Measure, p, q Point, card string) {
	s := cardinalityText(card)
	if s == "" {
		return
	}
	t := Word(ArrowLabel, 0, 0, s)
	w := tracked(m, s, t.Size, t.Type, t.Track)
	switch {
	case p.X == q.X && q.Y > p.Y:
		t.X, t.Y = p.X+4, p.Y+10+t.Size*0.8
	case p.X == q.X:
		t.X, t.Y = p.X+4, p.Y-10-t.Size*0.25
	case q.X > p.X:
		t.X, t.Y = p.X+10, p.Y-4
	default:
		t.X, t.Y = p.X-10-w, p.Y-4
	}
	g.Texts = append(g.Texts, t)
}

// cardinalityRoom is how far from an entity the first track must stand so
// the cardinality text at the end of a relation stays clear of it.
func cardinalityRoom(m Measure, across bool) float64 {
	if !across {
		return grid(10 + labelSize + 8)
	}
	w := 0.0
	for _, s := range []string{"1", "0..1", "1..*", "0..*"} {
		w = math.Max(w, tracked(m, s, labelSize, ArrowLabel, labelTrack))
	}
	return grid(10 + w + 8)
}

// cardinalityPitch is the least distance between two ends on one side of
// an entity: the cardinality text beside one line, 4 units from it, and
// 6 clear of the next line. Down, the text stands right of a vertical
// line; across, above a horizontal one.
func cardinalityPitch(m Measure, across bool) float64 {
	if across {
		return grid(4 + labelSize + 6)
	}
	w := 0.0
	for _, s := range []string{"1", "0..1", "1..*", "0..*"} {
		w = math.Max(w, tracked(m, s, labelSize, ArrowLabel, labelTrack))
	}
	return grid(4 + w + 6)
}

// clean drops repeated points and the middle one of three on a line.
func clean(pts []Point) []Point {
	var out []Point
	for _, p := range pts {
		if n := len(out); n > 0 && out[n-1] == p {
			continue
		}
		if n := len(out); n > 1 {
			a, b := out[n-2], out[n-1]
			if a.X == b.X && b.X == p.X || a.Y == b.Y && b.Y == p.Y {
				out[n-1] = p
				continue
			}
		}
		out = append(out, p)
	}
	return out
}
