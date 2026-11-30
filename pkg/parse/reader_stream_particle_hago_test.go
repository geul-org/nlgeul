//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamParticleHago — end to end with a small word table: the particle 하고 of company is read after a nominal (나+하고), with an auxiliary particle or 의 after it as after 와 (나+하고+는, 나+하고+의), beside the reading of the same letters as a verb in 하 with the closing 고 (공부하+고), which stays; not with a case particle after it
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamParticleHago(t *testing.T) {
	r, err := New(Options{Words: "testdata/words-apart-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"나하고 가다":   "\n나[ko:열쇠:체언]+하고[ko:부사격:하고]\n",
		"사람하고는 가다": "\n사람[ko:열쇠:체언]+하고[ko:부사격:하고]+는[ko:보조사:는]\n",
		"나하고의 일":   "\n나[ko:열쇠:체언]+하고[ko:부사격:하고]+의[ko:관형격:의]\n",
		"공부하고 가다":  "\n공부하[ko:열쇠:동사]+고[ko:맺음:고]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	if got := streamText(r, "사람하고가 가다"); strings.Contains(got, "+하고[ko:부사격:하고]+가[ko:주격:가]") {
		t.Errorf("a case particle after 하고\n%s", got)
	}
}
