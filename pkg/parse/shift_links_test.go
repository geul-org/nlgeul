//ff:func feature=parse type=helper control=sequence
//ff:what TestShiftLinks — every place of the links moved by the number given, a node with no link left with none; the links given are not changed
package parse

import (
	"reflect"
	"testing"
)

func TestShiftLinks(t *testing.T) {
	in := [][]int{{1, 2}, nil, {2}}
	got := shiftLinks(in, 3)
	if !reflect.DeepEqual(got, [][]int{{4, 5}, nil, {5}}) || !reflect.DeepEqual(in, [][]int{{1, 2}, nil, {2}}) {
		t.Fatal(got, in)
	}
	if got := shiftLinks(nil, 1); len(got) != 0 {
		t.Fatal(got)
	}
}
