//ff:func feature=parse type=reader control=sequence
//ff:what TestPrefixed — the candidates kept grow by the word a prefix written at b makes with the word that ends with the tail (개+예쁘+다, once for the tail as it is); the candidates given come back as they are where the letters at b are not the prefix, where nothing is left between the prefix and the tail for a stem, where the word after the prefix would begin inside an atom, and where the tail names a stem other than the letters after the prefix
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestPrefixed(t *testing.T) {
	kept := []*path{{verdict: 1}}
	given := []*path{{sig: "앞", verdict: 1}}
	da := []piece{{text: "다", names: "맺음:다", verdict: 1, tail: rule.TailPred}}
	p := prefix{form: "개", takes: prefixWord, short: true}
	sc := wordsScan("개예쁘다", layerCost)
	got := sc.prefixed(given, kept, p, tail{start: 3, pieces: da}, 0, 4)
	if len(got) != 2 || got[0] != given[0] || got[1].last.sig != "개[ko:접두:개]+예쁘[ko:열쇠:형용사]+다[ko:맺음:다]" {
		t.Fatal(got)
	}
	if got := sc.prefixed(given, kept, prefix{form: "핵", takes: prefixWord}, tail{start: 3, pieces: da}, 0, 4); len(got) != 1 || got[0] != given[0] {
		t.Fatal("the letters are not the prefix", got)
	}
	if got := sc.prefixed(given, kept, p, tail{start: 1, pieces: da}, 0, 2); len(got) != 1 {
		t.Fatal("nothing is left for a stem", got)
	}
	if got := sc.prefixed(given, kept, p, tail{start: 3, pieces: da, only: "고양이"}, 0, 4); len(got) != 1 {
		t.Fatal("the tail names another stem", got)
	}
	if got := sc.prefixed(given, kept, p, tail{start: 3, pieces: da, only: "예쁘"}, 0, 4); len(got) != 2 {
		t.Fatal("the tail names the stem after the prefix", got)
	}
	atom := wordsScan("개ab다", layerCost)
	atom.inside[1] = true
	if got := atom.prefixed(given, kept, p, tail{start: 3, pieces: da}, 0, 4); len(got) != 1 {
		t.Fatal("the word after the prefix would begin inside an atom", got)
	}
}
