//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestGroupKeys — the keys of the candidates at a place come back by their place or kind, and the candidates of one place or kind in the order their entries are in the index (주격 before 보격; the suffix 이 of a name at the unit's end has a place of its own and comes first)
package parse

import (
	"reflect"
	"testing"
)

func TestGroupKeys(t *testing.T) {
	sc := scanOf("곰이")
	pieces, from, _ := sc.readGroup(classParticle, 2, -1, false)
	names := []string{}
	for _, k := range sc.groupKeys(pieces, from, 2) {
		names = append(names, pieces[k].names)
	}
	if want := []string{"접미:이", "주격:이", "보격:이"}; !reflect.DeepEqual(names, want) {
		t.Fatal(names)
	}
	if got := sc.groupKeys(nil, nil, 2); got != nil {
		t.Fatal("no candidate, no key", got)
	}
	apart := map[string]piece{"x": {}, "y": {}}
	by := map[string]*entry{"x": {form: "을", slot: 1}, "y": {form: "가", slot: 1}}
	if got := sc.groupKeys(apart, by, 2); !reflect.DeepEqual(got, []string{"y", "x"}) {
		t.Fatal("places filed apart come in the order of their keys", got)
	}
}
