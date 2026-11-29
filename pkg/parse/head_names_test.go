//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestHeadNames — a sign at a number's front is printed as its line's kind and what it is in that kind, by the name of its graph; the table's signs are a minus, a plus and the two signs of money
package parse

import (
	"reflect"
	"testing"

	"github.com/geul-org/nlgeul/pkg/data"
)

func TestHeadNames(t *testing.T) {
	got := headNames([]data.Row{rowFor("-", "부호", "음"), rowFor("$", "돈", "달러")})
	if !reflect.DeepEqual(got, map[string]string{"부호:-": "부호:음", "돈:$": "돈:달러"}) {
		t.Fatal(got)
	}
	if len(headNames(nil)) != 0 {
		t.Fatal("no line, no name")
	}
	want := map[string]string{"부호:-": "부호:음", "부호:+": "부호:양", "돈:$": "돈:달러", "돈:₩": "돈:원"}
	if !reflect.DeepEqual(headShown, want) {
		t.Fatal(headShown)
	}
	for _, sign := range headOrder {
		if headShown[headSigns[sign]] == "" {
			t.Fatalf("%c: its graph %s has no name to print", sign, headSigns[sign])
		}
	}
}
