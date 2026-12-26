package approval

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SpecArch/specarch/internal/verified"
)

// A tick on a risk is the promise to do what it plans (ADR-263). It
// changes the documents that show the mark !, but not the digest an
// approval holds, so an approval stays valid.
func TestDigestIgnoresTickOfRisk(t *testing.T) {
	data, err := os.ReadFile("../../spec/tests/validate-risks/specarch.yaml")
	if err != nil {
		t.Fatal(err)
	}
	digest := func(text []byte) string {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "specarch.yaml"), text, 0o644); err != nil {
			t.Fatal(err)
		}
		d, err := Digest(dir)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	ticked, refused := verified.Write("specarch.yaml", data, map[string][]verified.Tick{
		"/risks/RISK-1": {{By: "clerk", Name: "Alex Example", At: "2026-12-26T09:00:00+07:00", Text: "0123456789ab"}},
	})
	if len(refused) > 0 || string(ticked) == string(data) {
		t.Fatalf("the tick was not written: %v", refused)
	}
	if digest(ticked) != digest(data) {
		t.Error("the tick of a risk changes the digest of an approval")
	}
}
