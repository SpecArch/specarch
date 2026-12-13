package extract

import (
	"strings"
	"testing"
)

// TestFallbackWhysKeepsEveryWording checks that the merge still finds a
// fallback question in a tree that an earlier extract wrote: the set
// holds the current why and the earlier one, and no catch-all why.
func TestFallbackWhysKeepsEveryWording(t *testing.T) {
	if !fallbackWhys[fallbackWhy] {
		t.Fatalf("fallbackWhys does not hold the current fallbackWhy")
	}
	earlier := 0
	for why := range fallbackWhys {
		if why == catchAllWhy {
			t.Fatalf("fallbackWhys holds the catch-all why")
		}
		if strings.Contains(why, "never dropped.") {
			earlier++
		}
	}
	if earlier != 1 {
		t.Fatalf("fallbackWhys holds %d earlier wordings, want 1", earlier)
	}
}
