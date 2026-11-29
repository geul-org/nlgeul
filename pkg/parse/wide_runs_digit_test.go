//ff:func feature=parse type=reader control=sequence
//ff:what TestWideRunsDigit — a run of Latin letters and digits cut before a unit written in Hangul is kept from where it begins to where it ends (box12 before 개), and the same run before any other letter is not kept
package parse

import "testing"

func TestWideRunsDigit(t *testing.T) {
	s := []rune("box12개 box12를")
	got := wideRuns(s, runsOf(s))
	if len(got) != 1 || got[0] != 5 {
		t.Fatal(got)
	}
}
