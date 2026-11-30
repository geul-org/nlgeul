//ff:func feature=parse type=rule control=sequence
//ff:what prefixGateOf — the graph the word after a prefix must pass: the claim, the exception that the word is not what the prefix takes (a nominal or a predicate's stem of the word table, long enough; a number for a prefix of numbers), and the rebuttal (forceWhole) that the prefix and the word together are a word of the word table (the words of the table stand first and the prefix reading stays behind them)
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// Where the prefix and the word together are a word of the table
// (재검토), the prefix reading is not taken away: it is lowered as a
// suffix reading is (forceWhole), and prefixStep takes the lesser verdict,
// so the whole word stands first and the prefix reading comes behind it.
func prefixGateOf() *entry {
	g := toulmin.NewGraph(prefixGate)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: prefixGate, Concludes: "열쇠"})
	except(g, rule.StemKind, whyPrefixTakes, &rule.Bits{Of: "kinds", Mask: kindNominal | kindVerb | kindAdj}, not).Attacks(claim)
	g.Counter(rule.PieceIs).With(fact(rule.PieceWhole)).With(&rule.Claim{Name: whyPrefixWord, Concludes: "반박"}).Attacks(claim, forceWhole)
	return &entry{name: prefixGate, g: g}
}
