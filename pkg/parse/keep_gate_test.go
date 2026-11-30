//ff:func feature=parse type=helper control=sequence
//ff:what TestKeepGate — a tail with no graph takes the one given, a tail with one keeps it, and a nil graph leaves a tail with none as it is
package parse

import "testing"

func TestKeepGate(t *testing.T) {
	own, given := &entry{name: "앞"}, &entry{name: "뒤"}
	got := keepGate([]tail{{start: 1}, {start: 2, gate: own}}, given)
	if len(got) != 2 || got[0].gate != given || got[1].gate != own {
		t.Fatal(got)
	}
	if none := keepGate([]tail{{start: 1}}, nil); len(none) != 1 || none[0].gate != nil {
		t.Fatal(none)
	}
	if empty := keepGate(nil, given); len(empty) != 0 {
		t.Fatal(empty)
	}
}
