//ff:func feature=parse type=helper control=sequence
//ff:what TestRegionFed — the walks kept back are put in, before every other walk and once, when the first way has been made or when the frontier runs empty before that; with none kept back the frontier is only asked whether a walk is left
package parse

import (
	"math"
	"testing"
)

func TestRegionFed(t *testing.T) {
	plain := skewRegion()
	if !plain.fed() || plain.freed || len(plain.front.items) != 2 {
		t.Fatal("no walk is kept back")
	}
	plain.front = frontier{}
	if plain.fed() {
		t.Fatal("an empty frontier")
	}
	code, parts := twoRegions()
	rg := joinRegions(code, chainRegions(parts), true)
	if !rg.fed() || rg.freed || len(rg.front.items) != 2 {
		t.Fatal("not due before the first way", rg.freed, len(rg.front.items))
	}
	rg.out = append(rg.out, Segment{})
	if !rg.fed() || !rg.freed || len(rg.front.items) != 3 || rg.front.items[0].node != 0 || !math.IsInf(rg.front.items[0].f, 1) {
		t.Fatal("due after the first way", rg.freed, len(rg.front.items))
	}
	if rg.fed(); len(rg.front.items) != 3 {
		t.Fatal("only once")
	}
	rg.front, rg.out, rg.freed = frontier{}, nil, false
	if !rg.fed() || !rg.freed || len(rg.front.items) != 1 {
		t.Fatal("due when the frontier runs empty")
	}
}
