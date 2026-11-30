//ff:func feature=parse type=rule control=sequence
//ff:what TestPrefixGateOf — the graph of prefixes lets a prefix stand before a word told as a nominal, a verb's stem or an adjective's stem; not before a word told as none of them (what the prefix does not take); where the prefix and the word together are a word of the word table it lets the prefix stand lowered (forceWhole)
package parse

import (
	"math"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestPrefixGateOf(t *testing.T) {
	e := prefixGateOf()
	if e.name != prefixGate || e.g == nil {
		t.Fatal(e)
	}
	stands := func(kinds int, whole bool) bool {
		v, _ := verdictOf(e.g, rule.Piece{Form: "개", HasStem: true, Next: -1, Stem: kinds, Whole: whole}, "개귀엽", false)
		return v > 0
	}
	if !stands(kindNominal, false) || !stands(kindVerb, false) || !stands(kindAdj, false) {
		t.Fatal("a nominal, a verb's stem and an adjective's stem pass")
	}
	if stands(0, false) || stands(kindAdverb, false) {
		t.Fatal("a word the prefix does not take")
	}
	if v, _ := verdictOf(e.g, rule.Piece{Form: "개", HasStem: true, Next: -1, Stem: kindNominal, Whole: true}, "개귀엽", false); math.Abs(v-(2/(1+forceWhole)-1)) > 1e-9 {
		t.Fatal("the prefix and the word together are a word of the table: the rebuttal lowers it and keeps it", v)
	}
	if v, why := verdictOf(e.g, rule.Piece{Form: "개", HasStem: true, Next: -1, Whole: true}, "개귀엽", true); v > 0 || len(why) != 1 || why[0] != whyPrefixTakes {
		t.Fatal("the exception is told", v, why)
	}
}
