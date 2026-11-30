//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what search — read a unit token by token: at each place look up the markers that end there, and grow every candidate that reaches the place before them (before them a date written with full stops that ends there with its last full stop, as a word of no markers: dateWords; the letters from the unit's head read as particles written apart from the word before the unit: headParticles; and the signs between letters and the marks that close the words before them read as words of their own: signWords, stopWords; and the copula's tail right after a full stop that follows a number: stopCopulas; only a candidate a graph rejects is dropped; none is left out for its place among the others); the candidates that reach the end come back, best first, with the candidates of the whole unit as markers that attach to the unit before
package parse

func (sc *scan) search() []*path {
	n := len(sc.s)
	if n == 0 {
		return nil
	}
	sc.prepare()
	best := make([][]*path, n+1)
	best[0] = []*path{{verdict: 1}}
	for j := 1; j <= n; j++ {
		var cands []*path
		tails := sc.tailsAt(j)
		sc.marks[j] = markedFrom(tails)
		cands = sc.dateWords(cands, best, j)
		cands = sc.headParticles(cands, best, j)
		for _, t := range tails {
			cands = sc.extend(cands, best, t, j)
		}
		cands = sc.signWords(cands, best, j)
		cands = sc.stopWords(cands, best, j)
		cands = sc.stopCopulas(cands, best, tails, j)
		best[j] = sc.settle(sc.whole(cands, best, j, false))
	}
	return sc.settle(append(best[n], sc.attached()...))
}
