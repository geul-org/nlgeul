//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestCutterPathSlot — a curly bracket of a pair around one name right after a slash of a path its unit begins with is a letter of the path (the opening one and the closing one, in a path with a head and in one of two slashes, after a space and from where the cutter stands); not one after a single name and a slash, after a head alone, with no slash before it, in a span of code, at the text's beginning, around nothing, nor when the letters before it from where the unit begins are no path
package parse

import "testing"

func TestCutterPathSlot(t *testing.T) {
	ix, _ := newIndex(Options{})
	for _, c := range []struct {
		text     string
		from, at int
		want     bool
	}{
		{"/a/{id}", 0, 3, true},
		{"/a/{id}", 0, 6, true},
		{"~/a/b/{id}/c", 0, 6, true},
		{"ab/cd/{id}", 0, 6, true},
		{"가 /a/{id}", 0, 5, true},
		{"(/a/{id})", 1, 4, true},
		{"(/a/{id})", 0, 4, false},
		{"a/{id}", 0, 2, false},
		{"/{id}", 0, 1, false},
		{"/a/x{id}", 0, 4, false},
		{"`/a/{id}`", 0, 4, false},
		{"{id}", 0, 0, false},
		{"/a/{}", 0, 3, false},
		{"/a/b", 0, 3, false},
	} {
		c0 := newCutter(ix, c.text, false)
		c0.at = c.from
		if got := c0.pathSlot(c.at); got != c.want {
			t.Errorf("%q at %d: %v, want %v", c.text, c.at, got, c.want)
		}
	}
}
