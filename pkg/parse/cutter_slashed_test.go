//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterSlashed — a unit of two runs joined by one slash gives three units for its other reading: the first run, the slash alone, the second run with what is written onto it; nil for a unit of another shape; and next gives such a unit with them (others)
package parse

import (
	"reflect"
	"testing"
)

func TestCutterSlashed(t *testing.T) {
	ix, _ := newIndex(Options{})
	for _, c := range []struct {
		text string
		end  int
		want []string
	}{
		{"VR/AR을 본다", 6, []string{"VR", "/", "AR을"}},
		{"a/b", 3, []string{"a", "/", "b"}},
		{"1/3", 3, nil},
		{"a/b/c", 5, nil},
		{"곰", 1, nil},
	} {
		cut := newCutter(ix, c.text, false)
		var texts []string
		for _, u := range cut.slashed(0, c.end) {
			texts = append(texts, u.text)
		}
		if !reflect.DeepEqual(texts, c.want) {
			t.Errorf("%q: %q, want %q", c.text, texts, c.want)
		}
		u, end := cut.next(0)
		if end != c.end || (len(u.others) == 3) != (c.want != nil) {
			t.Errorf("%q: next gives %d other units, end %d", c.text, len(u.others), end)
		}
	}
}
