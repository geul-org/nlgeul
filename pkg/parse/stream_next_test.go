//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStreamNext — Next gives the first way of each stretch in turn and, with no rule of a sentence that waits (the rules are taken off the stream), reads a unit only when it needs one (after the first Next the second unit is not read, and only that one way of the stretch is made); what is asked in between by Again does not change what Next gives later (two streams of the same sentence, one asked for more, give the same stretches after); a stretch with no candidate at all is given as it is, with no nodes; the trace lines a region holds are given with it (Notes after its Next), and those no region took with the last Next (false); a stretch a window cut off keeps what the rules of a sentence added to it after it is sent
package parse

import (
	"math/big"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestStreamNext(t *testing.T) {
	r := streamReader(t, "words-stream.tsv")
	s := "아버지가 방에 들어가신다"
	st := r.Stream(s)
	st.rules = nil
	first, ok := st.Next()
	if !ok || first.Rank != 1 || first.Ways.Cmp(big.NewInt(2)) != 0 || first.Region != (Span{0, 4}) || segmentLine(first) != "아버지가[0-4]" {
		t.Fatal(first, ok)
	}
	if begun(st) != 1 || len(st.sent) != 1 || len(st.sent[0].out) != 1 || st.sent[0].sent != 1 || len(st.queue) != 0 {
		t.Fatal("read ahead", begun(st), len(st.sent[0].out))
	}
	if _, ok := st.Again(first.Region); !ok {
		t.Fatal("a second way")
	}
	rest := streamFirsts(st)
	bare := r.Stream(s)
	bare.rules = nil
	plain := streamFirsts(bare)
	if len(rest) != 2 || len(plain) != 3 || !sameStrings(waysLines(rest), waysLines(plain[1:])) || rest[0].Lambda != plain[1].Lambda || rest[1].Ways.Cmp(big.NewInt(8)) != 0 {
		t.Fatal(waysLines(rest), waysLines(plain))
	}
	for _, rg := range st.sent[1:] {
		if len(rg.out) != 1 {
			t.Fatal("only the first way is made", len(rg.out))
		}
	}
	if sg, ok := st.Next(); ok || sg.Nodes != nil {
		t.Fatal("end", sg, ok)
	}

	empty := &Stream{queue: []*region{newRegion(Contest{Text: "가나"}, 5, nil)}}
	sg, ok := empty.Next()
	if !ok || sg.Region != (Span{5, 7}) || len(sg.Nodes) != 0 || sg.Rank != 0 || sg.Ways.Cmp(big.NewInt(0)) != 0 {
		t.Fatal(sg, ok)
	}
	if _, ok := empty.Again(Span{5, 7}); ok {
		t.Fatal("no way for it")
	}

	noted := &Stream{queue: []*region{{span: Span{0, 2}, notes: []string{"가"}}}, pending: []string{"끝"}}
	noted.Next()
	if got := noted.Notes(); len(got) != 1 || got[0] != "가" {
		t.Fatal("the region's lines with it", got)
	}
	if _, ok := noted.Next(); ok {
		t.Fatal("end")
	}
	if got := noted.Notes(); len(got) != 1 || got[0] != "끝" || noted.pending != nil {
		t.Fatal("the lines left at the end", got)
	}

	far := streamReader(t, "words-far.tsv")
	cut := far.Stream(windowText(5))
	if sg, ok := cut.Next(); !ok || segmentLine(sg) != "고양이가[0-4]" || len(cut.sent) != 1 || cut.sent[0].nodes != nil || cut.sent[0].redo == nil || cut.sent[0].sent != 1 {
		t.Fatal("a stretch cut off by a window is kept as the letters it covers and how to read it again", cut.sent)
	}
	if cut.cur == nil || cut.cur.run.j >= cut.cur.run.n {
		t.Fatal("the rest of the unit is not read yet")
	}
	lifting := far.Stream(windowText(5))
	lifting.rules = []sentenceRule{sentenceRuleOf("고양이", 1, func(rule.Near) bool { return true }, nil, listed("고양이", rule.ListSelfStem, []string{"고양이"}), nil, "")}
	if _, ok := lifting.Next(); !ok || lifting.sent[0].redo == nil || len(lifting.sent[0].lifts) == 0 || lifting.sent[0].lifts[0].word != "고양이[ko:열쇠:체언]+가[ko:주격:가]" {
		t.Fatal("the lifts of a stretch cut off are kept", lifting.sent[0].lifts)
	}
}
