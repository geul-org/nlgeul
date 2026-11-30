//ff:func feature=parse type=helper control=sequence
//ff:what TestRegionStart — the words that begin the region go in the frontier, one walk each of f the most it can reach, the better first; words that begin later are not put in; a node kept back (late) is left out, and is due anew
package parse

import "testing"

func TestRegionStart(t *testing.T) {
	rg := skewRegion()
	rg.front = frontier{}
	rg.start()
	if len(rg.front.items) != 2 || rg.front.items[0].node != 1 || rg.front.items[0].f != -2.5 || rg.front.items[1].node != 0 || rg.front.items[1].f != -3.5 || rg.front.items[0].prev != nil {
		t.Fatal(rg.front.items)
	}
	rg.front, rg.late, rg.freed = frontier{}, []int{1}, true
	rg.start()
	if len(rg.front.items) != 1 || rg.front.items[0].node != 0 || rg.freed {
		t.Fatal("a node kept back is left out and due anew", rg.front.items, rg.freed)
	}
}
