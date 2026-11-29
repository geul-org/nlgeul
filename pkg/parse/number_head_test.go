//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestNumberHead — the first letter of a number's letters is its head when it is a sign of the table of number heads (-, +, $, ₩) or the prefix 제; letters that begin with a digit or another sign, and the empty string, have none
package parse

import "testing"

func TestNumberHead(t *testing.T) {
	for text, want := range map[string]string{"-3": "-", "+3": "+", "$40": "$", "₩500": "₩", "제1": "제", "3": "", "~3": "", "": ""} {
		if got := numberHead(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
