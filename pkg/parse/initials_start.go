//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what initialsStart — where the initials that end right before place end of some letters begin: one Latin letter of ASCII and a full stop, two times or more in a row (U.S., B.G., J.A.R.V.I.S.), with no Latin letter, digit, underscore or full stop right before the first; -1 when the letters before end are no such initials
package parse

import (
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// initialsMin is the least number of letters, each with its full stop,
// that are read as initials: one letter and a full stop is a sentence
// that ends in a letter (A.).
const initialsMin = 2

func initialsStart(s []rune, end int) int {
	start := end
	for start >= 2 && s[start-1] == '.' && s[start-2] < unicode.MaxASCII && unicode.IsLetter(s[start-2]) {
		start -= 2
	}
	if before := atOf(s, start-1); (end-start)/2 < initialsMin || rule.RunRune(before) || before == '.' {
		return -1
	}
	return start
}
