//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what wordsLean — does a span of code lean to its reading as words between two backticks that open and close: a Hangul syllable stands between its backticks (what is quoted or stressed in a Korean text); a span of Latin letters, digits and signs alone leans to its reading as code, and a unit that is no span of code (two runs joined by a slash) leans to neither reading (its ways come by lambda)
package parse

import "unicode"

func wordsLean(u unit) bool {
	letters := []rune(u.text)
	for _, r := range letters[1:max(u.head-1, 1)] {
		if unicode.Is(unicode.Hangul, r) && r >= 0xAC00 && r <= 0xD7A3 {
			return true
		}
	}
	return false
}
