//ff:func feature=parse type=rule control=sequence
//ff:what mateShutGraph — the judgment graph of a quotation mark that closes a mark of another shape (“ closed by ", ' by ’, ’ read as opening by ′): the claim "this sign closes a pair", and the exceptions against it: no quotation mark of another shape of its own mark stands open with none of its kind open (MarkMateOpened; the usual closing reads it when one of its kind is), and what the sign's row bars (it stands inside a word, right after a digit); the candidate is lowered by a rebuttal (forceQuoteSide) where an opening mark is written, as the usual closing is, and right after a digit, where a straight mark is a unit of measure or closes nothing as it did (3" inside “…”: closing a mark of another shape there asks for two things written against the rule); the number of edges is returned
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// Its name is that of the usual closing (닫기:"): the two never stand in
// the same way, as one asks that a sign of its kind stands open and the
// other that none does.
func mateShutGraph(sign rune, row pairRow) (*toulmin.Graph, int) {
	full := shutName + ":" + string(sign)
	g := toulmin.NewGraph(full)
	claim := g.Rule(rule.PieceRead).With(&rule.Claim{Name: full, Concludes: "기호"})
	except(g, rule.MarkIs, whyNoMate, &rule.Bits{Of: "mark", Mask: rule.MarkMateOpened}, not).Attacks(claim)
	g.Counter(rule.MarkIs).With(&rule.Bits{Of: "mark", Mask: rule.MarkOpenSide | rule.MarkAfterDigit}).Attacks(claim, forceQuoteSide)
	edges := 2
	if row.bars&barWord != 0 {
		except(g, rule.MarkBoth, whyInWord, &rule.Bits{Of: "sides", Mask: rule.SideAlnum}).Attacks(claim)
		edges++
	}
	if row.bars&barDigit != 0 {
		except(g, rule.MarkIs, whyAfterDigit, &rule.Bits{Of: "mark", Mask: rule.MarkAfterDigit}).Attacks(claim)
		edges++
	}
	return g, edges
}
