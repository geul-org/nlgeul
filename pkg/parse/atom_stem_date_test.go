//ff:func feature=parse type=reader control=sequence
//ff:what TestAtomStemDate — numbers joined into a date by full stops with one more full stop right after them are not read as the date without that full stop (the date holds it: dateStop), and their other names stay in order; with no full stop after them, with dots in a row after them, or joined by hyphens, the date is among the atom's names as before
package parse

import "testing"

func TestAtomStemDate(t *testing.T) {
	if name, v := atomIn(scanOf("2005.3.1.부터"), 0, 8); name != "열:버전" || v != 1 {
		t.Fatal(name, v)
	}
	if name, _ := atomIn(scanOf("1.28.은"), 0, 4); name != "수:십진,열:버전,수:시각" {
		t.Fatal("two numbers", name)
	}
	if name, _ := atomIn(scanOf("2005.3.1"), 0, 8); name != "수:날짜,열:버전" {
		t.Fatal("no full stop after it", name)
	}
	if name, _ := atomIn(scanOf("2005.3.1부터"), 0, 8); name != "수:날짜,열:버전" {
		t.Fatal("letters right after it", name)
	}
	if name, _ := atomIn(scanOf("2005.3.1..은"), 0, 8); name != "수:날짜,열:버전" {
		t.Fatal("dots in a row after it", name)
	}
	if name, _ := atomIn(scanOf("2005-3-1.은"), 0, 8); name != "수:날짜" {
		t.Fatal("joined by hyphens", name)
	}
}
