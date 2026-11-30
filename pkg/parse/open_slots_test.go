//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestOpenSlots — the runs of slots that end a unit are tails with no closing, each after a predicate's stem of the word table and with a verdict no higher than that of a stem with no closing: a whole slot (되었) and a fused one (갔, which keeps the graph it asks the word before it with); none before the unit's end, without a word table, or in a unit read as markers written apart; end to end 되었 alone is 되+었 and 가겠 is 가+겠, and a noun takes no slot so (마당었 has no such reading)
package parse

import (
	"strings"
	"testing"
)

func TestOpenSlots(t *testing.T) {
	sc := wordsScan("되었", layerCost)
	got := sc.openSlots(2)
	if len(got) == 0 {
		t.Fatal(got)
	}
	for _, tl := range got {
		if tl.gate != sc.ix.pred || tl.pieces[0].verdict > sc.ix.openStem || tl.pieces[0].verdict <= 0 || tl.close != nil {
			t.Fatal(tl)
		}
	}
	fused := wordsScan("갔", layerCost)
	if got = fused.openSlots(1); len(got) == 0 || got[0].base == 0 || got[0].gate != fused.ix.pred || got[0].pieces[0].names != "선어말:ㅆ" || got[0].pieces[0].verdict > fused.ix.openStem {
		t.Fatal("a fused slot", got)
	}
	if got = wordsScan("되었다", layerCost).openSlots(2); got != nil {
		t.Fatal("before the unit's end", got)
	}
	if got = scanOf("되었").openSlots(2); got != nil {
		t.Fatal("no word table", got)
	}
	apart := wordsScan("되었", layerCost)
	apart.attach = true
	if got = apart.openSlots(2); got != nil {
		t.Fatal("a unit read as markers written apart", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	if text := streamText(r, "그리 되었 으니"); !strings.Contains(text, "\n되[ko:열쇠:동사]+었[ko:선어말:었]\n") {
		t.Fatal("되었\n" + text)
	}
	if text := streamText(r, "가겠"); !strings.Contains(text, "\n가[ko:열쇠:동사]+겠[ko:선어말:겠]\n") {
		t.Fatal("가겠\n" + text)
	}
	if text := streamText(r, "마당었"); strings.Contains(text, "+었[ko:선어말:었]\n") {
		t.Fatal("a noun takes no slot\n" + text)
	}
	if text := streamText(r, "되었다"); !strings.Contains(text, "되[ko:열쇠:동사]+었[ko:선어말:었]+다[ko:맺음:다]") || strings.Contains(text, "\n되[ko:열쇠:동사]+었[ko:선어말:었]\n") {
		t.Fatal("inside a unit the slot goes on to its closing\n" + text)
	}
}
