//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPathRune — a name's letter (a Latin letter, a digit, a dot, a hyphen) and a curly bracket stand next to a slash of a path; a Hangul syllable, a round bracket and a space do not
package parse

import "testing"

func TestPathRune(t *testing.T) {
	for _, r := range "a7.-_~{}" {
		if !pathRune(r) {
			t.Errorf("%q stands next to a path's slash", r)
		}
	}
	for _, r := range "가( /" {
		if pathRune(r) {
			t.Errorf("%q does not", r)
		}
	}
}
