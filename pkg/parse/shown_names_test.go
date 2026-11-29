//ff:func feature=parse type=helper control=sequence
//ff:what TestShownNames — candidates are shown without their sign as shownAs names them (a thousands separator as a number, 시각 as 수:시각, 버전 as 열:버전; a name it does not list as it is), a sign at a number's front as headShown names it, and none twice (the higher verdict stays); each keeps its own verdict
package parse

import (
	"reflect"
	"testing"
)

func TestShownNames(t *testing.T) {
	if got := shownNames([]markCandidate{{"시각::", 1}, {"비율::", 0.5}}); !reflect.DeepEqual(got, []markCandidate{{"수:시각", 1}, {"수:비율", 0.5}}) {
		t.Fatal(got)
	}
	if got := shownNames([]markCandidate{{"자릿수:,", 1}}); !reflect.DeepEqual(got, []markCandidate{{numName, 1}}) {
		t.Fatal(got)
	}
	if got := shownNames([]markCandidate{{"부호:-", 1}, {"돈:$", 1}, {"차례:제", 1}, {"소수점:.", 1}, {fractionKind + ":/", 1}}); !reflect.DeepEqual(got, []markCandidate{{"부호:음", 1}, {"돈:달러", 1}, {orderNumName, 1}, {decimalName, 1}, {fractionKind, 1}}) {
		t.Fatal(got)
	}
	if got := shownNames([]markCandidate{{"버전:.", 0.4}, {"IP:.", 1}, {"버전:/", 0.9}}); !reflect.DeepEqual(got, []markCandidate{{"열:버전", 0.9}, {"열:IP", 1}}) {
		t.Fatal(got)
	}
}
