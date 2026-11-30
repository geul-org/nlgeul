//ff:func feature=parse type=reader control=sequence
//ff:what TestSoundedRestores — 처 is 치 with 어 and 첬 is 치 with 었; no other syllable, and no other piece (a final consonant put under 저), is read so; with a word table restoresAt gives the way after its own, and none without one; end to end 던저 and 던젔다 read with the stem 던지 the table has, behind nothing of the same letters, and the pronoun 저 stays before 지+어
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestSoundedRestores(t *testing.T) {
	if got := soundedRestores('처', rule.LeadVowel); len(got) != 1 || got[0].stem != '치' || got[0].piece != "어" {
		t.Fatal(got)
	}
	if got := soundedRestores('첬', rule.JongSS); len(got) != 1 || got[0].stem != '치' || got[0].piece != "었" {
		t.Fatal(got)
	}
	if soundedRestores('가', rule.LeadVowel) != nil || soundedRestores('갔', rule.JongSS) != nil || soundedRestores('저', rule.JongN) != nil {
		t.Fatal("another syllable, or another piece")
	}
	if got := wordsScan("저", layerCost).restoresAt(1, rule.LeadVowel); len(got) != 3 || got[2].stem != '지' || got[2].piece != "어" {
		t.Fatal("with a word table", got)
	}
	if got := scanOf("저").restoresAt(1, rule.LeadVowel); len(got) != 2 {
		t.Fatal("no word table", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	r.ix.lex["던지"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["지"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["저"] = word{kinds: kindNominal, count: 50, by: [8]int{50}}
	if got := streamText(r, "던저"); !strings.Contains(got, "던지[ko:열쇠:동사]+(어)[ko:맺음:어(합침)]") {
		t.Fatal("던저\n" + got)
	}
	if got := streamText(r, "던젔다"); !strings.Contains(got, "던지[ko:열쇠:동사]+(었)[ko:선어말:ㅆ]+다[ko:맺음:다]") {
		t.Fatal("던젔다\n" + got)
	}
	got := streamText(r, "저")
	if noun, verb := strings.Index(got, "저[ko:열쇠:체언]"), strings.Index(got, "지[ko:열쇠:동사]+(어)[ko:맺음:어(합침)]"); noun < 0 || verb < noun {
		t.Fatal("저 the pronoun before 지+어\n" + got)
	}
}
