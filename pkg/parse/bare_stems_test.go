//ff:func feature=parse type=reader control=sequence
//ff:what TestBareStems — a stem that is a predicate's of the word table and ends its unit with nothing after it has a candidate for each of verb and adjective the table gives it, named as the table's kind, with the low verdict of a stem with no closing and the kind that stands behind the words of the table; none for a nominal, with a piece on the stem, before the unit's end, for a stem a piece is fused into, without a word table, or in the first layer; end to end 먹 alone keeps its new word before 먹[ko:열쇠:동사], 물 its noun before 물[ko:열쇠:동사], and 먹 before a comma is read so too
package parse

import (
	"strings"
	"testing"
)

func TestBareStems(t *testing.T) {
	sc := wordsScan("먹", layerCost)
	got := sc.bareStems("먹", tail{start: 1})
	if len(got) != 1 || got[0].name != "열쇠:동사" || got[0].kind != kindBehind || got[0].v != sc.ix.openStem {
		t.Fatal(got)
	}
	if got = wordsScan("작", layerCost).bareStems("작", tail{start: 1}); len(got) != 1 || got[0].name != "열쇠:형용사" {
		t.Fatal("an adjective's stem", got)
	}
	if got = wordsScan("마당", layerCost).bareStems("마당", tail{start: 2}); got != nil {
		t.Fatal("a nominal", got)
	}
	if got = sc.bareStems("먹", tail{start: 1, pieces: []piece{{}}}); got != nil {
		t.Fatal("a piece on the stem", got)
	}
	if got = wordsScan("먹다", layerCost).bareStems("먹", tail{start: 1}); got != nil {
		t.Fatal("before the unit's end", got)
	}
	if got = sc.bareStems("먹", tail{start: 1, base: '먹'}); got != nil {
		t.Fatal("a stem a piece is fused into", got)
	}
	if got = scanOf("먹").bareStems("먹", tail{start: 1}); got != nil {
		t.Fatal("no word table", got)
	}
	if got = wordsScan("먹", layerKnown).bareStems("먹", tail{start: 1}); got != nil {
		t.Fatal("the first layer", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	text := streamText(r, "밥 먹")
	if word, stem := strings.Index(text, "\n먹[ko:추정:체언]\n"), strings.Index(text, "\n먹[ko:열쇠:동사]\n"); word < 0 || stem < word {
		t.Fatal("the new word, then the stem with no closing\n" + text)
	}
	text = streamText(r, "물")
	if noun, stem := strings.Index(text, "\n물[ko:열쇠:체언]\n"), strings.Index(text, "\n물[ko:열쇠:동사]\n"); noun < 0 || stem < noun {
		t.Fatal("the noun, then the stem with no closing\n" + text)
	}
	if text = streamText(r, "밥 먹, 응"); !strings.Contains(text, "\n먹[ko:열쇠:동사]\n") {
		t.Fatal("before a comma\n" + text)
	}
	if text = streamText(r, "먹다"); strings.Contains(text, "\n먹[ko:열쇠:동사]\n") {
		t.Fatal("no stem with no closing inside a unit\n" + text)
	}
}
