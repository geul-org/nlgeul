//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStopCopulas — after a number and a full stop read as a word of its own, the copula's tail is a word of markers alone that attaches to the word before (13 . +이+다); not after a full stop that follows a word, not for a tail of no copula, and not for a candidate whose last word is not the full stop
package parse

import (
	"strings"
	"testing"
)

func TestStopCopulas(t *testing.T) {
	found := false
	for _, p := range scanOf("13.이다").search() {
		found = found || strings.HasSuffix(p.sig, ".[:기호:마침표] +이[ko:서술격:이]+다[ko:맺음:다]")
	}
	if !found {
		t.Fatal("the copula after a number's full stop")
	}
	for _, p := range scanOf("가나.이다").search() {
		if strings.Contains(p.sig, " +이[ko:서술격:이]") {
			t.Fatal("after a word's full stop", p.sig)
		}
	}
	sc := scanOf("13.이다")
	best := make([][]*path, 6)
	best[0] = []*path{{verdict: 1}}
	tails := sc.tailsAt(5)
	if got := sc.stopCopulas(nil, best, tails, 5); len(got) != 0 {
		t.Fatal("no candidate kept after the full stop", got)
	}
	if got := sc.stopCopulas(nil, best, []tail{{start: 3, pieces: []piece{{text: "이다", names: "주격:이"}}}}, 5); len(got) != 0 {
		t.Fatal("a tail of no copula", got)
	}
}
