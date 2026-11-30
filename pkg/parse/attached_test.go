//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAttached — a unit that is a particle chain (로, 에서, 까지는) or a tail of the copula (인데, 이다) is read as markers alone: one word with no stem part, attaching to the unit before, printed with a leading "+", its verdict no higher than a new word's; 게 alone is 거 with 이 under it (주격, then 보격); 테니까 and 텐데 are 터 with the copula's stem (이) at the unit's head before the rest as a predicate tail, which do not attach either; 건요 and 게요 (거 and a particle with more after it) are not read so (게요 is the closing 게 and 요 written apart); 게 is the closing 게 written apart too (with a lower verdict than the readings of 거); a unit with a stem (곰이) is not read so; the scan is no longer attaching afterwards; end to end a unit that is also a word (이; 만, the dependent noun of the closed set) keeps its word candidate next to the attached one
package parse

import (
	"strings"
	"testing"
)

func TestAttached(t *testing.T) {
	for in, wants := range map[string][]string{
		"로":   {"+로[ko:부사격:로]"},
		"에서":  {"+에서[ko:주격:에서]", "+에서[ko:부사격:에서]"},
		"까지는": {"+까지[ko:보조사:까지]+는[ko:보조사:는]"},
		"인데":  {"+이[ko:서술격:이]+(ㄴ)데[ko:맺음:ㄴ데]"},
		"이다":  {"+이[ko:서술격:이]+다[ko:맺음:다]"},
	} {
		checkAttached(t, in, wants)
	}
	ge := scanOf("게")
	if got := ge.attached(); len(got) != 3 || got[1].sig != "거[ko:의존명사:거]+(이)[ko:주격:이]" || got[2].sig != "거[ko:의존명사:거]+(이)[ko:보격:이]" || got[1].last.word.Attach || got[0].sig != "+게[ko:맺음:게]" || !got[0].last.word.Attach || got[0].verdict >= got[1].verdict || ge.attach {
		t.Fatal("게 after a modifying form", got)
	}
	for in, want := range map[string]string{
		"테니까": "터[ko:줄임:테]+(이)[ko:서술격:이]+니까[ko:맺음:니까]",
		"텐데":  "터[ko:줄임:테]+(이)[ko:서술격:이]+(ㄴ)데[ko:맺음:ㄴ데]",
	} {
		sc := scanOf(in)
		if got := sc.attached(); len(got) != 1 || got[0].sig != want || got[0].last.word.Attach || got[0].last.end != len([]rune(in)) || sc.attach {
			t.Errorf("%s after a modifying form: %v", in, got)
		}
	}
	if got := scanOf("건요").attached(); len(got) != 0 {
		t.Errorf("건요: 거 with a particle and more after it: %s", got[0].sig)
	}
	if got := scanOf("게요").attached(); len(got) != 1 || got[0].sig != "+게[ko:맺음:게]+요[ko:보조사:요]" {
		t.Errorf("게요: no 거 with a particle and more after it, the closing 게 and 요 only: %v", got)
	}
	if got := scanOf("곰이").attached(); len(got) != 0 {
		t.Fatal("a unit with a stem", got[0].sig)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	if got := streamText(r, "곰 이"); !strings.Contains(got, "이[ko:관형사:이]") || !strings.Contains(got, "+이[ko:주격:이]") || !strings.Contains(got, "+이[ko:보격:이]") {
		t.Fatal("이 keeps its word candidate next to the attached one\n" + got)
	}
	if got := streamText(r, "곰 만"); !strings.Contains(got, "+만[ko:보조사:만]") || !strings.Contains(got, "\n만[ko:의존명사:만]\n") {
		t.Fatal("만 keeps its candidate as a word next to the attached one\n" + got)
	}
}
