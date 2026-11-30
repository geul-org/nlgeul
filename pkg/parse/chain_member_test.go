//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestChainMember — a line of spans is a way of cutting regions one after another when its spans, region by region, are a way of each and none is left over: not when a region's part is none of its ways, when a span crosses from one region into the next, when a region gets no span, or when spans are left after the last
package parse

import "testing"

func TestChainMember(t *testing.T) {
	_, parts := twoRegions()
	for _, c := range []struct {
		spans []Span
		want  bool
	}{
		{[]Span{{0, 2}, {2, 5}}, true},
		{[]Span{{0, 1}, {1, 2}, {2, 5}}, true},
		{[]Span{{0, 1}, {2, 5}}, false},
		{[]Span{{0, 5}}, false},
		{[]Span{{0, 2}}, false},
		{[]Span{{0, 2}, {2, 5}, {5, 6}}, false},
		{nil, false},
	} {
		if got := chainMember(parts, c.spans); got != c.want {
			t.Errorf("%v: %v", c.spans, got)
		}
	}
	if !chainMember(nil, nil) || chainMember(nil, []Span{{0, 1}}) {
		t.Fatal("no region has the empty way alone")
	}
}
