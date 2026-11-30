//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestChainRegions — regions one after another as one: the span from the first's start to the last's end, the nodes of all in order, the nodes that end one followed by those that begin the next, the ways multiplied, a way of each put end to end a way of the chain, the trace lines of all; nil for none and when one of them has no node
package parse

import (
	"reflect"
	"testing"
)

func TestChainRegions(t *testing.T) {
	if chainRegions(nil) != nil {
		t.Fatal("no region")
	}
	_, parts := twoRegions()
	parts[0].notes, parts[1].notes = []string{"a"}, []string{"b"}
	rg := chainRegions(parts)
	if rg.span != (Span{0, 5}) || len(rg.nodes) != 4 || rg.ways.Int64() != 2 || !reflect.DeepEqual(rg.notes, []string{"a", "b"}) {
		t.Fatal(rg.span, len(rg.nodes), rg.ways, rg.notes)
	}
	tail := len(rg.nodes) - 1
	for i, n := range rg.nodes[:tail] {
		if n.Span.End == 2 && !(len(rg.next[i]) == 1 && rg.next[i][0] == tail) {
			t.Errorf("node %d [%d-%d] is followed by %v", i, n.Span.Start, n.Span.End, rg.next[i])
		}
	}
	if len(rg.next[tail]) != 0 {
		t.Fatal("the last node ends the chain", rg.next[tail])
	}
	if !rg.member([]Span{{0, 2}, {2, 5}}) || !rg.member([]Span{{0, 1}, {1, 2}, {2, 5}}) || rg.member([]Span{{0, 2}}) || rg.member([]Span{{0, 5}}) {
		t.Fatal("a way of each, end to end")
	}
	_, parts = twoRegions()
	if chainRegions([]*region{parts[0], {span: Span{2, 5}}}) != nil {
		t.Fatal("a region with no node breaks the chain")
	}
}
