//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSlashAt — the place of the one slash of a unit that is two runs of Latin letters and digits joined by it, with a particle and signs after the second run or nothing; -1 for a first run of digits alone (a number over a number or over letters), a second slash, a head of a path, letters after a dot, a hyphen with letters after, Hangul on a side of the slash, a slash at an edge and no slash
package parse

import "testing"

func TestSlashAt(t *testing.T) {
	for text, want := range map[string]int{
		"VR/AR":     2,
		"src/main을": 3,
		"I/O들에게,":   1,
		"a_b/c1.":   3,
		"ch/2":      2,
		"120/73mm":  -1,
		"1/f":       -1,
		"1/3":       -1,
		"A/B/C":     -1,
		"./a":       -1,
		"~/a":       -1,
		"a/b.txt":   -1,
		"a/b-c":     -1,
		"곰/a":       -1,
		"a/곰":       -1,
		"/a":        -1,
		"a/":        -1,
		"ab":        -1,
		"a/b곰c":     -1,
	} {
		if got := slashAt([]rune(text)); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}
