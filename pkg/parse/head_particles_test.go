//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestHeadParticles — with a word table, the letters from a unit's head read as particles written apart are a word of markers alone attached to the unit before, grown from the unit's root, and the rest of the unit is read after it (부터해 → +부터 and 해); none at the unit's end, in the scan that reads the whole unit as markers, where the unit begins with a sign of a pair, where only some places may begin a word, and for letters that are no particle
package parse

import (
	"strings"
	"testing"
)

func TestHeadParticles(t *testing.T) {
	sc := wordsScan("부터해", layerCost)
	best := [][]*path{{{verdict: 1}}, nil, nil, nil}
	got := sc.headParticles(nil, best, 2)
	found := false
	for _, p := range got {
		found = found || (p.last.word.Attach && p.last.end == 2 && p.last.sig == "+부터[ko:보조사:부터]")
	}
	if !found {
		t.Fatal("+부터 from the head", got)
	}
	if got := sc.headParticles(nil, best, 3); len(got) != 0 {
		t.Fatal("at the unit's end", got)
	}
	at := wordsScan("부터해", layerCost)
	at.attach = true
	if got := at.headParticles(nil, best, 2); len(got) != 0 {
		t.Fatal("the scan of markers alone", got)
	}
	headed := wordsScan("부터해", layerCost)
	headed.head = 1
	if got := headed.headParticles(nil, best, 2); len(got) != 0 {
		t.Fatal("a sign of a pair at the head", got)
	}
	planted := wordsScan("부터해", layerCost)
	planted.starts = map[int]bool{0: true}
	if got := planted.headParticles(nil, best, 2); len(got) != 0 {
		t.Fatal("only some places begin a word", got)
	}
	if got := wordsScan("학교해", layerCost).headParticles(nil, best, 2); len(got) != 0 {
		t.Fatal("no particle at the head", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	if got := streamText(r, "학교 부터해"); !strings.Contains(got, "\n+부터[ko:보조사:부터] ") {
		t.Fatal("the particle and the word after it\n" + got)
	}
}
