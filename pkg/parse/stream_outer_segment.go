//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what outerSegment — a segment as it is sent up: its region and the span of each node in the places of the layer above (outer); the nodes are copied so that the segment the region keeps is not touched, and the places are the same when no unit holds a space inside a span of code; the candidates of each node are sent up with their plain names (plainBranches: 한[관형사:한] as 한[ko:열쇠:관형사], once)
package parse

func (s *Stream) outerSegment(seg Segment) Segment {
	if s.places != nil {
		seg.Region = s.outer(seg.Region)
	}
	if seg.Nodes == nil {
		return seg
	}
	nodes := make([]Node, len(seg.Nodes))
	for i, n := range seg.Nodes {
		if s.places != nil {
			n.Span = s.outer(n.Span)
		}
		n.Contest.Branches = plainBranches(n.Contest.Branches)
		nodes[i] = n
	}
	seg.Nodes = nodes
	return seg
}
