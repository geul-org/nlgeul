//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPlainNumber — digits, digits with commas after the first digit and digits with one point and digits after it are a number written in digits alone (3, 1,000, 1.5, 1,000.25); the empty string, letters that begin with a comma, a sign or the prefix 제, a point with no digit after it, two points, a range and Hangul are not
package parse

import "testing"

func TestPlainNumber(t *testing.T) {
	for text, want := range map[string]bool{
		"3": true, "1,000": true, "1.5": true, "1,000.25": true, "007": true,
		"": false, ",5": false, "-3": false, "제3": false, "3.": false, "1.2.3": false, "3~4": false, "삼": false, "3a": false,
	} {
		if got := plainNumber(text); got != want {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
}
