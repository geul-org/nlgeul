//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what cutStem — is the stem from b to a tail a whole run of Latin letters and digits that was cut before its digits (digitCut: box12 before 개), under a tail whose first piece is one read after a number (a unit, 여, 째, a greater number): that piece stands on the run's digits as their number (10개), not on the run as a whole
package parse

func (sc *scan) cutStem(b int, t tail) bool {
	if sc.wide[b] != t.start || !sc.numEnds[t.start] || len(t.pieces) == 0 || t.pieces[0].text == "" {
		return false
	}
	first := t.pieces[0]
	letters := []rune(first.text)
	for _, e := range sc.ix.after[letters[len(letters)-1]] {
		if e.form == first.text && e.name == first.names {
			return true
		}
	}
	return false
}
