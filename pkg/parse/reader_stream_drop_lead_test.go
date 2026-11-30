//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamDropLead — end to end with the word table of testdata, a unit that begins with 이 and goes on with a closing the stem is dropped before is read as the nominal 이 with the copula's stem dropped (이니, 이면, 이라는), behind the stem said after the unit before (+이+니); a longer nominal that ends in 이 is not lowered (고양이니 stands with a verdict the rebuttal has not touched), and nothing is read so without a word table
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestReaderStreamDropLead(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	bare, _ := New(Options{})
	for in, tail := range map[string]string{
		"사과 이니":  "니[ko:맺음:니]",
		"사과 이면":  "면[ko:맺음:면]",
		"사과 이라는": "라는[ko:꾸밈:라는]",
	} {
		got := streamText(r, in)
		said, gone := strings.Index(got, "\n+이[ko:서술격:이]+"+tail+"\n"), strings.Index(got, "\n이[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]+"+tail+"\n")
		if said < 0 || gone < said {
			t.Errorf("%s: the nominal 이 with the stem dropped behind the stem said\n%s", in, got)
		}
		if got = streamText(bare, in); strings.Contains(got, "이[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]") {
			t.Errorf("%s without a word table\n%s", in, got)
		}
	}
	sc := wordsScan("고양이니", layerCost)
	ni := tail{start: 3, pieces: []piece{{text: "니", names: "맺음:니"}}, close: &entry{name: "맺음:니"}}
	lead := wordsScan("이니", layerCost)
	head := tail{start: 1, pieces: ni.pieces, close: ni.close}
	long, short := sc.copulaReads(ni, 3, sc.ix.dropped, false), lead.copulaReads(head, 1, lead.ix.dropped, false)
	if len(long) != 1 || len(short) != 1 || long[0].pieces[0].verdict != 1 || short[0].pieces[0].verdict >= 0.5 || short[0].gate != lead.ix.nominal {
		t.Fatal("only the 이 that begins the unit is lowered", long, short)
	}
	if v := sc.judge(sc.ix.dropped, 3, 3, rule.Piece{Form: "이", HasStem: true, Prev: '이', After: "맺음:니", Next: rule.SlotClosing, Right: rule.RightDone, Leads: true}); v >= 0.5 {
		t.Error("the graph is told by Leads alone", v)
	}
}
