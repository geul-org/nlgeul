//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestJointGraph — the hyphen cut out between two amounts written with no space stands as the hyphen that joins them (MarkJoins); a hyphen anywhere else does not; one edge
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestJointGraph(t *testing.T) {
	g, edges := jointGraph()
	if edges != 1 {
		t.Fatal(edges)
	}
	for _, c := range []struct {
		m     rule.Mark
		stand bool
	}{
		{rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkJoins}, true},
		{rule.Mark{Run: 1, Facts: rule.MarkAlone}, false},
		{rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart}, false},
		{rule.Mark{Run: 1, Left: rule.SideHangul, Facts: rule.MarkEnds}, false},
	} {
		ctx := toulmin.NewContext()
		ctx.Set(rule.KeyMark, c.m)
		if v, _ := evaluate(g, ctx, false); (v > 0) != c.stand || (c.stand && v != 1) {
			t.Errorf("%+v: verdict %.2f, want stands %v", c.m, v, c.stand)
		}
	}
}
