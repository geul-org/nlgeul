//ff:func feature=parse type=helper control=sequence
//ff:what TestGlobKept — the asterisk of a glob right before a unit's core is kept when the letters from it are a name bound by hyphens; no asterisk there, letters from it that are no such name, and the unit's first place keep where the core began
package parse

import "testing"

func TestGlobKept(t *testing.T) {
	all := []rune("*-LENGTH-*WORD는")
	if got := globKept(all, 1, len(all)); got != 0 {
		t.Fatal(got)
	}
	if got := globKept([]rune("x-ab"), 1, 4); got != 1 {
		t.Fatal("no asterisk", got)
	}
	if got := globKept([]rune("*ab"), 1, 3); got != 1 {
		t.Fatal("no name bound by hyphens", got)
	}
	if got := globKept(all, 0, len(all)); got != 0 {
		t.Fatal("the unit's first place", got)
	}
}
