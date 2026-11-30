//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStopWords — a mark that closes the words before it inside a unit is a word of its own after the candidates kept where it begins: one part named as the mark, no stem, with preference 0 and the mark's verdict; after a sign read as a word of its own it is a word of its own too (교차 ? … 다음); commas in a row are words one by one; nothing is added where no mark ends
package parse

import "testing"

func TestStopWords(t *testing.T) {
	sc := scanOf("구름,돌")
	best := [][]*path{{{verdict: 1}}, nil, nil, nil, nil}
	got := sc.stopWords(nil, best, 3)
	if len(got) == 0 {
		t.Fatal("no candidate kept before the comma")
	}
	for _, p := range got {
		parts := p.last.word.Parts
		if p.last.end != 3 || p.last.word.End != 3 || p.last.pref != 0 || p.last.verdict != 1 || len(parts) != 1 || parts[0].Text != "," || parts[0].Name != nameOf("기호:쉼표") || parts[0].Stem || p.prev.last.end != 2 {
			t.Fatal("the comma as a word of its own after the word before it", p.last, p.prev.last)
		}
	}
	if got[0].prev.sig != "구름[ko:추정:체언]" {
		t.Fatal("the word before the comma", got[0].prev.sig)
	}
	if got = sc.stopWords(nil, best, 2); len(got) != 0 {
		t.Fatal("no mark ends there", got)
	}
	ask := scanOf("구름?…돌")
	ends := ask.search()
	found := false
	for _, p := range ends {
		found = found || p.sig == "구름[ko:추정:체언] ?[기호] …[:기호:줄임표] 돌[ko:추정:체언]"
	}
	if !found {
		t.Fatal("the ellipsis after a question mark between letters is a word of its own")
	}
	commas := scanOf("구름,,돌")
	found = false
	for _, p := range commas.search() {
		found = found || p.sig == "구름[ko:추정:체언] ,[:기호:쉼표] ,[:기호:쉼표] 돌[ko:추정:체언]"
	}
	if !found {
		t.Fatal("commas in a row are words one by one")
	}
}
