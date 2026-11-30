//ff:func feature=rule type=rule control=sequence
//ff:what KindOrNameListed — 쓰임: rule, except. 기준이 가리키는 사실(List…: KindListed와 같은 사실)에서 쌍점 앞의 갈래가 기준 목록에 있거나, 이름 전체(갈래:무엇)가 기준 목록에 있다. 한 갈래 가운데 한 이름만 받을 때 쓴다(갈래 접미 가운데 접미:여). 기준: List(갈래와 이름의 목록, 볼 사실), 뒤집으려면 Not을 함께(목록에 없다). 값: 목록에 있으면 +1, 없으면 -1(Not이면 반대). 증거: 그 갈래
package rule

import (
	"slices"
	"strings"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func KindOrNameListed(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	l := specs[0].(*List)
	name := listedFact(ctx, l.Of)
	kind, _, _ := strings.Cut(name, ":")
	return Holds(slices.Contains(l.Items, kind) || slices.Contains(l.Items, name), specs), kind
}
