//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestFixedNoun — end to end with the word table of testdata, a fused form of 거 (건 = 거+(는)) stands right after a nominal of the table with no marker (학교건), told nounAfter, as it does after a modifying closing; a fused form of a fixed word (이게) is told no such thing
package parse

import (
	"strings"
	"testing"
)

func TestFixedNoun(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	if got := streamText(r, "학교건"); !strings.Contains(got, "거[ko:의존명사:거]+(는)[ko:보조사:는]") {
		t.Fatal("거 and 는 right after a nominal\n" + got)
	}
	sc := wordsScan("학교건", layerCost)
	sc.nounEnds[2] = true
	found := false
	for _, x := range sc.fixed(3, -1, "") {
		found = found || (x.only == "건" && x.nounAfter && x.again != nil)
	}
	if !found {
		t.Fatal("the fused form told nounAfter")
	}
	for _, x := range wordsScan("이게", layerCost).fixed(2, -1, "") {
		if x.nounAfter {
			t.Fatal("a fused form of a fixed word", x)
		}
	}
}
