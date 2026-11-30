//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestWordsLean — a span of code leans to its reading as words when a Hangul syllable stands between its backticks; not for Latin letters, digits and signs alone, for Hangul consonant letters alone, for a Hangul syllable only after the closing backtick, or for nothing between the backticks
package parse

import "testing"

func TestWordsLean(t *testing.T) {
	for _, c := range []struct {
		text string
		head int
		want bool
	}{
		{"`곰`", 3, true},
		{"`a 곰 b`를", 7, true},
		{"`ls -a`를", 7, false},
		{"`a_1`", 5, false},
		{"`ㅋㅋ`", 4, false},
		{"``가", 2, false},
		{"`", 1, false},
		{"곰/솜", 0, false},
	} {
		if got := wordsLean(unit{text: c.text, head: c.head, name: codeName}); got != c.want {
			t.Errorf("%q: %v", c.text, got)
		}
	}
}
