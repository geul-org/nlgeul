//ff:func feature=parse type=rule control=sequence
//ff:what TestAddHeads — a particle is kept under its first letter; an entry of another class is not, nor 고 read only after an adverbial particle
package parse

import "testing"

func TestAddHeads(t *testing.T) {
	ix := &index{heads: map[rune][]string{}}
	ix.addHeads([]*entry{{form: "에서", class: classParticle}, {form: "다", class: classClosing}, {name: anyName, form: "고", class: classParticle}})
	if len(ix.heads) != 1 || ix.heads['에'][0] != "에서" {
		t.Fatal(ix.heads)
	}
}
