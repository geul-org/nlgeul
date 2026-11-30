//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestMajiTails — 지 right after 마 with 아니하, 않 or 못하 written right after it is a tail of the closing 지 on the stem 말 (its ㄹ dropped), asking for a predicate's stem; nothing before another word, on other letters, at the unit's head, without a word table, or where the closing's graph does not let it stand; end to end 마지아니하였다 has 말+지 before 아니하+였+다 once the table has the two stems, and 마지막 has no 말+지
package parse

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestMajiTails(t *testing.T) {
	for _, in := range []string{"마지아니하다", "마지않다", "마지못하다"} {
		sc := wordsScan(in, layerCost)
		got := sc.majiTails(2)
		if len(got) != 1 || got[0].start != 1 || got[0].base != '말' || got[0].pieces[0].names != jiName || got[0].pieces[0].text != "지" || got[0].gate != sc.ix.pred || got[0].close != sc.ix.ji {
			t.Fatal(in, got)
		}
	}
	if got := wordsScan("마지막", layerCost).majiTails(2); got != nil {
		t.Fatal("before another word", got)
	}
	if got := wordsScan("가지않다", layerCost).majiTails(2); got != nil {
		t.Fatal("other letters", got)
	}
	if got := wordsScan("마가않다", layerCost).majiTails(2); got != nil {
		t.Fatal("other letters", got)
	}
	if got := wordsScan("지않다", layerCost).majiTails(1); got != nil {
		t.Fatal("the unit's head", got)
	}
	if got := scanOf("마지않다").majiTails(2); got != nil {
		t.Fatal("no word table", got)
	}
	barred := wordsScan("마지않다", layerCost)
	barred.ix.ji = &entry{name: jiName, form: "지", g: toulmin.NewGraph("없음")}
	if got := barred.majiTails(2); got != nil {
		t.Fatal("the closing does not stand", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	r.ix.lex["말"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["아니하"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	text := streamText(r, "마지아니하였다")
	if !strings.Contains(text, "\n말[ko:열쇠:동사]+지[ko:맺음:지] 아니하[ko:열쇠:동사]+였[ko:선어말:였]+다[ko:맺음:다]\n") {
		t.Fatal("마지아니하였다\n" + text)
	}
	if text = streamText(r, "마지막"); strings.Contains(text, "말[ko:열쇠:동사]+지[ko:맺음:지]") {
		t.Fatal("마지막\n" + text)
	}
}
