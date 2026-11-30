//ff:func feature=parse type=reader control=sequence
//ff:what TestGatedUnder — the gate of a particle put under a stem's last syllable is told whether the letters as they are written are read otherwise by the tables (underWhole): it passes 고양일 (고양이 and 를), and turns down 마신 (a word of the table), 선 (서 is a verb's stem too), 걸 (a fused form of the table of contracts), and a stem that is no nominal
package parse

import "testing"

func TestGatedUnder(t *testing.T) {
	sc := wordsScan("고양일 마신 선 지운 걸", layerCost)
	stem := func(text string) step {
		return step{word: Eojeol{Parts: []Part{{Text: text, Stem: true}}}}
	}
	under := func(start int) tail {
		return tail{start: start, gate: sc.ix.underGate, pieces: []piece{{text: "(를)", names: "목적격:를"}}}
	}
	sc.ix.lex["마시"] = word{kinds: kindNominal, count: 10}
	if !(sc.gated(0, under(3), stem("고양이")) > 0) {
		t.Fatal("고양일 is no word: 를 stands under 고양이")
	}
	if sc.gated(4, under(6), stem("마시")) > 0 {
		t.Fatal("마신 is a word of the table")
	}
	if sc.gated(7, under(8), stem("서")) > 0 {
		t.Fatal("서 is a verb's stem too: 선 is its modifying form")
	}
	if sc.gated(9, under(11), stem("지우")) > 0 {
		t.Fatal("지우 is no nominal")
	}
	sc.ix.lex["거"] = word{kinds: kindNominal, count: 10}
	if sc.gated(12, under(13), stem("거")) > 0 {
		t.Fatal("걸 is a fused form the table of contracts lists")
	}
}
