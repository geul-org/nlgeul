//ff:func feature=parse type=reader control=sequence
//ff:what TestStreamOuterSegment — a segment is given with its places as they are when the stream has no table of places, and its candidates are sent up with their plain names (한[관형사:한] as 한[ko:열쇠:관형사], the word table's candidate of the same print left out; the segment kept keeps its own); with one its region and the span of each node are mapped on a copy of the nodes (the nodes of the segment kept are not touched), and a segment with no node stays with none
package parse

import "testing"

func TestStreamOuterSegment(t *testing.T) {
	seg := Segment{Region: Span{0, 5}, Rank: 2, Nodes: []Node{{Span: Span{0, 3}}, {Span: Span{3, 5}}}}
	plain := &Stream{}
	if got := plain.outerSegment(seg); got.Region != seg.Region || got.Nodes[1].Span != (Span{3, 5}) {
		t.Fatal(got)
	}
	st := &Stream{places: []int{0, 1, 2, 2, 3, 4}}
	got := st.outerSegment(seg)
	if got.Region != (Span{0, 4}) || got.Rank != 2 || got.Nodes[0].Span != (Span{0, 2}) || got.Nodes[1].Span != (Span{2, 4}) {
		t.Fatal(got)
	}
	if seg.Region != (Span{0, 5}) || seg.Nodes[0].Span != (Span{0, 3}) || seg.Nodes[1].Span != (Span{3, 5}) {
		t.Fatal("the kept segment was changed", seg)
	}
	if none := st.outerSegment(Segment{Region: Span{0, 3}}); none.Region != (Span{0, 2}) || none.Nodes != nil {
		t.Fatal(none)
	}
	one := Branch{Words: []Eojeol{{Parts: []Part{{Text: "한", Name: Name{"관형사", "한"}, Stem: true}}}}, Verdict: 1}
	table := Branch{Words: []Eojeol{{Parts: []Part{{Text: "한", Name: Name{"열쇠", "관형사"}, Stem: true}}}}, Verdict: 1}
	kept := Segment{Region: Span{0, 1}, Nodes: []Node{{Span: Span{0, 1}, Contest: Contest{Branches: []Branch{one, table}}}}}
	if sent := plain.outerSegment(kept); len(sent.Nodes[0].Contest.Branches) != 1 || sent.Nodes[0].Contest.Branches[0].String() != "한[ko:열쇠:관형사]" {
		t.Fatal("the plain names of the candidates sent up", sent)
	}
	if len(kept.Nodes[0].Contest.Branches) != 2 || kept.Nodes[0].Contest.Branches[0].String() != "한[관형사:한]" {
		t.Fatal("the kept segment's candidates were changed", kept)
	}
}
