//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what openEnds — the places of the nodes that no node follows (the nodes a way ends at), in their order
package parse

func openEnds(next [][]int) []int {
	var out []int
	for i, ids := range next {
		if len(ids) == 0 {
			out = append(out, i)
		}
	}
	return out
}
