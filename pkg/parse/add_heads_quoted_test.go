//ff:func feature=parse type=rule control=sequence
//ff:what TestAddHeadsQuoted — a particle read only right after a quotation mark that may close (the 고 of quotation) is kept under no letter: it begins no run of particles after a word; a particle of the same letter with no such mark is kept
package parse

import "testing"

func TestAddHeadsQuoted(t *testing.T) {
	ix := &index{heads: map[rune][]string{}}
	ix.addHeads([]*entry{{name: quoteGoName, form: "고", class: classParticle, quoted: true}})
	if len(ix.heads) != 0 {
		t.Fatal(ix.heads)
	}
	ix.addHeads([]*entry{{name: quoteGoName, form: "고", class: classParticle}})
	if len(ix.heads['고']) != 1 {
		t.Fatal(ix.heads)
	}
}
