//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what TestPiecesParts — the words of every branch of every contest whose stem is a name bound by hyphens read as its pieces are given those pieces, other words and the order are kept, and the contests given are not changed
package parse

import "testing"

func TestPiecesParts(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	bound := Eojeol{Parts: []Part{{Text: "foo-35", Stem: true, Name: Name{Kind: boundPiecesKind}}}, End: 6}
	plain := Eojeol{Parts: []Part{{Text: "foo", Stem: true}}, End: 3}
	in := []Contest{{Text: "a", Branches: []Branch{{Words: []Eojeol{plain, bound}}, {Words: []Eojeol{plain}}}}}
	got := ix.piecesParts(in)
	if len(got) != 1 || got[0].Text != "a" || len(got[0].Branches) != 2 {
		t.Fatal(got)
	}
	words := got[0].Branches[0].Words
	if len(words) != 2 || words[0].Parts[0].Text != "foo" || len(words[1].Parts) != 3 || words[1].Parts[1].Text != "-" || words[1].Parts[2].Text != "35" {
		t.Fatal("the pieces in the second word", words)
	}
	if len(got[0].Branches[1].Words) != 1 || got[0].Branches[1].Words[0].Parts[0].Text != "foo" {
		t.Fatal("a branch with no such word", got[0].Branches[1])
	}
	for _, br := range in[0].Branches {
		for _, w := range br.Words {
			if w.Parts[0].Text == "35" || len(w.Parts) > 1 {
				t.Fatal("the contests given are changed", in)
			}
		}
	}
}
