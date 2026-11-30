//ff:func feature=parse type=helper control=sequence
//ff:what TestStemPart — the first part of a word when it is a stem, and the part right after the prefixes at its head when that is one (개+귀엽+다: 귀엽); the empty part for a word with no part, whose first part is a marker, or that is a prefix with nothing after it
package parse

import "testing"

func TestStemPart(t *testing.T) {
	if got := stemPart(spacingWord("씨/열쇠:체언", "가/주격:가")); got.Text != "씨" || !got.Stem {
		t.Fatal(got)
	}
	if got := stemPart(spacingWord("-가/주격:가")); got.Text != "" || got.Stem {
		t.Fatal("a word of a marker alone", got)
	}
	pre := Part{Text: "개", Name: Name{Kind: prefixKind, Form: "개"}}
	if got := stemPart(Eojeol{Parts: append([]Part{pre}, spacingWord("귀엽/열쇠:형용사", "다/맺음:다").Parts...)}); got.Text != "귀엽" || !got.Stem {
		t.Fatal("the stem right after a prefix", got)
	}
	if got := stemPart(Eojeol{Parts: []Part{pre}}); got.Text != "" || got.Stem {
		t.Fatal("a prefix with nothing after it", got)
	}
	if got := stemPart(Eojeol{}); got.Text != "" {
		t.Fatal("no part", got)
	}
}
