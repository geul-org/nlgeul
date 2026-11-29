//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestBraceSpan — a curly bracket of a pair around one name gives the places of the two, asked at the opening one or at the closing one (the name may hold a hyphen or an underscore); another letter, an empty pair, a name of Hangul, a bracket with no partner before the text ends or begins, two brackets of the same side and a bracket of another kind give none
package parse

import "testing"

func TestBraceSpan(t *testing.T) {
	for _, c := range []struct {
		text       string
		at         int
		open, shut int
	}{
		{"{id}", 0, 0, 3},
		{"{id}", 3, 0, 3},
		{"/a/{part-id_2}/b", 13, 3, 13},
		{"{id}", 1, -1, -1},
		{"{}", 0, -1, -1},
		{"{}", 1, -1, -1},
		{"{가}", 0, -1, -1},
		{"{id", 0, -1, -1},
		{"id}", 2, -1, -1},
		{"{a{", 0, -1, -1},
		{"}a}", 2, -1, -1},
		{"{a)", 0, -1, -1},
	} {
		if open, shut := braceSpan([]rune(c.text), c.at); open != c.open || shut != c.shut {
			t.Errorf("%q at %d: %d %d, want %d %d", c.text, c.at, open, shut, c.open, c.shut)
		}
	}
}
