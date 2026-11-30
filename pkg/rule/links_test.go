//ff:func feature=rule type=helper control=iteration dimension=1
//ff:what TestLinks — 에+는, 에서+부터, 만+으로, 까지+가, 와+의, 들+이, 는+요, 들+이다, 대로+이다 are chains; 과+가, 에+서(부사격·주격), 이+는, 는+도, 야 뒤, 요 뒤, 에+이다, 이다 뒤, 당(낱말을 끝내는 접미) 뒤와 조사 뒤의 당 are not; 만큼+씩, 들+씩, 씩+은, 씩+이다, 에+만큼 are chains, and 보다+씩, 만큼+들, 이+씩 are not
package rule

import "testing"

func TestLinks(t *testing.T) {
	cases := []struct {
		left, right int
		want        bool
	}{
		{LinkAdv, LinkTopic, true}, {LinkAdv, LinkRange, true}, {LinkRange, LinkAdv, true}, {LinkRange, LinkCase, true},
		{LinkWith, LinkAdn, true}, {LinkSuffix, LinkCase, true}, {LinkTopic, LinkYo, true}, {LinkAdv, LinkComp, true},
		{LinkAdv, LinkDir, true}, {LinkHonor, LinkTopic, true}, {LinkDir, LinkTopic, true},
		{LinkSuffix, LinkCopula, true}, {LinkCase, LinkCopula, false}, {LinkAdv, LinkCopula, false}, {LinkRange, LinkCopula, true}, {LinkTopic, LinkCopula, false}, {LinkCopula, LinkCase, false},
		{LinkDir, LinkAdv, false}, {LinkHonor, LinkCase, false},
		{LinkWith, LinkCase, false}, {LinkAdv, LinkAdv, false}, {LinkAdv, LinkCase, false}, {LinkCase, LinkTopic, false},
		{LinkTopic, LinkTopic, false}, {LinkVoc, LinkYo, false}, {LinkYo, LinkTopic, false},
		{LinkDegree, LinkEach, true}, {LinkComp, LinkEach, false}, {LinkSuffix, LinkEach, true}, {LinkEach, LinkTopic, true}, {LinkEach, LinkCopula, true},
		{LinkDegree, LinkSuffix, false}, {LinkDegree, LinkTopic, true}, {LinkAdv, LinkDegree, true}, {LinkRange, LinkDegree, true}, {LinkSuffix, LinkDegree, true}, {LinkCase, LinkEach, false},
		{LinkLast, LinkCase, false}, {LinkLast, LinkAdv, false}, {LinkLast, LinkTopic, false}, {LinkLast, LinkCopula, false}, {LinkLast, LinkSuffix, false}, {LinkSuffix, LinkLast, false}, {LinkRange, LinkLast, false},
	}
	for _, c := range cases {
		if Links(c.left, c.right) != c.want {
			t.Errorf("Links(%d, %d)", c.left, c.right)
		}
	}
}
