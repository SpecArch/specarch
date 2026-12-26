package validate

import (
	"reflect"
	"testing"
)

// A source file with CR LF line ends has the lines of the file with a line
// feed only, each without its trailing spaces and tabs (BUG-087).
func TestTrimmedLinesOfCRLF(t *testing.T) {
	want := []string{"func A() {", "", "\treturn", "}", ""}
	for _, text := range []string{
		"func A() {\n\n\treturn\n}\n",
		"func A() {\r\n\r\n\treturn\r\n}\r\n",
		"func A() { \t\r\n \r\n\treturn\t\n}\r\n",
	} {
		if got := trimmedLines(text); !reflect.DeepEqual(got, want) {
			t.Errorf("trimmedLines(%q) = %q, want %q", text, got, want)
		}
	}
}
