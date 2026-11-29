//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what digitCut — where a run of Latin letters and then digits is cut in two (the place the digits begin) when a unit of the unit table written in Hangul stands right after the run (box12개: box and 12개), or 0 and false for a run that is no such run or has no such unit after it
package parse

import (
	"strings"
	"unicode"
)

// The digits before a unit may be its number and the letters a word of
// their own; the run as a whole stays a stem too (wideRuns).
func digitCut(s []rune, r [2]int) (int, bool) {
	name := strings.TrimRight(string(s[r[0]:r[1]]), "0123456789")
	cut := r[0] + len([]rune(name))
	if cut == r[0] || cut == r[1] || strings.ContainsFunc(name, func(c rune) bool { return !isLatinLetter(c) }) {
		return 0, false
	}
	for _, u := range unitWords {
		if strings.HasPrefix(string(s[r[1]:]), u) && unicode.Is(unicode.Hangul, firstRune(u)) {
			return cut, true
		}
	}
	return 0, false
}
