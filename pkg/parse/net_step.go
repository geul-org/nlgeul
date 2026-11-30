//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what netStep — the states that end at place j (the places before it are worked out): a date written with full stops that ends at j with its last full stop is a word of no markers first (dateWords), then the letters from the unit's head read as particles written apart (headParticles), each tail that ends at j grows what is kept before its stem (extend), then the signs between letters read as words of their own (signWords) and the marks that close the words before them (stopWords) and the copula's tail right after a full stop that follows a number (stopCopulas) and the words of no markers, and the candidates are made states (settle); planted are states that stand at j before any of these (carried over from another scan: they keep their numbers of birth)
package parse

func (sc *scan) netStep(best [][]*path, j int, planted []*path) {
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
	best[j] = sc.settled(planted, sc.whole(cands, best, j, false))
}
