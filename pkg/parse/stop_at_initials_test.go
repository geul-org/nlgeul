//ff:func feature=parse type=reader control=sequence
//ff:what TestStopAtInitials — the full stop kept at a unit's end with the initials before it is no piece that closes the word before it (it is a word of its own there); the same full stop with letters after it closes as any full stop does
package parse

import "testing"

func TestStopAtInitials(t *testing.T) {
	if p, _ := scanOf("X.Y.").stopAt(4); len(p) > 0 {
		t.Fatal("at the unit's end", p)
	}
	if p, start := scanOf("X.Y.는").stopAt(4); len(p) != 1 || start != 3 || p[0].names != stopName {
		t.Fatal("with letters after it", p, start)
	}
}
