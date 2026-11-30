//ff:func feature=parse type=reader control=sequence
//ff:what TestEndStopDate — the end of a unit whose last letter is the full stop of a date written with full stops is told; a place before the end, and a unit that ends in the full stop of numbers that are no date, are not
package parse

import "testing"

func TestEndStopDate(t *testing.T) {
	sc := scanOf("2005.3.1.")
	if !sc.endStop(9) {
		t.Fatal("the full stop of a date at the unit's end")
	}
	if sc.endStop(5) || scanOf("2005.3.1.은").endStop(9) {
		t.Fatal("not the unit's end")
	}
	if scanOf("13.40.").endStop(6) {
		t.Fatal("no date at the end")
	}
}
