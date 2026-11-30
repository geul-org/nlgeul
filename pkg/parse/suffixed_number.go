//ff:func feature=parse type=helper control=sequence
//ff:what suffixedNumber — is the word before a tail a number a suffix of numberSuffixes (사, 용) is read right after: its stem is named as a number or an order is (the kind 수, numberName, and a number a sign joins into a date, a time, a range or a ratio too: 15:00경; but not a number written with a point, pointed; the kind 차례), a number ends where the tail starts, and the tail's first piece is such a suffix (3사, 제2사, 4용)
package parse

import "slices"

func (sc *scan) suffixedNumber(t tail, e step) bool {
	if len(t.pieces) == 0 || !sc.numEnds[t.start] || !slices.Contains(numberSuffixes, t.pieces[0].text) {
		return false
	}
	stem := e.word.Parts[0]
	return stem.Name.Kind == nameOf(orderName).Kind || ((numberName(stem.Name) || stem.Name.Kind == numName) && !pointed(stem.Name.kindForm(), stem.Text))
}
