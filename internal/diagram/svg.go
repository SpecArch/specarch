package diagram

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The SVG form of a drawing, for the writers of the workflow SVG and of
// the site's entity SVG (docs/diagram-style.md, point 1). An element names
// its colours by class, fill-<role> and line-<role>, and its face by
// type-<type role>. So one style sheet gives both skins, and no element
// holds a colour. An opacity beside the role is an attribute of the
// element, since it is the same in both skins.

// CSS is a role's colour in the skin as a CSS value: #rrggbb, or rgba
// when the role is translucent in the skin.
func (s Skin) CSS(r Role) string {
	c, a := s.Value(r)
	v := func(i int) int { return int(math.Round(c[i] * 255)) }
	if a == 1 {
		return fmt.Sprintf("#%02x%02x%02x", v(0), v(1), v(2))
	}
	return fmt.Sprintf("rgba(%d,%d,%d,%s)", v(0), v(1), v(2), num(a))
}

// Variables are the roles of a skin as CSS custom properties, each named
// --diagram-<role>.
func (s Skin) Variables() string {
	var b strings.Builder
	for r := Role(0); r < roles; r++ {
		fmt.Fprintf(&b, "--diagram-%s:%s;", r, s.CSS(r))
	}
	return strings.TrimSuffix(b.String(), ";")
}

// Variable is the CSS value that reads a role from Variables.
func Variable(r Role) string { return fmt.Sprintf("var(--diagram-%s)", r) }

// typeNames are the type roles as the style guide names them.
var typeNames = map[Type]string{NodeName: "node-name", Sublabel: "sublabel", Eyebrow: "eyebrow", ArrowLabel: "arrow-label", NoteText: "note"}

// SVGRoles are the roles an SVG of SpecArch may use, in table order.
var SVGRoles = []Role{Paper, Ink, Muted, Soft, Accent, Link, Card}

// ColourRules are the CSS rules of the colour classes, one rule per line,
// each after prefix. value gives the colour of a role.
func ColourRules(prefix string, value func(Role) string) string {
	var b strings.Builder
	for _, r := range SVGRoles {
		fmt.Fprintf(&b, "%s.fill-%s{fill:%s}\n%s.line-%s{stroke:%s}\n", prefix, r, value(r), prefix, r, value(r))
	}
	return b.String()
}

// TitleFont is the face of the title role: Instrument Serif by name, with
// no font file (docs/diagram-style.md, point 2). TitleSize is its size.
const (
	TitleFont = "'Instrument Serif',serif"
	TitleSize = 28
)

// TypeRules are the CSS rules of the type roles, one rule per line, each
// after prefix.
func TypeRules(prefix string) string {
	const sans, mono = "system-ui,sans-serif", "ui-monospace,monospace"
	var b strings.Builder
	for _, t := range []struct {
		t      Type
		family string
		weight int
	}{{NodeName, sans, 600}, {Sublabel, mono, 400}, {Eyebrow, mono, 500}, {ArrowLabel, mono, 400}} {
		fmt.Fprintf(&b, "%s.type-%s{font-family:%s;font-weight:%d}\n", prefix, typeNames[t.t], t.family, t.weight)
	}
	fmt.Fprintf(&b, "%s.type-title{font-family:%s;font-weight:400}\n", prefix, TitleFont)
	return b.String()
}

// fillOf and lineOf are the class word of a paint and the attribute that
// carries its opacity.
func fillOf(p *Paint) (string, string) { return paintOf(p, "fill") }
func lineOf(p *Paint) (string, string) { return paintOf(p, "line") }

func paintOf(p *Paint, use string) (class, attr string) {
	if p == nil {
		if use == "fill" {
			return "", ` fill="none"`
		}
		return "", ""
	}
	class = use + "-" + p.Role.String()
	if p.Alpha != 1 {
		property := "fill-opacity"
		if use == "line" {
			property = "stroke-opacity"
		}
		attr = fmt.Sprintf(` %s="%s"`, property, num(p.Alpha))
	}
	return class, attr
}

// Attributes are the class, opacities, width and dash of the path's fill
// and stroke, for an element of any SVG shape.
func (p Path) Attributes() string {
	fc, fa := fillOf(p.Fill)
	lc, la := lineOf(p.Stroke)
	out := fmt.Sprintf(` class="%s"%s%s`, strings.TrimSpace(fc+" "+lc), fa, la)
	if p.Stroke != nil {
		out += fmt.Sprintf(` stroke-width="%s"`, num(p.Width))
	}
	if len(p.Dash) > 0 {
		dash := make([]string, len(p.Dash))
		for i, d := range p.Dash {
			dash[i] = num(d)
		}
		out += fmt.Sprintf(` stroke-dasharray="%s"`, strings.Join(dash, " "))
	}
	return out
}

// SVG is the path as an SVG element.
func (p Path) SVG() string {
	var d strings.Builder
	for _, s := range p.Segs {
		d.WriteByte(s.Op)
		for i, q := range s.Pts {
			if i > 0 {
				d.WriteByte(' ')
			}
			d.WriteString(num(q.X) + "," + num(q.Y))
		}
	}
	return fmt.Sprintf(`<path%s d="%s"/>`, p.Attributes(), d.String())
}

// SVG is the text as an SVG element. anchor is where X is in the text:
// start, middle or end. A length over 0 is the width the viewer fits the
// text to, so a wider face stays in its box.
func (t Text) SVG(anchor string, length float64) string {
	class, opacity := fillOf(&t.Paint)
	out := fmt.Sprintf(`<text class="%s type-%s"%s x="%s" y="%s" font-size="%s"`, class, typeNames[t.Type], opacity, num(t.X), num(t.Y), num(t.Size))
	if t.Track != 0 {
		out += fmt.Sprintf(` letter-spacing="%s"`, num(t.Track*t.Size))
	}
	if anchor != "" && anchor != "start" {
		out += fmt.Sprintf(` text-anchor="%s"`, anchor)
	}
	if length > 0 {
		out += fmt.Sprintf(` textLength="%s" lengthAdjust="spacingAndGlyphs"`, num(length))
	}
	return out + ">" + svgEscaper.Replace(t.S) + "</text>"
}

// Width is the width of the text with its tracking.
func (t Text) Width(m Measure) float64 { return tracked(m, t.S, t.Size, t.Type, t.Track) }

// SVG is the body of the drawing: its paths, then its texts, one element
// per line. Each text is fitted to the width that m, the measure of the
// layout, gives it; with no measure it is not.
func (g *Drawing) SVG(m Measure) string {
	var b strings.Builder
	for _, p := range g.Paths {
		b.WriteString(p.SVG() + "\n")
	}
	for _, t := range g.Texts {
		length := 0.0
		if m != nil {
			length = t.Width(m)
		}
		b.WriteString(t.SVG("start", length) + "\n")
	}
	return b.String()
}

var svgEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

// num is a number with at most two decimals, a tie away from zero (ADR-261,
// point 7). The last bits of a coordinate depend on the processor: Go fuses
// x*y + z into one rounding on arm64 and not on amd64, and a tie such as
// 237.025 then falls to either side. So num first rounds to the sixth
// decimal, which removes that noise, and rounds the result to the second,
// as the pdf writer does.
func num(v float64) string {
	v = math.Round(math.Round(v*1e6)/1e4) / 100
	if v == 0 {
		v = 0 // no minus zero
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
