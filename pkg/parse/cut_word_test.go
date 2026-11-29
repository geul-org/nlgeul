//ff:func feature=parse type=helper control=sequence
//ff:what TestCutWord — the digits that end a run cut before them end a word of the word table when the whole run is one (kit7 before 개); not when the run is no word of the table (box12), when another run was cut in the unit, when no number ends at the place, or with no run cut
package parse

import "testing"

func TestCutWord(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words-number-inside.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	of := func(text string) *scan {
		sc := &scan{ix: ix, s: []rune(text)}
		sc.prepare()
		return sc
	}
	if !of("kit7개").cutWord(4) {
		t.Fatal("the run is a word of the table")
	}
	if of("box12개").cutWord(5) {
		t.Fatal("the run is no word of the table")
	}
	sc := of("kit7개-box12개")
	if !sc.cutWord(4) || sc.cutWord(11) {
		t.Fatal("two runs cut in one unit", sc.wide)
	}
	if of("kit7개").cutWord(3) || of("3개").cutWord(1) {
		t.Fatal("no number ends there, or no run was cut")
	}
}
