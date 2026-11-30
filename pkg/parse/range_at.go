//ff:func feature=parse type=reader control=sequence
//ff:what rangeAt — whether the sign at place q is the range sign written right after a number and its unit (with any suffixes written onto the unit: rangeLefts) and right before a digit (the tilde of 1월~3월 and of 460년경~370년: tildeAt reads it as a piece of the number's word, ~[:기호:물결표]): it is not read as a word of its own there
package parse

import (
	"strings"
	"unicode"
)

func (sc *scan) rangeAt(q int) bool {
	if !strings.ContainsRune(tildeSigns, sc.s[q]) || !unicode.IsDigit(sc.at(q+1)) {
		return false
	}
	return len(sc.rangeLefts(q)) > 0
}
