//ff:func feature=parse type=rule control=sequence
//ff:what TestExistExcept — five edges on the graph of an adjective's stem: the stem of 없다 stands before 느냐 (the lift's reason in the trace) with nothing rebutting it, the stem of 좋다 stands there too but lower (the form is written against the dictionary's attachment: rebutted), and neither stands before a closing only verbs take (없는다, 좋는다), where the lift of 없 is itself defeated with its reason; another predicate tail is not rebutted
package parse

import (
	"slices"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestExistExcept(t *testing.T) {
	g := toulmin.NewGraph("열쇠:x")
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: "열쇠:x", Concludes: "열쇠"})
	tail := except(g, rule.StemTail, whyStemTail, &rule.Bits{Of: "tail", Mask: kindTails[kindAdj]})
	tail.Attacks(claim)
	if n := existExcept(g, claim, tail); n != 5 {
		t.Fatal("edges", n)
	}
	exist, why := verdictOf(g, rule.Piece{Form: "없", Tail: rule.TailExist}, "", true)
	if exist != 1 || !slices.Contains(why, whyExistStem) {
		t.Fatal("없 before 느냐", exist, why)
	}
	loose, why := verdictOf(g, rule.Piece{Form: "좋", Tail: rule.TailExist}, "", true)
	if loose <= 0 || loose >= exist || !slices.Contains(why, whyExistLoose) {
		t.Fatal("좋 before 느냐 stands, lower", loose, why)
	}
	if v, why := verdictOf(g, rule.Piece{Form: "없", Tail: rule.TailVerb}, "", true); v > 0 || !slices.Contains(why, whyStemTail) || !slices.Contains(why, whyNotExist) {
		t.Fatal("없 before a closing only verbs take", v, why)
	}
	if v, why := verdictOf(g, rule.Piece{Form: "좋", Tail: rule.TailVerb}, "", true); v > 0 || !slices.Contains(why, whyStemTail) {
		t.Fatal("좋 before a closing only verbs take", v, why)
	}
	if v, _ := verdictOf(g, rule.Piece{Form: "좋", Tail: rule.TailPred}, "", true); v != 1 {
		t.Fatal("좋 before another predicate tail", v)
	}
}
