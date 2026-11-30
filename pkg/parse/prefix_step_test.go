//ff:func feature=parse type=reader control=sequence
//ff:what TestPrefixStep — a prefix before a word it takes makes one word: the prefix as the first part, named 접두:<form> and no stem, then the word's own parts; its verdict is the word's (the graph of prefixes gives 1), its preference the word's less what a boundary inside a unit costs (the word is counted from where the prefix begins) and with what one syllable costs as a stem syllable, and it is printed with the prefix (개[ko:접두:개]+귀엽[ko:열쇠:형용사]+다[ko:맺음:다]); the word given is not changed; where the prefix and the stem together are a word of the table it is made with the lesser verdict the graph gives (the rebuttal of forceWhole); nothing is made where the stem is not what the prefix takes
package parse

import (
	"math"
	"testing"
)

func TestPrefixStep(t *testing.T) {
	sc := wordsScan("개귀엽다", layerCost)
	sc.ix.lex["귀엽"] = word{kinds: kindAdj, count: 10}
	da := tail{start: 3, pieces: []piece{{text: "다", names: "맺음:다", verdict: 1}}}
	inner := step{end: 4, kind: kindAdj, verdict: 0.9, pref: -5, word: Eojeol{End: 4, Parts: []Part{{Text: "귀엽", Stem: true, Name: nameOf("열쇠:형용사")}, {Text: "다", Name: nameOf("맺음:다")}}}}
	inner.sig = inner.word.String()
	p := prefix{form: "개", takes: prefixWord, short: true}
	got, ok := sc.prefixStep(p, da, inner, 0, 1)
	want := -5 + costBoundary + math.Log10(1.0/syllables)
	if !ok || len(got.word.Parts) != 3 || got.word.Parts[0] != (Part{Text: "개", Name: Name{prefixKind, "개"}}) || !got.word.Parts[1].Stem || got.verdict != 0.9 || math.Abs(got.pref-want) > 1e-9 || got.kind != kindAdj || got.end != 4 {
		t.Fatal(got, ok, want)
	}
	if got.sig != "개[ko:접두:개]+귀엽[ko:열쇠:형용사]+다[ko:맺음:다]" || got.sig != got.word.String() {
		t.Fatal(got.sig)
	}
	if len(inner.word.Parts) != 2 || inner.sig != "귀엽[ko:열쇠:형용사]+다[ko:맺음:다]" {
		t.Fatal("the word given is changed", inner)
	}
	sc.ix.lex["개귀엽"] = word{kinds: kindAdj, count: 10}
	if low, ok := sc.prefixStep(p, da, inner, 0, 1); !ok || len(low.word.Parts) != 3 || math.Abs(low.verdict-(2/(1+forceWhole)-1)) > 1e-9 || math.Abs(low.pref-want) > 1e-9 {
		t.Fatal("the prefix and the stem together are a word of the table: the prefix stands with the graph's lowered verdict", low, ok)
	}
	delete(sc.ix.lex, "개귀엽")
	if _, ok := sc.prefixStep(prefix{form: "개", takes: prefixNumber}, da, inner, 0, 1); ok {
		t.Fatal("a prefix of numbers before a word")
	}
}
