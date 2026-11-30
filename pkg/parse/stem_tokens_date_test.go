//ff:func feature=parse type=reader control=sequence
//ff:what TestStemTokensDate — a date written with full stops read with its last full stop is one token, as the atom of its numbers is; the same letters as a new word, and a date's name on a stem that holds no such full stop, are as many tokens as tokens counts
package parse

import "testing"

func TestStemTokensDate(t *testing.T) {
	sc := scanOf("2005.3.1.부터")
	sc.search()
	date := stemCandidate{kindCandidate{0, dateName, 1}, "2005.3.1.", ""}
	if got := sc.stemTokens(0, 9, date); got != 1 {
		t.Fatal(got)
	}
	if got := sc.stemTokens(0, 9, stemCandidate{kindCandidate{}, "2005.3.1.", ""}); got != sc.tokens(0, 9) || got < 2 {
		t.Fatal("a new word", got)
	}
	if got := sc.stemTokens(0, 8, stemCandidate{kindCandidate{0, dateName, 1}, "2005.3.1", ""}); got != sc.tokens(0, 8) || got != 1 {
		t.Fatal("the atom alone", got)
	}
}
