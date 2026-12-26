package pdf

import (
	"math"
	"testing"
)

// Go computes x*y + z with one rounding on arm64 (a fused multiply-add) and
// with two on amd64, so a coordinate's last bits depend on the processor.
// The test computes a coordinate both ways on any processor: num must write
// the same text for the two. The operands are those of texts in the drawn
// diagrams of examples/library-lending; only the first is on a tie of the
// second decimal.
func TestNumSameOnEveryProcessor(t *testing.T) {
	for _, c := range []struct {
		y0, y, s float64
		want     string
	}{
		{546.63999999999999, 139.90000000000001, 0.75, "190.33"}, // 190.325, a tie
		{546.63999999999999, 89.599999999999994, 0.75, "228.05"},
		{168.84, 526.60000000000002, 0.51706008583690988, "400.77"},
	} {
		fused := pageH - math.FMA(c.y, c.s, c.y0)
		separate := pageH - (c.y0 + float64(c.y*c.s))
		if fused == separate {
			t.Errorf("%v + %v*%v is %v both ways, so it tests nothing", c.y0, c.y, c.s, fused)
		}
		if f, s := num(fused), num(separate); f != c.want || s != c.want {
			t.Errorf("num(%.17g) = %s with one rounding and num(%.17g) = %s with two, want %s for both", fused, f, separate, s, c.want)
		}
	}
}

// Every tie of the second decimal on a page rounds away from zero, however
// its last bits came out: the noise of a few operations is under 1e-12.
func TestNumTies(t *testing.T) {
	for i := range 84189 {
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
	for v, want := range map[float64]string{0: "0", -0.004: "0", 0.004: "0", 12: "12", 12.5: "12.5", 0.25: "0.25", -3.126: "-3.13", 841.89: "841.89"} {
		if got := num(v); got != want {
			t.Errorf("num(%v) = %s, want %s", v, got, want)
		}
	}
}
