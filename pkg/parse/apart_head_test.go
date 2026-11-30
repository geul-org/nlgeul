//ff:func feature=parse type=helper control=sequence
//ff:what TestApartHead — Hangul syllables that begin with a title of article 48 or a dependent noun after a nominal of article 42 begin with a word written apart; others do not
package parse

import "testing"

func TestApartHead(t *testing.T) {
	if !apartHead("교수님") || !apartHead("씨가") || !apartHead("내에") {
		t.Fatal("a title or a dependent noun at the head")
	}
	if apartHead("생명보험") || apartHead("") {
		t.Fatal("no such word at the head")
	}
}
