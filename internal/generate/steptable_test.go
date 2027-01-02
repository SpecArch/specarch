package generate

import "testing"

func TestStepTableIsOneWithAColumnForTheAction(t *testing.T) {
	rows := func(heads ...string) []PageRow {
		row := PageRow{}
		for _, head := range heads {
			row.Cells = append(row.Cells, plainSpans(head))
		}
		return []PageRow{row}
	}
	for _, c := range []struct {
		rows []PageRow
		want bool
	}{
		{rows("Step", "Action", "Check"), true},
		{rows("Step", "Actor", "What happens"), true},
		{rows("Page", "Element", "What it does"), false},
		{nil, false},
	} {
		if got := stepTable(c.rows); got != c.want {
			t.Errorf("stepTable(%v) = %v, want %v", c.rows, got, c.want)
		}
	}
}
