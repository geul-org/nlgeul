//ff:func feature=parse type=rule control=sequence
//ff:what jointGraph — the judgment graph of the hyphen that joins two amounts written with no space (jointName: 2021년-2030년 → -[:붙임:-]): the claim "this hyphen joins the words on its two sides", and the exception that it is not the hyphen cut out between two amounts (MarkJoins); the number of edges is returned
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func jointGraph() (*toulmin.Graph, int) {
	g := toulmin.NewGraph(jointName)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: jointName, Concludes: "기호"})
	except(g, rule.MarkIs, whyNotJoins, &rule.Bits{Of: "mark", Mask: rule.MarkJoins}, not).Attacks(claim)
	return g, 1
}
