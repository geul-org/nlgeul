//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what cutWord — do the digits that end at a place end a run of Latin letters and digits that was cut before them (digitCut) and that is, as a whole, a word of the word table (MP3 before 개): the word of the table stands first, and the digits read as a number of their own under a unit stay a candidate behind it
package parse

func (sc *scan) cutWord(end int) bool {
	if !sc.numEnds[end] {
		return false
	}
	for b, e := range sc.wide {
		if e != end {
			continue
		}
		if _, ok := sc.ix.lex[string(sc.s[b:end])]; ok {
			return true
		}
	}
	return false
}
