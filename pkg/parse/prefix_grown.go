//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what prefixGrown — the candidates kept at b, each grown by the word that prefix p (the letters from b to m) makes with the word from m to j that tail t makes, once for each way that word's stem stands and passes the tail's graph (as grown reads a word from m), when the prefix stands before it (prefixStep)
package parse

func (sc *scan) prefixGrown(cands []*path, kept []*path, p prefix, t tail, b, m, j int) []*path {
	if !sc.restored(m, t) {
		return cands
	}
	for _, e := range sc.stepsOf(m, j, t) {
		if e.verdict <= 0 || !sc.gated(m, t, e) {
			continue
		}
		if w, ok := sc.prefixStep(p, t, e, b, m); ok {
			cands = sc.growWord(cands, kept, t, w, b, j)
		}
	}
	return cands
}
