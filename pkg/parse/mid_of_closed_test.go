//ff:func feature=parse type=helper control=sequence
//ff:what TestMidOfClosed — a word whose first part is named 기호 and whose other parts are the marks that close it stands for the sign that ends where its first part ends; a word with no part, and a word whose first part is a sign's name with a form (기호:쉼표), stand for none
package parse

import "testing"

func TestMidOfClosed(t *testing.T) {
	sc := scanOf("가?…나")
	word := Eojeol{Parts: []Part{{Text: "?", Name: Name{Kind: midName}}, {Text: "…", Name: nameOf(ellipsisName)}}, End: 3}
	if m, ok := sc.midOf(word); !ok || len(m.candidates) != 1 || m.candidates[0].Name != nameOf("기호:물음표") {
		t.Fatal(m, ok)
	}
	if _, ok := sc.midOf(Eojeol{End: 2}); ok {
		t.Fatal("no part")
	}
	if _, ok := sc.midOf(Eojeol{Parts: []Part{{Text: "?", Name: nameOf("기호:물음표")}}, End: 2}); ok {
		t.Fatal("a name with a form is no sign waiting for its candidates")
	}
}
