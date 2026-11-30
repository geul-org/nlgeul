//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what add — put a region right after the regions a chain holds so far (chainRegions): its nodes after theirs, its links moved to the new places, every node that ended the chain followed by the nodes that begin the region, the ways multiplied, the clashes and trace lines added
package parse

func (rg *region) add(part *region) {
	base, ends := len(rg.nodes), openEnds(rg.next)
	rg.nodes = append(rg.nodes, part.nodes...)
	rg.next = append(rg.next, shiftLinks(part.next, base)...)
	begins := shiftLinks([][]int{regionBegins(part)}, base)[0]
	for _, e := range ends {
		rg.next[e] = begins
	}
	rg.ways.Mul(rg.ways, part.ways)
	rg.clashes += part.clashes
	rg.notes = append(rg.notes, part.notes...)
}
