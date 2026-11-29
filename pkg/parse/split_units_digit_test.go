//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSplitUnitsDigit — a run of Latin letters and digits before a unit written in Hangul is split in two, the letters and the number (box12개), and the same run before any other letter is not
package parse

import "testing"

func TestSplitUnitsDigit(t *testing.T) {
	s := []rune("box12개 box12를")
	got := splitUnits(s, runsOf(s))
	want := [][2]int{{0, 3}, {3, 5}, {7, 12}}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal(got)
		}
	}
}
