//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamTickPair — with no word table, a pair of backticks is sent as one stretch of two readings, in the places of the layer above (no space counted): with a Hangul syllable between them the words come first (the opening backtick 열기:1, the words, the closing backtick 닫기:1, the particle written onto it) and the span of code is the way Again gives next; with Latin letters alone the span of code comes first and the words next; the stretch has more ways than one either way, and three backticks in a row are read as before (one way)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamTickPair(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in     string
		skip   int
		region Span
		first  string
		second string
	}{
		{"곰 `솜 봄`을 본다", 1, Span{1, 6}, "`[:열기:1] 솜[ko:추정:체언] 봄[ko:추정:체언] `[:닫기:1] +을[ko:목적격:을]", "`솜 봄`[:열:코드]+을[ko:목적격:을]"},
		{"`a b`를 쓴다", 0, Span{0, 5}, "`a b`[:열:코드]+를[ko:목적격:를]", "`[:열기:1] a[:열:영숫자] b[:열:영숫자] `[:닫기:1] +를[ko:목적격:를]"},
		{"(`솜`)", 1, Span{1, 4}, "`[:열기:2] 솜[ko:추정:체언] `[:닫기:2]", "`솜`[:열:코드]"},
	} {
		st := r.Stream(c.in)
		for i := 0; i < c.skip; i++ {
			st.Next()
		}
		seg, ok := st.Next()
		if !ok || seg.Region != c.region || seg.Rank != 1 || seg.Ways.Int64() < 2 || firstLine(seg) != c.first {
			t.Errorf("%q: %v [%d-%d] rank %d ways %v: %s", c.in, ok, seg.Region.Start, seg.Region.End, seg.Rank, seg.Ways, firstLine(seg))
			continue
		}
		again, ok := st.Again(seg.Region)
		if !ok || again.Region != c.region || again.Rank != 2 || firstLine(again) != c.second {
			t.Errorf("%q again: %v rank %d: %s", c.in, ok, again.Rank, firstLine(again))
		}
		if last := seg.Nodes[len(seg.Nodes)-1].Span.End; last != c.region.End || seg.Nodes[0].Span.Start != c.region.Start {
			t.Errorf("%q: the nodes do not cover the stretch: %s", c.in, segmentLine(seg))
		}
	}
	st := r.Stream("```")
	if seg, ok := st.Next(); !ok || seg.Ways.Int64() != 1 || !strings.HasPrefix(firstLine(seg), "``[:열:코드]") {
		t.Fatal("three backticks in a row", firstLine(seg))
	}
}
