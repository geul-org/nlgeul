//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestBigPart — a greater number after a number is one letter of the greater numbers with the name of a number written in Hangul; a number of more letters with that name, a unit written with the same letter and a letter that is no greater number are none
package parse

import "testing"

func TestBigPart(t *testing.T) {
	w := spacingWord("3/수:십진", "억/수:한글십진", "천만/수:한글십진", "조/단위:조", "삼/수:한글십진", "/수:한글십진")
	if !bigPart(w.Parts[1]) {
		t.Fatal("억 after a number is a greater number")
	}
	for _, p := range w.Parts[2:] {
		if bigPart(p) {
			t.Fatalf("%q[%s] is no greater number", p.Text, p.Name)
		}
	}
}
