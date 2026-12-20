package diagram

import (
	"math"
	"strings"
)

// The legend strip (docs/diagram-style.md, point 6): under the drawing,
// after a hairline, LEGEND, then one sample per treatment that the
// drawing uses, in the order of the treatment table. A drawing that uses
// only backend nodes has no legend.

// treatmentsUsed are the treatments of the boxes a diagram draws, in the
// order of the treatment table.
func (d *Diagram) treatmentsUsed() []Treatment {
	used := map[Treatment]bool{}
	for _, n := range d.Nodes {
		if n.Shape == Start || n.Shape == End {
			continue
		}
		t := Backend
		if n.boxed() {
			c, _ := classOf(n.Class)
			t = c.Treatment
		}
		used[t] = true
	}
	for _, p := range d.Participants {
		t := Backend
		if c, ok := classOf(p.Class); ok {
			t = c.Treatment
		}
		used[t] = true
	}
	var out []Treatment
	for _, t := range []Treatment{Focal, Backend, Store, External, Input, Optional, Security} {
		if used[t] {
			out = append(out, t)
		}
	}
	if len(out) == 1 && out[0] == Backend {
		return nil
	}
	return out
}

// legend draws the legend strip under a laid-out drawing and grows the
// drawing to hold it.
func (g *Drawing) legend(m Measure, used []Treatment) {
	if len(used) == 0 {
		return
	}
	width := math.Max(g.W, 240)
	y0 := grid(g.H + 8)
	g.path(Path{Segs: polyline([]Point{{0, y0}, {width, y0}}), Stroke: tint(Ink, 0.10), Width: 0.8})
	g.Texts = append(g.Texts, Text{X: 0, Y: y0 + 16, Size: legendTitle, Type: Eyebrow, Paint: Paint{Muted, 1}, Track: eyebrowTrack, S: "LEGEND"})
	x, y := 0.0, y0+36
	for _, t := range used {
		word := strings.ToUpper(t.String())
		lw := tracked(m, word, legendTitle, Eyebrow, eyebrowTrack)
		w := grid(14 + 8 + lw + 24)
		if x > 0 && x+w-24 > width {
			x, y = 0, y+24
		}
		lk := looks[t]
		fill, edge := lk.fill, lk.stroke
		g.path(Path{Segs: rounded(x, y-9, 14, 10, 2), Fill: paint(Paper)})
		g.path(Path{Segs: rounded(x, y-9, 14, 10, 2), Fill: &fill, Stroke: &edge, Width: 1, Dash: lk.dash})
		g.Texts = append(g.Texts, Text{X: x + 22, Y: y, Size: legendTitle, Type: Eyebrow, Paint: Paint{Muted, 1}, Track: eyebrowTrack, S: word})
		g.Legend = append(g.Legend, t.String())
		x += w
	}
	g.W = math.Max(g.W, width)
	g.H = y + 8
}
