package pdf

import "testing"

// The end of a block that fills a page exactly comes out a few last bits
// over or under the bottom margin, by the processor (see
// TestNumSameOnEveryProcessor). It must stay on the page either way.
func TestExactFitStaysOnThePage(t *testing.T) {
	const h = 13.11
	for _, c := range []struct {
		over  float64
		pages int
	}{{-1e-12, 1}, {0, 1}, {1e-12, 1}, {0.01, 2}} {
		b := &book{}
		b.newPage()
		b.y = bottom - h + c.over
		b.ensure(h)
		if len(b.pages) != c.pages {
			t.Errorf("a block that ends %g past the bottom margin is on page %d, want page %d", c.over, len(b.pages), c.pages)
		}
	}
}
