//ff:func feature=parse type=helper control=sequence
//ff:what TestRegionBegins — the nodes whose spans start where the region does, in the order of the nodes; none for a region with no node
package parse

import (
	"reflect"
	"testing"
)

func TestRegionBegins(t *testing.T) {
	if got := regionBegins(skewRegion()); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Fatal(got)
	}
	if got := regionBegins(&region{}); got != nil {
		t.Fatal(got)
	}
}
