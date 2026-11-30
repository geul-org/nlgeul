//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what addNumbers — the graphs of numbers: a run of digits, each candidate of each sign between runs of digits (the full stop gets two shapes of a number, then the two shapes of a date of two numbers with a full stop after them, stopShapes, then its own joins, then the shapes of a date and a time of two numbers that ask no full stop after them, plainShapes), the candidates of a slash and a hyphen that join the runs of a name, the signs at a number's front, the prefix 제 before a number, the range sign after a unit, and the pieces after a number (여, the units, 째 and the suffixes that stand where it stands, and 여 once more where 째 stands, after a number and its unit: 5분여), and the graph of a unit read with no number written onto it (loneUnitGraph: its claim is rebutted with the force of a new word, since no number stands on it), and the graph of a number that is no run of digits read where nothing in its word tells that it is a number (loneNumberGraph: rebutted with the force of a new word too), and the graph of a greater number written in Hangul right before the digits of the same number (bigFrontGraph: a closed set, no rebuttal), and the graph of letters right after a number guessed to be a unit (addGuess), and the graph of a quotation mark right after a digit read as a unit of measure (measureGraph)
package parse

import (
	"math"
	"slices"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// A number and the words of the unit table are closed sets: their
// graphs have no rebuttal, so they stand with verdict 1. The tables
// give the pieces after a number no counts: each is taken as one of
// the table's entries, as a token no table lists is taken as one of
// the Hangul syllables, and a greater number as one of its own few.
// The shapes of a number between full stops come before the full stop's
// own joins (the version among them): of the same letters read two ways
// the one named first comes first, and numbers of full stops in the
// shape of a date are a date before a version (the orthography's
// appendix on punctuation, 마침표 (3): 1919. 3. 1.). The shapes of a
// date and a time of two numbers with no full stop after them
// (plainShapes) come after the joins: the decimal stays first.
func (ix *index) addNumbers() {
	g := toulmin.NewGraph(numGraph)
	g.Rule(rule.PieceRead).With(&rule.Claim{Name: numGraph, Concludes: "열쇠"})
	ix.number = verdict(g, rule.Piece{})
	ix.graphs++
	ix.signs = map[rune][]*entry{}
	for _, sign := range signOrder {
		for _, s := range signShapes[sign] {
			ix.signs[sign] = append(ix.signs[sign], shapeGraph(s))
			ix.graphs, ix.edges = ix.graphs+1, ix.edges+1
		}
	}
	for _, s := range stopShapes {
		ix.signs['.'] = append(ix.signs['.'], stoppedGraph(s))
		ix.graphs, ix.edges = ix.graphs+1, ix.edges+2
	}
	ix.signs['.'] = append(ix.signs['.'], ix.joins...)
	for _, s := range plainShapes {
		ix.signs['.'] = append(ix.signs['.'], shapeGraph(s))
		ix.graphs, ix.edges = ix.graphs+1, ix.edges+1
	}
	for _, sign := range nameOrder {
		ix.signs[sign] = append(ix.signs[sign], nameGraph(nameSigns[sign]))
		ix.graphs, ix.edges = ix.graphs+1, ix.edges+2
	}
	digits := &rule.Bits{Of: "sides", Mask: rule.SideDigit}
	ix.fronts = map[rune]*entry{}
	for _, sign := range headOrder {
		ix.fronts[sign] = frontGraph(headSigns[sign], digits, true)
		ix.graphs, ix.edges = ix.graphs+1, ix.edges+1
	}
	ix.order = orderGraph(digits)
	ix.graphs, ix.edges = ix.graphs+1, ix.edges+2
	ix.tilde = frontGraph(tildeName, digits, false)
	ix.graphs, ix.edges = ix.graphs+1, ix.edges+1
	ix.after = map[rune][]*entry{}
	ix.afterPrefs = map[bool]float64{false: math.Log10(1 / float64(len(unitRows)+afterOthers)), true: math.Log10(1 / float64(len([]rune(sinoBigs))))}
	for _, r := range sinoBigs {
		ix.addAfter(bigName, string(r), placeBig)
	}
	ix.addAfter(overName, overForm, placeOver)
	ix.addAfter(orderName, "째", placeOrder)
	ix.addAfter(overName, overForm, placeOrder)
	for _, s := range unitSuffixes {
		if !slices.Contains(unitWords, s) {
			ix.addAfter("접미:"+s, s, placeOrder)
		}
	}
	for _, row := range unitRows {
		ix.addAfter(unitLabel+row.Cells[1], row.Cells[0], placeUnit)
	}
	for _, s := range unitSuffixes {
		if slices.Contains(unitWords, s) {
			ix.addAfter("접미:"+s, s, placeOrder)
		}
	}
	lone := toulmin.NewGraph(loneUnitGraph)
	unit := lone.Rule(rule.PieceRead).With(&rule.Claim{Name: loneUnitGraph, Concludes: "열쇠"})
	lone.Counter(rule.PieceRead).With(&rule.Claim{Name: whyNoNumber, Concludes: "반박"}).Attacks(unit, forceNew)
	ix.loneUnit, ix.graphs, ix.edges = verdict(lone, rule.Piece{}), ix.graphs+1, ix.edges+1
	alone := toulmin.NewGraph(loneNumberGraph)
	number := alone.Rule(rule.PieceRead).With(&rule.Claim{Name: loneNumberGraph, Concludes: "열쇠"})
	alone.Counter(rule.PieceRead).With(&rule.Claim{Name: whyNoNumberSign, Concludes: "반박"}).Attacks(number, forceNew)
	ix.loneNumber, ix.graphs, ix.edges = verdict(alone, rule.Piece{}), ix.graphs+1, ix.edges+1
	front := toulmin.NewGraph(bigFrontGraph)
	front.Rule(rule.PieceRead).With(&rule.Claim{Name: bigFrontGraph, Concludes: "열쇠"})
	ix.bigFront, ix.graphs = verdict(front, rule.Piece{}), ix.graphs+1
	ix.addGuess()
	g, edges := measureGraph()
	ix.measure, ix.graphs, ix.edges = g, ix.graphs+1, ix.edges+edges
}
