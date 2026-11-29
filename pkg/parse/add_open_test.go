//ff:func feature=parse type=rule control=sequence
//ff:what TestAddOpen — the three verdicts are worked out once: a predicate's stem with no closing stands as low as a new word, a syllable written as it sounds as a word written wrong (above a new word, below 1), and a predicate's tail written apart from its stem, rebutted twice, below a new word; three graphs and four edges are counted
package parse

import "testing"

func TestAddOpen(t *testing.T) {
	ix, err := newIndex(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if ix.openStem != ix.unknown || ix.openStem <= 0 || ix.openStem >= 0.5 {
		t.Fatal("a stem with no closing", ix.openStem, ix.unknown)
	}
	if ix.sounded <= ix.unknown || ix.sounded >= 1 {
		t.Fatal("a syllable written as it sounds", ix.sounded)
	}
	if ix.apartTail <= 0 || ix.apartTail >= ix.unknown {
		t.Fatal("a predicate's tail written apart", ix.apartTail)
	}
	graphs, edges := ix.graphs, ix.edges
	ix.addOpen()
	if ix.graphs != graphs+3 || ix.edges != edges+4 {
		t.Fatal(ix.graphs-graphs, ix.edges-edges)
	}
}
