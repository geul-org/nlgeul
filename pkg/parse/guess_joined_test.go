//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestGuessJoined — a run may be cut before guessed letters when it is the first run, when no sign stands between it and the run before, when the sign before it ties nothing (a comma after letters), and when runs of digits are tied on by a comma or a full stop; not when a sign that joins two numbers ties digits on (a tilde, a slash, a hyphen, a colon), nor when a full stop, a slash or a hyphen ties on a run that is no number, however far before
package parse

import "testing"

func TestGuessJoined(t *testing.T) {
	for _, c := range []struct {
		text string
		want bool
	}{
		{"7zz", true},
		{"ab 7zz", true},
		{"ab,7zz", true},
		{"1,688zz", true},
		{"3.5zz", true},
		{"1.2.3zz", true},
		{"3~5zz", false},
		{"120/73zz", false},
		{"5-10zz", false},
		{"3:2zz", false},
		{"v.3zz", false},
		{"ab/3zz", false},
		{"F-35zz", false},
		{"ab-1,688zz", false},
	} {
		sc := &scan{s: []rune(c.text)}
		runs := runsOf(sc.s)
		if got := sc.guessJoined(runs, len(runs)-1); got != c.want {
			t.Errorf("%s: %v, want %v", c.text, got, c.want)
		}
	}
}
