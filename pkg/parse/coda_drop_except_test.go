//ff:func feature=parse type=rule control=sequence
//ff:what TestCodaDropExcept — with a word table the exception and the rebuttal are two edges: the exception "no vowel stands before it" no longer turns down the claim before 야 after a final consonant, where the rebuttal lowers it to about a third; after a vowel the claim stands as it was, and before another closing after a final consonant the exception still turns it down; without a word table nothing is added
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestCodaDropExcept(t *testing.T) {
	build := func(lexed bool) (*toulmin.Graph, int) {
		g := toulmin.NewGraph("시험")
		claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: "시험", Concludes: "표지"})
		vowel := except(g, rule.PieceAfter, whyAfter, &rule.Bits{Of: "after", Mask: rule.AfterVowel})
		vowel.Attacks(claim)
		return g, (&index{lexed: lexed}).codaDropExcept(g, claim, vowel)
	}
	g, n := build(true)
	if n != 2 {
		t.Fatal(n)
	}
	at := func(g *toulmin.Graph, p rule.Piece) float64 { v, _ := verdictOf(g, p, "마당야", false); return v }
	if v := at(g, rule.Piece{Form: "이", HasStem: true, Prev: '당', After: "맺음:야"}); v <= 0.3 || v >= 0.34 {
		t.Error("before 야 after a final consonant", v)
	}
	if v := at(g, rule.Piece{Form: "이", HasStem: true, Prev: '과', After: "맺음:야"}); v != 1 {
		t.Error("after a vowel", v)
	}
	if v := at(g, rule.Piece{Form: "이", HasStem: true, Prev: '당', After: "맺음:다"}); v > 0 {
		t.Error("before another closing after a final consonant", v)
	}
	bare, n := build(false)
	if n != 0 {
		t.Fatal(n)
	}
	if v := at(bare, rule.Piece{Form: "이", HasStem: true, Prev: '당', After: "맺음:야"}); v > 0 {
		t.Error("without a word table", v)
	}
}
