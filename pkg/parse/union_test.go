//ff:func feature=parse type=reader control=sequence
//ff:what TestUnion — names of both lists once each, in order; the first list is not changed
package parse

import (
	"reflect"
	"testing"
)

func TestUnion(t *testing.T) {
	first := []string{"열:도메인"}
	if got := union(nil, []string{"열:파일명", "열:도메인"}); !reflect.DeepEqual(got, []string{"열:파일명", "열:도메인"}) {
		t.Fatal(got)
	}
	if got := union(first, []string{"열:파일명", "열:도메인"}); !reflect.DeepEqual(got, []string{"열:도메인", "열:파일명"}) || len(first) != 1 {
		t.Fatal(got, first)
	}
	if got := union([]string{"열:버전"}, []string{"열:버전"}); !reflect.DeepEqual(got, []string{"열:버전"}) {
		t.Fatal(got)
	}
}
