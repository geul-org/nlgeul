//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterTicked — a backtick told to open opens one deeper than what stands open in each way, each depth once, and stands open after it; one told to close closes as deep as the backtick that stands open, with what was opened after it, and at depth 0 with the way left as it was where none stands open; never the letter alone, no trace line
package parse

import (
	"reflect"
	"testing"
)

func TestCutterTicked(t *testing.T) {
	ix, _ := newIndex(Options{})
	for _, c := range []struct {
		name  string
		open  []string
		want  []pairing
		after []string
	}{
		{openName, []string{""}, []pairing{{openName, 1, 1}}, []string{"`"}},
		{openName, []string{"(", ""}, []pairing{{openName, 2, 1}, {openName, 1, 1}}, []string{"(`", "`"}},
		{openName, []string{"(", "\""}, []pairing{{openName, 2, 1}}, []string{"(`", "\"`"}},
		{shutName, []string{"`"}, []pairing{{shutName, 1, 1}}, []string{""}},
		{shutName, []string{"(`\"", "`"}, []pairing{{shutName, 2, 1}, {shutName, 1, 1}}, []string{"(", ""}},
		{shutName, []string{"("}, []pairing{{shutName, 0, 1}}, []string{"("}},
	} {
		cut := newCutter(ix, "곰 ` 솜", false)
		cut.open, cut.ticks = c.open, map[int]string{2: c.name}
		got, bare, after, notes := cut.ticked(2)
		if !reflect.DeepEqual(got, c.want) || bare || !reflect.DeepEqual(after, c.after) || notes != nil {
			t.Errorf("%s with %q open: %+v %v %q %q", c.name, c.open, got, bare, after, notes)
		}
		if cands, _, _, _ := cut.candidates(2); !reflect.DeepEqual(cands, c.want) {
			t.Errorf("%s with %q open: candidates gives %+v", c.name, c.open, cands)
		}
	}
}
