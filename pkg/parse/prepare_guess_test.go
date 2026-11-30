//ff:func feature=parse type=reader control=sequence
//ff:what TestPrepareGuess — a run of digits and letters no table lists is two atoms, the number (its end noted) and the letters, with the run as a whole kept as a wide run and the letters' end kept with their beginning; a comma inside the number joins its digits into the one number before the letters; a run of digits and a unit of the table is cut as before and is no guess
package parse

import (
	"reflect"
	"testing"
)

func TestPrepareGuess(t *testing.T) {
	sc := scanOf("1688zz를")
	if len(sc.atoms) != 2 || sc.atoms[0].end != 4 || !sc.atoms[0].num || sc.atoms[4].end != 6 || sc.atoms[4].num || !sc.numEnds[4] {
		t.Fatal(sc.atoms, sc.numEnds)
	}
	if !reflect.DeepEqual(sc.guess, map[int]int{6: 4}) || sc.wide[0] != 6 {
		t.Fatal(sc.guess, sc.wide)
	}
	sc = scanOf("1,688zz")
	if len(sc.atoms) != 2 || sc.atoms[0].end != 5 || !sc.atoms[0].num || !sc.numEnds[5] || sc.guess[7] != 5 {
		t.Fatal(sc.atoms, sc.guess)
	}
	sc = scanOf("64GB")
	if len(sc.guess) != 0 || sc.wide[0] != 4 || sc.atoms[0].end != 2 {
		t.Fatal(sc.atoms, sc.guess, sc.wide)
	}
}
