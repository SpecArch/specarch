package diagram

import (
	"math"
	"sort"
)

// The graph layout, for flowcharts, state diagrams and entity diagrams:
// layered, as Sugiyama's method lays a directed graph out. A cycle is
// broken at the arrows that lead back, each node takes the rank of the
// longest path to it, every arrow is cut into one link per rank with a
// point between ranks, a label being such a point the size of its text,
// the nodes of a rank are ordered to cross fewer links, and each is
// placed as near the mean of its neighbours as the order allows. Every
// step reads the nodes and arrows in the order the source gives them, so
// one source always gives one drawing.

// vertex is a node of the layout: a node of the diagram, or a point of an
// arrow between two ranks.
type vertex struct {
	n     *Node
	lines []string // a node's or a label's text
	w, h  float64
	rank  int
	lane  int
	pos   int // its index in its rank
	cross float64
	main  float64
	label *Edge // the arrow whose label this point carries
	attrW [3]float64
	index int
	// maskW and maskH are the size of a label's mask; the label's vertex
	// is larger across the ranks by the gap to its line.
	maskW, maskH float64
	back         bool    // a point of an arrow that leads back
	loop         float64 // the room a node's loops take after it across the ranks
	// loopMain is the room the labels of a node's loops take along the
	// ranks: its rank is at least this long, so the masks stay clear of
	// the channels.
	loopMain float64
	loops    int // how many loops the node has
	// loopAlong is the length of the masks of the node's loops along the
	// ranks, one after the other; loopBeyond is the room of the largest
	// one across the ranks, with its gap to the outermost loop.
	loopAlong, loopBeyond float64
}

// link joins two vertices of adjacent ranks.
type link struct{ a, b int }

// chain is an arrow cut into its vertices, from its first rank to its
// last, and whether it runs against its arrow.
type chain struct {
	e        *Edge
	vs       []int
	reversed bool
}

// The sizes of the layout, in layout units, each a multiple of the 4-unit
// grid (docs/diagram-style.md, point 6).
const (
	padX     = 12.0
	padY     = 8.0
	nodeMax  = 160.0
	labelMax = 148.0
	gapCross = 20.0
	gapDummy = 12.0
	laneGap  = 32.0
	attrRow  = 12.0
	headRow  = 28.0 // an entity's header: its tag and its name
	tagTop   = 28.0 // the room a tag takes above a boxed node's name
	zoneHead = 16.0 // the room a zone's name takes
	radius   = 6.0  // the corner of a node box
)

// boxed says whether a node is drawn as a box with the treatment of its
// class: a node whose class SpecArch knows.
func (n *Node) boxed() bool {
	_, ok := classOf(n.Class)
	return ok && n.Shape != Start && n.Shape != End && n.Shape != Table
}

// tagWidth is the width of a tag chip.
func tagWidth(m Measure, tag string) float64 {
	return grid(tracked(m, tag, tagSize, Eyebrow, tagTrack) + 12)
}

// measureNode gives a vertex of a node its text and size, each size on
// the 4-unit grid.
func measureNode(m Measure, n *Node, v *vertex) {
	if n.Shape == Table {
		v.lines = []string{n.ID}
		nameW := m(n.ID, nodeSize, NodeName) + 2*(tagWidth(m, entityTag)+16)
		for _, a := range n.Attrs {
			v.attrW[0] = math.Max(v.attrW[0], m(a.Type, subSize, Sublabel))
			v.attrW[1] = math.Max(v.attrW[1], m(a.Name, subSize, Sublabel))
			v.attrW[2] = math.Max(v.attrW[2], m(a.Keys, subSize, Sublabel))
		}
		rows := v.attrW[0] + v.attrW[1] + v.attrW[2] + 2*padX + 16
		v.w = grid(math.Max(math.Max(nameW, rows), 80))
		v.h = grid(headRow + float64(len(n.Attrs))*attrRow + 4)
		return
	}
	switch n.Shape {
	case Start:
		v.w, v.h = 12, 12
		return
	case End:
		v.w, v.h = 16, 16
		return
	}
	if n.boxed() {
		c, _ := classOf(n.Class)
		v.lines = wrap(m, n.Label, nodeSize, NodeName, nodeMax)
		tw := widest(m, v.lines, nodeSize, NodeName)
		th := float64(len(v.lines)) * nodeSize * lead
		top := padY
		w := tw + 2*padX + 8
		if c.Tag != "" {
			top = tagTop
			w = math.Max(w, tagWidth(m, c.Tag)+16)
		}
		v.w, v.h = grid(math.Max(w, 80)), grid(top+th+padY+4)
		return
	}
	max := nodeMax
	if n.Shape == Diamond {
		max = 80
	}
	v.lines = wrap(m, n.Label, nodeSize, NodeName, max)
	tw := widest(m, v.lines, nodeSize, NodeName)
	th := float64(len(v.lines)) * nodeSize * lead
	w, h := tw+2*padX, th+2*padY
	switch n.Shape {
	case Stadium:
		w += h / 2
	case Circle:
		d := math.Max(tw, th) + 16
		w, h = d, d
	case Cylinder:
		h += 8
	case Subroutine:
		w += 12
	case Diamond:
		w, h = tw+th*1.2+24, th+tw*0.35+16
	case Hexagon:
		w += h * 0.6
	case Parallelogram, Trapezoid:
		w += h * 0.7
	case Asymmetric:
		w += h * 0.45
	}
	v.w, v.h = grid(w), grid(h)
}

// graph lays a flowchart, a state diagram or an entity diagram out across
// (LR) or down (TD).
func (d *Diagram) graph(m Measure, dir string, fit Fit) *Drawing {
	across := dir == "LR"
	var vs []*vertex
	of := map[string]int{}
	for i, n := range d.Nodes {
		v := &vertex{n: n, index: i, lane: n.Group + 1}
		measureNode(m, n, v)
		of[n.ID] = len(vs)
		vs = append(vs, v)
	}
	// mainSize and crossSize are a vertex's size along and across the
	// ranks.
	mainSize := func(v *vertex) float64 {
		if across {
			return math.Max(v.w, v.loopMain)
		}
		return math.Max(v.h, v.loopMain)
	}
	crossSize := func(v *vertex) float64 {
		if across {
			return v.h
		}
		return v.w
	}

	// The arrows between two nodes, and the loops of a node on itself.
	var edges, loops []*Edge
	linked := make([]bool, len(vs))
	for _, e := range d.Edges {
		if e.From == e.To {
			loops = append(loops, e)
			continue
		}
		edges = append(edges, e)
		linked[of[e.From]], linked[of[e.To]] = true, true
	}

	// A node with several loops is long enough along the ranks for the two
	// ports of each: loopPorts apart, portEdge from a corner, and on a
	// round or pointed side within its middle half. Such a node grows in
	// both directions, so it keeps its shape.
	for _, e := range loops {
		vs[of[e.From]].loops++
	}
	for _, v := range vs {
		if v.loops < 2 {
			continue
		}
		side, need := &v.h, 2*portEdge+2*loopPorts*float64(v.loops)
		if across {
			side = &v.w
		}
		if boxLike(v.n, !across) {
			*side = math.Max(*side, need)
		} else if need = 4 * loopPorts * float64(v.loops); *side < need {
			f := need / *side
			v.w, v.h = grid(v.w*f), grid(v.h*f)
		}
	}

	// Break the cycles: an arrow to a node on the path of the depth-first
	// walk leads back, and is ranked the other way.
	out := make([][]int, len(vs))
	for i, e := range edges {
		out[of[e.From]] = append(out[of[e.From]], i)
	}
	back := make([]bool, len(edges))
	state := make([]int, len(vs)) // 0 not seen, 1 on the path, 2 done
	var walk func(u int)
	walk = func(u int) {
		state[u] = 1
		for _, i := range out[u] {
			w := of[edges[i].To]
			switch state[w] {
			case 0:
				walk(w)
			case 1:
				back[i] = true
			}
		}
		state[u] = 2
	}
	// Start from the nodes no arrow reaches, then any left.
	reached := make([]bool, len(vs))
	for _, e := range edges {
		reached[of[e.To]] = true
	}
	for u := range vs {
		if linked[u] && !reached[u] && state[u] == 0 {
			walk(u)
		}
	}
	for u := range vs {
		if linked[u] && state[u] == 0 {
			walk(u)
		}
	}
	dirOf := func(i int) (int, int) {
		a, b := of[edges[i].From], of[edges[i].To]
		if back[i] {
			return b, a
		}
		return a, b
	}

	// Rank: the longest path to each node, then a node no arrow reaches
	// pulled down next to the first of the nodes it leads to.
	indeg := make([]int, len(vs))
	succ := make([][]int, len(vs))
	pred := make([][]int, len(vs))
	for i := range edges {
		a, b := dirOf(i)
		indeg[b]++
		succ[a] = append(succ[a], b)
		pred[b] = append(pred[b], a)
	}
	rank := make([]int, len(vs))
	var topo []int
	queue := []int{}
	for u := range vs {
		if linked[u] && indeg[u] == 0 {
			queue = append(queue, u)
		}
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		topo = append(topo, u)
		for _, w := range succ[u] {
			rank[w] = max(rank[w], rank[u]+1)
			indeg[w]--
			if indeg[w] == 0 {
				queue = append(queue, w)
			}
		}
	}
	for i := len(topo) - 1; i >= 0; i-- {
		u := topo[i]
		if len(pred[u]) == 0 && len(succ[u]) > 0 {
			lo := math.MaxInt
			for _, w := range succ[u] {
				lo = min(lo, rank[w])
			}
			rank[u] = lo - 1
		}
	}
	for u, v := range vs {
		v.rank = rank[u] * 2
	}

	// Cut each arrow into one link per rank; the point after its first
	// rank carries its label.
	var chains []chain
	var links []link
	for i, e := range edges {
		a, b := dirOf(i)
		c := chain{e: e, vs: []int{a}, reversed: back[i]}
		prev := a
		for r := vs[a].rank + 1; r < vs[b].rank; r++ {
			p := &vertex{rank: r, lane: vs[a].lane, index: len(vs)}
			p.back = back[i]
			if r == vs[a].rank+1 && e.Label != "" {
				// The label stands beside its line, maskGap clear of it:
				// right of a line down, above a line across.
				p.label = e
				p.lines = wrap(m, e.Label, labelSize, ArrowLabel, labelMax)
				p.maskW = grid(widestTracked(m, p.lines, labelSize, ArrowLabel, labelTrack) + 8)
				p.maskH = grid(float64(len(p.lines))*labelSize*lead + 4)
				p.w, p.h = grid(p.maskW+maskGap), p.maskH
				if across {
					p.w, p.h = p.maskW, grid(p.maskH+maskGap)
				}
			}
			vs = append(vs, p)
			links = append(links, link{prev, len(vs) - 1})
			c.vs = append(c.vs, len(vs)-1)
			prev = len(vs) - 1
		}
		links = append(links, link{prev, b})
		c.vs = append(c.vs, b)
		chains = append(chains, c)
	}
	// Each end of a relation writes its cardinality beside its line: an
	// entity's side is long enough for a pitch per end, so no text lies
	// on the line of the end beside it.
	if d.Kind == Entity {
		pitch := cardinalityPitch(m, across)
		count := map[[2]int]int{}
		for _, c := range chains {
			count[[2]int{c.vs[0], 1}]++
			count[[2]int{c.vs[len(c.vs)-1], -1}]++
		}
		for key, n := range count {
			v := vs[key[0]]
			if v.n == nil || n < 2 {
				continue
			}
			need := grid(float64(n+1) * pitch)
			if across {
				v.h = math.Max(v.h, need)
			} else {
				v.w = math.Max(v.w, need)
			}
		}
	}

	// The ranks, each in the order of the source, lanes kept together.
	top := 0
	for i, v := range vs {
		if i < len(d.Nodes) && !linked[i] {
			continue
		}
		top = max(top, v.rank)
	}
	ranks := make([][]int, top+1)
	for i, v := range vs {
		if i < len(d.Nodes) && !linked[i] {
			continue
		}
		ranks[v.rank] = append(ranks[v.rank], i)
	}
	up := make([][]int, len(vs))   // neighbours one rank before
	down := make([][]int, len(vs)) // neighbours one rank after
	for _, l := range links {
		down[l.a] = append(down[l.a], l.b)
		up[l.b] = append(up[l.b], l.a)
	}
	setPos := func() {
		for _, r := range ranks {
			for i, u := range r {
				vs[u].pos = i
			}
		}
	}
	setPos()
	order := func(r []int, nb [][]int) {
		key := make(map[int]float64, len(r))
		for _, u := range r {
			if len(nb[u]) == 0 {
				key[u] = float64(vs[u].pos)
				continue
			}
			s := 0.0
			for _, w := range nb[u] {
				s += float64(vs[w].pos)
			}
			key[u] = s / float64(len(nb[u]))
		}
		sort.SliceStable(r, func(i, j int) bool {
			a, b := vs[r[i]], vs[r[j]]
			if a.lane != b.lane {
				return a.lane < b.lane
			}
			return key[r[i]] < key[r[j]]
		})
		for i, u := range r {
			vs[u].pos = i
		}
	}
	for _, r := range ranks {
		sort.SliceStable(r, func(i, j int) bool { return vs[r[i]].lane < vs[r[j]].lane })
	}
	setPos()
	best := crossings(ranks, down, vs)
	saved := snapshot(ranks)
	for round := 0; round < 6 && best > 0; round++ {
		if round%2 == 0 {
			for r := 1; r < len(ranks); r++ {
				order(ranks[r], up)
			}
		} else {
			for r := len(ranks) - 2; r >= 0; r-- {
				order(ranks[r], down)
			}
		}
		if c := crossings(ranks, down, vs); c < best {
			best, saved = c, snapshot(ranks)
		}
	}
	ranks = saved
	// An arrow that leads back goes round the outside of the ranks: its
	// points stand after the rest of their lane.
	for _, r := range ranks {
		sort.SliceStable(r, func(i, j int) bool {
			a, b := vs[r[i]], vs[r[j]]
			if a.lane != b.lane {
				return a.lane < b.lane
			}
			return !a.back && b.back
		})
	}
	setPos()

	// A node's loops stand beside it, after it across the ranks, one
	// round the other, with their labels beyond the outermost one, one
	// after the other along the ranks. Across the ranks the node keeps
	// room for each loop and the largest label. Along them its rank keeps
	// room for the whole row of masks, centred on the node, with a grid
	// step on each side for the snap of the node to the grid.
	loopLabel := func(e *Edge) (ls []string, along, beyond float64) {
		if e.Label == "" {
			return nil, 0, 0
		}
		ls = wrap(m, e.Label, labelSize, ArrowLabel, labelMax)
		mw := grid(widestTracked(m, ls, labelSize, ArrowLabel, labelTrack) + 8)
		mh := grid(float64(len(ls))*labelSize*lead + 4)
		if across {
			return ls, mw, mh
		}
		return ls, mh, mw
	}
	for _, e := range loops {
		v := vs[of[e.From]]
		if _, along, beyond := loopLabel(e); e.Label != "" {
			if v.loopAlong > 0 {
				v.loopAlong += loopGap
			}
			v.loopAlong += along
			v.loopBeyond = math.Max(v.loopBeyond, maskGap+beyond)
			v.loopMain = v.loopAlong + 8
		}
		v.loop = grid(loopReach + float64(v.loops-1)*loopStep + 4 + v.loopBeyond)
	}

	// Place each rank's vertices across, each as near the mean of its
	// neighbours as the order and the gaps allow.
	gap := func(a, b *vertex) float64 {
		g := gapCross
		if a.n == nil && a.label == nil || b.n == nil && b.label == nil {
			g = gapDummy
		}
		if a.lane != b.lane {
			g += laneGap
		}
		return g + a.loop
	}
	for _, r := range ranks {
		c := 0.0
		for i, u := range r {
			if i > 0 {
				c += crossSize(vs[r[i-1]])/2 + gap(vs[r[i-1]], vs[u]) + crossSize(vs[u])/2
			}
			vs[u].cross = c
		}
	}
	place := func(r []int, nb [][]int) {
		want := make([]float64, len(r))
		for i, u := range r {
			want[i] = vs[u].cross
			if len(nb[u]) > 0 {
				s := 0.0
				for _, w := range nb[u] {
					s += vs[w].cross
				}
				want[i] = s / float64(len(nb[u]))
			}
		}
		sep := make([]float64, len(r))
		for i := 1; i < len(r); i++ {
			sep[i] = sep[i-1] + crossSize(vs[r[i-1]])/2 + gap(vs[r[i-1]], vs[r[i]]) + crossSize(vs[r[i]])/2
		}
		got := isotonic(want, sep)
		for i, u := range r {
			vs[u].cross = got[i]
		}
	}
	for round := 0; round < 8; round++ {
		if round%2 == 0 {
			for r := 1; r < len(ranks); r++ {
				place(ranks[r], up)
			}
		} else {
			for r := len(ranks) - 2; r >= 0; r-- {
				place(ranks[r], down)
			}
		}
	}
	// Place the ranks along: each channel between two ranks as wide as
	// widths says.
	rankGap := 24.0
	if !across && len(d.Groups) > 0 {
		rankGap = 32
	}
	rankEnd := make([]float64, len(ranks))
	placeAlong := func(widths []float64) {
		at := 0.0
		for r, members := range ranks {
			size := 0.0
			for _, u := range members {
				size = math.Max(size, mainSize(vs[u]))
			}
			if r > 0 {
				at += widths[r-1]
			}
			for _, u := range members {
				vs[u].main = at + size/2
			}
			at += size
			rankEnd[r] = at
		}
	}
	widths := make([]float64, len(ranks))
	for r := range widths {
		widths[r] = rankGap
	}
	placeAlong(widths)
	// A vertex's centre, with its origin on the 4-unit grid.
	snap := func(c, size float64) float64 { return math.Round((c-size/2)/4)*4 + size/2 }
	xy := func(v *vertex) (float64, float64) {
		if across {
			return snap(v.main, v.w), snap(v.cross, v.h)
		}
		return snap(v.cross, v.w), snap(v.main, v.h)
	}

	// A subgraph's frame holds only its own nodes: a lane whose frame
	// would cover a node or a frame laid out before it moves across, past
	// what it covers.
	type span struct{ m0, m1, c0, c1 float64 }
	boxOf := func(v *vertex) span {
		return span{v.main - mainSize(v)/2, v.main + mainSize(v)/2, v.cross - crossSize(v)/2, v.cross + crossSize(v)/2 + v.loop}
	}
	var laneIDs []int
	members := map[int][]int{}
	for _, r := range ranks {
		for _, u := range r {
			if vs[u].n == nil {
				continue
			}
			l := vs[u].lane
			if _, ok := members[l]; !ok {
				laneIDs = append(laneIDs, l)
			}
			members[l] = append(members[l], u)
		}
	}
	sort.Ints(laneIDs)
	title := zoneHead
	var placed []span
	for _, l := range laneIDs {
		var f span
		for k, u := range members[l] {
			b := boxOf(vs[u])
			if k == 0 {
				f = b
				continue
			}
			f = span{math.Min(f.m0, b.m0), math.Max(f.m1, b.m1), math.Min(f.c0, b.c0), math.Max(f.c1, b.c1)}
		}
		if l > 0 {
			f.m0, f.m1, f.c0, f.c1 = f.m0-8, f.m1+8, f.c0-8, f.c1+8
			if across {
				f.c0 -= title
			} else {
				f.m0 -= title
			}
		}
		// The shift only grows, and each frame gives one value for it, so the
		// loop ends. After the move past a frame, a rounding error can leave
		// f.c0+shift under that frame's limit; the same shift is then no move.
		shift := 0.0
		for moved := true; moved; {
			moved = false
			for _, o := range placed {
				past := o.c1 + 12 - f.c0
				if past > shift && f.m0 < o.m1+8 && o.m0 < f.m1+8 && f.c0+shift < o.c1+12 && o.c0 < f.c1+shift+12 {
					shift = past
					moved = true
				}
			}
		}
		if shift != 0 {
			for _, r := range ranks {
				for _, u := range r {
					if vs[u].lane == l {
						vs[u].cross += shift
					}
				}
			}
		}
		f.c0, f.c1 = f.c0+shift, f.c1+shift
		if l > 0 {
			placed = append(placed, f)
		} else {
			for _, u := range members[l] {
				placed = append(placed, boxOf(vs[u]))
			}
		}
	}

	// The connectors (docs/diagram-style.md, point 5). Each arrow has a
	// cross per vertex of its chain: its ports on its two nodes, and its
	// line through each point between them.
	crossOf := func(v *vertex) float64 {
		x, y := xy(v)
		if across {
			return y
		}
		return x
	}
	lineCross := func(v *vertex) float64 {
		c := crossOf(v)
		if v.label != nil {
			if across {
				return c + v.h/2
			}
			return c - v.w/2
		}
		return c
	}
	crosses := make([][]float64, len(chains))
	for ci, c := range chains {
		crosses[ci] = make([]float64, len(c.vs))
		for k, u := range c.vs {
			crosses[ci][k] = lineCross(vs[u])
		}
	}
	// The ports: an arrow leaves its first node on the side after it and
	// meets its last node on the side before it.
	type end struct {
		chain, at int
		toward    float64
	}
	faces := map[[2]int][]end{}
	var faceKeys [][2]int
	for ci, c := range chains {
		last := len(c.vs) - 1
		for _, e := range []end{{ci, 0, crosses[ci][1]}, {ci, last, crosses[ci][last-1]}} {
			side := 1
			if e.at > 0 {
				side = -1
			}
			key := [2]int{c.vs[e.at], side}
			if _, ok := faces[key]; !ok {
				faceKeys = append(faceKeys, key)
			}
			faces[key] = append(faces[key], e)
		}
	}
	for _, key := range faceKeys {
		ends := faces[key]
		sort.SliceStable(ends, func(i, j int) bool { return ends[i].toward < ends[j].toward })
		v := vs[key[0]]
		toward := make([]float64, len(ends))
		for i, e := range ends {
			toward[i] = e.toward
		}
		size := crossSize(v)
		for i, at := range spreadPorts(crossOf(v)-size/2, size, boxLike(v.n, across), toward) {
			crosses[ends[i].chain][ends[i].at] = at
		}
	}
	// An end alone on a straight side meets the line it comes from: once
	// every port and point is placed, it takes its neighbour's final
	// place, so it draws no small jog.
	lone := func(ci, at int) (*vertex, bool) {
		side := 1
		if at > 0 {
			side = -1
		}
		v := vs[chains[ci].vs[at]]
		return v, len(faces[[2]int{chains[ci].vs[at], side}]) == 1 && boxLike(v.n, across)
	}
	follows := func(ci, at int, t float64) bool {
		v, ok := lone(ci, at)
		size := crossSize(v)
		return ok && t >= crossOf(v)-size/2+portEdge && t <= crossOf(v)+size/2-portEdge
	}
	// The points of a chain that stand a few units apart move onto one
	// line, so the chain draws no small jog. Of the lines its ports and
	// points run on, the one that leaves the fewest turns wins, where it
	// keeps each point in its rank's order, gapDummy clear of its
	// neighbours and inside the drawing; with no gain the points stay.
	// A point moves only its line and its label's mask, off the grid if
	// need be: the grid is for the nodes.
	moved := make([]float64, len(vs))
	posOf := make([]int, len(vs))
	low, high := math.Inf(1), math.Inf(-1)
	extent := func(u int) (float64, float64) {
		v := vs[u]
		c := crossOf(v) + moved[u]
		return c - crossSize(v)/2, c + crossSize(v)/2 + v.loop
	}
	for _, r := range ranks {
		for i, u := range r {
			posOf[u] = i
			l, h := extent(u)
			low, high = math.Min(low, l), math.Max(high, h)
		}
	}
	// fitsAt says whether point u may take the line t: in its rank's
	// order, gapDummy clear of its neighbours and inside the drawing.
	fitsAt := func(u int, t float64) bool {
		keep := moved[u]
		defer func() { moved[u] = keep }()
		moved[u] = t - lineCross(vs[u])
		l, h := extent(u)
		r := ranks[vs[u].rank]
		i := posOf[u]
		if l < low-0.01 || h > high+0.01 {
			return false
		}
		if i > 0 {
			if _, oh := extent(r[i-1]); l < oh+gapDummy-0.01 {
				return false
			}
		}
		if i+1 < len(r) {
			if ol, _ := extent(r[i+1]); h > ol-gapDummy+0.01 {
				return false
			}
		}
		return true
	}
	for ci, c := range chains {
		last := len(c.vs) - 1
		if last < 2 {
			continue
		}
		// cost counts the small jogs of a chain first (two turns less
		// than 2*6 apart, which leaves no room for a turn's radius), then
		// its turns. An end that follows its line costs nothing.
		cost := func(cs []float64) (int, int) {
			jogs, turns := 0, 0
			for k := 0; k < last; k++ {
				d := math.Abs(cs[k+1] - cs[k])
				if d < 0.5 || k == 0 && follows(ci, 0, cs[1]) || k == last-1 && follows(ci, last, cs[last-1]) {
					continue
				}
				turns++
				if d < 12 {
					jogs++
				}
			}
			return jogs, turns
		}
		better := func(cand, cs []float64) bool {
			cj, ct := cost(cand)
			j, t := cost(cs)
			return cj < j || cj == j && ct < t
		}
		set := func(j int, t float64) {
			moved[c.vs[j]] = t - lineCross(vs[c.vs[j]])
			crosses[ci][j] = t
		}
		// The whole chain on one line first, then each point on the line
		// of a neighbour, while that lowers the cost.
		var best []float64
		for _, t := range crosses[ci] {
			cand := append([]float64(nil), crosses[ci]...)
			fits := true
			for j := 1; j < last && fits; j++ {
				cand[j] = t
				fits = fitsAt(c.vs[j], t)
			}
			ref := crosses[ci]
			if best != nil {
				ref = best
			}
			if fits && better(cand, ref) {
				best = cand
			}
		}
		for j := 1; best != nil && j < last; j++ {
			set(j, best[j])
		}
		for round := 0; round < last; round++ {
			changed := false
			for j := 1; j < last; j++ {
				for _, t := range []float64{crosses[ci][j-1], crosses[ci][j+1]} {
					if math.Abs(t-crosses[ci][j]) < 0.5 || !fitsAt(c.vs[j], t) {
						continue
					}
					cand := append([]float64(nil), crosses[ci]...)
					cand[j] = t
					if better(cand, crosses[ci]) {
						set(j, t)
						changed = true
					}
				}
			}
			if !changed {
				break
			}
		}
	}
	for _, key := range faceKeys {
		e := faces[key][0]
		v, ok := lone(e.chain, e.at)
		if !ok {
			continue
		}
		next := e.at + 1
		if e.at > 0 {
			next = e.at - 1
		}
		size := crossSize(v)
		crosses[e.chain][e.at] = spreadPorts(crossOf(v)-size/2, size, true, []float64{crosses[e.chain][next]})[0]
	}
	// A port that stands less than 12 from the line it meets would draw a
	// jog with no room for a turn's radius: it moves onto that line when it
	// keeps its order among the ports of its side, trackGap from each and
	// inside the part of the side ports may take (portEdge from a corner,
	// the middle half of a round or pointed side).
	for _, key := range faceKeys {
		ends := faces[key]
		if len(ends) < 2 {
			continue
		}
		v := vs[key[0]]
		size := crossSize(v)
		lo, hi := crossOf(v)-size/2+portEdge, crossOf(v)+size/2-portEdge
		if !boxLike(v.n, across) {
			lo, hi = crossOf(v)-size/4, crossOf(v)+size/4
		}
		for _, e := range ends {
			next := e.at + 1
			if e.at > 0 {
				next = e.at - 1
			}
			at, t := crosses[e.chain][e.at], crosses[e.chain][next]
			if d := math.Abs(t - at); d < 0.5 || d >= 12 || t < lo || t > hi {
				continue
			}
			ok := true
			for _, o := range ends {
				if o == e {
					continue
				}
				s := crosses[o.chain][o.at]
				if math.Abs(t-s) < trackGap-0.01 || (t-s)*(at-s) < 0 {
					ok = false
					break
				}
			}
			if ok {
				crosses[e.chain][e.at] = t
			}
		}
	}
	// A piece whose two ends are less than half a unit apart runs
	// straight; every other piece turns on a track of its channel.
	channels := make([][]*piece, len(ranks))
	straight := make([][]float64, len(ranks))
	pieceOf := make([][]*piece, len(chains))
	for ci, c := range chains {
		cs := crosses[ci]
		pieceOf[ci] = make([]*piece, len(c.vs)-1)
		for k := 0; k+1 < len(cs); k++ {
			r := vs[c.vs[k]].rank
			if math.Abs(cs[k+1]-cs[k]) < 0.5 {
				cs[k+1] = cs[k]
				straight[r] = append(straight[r], cs[k])
				continue
			}
			p := &piece{chain: ci, link: k, a: cs[k], b: cs[k+1]}
			channels[r] = append(channels[r], p)
			pieceOf[ci][k] = p
		}
	}
	stub := stubMin
	if d.Kind == Entity {
		stub = math.Max(stub, cardinalityRoom(m, across))
	}
	tracks := make([]int, len(ranks))
	for r := range channels {
		tracks[r] = assignTracks(channels[r], straight[r])
		widths[r] = channelWidth(rankGap, stub, tracks[r])
	}
	placeAlong(widths)

	g := &Drawing{}
	for _, n := range d.Nodes {
		if n.Shape != Start && n.Shape != End {
			g.Names = append(g.Names, n.Label)
		}
	}
	box := func(v *vertex) (float64, float64, float64, float64) {
		x, y := xy(v)
		return x - v.w/2, y - v.h/2, v.w, v.h
	}

	// The nodes no arrow touches, in a grid per subgraph below the rest:
	// below each node with its loops, and across, below each line too. An
	// arrow that leads back runs outside the nodes, and a piece cut in two
	// (cutCycles) can turn outside both its ends.
	var bottom, right float64
	hasLinked := false
	for i := range d.Nodes {
		if linked[i] {
			x, y, w, h := box(vs[i])
			// Down, a loop stands beside its node, and its label can be
			// taller than the node.
			under := math.Max(0, vs[i].loopMain-h) / 2
			if across {
				under = vs[i].loop
			}
			bottom, right = math.Max(bottom, y+h+under), math.Max(right, x+w)
			hasLinked = true
		}
	}
	if across {
		for ci := range chains {
			for _, c := range crosses[ci] {
				bottom = math.Max(bottom, c)
			}
			for _, p := range pieceOf[ci] {
				for ; p != nil; p = p.rest {
					bottom = math.Max(bottom, math.Max(p.a, p.b))
				}
			}
		}
	}
	type frame struct {
		x, y, w, h float64
		title      string
	}
	var frames []frame
	{
		blockY := 0.0
		if hasLinked {
			// The end of a loop's label can be off the 4-unit grid; a frame
			// that starts here is not.
			blockY = grid(bottom) + 24
		}
		limit := math.Max(right, fit.Width)
		if limit == 0 {
			limit = 480
		}
		bx, rowH := 0.0, 0.0
		for gi := -1; gi < len(d.Groups); gi++ {
			var members []int
			for i, n := range d.Nodes {
				if !linked[i] && n.Group == gi {
					members = append(members, i)
				}
			}
			if len(members) == 0 {
				continue
			}
			// A cell holds a node and the room of its loops, which stand
			// after it across the ranks.
			long, wide, room := 0.0, 0.0, 0.0
			for _, i := range members {
				long, wide = math.Max(long, mainSize(vs[i])), math.Max(wide, crossSize(vs[i]))
				room = math.Max(room, vs[i].loop)
			}
			cw, ch := wide+room, long
			if across {
				cw, ch = long, wide+room
			}
			cw += gapCross
			ch += 12
			cols := len(members)
			for cols > 1 && float64(cols)*cw > limit-16 {
				cols--
			}
			rows := (len(members) + cols - 1) / cols
			pad, title := 0.0, 0.0
			if gi >= 0 {
				pad, title = 8, zoneHead
			}
			fw, fh := float64(cols)*cw+2*pad, float64(rows)*ch+2*pad+title
			if bx > 0 && bx+fw > limit {
				bx = 0
				blockY += rowH + 16
				rowH = 0
			}
			for k, i := range members {
				cx := bx + pad + float64(k%cols)*cw + cw/2
				cy := blockY + pad + title + float64(k/cols)*ch + ch/2
				if across {
					vs[i].main, vs[i].cross = cx, cy-room/2
				} else {
					vs[i].cross, vs[i].main = cx-room/2, cy
				}
			}
			if gi >= 0 {
				frames = append(frames, frame{bx, blockY, fw, fh, d.Groups[gi].Title})
			}
			bx += fw + 16
			rowH = math.Max(rowH, fh)
		}
	}
	// The frames of the subgraphs whose nodes are linked.
	for gi, gr := range d.Groups {
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for i, n := range d.Nodes {
			if n.Group != gi || !linked[i] {
				continue
			}
			x, y, w, h := box(vs[i])
			if across {
				h += vs[i].loop
			} else {
				w += vs[i].loop
			}
			x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x+w), math.Max(y1, y+h)
		}
		if math.IsInf(x0, 1) {
			continue
		}
		title := zoneHead
		frames = append(frames, frame{x0 - 8, y0 - 8 - title, x1 - x0 + 16, y1 - y0 + 16 + title, gr.Title})
	}
	for _, f := range frames {
		zone := Zone()
		zone.Segs = rounded(f.x, f.y, f.w, f.h, 8)
		g.path(zone)
		g.Texts = append(g.Texts, Word(Eyebrow, f.x+12, f.y+12, f.title))
	}

	// The arrows, under the nodes: each through its ports and its tracks,
	// in the direction of its arrow.
	pt := func(along, crossAt float64) Point {
		if across {
			return Point{along, crossAt}
		}
		return Point{crossAt, along}
	}
	type labelAt struct {
		lines []string
		mask  [4]float64
	}
	var labels []labelAt
	var routes []*route
	var edgeOf []*Edge
	for ci, c := range chains {
		cs := crosses[ci]
		first, last := vs[c.vs[0]], vs[c.vs[len(c.vs)-1]]
		fx, fy := xy(first)
		lx, ly := xy(last)
		pts := []Point{pt(outline(first, across, fx, fy, 1, cs[0]), cs[0])}
		for k, p := range pieceOf[ci] {
			r := vs[c.vs[k]].rank
			for ; p != nil; p = p.rest {
				t := rankEnd[r] + (widths[r]-trackGap*float64(tracks[r]-1))/2 + trackGap*float64(p.track)
				pts = append(pts, pt(t, p.a), pt(t, p.b))
			}
		}
		pts = append(pts, pt(outline(last, across, lx, ly, -1, cs[len(cs)-1]), cs[len(cs)-1]))
		pts = clean(pts)
		if c.reversed {
			for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
				pts[i], pts[j] = pts[j], pts[i]
			}
		}
		rt := &route{pts: pts, from: c.e.From, to: c.e.To, dashed: c.e.Dashed, headless: !c.e.Head}
		rt.next = [2]float64{cs[1], cs[len(cs)-2]}
		if c.reversed {
			rt.next[0], rt.next[1] = rt.next[1], rt.next[0]
		}
		rt.boxLike = [2]bool{boxLike(vs[of[c.e.From]].n, across), boxLike(vs[of[c.e.To]].n, across)}
		for k, u := range c.vs {
			v := vs[u]
			if v.label == nil {
				continue
			}
			x, y := xy(v)
			line := cs[k]
			if across {
				rt.mask = [4]float64{x - v.maskW/2, line - maskGap - v.maskH, v.maskW, v.maskH}
			} else {
				rt.mask = [4]float64{line + maskGap, y - v.maskH/2, v.maskW, v.maskH}
			}
			labels = append(labels, labelAt{v.lines, rt.mask})
		}
		routes = append(routes, rt)
		edgeOf = append(edgeOf, c.e)
	}
	// A loop stands beside its node, after it across the ranks: right of
	// it down, under it across. The loops of one node stand one round the
	// other, the first of the source innermost, and each has its own two
	// ports. Their labels stand beyond the outermost loop, in the order of
	// the source along the ranks.
	nth := map[*vertex]int{}
	labelled := map[*vertex]float64{}
	for _, e := range loops {
		v := vs[of[e.From]]
		cx, cy := xy(v)
		ls, along, beyond := loopLabel(e)
		k := nth[v]
		nth[v]++
		// The ports of a node's one loop stand loopHalf from the middle of
		// its side, or nearer on a short side. Those of several loops
		// stand loopPorts apart: the node is long enough for them.
		side, box := v.h, boxLike(v.n, true)
		if across {
			side, box = v.w, boxLike(v.n, false)
		}
		half := math.Min(loopHalf, math.Max(side/2-portEdge, 2))
		if v.loops > 1 {
			half = loopPorts * float64(k+1)
		}
		reach := loopReach + float64(k)*loopStep
		outer := loopReach + float64(v.loops-1)*loopStep
		at := labelled[v] - v.loopAlong/2
		if e.Label != "" {
			labelled[v] += along + loopGap
		}
		rt := &route{from: e.From, to: e.To, dashed: e.Dashed, headless: !e.Head}
		if across {
			far := cy + v.h/2 + reach
			rt.pts = []Point{{cx - half, outline(v, false, cx, cy, 1, cx-half)}, {cx - half, far}, {cx + half, far}, {cx + half, outline(v, false, cx, cy, 1, cx+half)}}
			rt.mask = [4]float64{cx + at, cy + v.h/2 + outer + maskGap, along, beyond}
		} else {
			far := cx + v.w/2 + reach
			rt.pts = []Point{{outline(v, true, cx, cy, 1, cy-half), cy - half}, {far, cy - half}, {far, cy + half}, {outline(v, true, cx, cy, 1, cy+half), cy + half}}
			rt.mask = [4]float64{cx + v.w/2 + outer + maskGap, cy + at, beyond, along}
		}
		rt.boxLike = [2]bool{box, box}
		if e.Label == "" {
			rt.mask = [4]float64{}
		} else {
			labels = append(labels, labelAt{ls, rt.mask})
		}
		routes = append(routes, rt)
		edgeOf = append(edgeOf, e)
	}
	placeHops(routes)
	// An arrow is link where it reaches an external, store or security
	// node, or, in a diagram with zones, where it joins two zones or a zone
	// and a node outside every zone; else muted.
	isLink := func(e *Edge) bool {
		from, to := vs[of[e.From]].n, vs[of[e.To]].n
		if len(d.Groups) > 0 {
			return from.Group != to.Group
		}
		if !to.boxed() {
			return false
		}
		c, _ := classOf(to.Class)
		return c.Treatment == External || c.Treatment == Store || c.Treatment == Security
	}
	var kinds arrowsUsed
	for i, rt := range routes {
		e := edgeOf[i]
		link := isLink(e)
		kinds.add(link, e.Dashed)
		col := Muted
		if link {
			col = Link
		}
		line := EdgeLine(Route(rt.pts, rt.hops), e.Dashed)
		line.Stroke = paint(col)
		g.path(line)
		n := len(rt.pts)
		if e.Head {
			g.arrowHead(rt.pts[n-2], rt.pts[n-1], Paint{col, 1})
		}
		if d.Kind == Entity && e.From != e.To {
			g.cardinality(m, rt.pts[0], rt.pts[1], e.Card[0])
			g.cardinality(m, rt.pts[n-1], rt.pts[n-2], e.Card[1])
		}
	}
	g.arrows = kinds.legend(false)
	for _, l := range labels {
		x, y, w, h := l.mask[0], l.mask[1], l.mask[2], l.mask[3]
		g.path(Mask(x, y, w, h))
		g.centredTracked(m, l.lines, x+w/2, y+h/2, labelSize, ArrowLabel, labelTrack, Paint{Soft, 1})
	}
	g.routes = routes

	// The nodes.
	for i, n := range d.Nodes {
		x, y, w, h := box(vs[i])
		g.Boxes = append(g.Boxes, Box{ID: n.ID, X: x, Y: y, W: w, H: h})
		g.node(m, n, vs[i], xy)
	}
	g.normalise(m)
	return g
}

// boxLike says whether the sides of a shape that arrows meet, its left
// and right across or its top and bottom down, are straight, so arrows
// can meet it anywhere along one.
func boxLike(n *Node, across bool) bool {
	if n.boxed() {
		return true
	}
	switch n.Shape {
	case Rect, Rounded, Subroutine, Table:
		return true
	case Cylinder:
		return across
	case Stadium, Hexagon, Parallelogram, Trapezoid, Asymmetric:
		return !across
	}
	return false
}

// snapshot copies the order of the ranks.
func snapshot(ranks [][]int) [][]int {
	out := make([][]int, len(ranks))
	for i, r := range ranks {
		out[i] = append([]int(nil), r...)
	}
	return out
}

// crossings counts the links that cross between each pair of adjacent
// ranks.
func crossings(ranks [][]int, down [][]int, vs []*vertex) int {
	n := 0
	for _, r := range ranks {
		var ls [][2]int
		for _, u := range r {
			for _, w := range down[u] {
				ls = append(ls, [2]int{vs[u].pos, vs[w].pos})
			}
		}
		for i := range ls {
			for j := i + 1; j < len(ls); j++ {
				if (ls[i][0]-ls[j][0])*(ls[i][1]-ls[j][1]) < 0 {
					n++
				}
			}
		}
	}
	return n
}

// isotonic places values as near want as they can be while each is at
// least sep[i]-sep[i-1] after the one before it: the least-squares fit
// by pooling adjacent violators.
func isotonic(want, sep []float64) []float64 {
	type block struct {
		sum   float64
		count int
	}
	var bs []block
	for i := range want {
		bs = append(bs, block{want[i] - sep[i], 1})
		for len(bs) > 1 {
			a, b := bs[len(bs)-2], bs[len(bs)-1]
			if a.sum/float64(a.count) <= b.sum/float64(b.count) {
				break
			}
			bs = bs[:len(bs)-2]
			bs = append(bs, block{a.sum + b.sum, a.count + b.count})
		}
	}
	out := make([]float64, 0, len(want))
	for _, b := range bs {
		v := b.sum / float64(b.count)
		for k := 0; k < b.count; k++ {
			out = append(out, v+sep[len(out)])
		}
	}
	return out
}

// tag draws a tag chip at the top left of a box, in the look of its
// treatment.
func (g *Drawing) tag(m Measure, word string, x, y float64, t Treatment) {
	p, tx := TagChip(m, word, x, y, t)
	g.path(p)
	g.Texts = append(g.Texts, tx)
}

// TagChip is the tag chip of a box whose top left corner is (x, y), in
// the look of its treatment: 8 units in and 6 down.
func TagChip(m Measure, word string, x, y float64, t Treatment) (Path, Text) {
	lk := looks[t]
	stroke := lk.tagStroke
	tw := tagWidth(m, word)
	return Path{Segs: rounded(x+8, y+6, tw, 12, 2), Stroke: &stroke, Width: 0.8},
		Text{X: x + 8 + (tw-tracked(m, word, tagSize, Eyebrow, tagTrack))/2, Y: y + 14.5, Size: tagSize, Type: Eyebrow, Paint: lk.tagFg, Track: tagTrack, S: word}
}

// Shape is the fill and the stroke of a node of a treatment, for a writer
// that gives it its own outline.
func (t Treatment) Shape() Path {
	lk := looks[t]
	fill, stroke := lk.fill, lk.stroke
	return Path{Fill: &fill, Stroke: &stroke, Width: 1, Dash: lk.dash}
}

// node draws a node: a box in the treatment of its class, with its tag;
// else in its shape, in the backend treatment, with its text.
func (g *Drawing) node(m Measure, n *Node, v *vertex, xy func(*vertex) (float64, float64)) {
	cx, cy := xy(v)
	x, y, w, h := cx-v.w/2, cy-v.h/2, v.w, v.h
	treatment := Backend
	if c, ok := classOf(n.Class); ok {
		treatment = c.Treatment
	}
	lk := looks[treatment]
	fill, edge := lk.fill, lk.stroke
	shape := func(s []Seg) { g.path(Path{Segs: s, Fill: &fill, Stroke: &edge, Width: 1, Dash: lk.dash}) }
	if n.boxed() {
		c, _ := classOf(n.Class)
		// A paper box under a translucent fill, so nothing shows through.
		g.path(Path{Segs: rounded(x, y, w, h, radius), Fill: paint(Paper)})
		shape(rounded(x, y, w, h, radius))
		top := padY
		if c.Tag != "" {
			g.tag(m, c.Tag, x, y, treatment)
			top = tagTop
		}
		g.centred(m, v.lines, cx, y+top+(h-top-padY)/2, nodeSize, NodeName, Paint{Ink, 1})
		return
	}
	switch n.Shape {
	case Start:
		g.path(Path{Segs: ellipse(cx, cy, w/2, h/2), Fill: paint(Ink)})
		return
	case End:
		g.path(Path{Segs: ellipse(cx, cy, w/2, h/2), Fill: paint(Paper), Stroke: paint(Ink), Width: 1.2})
		g.path(Path{Segs: ellipse(cx, cy, w/2-3.5, h/2-3.5), Fill: paint(Ink)})
		return
	case Table:
		shape(rounded(x, y, w, h, radius))
		g.path(Path{Segs: []Seg{{'M', []Point{{x, y + headRow}}}, {'L', []Point{{x + w, y + headRow}}}}, Stroke: paint(Ink), Width: 0.8})
		g.tag(m, entityTag, x, y, treatment)
		g.centred(m, []string{n.ID}, cx, y+headRow/2, nodeSize, NodeName, Paint{Ink, 1})
		ry := y + headRow + 2
		for _, a := range n.Attrs {
			base := ry + subSize + 0.5
			g.Texts = append(g.Texts, Text{X: x + padX, Y: base, Size: subSize, Type: Sublabel, Paint: Paint{Muted, 1}, S: a.Type})
			g.Texts = append(g.Texts, Text{X: x + padX + v.attrW[0] + 8, Y: base, Size: subSize, Type: Sublabel, Paint: Paint{Ink, 1}, S: a.Name})
			if a.Keys != "" {
				g.Texts = append(g.Texts, Text{X: x + padX + v.attrW[0] + v.attrW[1] + 16, Y: base, Size: subSize, Type: Sublabel, Paint: Paint{Muted, 1}, S: a.Keys})
			}
			ry += attrRow
		}
		return
	case Rect:
		shape(rect(x, y, w, h))
	case Rounded:
		shape(rounded(x, y, w, h, radius))
	case Stadium:
		shape(rounded(x, y, w, h, h/2))
	case Circle:
		shape(ellipse(cx, cy, w/2, h/2))
	case Cylinder:
		ry := 4.0
		k := ry * kappa
		hw := w / 2
		shape([]Seg{
			{'M', []Point{{x, y + ry}}},
			{'C', []Point{{x, y + ry - k}, {cx - hw*kappa, y}, {cx, y}}},
			{'C', []Point{{cx + hw*kappa, y}, {x + w, y + ry - k}, {x + w, y + ry}}},
			{'L', []Point{{x + w, y + h - ry}}},
			{'C', []Point{{x + w, y + h - ry + k}, {cx + hw*kappa, y + h}, {cx, y + h}}},
			{'C', []Point{{cx - hw*kappa, y + h}, {x, y + h - ry + k}, {x, y + h - ry}}},
			{'Z', nil},
		})
		g.path(Path{Segs: []Seg{
			{'M', []Point{{x, y + ry}}},
			{'C', []Point{{x, y + ry + k}, {cx - hw*kappa, y + 2*ry}, {cx, y + 2*ry}}},
			{'C', []Point{{cx + hw*kappa, y + 2*ry}, {x + w, y + ry + k}, {x + w, y + ry}}},
		}, Stroke: &edge, Width: 1})
		cy += ry / 2
	case Subroutine:
		shape(rect(x, y, w, h))
		g.path(Path{Segs: polyline([]Point{{x + 6, y}, {x + 6, y + h}}), Stroke: &edge, Width: 1})
		g.path(Path{Segs: polyline([]Point{{x + w - 6, y}, {x + w - 6, y + h}}), Stroke: &edge, Width: 1})
	case Diamond:
		shape(polygon(Point{cx, y}, Point{x + w, cy}, Point{cx, y + h}, Point{x, cy}))
	case Hexagon:
		s := h * 0.3
		shape(polygon(Point{x + s, y}, Point{x + w - s, y}, Point{x + w, cy}, Point{x + w - s, y + h}, Point{x + s, y + h}, Point{x, cy}))
	case Parallelogram:
		s := h * 0.35
		shape(polygon(Point{x + s, y}, Point{x + w, y}, Point{x + w - s, y + h}, Point{x, y + h}))
	case Trapezoid:
		s := h * 0.35
		shape(polygon(Point{x + s, y}, Point{x + w - s, y}, Point{x + w, y + h}, Point{x, y + h}))
	case Asymmetric:
		s := h * 0.45
		shape(polygon(Point{x, y}, Point{x + w, y}, Point{x + w, y + h}, Point{x, y + h}, Point{x + s, cy}))
		cx += s / 2
	}
	g.centred(m, v.lines, cx, cy, nodeSize, NodeName, Paint{Ink, 1})
}

// normalise moves the drawing so that everything drawn starts a margin
// from its top left corner, and sizes it to hold all of it.
func (g *Drawing) normalise(m Measure) {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	see := func(x, y float64) {
		x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
	}
	for _, p := range g.Paths {
		for _, s := range p.Segs {
			for _, q := range s.Pts {
				see(q.X, q.Y)
			}
		}
	}
	for _, t := range g.Texts {
		see(t.X, t.Y-t.Size)
		see(t.X+tracked(m, t.S, t.Size, t.Type, t.Track), t.Y+t.Size*0.3)
	}
	if math.IsInf(x0, 1) {
		return
	}
	// The shift keeps every origin on the 4-unit grid.
	const margin = 2.0
	dx, dy := math.Ceil((margin-x0)/4)*4, math.Ceil((margin-y0)/4)*4
	for i := range g.Paths {
		for j := range g.Paths[i].Segs {
			for k := range g.Paths[i].Segs[j].Pts {
				g.Paths[i].Segs[j].Pts[k].X += dx
				g.Paths[i].Segs[j].Pts[k].Y += dy
			}
		}
	}
	for i := range g.Boxes {
		g.Boxes[i].X += dx
		g.Boxes[i].Y += dy
	}
	for i := range g.Texts {
		g.Texts[i].X += dx
		g.Texts[i].Y += dy
	}
	for _, r := range g.routes {
		for i := range r.pts {
			r.pts[i].X += dx
			r.pts[i].Y += dy
		}
		for i := range r.hops {
			r.hops[i].X += dx
			r.hops[i].Y += dy
		}
		if r.mask[2] > 0 {
			r.mask[0] += dx
			r.mask[1] += dy
		}
	}
	g.W, g.H = x1+dx+margin, y1+dy+margin
}
