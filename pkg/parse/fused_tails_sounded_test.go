//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestFusedSounded — an 어 taken out of a syllable written as it sounds (던저 = 던지+어) is a tail whose piece stands no higher than the graph of such a syllable lets it, while the tails of the same letters read as they stand keep their verdict
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestFusedSounded(t *testing.T) {
	sc := wordsScan("던저", layerCost)
	got := sc.fusedTails(piece{verdict: 1}, &entry{lead: rule.LeadVowel}, 2)
	if len(got) != 3 {
		t.Fatal(got)
	}
	for _, tl := range got {
		want := 1.0
		if tl.base == '지' {
			want = sc.ix.sounded
		}
		if tl.pieces[0].verdict != want {
			t.Fatalf("%c: %v", tl.base, tl.pieces[0].verdict)
		}
	}
}
