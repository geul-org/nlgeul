//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestGuessCut — a run of digits and then Latin letters no table lists is cut where the letters begin, after a comma or a point inside the number too; no cut for a run with no digits before the letters, no letters, more letters than guessLimit, a letter that is no Latin letter (an underscore, a digit after the letters), letters that are a unit of the table or a word of the word table, a run that is a word of the word table as a whole, a hexadecimal number, a run a sign ties to the run after it, or a run that the runs before it hold back
package parse

import "testing"

func TestGuessCut(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	ix.lex["9qq"] = word{}
	for _, c := range []struct {
		text string
		k    int
		cut  int
		ok   bool
	}{
		{"1688zz", 0, 4, true},
		{"1,688zz", 1, 5, true},
		{"3.5zz", 1, 3, true},
		{"7zz 3", 0, 1, true},
		{"7zzzz", 0, 1, true},
		{"zz", 0, 0, false},
		{"1688", 0, 0, false},
		{"7zzzzz", 0, 0, false},
		{"7z_z", 0, 0, false},
		{"7zz2", 0, 0, false},
		{"7km", 0, 0, false},
		{"7foo", 0, 0, false},
		{"9qq", 0, 0, false},
		{"0xFF", 0, 0, false},
		{"7zz-3", 0, 0, false},
		{"7zz.txt", 0, 0, false},
		{"3~5zz", 1, 0, false},
	} {
		sc := &scan{ix: ix, s: []rune(c.text)}
		cut, ok := sc.guessCut(runsOf(sc.s), c.k)
		if cut != c.cut || ok != c.ok {
			t.Errorf("%s: %d %v, want %d %v", c.text, cut, ok, c.cut, c.ok)
		}
	}
}
