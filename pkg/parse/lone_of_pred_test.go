//ff:func feature=parse type=reader control=sequence
//ff:what TestLoneOfPred — a unit read as the markers of a predicate's tail alone has a verdict no higher than the graph apartTail gives, or a piece's verdict when that is lower
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestLoneOfPred(t *testing.T) {
	sc := scanOf("다")
	sc.ix.apartTail = sc.ix.unknown / 2
	tl := tail{start: 0, pieces: []piece{{text: "다", names: "맺음:다", verdict: 1, tail: rule.TailPred}}}
	e := sc.loneOf(tl, 1)
	if e.verdict != sc.ix.apartTail {
		t.Fatal(e.verdict, sc.ix.apartTail)
	}
	tl.pieces[0].verdict = sc.ix.apartTail / 2
	if e = sc.loneOf(tl, 1); e.verdict != sc.ix.apartTail/2 {
		t.Fatal(e.verdict, sc.ix.apartTail)
	}
}
