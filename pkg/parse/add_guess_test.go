//ff:func feature=parse type=rule control=sequence
//ff:what TestAddGuess — the graph of a guessed unit is one graph of three edges under the name 추정:단위, at a unit's place; right after a number it stands with the verdict of a new word, below a unit of the table; it does not stand with no number before it, nor with letters running on after it
package parse

import (
	"math"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAddGuess(t *testing.T) {
	ix := &index{}
	ix.addGuess()
	if ix.graphs != 1 || ix.edges != 3 || ix.guess == nil || ix.guess.name != "추정:단위" || ix.guess.slot != placeUnit || ix.guess.form != "" {
		t.Fatal(ix.graphs, ix.edges, ix.guess)
	}
	v, _ := verdictOf(ix.guess.g, rule.Piece{Form: "zz", HasStem: true, Next: -1, Right: rule.RightDone, Num: true}, "7zz", false)
	if math.Abs(v-(2/(1+forceNew)-1)) > 1e-9 || v >= 1 {
		t.Fatal(v)
	}
	if v, _ = verdictOf(ix.guess.g, rule.Piece{Form: "zz", HasStem: true, Next: -1, Right: rule.RightDone}, "azz", false); v > 0 {
		t.Fatal("no number before it", v)
	}
	if v, _ = verdictOf(ix.guess.g, rule.Piece{Form: "zz", HasStem: true, Next: -1, Right: rule.RightOther, Num: true}, "7zz", false); v > 0 {
		t.Fatal("letters running on", v)
	}
}
