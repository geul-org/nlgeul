//ff:func feature=parse type=reader control=sequence
//ff:what TestStopWords — a mark that closes the word before it written right after a sign between letters closes that sign's word: the word is the sign named 기호 and the mark as its piece, grown from the candidates kept before the sign, with preference 0; nothing is added where no such mark ends, where the mark stands after letters, or where no word may begin at the sign
package parse

import "testing"

func TestStopWords(t *testing.T) {
	sc := scanOf("구름?…돌")
	best := [][]*path{{{verdict: 1}}, nil, nil, nil, nil, nil}
	got := sc.stopWords(nil, best, 4)
	if len(got) != 1 || got[0].last.end != 4 || got[0].last.pref != 0 || got[0].prev.sig != "구름[ko:추정:체언]" {
		t.Fatal(got)
	}
	parts := got[0].last.word.Parts
	if len(parts) != 2 || parts[0].Name != nameOf(midName) || parts[0].Text != "?" || parts[1].Text != "…" || parts[1].Name != nameOf(ellipsisName) {
		t.Fatal("the sign and the mark that closes it", parts)
	}
	if got = sc.stopWords(nil, best, 3); len(got) != 0 {
		t.Fatal("no mark ends there", got)
	}
	if got = scanOf("구름…돌").stopWords(nil, best, 3); len(got) != 0 {
		t.Fatal("the mark closes letters", got)
	}
	sc.starts = map[int]bool{}
	if got = sc.stopWords(nil, best, 4); len(got) != 0 {
		t.Fatal("no word may begin at the sign", got)
	}
}
