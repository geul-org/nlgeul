//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what firstLine — the first candidate of each node of a segment as printed (Branch.String), joined with " "
package parse

import "strings"

func firstLine(seg Segment) string {
	var firsts []string
	for _, n := range seg.Nodes {
		firsts = append(firsts, n.Contest.Branches[0].String())
	}
	return strings.Join(firsts, " ")
}
