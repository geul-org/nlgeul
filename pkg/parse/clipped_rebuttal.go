//ff:func feature=parse type=rule control=sequence
//ff:what clippedRebuttal — on the graph of a kind of stem, the rebuttal of its claim that the stem is read from a shortened form of speech that the standard does not take (놓 from 논 for 놓은: clippedKinds); no exception lifts it; the number of edges is returned
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// The form is written against the norm, as 먹아 and 줄은 are, so its
// force is theirs (forceClash): the reading stands, behind the readings
// the standard gives the same letters (논: 놀+ㄴ, the noun 논).
func clippedRebuttal(g *toulmin.Graph, claim *toulmin.Rule) int {
	g.Counter(rule.PieceIs).With(fact(rule.PieceClipped)).Attacks(claim, forceClash)
	return 1
}
