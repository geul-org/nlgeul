//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPartLabelGuess — a stem no table lists is called 새 낱말 when a guess names it too (추정:체언, 추정:용언, 추정:부사), and a table does not know it; a marker guessed a unit is called by its name
package parse

import "testing"

func TestPartLabelGuess(t *testing.T) {
	for _, form := range []string{"체언", "용언", "부사"} {
		p := Part{Text: "뚜루", Stem: true, Name: Name{"추정", form}}
		if p.Label() != "새 낱말" || p.Known() {
			t.Fatal(form, p.Label(), p.Known())
		}
	}
	if p := (Part{Text: "zz", Name: Name{"추정", "단위"}}); p.Label() != "ko:추정:단위" || !p.Known() {
		t.Fatal("a marker guessed a unit", p.Label())
	}
}
