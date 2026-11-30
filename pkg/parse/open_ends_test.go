//ff:func feature=parse type=helper control=sequence
//ff:what TestOpenEnds — the nodes that no node follows, in their order; none when there is no node
package parse

import (
	"reflect"
	"testing"
)

func TestOpenEnds(t *testing.T) {
	if got := openEnds([][]int{{1, 2}, nil, {3}, {}}); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Fatal(got)
	}
	if got := openEnds(nil); got != nil {
		t.Fatal(got)
	}
}
