//ff:func feature=parse type=helper control=sequence
//ff:what fractionSides — the two numbers of letters that are a fraction, the one before the slash and the one after it: each is digits with thousands separators and at most one point (plainNumber: 1/3, 34/1,000, 1.5/100), and the one before may begin with a sign that stands at a number's front or the prefix 제 (-1/3, 제1/3); letters with no slash, with two slashes or with another sign in a number (1/3~4, 1/2-3/4) are no fraction
package parse

import "strings"

func fractionSides(text string) (string, string, bool) {
	left, right, ok := strings.Cut(text, "/")
	if !ok || !plainNumber(right) || !plainNumber(strings.TrimPrefix(left, numberHead(left))) {
		return "", "", false
	}
	return left, right, true
}
