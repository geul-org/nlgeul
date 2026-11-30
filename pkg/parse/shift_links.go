//ff:func feature=parse type=helper control=iteration dimension=2
//ff:what shiftLinks — the links of some nodes (for each the places of the nodes that follow it) with every place moved by a number: the links of a region whose nodes are put after others
package parse

func shiftLinks(next [][]int, by int) [][]int {
	out := make([][]int, len(next))
	for i, ids := range next {
		for _, id := range ids {
			out[i] = append(out[i], id+by)
		}
	}
	return out
}
