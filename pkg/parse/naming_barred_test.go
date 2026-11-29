//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestNamingBarred — a copula tail is not read once more after a naming closing at the unit's first letter, nor at its second when the word table has a nominal of the first syllable (물); it is at the second letter when the table has no such nominal (됨, 줆) and at any later place
package parse

import "testing"

func TestNamingBarred(t *testing.T) {
	water := wordsScan("물이다", layerCost)
	if !water.namingBarred(0) || !water.namingBarred(1) {
		t.Fatal("the unit's first letter, and a first syllable the table has as a nominal")
	}
	if water.namingBarred(2) {
		t.Fatal("a later place")
	}
	for _, text := range []string{"됨이다", "줆이다"} {
		if sc := wordsScan(text, layerCost); sc.namingBarred(1) || !sc.namingBarred(0) {
			t.Error(text)
		}
	}
}
