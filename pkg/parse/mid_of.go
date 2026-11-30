//ff:func feature=parse type=helper control=sequence
//ff:what midOf — the sign between letters that a word stands for: a word whose first part is named midName, at the place where the run of the sign that ends where the word ends begins (midStart); false for any other word
package parse

func (sc *scan) midOf(w Eojeol) (midSign, bool) {
	if len(w.Parts) == 0 || w.Parts[0].Name != nameOf(midName) {
		return midSign{}, false
	}
	m, ok := sc.mid[sc.midStart(w.End)]
	return m, ok
}
