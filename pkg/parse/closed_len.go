//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what closedLen — how many letters the parts after a word's first part hold (the marks that close a sign read as a word of its own: … of ?+…); 0 for a word of one part
package parse

func closedLen(w Eojeol) int {
	n := 0
	for _, p := range w.Parts[1:] {
		n += len([]rune(p.Text))
	}
	return n
}
