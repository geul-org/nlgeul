//ff:func feature=parse type=reader control=sequence
//ff:what TestGuessTails — letters guessed to be a unit right after a number are one piece named 추정:단위 with a new word's verdict and a unit's preference, the tail beginning where the letters begin; none where no guessed letters end, where a piece of a unit's place or a later one stands to the right, where no number ends before the letters, and, with no word table, where Hangul runs on after them when nothing is known to follow (a digit running on, or a word table, does not hold it back)
package parse

import (
	"math"
	"testing"
)

func TestGuessTails(t *testing.T) {
	sc := scanOf("1688zz를")
	got := sc.guessTails(6, 0, false)
	if len(got) != 1 || got[0].start != 4 || len(got[0].pieces) != 1 {
		t.Fatal(got)
	}
	pc := got[0].pieces[0]
	if pc.text != "zz" || pc.names != "추정:단위" || math.Abs(pc.verdict-(2/(1+forceNew)-1)) > 1e-9 || pc.pref != sc.ix.afterPrefs[false] {
		t.Fatal(pc)
	}
	if len(sc.guessTails(5, 0, false)) != 0 || len(sc.guessTails(7, 0, false)) != 0 {
		t.Fatal("where no guessed letters end")
	}
	if len(sc.guessTails(6, placeUnit, false)) != 0 || len(sc.guessTails(6, placeOver, false)) != 0 || len(sc.guessTails(6, placeOrder, false)) != 1 {
		t.Fatal("the place of the piece to the right")
	}
	if len(sc.guessTails(6, 0, true)) != 0 {
		t.Fatal("Hangul running on with no word table")
	}
	if len(scanOf("7zz").guessTails(3, 0, true)) != 1 {
		t.Fatal("nothing after the letters")
	}
	sc = scanOf("7zz")
	delete(sc.numEnds, 1)
	if len(sc.guessTails(3, 0, false)) != 0 {
		t.Fatal("no number before the letters")
	}
	ix, err := newIndex(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	lexed := &scan{ix: ix, s: []rune("7zz를")}
	lexed.prepare()
	if len(lexed.guessTails(3, 0, true)) != 1 {
		t.Fatal("with a word table another word may begin after the unit")
	}
}
