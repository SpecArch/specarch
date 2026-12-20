package diagram

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// The contrast check of an SVG that names its colours by class
// (docs/diagram-style.md, point 1). It reads what a writer emitted, not
// what the writer meant, so a test of the workflow SVG and of the site's
// entity SVG measures the picture a reader sees in each skin.

// element is one shape of the SVG with its place on the page.
type element struct {
	tag            string
	fill, line     *Paint
	x, y, w, h     float64 // the bounds, with the groups' translations
	text           string
	anchor         string
	size           float64
	pts            [][2]float64 // the corners of a polygon
	decorativeLine bool         // a translucent stroke: a zone's frame, a chip's border, the legend's hairline
}

// ContrastFindings lists what in the SVG is under its contrast in the
// skin s: each text under 4.5:1 on what is drawn under it, and each opaque
// line and each opaque mark that is not a box under 3:1 on any ground a
// text of the drawing stands on. A translucent stroke is decorative (a
// zone's frame, a chip's border, the legend's hairline) and is not
// measured; a box's fill is the ground, which its outline marks.
func ContrastFindings(svg string, s Skin) ([]string, error) {
	els, err := elementsOf(svg)
	if err != nil {
		return nil, err
	}
	paper, _ := s.Value(Paper)
	ground := func(i int, x, y float64) Color {
		c := paper
		for _, e := range els[:i] {
			if e.fill == nil || e.tag == "text" || !e.contains(x, y) {
				continue
			}
			c = over(s, *e.fill, c)
		}
		return c
	}
	var out []string
	grounds := []Color{paper}
	for i, e := range els {
		if e.tag != "text" || e.fill == nil {
			continue
		}
		x := e.x
		switch e.anchor {
		case "middle":
		case "end":
			x -= 2
		default:
			x += 2
		}
		under := ground(i, x, e.y-0.35*e.size)
		if !containsColor(grounds, under) {
			grounds = append(grounds, under)
		}
		if c := Contrast(over(s, *e.fill, under), under); c < 4.5 {
			out = append(out, fmt.Sprintf("%s: the text %q in %s is %.2f:1 on what is under it, under 4.5:1", s.Name, e.text, e.fill.Role, c))
		}
	}
	for _, e := range els {
		var p *Paint
		switch {
		case e.tag == "text":
			continue
		case e.line != nil && !e.decorativeLine:
			p = e.line
		case e.line == nil && e.fill != nil && e.fill.Role != Paper && e.fill.Role != Card && e.tag == "path":
			p = e.fill // an arrowhead, a sign
		}
		if p == nil || p.Alpha < 1 {
			continue
		}
		for _, g := range grounds {
			if c := Contrast(over(s, *p, g), g); c < 3 {
				out = append(out, fmt.Sprintf("%s: a %s in %s at %g,%g is %.2f:1 on a ground of the drawing, under 3:1", s.Name, e.tag, p.Role, e.x, e.y, c))
				break
			}
		}
	}
	return out, nil
}

// over is a paint composited over a colour.
func over(s Skin, p Paint, under Color) Color {
	c, a := s.Value(p.Role)
	a *= p.Alpha
	var out Color
	for i := range out {
		out[i] = c[i]*a + under[i]*(1-a)
	}
	return out
}

func containsColor(cs []Color, c Color) bool {
	for _, d := range cs {
		if math.Abs(d[0]-c[0])+math.Abs(d[1]-c[1])+math.Abs(d[2]-c[2]) < 1e-6 {
			return true
		}
	}
	return false
}

func (e element) contains(x, y float64) bool {
	if len(e.pts) > 2 { // a polygon: the even-odd rule
		in := false
		for i, j := 0, len(e.pts)-1; i < len(e.pts); j, i = i, i+1 {
			a, b := e.pts[i], e.pts[j]
			if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
				in = !in
			}
		}
		return in
	}
	return x >= e.x && x <= e.x+e.w && y >= e.y && y <= e.y+e.h
}

// roleByName is a role by the name its class carries.
func roleByName(name string) (Role, bool) {
	for r := Role(0); r < roles; r++ {
		if r.String() == name {
			return r, true
		}
	}
	return 0, false
}

// elementsOf reads the shapes of an SVG in the order they are painted.
func elementsOf(svg string) ([]element, error) {
	d := xml.NewDecoder(strings.NewReader(svg))
	var shift [][2]float64
	at := func() (float64, float64) {
		var x, y float64
		for _, s := range shift {
			x, y = x+s[0], y+s[1]
		}
		return x, y
	}
	var out []element
	var open *element
	for {
		tok, err := d.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			attr := map[string]string{}
			for _, a := range t.Attr {
				attr[a.Name.Local] = a.Value
			}
			if t.Name.Local == "g" || t.Name.Local == "svg" || t.Name.Local == "a" {
				var tx, ty float64
				if tr := attr["transform"]; strings.HasPrefix(tr, "translate(") {
					fmt.Sscanf(strings.ReplaceAll(strings.TrimPrefix(tr, "translate("), ",", " "), "%g %g", &tx, &ty)
				}
				shift = append(shift, [2]float64{tx, ty})
				continue
			}
			e, ok := elementOf(t.Name.Local, attr)
			if !ok {
				continue
			}
			ox, oy := at()
			e.x, e.y = e.x+ox, e.y+oy
			for i := range e.pts {
				e.pts[i][0], e.pts[i][1] = e.pts[i][0]+ox, e.pts[i][1]+oy
			}
			out = append(out, e)
			if e.tag == "text" {
				open = &out[len(out)-1]
			}
		case xml.CharData:
			if open != nil {
				open.text += string(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "g", "svg", "a":
				shift = shift[:len(shift)-1]
			case "text":
				open = nil
			}
		}
	}
}

// elementOf is a shape with its paints and its bounds, before the groups'
// translations.
func elementOf(tag string, attr map[string]string) (element, bool) {
	f := func(k string) float64 { v, _ := strconv.ParseFloat(attr[k], 64); return v }
	e := element{tag: tag, anchor: attr["text-anchor"], size: f("font-size")}
	for _, c := range strings.Fields(attr["class"]) {
		use, name, ok := strings.Cut(c, "-")
		if !ok || use != "fill" && use != "line" {
			continue
		}
		r, ok := roleByName(name)
		if !ok {
			continue
		}
		if use == "fill" {
			e.fill = &Paint{Role: r, Alpha: 1}
			if v, ok := attr["fill-opacity"]; ok {
				e.fill.Alpha, _ = strconv.ParseFloat(v, 64)
			}
		} else {
			e.line = &Paint{Role: r, Alpha: 1}
			if v, ok := attr["stroke-opacity"]; ok {
				e.line.Alpha, _ = strconv.ParseFloat(v, 64)
			}
			e.decorativeLine = e.line.Alpha < 1
		}
	}
	switch tag {
	case "rect":
		e.x, e.y, e.w, e.h = f("x"), f("y"), f("width"), f("height")
	case "circle":
		r := f("r")
		e.x, e.y, e.w, e.h = f("cx")-r, f("cy")-r, 2*r, 2*r
		// A circle as the polygon of its 32 sides, so a corner of its
		// bounds is not inside it.
		for k := range 32 {
			a := 2 * math.Pi * float64(k) / 32
			e.pts = append(e.pts, [2]float64{f("cx") + r*math.Cos(a), f("cy") + r*math.Sin(a)})
		}
	case "polygon", "polyline", "path", "line":
		var xs, ys []float64
		src := attr["points"]
		if tag == "path" {
			src = attr["d"]
		}
		if tag == "line" {
			src = fmt.Sprintf("%s,%s %s,%s", attr["x1"], attr["y1"], attr["x2"], attr["y2"])
		}
		nums := strings.FieldsFunc(src, func(r rune) bool { return !(r >= '0' && r <= '9' || r == '.' || r == '-') })
		for i := 0; i+1 < len(nums); i += 2 {
			x, _ := strconv.ParseFloat(nums[i], 64)
			y, _ := strconv.ParseFloat(nums[i+1], 64)
			xs, ys = append(xs, x), append(ys, y)
		}
		if len(xs) == 0 {
			return e, false
		}
		e.x, e.y = xs[0], ys[0]
		x1, y1 := xs[0], ys[0]
		for i := range xs {
			e.x, e.y, x1, y1 = min(e.x, xs[i]), min(e.y, ys[i]), max(x1, xs[i]), max(y1, ys[i])
		}
		e.w, e.h = x1-e.x, y1-e.y
		if tag == "polygon" {
			for i := range xs {
				e.pts = append(e.pts, [2]float64{xs[i], ys[i]})
			}
		}
	case "text":
		e.x, e.y = f("x"), f("y")
	default:
		return e, false
	}
	return e, true
}
