//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestUnderParticles — with a word table, 를 put under an adverbial particle's last syllable as ㄹ is read as that particle and (를) (학교엘 = 에+(를)), the tail starting where the particle does; no tail without a word table, before place 2, under a syllable with no ㄹ, after a particle that is no adverbial one, and where a Hangul letter follows
package parse

import "testing"

func TestUnderParticles(t *testing.T) {
	sc := wordsScan("학교엘", layerCost)
	got := sc.underParticles(3)
	found := false
	for _, x := range got {
		p := x.pieces
		found = found || (x.start == 2 && len(p) == 2 && p[0].text == "에" && p[1].text == "(를)" && p[1].names == "목적격:를" && p[1].verdict > 0)
	}
	if !found {
		t.Fatal("에 and (를)", got)
	}
	if got := scanOf("학교엘").underParticles(3); got != nil {
		t.Fatal("no word table", got)
	}
	if got := sc.underParticles(1); got != nil {
		t.Fatal("place 1", got)
	}
	if got := wordsScan("학교에", layerCost).underParticles(3); got != nil {
		t.Fatal("no ㄹ", got)
	}
	if got := wordsScan("학교일", layerCost).underParticles(3); len(got) != 0 {
		t.Fatal("no adverbial particle under ㄹ", got)
	}
	if got := wordsScan("학교엘가", layerCost).underParticles(3); got != nil {
		t.Fatal("a Hangul letter after it", got)
	}
}
