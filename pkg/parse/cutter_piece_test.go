//ff:func feature=parse type=reader control=sequence
//ff:what TestCutterPiece — the letters between two places as a unit of letters with no head: its text, whether it begins an input line, whether a space stands right after it
package parse

import "testing"

func TestCutterPiece(t *testing.T) {
	ix, _ := newIndex(Options{})
	c := newCutter(ix, "ab/cd 곰\nef", false)
	if u := c.piece(0, 2); u.text != "ab" || !u.first || u.spaced || u.head != 0 || u.name != "" {
		t.Fatal(u)
	}
	if u := c.piece(3, 5); u.text != "cd" || u.first || !u.spaced {
		t.Fatal(u)
	}
	if u := c.piece(8, 10); u.text != "ef" || !u.first || u.spaced {
		t.Fatal(u)
	}
}
