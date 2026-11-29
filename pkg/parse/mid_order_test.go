//ff:func feature=parse type=reader control=sequence
//ff:what TestMidOrder — the prefix 제 and a whole run of digits inside a word are a stem named 차례:십진 with a number's verdict (허리제2); not at a word's head (the atom begins at 제 there), with another letter before the digits, with no number after 제, with a stem that ends before the number does, with a run that is no number, or with a number that is no run of digits
package parse

import "testing"

func TestMidOrder(t *testing.T) {
	sc := scanOf("허리제2")
	got := sc.midOrder(2, tail{start: 4})
	if len(got) != 1 || got[0].name != "차례:십진" || got[0].v != sc.ix.number || got[0].kind != 0 {
		t.Fatal(got)
	}
	if got = scanOf("제2").midOrder(0, tail{start: 2}); got != nil {
		t.Fatal("at a word's head", got)
	}
	if got = scanOf("허리가2").midOrder(2, tail{start: 4}); got != nil {
		t.Fatal("no 제", got)
	}
	if got = scanOf("허리제가").midOrder(2, tail{start: 4}); got != nil {
		t.Fatal("no number after 제", got)
	}
	if got = scanOf("허리제25").midOrder(2, tail{start: 4}); got != nil {
		t.Fatal("the stem ends inside the number", got)
	}
	if got = scanOf("허리제ab").midOrder(2, tail{start: 5}); got != nil {
		t.Fatal("a run that is no number", got)
	}
	if got = scanOf("허리제②").midOrder(2, tail{start: 4}); got != nil {
		t.Fatal("a number that is no run of digits", got)
	}
}
