//ff:func feature=parse type=reader control=sequence
//ff:what TestRangeLefts — what a range sign may stand right after: a number and its unit, and, with a word table, a number and its unit with a suffix written onto the unit (the suffix read once more after the unit's pieces); nothing after a word that is no number
package parse

import "testing"

func TestRangeLefts(t *testing.T) {
	if got := scanOf("1월~3월").rangeLefts(2); len(got) != 1 || got[0].start != 1 || got[0].pieces[0].text != "월" {
		t.Fatal(got)
	}
	if got := scanOf("가을~3월").rangeLefts(2); len(got) != 0 {
		t.Fatal("no number", got)
	}
	ix, _ := newIndex(Options{Words: "testdata/words-affix.tsv"})
	sc := &scan{ix: ix, s: []rune("460년경~370년")}
	sc.prepare()
	got := sc.rangeLefts(5)
	if len(got) == 0 || got[0].start != 3 || len(got[0].pieces) != 2 || got[0].pieces[0].text != "년" || got[0].pieces[1].names != "접미:경" {
		t.Fatal("a suffix on the unit", got)
	}
	if !sc.rangeAt(5) || sc.rangeAt(4) {
		t.Fatal("the sign after the suffix is the range sign, and no other place is")
	}
}
