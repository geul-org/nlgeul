//ff:func feature=parse type=reader control=sequence
//ff:what TestDateStop — a stem that is a date written with full stops, its last full stop with it, is the date with the number's verdict (three numbers and two); a stem that ends before the full stop, one that begins inside the date, a stem with no atom at its head, numbers that are no date before a full stop, and a date joined by hyphens before a full stop are none
package parse

import "testing"

func TestDateStop(t *testing.T) {
	sc := scanOf("2005.3.1.부터")
	if got := sc.dateStop(0, 9); len(got) != 1 || got[0].name != dateName || got[0].v != sc.ix.number {
		t.Fatal(got)
	}
	if got := scanOf("1.28.은").dateStop(0, 5); len(got) != 1 || got[0].name != "수:날짜" {
		t.Fatal("two numbers", got)
	}
	if got := sc.dateStop(0, 8); got != nil {
		t.Fatal("no full stop at its end", got)
	}
	if got := sc.dateStop(5, 9); got != nil {
		t.Fatal("it begins inside the date", got)
	}
	if got := scanOf("곰.").dateStop(0, 2); got != nil {
		t.Fatal("no atom", got)
	}
	if got := scanOf("13.40.은").dateStop(0, 6); got != nil {
		t.Fatal("no date", got)
	}
	if got := scanOf("2005-3-1.은").dateStop(0, 9); got != nil {
		t.Fatal("a date joined by hyphens", got)
	}
	if got := scanOf("5-1.28.은").dateStop(2, 7); got != nil {
		t.Fatal("a number tied on before it", got)
	}
}
