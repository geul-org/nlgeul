//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestGuessStem — a stem named by a guess (추정:체언, 추정:용언, 추정:부사) or as a name hidden behind consonant letters (숨김:자음); not a stem with no name, a stem a table names, a marker guessed a unit (추정:단위 is no stem), nor a sign written for what is kept back (숨김:원)
package parse

import "testing"

func TestGuessStem(t *testing.T) {
	for _, p := range []Part{
		{Text: "뚜루", Stem: true, Name: Name{"추정", "체언"}},
		{Text: "뚜루하", Stem: true, Name: Name{"추정", "용언"}},
		{Text: "뚜루뚜루", Stem: true, Name: Name{"추정", "부사"}},
		{Text: "ㅂㅂㅂ", Stem: true, Name: Name{"숨김", "자음"}},
	} {
		if !guessStem(p) {
			t.Fatal(p)
		}
	}
	for _, p := range []Part{
		{Text: "뚜루", Stem: true},
		{Text: "물", Stem: true, Name: Name{"열쇠", "체언"}},
		{Text: "zz", Name: Name{"추정", "단위"}},
		{Text: "○○", Stem: true, Name: Name{"숨김", "원"}},
		{Text: "ㅂㅂㅂ", Name: Name{"숨김", "자음"}},
	} {
		if guessStem(p) {
			t.Fatal(p)
		}
	}
}
