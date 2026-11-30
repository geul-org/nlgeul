//ff:func feature=parse type=reader control=sequence
//ff:what TestTrimmedGlob — the asterisk of a glob that begins a name bound by hyphens is read with the unit's letters, with the particle after the name; an asterisk before letters that are no such name is a sign at the edge as before
package parse

import "testing"

func TestTrimmedGlob(t *testing.T) {
	if from, to := trimmed("*-ab-*cd는"); from != 0 || to != 9 {
		t.Fatal(from, to)
	}
	if from, to := trimmed("*ab는"); from != 1 || to != 4 {
		t.Fatal("no name bound by hyphens", from, to)
	}
}
