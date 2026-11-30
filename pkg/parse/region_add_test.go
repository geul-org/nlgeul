//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestRegionAdd — a region put after the regions a chain holds: its nodes after theirs, its own links moved, the nodes that ended the chain followed by the nodes that begin it, the ways multiplied, the clashes and trace lines added
package parse

import (
	"math/big"
	"reflect"
	"testing"
)

func TestRegionAdd(t *testing.T) {
	_, parts := twoRegions()
	parts[0].clashes, parts[1].clashes, parts[1].notes = 1, 2, []string{"n"}
	rg := &region{ways: big.NewInt(1)}
	rg.add(parts[0])
	if len(rg.nodes) != 3 || rg.ways.Int64() != 2 || rg.clashes != 1 || len(openEnds(rg.next)) != 2 {
		t.Fatal(len(rg.nodes), rg.ways, rg.clashes, rg.next)
	}
	ends := openEnds(rg.next)
	rg.add(parts[1])
	if len(rg.nodes) != 4 || rg.ways.Int64() != 2 || rg.clashes != 3 || !reflect.DeepEqual(rg.notes, []string{"n"}) {
		t.Fatal(len(rg.nodes), rg.ways, rg.clashes, rg.notes)
	}
	for _, e := range ends {
		if !reflect.DeepEqual(rg.next[e], []int{3}) {
			t.Errorf("node %d is followed by %v", e, rg.next[e])
		}
	}
	if !reflect.DeepEqual(openEnds(rg.next), []int{3}) || rg.nodes[3].Span != (Span{2, 5}) {
		t.Fatal(rg.next)
	}
}
