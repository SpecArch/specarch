package genbpmn

import (
	"cmp"
	"math"
	"slices"

	"github.com/SpecArch/specarch/internal/diagram"
)

// The router of the workflow diagram (docs/diagram-style.md, points 5 and
// 7). Each flow has its way from layout; here each gets a port of its own
// on both shapes and a track of its own, then a hop where two flows still
// cross, and a place for its label clear of everything else.

// rect is a rectangle, from its top left to its bottom right.
type rect struct{ x0, y0, x1, y1 int }

func (r rect) meets(o rect) bool {
	return r.x0 < o.x1 && o.x0 < r.x1 && r.y0 < o.y1 && o.y0 < r.y1
}

// portsOf are the places of n ports on a side, from its middle: 24 apart
// for two and 12 for more, or what fits in room. Two ends of parallel
// flows get the same places, so the flows between them stay straight.
func portsOf(n, room int) []int {
	out := make([]int, n)
	if n < 2 {
		return out
	}
	step := min(12, room/(n-1))
	if n == 2 {
		step = min(24, room)
	}
	for k := range out {
		out[k] = k*step - step*(n-1)/2
	}
	return out
}

// endRoom is the part of an event's or a gateway's side that takes ports.
const endRoom = 36

// tracksOf are the lines, from the centre of an end, that the n flows into
// its left side run along: wide enough apart that a label fits above each.
func tracksOf(n int) []int {
	out := portsOf(n, endRoom)
	if n < 3 {
		return out
	}
	for k := range out {
		if 2*k+1 < n {
			out[k] -= 12 * (n/2 - k)
		} else if 2*k+1 > n {
			out[k] += 12 * (k - (n-1)/2)
		}
	}
	return out
}

// spreadOf is how far from the end's centre the outer of those lines is.
func spreadOf(n int) int {
	if n < 2 {
		return 0
	}
	return tracksOf(n)[n-1]
}

// spreadRoom is the width the turns of those lines into their ports take.
func spreadRoom(n int) int {
	if n < 3 {
		return 0
	}
	return 12*(n/2) + 12
}

// edgeX and edgeY are where the outline of a shape is, on its side in the
// direction of sign, at a distance off from the middle of that side.
func edgeX(s *shape, sign, off int) int { return s.cx() + sign*(s.w/2-inset(s, off)) }
func edgeY(s *shape, sign, off int) int { return s.cy() + sign*(s.h/2-inset(s, off)) }

// inset is how far the outline is inside the shape's bounds there.
func inset(s *shape, off int) int {
	switch s.kind {
	case "exclusiveGateway":
		return max(off, -off)
	case "startEvent", "endEvent", "intermediateCatchEvent", "boundaryEvent":
		r := float64(s.w / 2)
		return int(math.Round(r - math.Sqrt(max(0, r*r-float64(off*off)))))
	}
	return 0
}

// side is the top (sign -1) or the bottom (sign 1) of a shape.
type side struct {
	s    *shape
	sign int
}

// route gives every flow its points, its hops and its label's place.
func (wf *workflow) route() {
	byID := map[string]*shape{}
	for _, s := range wf.shapes {
		byID[s.id] = s
	}
	src := func(f *flow) *shape { return byID[f.source] }
	dst := func(f *flow) *shape { return byID[f.target] }

	// The flows on the top and the bottom of each shape, the ones straight
	// across, and those into each end from the left and from the right.
	upright := map[side][]*flow{}
	var sides []side
	put := func(s *shape, sign int, f *flow) {
		k := side{s, sign}
		if upright[k] == nil {
			sides = append(sides, k)
		}
		upright[k] = append(upright[k], f)
	}
	straight := map[[2]*shape][]*flow{}
	var pairs [][2]*shape
	into, around := map[*shape][]*flow{}, map[*shape][]*flow{}
	var ends []*shape // the upper first
	for _, f := range wf.flows {
		a, b := src(f), dst(f)
		switch f.way {
		case across:
			k := [2]*shape{a, b}
			if straight[k] == nil {
				pairs = append(pairs, k)
			}
			straight[k] = append(straight[k], f)
		case above:
			put(a, -1, f)
			put(b, -1, f)
		case intoEnd:
			put(a, 1, f)
			into[b] = append(into[b], f)
		case below:
			put(b, nearSide(a, b), f)
		case round:
			around[b] = append(around[b], f)
		}
		if (f.way == intoEnd || f.way == round) && !slices.Contains(ends, b) {
			ends = append(ends, b)
		}
	}
	slices.SortStableFunc(ends, func(a, b *shape) int { return a.y - b.y })

	// Ports on tops and bottoms: the flows from the left, then the others,
	// in the order that lets no two of them cross at the shape.
	portX := map[side]map[*flow]int{}
	for _, k := range sides {
		fs := slices.Clone(upright[k])
		left := func(f *flow) bool { return dst(f) == k.s && src(f).cx() < k.s.cx() }
		slices.SortStableFunc(fs, func(a, b *flow) int {
			la, lb := left(a), left(b)
			switch {
			case a.way == intoEnd && b.way == intoEnd: // the one to the lower end first
				return dst(b).y - dst(a).y
			case la && !lb:
				return -1
			case lb && !la:
				return 1
			case la:
				return k.sign * (a.line - b.line)
			}
			return k.sign * (b.line - a.line)
		})
		lo, hi := wf.free(k)
		portX[k] = map[*flow]int{}
		for i, off := range portsOf(len(fs), hi-lo) {
			portX[k][fs[i]] = (lo+hi)/2 + off
		}
	}
	at := func(f *flow, s *shape, sign int) [2]int {
		x := portX[side{s, sign}][f]
		return [2]int{x, edgeY(s, sign, x-s.cx())}
	}

	for _, k := range pairs {
		a, b := k[0], k[1]
		for i, off := range portsOf(len(straight[k]), endRoom) {
			f := straight[k][i]
			p, q := [2]int{edgeX(a, 1, off), a.cy() + off}, [2]int{edgeX(b, -1, off), b.cy() + off}
			f.points = [][2]int{p, q}
			if p[1] != q[1] {
				mid := (a.right()+b.x)/2 - off*cmp.Compare(q[1], p[1])
				f.points = [][2]int{p, {mid, p[1]}, {mid, q[1]}, q}
			}
		}
	}
	for _, f := range wf.flows {
		a, b := src(f), dst(f)
		switch f.way {
		case above:
			p, q := at(f, a, -1), at(f, b, -1)
			f.points = [][2]int{p, {p[0], f.line}, {q[0], f.line}, q}
		case below:
			q := at(f, b, nearSide(a, b))
			f.points = [][2]int{{a.cx(), a.bottom()}, {a.cx(), f.line}, {q[0], f.line}, q}
		}
	}
	for _, e := range ends {
		// From the left: the flow that comes down nearest the end has the
		// highest line, so it does not cross the others.
		fs := into[e]
		slices.SortStableFunc(fs, func(a, b *flow) int { return at(b, src(b), 1)[0] - at(a, src(a), 1)[0] })
		ports, tracks := portsOf(len(fs), endRoom), tracksOf(len(fs))
		for i, f := range fs {
			p := at(f, src(f), 1)
			y, q := e.cy()+tracks[i], [2]int{edgeX(e, -1, ports[i]), e.cy() + ports[i]}
			f.points = [][2]int{p, {p[0], y}}
			if y != q[1] { // the outer lines turn nearer the end
				x := e.x - 16 - 12*min(i, len(fs)-1-i)
				f.points = append(f.points, [2]int{x, y}, [2]int{x, q[1]})
			}
			f.points = append(f.points, q)
		}
	}
	// From the right: the lower end's flows inside, and of one end the
	// highest line inside, into the lowest port.
	rank := 0
	for i := len(ends) - 1; i >= 0; i-- {
		e := ends[i]
		fs := around[e]
		slices.SortStableFunc(fs, func(a, b *flow) int { return a.line - b.line })
		ports := portsOf(len(fs), endRoom)
		for j, f := range fs {
			a, off := src(f), ports[len(fs)-1-j]
			x := e.right() + 24 + 12*rank
			rank++
			f.points = [][2]int{{a.cx(), a.bottom()}, {a.cx(), f.line}, {x, f.line}, {x, e.cy() + off}, {edgeX(e, 1, off), e.cy() + off}}
		}
	}
	for _, f := range wf.flows { // a route with no sideways part has a point twice
		f.points = slices.Compact(f.points)
	}
	wf.hop()
	wf.placeLabels()
}

// nearSide is the side of b that a flow from the bottom of a's lane enters:
// the top of a shape in a lane below, else the bottom.
func nearSide(a, b *shape) int {
	if b.lane > a.lane {
		return -1
	}
	return 1
}

// free is the part of a top or a bottom that takes ports: 8 from a corner,
// and clear of the events on that side.
func (wf *workflow) free(k side) (int, int) {
	s := k.s
	if inset(s, 12) != 0 { // a diamond or a circle: about its corner or its top
		return s.cx() - endRoom/2, s.cx() + endRoom/2
	}
	lo, hi := s.x+8, s.right()-8
	for _, e := range wf.shapes {
		if e.attached != s.id || k.sign < 0 != (e.cy() < s.cy()) {
			continue
		}
		if e.cx() < s.cx() {
			lo = max(lo, e.right()+8)
		} else {
			hi = min(hi, e.x-8)
		}
	}
	return lo, hi
}

// drawn are the flows and then the associations, each in the order of the
// file.
func (wf *workflow) drawn() []*flow { return append(slices.Clone(wf.flows), wf.associations...) }

// crossing is where a piece of one route crosses a piece of the other, and
// whether it does.
func crossing(a0, a1, b0, b1 [2]int) ([2]int, bool) {
	if a0[1] != a1[1] {
		a0, a1, b0, b1 = b0, b1, a0, a1
	}
	if a0[1] != a1[1] || b0[0] != b1[0] {
		return [2]int{}, false // both upright, or both level
	}
	x, y := b0[0], a0[1]
	in := func(v, p, q int) bool { return min(p, q) < v && v < max(p, q) }
	return [2]int{x, y}, in(x, a0[0], a1[0]) && in(y, b0[1], b1[1])
}

// hop puts a hop where two routes cross: on the dashed one, since it is
// the less important, else on the later one; on the other when there is no
// room on it beside a turn, an end or another hop.
func (wf *workflow) hop() {
	all := wf.drawn()
	for i, a := range all {
		for _, b := range all[i+1:] {
			for p := 0; p+1 < len(a.points); p++ {
				for q := 0; q+1 < len(b.points); q++ {
					c, ok := crossing(a.points[p], a.points[p+1], b.points[q], b.points[q+1])
					switch {
					case !ok:
					case !b.roomForHop(q, c) && a.roomForHop(p, c):
						a.hops = append(a.hops, c)
					default:
						b.hops = append(b.hops, c)
					}
				}
			}
		}
	}
}

// roomForHop says whether a hop at c, on the piece of the route that
// starts at point i, is clear of the turns, the ends and the other hops.
func (f *flow) roomForHop(i int, c [2]int) bool {
	dist := func(p [2]int) int { return max(p[0]-c[0], c[0]-p[0]) + max(p[1]-c[1], c[1]-p[1]) }
	const clear = int(diagram.TurnRadius + diagram.HopRadius)
	if dist(f.points[i]) < clear || dist(f.points[i+1]) < clear {
		return false
	}
	return !slices.ContainsFunc(f.hops, func(h [2]int) bool { return dist(h) < int(2*diagram.HopRadius) })
}

// The height of a label's mask, and how far it is from its line.
const (
	maskH   = 12
	maskGap = 6
)

// taken are the rectangles a label may not cover: the shapes, the texts
// beside them, the names of the lanes, and each piece of each route.
func (wf *workflow) taken() []rect {
	var out []rect
	for _, s := range wf.shapes {
		out = append(out, rect{s.x, s.y, s.right(), s.bottom()})
		for _, c := range wf.captions(s) {
			out = append(out, c.box)
		}
	}
	for _, l := range wf.lanes {
		x := laneX + 8
		out = append(out, rect{x, l.y + 4, x + int(laneName(l).Width(mono)) + 1, l.y + 16})
	}
	for _, f := range wf.drawn() {
		for i := 0; i+1 < len(f.points); i++ {
			p, q := f.points[i], f.points[i+1]
			out = append(out, rect{min(p[0], q[0]) - 1, min(p[1], q[1]) - 1, max(p[0], q[0]) + 1, max(p[1], q[1]) + 1})
		}
	}
	return out
}

// placeLabels puts each label on a mask 6 clear of its line: above a level
// piece or beside an upright one, on the longest piece that has room, as
// near the middle of the piece as it can be.
func (wf *workflow) placeLabels() {
	taken := wf.taken()
	for _, f := range wf.flows {
		if f.label == "" {
			continue
		}
		m := f.place(taken)
		f.mask = &m
		taken = append(taken, m)
	}
}

// place is the mask of the flow's label, clear of what is taken; where
// nothing is clear, it is above the middle of the longest piece, so the
// label is still written.
func (f *flow) place(taken []rect) rect {
	w := grid4(int(math.Ceil(diagram.Word(diagram.ArrowLabel, 0, 0, f.label).Width(mono))) + 8)
	long := func(i int) int {
		p, q := f.points[i], f.points[i+1]
		return max(p[0]-q[0], q[0]-p[0]) + max(p[1]-q[1], q[1]-p[1])
	}
	// masks are the places beside a point of piece i.
	masks := func(i, off int) []rect {
		p, q := f.points[i], f.points[i+1]
		cx, cy := (p[0]+q[0])/2, (p[1]+q[1])/2
		if p[1] == q[1] {
			return []rect{{cx + off - w/2, cy - maskGap - maskH, cx + off + w/2, cy - maskGap}}
		}
		return []rect{{cx + maskGap, cy + off - maskH/2, cx + maskGap + w, cy + off + maskH/2},
			{cx - maskGap - w, cy + off - maskH/2, cx - maskGap, cy + off + maskH/2}}
	}
	var pieces []int
	for i := 0; i+1 < len(f.points); i++ {
		pieces = append(pieces, i)
	}
	slices.SortStableFunc(pieces, func(a, b int) int { return long(b) - long(a) })
	for _, i := range pieces {
		for d := 0; d <= long(i)/2; d += 4 {
			for _, m := range append(masks(i, -d), masks(i, d)...) {
				if m.x0 >= laneX && m.y0 >= laneX && !slices.ContainsFunc(taken, m.meets) {
					return m
				}
			}
		}
	}
	return masks(pieces[0], 0)[0]
}
