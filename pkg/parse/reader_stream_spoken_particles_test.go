//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamSpokenParticles — end to end with a small word table: the particle 로 written 루 as it is spoken (나무+루, 길+루 after ㄹ) is read with the letters as they stand and the name of the standard particle, after a nominal of the table; not after a consonant other than ㄹ, where 로 does not stand either, and not after a word the table does not hold
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamSpokenParticles(t *testing.T) {
	r, err := New(Options{Words: "testdata/words-apart-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"나무루 가다": "\n나무[ko:열쇠:체언]+루[ko:부사격:로]\n",
		"길루 가다":  "\n길[ko:열쇠:체언]+루[ko:부사격:로]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for in, not := range map[string]string{"집루 가다": "루[ko:부사격:로]", "뷁루 가다": "루[ko:부사격:로]"} {
		if got := streamText(r, in); strings.Contains(got, not) {
			t.Errorf("%s: %q where the standard particle does not stand\n%s", in, not, got)
		}
	}
}
