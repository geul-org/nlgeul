//ff:func feature=parse type=reader control=sequence
//ff:what TestJointBranches — the hyphen cut out between two amounts gives one candidate, the sign named 붙임:- as one word of one part that is no stem, with verdict 1; a hyphen elsewhere and a sign with no such graph give none
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestJointBranches(t *testing.T) {
	sc := scanOf("가")
	got := sc.jointBranches("-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkJoins}, 0)
	if len(got) != 1 || got[0].Verdict != 1 || len(got[0].Words) != 1 {
		t.Fatal(got)
	}
	if p := got[0].Words[0].Parts; len(p) != 1 || p[0].Text != "-" || p[0].Name != nameOf(jointName) || p[0].Stem {
		t.Fatal(p)
	}
	if got = sc.jointBranches("-", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkApart}, 0); len(got) != 0 {
		t.Fatal("a hyphen with a space on each side", got)
	}
	if got = sc.jointBranches("?", rule.Mark{Run: 1, Facts: rule.MarkAlone | rule.MarkJoins}, 0); len(got) != 0 {
		t.Fatal("a sign with no such graph", got)
	}
}
