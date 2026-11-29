//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestEmphKeptAny — for 고 after an adverbial particle (anyName) only the chains that end in 에, 에서, 에게 or 한테 are kept, in their order
package parse

import (
	"slices"
	"testing"
)

func TestEmphKeptAny(t *testing.T) {
	ends := []string{"부사격:에", "부사격:로", "부사격:에서", "부사격:서", "부사격:에게", "보조사:도", "부사격:한테"}
	var tails []tail
	for i, name := range ends {
		tails = append(tails, tail{start: i, pieces: []piece{{text: "x", names: name}}})
	}
	var names []string
	for _, l := range emphKept(&entry{name: anyName}, tails) {
		names = append(names, l.pieces[0].names)
	}
	if !slices.Equal(names, anyAfter) {
		t.Fatal(names)
	}
}
