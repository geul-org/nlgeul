//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestMateShutGraph — the exceptions of a quotation mark that closes a mark of another shape, counted and judged: it stands when a mark of another shape of its own stands open with none of its kind open (MarkMateOpened), lowered where an opening mark is written and right after a digit (3" inside “…”); it falls when none does, between two runs of Latin letters and digits for a mark its row bars inside a word (' ’ ′), and right after a digit for a mark its row bars there (″ ′); the trace gives each reason
package parse

import (
	"reflect"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestMateShutGraph(t *testing.T) {
	cases := []struct {
		sign  rune
		edges int
		m     rule.Mark
		stand bool
		low   bool
		why   []string
	}{
		{'"', 2, rule.Mark{Left: rule.SideHangul, Right: rule.SideHangul, Facts: rule.MarkMateOpened}, true, false, nil},
		{'”', 2, rule.Mark{Left: rule.SideHangul, Facts: rule.MarkMateOpened}, true, false, nil},
		{'"', 2, rule.Mark{Right: rule.SideHangul, Facts: rule.MarkMateOpened | rule.MarkOpenSide}, true, true, nil},
		{'"', 2, rule.Mark{Left: rule.SideHangul, Right: rule.SideHangul}, false, false, []string{whyNoMate}},
		{'"', 2, rule.Mark{Left: rule.SideAlnum | rule.SideDigit, Facts: rule.MarkMateOpened}, true, true, nil},
		{'’', 3, rule.Mark{Left: rule.SideHangul, Right: rule.SideHangul, Facts: rule.MarkMateOpened}, true, false, nil},
		{'’', 3, rule.Mark{Left: rule.SideAlnum, Right: rule.SideAlnum, Facts: rule.MarkMateOpened}, false, false, []string{whyInWord}},
		{'″', 3, rule.Mark{Left: rule.SideHangul, Facts: rule.MarkMateOpened}, true, false, nil},
		{'″', 3, rule.Mark{Left: rule.SideAlnum | rule.SideDigit, Facts: rule.MarkMateOpened}, false, false, []string{whyAfterDigit}},
		{'′', 4, rule.Mark{Left: rule.SideHangul, Facts: rule.MarkMateOpened}, true, false, nil},
		{'′', 4, rule.Mark{Left: rule.SideAlnum | rule.SideDigit, Right: rule.SideAlnum}, false, false, []string{whyNoMate, whyInWord, whyAfterDigit}},
	}
	for _, c := range cases {
		g, edges := mateShutGraph(c.sign, pairRows[c.sign])
		ctx := toulmin.NewContext()
		ctx.Set(rule.KeyMark, c.m)
		v, why := evaluate(g, ctx, true)
		if edges != c.edges || (v > 0) != c.stand || (v > 0 && v < 1) != c.low || !reflect.DeepEqual(why, c.why) {
			t.Errorf("%c %+v: %d edges, verdict %.2f, why %q; want %d edges, stands %v, low %v, why %q", c.sign, c.m, edges, v, why, c.edges, c.stand, c.low, c.why)
		}
	}
}
