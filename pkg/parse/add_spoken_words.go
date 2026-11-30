//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what addSpokenWords — the key of every row of the table of closed-set words written as they are spoken (그리구 for 그리고), in the order of the written forms: the entry of the standard word under the written form, with the standard word's name, graph, kinds and what its set takes, so that the word is printed with the letters as they stand and the standard name (그리구[ko:접속 부사:그리고]); a row whose standard word is no closed-set word makes none
package parse

import "sort"

// The entry is the standard word's own but for its form: the graph is
// shared, since it asks only what follows the word. The written form is
// no line of the word table, so its count is 0 there.
func (ix *index) addSpokenWords() {
	forms := make([]string, 0, len(spokenWords))
	for wrote := range spokenWords {
		forms = append(forms, wrote)
	}
	sort.Strings(forms)
	for _, wrote := range forms {
		right := spokenWords[wrote]
		standard := ix.words[right]
		if standard == nil {
			continue
		}
		e := *standard
		e.form = wrote
		ix.words[wrote] = &e
		ix.closed[wrote] |= ix.closed[right]
		ix.takes[wrote] |= ix.takes[right]
	}
}
