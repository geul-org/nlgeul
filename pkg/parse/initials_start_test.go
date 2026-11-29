//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestInitialsStart — initials are one Latin letter of ASCII and a full stop, two times or more in a row, found from their end: where they begin is given (after a Hangul syllable, a hyphen or a bracket too); one letter and a full stop, letters with no full stop after the last, a run of two letters before a full stop, initials right after a Latin letter, a digit or a full stop, and Hangul letters with full stops are none
package parse

import "testing"

func TestInitialsStart(t *testing.T) {
	for _, c := range []struct {
		text string
		end  int
		want int
	}{
		{"X.Y.", 4, 0},
		{"X.Y.Z.", 6, 0},
		{"곰X.Y.", 5, 1},
		{"ab-X.Y.", 7, 3},
		{"(X.Y.", 5, 1},
		{"X.Y.는", 4, 0},
		{"X.", 2, -1},
		{"X.Y", 3, -1},
		{"XY.", 3, -1},
		{"aX.Y.", 5, -1},
		{"3X.Y.", 5, -1},
		{".X.Y.", 5, -1},
		{"가.나.", 4, -1},
		{"", 0, -1},
	} {
		if got := initialsStart([]rune(c.text), c.end); got != c.want {
			t.Errorf("%q %d: %d, want %d", c.text, c.end, got, c.want)
		}
	}
}
