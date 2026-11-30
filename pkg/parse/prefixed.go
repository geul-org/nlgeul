//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what prefixed — the candidates kept at b grown by the words that begin at b with prefix p written onto the word that tail t ends at j: nothing where the letters at b are not the prefix, nothing is left for a stem between the prefix and the tail, the word after the prefix would begin inside an atom, the tail names a stem other than the letters after the prefix, or that stem is a run cut before its digits (cutStem); else once for each way the tail is read after those letters (variants, prefixGrown)
package parse

func (sc *scan) prefixed(cands []*path, kept []*path, p prefix, t tail, b, j int) []*path {
	m := matchAt(sc.s, b, p.form)
	if m < 0 || m >= t.start || sc.inside[m] || (t.only != "" && sc.letters(m, t.start) != t.only) || sc.cutStem(m, t) {
		return cands
	}
	for _, read := range sc.variants(m, t) {
		cands = sc.prefixGrown(cands, kept, p, read, b, m, j)
	}
	return cands
}
