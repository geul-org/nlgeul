//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestExtendAt — the function is worked through by the net over the sentences of the tests and made-up long units, and each is read to at least one stretch; a word that begins the unit with a prefix of the table of prefixes on a known stem grows with its tail (개예쁘다: 개[ko:접두:개]+예쁘+다), and a tail that names a stem other than the letters grows nothing, with a prefix or without
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestExtendAt(t *testing.T) {
	driveAll(t)

	sc := wordsScan("개예쁘다", layerCost)
	da := tail{start: 3, pieces: []piece{{text: "다", names: "맺음:다", verdict: 1, tail: rule.TailPred}}}
	sigs := map[string]bool{}
	for _, p := range sc.extendAt(nil, [][]*path{{{verdict: 1}}, nil, nil, nil, nil}, da, 0, 4) {
		sigs[p.last.sig] = true
	}
	if !sigs["개[ko:접두:개]+예쁘[ko:열쇠:형용사]+다[ko:맺음:다]"] {
		t.Fatal("개예쁘다: the prefix on the known stem with its tail", sigs)
	}
	only := da
	only.only = "고양이"
	given := []*path{{sig: "앞", verdict: 1}}
	if got := sc.extendAt(given, [][]*path{{{verdict: 1}}, nil, nil, nil, nil}, only, 0, 4); len(got) != 1 || got[0] != given[0] {
		t.Fatal("a tail that names a stem other than the letters grows nothing", got)
	}
}
