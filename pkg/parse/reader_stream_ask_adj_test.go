//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamAskAdj — end to end with the word table of testdata, a particle is read right after the asking closings ㄴ가 and 은가 as after 는가: 예쁜가를 = 예쁘+(ㄴ)가+를, 고양이인가는 = 고양이+이+(ㄴ)가+는, 작은가에 = 작+은가+에; a particle such a closing does not take is not read there (예쁜가처럼)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamAskAdj(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"예쁜가를 묻다":    "\n예쁘[ko:열쇠:형용사]+(ㄴ)가[ko:맺음:ㄴ가]+를[ko:목적격:를]\n",
		"고양이인가는 모르다": "\n고양이[ko:열쇠:체언]+이[ko:서술격:이]+(ㄴ)가[ko:맺음:ㄴ가]+는[ko:보조사:는]\n",
		"작은가에 달리다":   "\n작[ko:열쇠:형용사]+은가[ko:맺음:은가]+에[ko:부사격:에]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	if got := streamText(r, "예쁜가처럼 묻다"); strings.Contains(got, "[ko:맺음:ㄴ가]+처럼") {
		t.Fatal("a particle an asking closing does not take\n" + got)
	}
}
