//ff:func feature=parse type=helper control=sequence
//ff:what TestUnitStretchRegion — a stretch with cells becomes the region its cells make (a node at each cell); one without becomes the region of the ways its branches cut it in; both at the place of the sentence given; a stretch that holds another reading becomes the region of both (three nodes, two ways), the one node first by lambda, the words first when the stretch leans to them
package parse

import (
	"math/big"
	"testing"
)

func TestUnitStretchRegion(t *testing.T) {
	br := Branch{Words: []Eojeol{{Parts: []Part{{Text: "가나", Stem: true}}, End: 2}}, Verdict: 1, Pref: -1}
	old := unitStretch{contest: Contest{Text: "가나", Branches: []Branch{br}}}.region(Contest{Text: "가나", Branches: []Branch{br}}, 5)
	if old.span != (Span{5, 7}) || len(old.nodes) != 1 || old.ways.Int64() != 1 || old.nodes[0].Span != (Span{5, 7}) {
		t.Fatal(old)
	}
	cs := &cells{from: 0, nodes: []cell{{Span{0, 2}, []Branch{br}}}, ways: big.NewInt(1), member: func([]Span) bool { return true }}
	net := unitStretch{contest: Contest{Text: "가나"}, cells: cs}.region(Contest{Text: "가나"}, 5)
	if net.span != (Span{5, 7}) || len(net.nodes) != 1 || net.nodes[0].Span != (Span{5, 7}) {
		t.Fatal(net)
	}
	word := Branch{Words: []Eojeol{{Parts: []Part{{Text: "가", Stem: true}}, End: 1}}, Verdict: 1, Pref: -3}
	part := func(text string) unitStretch {
		return unitStretch{contest: Contest{Text: text, Branches: []Branch{word}}}
	}
	two := unitStretch{contest: Contest{Text: "가나", Branches: []Branch{br}}, others: []otherStretch{{part("가"), 0, true}, {part("나"), 1, true}}}
	plain := two.region(Contest{Text: "가나", Branches: []Branch{br}}, 5)
	if plain.span != (Span{5, 7}) || len(plain.nodes) != 3 || plain.ways.Int64() != 2 || plain.late != nil {
		t.Fatal("both readings", plain)
	}
	if seg, _ := plain.deal(); len(seg.Nodes) != 1 {
		t.Fatal("by lambda the one node comes first", seg)
	}
	two.leans = true
	if seg, _ := two.region(Contest{Text: "가나", Branches: []Branch{br}}, 5).deal(); len(seg.Nodes) != 2 || seg.Nodes[1].Span != (Span{6, 7}) {
		t.Fatal("leaning to the words they come first", seg)
	}
}
