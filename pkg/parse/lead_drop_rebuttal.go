//ff:func feature=parse type=rule control=sequence
//ff:what leadDropRebuttal — on the graph of the copula's dropped stem, the rebuttal of its claim that the syllable before the stem is an 이 that begins the unit (rule.PieceLeads: 이+(이)+니, the nominal 이 with the stem dropped), at the force forceDropLead; the number of edges is returned
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// The dictionary has 이 as a dependent noun (a person: 들어온 이) and as
// a pronoun, so a unit that begins with 이 and goes on with a closing
// the stem is dropped before may be that nominal with the copula's stem
// left out after its vowel. The same letters are far more often the
// stem itself written apart from its nominal (책 이다), and which of the
// two it is shows only in the unit before; the rebuttal keeps the
// nominal read as a candidate behind that one.
func leadDropRebuttal(d *toulmin.Graph, claim *toulmin.Rule) int {
	d.Counter(rule.PieceIs).With(fact(rule.PieceLeads)).Attacks(claim, forceDropLead)
	return 1
}
