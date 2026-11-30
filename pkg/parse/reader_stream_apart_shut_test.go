//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamApartShut — end to end with a small word table: right onto a sign of a pair that closes, a suffix read after a nominal (용, 용+으로) and a particle written as it is spoken (루 for 로, 두 for 도) are read as markers of the word the sign closes, with no stem, beside the reading of the letters as a word; after a space, and right onto a sign that only opens, they are not read so
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamApartShut(t *testing.T) {
	r, err := New(Options{Words: "testdata/words-suffix.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"‘사업’용 공장":   "\n+용[ko:접미:용]\n",
		"‘사업’용으로 보다": "\n+용[ko:접미:용]+으로[ko:부사격:으로]\n",
		"사람(학교)루 보다": "\n+루[ko:부사격:로]\n",
		"(학교)두 보다":   "\n+두[ko:보조사:도]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for in, not := range map[string]string{
		"‘사업’ 용 공장": "+용[ko:접미:용]",
		"‘용 공장":     "+용[ko:접미:용]",
		"학교 루 보다":   "+루[ko:부사격:로]",
	} {
		if got := streamText(r, in); strings.Contains(got, not) {
			t.Errorf("%s: %q read with no closing sign before it\n%s", in, not, got)
		}
	}
}
