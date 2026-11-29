//ff:func feature=parse type=helper control=sequence
//ff:what plainNumber — whether the letters are a number written in digits alone: digits, with commas among them after the first digit, and at most one point with digits after it (3, 1,000, 1.5); the empty string, a sign and two points (1.2.3) are not
package parse

import "regexp"

var plainNumberShape = regexp.MustCompile(`^[0-9][0-9,]*(\.[0-9]+)?$`)

func plainNumber(text string) bool {
	return plainNumberShape.MatchString(text)
}
