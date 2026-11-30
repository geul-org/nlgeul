//ff:func feature=parse type=reader control=sequence
//ff:what TestPiecesPref — a name bound by hyphens read as its pieces costs what its runs cost as words bound by a hyphen; the asterisks of a glob and the hyphens cost nothing, and a stem that is no such name costs nothing
package parse

import "testing"

func TestPiecesPref(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	if got, want := ix.piecesPref("*-foo-*Zxq"), ix.partsPref([]string{"foo", "Zxq"}); got != want || got >= 0 {
		t.Fatal(got, want)
	}
	if got := ix.piecesPref("*-*"); got != 0 {
		t.Fatal("asterisks alone", got)
	}
	if got := ix.piecesPref("foo"); got != 0 {
		t.Fatal("no name bound by hyphens", got)
	}
}
