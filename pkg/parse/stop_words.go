//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what stopWords — the candidates that end at j with a mark that closes the word before it (stopAt: the full stop, the dots, the ellipsis, the comma) written right after a sign between letters that is read as a word of its own (sc.mid): that sign's word with the mark as its closing piece (교차?…다음 → 교차 ?+…[:기호:줄임표] 다음), one for each candidate of the mark that stands, grown from each candidate kept before the sign (keptAt), with its preference 0 as the sign's word alone has (signWords); the sign is named 기호 until the stretches are made (expandMid)
package parse

func (sc *scan) stopWords(cands []*path, best [][]*path, j int) []*path {
	stops, start := sc.stopAt(j)
	q := sc.midStart(start)
	if _, ok := sc.mid[q]; len(stops) == 0 || !ok || (sc.starts != nil && !sc.starts[q]) {
		return cands
	}
	for _, stop := range stops {
		e := sc.wordOf(q, j, tail{start: start, as: midName, pieces: []piece{stop}})
		e.pref = 0
		for _, p := range sc.keptAt(best, q) {
			cands = append(cands, grow(p, e))
		}
	}
	return cands
}
