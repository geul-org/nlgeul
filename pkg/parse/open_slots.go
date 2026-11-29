//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what openSlots — the tails of slots alone that end a unit with no closing after them (되+었, 가+(았), 하+시+었): every run of slots that ends at j, read with a word table at the unit's end only, each after a predicate's stem of the word table (a run with a graph of its own for the word before it keeps that graph) and with a verdict no higher than that of the graph openStemName, a new word's; in a unit read as markers written apart from their word none
package parse

import (
	"math"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// A slot stands before a closing: where the unit ends on it the closing
// is written in the next unit (되었 으니), which this unit does not show.
func (sc *scan) openSlots(j int) []tail {
	if !sc.ix.lexed || sc.attach || j != len(sc.s) {
		return nil
	}
	out := sc.slots(j, rule.SlotClosing)
	for i := range out {
		ps := append([]piece{}, out[i].pieces...)
		ps[0].verdict = math.Min(ps[0].verdict, sc.ix.openStem)
		out[i].pieces = ps
		if out[i].gate == nil {
			out[i].gate = sc.ix.pred
		}
	}
	return out
}
