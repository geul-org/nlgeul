//ff:func feature=parse type=helper control=sequence
//ff:what TestFractionNames — the names of an atom whose letters are two numbers and one slash are given back as they are, the name of a fraction among them; on other letters the name of a fraction is left out and the other names stay in order, and the list given is not changed
package parse

import (
	"reflect"
	"testing"
)

func TestFractionNames(t *testing.T) {
	in := []string{fractionKind, "수:날짜", rangeName}
	if got := fractionNames(in, "1/3"); !reflect.DeepEqual(got, in) {
		t.Fatal(got)
	}
	if got := fractionNames(in, "1/3~4"); !reflect.DeepEqual(got, []string{"수:날짜", rangeName}) {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(in, []string{fractionKind, "수:날짜", rangeName}) {
		t.Fatal("the list given is changed", in)
	}
	if got := fractionNames([]string{numName}, "1,000"); !reflect.DeepEqual(got, []string{numName}) {
		t.Fatal(got)
	}
}
