//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSearch — 다음으로써 comes back with 다음+으로써 first and 다음+으로 써 second; no candidate takes a marker for a new word's stem after a boundary; an empty unit has no candidates; a unit that is a particle chain (로) comes back with its candidate as markers attaching to the unit before, next to the new word, and a unit that is also a word (이) keeps the word's candidate; the scan is not left attaching
package parse

import "testing"

func TestSearch(t *testing.T) {
	got := scanOf("다음으로써").search()
	if len(got) < 2 || got[0].sig != "다음[ko:추정:체언]+으로써[ko:부사격:으로써]" || got[1].sig != "다음[ko:추정:체언]+으로[ko:부사격:으로] 써[ko:추정:체언]" {
		t.Fatal(got[0].sig, got[1].sig)
	}
	for _, p := range wordsScan("곰이다", layerCost).search() {
		if p.sig == "곰[ko:추정:체언] 이[ko:추정:용언]+다[ko:맺음:다]" {
			t.Fatal("a marker read as a new word's stem after a boundary", p.sig)
		}
	}
	if scanOf("").search() != nil {
		t.Fatal("empty")
	}
	lone := scanOf("로")
	var attach, bare bool
	for _, p := range lone.search() {
		attach = attach || (p.sig == "+로[ko:부사격:로]" && p.last.word.Attach && p.verdict <= lone.ix.unknown)
		bare = bare || p.sig == "로[ko:추정:체언]"
	}
	if !attach || !bare || lone.attach {
		t.Fatal("로: the attached candidate next to the new word", attach, bare)
	}
	sigs := map[string]bool{}
	for _, p := range scanOf("이").search() {
		sigs[p.sig] = true
	}
	if !sigs["+이[ko:주격:이]"] || !sigs["+이[ko:보격:이]"] || !sigs["이[ko:관형사:이]"] {
		t.Fatal("이: the attached candidate next to the word's", sigs)
	}
}
