//ff:func feature=parse type=reader control=sequence
//ff:what TestRunCut — a run of digits and a Latin unit is cut at the unit (20ms), a run of Latin letters and digits before a unit written in Hangul at the digits (box12개), and any other run is not cut
package parse

import "testing"

func TestRunCut(t *testing.T) {
	s := []rune("20ms")
	if cut, ok := runCut(s, [2]int{0, 4}); !ok || cut != 2 {
		t.Fatal(cut, ok)
	}
	s = []rune("box12개")
	if cut, ok := runCut(s, [2]int{0, 5}); !ok || cut != 3 {
		t.Fatal(cut, ok)
	}
	s = []rune("box12")
	if cut, ok := runCut(s, [2]int{0, 5}); ok || cut != 0 {
		t.Fatal(cut, ok)
	}
}
