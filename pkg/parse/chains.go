//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what chains — every particle chain that ends at j, as long as the kinds of its particles follow one another (rule.Links: no length is set), read right to left through the index; each candidate of a particle (one for each name) is followed back by its own kind, and the word before it passes its own graph (but for the suffix 이 of a name with nothing after it, read after another piece, the graph of the piece nearer the stem: keepGate); a fused form with a fixed first word before it is told the particle's name too (fixed: 그게+야); an auxiliary particle is read right after a linking closing too, and the emphatic 가 only after another particle (not after an honorific, a number's unit, or a closing), 를 of emphasis only after 에 and 으로 (emphKept); a full stop right after a number is a piece of the number's word too (numberStop: 31.까지), and a chain right after a date written with full stops is read on that date with its last full stop too (dateStopTails: 2005.3.1.부터); a particle read only right after a closing (ended) is read there and nowhere else; a particle read against the norm (misfit) is read on a stem or after another particle only, not after a number's unit or a closing; the particle right on a stem is read as onStem gives it (asked again where a sign that ends a sentence closes the unit)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// next is the kind of the particle to the right (-1 for none), depth
// the number of particles already read there.
func (sc *scan) chains(j, depth, next int) []tail {
	if j < 1 {
		return nil
	}
	pieces, from, starts := sc.readGroup(classParticle, j, next, false)
	ends, endFrom := sc.onStem(j, next, pieces, from)
	var out []tail
	for _, k := range sc.groupKeys(pieces, from, j) {
		pc, e, start := pieces[k], from[k], starts[k]
		if e.ended {
			out = append(out, sc.afterClosings(start, depth, pc, e)...)
			continue
		}
		if end, ok := ends[k]; ok && e.slot != rule.LinkEmph {
			out = append(out, withGate([]tail{{start: start, pieces: []piece{end}}}, endFrom[k].gate)...)
		}
		here := joined(emphKept(e, sc.chains(start, depth+1, e.slot)), pc)
		here = append(here, joined(sc.fixed(start, e.slot, e.name), pc)...)
		if e.called {
			out = append(out, keepGate(here, e.gate)...)
		} else {
			out = append(out, withGate(here, e.gate)...)
		}
		if e.slot == rule.LinkEmph || e.misfit {
			continue
		}
		out = append(out, joined(sc.loneHonors(start, false), pc)...)
		out = append(out, joined(sc.units(start, 0, false), pc)...)
		out = append(out, joined(sc.dateStopTails(start), pc)...)
		out = append(out, joined(sc.numberStop(start), pc)...)
		out = append(out, sc.afterClosings(start, depth, pc, e)...)
	}
	return out
}
