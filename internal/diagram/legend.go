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

// Arrow is an arrow kind that a legend names: its word, in upper case,
// the dash of its line, nil for a solid one, and whether it is drawn in
// link rather than muted.
type Arrow struct {
	Word string
	Dash []float64
	Link bool
}

// arrowsUsed records the arrow kinds a drawing draws: plain, dashed and
// link.
type arrowsUsed struct{ plain, dashed, link bool }

func (a *arrowsUsed) add(link, dashed bool) {
	switch {
	case link:
		a.link = true
	case dashed:
		a.dashed = true
	default:
		a.plain = true
	}
	if link && dashed {
		a.dashed = true
	}
}

// legend is the arrow samples of the legend: none when the drawing uses
// one kind only, since a single kind needs no key; else one per kind, a
// plain arrow, a dashed one and a link. A sequence names its plain arrow
// a call and its dashed one a return.
func (a arrowsUsed) legend(sequence bool) []Arrow {
	n := 0
	for _, used := range []bool{a.plain, a.dashed, a.link} {
		if used {
			n++
		}
	}
	if n < 2 {
		return nil
	}
	plain, dashed := "ARROW", "DASHED"
	if sequence {
		plain, dashed = "CALL", "RETURN"
	}
	var out []Arrow
	if a.plain {
		out = append(out, Arrow{Word: plain})
	}
	if a.dashed {
		out = append(out, Arrow{Word: dashed, Dash: edgeDash(true)})
	}
	if a.link {
		out = append(out, Arrow{Word: "LINK", Link: true})
	}
	return out
}

// AddLegend draws the legend strip under a laid-out drawing, one sample
// per treatment and then one per arrow kind, and grows the drawing to hold
// it. With neither it draws nothing.
func (g *Drawing) AddLegend(m Measure, used []Treatment, arrows []Arrow) {
	if len(used) == 0 && len(arrows) == 0 {
		return
	}
	width := math.Max(g.W, 240)
	y0 := grid(g.H + 8)
	g.path(Path{Segs: polyline([]Point{{0, y0}, {width, y0}}), Stroke: tint(Ink, 0.10), Width: 0.8})
	g.Texts = append(g.Texts, Text{X: 0, Y: y0 + 16, Size: legendTitle, Type: Eyebrow, Paint: Paint{Muted, 1}, Track: eyebrowTrack, S: "LEGEND"})
	x, y := 0.0, y0+36
	// entry places the word of a sample sw wide and gives the sample's x.
	entry := func(word string, sw float64) float64 {
		w := grid(sw + 8 + tracked(m, word, legendTitle, Eyebrow, eyebrowTrack) + 24)
		if x > 0 && x+w-24 > width {
			x, y = 0, y+24
		}
		g.Texts = append(g.Texts, Text{X: x + sw + 8, Y: y, Size: legendTitle, Type: Eyebrow, Paint: Paint{Muted, 1}, Track: eyebrowTrack, S: word})
		x += w
		return x - w
	}
	for _, t := range used {
		x := entry(strings.ToUpper(t.String()), 14)
		lk := looks[t]
		fill, edge := lk.fill, lk.stroke
		g.path(Path{Segs: rounded(x, y-9, 14, 10, 2), Fill: paint(Paper)})
		g.path(Path{Segs: rounded(x, y-9, 14, 10, 2), Fill: &fill, Stroke: &edge, Width: 1, Dash: lk.dash})
		g.Legend = append(g.Legend, t.String())
	}
	for _, a := range arrows {
		x := entry(a.Word, 28)
		line := EdgeLine(polyline([]Point{{x, y - 4}, {x + 28, y - 4}}), false)
		line.Dash = a.Dash
		if a.Link {
			line.Stroke = paint(Link)
		}
		g.path(line)
		g.Legend = append(g.Legend, strings.ToLower(a.Word))
	}
	g.W = math.Max(g.W, width)
	g.H = y + 8
}
