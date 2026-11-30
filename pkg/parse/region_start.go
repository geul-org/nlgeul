//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what start — put the words that begin the region in the frontier, one walk each, in the order of the nodes; the nodes kept back (late) are left out, and are due anew (freed is cleared)
package parse

import "slices"

func (rg *region) start() {
	rg.freed = false
	for i, n := range rg.nodes {
		if n.Span.Start == rg.span.Start && !slices.Contains(rg.late, i) {
			rg.front.push(&walk{node: i, f: rg.rest[i]})
		}
	}
}
