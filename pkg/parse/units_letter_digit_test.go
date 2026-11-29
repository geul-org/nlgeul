//ff:func feature=parse type=reader control=sequence
//ff:what TestUnitsLetterDigit — with a word table, a unit after a letter that numbers an item or after a Hangul numeral is read with a digit running on after it (가목1, 삼조2: another number begins there), and not with a letter running on (다목적)
package parse

import "testing"

func TestUnitsLetterDigit(t *testing.T) {
	got := wordsScan("가목1", layerCost).units(2, 0, true)
	if len(got) != 1 || got[0].only != "가" || got[0].as != orderLetterName || got[0].pieces[0].names != "단위:목" {
		t.Fatal(got)
	}
	got = wordsScan("삼조2", layerCost).units(2, 0, true)
	if len(got) == 0 || got[len(got)-1].only != "삼" || got[len(got)-1].pieces[0].names != "단위:조" {
		t.Fatal(got)
	}
	if got = wordsScan("다목적", layerCost).units(2, 0, true); len(got) != 0 {
		t.Fatal("a letter runs on", got)
	}
}
