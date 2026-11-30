//ff:func feature=parse type=helper control=sequence
//ff:what TestNominalStemGuess — a stem no table lists that a guess names a nominal or a predicate's is a nominal stem as one with no name is; one guessed an adverb is not
package parse

import "testing"

func TestNominalStemGuess(t *testing.T) {
	if !nominalStem(Part{Text: "뚜루", Stem: true, Name: Name{"추정", "체언"}}) {
		t.Fatal("guessed a nominal")
	}
	if !nominalStem(Part{Text: "뚜루하", Stem: true, Name: Name{"추정", "용언"}}) {
		t.Fatal("guessed a predicate's: read on as the stem with no name was")
	}
	if nominalStem(Part{Text: "뚜루뚜루", Stem: true, Name: Name{"추정", "부사"}}) {
		t.Fatal("guessed an adverb")
	}
}
