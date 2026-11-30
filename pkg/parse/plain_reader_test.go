//ff:func feature=parse type=reader control=sequence
//ff:what TestPlainReader — a unit read as it is asked for: the signs before its letters are made at once, the letters are left to the net, the signs after come when the net is done, and the trace lines begin with the unit's own when a trace is kept (none otherwise)
package parse

import "testing"

func TestPlainReader(t *testing.T) {
	ix, _ := newIndex(Options{})
	u := unitsOf(ix, "…곰.", false)[0]
	u.notes = []string{"n"}
	rd := plainReader(ix, u, true, &netStats{})
	if len(rd.queue) != 1 || rd.queue[0].contest.Text != "…" || rd.run == nil || rd.after == nil || len(rd.notes) == 0 || rd.notes[0] != "n" {
		t.Fatal(rd.queue, rd.notes)
	}
	if got := drained(rd); len(got) != 3 || got[2].contest.Text != "." {
		t.Fatal(got)
	}
	if quiet := plainReader(ix, u, false, &netStats{}); quiet.notes != nil {
		t.Fatal("no trace is kept", quiet.notes)
	}
}
