package diagram

import "math"

// The style of every drawing: the role colours of the diagram-design style
// guide in its two skins, its type roles, its node treatments and the
// class words that carry a node's kind in the Mermaid text
// (docs/diagram-style.md, points 1 to 3). A path and a text carry a role
// and an opacity, not a colour value: the writer reads the value from the
// skin that it draws.

// Role is the role of a colour.
type Role int

const (
	Paper      Role = iota // the ground, the mask behind a label
	Paper2                 // a note, a secondary fill, a header row
	Ink                    // a name, the stroke of a plain node
	InkStrong              // text on an accent fill
	Muted                  // a default arrow, a secondary text
	Soft                   // a sublabel, an arrow label, a zone label
	Rule                   // a hairline
	RuleSolid              // a baseline, the legend's rule
	Accent                 // the focal node
	AccentTint             // the fill of the focal node
	Link                   // a call to another system
	Card                   // the fill of a backend node: white in light, paper-2 in dark
	roles
)

// roleNames are the roles as the style guide names them.
var roleNames = [roles]string{"paper", "paper-2", "ink", "ink-strong", "muted", "soft", "rule", "rule-solid", "accent", "accent-tint", "link", "card"}

func (r Role) String() string {
	if r < 0 || r >= roles {
		return "unknown"
	}
	return roleNames[r]
}

// Paint is a role at an opacity from 0 to 1.
type Paint struct {
	Role  Role
	Alpha float64
}

// paint is a role, opaque.
func paint(r Role) *Paint { return &Paint{Role: r, Alpha: 1} }

// tint is a role at an opacity.
func tint(r Role, a float64) *Paint { return &Paint{Role: r, Alpha: a} }

// tone is the value of a role in a skin: a colour and its own opacity.
type tone struct {
	c Color
	a float64
}

// Skin is the value of each role.
type Skin struct {
	Name  string
	tones [roles]tone
}

// hex is a colour written as 0xRRGGBB.
func hex(v uint32) Color {
	return Color{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}
}

// The skins. Light and Dark are the guide's. Print is the light skin on
// the white page of a pdf: its paper is the page.
var (
	Light = Skin{Name: "light", tones: [roles]tone{
		Paper:      {hex(0xf5f5f5), 1},
		Paper2:     {hex(0xececec), 1},
		Ink:        {hex(0x2d3142), 1},
		InkStrong:  {hex(0x111111), 1},
		Muted:      {hex(0x4f5d75), 1},
		Soft:       {hex(0x5a6580), 1},
		Rule:       {hex(0x2d3142), 0.12},
		RuleSolid:  {hex(0xbfc0c0), 1},
		Accent:     {hex(0xbf4520), 1},
		AccentTint: {hex(0xbf4520), 0.08},
		Link:       {hex(0x2e5aa8), 1},
		Card:       {hex(0xffffff), 1},
	}}
	Dark = Skin{Name: "dark", tones: [roles]tone{
		Paper:      {hex(0x2d3142), 1},
		Paper2:     {hex(0x393e53), 1},
		Ink:        {hex(0xf5f5f5), 1},
		InkStrong:  {hex(0x111111), 1},
		Muted:      {hex(0xbfc0c0), 1},
		Soft:       {hex(0x949eb2), 1},
		Rule:       {hex(0xf5f5f5), 0.12},
		RuleSolid:  {hex(0xbfc0c0), 0.25},
		Accent:     {hex(0xf08a59), 1},
		AccentTint: {hex(0xf08a59), 0.10},
		Link:       {hex(0x739fdf), 1},
		Card:       {hex(0x393e53), 1},
	}}
	Print = func() Skin {
		s := Light
		s.Name = "print"
		s.tones[Paper] = tone{hex(0xffffff), 1}
		return s
	}()
)

// Of is the colour of a paint in the skin, composited over its paper, for
// a writer that has no alpha.
func (s Skin) Of(p Paint) Color {
	t := s.tones[p.Role]
	a := t.a * p.Alpha
	paper := s.tones[Paper].c
	var c Color
	for i := range c {
		c[i] = t.c[i]*a + paper[i]*(1-a)
	}
	return c
}

// Value is a role's colour and its own opacity in the skin, for a writer
// that writes rgba.
func (s Skin) Value(r Role) (Color, float64) { return s.tones[r].c, s.tones[r].a }

// luminance is the relative luminance of a colour (WCAG 2.x).
func luminance(c Color) float64 {
	f := func(v float64) float64 {
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c[0]) + 0.7152*f(c[1]) + 0.0722*f(c[2])
}

// Contrast is the WCAG 2.x contrast ratio of two colours.
func Contrast(a, b Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// Type is the type role of a text.
type Type int

const (
	NodeName   Type = iota // a node's name: Go Medium
	Sublabel               // a field, a type, a second line: Go Mono
	Eyebrow                // a tag, a zone, the legend: Go Mono, upper case, tracked
	ArrowLabel             // an edge's label: Go Mono, tracked
	NoteText               // a note and a legend's words: Go Regular
)

// The sizes of the type roles, in layout units (one unit is a CSS pixel,
// 0.75 pt).
const (
	nodeSize    = 12.0
	subSize     = 9.0
	tagSize     = 7.0
	zoneSize    = 7.0
	legendTitle = 8.0
	legendSize  = 8.5
	labelSize   = 8.0
	noteSize    = 10.0
	lead        = 1.25
	edgeWidth   = 1.2 // the stroke of an edge

	// eyebrowTrack is the eyebrow role's tracking (docs/diagram-style.md,
	// point 2): the legend's title and words and a zone's title. tagTrack
	// is the tag's own, narrower (point 3).
	eyebrowTrack = 0.18
	tagTrack     = 0.08
	labelTrack   = 0.06
)

// Treatment is one of the guide's seven node treatments.
type Treatment int

const (
	Backend Treatment = iota
	Focal
	Store
	External
	Input
	Optional
	Security
	treatments
)

// treatmentNames are the treatments as the guide names them, the words
// of the legend.
var treatmentNames = [treatments]string{"backend", "focal", "store", "external", "input", "optional", "security"}

func (t Treatment) String() string { return treatmentNames[t] }

// look is how a treatment draws a box and its tag.
type look struct {
	fill, stroke     Paint
	dash             []float64
	tagStroke, tagFg Paint
}

// looks are the guide's treatment table.
var looks = [treatments]look{
	Backend:  {fill: Paint{Card, 1}, stroke: Paint{Ink, 1}, tagStroke: Paint{Ink, 0.4}, tagFg: Paint{Ink, 1}},
	Focal:    {fill: Paint{AccentTint, 1}, stroke: Paint{Accent, 1}, tagStroke: Paint{Accent, 0.5}, tagFg: Paint{Accent, 1}},
	Store:    {fill: Paint{Ink, 0.05}, stroke: Paint{Muted, 1}, tagStroke: Paint{Muted, 0.5}, tagFg: Paint{Muted, 1}},
	External: {fill: Paint{Ink, 0.03}, stroke: Paint{Ink, 0.30}, tagStroke: Paint{Ink, 0.22}, tagFg: Paint{Soft, 1}},
	Input:    {fill: Paint{Muted, 0.10}, stroke: Paint{Soft, 1}, tagStroke: Paint{Soft, 0.4}, tagFg: Paint{Soft, 1}},
	Optional: {fill: Paint{Ink, 0.02}, stroke: Paint{Ink, 0.20}, dash: []float64{4, 3}, tagStroke: Paint{Ink, 0.22}, tagFg: Paint{Soft, 1}},
	Security: {fill: Paint{Accent, 0.05}, stroke: Paint{Accent, 0.50}, dash: []float64{4, 4}, tagStroke: Paint{Accent, 0.5}, tagFg: Paint{Accent, 1}},
}

// Class is what a class word of the Mermaid text gives a node: its
// treatment and the word of its tag.
type Class struct {
	Treatment Treatment
	Tag       string
}

// Classes are the class words the generators write (docs/diagram-style.md,
// point 3). A tag is a fixed word of SpecArch, in upper case.
var Classes = map[string]Class{
	"focal":            {Focal, "SYSTEM"},
	"person":           {Input, "PERSON"},
	"client":           {Input, ""},
	"external":         {External, "EXT"},
	"database":         {Store, "DB"},
	"messageBroker":    {Store, "QUEUE"},
	"fileStore":        {Store, "FILES"},
	"identityProvider": {Security, "IDP"},
	"channel":          {Store, "CHANNEL"},
	"service":          {Backend, "SVC"},
	"proxy":            {Backend, "PROXY"},
	"package":          {Backend, "PKG"},
	"library":          {External, "LIB"},
	"module":           {Backend, "MODULE"},
	"operation":        {Backend, "OPERATION"},
}

// entityTag is the tag of every entity of an entity diagram, which carries
// no class.
const entityTag = "ENTITY"

// classOf is the class a node's class word names; an unknown word draws
// the node as backend, with no tag.
func classOf(word string) (Class, bool) {
	c, ok := Classes[word]
	return c, ok
}

// grid rounds a structural size up to the 4-unit grid.
func grid(v float64) float64 { return math.Ceil(v/4-1e-9) * 4 }
