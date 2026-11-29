//ff:func feature=parse type=rule control=sequence
//ff:what addOpen — the graph of a predicate's stem that its unit ends on with no closing (주, 되+었), rebutted by "it ends with no closing" at the force of a new word's rebuttal, and the graph of a stem's last syllable 지, 찌 or 치 with 어 fused into it written as it sounds (물리처 = 물리치+어), rebutted by "ㅕ is written ㅓ as it sounds" at the force of a word written wrong; and the graph of a whole unit read as a predicate's tail written apart from its stem (+으+니), rebutted by "its stem is not in this unit" and by "a predicate's stem does not end a unit with no closing", each at a new word's force; each verdict is worked out once
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// A predicate's stem does not stand without a closing: nothing in the
// unit tells that the letters are the stem and not another word, so the
// reading is worth no more than a word no table lists (forceNew), as a
// unit with no number on it is (loneUnitGraph). A syllable written as it
// sounds is a wrong way to write the right one, and is rebutted as a
// word written wrong is (forceTypo), so that a right reading of the same
// letters comes first (저 the pronoun before 지+어). A whole unit read as
// a predicate's tail is rebutted twice at the force of a new word's
// rebuttal: its stem is not in the unit, as with particles written apart
// (loneOf), and the stem it attaches to ends the unit before with no
// closing, which a nominal before a particle does not need (였다 after a
// nominal is the copula's +이+었+다 before the slot 였 and 다).
func (ix *index) addOpen() {
	open := toulmin.NewGraph(openStemName)
	stem := open.Rule(rule.PieceRead).With(&rule.Claim{Name: openStemName, Concludes: "열쇠"})
	open.Counter(rule.PieceRead).With(&rule.Claim{Name: whyNoClosing, Concludes: "반박"}).Attacks(stem, forceNew)
	ix.openStem = verdict(open, rule.Piece{})
	sounded := toulmin.NewGraph(soundedName)
	syllable := sounded.Rule(rule.PieceRead).With(&rule.Claim{Name: soundedName, Concludes: "줄기"})
	sounded.Counter(rule.PieceRead).With(&rule.Claim{Name: whySounded, Concludes: "반박"}).Attacks(syllable, forceTypo)
	ix.sounded = verdict(sounded, rule.Piece{})
	apart := toulmin.NewGraph(apartTailName)
	tail := apart.Rule(rule.PieceRead).With(&rule.Claim{Name: apartTailName, Concludes: "꼬리"})
	apart.Counter(rule.PieceRead).With(&rule.Claim{Name: whyStemApart, Concludes: "반박"}).Attacks(tail, forceNew)
	apart.Counter(rule.PieceRead).With(&rule.Claim{Name: whyOpenHost, Concludes: "반박"}).Attacks(tail, forceNew)
	ix.apartTail = verdict(apart, rule.Piece{})
	ix.graphs, ix.edges = ix.graphs+3, ix.edges+4
}
