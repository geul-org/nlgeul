//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestLinkOfClosing — a closing a fused form holds (아냐 is 아니 and the closing 야) gets the kind no particle follows, whatever its form and place; the vocative 야 keeps its own
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestLinkOfClosing(t *testing.T) {
	if got := linkOf("맺음", "야", 0); got != rule.LinkLast {
		t.Fatal("a closing closes its word", got)
	}
	if got := linkOf("맺음", "요", 4); got != rule.LinkLast {
		t.Fatal("whatever its form", got)
	}
	if got := linkOf("호격", "야", 4); got != rule.LinkVoc {
		t.Fatal("the vocative particle", got)
	}
	for _, next := range []int{rule.LinkYo, rule.LinkTopic, rule.LinkCase, rule.LinkRange} {
		if rule.Links(rule.LinkLast, next) {
			t.Fatal("nothing follows it", next)
		}
	}
}
