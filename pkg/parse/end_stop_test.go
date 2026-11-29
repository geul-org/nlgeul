//ff:func feature=parse type=reader control=sequence
//ff:what TestEndStop — the end of a unit whose last letter is the full stop of initials is told; a place before the end, a unit that ends in other letters and an empty unit are not
package parse

import "testing"

func TestEndStop(t *testing.T) {
	sc := scanOf("X.Y.")
	if !sc.endStop(4) {
		t.Fatal("the full stop of initials at the unit's end")
	}
	if sc.endStop(2) {
		t.Fatal("not the unit's end")
	}
	if scanOf("X.Y.는").endStop(5) || scanOf("X.Y").endStop(3) || scanOf("").endStop(0) {
		t.Fatal("no initials at the end")
	}
}
