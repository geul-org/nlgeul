//ff:func feature=parse type=reader control=sequence
//ff:what TestGated — a tail with no gate always passes with a verdict of 1; a tail with the predicate gate passes the stem of a verb and not a noun's, and with the nominal gate the noun's; a stem of two kinds passes by the kind its candidate is given and, with no kind given, by any of them; the gate of a suffix after a nominal passes a nominal of the table and not a new word, and lets it through with a verdict below 1 where the stem and the piece after it together are a word of the table (the nominal gate passes it with 1) or where they are two words of the table written together (twoWords); a number stem before the suffix 사 passes the gate of a suffix and before 률 does not (suffixedNumber), so does a run of Latin letters and digits (suffixedRun), and a stem of one syllable does not pass before a suffix of longSuffixes (용, 제: shortStem) and a stem of two syllables does, and the suffix 제 right before a number (orderJoint) passes no gate of a suffix
package parse

import "testing"

func TestGated(t *testing.T) {
	sc := wordsScan("가신 학교신 곰신", layerCost)
	stem := func(text string, kind int) step {
		return step{kind: kind, word: Eojeol{Parts: []Part{{Text: text, Stem: true}}}}
	}
	if sc.gated(0, tail{start: 1}, stem("가", 0)) != 1 {
		t.Fatal("no gate")
	}
	if !(sc.gated(0, tail{start: 1, gate: sc.ix.pred}, stem("가", 0)) > 0) || (sc.gated(3, tail{start: 5, gate: sc.ix.pred}, stem("학교", 0)) > 0) || (sc.gated(7, tail{start: 8, gate: sc.ix.pred}, stem("곰", 0)) > 0) {
		t.Fatal("pred")
	}
	if !(sc.gated(3, tail{start: 5, gate: sc.ix.nominal}, stem("학교", 0)) > 0) {
		t.Fatal("nominal")
	}
	if !(sc.gated(0, tail{start: 1, gate: sc.ix.pred}, stem("가", kindVerb)) > 0) || (sc.gated(0, tail{start: 1, gate: sc.ix.pred}, stem("가", kindNominal)) > 0) {
		t.Fatal("a stem of two kinds passes by the kind its candidate is given")
	}
	suffixed := tail{start: 5, gate: sc.ix.suffixGate, pieces: []piece{{text: "신", names: "접미:신"}}}
	if sc.ix.suffixGate == nil || !(sc.gated(3, suffixed, stem("학교", 0)) > 0) || (sc.gated(7, tail{start: 8, gate: sc.ix.suffixGate, pieces: suffixed.pieces}, stem("곰", 0)) > 0) {
		t.Fatal("the gate of a suffix after a nominal passes a nominal of the table and not a new word")
	}
	sc.ix.lex["학교신"] = word{kinds: kindNominal, count: 10}
	if v := sc.gated(3, suffixed, stem("학교", 0)); v <= 0 || v >= 1 || sc.gated(3, tail{start: 5, gate: sc.ix.nominal, pieces: suffixed.pieces}, stem("학교", 0)) != 1 {
		t.Fatal("the stem and the piece after it together are a word of the table: only the gate of a suffix lowers it, and lets it through", v)
	}
	delete(sc.ix.lex, "학교신")
	sc.ix.lex["학교곰"], sc.ix.lex["곰신"] = word{kinds: kindNominal, count: 10}, word{kinds: kindNominal, count: 10}
	two := tail{start: 6, gate: sc.ix.suffixGate, pieces: suffixed.pieces}
	if v := sc.gated(3, two, stem("학교곰", 0)); v <= 0 || v >= 1 || sc.gated(3, tail{start: 6, gate: sc.ix.nominal, pieces: suffixed.pieces}, stem("학교곰", 0)) != 1 || sc.gated(3, tail{start: 6, gate: sc.ix.suffixGate}, stem("학교곰", 0)) != 1 {
		t.Fatal("the stem and the suffix are two words of the table written together: only the gate of a suffix lowers it, and only with a piece", v)
	}
	sc = wordsScan("3사 3률", layerCost)
	number := step{word: Eojeol{Parts: []Part{{Text: "3", Stem: true, Name: Name{Kind: "수"}}}}}
	sa := tail{start: 1, gate: sc.ix.suffixGate, pieces: []piece{{text: "사", names: "접미:사"}}}
	ryul := tail{start: 4, gate: sc.ix.suffixGate, pieces: []piece{{text: "률", names: "접미:률"}}}
	if !(sc.gated(0, sa, number) > 0) || (sc.gated(3, ryul, number) > 0) {
		t.Fatal("a number stem passes the gate of a suffix before 사 and not before 률")
	}
	run := step{word: Eojeol{Parts: []Part{{Text: "OTS", Stem: true, Name: Name{Kind: "열", Form: "영숫자"}}}}}
	if !(sc.gated(0, sa, run) > 0) || !(sc.gated(3, ryul, run) > 0) {
		t.Fatal("a run of Latin letters and digits passes the gate of every suffix")
	}
	sc = wordsScan("학교용 법용", layerCost)
	sc.ix.lex["법"] = word{kinds: kindNominal, count: 10}
	yong := func(start int) tail {
		return tail{start: start, gate: sc.ix.suffixGate, pieces: []piece{{text: "용", names: "접미:용"}}}
	}
	if !(sc.gated(0, yong(2), stem("학교", 0)) > 0) || (sc.gated(4, yong(5), stem("법", 0)) > 0) {
		t.Fatal("a stem of one syllable does not pass before 용 and a stem of two syllables does")
	}
	sc = wordsScan("학교제1 학교제가", layerCost)
	je := func(start int) tail {
		return tail{start: start, gate: sc.ix.suffixGate, pieces: []piece{{text: "제", names: "접미:제"}}}
	}
	if (sc.gated(0, je(2), stem("학교", 0)) > 0) || !(sc.gated(5, je(7), stem("학교", 0)) > 0) {
		t.Fatal("제 right before a number is the prefix of that number and passes no gate of a suffix")
	}
}
