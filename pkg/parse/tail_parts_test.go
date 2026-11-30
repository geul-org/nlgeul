//ff:func feature=parse type=helper control=sequence
//ff:what TestTailParts — the parts after the stem, which stands right after the prefixes of a word that has them (개+귀엽+다: 다 alone); all of the parts when the word has no stem; none when it has no part
package parse

import "testing"

func TestTailParts(t *testing.T) {
	if got := tailParts(spacingWord("씨/열쇠:체언", "가/주격:가", "도/보조사:도")); len(got) != 2 || got[0].Text != "가" {
		t.Fatal(got)
	}
	if got := tailParts(spacingWord("-가/주격:가", "-도/보조사:도")); len(got) != 2 {
		t.Fatal("no stem", got)
	}
	pre := Part{Text: "개", Name: Name{Kind: prefixKind, Form: "개"}}
	if got := tailParts(Eojeol{Parts: append([]Part{pre}, spacingWord("귀엽/열쇠:형용사", "다/맺음:다").Parts...)}); len(got) != 1 || got[0].Text != "다" {
		t.Fatal("the parts after the stem of a word with a prefix", got)
	}
	if got := tailParts(Eojeol{}); len(got) != 0 {
		t.Fatal("no part", got)
	}
}
