//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAddNumbersStopped — two numbers joined by a full stop with a full stop right after them and letters after that (1.28.은, 8.3.부터, 1961.12.이전) are read first as a date, the decimal of the same letters right behind it; with no full stop after them (1.28에서) or with the full stop at the unit's end (2.5.) the decimal stays first and the date stands behind it as a candidate (plainShapes)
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
		if !strings.HasPrefix(got[0].String(), c.nums+"[수:날짜]+.[기호:마침표]") || !strings.HasPrefix(got[1].String(), c.nums+"[수:십진]+.[기호:마침표]") {
			t.Errorf("%s: date first, decimal right behind: %q", c.text, got)
		}
	}
	for _, c := range []struct{ text, nums string }{{"1.28에서", "1.28"}, {"2.5.", "2.5"}} {
		seg, _ := r.Stream(c.text).Next()
		got := seg.Nodes[0].Contest.Branches
		if !strings.HasPrefix(got[0].String(), c.nums+"[수:십진]") || !strings.Contains(streamText(r, c.text), c.nums+"[수:날짜]") {
			t.Errorf("%s: decimal first, the date a candidate: %q", c.text, got)
		}
	}
}
