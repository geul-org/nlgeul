//ff:func feature=parse type=reader control=sequence
//ff:what TestEuDrops — inside a unit, where a fused 어/아 that does not show is not read, the syllable is still read as a stem's last ㅡ dropped before 어/아 (예뻐 before 먹: 예쁘+어), and only so (no tail of the syllable as it stands); nothing where the usual reading stands (before 요, at the unit's end, before an auxiliary verb's stem), where the graph rejects the closing (a unit glossed with Han characters), on a syllable with a final consonant or one that shows the fusion, or without a word table; end to end 따라나왔다 is 따르+아 나오+았+다 once the table has the two stems, and 가나왔다 has no 가+아
package parse

import (
	"strings"
	"testing"
)

func TestEuDrops(t *testing.T) {
	sc := wordsScan("예뻐먹다", layerCost)
	got := sc.euDrops(2, false)
	if len(got) != 1 || got[0].base != '쁘' || got[0].start != 2 || got[0].pieces[0].text != "(어)" || got[0].gate != sc.ix.pred || got[0].close == nil {
		t.Fatal(got)
	}
	if got = sc.euDrops(2, true); got != nil {
		t.Fatal("요 follows", got)
	}
	if got = wordsScan("예뻐", layerCost).euDrops(2, false); got != nil {
		t.Fatal("the unit's end", got)
	}
	if got = wordsScan("예뻐주다", layerCost).euDrops(2, false); got != nil {
		t.Fatal("before an auxiliary verb's stem", got)
	}
	glossed := wordsScan("예뻐먹다", layerCost)
	glossed.glossed = true
	if got = glossed.euDrops(2, false); got != nil {
		t.Fatal("the graph does not take the closing in a unit glossed with Han characters", got)
	}
	if got = wordsScan("먹먹다", layerCost).euDrops(1, false); got != nil {
		t.Fatal("a final consonant", got)
	}
	if got = wordsScan("봐먹다", layerCost).euDrops(1, false); got != nil {
		t.Fatal("a fusion that shows", got)
	}
	if got = scanOf("예뻐먹다").euDrops(2, false); got != nil {
		t.Fatal("no word table", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	r.ix.lex["따르"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["나오"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	text := streamText(r, "따라나왔다")
	if !strings.Contains(text, "\n따르[ko:열쇠:동사]+(아)[ko:맺음:어(합침)] 나오[ko:열쇠:동사]+(았)[ko:선어말:ㅆ]+다[ko:맺음:다]\n") {
		t.Fatal("따라나왔다\n" + text)
	}
	if text = streamText(r, "가나왔다"); strings.Contains(text, "가[ko:열쇠:동사]+(아)[ko:맺음:어(합침)] ") {
		t.Fatal("no 가+아 inside a unit\n" + text)
	}
}
