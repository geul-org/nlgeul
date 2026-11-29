//ff:func feature=parse type=reader control=sequence
//ff:what TestInitials — a stem that is initials written with full stops, the last full stop with it, is a run of Latin letters no table lists with that run's verdict; a stem that ends before the last full stop, one that begins inside the initials, an empty stem, and initials with a Latin letter right after them are none
package parse

import "testing"

func TestInitials(t *testing.T) {
	sc := scanOf("X.Y.는")
	if got := sc.initials(0, 4); len(got) != 1 || got[0].name != runName || got[0].v != sc.ix.run {
		t.Fatal(got)
	}
	if got := sc.initials(0, 3); got != nil {
		t.Fatal("no full stop at its end", got)
	}
	if got := sc.initials(2, 4); got != nil {
		t.Fatal("it begins inside the initials", got)
	}
	if got := sc.initials(4, 4); got != nil {
		t.Fatal("an empty stem", got)
	}
	if got := scanOf("X.Y.Z").initials(0, 4); got != nil {
		t.Fatal("a Latin letter right after it", got)
	}
}
