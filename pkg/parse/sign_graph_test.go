//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestSignGraph — each candidate of a sign at a unit's edge is judged by where the sign stands and how many stand in a row: 쉼표 one; 쌍점 one at a word's end or alone, or between letters that are not both Latin letters or digits with no other sign next to it and not at a unit's head (EPI:입자, 줄:1; not a:b, C:\); 쌍반점 only at a word's end or alone; 물결표 at a word's end or alone, any number, or between two Hangul syllables, or between letters right before a digit (원~100, 21.~2006; not at a unit's head: ~3); 빗금 between two Hangul syllables or at a unit's edge (after the letters, right before them, alone), not between other letters; 줄임표 and 줄표 any number anywhere; 샵 and 골뱅이 one with letters right after or alone; 태그 and 명칭 one with letters right after; 제목 at an input line's start with a space after; 가운뎃점 one (a sign next to it does not matter); 더하기 and 연결 one with no other sign right next to it; 기호 (the backslash) one with no other sign right next to it and no Latin letter or digit right after it; the numbers of edges returned
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestSignGraph(t *testing.T) {
	cases := []struct {
		name  string
		edges int
		m     rule.Mark
		stand bool
	}{
		{"기호:쉼표", 1, rule.Mark{Run: 1}, true},
		{"기호:쉼표", 1, rule.Mark{Run: 2}, false},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Facts: rule.MarkEnds}, true},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Facts: rule.MarkAlone}, true},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Left: rule.SideAlnum, Right: rule.SideAlnum}, false},
		{"기호:쌍점", 5, rule.Mark{Run: 2, Facts: rule.MarkEnds}, false},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Left: rule.SideAlnum, Right: rule.SideHangul}, true},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Right: rule.SideHangul}, true},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideAlnum | rule.SideDigit}, true},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Left: rule.SideAlnum, Facts: rule.MarkBySign}, false},
		{"기호:쌍점", 5, rule.Mark{Run: 1, Right: rule.SideHangul, Facts: rule.MarkLeads}, false},
		{"기호:쌍반점", 2, rule.Mark{Run: 1, Left: rule.SideAlnum, Right: rule.SideHangul}, false},
		{"기호:쌍반점", 2, rule.Mark{Run: 1, Facts: rule.MarkEnds}, true},
		{"기호:물결표", 4, rule.Mark{Run: 3, Facts: rule.MarkEnds}, true},
		{"기호:물결표", 4, rule.Mark{Run: 1}, false},
		{"기호:물결표", 4, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideHangul}, true},
		{"기호:물결표", 4, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideAlnum | rule.SideDigit}, true},
		{"기호:물결표", 4, rule.Mark{Run: 1, Right: rule.SideAlnum | rule.SideDigit, Facts: rule.MarkBySign}, true},
		{"기호:물결표", 4, rule.Mark{Run: 1, Right: rule.SideAlnum | rule.SideDigit, Facts: rule.MarkLeads}, false},
		{"기호:물결표", 4, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideAlnum}, false},
		{"기호:물결표", 4, rule.Mark{Run: 1, Right: rule.SideHangul}, false},
		{"기호:빗금", 2, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideHangul}, true},
		{"기호:빗금", 2, rule.Mark{Run: 1, Left: rule.SideAlnum, Right: rule.SideHangul}, false},
		{"기호:빗금", 2, rule.Mark{Run: 1, Left: rule.SideHangul, Facts: rule.MarkEnds}, true},
		{"기호:빗금", 2, rule.Mark{Run: 1, Left: rule.SideAlnum, Facts: rule.MarkEnds}, true},
		{"기호:빗금", 2, rule.Mark{Run: 1, Right: rule.SideHangul, Facts: rule.MarkLeads}, true},
		{"기호:빗금", 2, rule.Mark{Run: 1, Facts: rule.MarkAlone}, true},
		{"기호:줄임표", 0, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideHangul}, true},
		{"기호:줄임표", 0, rule.Mark{Run: 2, Facts: rule.MarkEnds}, true},
		{"기호:줄표", 0, rule.Mark{Run: 3, Facts: rule.MarkAlone}, true},
		{"기호:줄표", 0, rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideHangul}, true},
		{"기호:샵", 2, rule.Mark{Run: 1, Facts: rule.MarkLeads}, true},
		{"기호:샵", 2, rule.Mark{Run: 1, Facts: rule.MarkAlone}, true},
		{"기호:샵", 2, rule.Mark{Run: 1}, false},
		{"기호:샵", 2, rule.Mark{Run: 2, Facts: rule.MarkLeads}, false},
		{"기호:골뱅이", 2, rule.Mark{Run: 1, Facts: rule.MarkAlone}, true},
		{"기호:태그", 2, rule.Mark{Run: 1, Facts: rule.MarkLeads}, true},
		{"기호:태그", 2, rule.Mark{Run: 1, Facts: rule.MarkAlone}, false},
		{"기호:명칭", 2, rule.Mark{Run: 1, Facts: rule.MarkLeads}, true},
		{"기호:명칭", 2, rule.Mark{Run: 2, Facts: rule.MarkLeads}, false},
		{headingName, 2, rule.Mark{Run: 2, Facts: rule.MarkHeads | rule.MarkSpaced}, true},
		{headingName, 2, rule.Mark{Run: 1, Facts: rule.MarkSpaced}, false},
		{headingName, 2, rule.Mark{Run: 1, Facts: rule.MarkHeads}, false},
		{"기호:물음표", 0, rule.Mark{Run: 3}, true},
		{"기호:가운뎃점", 1, rule.Mark{Run: 1}, true},
		{"기호:가운뎃점", 1, rule.Mark{Run: 2}, false},
		{"기호:가운뎃점", 1, rule.Mark{Run: 1, Facts: rule.MarkBySign}, true},
		{"기호:더하기", 2, rule.Mark{Run: 1}, true},
		{"기호:더하기", 2, rule.Mark{Run: 2}, false},
		{"기호:더하기", 2, rule.Mark{Run: 1, Facts: rule.MarkBySign}, false},
		{"기호:연결", 2, rule.Mark{Run: 1, Facts: rule.MarkAlone}, true},
		{"기호:연결", 2, rule.Mark{Run: 1, Facts: rule.MarkBySign}, false},
		{bareSignName, 3, rule.Mark{Run: 1, Right: rule.SideHangul, Facts: rule.MarkLeads}, true},
		{bareSignName, 3, rule.Mark{Run: 1, Facts: rule.MarkAlone}, true},
		{bareSignName, 3, rule.Mark{Run: 2, Facts: rule.MarkAlone}, false},
		{bareSignName, 3, rule.Mark{Run: 1, Left: rule.SideAlnum, Facts: rule.MarkEnds | rule.MarkBySign}, false},
		{bareSignName, 3, rule.Mark{Run: 1, Right: rule.SideAlnum, Facts: rule.MarkLeads}, false},
	}
	for _, c := range cases {
		g, edges := signGraph(c.name)
		ctx := toulmin.NewContext()
		ctx.Set(rule.KeyMark, c.m)
		v, _ := evaluate(g, ctx, false)
		if edges != c.edges || (v > 0) != c.stand {
			t.Errorf("%s %+v: %d edges, verdict %.2f, want %d edges, stands %v", c.name, c.m, edges, v, c.edges, c.stand)
		}
	}
}
