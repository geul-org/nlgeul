//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSignContest — one stretch of one sign as a contest: a candidate for each graph that stands (샵 and 태그 for # with letters right after it, the heading named with its count and holding it as its depth); a sign the tables of special letters name by its shape is that name, any number of it in a row (ⓐ[:원:로마자], ㈎[:괄호:한글], ㉠㉠[:원:한글]); a sign the hand-written table or the table of kinds names is that name as a stem, as a sign with no name is (→, =), with its candidates in the order of their verdicts (one ○ alone is 기호:원 before 숨김:원, ○○ and a △ written onto letters 숨김 first; ● at the head of a line with a space after it 글머리 first; ■ elsewhere the shape first and 숨김 after it), and not where the signs next to it draw something with it (=>); the letters with no name when none stands (a letter of a private use area is in no table); beside the candidates when all of them are by what the sign does for the words after it (## is 제목2 and ##), not beside 샵; the hyphen cut out between two amounts is its letters with no name and then 붙임:- (not a hyphen cut out elsewhere); the candidates of a higher verdict come first, each with its graph's verdict (one hyphen alone: 줄표 before 빼기, the other way round where a sum is written)
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestSignContest(t *testing.T) {
	sc := scanOf("기호:태그")
	cases := []struct {
		text string
		m    rule.Mark
		end  int
		want string
	}{
		{"?", rule.Mark{Run: 1}, 4, `":기호:물음표"/stem=false/depth=0/end=4`},
		{"#", rule.Mark{Run: 1, Facts: rule.MarkLeads}, 2, `":기호:샵"/stem=false/depth=0/end=2; ":기호:태그"/stem=false/depth=0/end=2`},
		{"@", rule.Mark{Run: 1, Facts: rule.MarkLeads}, 2, `":기호:골뱅이"/stem=false/depth=0/end=2; ":기호:명칭"/stem=false/depth=0/end=2`},
		{"##", rule.Mark{Run: 2, Facts: rule.MarkHeads | rule.MarkSpaced}, 0, `"md:제목:2"/stem=false/depth=2/end=0; ""/stem=true/depth=0/end=0`},
		{"#", rule.Mark{Run: 1, Facts: rule.MarkHeads | rule.MarkSpaced | rule.MarkAlone}, 0, `"md:제목:1"/stem=false/depth=1/end=0; ":기호:샵"/stem=false/depth=0/end=0`},
		{"::", rule.Mark{Run: 2, Facts: rule.MarkEnds}, 0, `""/stem=true/depth=0/end=0`},
		{"가", rule.Mark{Run: 1}, 0, `""/stem=true/depth=0/end=0`},
		{"-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart}, 0, `":기호:줄표"/stem=false/depth=0/end=0; ":기호:빼기"/stem=false/depth=0/end=0`},
		{"-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart | rule.MarkSum}, 0, `":기호:빼기"/stem=false/depth=0/end=0; ":기호:줄표"/stem=false/depth=0/end=0`},
		{"-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart | rule.MarkHeads}, 0, `""/stem=true/depth=0/end=0`},
		{"---", rule.Mark{Run: 3, Facts: rule.MarkAlone | rule.MarkApart | rule.MarkBare}, 0, `""/stem=true/depth=0/end=0`},
		{"─", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart}, 0, `":기호:줄표"/stem=false/depth=0/end=0`},
		{"ⓐ", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `":원:로마자"/stem=false/depth=0/end=0`},
		{"㈎", rule.Mark{Run: 1, Facts: rule.MarkLeads}, 0, `":괄호:한글"/stem=false/depth=0/end=0`},
		{"㉠㉠", rule.Mark{Run: 2, Facts: rule.MarkAlone}, 0, `":원:한글"/stem=false/depth=0/end=0`},
		{"○", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `":기호:원"/stem=true/depth=0/end=0; ":숨김:원"/stem=true/depth=0/end=0`},
		{"○○", rule.Mark{Run: 2, Facts: rule.MarkAlone}, 0, `":숨김:원"/stem=true/depth=0/end=0; ":기호:원"/stem=true/depth=0/end=0`},
		{"△", rule.Mark{Run: 1, Facts: rule.MarkLeads}, 0, `":숨김:세모"/stem=true/depth=0/end=0; ":기호:도형"/stem=true/depth=0/end=0`},
		{"●", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkHeads | rule.MarkSpaced}, 0, `":글머리:검은 원"/stem=true/depth=0/end=0; ":기호:도형"/stem=true/depth=0/end=0; ":숨김:검은 원"/stem=true/depth=0/end=0`},
		{"■", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `":기호:도형"/stem=true/depth=0/end=0; ":숨김:검은 네모"/stem=true/depth=0/end=0`},
		{"→", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `":화살표:오른쪽"/stem=true/depth=0/end=0`},
		{"=", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `":기호:같음"/stem=true/depth=0/end=0`},
		{"=", rule.Mark{Run: 1, Left: rule.SideHangul, Right: rule.SideHangul}, 0, `":기호:같음"/stem=true/depth=0/end=0`},
		{"=", rule.Mark{Run: 1, Facts: rule.MarkLeads | rule.MarkTouched}, 0, `""/stem=true/depth=0/end=0`},
		{"\uE000", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `""/stem=true/depth=0/end=0`},
		{"-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkJoins}, 0, `""/stem=true/depth=0/end=0; ":붙임:-"/stem=false/depth=0/end=0`},
		{"-", rule.Mark{Run: 1, Facts: rule.MarkAlone}, 0, `""/stem=true/depth=0/end=0`},
	}
	for _, c := range cases {
		b := sc.signContest(c.text, c.m, c.end)
		if got := signBrief(b); b.Text != c.text || got != c.want {
			t.Errorf("%q:\n got %s\nwant %s", c.text, got, c.want)
		}
	}
	sum := sc.signContest("-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart | rule.MarkSum}, 0)
	if low := 2/(1+forceDashSum) - 1; len(sum.Branches) != 2 || sum.Branches[0].Verdict != 1 || sum.Branches[1].Verdict < low-1e-9 || sum.Branches[1].Verdict > low+1e-9 {
		t.Fatal("each candidate has its graph's verdict, the higher first", sum.Branches)
	}
}
