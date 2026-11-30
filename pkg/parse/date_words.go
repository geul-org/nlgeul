//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what dateWords — the candidates that end at j with a date written with full stops, its last full stop with it, as a word of no markers (dateStopTails: 2005.3.1., 2013.10.), grown from each candidate kept where the date begins; the date stands there inside a unit and at its end alike, as the full stop that closed the word of its numbers did
package parse

func (sc *scan) dateWords(cands []*path, best [][]*path, j int) []*path {
	for _, t := range sc.dateStopTails(j) {
		cands = sc.extend(cands, best, t, j)
	}
	return cands
}
