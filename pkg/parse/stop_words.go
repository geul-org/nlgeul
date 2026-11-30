//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what stopWords — the candidates that end at j with a mark that closes the words before it inside a unit (stopAt: the full stop, the dots, the ellipsis, the comma) read as a word of its own, as such a mark is at a unit's edge (했다.그리고 → 했다 .[:기호:마침표] 그리고, 교차?…다음 → 교차 ?[:기호:물음표] …[:기호:줄임표] 다음): one for each candidate of the mark that stands (stopWord), grown from each candidate kept where the mark begins (keptAt: those that end with the word before it, with a sign read as a word of its own or with another mark)
package parse

// The mark is no piece of the word before it (the user's decision of
// 2026-11-30: a punctuation mark is written as a word of its own, at a
// unit's edge or inside it); the tails it closes are seen only by the
// readers that ask how letters read (stoppedTails).
func (sc *scan) stopWords(cands []*path, best [][]*path, j int) []*path {
	stops, start := sc.stopAt(j)
	for _, stop := range stops {
		e := stopWord(stop, j)
		for _, p := range sc.keptAt(best, start) {
			cands = append(cands, grow(p, e))
		}
	}
	return cands
}
