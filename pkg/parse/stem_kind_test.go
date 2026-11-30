//ff:func feature=parse type=helper control=sequence
//ff:what TestStemKind — the name of a stem as the rules of a sentence are told it: the name a table gives, "" for a stem named by a guess and for one with no name
package parse

import "testing"

func TestStemKind(t *testing.T) {
	if got := stemKind(Part{Text: "물", Stem: true, Name: Name{"열쇠", "체언"}}); got != "열쇠:체언" {
		t.Fatal("a stem of a table", got)
	}
	if got := stemKind(Part{Text: "뚜루", Stem: true, Name: Name{"추정", "체언"}}); got != "" {
		t.Fatal("a stem named by a guess", got)
	}
	if got := stemKind(Part{Text: "뚜루", Stem: true}); got != "" {
		t.Fatal("a stem with no name", got)
	}
}
