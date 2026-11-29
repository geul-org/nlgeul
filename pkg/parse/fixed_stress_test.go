//ff:func feature=parse type=reader control=sequence
//ff:what TestFixedStress — a fused form that ends in the subject particle stands before the auxiliary 야 of emphasis (이게 before 야, told the particle's name), not before a topic particle of another name, nor does a fused form that ends in another particle (이건 before 야)
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestFixedStress(t *testing.T) {
	sc := scanOf("이게야")
	got := sc.fixed(2, rule.LinkTopic, stressNames[0])
	if len(got) != 1 || got[0].shown != "이것" || got[0].pieces[0].names != "주격:이" || got[0].pieces[0].text != "(이)" {
		t.Fatal("이게 before 야", got)
	}
	if got = sc.fixed(2, rule.LinkTopic, "보조사:도"); len(got) != 0 {
		t.Fatal("이게 before 도", got)
	}
	if got = sc.fixed(2, rule.LinkTopic, ""); len(got) != 0 {
		t.Fatal("이게 before a topic particle with no name told", got)
	}
	if got = scanOf("이건야").fixed(2, rule.LinkTopic, stressNames[0]); len(got) != 0 {
		t.Fatal("이건 before 야", got)
	}
}
