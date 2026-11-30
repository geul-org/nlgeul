//ff:func feature=parse type=helper control=sequence
//ff:what TestGuessMax — the longest unit written in Latin letters alone gives how many letters a guessed unit may have: a unit with a sign or a digit in it and a unit of Hangul do not count; none of them gives 0; the unit table's own longest is that of kbps
package parse

import "testing"

func TestGuessMax(t *testing.T) {
	if got := guessMax([]string{"m", "km/h", "kbps", "개월간이나", "m2", "kg"}); got != 4 {
		t.Fatal(got)
	}
	if got := guessMax([]string{"개", "㎡", "km/h"}); got != 0 {
		t.Fatal(got)
	}
	if got := guessMax(nil); got != 0 {
		t.Fatal(got)
	}
	if guessLimit != len("kbps") {
		t.Fatal(guessLimit)
	}
}
