//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what growAlone — the candidates kept at b, each grown by one word from b to j of no markers; a word of the word table that only stands alone grows none of the candidates whose last word ends in a modifying closing or is a determiner (afterAdn, for the kind the stem stands as), and where a determiner ends, and where a nominal of the word table ends (nounEnds), is kept
package parse

func (sc *scan) growAlone(cands []*path, kept []*path, e step, b, j int) []*path {
	adn, det := sc.afterAdn(b, tail{start: j}, false, e.kind), sc.afterAdn(b, tail{start: j}, true, e.kind)
	candidates := sc.numberCandidates(e, b, j)
	for _, p := range kept {
		if (adn && p.last.adn) || (det && p.last.det) {
			continue
		}
		for _, r := range candidates {
			cands = append(cands, grow(p, r))
		}
		sc.detEnds[j] = sc.detEnds[j] || e.det
		sc.nounEnds[j] = sc.nounEnds[j] || e.kind == kindNominal
	}
	return cands
}
