//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStemCandidatesLatin — a stem no table lists that is a run of Latin letters with Hangul after it ending in a nominal of the table is read once more whole as a new nominal (추정:체언) with a new word's verdict; a stem that ends in no nominal is not
package parse

import "testing"

func TestStemCandidatesLatin(t *testing.T) {
	found := false
	for _, c := range wordsScan("SK학교", layerCost).stemCandidates(0, tail{start: 4}, true, false) {
		found = found || (c.name == guessNounName && c.stem == "SK학교" && c.v > 0)
	}
	if !found {
		t.Fatal("the whole name as a new nominal")
	}
	for _, c := range wordsScan("SK가나", layerCost).stemCandidates(0, tail{start: 4}, true, false) {
		if c.name == guessNounName && c.v > 0 {
			t.Fatal("no nominal at the end", c)
		}
	}
}
