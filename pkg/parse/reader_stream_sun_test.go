//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamSun — end to end with the word table of testdata, 순 right after a word that ends in a modifying closing is the dependent noun 수 with 는 put under it (먹을 순 = 수+(는)), as 건 is 거 with 는
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamSun(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"먹을 순 없다": "\n수[ko:의존명사:수]+(는)[ko:보조사:는]\n",
		"먹는 건 사과": "\n거[ko:의존명사:거]+(는)[ko:보조사:는]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
}
