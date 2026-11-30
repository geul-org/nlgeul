//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestTrimmedDate — the one full stop right after a date written with full stops is kept with the letters that are read (three numbers and two, in a bracket, after Hangul, before a closing sign); not dots in a row, not after numbers that are no date, not after a date joined by hyphens, and not after a date with a sign at its front
package parse

import "testing"

func TestTrimmedDate(t *testing.T) {
	for _, c := range []struct {
		in       string
		from, to int
	}{
		{"2005.3.1.", 0, 9},
		{"2013.10.", 0, 8},
		{"1.28.", 0, 5},
		{"(2005.3.1.),", 1, 10},
		{"곰2005.3.1.", 0, 10},
		{"2005.3.1..", 0, 8},
		{"2005.3.1...", 0, 8},
		{"13.40.", 0, 5},
		{"1.2.3.", 0, 5},
		{"2005-3-1.", 0, 8},
		{"-1.28.", 0, 5},
	} {
		if from, to := trimmed(c.in); from != c.from || to != c.to {
			t.Errorf("%q: %d..%d, want %d..%d", c.in, from, to, c.from, c.to)
		}
	}
}
