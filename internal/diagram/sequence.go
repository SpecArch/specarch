package diagram

import (
	"math"
	"sort"
)

// The sizes of a sequence, in layout units.
const (
	partMax    = 148.0
	messageMax = 268.0
	noteMax    = 292.0
	selfReach  = 32.0 // how far a message to oneself stands out from its lifeline
	selfDrop   = 16.0 // how far down it comes back
)

// sequence lays a sequence diagram out: a box per participant at the top
// and the bottom with its lifeline between, the messages in order down
// the page, each arrow with its text above it, and the notes in boxes
// over the lifelines they name.
func (d *Diagram) sequence(m Measure) *Drawing {
	g := &Drawing{}
	n := len(d.Participants)
	at := map[string]int{}
	lines := make([][]string, n)
	ws, hs := make([]float64, n), make([]float64, n)
	boxH := 0.0
	for i, p := range d.Participants {
		at[p.ID] = i
		g.Names = append(g.Names, p.Label)
		lines[i] = wrap(m, p.Label, nodeSize, NodeName, partMax)
		ws[i] = grid(widest(m, lines[i], nodeSize, NodeName) + 2*padX)
		hs[i] = grid(float64(len(lines[i]))*nodeSize*lead + 2*padY)
		boxH = math.Max(boxH, hs[i])
	}
	gaps := make([]float64, max(n-1, 0))
	for k := range gaps {
		gaps[k] = (ws[k]+ws[k+1])/2 + 24
	}
	type need struct {
		lo, hi int
		w      float64
	}
	var needs []need
	texts := make([][]string, len(d.Steps))
	for i, s := range d.Steps {
		lo, hi := at[s.From], at[s.To]
		if lo > hi {
			lo, hi = hi, lo
		}
		switch {
		case s.Note:
			texts[i] = wrap(m, s.Text, noteSize, NoteText, noteMax)
			w := widest(m, texts[i], noteSize, NoteText) + 16
			switch s.Place {
			case "left of":
				if lo > 0 {
					needs = append(needs, need{lo - 1, lo, w + ws[lo-1]/2 + 10})
				}
			case "right of":
				if lo < n-1 {
					needs = append(needs, need{lo, lo + 1, w + ws[lo+1]/2 + 10})
				}
			default:
				if hi > lo {
					needs = append(needs, need{lo, hi, w - 20})
				}
			}
		case lo == hi:
			texts[i] = wrap(m, s.Text, labelSize, ArrowLabel, messageMax)
			w := selfReach + maskGap + widestTracked(m, texts[i], labelSize, ArrowLabel, labelTrack) + 8 + 8
			if lo < n-1 {
				needs = append(needs, need{lo, lo + 1, w})
			}
		default:
			texts[i] = wrap(m, s.Text, labelSize, ArrowLabel, messageMax)
			needs = append(needs, need{lo, hi, widestTracked(m, texts[i], labelSize, ArrowLabel, labelTrack) + 28})
		}
	}
	sort.SliceStable(needs, func(i, j int) bool { return needs[i].hi-needs[i].lo < needs[j].hi-needs[j].lo })
	for _, nd := range needs {
		have := 0.0
		for k := nd.lo; k < nd.hi; k++ {
			have += gaps[k]
		}
		if have < nd.w {
			add := (nd.w - have) / float64(nd.hi-nd.lo)
			for k := nd.lo; k < nd.hi; k++ {
				gaps[k] += add
			}
		}
	}
	xs := make([]float64, n)
	if n > 0 {
		xs[0] = ws[0] / 2
	}
	for k := 1; k < n; k++ {
		// Each box's origin on the 4-unit grid, never nearer than its gap.
		xs[k] = math.Ceil((xs[k-1]+gaps[k-1]-ws[k]/2)/4-1e-9)*4 + ws[k]/2
	}

	// The steps, down the page.
	y := boxH + 16
	ys := make([]float64, len(d.Steps))
	for i, s := range d.Steps {
		ys[i] = y
		switch {
		case s.Note:
			y += grid(float64(len(texts[i]))*noteSize*lead+8) + 12
		case s.From == s.To:
			y += math.Max(float64(len(texts[i]))*labelSize*lead+4, selfDrop) + 4 + 16
		default:
			y += float64(len(texts[i]))*labelSize*lead + 6 + 16
		}
		y = grid(y)
	}
	bottom := y + 4

	// Lifelines and the boxes at the top and the bottom.
	for i := range d.Participants {
		g.path(Path{Segs: polyline([]Point{{xs[i], boxH}, {xs[i], bottom}}), Stroke: tint(Ink, 0.20), Width: 1, Dash: []float64{3, 3}})
	}
	for i := range d.Participants {
		for _, top := range []float64{0, bottom} {
			bx := xs[i] - ws[i]/2
			lk := looks[Backend]
			if c, ok := classOf(d.Participants[i].Class); ok {
				lk = looks[c.Treatment]
			}
			fill, edge := lk.fill, lk.stroke
			by := top + (boxH-hs[i])/2
			g.path(Path{Segs: rounded(bx, by, ws[i], hs[i], radius), Fill: paint(Paper)})
			g.path(Path{Segs: rounded(bx, by, ws[i], hs[i], radius), Fill: &fill, Stroke: &edge, Width: 1, Dash: lk.dash})
			g.centred(m, lines[i], xs[i], top+boxH/2, nodeSize, NodeName, Paint{Ink, 1})
		}
	}
	var kinds arrowsUsed
	for i, s := range d.Steps {
		a, b := at[s.From], at[s.To]
		th := float64(len(texts[i])) * labelSize * lead
		if s.Note {
			th = float64(len(texts[i])) * noteSize * lead
		}
		y := ys[i]
		switch {
		case s.Note:
			w := widest(m, texts[i], noteSize, NoteText) + 16
			lo, hi := xs[min(a, b)], xs[max(a, b)]
			var x0, x1 float64
			switch s.Place {
			case "left of":
				x1 = lo - 6
				x0 = x1 - w
			case "right of":
				x0 = lo + 6
				x1 = x0 + w
			default:
				c := (lo + hi) / 2
				span := math.Max(w, hi-lo+30)
				x0, x1 = c-span/2, c+span/2
			}
			nh := grid(th + 8)
			g.path(Path{Segs: rounded(x0, y, x1-x0, nh, 4), Fill: paint(Paper2), Stroke: paint(Rule), Width: 0.8})
			g.centred(m, texts[i], (x0+x1)/2, y+nh/2, noteSize, NoteText, Paint{Ink, 1})
		case a == b:
			// A message to oneself: a loop with rounded turns, its label on
			// a mask at the right of the loop.
			x := xs[a]
			mh := th + 4
			top := y + 4 + math.Max(mh, selfDrop)/2 - selfDrop/2
			pts := []Point{{x, top}, {x + selfReach, top}, {x + selfReach, top + selfDrop}, {x + 1, top + selfDrop}}
			col := messagePaint(s, d.Participants[b].Class)
			kinds.add(col == Link, s.Dashed)
			line := EdgeLine(Route(pts, nil), s.Dashed)
			line.Stroke = paint(col)
			g.path(line)
			if s.Head {
				g.arrowHead(pts[2], pts[3], Paint{col, 1})
			}
			mw := widestTracked(m, texts[i], labelSize, ArrowLabel, labelTrack) + 8
			mx, my := x+selfReach+maskGap, top+selfDrop/2-mh/2
			g.path(Mask(mx, my, mw, mh))
			g.centredTracked(m, texts[i], mx+mw/2, my+mh/2, labelSize, ArrowLabel, labelTrack, Paint{Soft, 1})
		default:
			// A message: one straight line on its row, its label on a mask
			// maskGap above it, in the first gap between two lifelines from
			// its source that holds the label, else over the whole span.
			x0, x1 := xs[a], xs[b]
			ay := y + th + 6
			mw, mh := widestTracked(m, texts[i], labelSize, ArrowLabel, labelTrack)+8, th+4
			cx := (x0 + x1) / 2
			step := 1
			if b < a {
				step = -1
			}
			for k := a; k != b; k += step {
				if math.Abs(xs[k+step]-xs[k]) >= mw+8 {
					cx = (xs[k] + xs[k+step]) / 2
					break
				}
			}
			end := x1 - math.Copysign(1, x1-x0)
			col := messagePaint(s, d.Participants[b].Class)
			kinds.add(col == Link, s.Dashed)
			line := EdgeLine(polyline([]Point{{x0, ay}, {end, ay}}), s.Dashed)
			line.Stroke = paint(col)
			g.path(line)
			if s.Head {
				g.arrowHead(Point{x0, ay}, Point{end, ay}, Paint{col, 1})
			}
			g.path(Mask(cx-mw/2, ay-maskGap-mh, mw, mh))
			g.centredTracked(m, texts[i], cx, ay-maskGap-mh/2, labelSize, ArrowLabel, labelTrack, Paint{Soft, 1})
		}
	}
	g.arrows = kinds.legend(true)
	g.normalise(m)
	return g
}

// messagePaint is the colour of a message: a call is link where it
// reaches an external, store or security participant, else muted; a
// return is muted.
func messagePaint(s *Step, class string) Role {
	if s.Dashed {
		return Muted
	}
	if c, ok := classOf(class); ok && (c.Treatment == External || c.Treatment == Store || c.Treatment == Security) {
		return Link
	}
	return Muted
}
