//ff:func feature=parse type=reader control=sequence
//ff:what TestHangulNominalEnd — Hangul syllables end in a nominal of the word table of two syllables or more when some ending of them of that length is one (가나학교, 학교); an ending of one syllable that is a nominal (가나물) and letters that end in no nominal do not count
package parse

import "testing"

func TestHangulNominalEnd(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	if !ix.hangulNominalEnd("가나학교") || !ix.hangulNominalEnd("학교") {
		t.Fatal("ends in 학교")
	}
	if ix.hangulNominalEnd("가나물") || ix.hangulNominalEnd("가나다") || ix.hangulNominalEnd("물") {
		t.Fatal("no nominal of two syllables at the end")
	}
}
