//ff:func feature=parse type=rule control=sequence
//ff:what existExcept — on the graph of an adjective's stem, against the exception that its kind does not take what follows, what lifts it: the stem is one of 있다, 없다 and 계시다 (existStems); and against that, that the closing after it is not one those stems take (existClosings: 느냐); and what lifts it for any other adjective's stem: the closing after it is one of those (아니+느냐, 좋+느니, written against the dictionary's attachment), a reading the claim is then rebutted for (forceClash), which a stem of 있다, 없다 and 계시다 lifts; the number of edges is returned
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// The dictionary gives 느냐 after the stems of 있다, 없다 and 계시다 as
// after a verb's (없느냐), and after no other adjective's (좋으냐). It
// is written after other adjectives' stems all the same (아니느냐,
// 좋느냐, 과분하느니): such a form is read as a form that does not fit
// what stands before it is (먹아, 줄은), behind the readings the tables
// give.
func existExcept(g *toulmin.Graph, claim, tail *toulmin.Rule) int {
	stem := except(g, rule.Listed, whyExistStem, listed("existStems", rule.ListForm, existStems))
	stem.Attacks(tail)
	except(g, rule.StemTail, whyNotExist, &rule.Bits{Of: "tail", Mask: rule.TailExist}).Attacks(stem)
	except(g, rule.StemTail, whyExistLoose, &rule.Bits{Of: "tail", Mask: ^rule.TailExist}).Attacks(tail)
	clash := g.Counter(rule.StemTail).With(&rule.Bits{Of: "tail", Mask: ^rule.TailExist})
	clash.Attacks(claim, forceClash)
	except(g, rule.Listed, whyExistStem, listed("existStems", rule.ListForm, existStems)).Attacks(clash)
	return 5
}
