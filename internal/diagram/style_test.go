package diagram

import (
	"math"
	"strings"
	"testing"
)

// The contrast contract of the guide (docs/diagram-style.md, point 1):
// each text role at least 4.5:1 and each line role at least 3:1 against
// the paper of its skin, a translucent role composited first. In the
// print skin of the pdf, the word of each tag and a name also hold 4.5:1
// against the fill of their box.
func TestEveryRoleKeepsItsContrast(t *testing.T) {
	text := []Role{Ink, Muted, Soft, Accent, Link}
	lines := []Role{Ink, Muted, Accent, Link}
	for _, s := range []Skin{Light, Dark, Print} {
		paper := s.Of(Paint{Paper, 1})
		for _, r := range text {
			if c := Contrast(s.Of(Paint{r, 1}), paper); c < 4.5 {
				t.Errorf("%s: text role %s is %.2f:1 on its paper, under 4.5:1", s.Name, r, c)
			}
		}
		for _, r := range lines {
			if c := Contrast(s.Of(Paint{r, 1}), paper); c < 3 {
				t.Errorf("%s: line role %s is %.2f:1 on its paper, under 3:1", s.Name, r, c)
			}
		}
		if s.Name != "print" {
			continue
		}
		for tr, lk := range looks {
			fill := compositeOver(s, lk.fill, paper)
			if c := Contrast(s.Of(lk.tagFg), fill); c < 4.5 {
				t.Errorf("%s: the tag word of %s is %.2f:1 on its fill, under 4.5:1", s.Name, Treatment(tr), c)
			}
			if c := Contrast(s.Of(Paint{Ink, 1}), fill); c < 4.5 {
				t.Errorf("%s: a name in %s is %.2f:1 on its fill, under 4.5:1", s.Name, Treatment(tr), c)
			}
		}
	}
}

// compositeOver is a paint composited over a colour that is not the paper.
func compositeOver(s Skin, p Paint, under Color) Color {
	c, a := s.Value(p.Role)
	a *= p.Alpha
	var out Color
	for i := range out {
		out[i] = c[i]*a + under[i]*(1-a)
	}
	return out
}

// The print skin is the light one on a white page, and each light text
// role is darker against white than against the guide's paper.
func TestPrintIsLightOnWhite(t *testing.T) {
	if Print.Of(Paint{Paper, 1}) != (Color{1, 1, 1}) {
		t.Errorf("the print paper is %v, not white", Print.Of(Paint{Paper, 1}))
	}
	if got := Print.Of(Paint{AccentTint, 1}); math.Abs(got[0]-(0.749*0.08+0.92)) > 0.01 {
		t.Errorf("the accent tint is not composited over white: %v", got)
	}
}

// Class lines give a node its class, and a class comment gives a
// participant its own; a class node is a box with its tag.
func TestClassesGiveTreatmentsAndTags(t *testing.T) {
	d, err := Parse(`flowchart LR
  system["Library"]
  db[("loans")]
  idp{{"sign-in"}}
  reader["Reader"]
  reader --> system
  system --> db
  system --> idp
  classDef focal stroke:#bf4520,stroke-width:2px
  classDef database stroke-width:1px
  class system focal
  class db database
  class idp,reader identityProvider
`)
	if err != nil {
		t.Fatal(err)
	}
	if d.Nodes[0].Class != "focal" || d.Nodes[1].Class != "database" || d.Nodes[2].Class != "identityProvider" || d.Nodes[3].Class != "identityProvider" {
		t.Fatalf("classes read wrong: %+v", d.Nodes)
	}
	g := d.Draw(approx, Fit{Width: 640})
	var tags []string
	for _, tx := range g.Texts {
		if tx.Type == Eyebrow {
			tags = append(tags, tx.S)
		}
	}
	got := strings.Join(tags, " ")
	for _, want := range []string{"SYSTEM", "DB", "IDP", "LEGEND", "FOCAL", "STORE", "SECURITY"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s among the eyebrow texts: %s", want, got)
		}
	}
	// reader --> system is muted; the arrows to the store and the
	// identity provider are link, so the legend names both kinds.
	if strings.Join(g.Legend, ",") != "focal,store,security,arrow,link" {
		t.Errorf("the legend names %v", g.Legend)
	}
	s, err := Parse("sequenceDiagram\n  participant C as Client\n  participant S as Library\n  %% class C client\n  %% class S focal\n  C->>S: GET /loans\n")
	if err != nil {
		t.Fatal(err)
	}
	if s.Participants[0].Class != "client" || s.Participants[1].Class != "focal" {
		t.Errorf("class comments read wrong: %+v %+v", s.Participants[0], s.Participants[1])
	}
}

// A drawing of backend nodes only has no legend.
func TestNoLegendForBackendOnly(t *testing.T) {
	g, err := Draw("flowchart LR\n  a --> b\n", approx, Fit{Width: 640})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Legend) != 0 {
		t.Errorf("a legend of %v for plain nodes", g.Legend)
	}
	for _, tx := range g.Texts {
		if tx.S == "LEGEND" {
			t.Errorf("a LEGEND text for plain nodes")
		}
	}
}

// Every node box starts on the 4-unit grid and is a multiple of 4 wide
// and high (docs/diagram-style.md, point 6).
func TestNodeBoxesAreOnTheGrid(t *testing.T) {
	for _, src := range []string{
		"flowchart LR\n  a[\"first\"] --> b(\"second one\")\n  a --> c[\"third\"]\n  b --> d\n  c --> d\n",
		"flowchart TD\n  s[\"System\"] --> x[(\"store\")]\n  classDef focal stroke-width:1px\n  class s focal\n",
		"erDiagram\n  A ||--o{ B : has\n  A {\n    uuid id PK\n  }\n",
	} {
		g, err := Draw(src, approx, Fit{Width: 640, Height: 900})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range g.Paths {
			if p.Stroke == nil || p.Fill == nil || p.Width != 1 {
				continue
			}
			x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
			for _, sg := range p.Segs {
				for _, q := range sg.Pts {
					x0, y0, x1, y1 = math.Min(x0, q.X), math.Min(y0, q.Y), math.Max(x1, q.X), math.Max(y1, q.Y)
				}
			}
			if x1-x0 < 16 {
				continue // a legend's sample, the guide's 14 by 10
			}
			for _, v := range []float64{x0, y0, x1 - x0, y1 - y0} {
				if r := math.Mod(v+1e-6, 4); r > 2e-6 {
					t.Errorf("a box at (%v,%v) %vx%v is off the grid in:\n%s", x0, y0, x1-x0, y1-y0, src)
					break
				}
			}
		}
	}
}

// The frame of a subgraph whose nodes no arrow touches is on the 4-unit grid
// too (docs/diagram-style.md, point 6), also where the label of a loop
// reaches below the lowest node: half of what it is taller than the node by
// can be off the grid.
func TestFramesOfUntouchedNodesAreOnTheGrid(t *testing.T) {
	for n := 8; n <= 20; n++ {
		src := "flowchart TD\n  a --> b\n  b -->|\"" + strings.Repeat("wait for the next event ", n) +
			"\"| b\n  subgraph s [\"zone\"]\n    c[\"first\"]\n    d[\"second\"]\n  end\n"
		g, err := Draw(src, approx, Fit{Width: 640, Height: 900})
		if err != nil {
			t.Fatal(err)
		}
		frames := 0
		for _, p := range g.Paths {
			if p.Fill == nil || p.Stroke == nil || p.Width != Zone().Width || len(p.Dash) == 0 {
				continue
			}
			frames++
			x0, y0 := math.Inf(1), math.Inf(1)
			for _, sg := range p.Segs {
				for _, q := range sg.Pts {
					x0, y0 = math.Min(x0, q.X), math.Min(y0, q.Y)
				}
			}
			for _, v := range []float64{x0, y0} {
				if r := math.Mod(v+1e-6, 4); r > 2e-6 {
					t.Errorf("a label of %d parts: the frame at (%v,%v) is off the grid", n, x0, y0)
					break
				}
			}
		}
		if frames != 1 {
			t.Errorf("a label of %d parts: %d frames, want 1", n, frames)
		}
	}
}
