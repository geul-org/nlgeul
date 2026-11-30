//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAddNumbersStopped — two numbers joined by a full stop with a full stop right after them and letters after that (1.28.은, 8.3.부터, 1961.12.이전) are read first as a date, the decimal of the same letters right behind it; and the date holds that full stop (1.28.[:수:날짜]+은); with no full stop after them (1.28에서) the decimal stays first and the date stands behind it as a candidate (plainShapes); with the full stop at the unit's end (2.5.) the date holds the full stop too, and the decimal stands before a full stop of its own
package parse

import (
	"strings"
	"testing"
)

func TestAddNumbersStopped(t *testing.T) {
	r := streamReader(t, "words-stream.tsv")
	for _, c := range []struct{ text, nums string }{{"1.28.은", "1.28"}, {"8.3.부터", "8.3"}, {"1961.12.이전", "1961.12"}} {
		seg, _ := r.Stream(c.text).Next()
		got := seg.Nodes[0].Contest.Branches
		if !strings.HasPrefix(got[0].String(), c.nums+".[:수:날짜]+") || !strings.HasPrefix(got[1].String(), c.nums+"[:수:십진]+.[:기호:마침표]") {
			t.Errorf("%s: date first, decimal right behind: %q", c.text, got)
		}
	}
	seg, _ := r.Stream("1.28에서").Next()
	if got := seg.Nodes[0].Contest.Branches; !strings.HasPrefix(got[0].String(), "1.28[:수:십진]") || !strings.Contains(streamText(r, "1.28에서"), "1.28[:수:날짜]") {
		t.Errorf("1.28에서: decimal first, the date a candidate: %q", got)
	}
	end := streamText(r, "2.5.")
	if !strings.Contains(end, "\n2.5.[:수:날짜]\n") || !strings.Contains(end, "\n2.5[:수:십진]") || strings.Contains(end, "2.5[:수:날짜]") {
		t.Errorf("2.5.: the date with its full stop, and the decimal before a full stop of its own: %s", end)
	}
}
