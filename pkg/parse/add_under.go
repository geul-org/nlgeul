//ff:func feature=parse type=rule control=sequence
//ff:what addUnder — with a word table, the graph of the particle 는 or 를 put under the last syllable of a nominal as a final consonant (아버질 = 아버지+(를), underStems): the claim, the exceptions that a particle or another Hangul letter is written right after it (the particle ends its word), and the rebuttal that it is a form no table lists (forceUnder); and the graph the word before it must pass, with the exceptions that it is no nominal of the word table and that the letters as they are written are read otherwise by the tables (a word, a listed fused form, or a predicate's stem of the word table with the consonant as its closing: underWhole, which gated tells it)
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func (ix *index) addUnder() {
	g := toulmin.NewGraph(underStemName)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: underStemName, Concludes: "표지"})
	except(g, rule.PieceRight, whyRight, &rule.Bits{Of: "right", Mask: rule.RightOther}).Attacks(claim)
	except(g, rule.PieceRight, whyRight, &rule.Bits{Of: "right", Mask: rule.RightParticle}).Attacks(claim)
	g.Counter(rule.PieceRead).With(&rule.Claim{Name: whyUnderStem, Concludes: "반박"}).Attacks(claim, forceUnder)
	gate := toulmin.NewGraph(underStemGate)
	stands := gate.Rule(rule.PieceRead).With(&rule.Claim{Name: underStemGate, Concludes: "열쇠"})
	except(gate, rule.StemKind, whyKind, &rule.Bits{Of: "kinds", Mask: kindNominal}, not).Attacks(stands)
	except(gate, rule.PieceIs, whyUnderWhole, fact(rule.PieceWhole)).Attacks(stands)
	ix.under, ix.underGate = &entry{name: underStemName, g: g}, &entry{name: underStemGate, g: gate}
	ix.graphs, ix.edges = ix.graphs+2, ix.edges+5
}
