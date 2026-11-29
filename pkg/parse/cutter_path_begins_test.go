//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterPathBegins — the head ~/ written right onto a Hangul syllable with a name after it (a letter of a run, the dot of a hidden name) begins a path inside a unit; not at the text's beginning, with nothing or Hangul after the slash, after a Latin letter, a tilde with no slash, in a span of code, nor inside a path the unit begins with
package parse

import "testing"

func TestCutterPathBegins(t *testing.T) {
	ix, _ := newIndex(Options{})
	for _, c := range []struct {
		text string
		at   int
		want bool
	}{
		{"뒤~/a/b", 1, true},
		{"뒤~/.x/y", 1, true},
		{"~/a", 0, false},
		{"뒤~/", 1, false},
		{"뒤~/가", 1, false},
		{"x~/a", 1, false},
		{"뒤~a/b", 1, false},
		{"뒤/a/b", 1, false},
		{"`뒤~/a`", 2, false},
		{"/x/뒤~/a", 4, false},
	} {
		c0 := newCutter(ix, c.text, false)
		if got := c0.pathBegins(c.at); got != c.want {
			t.Errorf("%q at %d: %v, want %v", c.text, c.at, got, c.want)
		}
	}
}
