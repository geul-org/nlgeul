//ff:func feature=parse type=reader control=sequence
//ff:what TestPrefixedAt — with a word table the candidates kept at the head of a unit grow by the word a prefix of the table of prefixes makes there (개+예쁘+다), once, by the one prefix whose letters stand there; the candidates given come back as they are with no word table, at a place that is not the head of the unit (학교개예쁘다: 개 after another word), and where no candidate is kept
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestPrefixedAt(t *testing.T) {
	kept := []*path{{verdict: 1}}
	given := []*path{{sig: "앞", verdict: 1}}
	da := []piece{{text: "다", names: "맺음:다", verdict: 1, tail: rule.TailPred}}
	sc := wordsScan("개예쁘다", layerCost)
	got := sc.prefixedAt(given, kept, tail{start: 3, pieces: da}, 0, 4)
	if len(got) != 2 || got[0] != given[0] || got[1].last.sig != "개[ko:접두:개]+예쁘[ko:열쇠:형용사]+다[ko:맺음:다]" {
		t.Fatal(got)
	}
	if got := sc.prefixedAt(given, nil, tail{start: 3, pieces: da}, 0, 4); len(got) != 1 {
		t.Fatal("no candidate is kept", got)
	}
	mid := wordsScan("학교개예쁘다", layerCost)
	if got := mid.prefixedAt(given, kept, tail{start: 5, pieces: da}, 2, 6); len(got) != 1 {
		t.Fatal("not the head of the unit", got)
	}
	if got := scanOf("개예쁘다").prefixedAt(given, kept, tail{start: 3, pieces: da}, 0, 4); len(got) != 1 {
		t.Fatal("no word table", got)
	}
}
