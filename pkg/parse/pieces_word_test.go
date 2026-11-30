//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestPiecesWord — a word whose stem is a name bound by hyphens read as its pieces is given those pieces, the asterisks as globName, the hyphens as bindName, the runs as read alone, the first piece the stem, and the parts after the stem kept; another word is given back as it is
package parse

import "testing"

func TestPiecesWord(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	w := Eojeol{Parts: []Part{{Text: "*-foo-*Zxq", Stem: true, Name: Name{Kind: boundPiecesKind}}, {Text: "는", Name: nameOf("보조사:는")}}, End: 11}
	got := ix.piecesWord(w)
	want := []Part{
		{Text: "*", Name: nameOf(globName), Stem: true},
		{Text: "-", Name: nameOf(bindName)},
		{Text: "foo", Name: ix.aloneName("foo")},
		{Text: "-", Name: nameOf(bindName)},
		{Text: "*", Name: nameOf(globName)},
		{Text: "Zxq", Name: nameOf(runName)},
		{Text: "는", Name: nameOf("보조사:는")},
	}
	if len(got.Parts) != len(want) || got.End != 11 {
		t.Fatal(got)
	}
	for i := range want {
		if got.Parts[i] != want[i] {
			t.Fatal(i, got.Parts[i], want[i])
		}
	}
	other := Eojeol{Parts: []Part{{Text: "foo", Stem: true, Name: nameOf("열쇠:체언")}}}
	if got := ix.piecesWord(other); len(got.Parts) != 1 || got.Parts[0].Text != "foo" {
		t.Fatal("another word", got)
	}
	if got := ix.piecesWord(Eojeol{}); len(got.Parts) != 0 {
		t.Fatal("no part", got)
	}
}
