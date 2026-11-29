//ff:func feature=parse type=reader control=sequence
//ff:what afterDigit — a tail that begins with a slot, marked as a tail no stem takes (digitOnly) when it begins right after a digit: a number is no predicate's stem, so a slot written onto its last digit stands on the copula's stem only (3겠다 = 3+(이)+겠+다, 5:3겠다), as a closing there does (closingTails); elsewhere the tail as it is
package parse

import "unicode"

func (sc *scan) afterDigit(t tail) tail {
	if t.start >= 1 && unicode.IsDigit(sc.s[t.start-1]) {
		t.only = digitOnly
	}
	return t
}
