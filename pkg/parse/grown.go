//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what grown — the candidates kept at b, each grown by the word from b to j that tail t makes, once for each way its stem stands (a kind, a set, a name; growWord), when the word before the tail passes the tail's graph for that kind, the stem's last syllable is one it may have (restored), and the stem stands (a new word as its graph judges it); behind the graph of a suffix (suffixGate) the word's verdict is the lesser of its own and the graph's (lowered where the stem and the suffix together are a word of the word table)
package parse

import "math"

// Only the graph of a suffix hands its verdict on: the other graphs keep
// a word off or let it through as they always did.
func (sc *scan) grown(cands []*path, kept []*path, t tail, b, j int) []*path {
	if !sc.restored(b, t) {
		return cands
	}
	for _, e := range sc.stepsOf(b, j, t) {
		v := sc.gated(b, t, e)
		if v > 0 && t.gate == sc.ix.suffixGate {
			e.verdict = math.Min(e.verdict, v)
		}
		if v > 0 {
			cands = sc.growWord(cands, kept, t, e, b, j)
		}
	}
	return cands
}
