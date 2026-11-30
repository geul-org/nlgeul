//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what stopCopulas — the candidates that end at j with the copula's tail written right after a full stop that follows a number (13.이었는데 → 13 .[:기호:마침표] +이[ko:서술격:이]+었+는데: 13일이었는데 with its unit left out): each tail of the copula's stem (copulaName) that begins right after such a full stop, as a word of markers alone that attaches to the word before it (loneOf), grown from each candidate kept there whose last word is that full stop (stopWords); a tail that a mark closes, and a full stop after anything but a number, add none
package parse

// The full stop is a word of its own and the copula's stem is no stem of
// a word, so the copula reads as it does right after a closing sign
// (」+이+다): the word it belongs to, the number, stands before the full
// stop (the user's decision of 2026-11-30). A full stop after a word is
// the end of a sentence, and what follows begins the next one.
func (sc *scan) stopCopulas(cands []*path, best [][]*path, tails []tail, j int) []*path {
	for _, t := range tails {
		s := t.start
		if t.stopped || len(t.pieces) == 0 || t.pieces[0].names != copulaName || s < 2 || sc.s[s-1] != '.' || !sc.numEnds[s-1] {
			continue
		}
		e := sc.loneOf(t, j)
		for _, p := range sc.keptAt(best, s) {
			if p.last.end == s && stopWordOf(p.last.word) {
				cands = append(cands, grow(p, e))
			}
		}
	}
	return cands
}
