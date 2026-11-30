//ff:func feature=parse type=helper control=sequence
//ff:what TestPlainPart — the determiner 한 named by its closed set is a part sent up under the word table's name; another determiner of the set (그), 한 under another name (the numeral, the word table's own), and a part with no name are not
package parse

import "testing"

func TestPlainPart(t *testing.T) {
	if !plainPart(Part{Text: "한", Name: Name{"관형사", "한"}, Stem: true}) {
		t.Fatal("한[관형사:한]")
	}
	if plainPart(Part{Text: "그", Name: Name{"관형사", "그"}}) || plainPart(Part{Text: "한", Name: Name{"수", "한글십진"}}) || plainPart(Part{Text: "한", Name: Name{"열쇠", "관형사"}}) || plainPart(Part{Text: "한"}) {
		t.Fatal("another determiner, another name, no name")
	}
}
