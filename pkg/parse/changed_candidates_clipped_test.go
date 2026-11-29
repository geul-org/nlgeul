//ff:func feature=parse type=reader control=sequence
//ff:what TestChangedCandidatesClipped — a tail read for a stem by a change the standard does not take is marked so (노 before the modifying ㄴ is 놓: clipped), and one read by a change of the standard is not (노 is 놀 too, its ㄹ dropped); before a tail that begins with something else 놓 is not read
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestChangedCandidatesClipped(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words-spoken-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	sc := &scan{ix: ix, s: []rune("논")}
	sc.prepare()
	adn := []piece{{text: "(ㄴ)", names: "꾸밈:ㄴ", tail: rule.TailPred}}
	got := sc.changedCandidates(nil, "노", tail{start: 1, pieces: adn, head: headN | headEuOpen | headAdn})
	if len(got) != 2 || got[0].shown != "놀" || got[0].clipped || got[1].shown != "놓" || !got[1].clipped || got[1].irr != 0 {
		t.Fatal(got)
	}
	if got = sc.changedCandidates(nil, "노", tail{start: 1, pieces: []piece{{text: "니", names: "맺음:니", tail: rule.TailPred}}, head: headN | headEuOpen}); len(got) != 1 || got[0].shown != "놀" {
		t.Fatal("놓 is read before the modifying ㄴ only", got)
	}
}
