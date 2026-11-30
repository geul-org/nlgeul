//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestDotGraph — each candidate of the full stop gets its exceptions: three edges for 마침표 (the exception "both sides are runs" is itself attacked), one for 줄임표, two for the rest; 마침표 between two runs is rebutted unless a number ends before the dot and a Latin letter follows (MarkNumLetter: 7.Summary), stands between a number and Hangul, and is rebutted when dots are repeated even after a number
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestDotGraph(t *testing.T) {
	for _, name := range append(append([]string{}, joinNames...), stopNames...) {
		g, edges := dotGraph(name)
		want := 2
		switch name {
		case stopName:
			want = 3
		case ellipsisName:
			want = 1
		}
		if g == nil || edges != want {
			t.Errorf("%s: %d", name, edges)
		}
	}
	stop, _ := dotGraph(stopName)
	digit, alnum := rule.SideAlnum|rule.SideDigit, rule.SideAlnum
	for _, c := range []struct {
		m     rule.Mark
		stood bool
	}{
		{rule.Mark{Left: digit, Right: alnum, Run: 1}, false},
		{rule.Mark{Left: digit, Right: alnum, Run: 1, Facts: rule.MarkNumLetter}, true},
		{rule.Mark{Left: digit, Right: rule.SideHangul, Run: 1}, true},
		{rule.Mark{Left: digit, Right: alnum, Run: 2, Facts: rule.MarkNumLetter}, false},
		{rule.Mark{Left: alnum, Right: alnum, Run: 1}, false},
	} {
		ctx := toulmin.NewContext()
		ctx.Set(rule.KeyMark, c.m)
		v, why := evaluate(stop, ctx, true)
		if (v > 0) != c.stood || (c.stood && v != 1) {
			t.Errorf("%+v: %v %v", c.m, v, why)
		}
	}
}
