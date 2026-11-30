//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what regionBegins — the places of the nodes that begin a region (their spans start where the region does), in the order of the nodes
package parse

func regionBegins(rg *region) []int {
	var out []int
	for i, n := range rg.nodes {
		if n.Span.Start == rg.span.Start {
			out = append(out, i)
		}
	}
	return out
}
