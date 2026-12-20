package diagram

import "math"

// Rounded orthogonal routes (docs/diagram-style.md, point 5), and the
// other primitives of the style, for a writer that lays its diagram out
// itself.

// The radius of a turn, and of a hop over another edge.
const (
	TurnRadius = 8.0
	HopRadius  = 4.0
)

// Route is the path of an edge through the points of an orthogonal route:
// each turn a quarter arc of TurnRadius, or half of the shorter piece
// beside it where that is less, and at each point of hops, which lies on a
// straight piece, a half circle over the edge it crosses: above a
// horizontal piece, to the right of a vertical one.
func Route(pts, hops []Point) []Seg {
	segs := []Seg{{'M', []Point{pts[0]}}}
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		l := math.Hypot(b.X-a.X, b.Y-a.Y)
		ux, uy := (b.X-a.X)/l, (b.Y-a.Y)/l
		along := func(p Point) float64 { return (p.X-a.X)*ux + (p.Y-a.Y)*uy }
		var on []Point // the hops of this piece, in its direction
		for _, h := range hops {
			if t := along(h); t > 0 && t < l && math.Abs((h.X-a.X)*uy-(h.Y-a.Y)*ux) < 1e-9 {
				at := len(on)
				for at > 0 && along(on[at-1]) > t {
					at--
				}
				on = append(on[:at], append([]Point{h}, on[at:]...)...)
			}
		}
		nx, ny := math.Abs(uy), -math.Abs(ux) // the side a hop bulges to
		for _, h := range on {
			const r, k = HopRadius, HopRadius * kappa
			from, to := Point{h.X - ux*r, h.Y - uy*r}, Point{h.X + ux*r, h.Y + uy*r}
			top := Point{h.X + nx*r, h.Y + ny*r}
			segs = append(segs, Seg{'L', []Point{from}},
				Seg{'C', []Point{{from.X + nx*k, from.Y + ny*k}, {top.X - ux*k, top.Y - uy*k}, top}},
				Seg{'C', []Point{{top.X + ux*k, top.Y + uy*k}, {to.X + nx*k, to.Y + ny*k}, to}})
		}
		if i+2 == len(pts) {
			return append(segs, Seg{'L', []Point{b}})
		}
		m := math.Hypot(pts[i+2].X-b.X, pts[i+2].Y-b.Y)
		r := math.Min(TurnRadius, math.Min(l, m)/2)
		vx, vy := (pts[i+2].X-b.X)/m, (pts[i+2].Y-b.Y)/m
		k := r * (1 - kappa)
		segs = append(segs, Seg{'L', []Point{{b.X - ux*r, b.Y - uy*r}}},
			Seg{'C', []Point{{b.X - ux*k, b.Y - uy*k}, {b.X + vx*k, b.Y + vy*k}, {b.X + vx*r, b.Y + vy*r}}})
	}
	return segs
}

// EdgeLine is the line of a default arrow; a dashed one takes the guide's 5,4.
func EdgeLine(segs []Seg, dashed bool) Path {
	return Path{Segs: segs, Stroke: paint(Muted), Width: edgeWidth, Dash: edgeDash(dashed)}
}

// ArrowHead is the head of a default arrow whose tip is at p, coming from
// q.
func ArrowHead(q, p Point) Path {
	var g Drawing
	g.arrowHead(q, p, Paint{Muted, 1})
	return g.Paths[0]
}

// Zone is the frame of a zone or of a lane, with no outline yet.
func Zone() Path {
	return Path{Fill: tint(Ink, 0.02), Stroke: tint(Ink, 0.20), Width: 0.8, Dash: []float64{4, 4}}
}

// Mask is the paper under an edge's label.
func Mask(x, y, w, h float64) Path {
	return Path{Segs: rounded(x, y, w, h, 2), Fill: paint(Paper)}
}

// Word is a text of a type role, in the size, the tracking and the colour
// on the paper that the style gives the role.
func Word(t Type, x, y float64, s string) Text {
	out := Text{X: x, Y: y, Type: t, Paint: Paint{Soft, 1}, S: s}
	switch t {
	case NodeName:
		out.Size, out.Paint = nodeSize, Paint{Ink, 1}
	case Sublabel:
		out.Size = subSize
	case Eyebrow:
		out.Size, out.Track = zoneSize, eyebrowTrack
	case ArrowLabel:
		out.Size, out.Track = labelSize, labelTrack
	case NoteText:
		out.Size, out.Paint = noteSize, Paint{Ink, 1}
	}
	return out
}
