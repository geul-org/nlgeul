//ff:func feature=parse type=rule control=sequence
//ff:what addGuess — the graph of letters right after a number guessed to be a unit by their shape alone (guessUnitName: BU of 1688BU): the claim, the exceptions a unit of the table has (no number stands right before it, letters run on right after it), and the rebuttal that no table lists the letters, with the force of a new word
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// A unit of the table is one of a closed set and stands with verdict
// 1; a guess is in no table, as a new word is, so it stands no higher
// than one.
func (ix *index) addGuess() {
	g := toulmin.NewGraph(guessUnitName)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: guessUnitName, Concludes: "표지"})
	except(g, rule.PieceIs, whyNoNumber, fact(rule.PieceNum), not).Attacks(claim)
	except(g, rule.PieceRight, whyRight, &rule.Bits{Of: "right", Mask: rule.RightOther}).Attacks(claim)
	g.Counter(rule.PieceRead).With(&rule.Claim{Name: whyNoUnitTable, Concludes: "반박"}).Attacks(claim, forceNew)
	ix.guess, ix.graphs, ix.edges = &entry{name: guessUnitName, slot: placeUnit, g: g}, ix.graphs+1, ix.edges+3
}
