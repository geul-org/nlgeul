//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestClippedRebuttal — the rebuttal is one edge; on a graph of a kind of stem it lowers the verdict of a stem told Clipped, above 0 (the reading stays a candidate behind those of the standard), and leaves the verdict of any other stem as it was; the graphs of the verb's and the adjective's stems have it, the others do not
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestClippedRebuttal(t *testing.T) {
	g := toulmin.NewGraph("시험")
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: "시험", Concludes: "열쇠"})
	if n := clippedRebuttal(g, claim); n != 1 {
		t.Fatal(n)
	}
	plain, _ := verdictOf(g, rule.Piece{Form: "놓"}, "", false)
	rebutted, _ := verdictOf(g, rule.Piece{Form: "놓", Clipped: true}, "", false)
	if plain != 1 || rebutted <= 0 || rebutted >= plain {
		t.Fatal(plain, rebutted)
	}
	ix := &index{lexTotal: 1e8}
	ix.addKinds()
	for _, kind := range kindOrder {
		p := rule.Piece{Form: "가르", Tail: map[bool]int{true: rule.TailPred, false: rule.TailBare}[kind&(kindVerb|kindAdj) != 0], Count: ix.seenEnough()}
		free, _ := verdictOf(ix.kinds[kind], p, "", false)
		p.Clipped = true
		lowered, _ := verdictOf(ix.kinds[kind], p, "", false)
		if has := kind&(kindVerb|kindAdj) != 0; free <= 0 || (has && (lowered <= 0 || lowered >= free)) || (!has && lowered != free) {
			t.Error(kindLabel[kind], free, lowered)
		}
	}
}
