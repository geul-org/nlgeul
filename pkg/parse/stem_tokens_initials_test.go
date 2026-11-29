//ff:func feature=parse type=reader control=sequence
//ff:what TestStemTokensInitials — initials written with full stops read as a run of Latin letters are one token, as a run is; the same letters as a new word, and a run's name on a stem that is no initials, are as many tokens as tokens counts
package parse

import "testing"

func TestStemTokensInitials(t *testing.T) {
	sc := scanOf("X.Y.는")
	sc.search()
	run := stemCandidate{kindCandidate{0, runName, sc.ix.run}, "X.Y.", ""}
	if got := sc.stemTokens(0, 4, run); got != 1 {
		t.Fatal(got)
	}
	if got := sc.stemTokens(0, 4, stemCandidate{kindCandidate{}, "X.Y.", ""}); got != sc.tokens(0, 4) || got < 2 {
		t.Fatal("a new word", got)
	}
	if got := sc.stemTokens(0, 3, stemCandidate{kindCandidate{0, runName, sc.ix.run}, "X.Y", ""}); got != sc.tokens(0, 3) || got < 2 {
		t.Fatal("no initials", got)
	}
}
