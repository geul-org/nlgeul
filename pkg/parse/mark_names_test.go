//ff:func feature=parse type=helper control=sequence
//ff:what TestMarkNames — the names of some candidates of a sign come back in order; no candidates, no names
package parse

import (
	"reflect"
	"testing"
)

func TestMarkNames(t *testing.T) {
	got := markNames([]markCandidate{{"열:파일명", 1}, {"열:도메인", 0.5}})
	if !reflect.DeepEqual(got, []string{"열:파일명", "열:도메인"}) {
		t.Fatal(got)
	}
	if got := markNames(nil); len(got) != 0 {
		t.Fatal(got)
	}
}
