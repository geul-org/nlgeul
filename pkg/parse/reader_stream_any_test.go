//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamAny — end to end with the word table of testdata, 고 after an adverbial particle that tells where or to whom is a piece of the same word (마당+에+고, 마당+에서+고, 고양이+에게+고, 고양이+한테+고), not after 로 or 서, nor right on a stem
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamAny(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"마당에고":   "\n마당[ko:열쇠:체언]+에[ko:부사격:에]+고[ko:보조사:고]\n",
		"마당에서고":  "\n마당[ko:열쇠:체언]+에서[ko:부사격:에서]+고[ko:보조사:고]\n",
		"고양이에게고": "\n고양이[ko:열쇠:체언]+에게[ko:부사격:에게]+고[ko:보조사:고]\n",
		"고양이한테고": "\n고양이[ko:열쇠:체언]+한테[ko:부사격:한테]+고[ko:보조사:고]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	for _, in := range []string{"학교로고", "학교서고", "학교고", "학교도고"} {
		if got := streamText(r, in); strings.Contains(got, "[ko:보조사:고]") {
			t.Errorf("%s: 고 after an adverbial particle\n%s", in, got)
		}
	}
}
