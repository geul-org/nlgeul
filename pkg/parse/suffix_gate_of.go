//ff:func feature=parse type=rule control=sequence
//ff:what suffixGateOf — the graph the word before a suffix of nounSuffixes must pass: the claim, the exception that the word is no nominal of the word table, the rebuttal (forceWhole) that the stem and the suffix together are a word of the word table, or two words of it written together (the words of the table stand first and the suffix reading stays behind them), and the exception that the suffix's letter is the prefix 제 of a number right after it
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// It is named as the nominal gate is. Where the stem and the suffix
// together are a word of the table (합격률), the
// suffix reading is not taken away: a word of the table does not keep
// another reading that fits the letters off the candidates. It is lowered
// as a unit after a Hangul numeral that makes a word with it is
// (forceWhole), and grown words take the gate's verdict (gated), so the
// whole word stands first and the suffix reading comes behind it.
func suffixGateOf() *entry {
	g := toulmin.NewGraph(nominalGate)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: nominalGate, Concludes: "열쇠"})
	except(g, rule.StemKind, whyKind, &rule.Bits{Of: "kinds", Mask: kindNominal}, not).Attacks(claim)
	g.Counter(rule.PieceIs).With(fact(rule.PieceWhole)).With(&rule.Claim{Name: whyJoinedWord, Concludes: "반박"}).Attacks(claim, forceWhole)
	except(g, rule.PieceIs, whyOrderJoint, fact(rule.PieceOrder)).Attacks(claim)
	return &entry{name: nominalGate, g: g}
}
