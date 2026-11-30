//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what dateStopStart — where the date written with full stops that ends in the full stop right before place end of some letters begins: two or three runs of digits tied by full stops in the shape of a date (dateStopShapes: 2005.3.1., 2013.10., 1.28.) and one full stop right after the last run, with no Latin letter, digit or underscore right before the first run or right after the full stop, no other full stop on either side, and no number tied onto the first run by a sign of numbers; -1 when the letters before end are no such date
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// The full stops of such a date stand for 년, 월 and 일 (the
// orthography's appendix on punctuation, 마침표 (3): 1919. 3. 1.), so
// the last full stop is a letter of the date and no mark that closes
// the word.
func dateStopStart(s []rune, end int) int {
	if end < 2 || end > len(s) || s[end-1] != '.' || atOf(s, end) == '.' || rule.RunRune(atOf(s, end)) {
		return -1
	}
	start := end - 1
	for start > 0 && (s[start-1] == '.' || (s[start-1] >= '0' && s[start-1] <= '9')) {
		start--
	}
	before := atOf(s, start-1)
	if _, head := headSigns[before]; head || before == orderHead || rule.RunRune(before) || (strings.ContainsRune(string(signOrder), before) && rule.RunRune(atOf(s, start-2))) {
		return -1
	}
	parts := strings.Split(string(s[start:end-1]), ".")
	for _, shape := range dateStopShapes {
		if rule.FitsShape(parts, &shape) {
			return start
		}
	}
	return -1
}
