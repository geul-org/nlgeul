//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what chainRegions — regions that stand one after another as one region: their nodes in order, each node that ends a region followed by the nodes that begin the next, a way of cutting it a way of each put end to end (chainMember), as many ways as the regions' multiplied, the trace lines of all; nil when there is none or one of them has no node (a stretch with no candidate: nothing reaches across it). Its best lambdas and frontier are not made: it is a part of the region joinRegions makes
package parse

import "math/big"

func chainRegions(parts []*region) *region {
	if len(parts) == 0 {
		return nil
	}
	out := &region{span: Span{Start: parts[0].span.Start, End: parts[len(parts)-1].span.End}, ways: big.NewInt(1)}
	for _, p := range parts {
		if len(p.nodes) == 0 {
			return nil
		}
		out.add(p)
	}
	out.member = func(spans []Span) bool { return chainMember(parts, spans) }
	return out
}
