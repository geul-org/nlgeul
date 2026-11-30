//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStopFacts — the sides of the dots and their number; nothing stands at the unit's edges; MarkNumLetter only where a number ends right before the dot and a Latin letter follows (7.Summary, 10.Introduction), not after a run that is no number (v1.Intro), not where a join holds the dot (1.txt, 3.5), not before Hangul, a digit, a Roman numeral letter or the unit's end
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestStopFacts(t *testing.T) {
	sc := scanOf("했다.그리고")
	if m := sc.stopFacts(2, 3); m.Left != rule.SideHangul || m.Right != rule.SideHangul || m.Run != 1 || m.Facts != 0 {
		t.Fatalf("%+v", m)
	}
	if m := scanOf("...").stopFacts(0, 3); m.Left != 0 || m.Right != 0 || m.Run != 3 {
		t.Fatalf("%+v", m)
	}
	for _, c := range []struct {
		text  string
		at    int
		facts int
	}{
		{"7.Summary", 1, rule.MarkNumLetter},
		{"10.Introduction", 2, rule.MarkNumLetter},
		{"9.é", 1, rule.MarkNumLetter},
		{"v1.Intro", 2, 0},
		{"1.txt", 1, 0},
		{"3.5", 1, 0},
		{"9.서론", 1, 0},
		{"9.Ⅲ", 1, 0},
		{"9.", 1, 0},
	} {
		m := scanOf(c.text).stopFacts(c.at, c.at+1)
		if m.Facts != c.facts || m.Run != 1 {
			t.Errorf("%q: %+v", c.text, m)
		}
	}
	if m := scanOf("7.Summary").stopFacts(1, 2); m.Left != rule.SideAlnum|rule.SideDigit || m.Right != rule.SideAlnum {
		t.Fatalf("the sides stay as they were: %+v", m)
	}
}
