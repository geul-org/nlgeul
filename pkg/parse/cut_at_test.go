//ff:func feature=parse type=helper control=sequence
//ff:what TestCutAt — the letters of a run cut before its digits stand right before the cut (box of box12 before 개); not the digits after it, a place that is no end of the letters, a run that was not cut, or the number of a run cut at a Latin unit (20 of 20ms)
package parse

import "testing"

func TestCutAt(t *testing.T) {
	sc := scanOf("box12개")
	if !sc.cutAt(0, 3) {
		t.Fatal("the letters before the cut")
	}
	if sc.cutAt(3, 5) || sc.cutAt(0, 5) || sc.cutAt(1, 3) {
		t.Fatal("the digits, the whole run, or a place inside the letters")
	}
	if scanOf("box12를").cutAt(0, 5) || scanOf("box12를").cutAt(0, 3) {
		t.Fatal("a run that was not cut")
	}
	if scanOf("20ms").cutAt(0, 2) {
		t.Fatal("the number of a run cut at a Latin unit")
	}
}
