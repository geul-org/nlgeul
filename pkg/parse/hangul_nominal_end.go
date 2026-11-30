//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what hangulNominalEnd — do Hangul syllables end in a nominal of the word table of two syllables or more: some ending of them of that length is a word the table gives as a nominal (생명보험 ends in 보험, 농협은행 in 은행; 없는게 and 말고 do not)
package parse

func (ix *index) hangulNominalEnd(hangul string) bool {
	r := []rune(hangul)
	for k := 0; k+2 <= len(r); k++ {
		if ix.lex[string(r[k:])].kinds&kindNominal != 0 {
			return true
		}
	}
	return false
}
