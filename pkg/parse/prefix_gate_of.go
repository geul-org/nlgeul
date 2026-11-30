//ff:func feature=parse type=rule control=sequence
//ff:what prefixGateOf — the graph the word after a prefix must pass: the claim, the exception that the word is not what the prefix takes (a nominal or a predicate's stem of the word table, long enough; a number for a prefix of numbers), and the exception that the prefix and the word together are a word of the word table (the words of the table stand first)
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// The second exception keeps the prefix off only the reading it makes
// itself: the whole word is read as it was (재검토), and nothing that
// stood before is taken away.
func prefixGateOf() *entry {
	g := toulmin.NewGraph(prefixGate)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: prefixGate, Concludes: "열쇠"})
	except(g, rule.StemKind, whyPrefixTakes, &rule.Bits{Of: "kinds", Mask: kindNominal | kindVerb | kindAdj}, not).Attacks(claim)
	except(g, rule.PieceIs, whyPrefixWord, fact(rule.PieceWhole)).Attacks(claim)
	return &entry{name: prefixGate, g: g}
}
