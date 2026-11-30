//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterFramed — a wall of a table at an end of a word the same wall stands at both ends of is told so: MarkFrameOpen at the first letter, MarkFrameShut at the last; nothing for a wall with a space beside it, in a word of three walls, in a word with letters before the first wall or after the last, for two walls with nothing between, and for a sign the table of pairs does not read so
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestCutterFramed(t *testing.T) {
	ix, _ := newIndex(Options{})
	cases := []struct {
		text string
		at   int
		want int
	}{
		{"│반│", 0, rule.MarkFrameOpen},
		{"│반│", 2, rule.MarkFrameShut},
		{"가 │반 3│ 나", 2, 0},
		{"가 │(반)│ 나", 2, rule.MarkFrameOpen},
		{"가 │(반)│ 나", 6, rule.MarkFrameShut},
		{"│ 반 │", 0, 0},
		{"│ 반 │", 4, 0},
		{"│반│값│", 0, 0},
		{"│반│값│", 2, 0},
		{"│반│값│", 4, 0},
		{"│반│을", 0, 0},
		{"│반│을", 2, 0},
		{"값│반│", 1, 0},
		{"││", 0, 0},
		{"│", 0, 0},
		{"\"반\"", 0, 0},
		{"(반)", 2, 0},
	}
	for _, c := range cases {
		if got := newCutter(ix, c.text, false).framed(c.at); got != c.want {
			t.Errorf("%q at %d: %b, want %b", c.text, c.at, got, c.want)
		}
	}
}
