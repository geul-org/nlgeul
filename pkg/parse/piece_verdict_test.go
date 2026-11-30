//ff:func feature=parse type=rule control=sequence
//ff:what TestPieceVerdict — a run of a name bound by hyphens read alone: no run (the asterisk alone) stands at 1, digits as a number, a word of the word table as known, another run of Latin letters as a run no table lists, anything else not at all
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestPieceVerdict(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	if got := ix.pieceVerdict(""); got != 1 {
		t.Fatal(got)
	}
	if got := ix.pieceVerdict("35"); got != ix.number {
		t.Fatal("digits", got)
	}
	if got := ix.pieceVerdict("foo"); got <= 0 || got != ix.known("foo", rule.TailBare, false) {
		t.Fatal("a known word", got)
	}
	if got := ix.pieceVerdict("Zxq"); got != ix.run {
		t.Fatal("a run no table lists", got)
	}
	if got := ix.pieceVerdict("가나"); got != 0 {
		t.Fatal("no run", got)
	}
}
