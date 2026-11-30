//ff:func feature=parse type=reader control=sequence
//ff:what TestScanApart — a tail with no graph for the word before it may always be read as markers of a word in the unit before; a tail whose graph asks for a nominal of the word table (the gate of a suffix) or a nominal or an adverb of it (the gate of a particle written as it is spoken) only when the letters are written right onto a sign that may close; a tail with another graph (a predicate's stem) never
package parse

import "testing"

func TestScanApart(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	plain, onto := &scan{ix: ix}, &scan{ix: ix, shut: true}
	if !plain.apart(tail{}) || !onto.apart(tail{}) {
		t.Fatal("a tail with no graph")
	}
	if plain.apart(tail{gate: ix.nominal}) || plain.apart(tail{gate: ix.spoken}) || plain.apart(tail{gate: ix.suffixGate}) {
		t.Fatal("a nominal's graph, not written onto a closing sign")
	}
	if !onto.apart(tail{gate: ix.nominal}) || !onto.apart(tail{gate: ix.spoken}) || !onto.apart(tail{gate: ix.suffixGate}) {
		t.Fatal("a nominal's graph, written onto a closing sign")
	}
	if onto.apart(tail{gate: ix.pred}) {
		t.Fatal("a predicate's graph")
	}
}
