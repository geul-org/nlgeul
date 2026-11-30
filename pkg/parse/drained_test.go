//ff:func feature=parse type=helper control=sequence
//ff:what TestDrained — every stretch a reader has left, in order: the signs before the letters, the stretches of the letters, the signs after; none from a reader read to its end
package parse

import "testing"

func TestDrained(t *testing.T) {
	ix, _ := newIndex(Options{})
	rd := newUnitReader(ix, unitsOf(ix, "…곰.", false)[0], false, &netStats{})
	got := drained(rd)
	if len(got) != 3 || got[0].contest.Text != "…" || got[1].contest.Text != "곰" || got[2].contest.Text != "." {
		t.Fatal(got)
	}
	if again := drained(rd); again != nil {
		t.Fatal("read to its end", again)
	}
}
