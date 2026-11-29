//ff:func feature=parse type=helper control=sequence
//ff:what TestClosedLen — the letters of the parts after a word's first part are counted (Hangul and signs one each); a word of one part has none
package parse

import "testing"

func TestClosedLen(t *testing.T) {
	if got := closedLen(Eojeol{Parts: []Part{{Text: "?"}, {Text: "……"}, {Text: "."}}}); got != 3 {
		t.Fatal(got)
	}
	if got := closedLen(Eojeol{Parts: []Part{{Text: "가나"}}}); got != 0 {
		t.Fatal(got)
	}
}
