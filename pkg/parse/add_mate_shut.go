//ff:func feature=parse type=rule control=sequence
//ff:what addMateShut — put the graph of a quotation mark that closes a mark of another shape (mateShutGraph) in the index after the sign's other graphs, as a closing candidate marked as such (mate), and count it
package parse

func (ix *index) addMateShut(sign rune, row pairRow) {
	g, edges := mateShutGraph(sign, row)
	ix.pairs[sign] = append(ix.pairs[sign], &entry{name: shutName + ":" + string(sign), form: shutName, mate: true, g: g})
	ix.graphs, ix.edges = ix.graphs+1, ix.edges+edges
}
