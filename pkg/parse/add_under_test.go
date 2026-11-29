//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestAddUnder — two graphs and five edges: the particle under a nominal's last syllable stands at the end of its unit, lowered to (1-forceUnder)/(1+forceUnder), and not before a particle or another Hangul letter; the gate passes a nominal of the word table and turns down a stem that is none, and one whose written letters are a word or a predicate's form, each with its reason
package parse

import (
	"math"
	"slices"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAddUnder(t *testing.T) {
	ix := &index{}
	ix.addUnder()
	if ix.graphs != 2 || ix.edges != 5 || ix.under.name != underStemName || ix.underGate.name != underStemGate {
		t.Fatal(ix.graphs, ix.edges, ix.under, ix.underGate)
	}
	low := (1 - forceUnder) / (1 + forceUnder)
	if v, why := verdictOf(ix.under.g, rule.Piece{Form: "를", HasStem: true, Right: rule.RightDone, Next: -1}, "", true); math.Abs(v-low) > 1e-9 {
		t.Fatal("at the end of the unit", v, why)
	}
	for _, right := range []int{rule.RightParticle, rule.RightOther} {
		if v, why := verdictOf(ix.under.g, rule.Piece{Form: "를", HasStem: true, Right: right, Next: -1}, "", true); v > 0 || !slices.Contains(why, whyRight) {
			t.Fatal("before a Hangul letter", right, v, why)
		}
	}
	for _, c := range []struct {
		p    rule.Piece
		pass bool
		why  string
	}{
		{rule.Piece{Form: "고양이", HasStem: true, Next: -1, Stem: kindNominal}, true, ""},
		{rule.Piece{Form: "뷁", HasStem: true, Next: -1}, false, whyKind},
		{rule.Piece{Form: "지우", HasStem: true, Next: -1, Stem: kindVerb}, false, whyKind},
		{rule.Piece{Form: "마시", HasStem: true, Next: -1, Stem: kindNominal, Whole: true}, false, whyUnderWhole},
	} {
		v, why := verdictOf(ix.underGate.g, c.p, "", true)
		if (v > 0) != c.pass || (!c.pass && !slices.Contains(why, c.why)) {
			t.Errorf("%+v: %v %v", c.p, v, why)
		}
	}
}
