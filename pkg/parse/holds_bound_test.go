//ff:func feature=parse type=helper control=sequence
//ff:what TestHoldsBound — a nominal of the word table with no marker holds a fused form of 거; a nominal with a marker, a word of another kind, and a new word do not
package parse

import "testing"

func TestHoldsBound(t *testing.T) {
	if !holdsBound(step{kind: kindNominal, word: Eojeol{Parts: []Part{{Text: "우리", Stem: true}}}}) {
		t.Fatal("a nominal with no marker")
	}
	if holdsBound(step{kind: kindNominal, word: Eojeol{Parts: []Part{{Text: "우리"}, {Text: "가"}}}}) || holdsBound(step{kind: kindVerb, word: Eojeol{Parts: []Part{{Text: "가"}}}}) || holdsBound(step{word: Eojeol{Parts: []Part{{Text: "꾸꾸"}}}}) {
		t.Fatal("no nominal with no marker")
	}
}
