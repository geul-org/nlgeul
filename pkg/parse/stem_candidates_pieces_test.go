//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStemCandidatesPieces — a name bound by hyphens is read once more as its pieces after its other candidates: an atom of runs a hyphen joins after its name (h-Cat[:열:붙임]), a name with the asterisks of a glob after its new word; a stem that is no such name has no such candidate
package parse

import "testing"

func TestStemCandidatesPieces(t *testing.T) {
	last := func(sc *scan, end int) (string, int) {
		cs := sc.stemCandidates(0, tail{start: end}, true, false)
		if len(cs) == 0 {
			return "", 0
		}
		return cs[len(cs)-1].name, len(cs)
	}
	if name, n := last(wordsScan("foo-bar", layerCost), 7); name != boundPiecesKind || n < 2 {
		t.Fatal("an atom joined by a hyphen", name, n)
	}
	if name, n := last(wordsScan("*-foo-*bar", layerCost), 10); name != boundPiecesKind || n < 2 {
		t.Fatal("a name with the asterisks of a glob", name, n)
	}
	for _, c := range wordsScan("foo", layerCost).stemCandidates(0, tail{start: 3}, true, false) {
		if c.name == boundPiecesKind {
			t.Fatal("no name bound by hyphens", c)
		}
	}
}
