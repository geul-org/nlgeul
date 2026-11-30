//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestPiecesCandidates — a name bound by hyphens has one candidate read as its pieces, named boundPiecesKind, at the least verdict of its runs; a stem that is no such name, and a name whose run does not stand, has none
package parse

import (
	"math"
	"testing"
)

func TestPiecesCandidates(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	got := ix.piecesCandidates("*-foo-35")
	if len(got) != 1 || got[0].name != boundPiecesKind || got[0].kind != 0 || got[0].v != math.Min(ix.pieceVerdict("foo"), ix.number) {
		t.Fatal(got)
	}
	for _, stem := range []string{"foo", "10-20", "foo-가"} {
		if got := ix.piecesCandidates(stem); got != nil {
			t.Fatal(stem, got)
		}
	}
	ix.run = 0
	if got := ix.piecesCandidates("Zxq-Qzx"); got != nil {
		t.Fatal("a run that does not stand", got)
	}
}
