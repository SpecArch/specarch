package diagram

import (
	"math"
	"strings"
	"testing"
)

// Go computes x*y + z with one rounding on arm64 (a fused multiply-add) and
// with two on amd64, so a coordinate's last bits depend on the processor.
// The test computes a coordinate both ways on any processor: the elements
// of an SVG must have the same text for the two. Each case is on a tie of
// the second decimal, with one of its two values under the tie.
func TestSVGSameOnEveryProcessor(t *testing.T) {
	for _, c := range []struct {
		x, y, z float64
		want    string
	}{
		{21.9, 0.75, 220.6, "237.03"}, // 237.025
		{3.3, 0.35, 4, "5.16"},        // 5.155
		{10.1, 0.35, 4, "7.54"},       // 7.535, the fused value is under it
	} {
		fused := math.FMA(c.x, c.y, c.z)
		separate := float64(c.x*c.y) + c.z
		if fused == separate {
			t.Errorf("%v*%v + %v is %v both ways, so it tests nothing", c.x, c.y, c.z, fused)
		}
		for _, v := range []float64{fused, separate} {
			if got := num(v); got != c.want {
				t.Errorf("num(%.17g) = %s, want %s", v, got, c.want)
			}
			line := Path{Segs: []Seg{{Op: 'M', Pts: []Point{{X: v, Y: v}}}}, Stroke: &Paint{Role: Ink, Alpha: 1}, Width: 1}
			if got, want := line.SVG(), `d="M`+c.want+","+c.want+`"`; !strings.Contains(got, want) {
				t.Errorf("a path at %.17g is %s, want %s", v, got, want)
			}
			if got, want := Word(NodeName, v, v, "a").SVG("start", v), `x="`+c.want+`" y="`+c.want+`"`; !strings.Contains(got, want) || !strings.Contains(got, `textLength="`+c.want+`"`) {
				t.Errorf("a text at %.17g is %s, want %s and the same textLength", v, got, want)
			}
		}
	}
}

// Every tie of the second decimal in a drawing rounds away from zero,
// however its last bits came out: the noise of a few operations is under
// 1e-12.
func TestNumTies(t *testing.T) {
	for i := range 200000 {
		tie := (float64(i) + 0.5) / 100
		want := num(float64(i+1) / 100)
		for _, v := range []float64{tie - 1e-12, tie, tie + 1e-12} {
			if got := num(v); got != want {
				t.Fatalf("num(%.17g) = %s, want %s", v, got, want)
			}
			if got := num(-v); got != "-"+want {
				t.Fatalf("num(%.17g) = %s, want -%s", -v, got, want)
			}
		}
	}
}

func TestNum(t *testing.T) {
	for v, want := range map[float64]string{0: "0", -0.004: "0", 0.004: "0", 12: "12", 12.5: "12.5", 0.25: "0.25", 0.08: "0.08", -3.126: "-3.13", 1036: "1036"} {
		if got := num(v); got != want {
			t.Errorf("num(%v) = %s, want %s", v, got, want)
		}
	}
}
