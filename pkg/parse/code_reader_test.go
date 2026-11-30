//ff:func feature=parse type=reader control=sequence
//ff:what TestCodeReader — a span of code is read to its end at once: its first stretch (the span with what is written onto it) holds the stretches of the other reading up to its own end and whether the span leans to the words (a Hangul syllable between the backticks), the sign after the letters follows as it was, and the trace lines are the unit's; a span with Latin letters alone does not lean
package parse

import "testing"

func TestCodeReader(t *testing.T) {
	ix, _ := newIndex(Options{})
	u := unitsOf(ix, "`곰 솜`을.", true)[0]
	rd := codeReader(ix, u, true, &netStats{})
	if len(rd.queue) != 2 || rd.run != nil || rd.queue[0].contest.Text != "`곰 솜`을" || rd.queue[1].contest.Text != "." {
		t.Fatal(rd.queue)
	}
	if first := rd.queue[0]; len(first.others) != 5 || !first.leans || first.others[4].at != 5 || len(rd.queue[1].others) != 0 {
		t.Fatal(first.others, first.leans)
	}
	if len(rd.notes) == 0 {
		t.Fatal("the trace lines of the unit")
	}
	latin := codeReader(ix, unitsOf(ix, "`a b`", false)[0], false, &netStats{})
	if len(latin.queue) != 1 || latin.queue[0].leans || len(latin.queue[0].others) != 4 || latin.notes != nil {
		t.Fatal(latin.queue)
	}
	none := codeReader(ix, unit{name: codeName}, false, &netStats{})
	if len(none.queue) != 0 {
		t.Fatal("a unit that reads into no stretch", none.queue)
	}
}
