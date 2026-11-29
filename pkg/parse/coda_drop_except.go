//ff:func feature=parse type=rule control=sequence
//ff:what codaDropExcept — with a word table, on the graph of the copula's dropped stem, the exception that lifts "no vowel stands before it" before a closing of droppableCoda (야, which attaches to the copula's stem alone: 불+(이)+야 for 불이야 as speech and older writing have it), and the rebuttal that lowers the stem read so (a final consonant before it: the stem mostly stays there, forceDropCoda); the number of edges is returned (0 with no word table: the word before must be a nominal of the table, copulaReads)
package parse

import (
	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// Neither the vocative 야 nor the particle 야 stands after a final
// consonant (아, 이야 do), so 야 written right after one is the closing
// of the copula with its stem left out.
func (ix *index) codaDropExcept(d *toulmin.Graph, claim, vowel *toulmin.Rule) int {
	if !ix.lexed {
		return 0
	}
	except(d, rule.Listed, whyCodaTakes, listed("droppableCoda", rule.ListAfter, droppableCoda)).Attacks(vowel)
	d.Counter(rule.PieceAfter).With(&rule.Bits{Of: "after", Mask: rule.AfterVowel}).Attacks(claim, forceDropCoda)
	return 2
}
