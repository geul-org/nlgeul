//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestUnderStems — with a word table ㄹ and ㄴ under a unit's last syllable are one tail each: (를) or (는) under the particle's own name, lowered, on the stem with its syllable as it was, with the gate of such a particle; nothing with no word table, at a unit's head, under a syllable with another final consonant or none, under what is no Hangul, nor before a Hangul letter
package parse

import "testing"

func TestUnderStems(t *testing.T) {
	for _, c := range []struct {
		in         string
		text, name string
		base       rune
	}{
		{"고양일", "(를)", "목적격:를", '이'},
		{"학굔", "(는)", "보조사:는", '교'},
	} {
		sc := wordsScan(c.in, layerCost)
		j := len(sc.s)
		got := sc.underStems(j)
		if len(got) != 1 || got[0].start != j || got[0].base != c.base || got[0].gate != sc.ix.underGate || len(got[0].pieces) != 1 {
			t.Fatal(c.in, got)
		}
		pc := got[0].pieces[0]
		if pc.text != c.text || pc.names != c.name || pc.verdict <= 0 || pc.verdict >= 1 || pc.tail == 0 {
			t.Fatal(c.in, pc)
		}
	}
	if got := scanOf("고양일").underStems(3); got != nil {
		t.Fatal("no word table", got)
	}
	for _, c := range []struct {
		in string
		j  int
	}{
		{"고양일", 0},
		{"고양이", 3},
		{"고양임", 3},
		{"고양a", 3},
		{"고양일도", 3},
		{"고양일뷁", 3},
	} {
		if got := wordsScan(c.in, layerCost).underStems(c.j); got != nil {
			t.Fatalf("%s at %d: %v", c.in, c.j, got)
		}
	}
}
