package pdf

import (
	"fmt"
	"math"
	"strings"

	"github.com/SpecArch/specarch/internal/diagram"
)

// Figures are the descriptions of a drawn diagram for a reader who
// cannot see it, each with %s for the names it draws.
type Figures struct {
	Flowchart string
	State     string
	Entity    string
	Sequence  string
	Legend    string // the treatments its legend names, with %s
}

// unit is the size of a layout unit in points: a CSS pixel.
const unit = 0.75

// figure draws a Mermaid block as a picture, scaled to the width and to
// one page, as a Figure of the structure tree with its description. It
// returns the reason when the block is not one internal/diagram draws,
// and draws nothing then.
func (b *book) figure(parent *elem, src string, x, avail float64) error {
	g, s, err := b.drawing(src, avail)
	if err != nil {
		return err
	}
	b.y += 4
	b.ensure(g.H*s + 4)
	e := b.add(parent, "Figure")
	e.alt = b.figureAlt(g)
	x0 := x + (avail-g.W*s)/2
	y0 := b.y
	e.bbox = &[4]float64{x0, pageH - y0 - g.H*s, x0 + g.W*s, pageH - y0}
	pt := func(p diagram.Point) string {
		return num(x0+p.X*s) + " " + num(pageH-(y0+p.Y*s))
	}
	for _, p := range g.Paths {
		var ops strings.Builder
		ops.WriteString("q ")
		if p.Fill != nil {
			fmt.Fprintf(&ops, "%s rg ", colour(rgb(diagram.Print.Of(*p.Fill))))
		}
		if p.Stroke != nil {
			fmt.Fprintf(&ops, "%s RG %s w ", colour(rgb(diagram.Print.Of(*p.Stroke))), num(math.Max(p.Width*s, 0.25)))
			if len(p.Dash) > 0 {
				dash := make([]string, len(p.Dash))
				for i, d := range p.Dash {
					dash[i] = num(d * s)
				}
				fmt.Fprintf(&ops, "[%s] 0 d ", strings.Join(dash, " "))
			}
		}
		for _, sg := range p.Segs {
			switch sg.Op {
			case 'M':
				fmt.Fprintf(&ops, "%s m ", pt(sg.Pts[0]))
			case 'L':
				fmt.Fprintf(&ops, "%s l ", pt(sg.Pts[0]))
			case 'C':
				fmt.Fprintf(&ops, "%s %s %s c ", pt(sg.Pts[0]), pt(sg.Pts[1]), pt(sg.Pts[2]))
			case 'Z':
				ops.WriteString("h ")
			}
		}
		switch {
		case p.Fill != nil && p.Stroke != nil:
			ops.WriteString("B Q")
		case p.Fill != nil:
			ops.WriteString("f Q")
		default:
			ops.WriteString("S Q")
		}
		o := op{kind: pathOp, text: ops.String()}
		b.mark(e, &o)
		b.cur.ops = append(b.cur.ops, o)
	}
	for _, t := range g.Texts {
		o := op{kind: textOp, x: x0 + t.X*s, y: y0 + t.Y*s, face: faceOf(t.Type), size: t.Size * s, color: rgb(diagram.Print.Of(t.Paint)), track: t.Track * t.Size * s, text: t.S}
		b.mark(e, &o)
		b.cur.ops = append(b.cur.ops, o)
	}
	b.y += g.H*s + 8
	return nil
}

// drawing lays a Mermaid block out for a width and gives the scale that
// fits it to that width and to one page.
func (b *book) drawing(src string, avail float64) (*diagram.Drawing, float64, error) {
	measure := measureIn(b.m)
	room := bottom - top - 20
	g, err := diagram.Draw(src, measure, diagram.Fit{Width: avail / unit, Height: room / unit})
	if err != nil {
		return nil, 0, err
	}
	s := unit
	if g.W*s > avail {
		s = avail / g.W
	}
	if g.H*s > room {
		s = room / g.H
	}
	return g, s, nil
}

// measureIn measures a text of a diagram in the face of its type role.
func measureIn(m [faces]*metrics) diagram.Measure {
	return func(s string, size float64, t diagram.Type) float64 {
		return m[faceOf(t)].width(s, size)
	}
}

// DiagramMeasure is the measure a pdf lays its diagrams out with, for
// another writer of the same drawings.
func DiagramMeasure() (diagram.Measure, error) {
	m, err := fonts()
	if err != nil {
		return nil, err
	}
	return measureIn(m), nil
}

// faceOf is the face of a type role (docs/diagram-style.md, point 2).
func faceOf(t diagram.Type) face {
	switch t {
	case diagram.NodeName:
		return medium
	case diagram.Sublabel, diagram.Eyebrow, diagram.ArrowLabel:
		return mono
	}
	return regular
}

// figureHeight is the height a block takes when it is a diagram drawn
// right after a heading, so the heading goes to the next page with it;
// else nothing.
func (b *book) figureHeight(bl *block, avail float64) float64 {
	if bl.Kind != codeBlock || bl.Lang != "mermaid" {
		return 0
	}
	g, s, err := b.drawing(bl.Code, avail)
	if err != nil {
		return 0
	}
	return g.H*s + 4
}

// figureAlt describes a drawn diagram: its kind and what it draws.
func (b *book) figureAlt(g *diagram.Drawing) string {
	f := b.opt.Texts.Figures
	format := map[diagram.Kind]string{diagram.Flowchart: f.Flowchart, diagram.State: f.State, diagram.Entity: f.Entity, diagram.Sequence: f.Sequence}[g.Kind]
	if format == "" {
		format = "%s"
	}
	names := make([]string, 0, len(g.Names))
	for _, n := range g.Names {
		if n = strings.Join(strings.Fields(n), " "); n != "" {
			names = append(names, n)
		}
	}
	alt := fmt.Sprintf(format, strings.Join(names, ", "))
	if len(g.Legend) > 0 && f.Legend != "" {
		alt += " " + fmt.Sprintf(f.Legend, strings.Join(g.Legend, ", "))
	}
	return alt
}
