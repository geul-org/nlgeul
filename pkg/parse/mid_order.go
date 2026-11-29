//ff:func feature=parse type=reader control=sequence
//ff:what midOrder — the candidate of a stem that is the prefix 제 and then one whole run of digits, read inside a word right after letters that end no number (요추제1: orderFront joins 제 to a number only where a word begins or a number ends): named as a number with that prefix is (차례:십진), with a number's verdict; the run of digits stays a number of its own too, so that 제 may still end the word before it (경제1: 경제 and 1)
package parse

import (
	"slices"
	"unicode"
)

// The atom of the digits begins after 제 only where orderFront left the
// prefix out of it, so the stem is read here only inside a word.
func (sc *scan) midOrder(b int, t tail) []kindCandidate {
	a, ok := sc.atoms[b+1]
	if b < 1 || sc.s[b] != orderHead || !ok || a.end != t.start || !a.num || slices.ContainsFunc(sc.s[b+1:t.start], func(r rune) bool { return !unicode.IsDigit(r) }) {
		return nil
	}
	return []kindCandidate{{0, orderNumName, sc.ix.number}}
}
