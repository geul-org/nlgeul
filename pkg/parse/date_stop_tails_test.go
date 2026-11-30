//ff:func feature=parse type=reader control=sequence
//ff:what TestDateStopTails — where a date written with full stops ends with its last full stop there is one tail of no piece that names its stem: it starts at the place, takes those letters alone and reads them as the date; a place right after the date's last number, one after other letters, and a full stop after numbers that are no date have none
package parse

import "testing"

func TestDateStopTails(t *testing.T) {
	sc := scanOf("곰2005.3.1.부터")
	got := sc.dateStopTails(10)
	if len(got) != 1 || got[0].start != 10 || len(got[0].pieces) != 0 || got[0].only != "2005.3.1." || got[0].label != dateName {
		t.Fatal(got)
	}
	if sc.dateStopTails(9) != nil || sc.dateStopTails(12) != nil || sc.dateStopTails(1) != nil {
		t.Fatal("no date ends there")
	}
	if got := scanOf("13.40.은").dateStopTails(6); got != nil {
		t.Fatal("no date", got)
	}
	if got := scanOf("5-1.28.은").dateStopTails(7); got != nil {
		t.Fatal("a number tied on before it", got)
	}
}
