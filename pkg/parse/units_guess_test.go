//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestUnitsGuess — letters guessed to be a unit are read among the pieces after a number, and the pieces read after a number and its unit are read after them too (째, 여, a suffix); a unit of the table is not guessed
package parse

import "testing"

func TestUnitsGuess(t *testing.T) {
	got := scanOf("7zz").units(3, 0, true)
	if len(got) != 1 || got[0].start != 1 || got[0].pieces[0].names != guessUnitName {
		t.Fatal(got)
	}
	for _, text := range []string{"7zz째", "7zz여", "7zz당"} {
		got = scanOf(text).units(4, 0, true)
		if len(got) != 1 || got[0].start != 1 || len(got[0].pieces) != 2 || got[0].pieces[0].names != guessUnitName {
			t.Fatal(text, got)
		}
	}
	got = scanOf("7km").units(3, 0, true)
	if len(got) != 1 || got[0].pieces[0].names != "단위:킬로미터" {
		t.Fatal(got)
	}
}
