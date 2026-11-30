//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what prefixedAt — the candidates kept at b grown by every word that begins at b with a prefix of the table of prefixes and ends with tail t at j (prefixed); nothing with no word table (the graph of prefixes is made with one), where b is not the head of the unit (after another word written onto it the letter may as well belong to that word, and the letters alone do not tell: 조세범처벌법), or where no candidate is kept at b
package parse

func (sc *scan) prefixedAt(cands []*path, kept []*path, t tail, b, j int) []*path {
	if sc.ix.prefixGate == nil || b != 0 || len(kept) == 0 {
		return cands
	}
	for _, p := range prefixes {
		cands = sc.prefixed(cands, kept, p, t, b, j)
	}
	return cands
}
