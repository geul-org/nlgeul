//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamStress — end to end with the word table of testdata, the auxiliary 야 right after a fused form that ends in the subject particle is a piece of the same word (그게야 = 그것+(이)+야, 누가야 = 누구+가+야); after a fused form that ends in another particle it is not (그건야), nor after a subject particle written out (고양이가야)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamStress(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"그게야 작다": "\n그것[ko:줄임:그게]+(이)[ko:주격:이]+야[ko:보조사:야]\n",
		"누가야 먹다": "\n누구[ko:줄임:누가]+가[ko:주격:가]+야[ko:보조사:야]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for in, not := range map[string]string{
		"그건야 작다":   "[ko:보조사:은]+야[ko:보조사:야]",
		"고양이가야 먹다": "가[ko:주격:가]+야[ko:보조사:야]",
	} {
		if got := streamText(r, in); strings.Contains(got, not) {
			t.Errorf("%s: %q\n%s", in, not, got)
		}
	}
}
