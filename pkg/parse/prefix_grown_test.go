//ff:func feature=parse type=reader control=sequence
//ff:what TestPrefixGrown — each candidate kept is grown by the word a prefix makes with the word after it, once for each way that word's stem stands that the prefix takes (개+귀엽+다; 짜증 the nominal after 왕, with no marker); nothing grows where the word after the prefix is a new word, where it does not pass its tail's graph (a nominal before a tail that asks for a predicate), where the prefix does not stand (the two together are a word of the table), or where a dropped ㅡ is put back the stem does not drop
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestPrefixGrown(t *testing.T) {
	kept := []*path{{verdict: 1}, {verdict: 1}}
	da := []piece{{text: "다", names: "맺음:다", verdict: 1, tail: rule.TailPred}}
	p := prefix{form: "개", takes: prefixWord, short: true}
	sc := wordsScan("개예쁘다", layerCost)
	got := sc.prefixGrown(nil, kept, p, tail{start: 3, pieces: da}, 0, 1, 4)
	if len(got) != 2 || got[0].last.sig != "개[ko:접두:개]+예쁘[ko:열쇠:형용사]+다[ko:맺음:다]" || got[0].prev != kept[0] || got[1].prev != kept[1] {
		t.Fatal(got)
	}
	bare := wordsScan("개학교", layerCost)
	if got := bare.prefixGrown(nil, kept[:1], p, tail{start: 3}, 0, 1, 3); len(got) != 1 || got[0].last.sig != "개[ko:접두:개]+학교[ko:열쇠:체언]" {
		t.Fatal("a nominal with no marker", got)
	}
	if got := wordsScan("개뚜루다", layerCost).prefixGrown(nil, kept, p, tail{start: 3, pieces: da}, 0, 1, 4); len(got) != 0 {
		t.Fatal("a new word after the prefix", got)
	}
	noun := wordsScan("개학교래", layerCost)
	if got := noun.prefixGrown(nil, kept, p, tail{start: 3, gate: noun.ix.pred, pieces: []piece{{text: "래", verdict: 1}}}, 0, 1, 4); len(got) != 0 {
		t.Fatal("a nominal before a tail that asks for a predicate", got)
	}
	whole := wordsScan("개학교", layerCost)
	whole.ix.lex["개학교"] = word{kinds: kindNominal, count: 10}
	if got := whole.prefixGrown(nil, kept, p, tail{start: 3}, 0, 1, 3); len(got) != 0 {
		t.Fatal("the prefix and the word together are a word of the table", got)
	}
	eu := wordsScan("개모라", layerCost)
	if got := eu.prefixGrown(nil, kept, p, tail{start: 3, base: '르', pieces: []piece{{text: "(아)", names: "맺음:어(합침)", verdict: 1, tail: rule.TailPred}}}, 0, 1, 3); len(got) != 0 {
		t.Fatal("모르 is 르 irregular: no 모르+아 after the prefix either", got)
	}
}
