//ff:func feature=parse type=rule control=sequence
//ff:what TestLeadDropRebuttal — the rebuttal is one edge; on a graph it lowers the claim of a dropped stem right after a syllable 이 that begins the unit to about a third (above 0), and leaves the claim as it was for any other piece
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestLeadDropRebuttal(t *testing.T) {
	g := toulmin.NewGraph("시험")
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: "시험", Concludes: "표지"})
	if n := leadDropRebuttal(g, claim); n != 1 {
		t.Fatal(n)
	}
	at := func(p rule.Piece) float64 { v, _ := verdictOf(g, p, "이니", false); return v }
	if v := at(rule.Piece{Form: "이", HasStem: true, Prev: '이', After: "맺음:니", Leads: true}); v <= 0.3 || v >= 0.34 {
		t.Error("right after an 이 that begins the unit", v)
	}
	if v := at(rule.Piece{Form: "이", HasStem: true, Prev: '이', After: "맺음:니"}); v != 1 {
		t.Error("an 이 that ends a longer nominal", v)
	}
}
