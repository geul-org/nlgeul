//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestKnownCandidatesClipped — a known predicate's stem told that it is read from a shortened form the standard does not take (clipped) keeps its candidates, each verdict lowered by its kind's rebuttal: 놓 of the small table stands below its verdict without the fact and above 0, under the same names
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestKnownCandidatesClipped(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words-spoken-forms.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	free := ix.knownCandidates("놓", rule.TailPred, false, false, false, false, false, false)
	clipped := ix.knownCandidates("놓", rule.TailPred, false, false, false, false, false, true)
	if len(free) == 0 || len(clipped) != len(free) {
		t.Fatal(free, clipped)
	}
	for i := range free {
		if clipped[i].name != free[i].name || clipped[i].v <= 0 || clipped[i].v >= free[i].v {
			t.Fatal(free[i], clipped[i])
		}
	}
}
