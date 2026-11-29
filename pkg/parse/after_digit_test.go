//ff:func feature=parse type=reader control=sequence
//ff:what TestAfterDigit — a tail that begins right after a digit is marked as one no stem takes; one that begins after another letter or at the unit's beginning is left as it is
package parse

import "testing"

func TestAfterDigit(t *testing.T) {
	sc := scanOf("3겠다")
	if got := sc.afterDigit(tail{start: 1}); got.only != digitOnly {
		t.Fatal("right after a digit", got)
	}
	if got := sc.afterDigit(tail{start: 2}); got.only != "" {
		t.Fatal("after a Hangul syllable", got)
	}
	if got := sc.afterDigit(tail{start: 0}); got.only != "" {
		t.Fatal("at the beginning", got)
	}
}
