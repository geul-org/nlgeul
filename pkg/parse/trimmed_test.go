//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestTrimmed — where the letters of a unit that are read begin and end (in letters): the signs at its edges left out; a sign at a number's front and a unit sign at its end kept (also after greater numbers written onto digits: 17억㎥, not after 억 alone); a path's head and its slash, an option's dashes and $ _ . before Latin letters kept; the one full stop right after initials written with full stops kept (X.Y., not dots in a row, not after one letter or a run of letters); @ and # left out; nothing to read is 0 and 0; Hangul letters count one each; the closing curly bracket of a part of a path kept (/a/{id}), not one with no slash before its opening bracket
package parse

import "testing"

func TestTrimmed(t *testing.T) {
	cases := []struct {
		in       string
		from, to int
	}{
		{"(곰이)", 1, 3},
		{"-3이다.", 0, 4},
		{"50%,", 0, 3},
		{"17억㎥.", 0, 4},
		{"억㎥.", 0, 1},
		{"㎡당", 0, 2},
		{"㎡곰", 1, 2},
		{"~/a/b/", 0, 6},
		{"/a/{id}.", 0, 7},
		{"/a/{id}/", 0, 8},
		{"a{id}", 0, 4},
		{"--help", 0, 6},
		{"$HOME", 0, 5},
		{"@a", 1, 2},
		{"#태그", 1, 3},
		{"?!곰", 2, 3},
		{"ㆍ곰ㆍ", 1, 2},
		{"X.Y.", 0, 4},
		{"(X.Y.),", 1, 5},
		{"곰X.Y.", 0, 5},
		{"X.Y..", 0, 3},
		{"X.Y...", 0, 3},
		{"X.", 0, 1},
		{"XY.", 0, 2},
		{"·곰·", 1, 2},
		{"ㆍ", 0, 0},
		{"...", 0, 0},
		{"", 0, 0},
	}
	for _, c := range cases {
		if from, to := trimmed(c.in); from != c.from || to != c.to {
			t.Errorf("%q: %d..%d, want %d..%d", c.in, from, to, c.from, c.to)
		}
	}
}
