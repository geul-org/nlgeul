//ff:func feature=parse type=reader control=sequence
//ff:what TestJoinsBare — one hyphen after a candidate whose last word is a stem alone joins words (no dash is read there); after a word that ends in a marker it does not; a run of hyphens and another sign are not asked
package parse

import "testing"

func TestJoinsBare(t *testing.T) {
	bare := &path{last: step{word: Eojeol{Parts: []Part{{Text: "구름", Stem: true}}}}}
	marked := &path{last: step{word: Eojeol{Parts: []Part{{Text: "구름", Stem: true}, {Text: "은"}}}}}
	sc := scanOf("구름-돌")
	if !sc.joinsBare(2, 3, bare) || sc.joinsBare(2, 3, marked) {
		t.Fatal("one hyphen")
	}
	if scanOf("구름--돌").joinsBare(2, 4, bare) {
		t.Fatal("a run of hyphens")
	}
	if scanOf("구름·돌").joinsBare(2, 3, bare) {
		t.Fatal("another sign")
	}
}
