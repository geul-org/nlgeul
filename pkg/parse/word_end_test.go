//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestWordEnd — letters stop at a space, at a sign that is read as a sign of a pair in some way, at a span of code, or at the end; a plus between letters cuts it (not a run of them, one at the end, nor one next to another sign); a sign that is no sign of a pair there (it's, x<y spaced apart, a closing bracket other than a round one with nothing open right after a digit) stays in the letters; a round bracket there is a list number and cuts; one written onto a word with nothing open is a sign of a pair (it closes one opened before the sentence); a path that begins with ~/ right onto a Hangul syllable ends the letters before it, and curly brackets around a part of a path stay in the letters
package parse

import "testing"

func TestWordEnd(t *testing.T) {
	ix, _ := newIndex(Options{})
	cases := []struct {
		text string
		from int
		want int
	}{
		{"곰이(가", 1, 2},
		{"곰이 가", 0, 2},
		{"곰`a`", 1, 1},
		{"곰이", 1, 2},
		{"it's a", 1, 4},
		{"곰이)가", 1, 2},
		{"곰1)가", 0, 2},
		{"곰1]가", 0, 4},
		{"곰이\"가", 1, 2},
		{"a<b", 0, 1},
		{"a->b", 0, 4},
		{"곰+돌", 0, 1},
		{"가++나", 0, 4},
		{"가+", 0, 2},
		{"b+=7", 0, 4},
		{"7\"", 0, 1},
		{"물~/ab/cd", 0, 1},
		{"물~/ab/cd", 2, 8},
		{"물~사과", 0, 4},
		{"/ab/{id}/cd 물", 0, 11},
		{"", 0, 0},
	}
	for _, c := range cases {
		if got := newCutter(ix, c.text, false).wordEnd(c.from); got != c.want {
			t.Errorf("%q from %d: %d, want %d", c.text, c.from, got, c.want)
		}
	}
}
