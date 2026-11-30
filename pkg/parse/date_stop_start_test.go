//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestDateStopStart — a date written with full stops whose last full stop stands right before the place is found from its end, and where it begins is given: a year, a month and a day, a year and a month, a month and a day (after a Hangul syllable, a bracket or a tilde after another date too, with letters or a closing sign after the full stop); numbers out of a date's shape, four numbers, a full stop with another before or after it, a Latin letter, digit or underscore right before the date or right after its full stop, a number tied on by a sign of numbers, a sign at a number's front or the prefix 제 before it, no full stop at the place, and a place out of the letters are none
package parse

import "testing"

func TestDateStopStart(t *testing.T) {
	for _, c := range []struct {
		text string
		end  int
		want int
	}{
		{"2005.3.1.", 9, 0},
		{"2013.10.", 8, 0},
		{"1.28.", 5, 0},
		{"곰2005.3.1.", 10, 1},
		{"(1.28.", 6, 1},
		{"1.28.부터", 5, 0},
		{"1.28.)", 5, 0},
		{"3.1.~3.5.", 9, 5},
		{"3.1.~3.5.", 4, 0},
		{"13.40.", 6, -1},
		{"2005.13.1.", 10, -1},
		{"1.2.3.", 6, -1},
		{"1.2.3.4.", 8, -1},
		{"2005.3.1..", 9, -1},
		{"..1.28.", 7, -1},
		{"1.28.a", 5, -1},
		{"1.28.3", 5, -1},
		{"v1.28.", 6, -1},
		{"a_1.28.", 7, -1},
		{"5-1.28.", 7, -1},
		{"-1.28.", 6, -1},
		{"제1.28.", 6, -1},
		{"1.28", 4, -1},
		{"28.", 3, -1},
		{".", 1, -1},
		{"1.28.", 6, -1},
		{"", 0, -1},
	} {
		if got := dateStopStart([]rune(c.text), c.end); got != c.want {
			t.Errorf("%q %d: %d, want %d", c.text, c.end, got, c.want)
		}
	}
}
