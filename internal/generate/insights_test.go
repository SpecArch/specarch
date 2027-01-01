package generate

import "testing"

// TestLabelledKeepsATable gives texts of several lines to labelled. The
// words become one paragraph after the label, as before. A Markdown table
// stays as it is written, after an empty line, and the words after it are a
// paragraph of their own. Lines that start with the sign of a table and
// have no line of dashes under the first one are words.
func TestLabelledKeepsATable(t *testing.T) {
	for _, c := range []struct{ what, label, text, want string }{
		{"words only", "Today: ", "  The desk closes\n  at eight.\n\n  Members wait.\n", "Today: The desk closes at eight. Members wait."},
		{"no text", "Today: ", " \n", "Today:"},
		{"a table between words", "**Insight:** ", "The hours differ.\n\n  | Day | Open |\n  | :--- | ---: |\n  | Monday | 08:00 |\nThe desk tells\neach change.\n",
			"**Insight:** The hours differ.\n\n| Day | Open |\n| :--- | ---: |\n| Monday | 08:00 |\n\nThe desk tells each change."},
		{"a table first", "**Insight:** ", "| Day | Open |\n|---|---|\n| Monday | 08:00 |\n", "**Insight:**\n\n| Day | Open |\n|---|---|\n| Monday | 08:00 |"},
		{"two tables", "", "| A |\n| --- |\n| 1 |\n\n| B |\n| --- |\n", "| A |\n| --- |\n| 1 |\n\n| B |\n| --- |"},
		{"a sign with no line of dashes", "Today: ", "| one | two |\n| three | four |\n", "Today: | one | two | | three | four |"},
		{"a line of dashes alone", "Today: ", "closed\n| --- |\n", "Today: closed | --- |"},
	} {
		if got := labelled(c.label, c.text); got != c.want {
			t.Errorf("%s: labelled gives\n%q\nwant\n%q", c.what, got, c.want)
		}
	}
}
